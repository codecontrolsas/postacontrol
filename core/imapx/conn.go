// Package imapx envuelve go-imap con las operaciones que necesita el núcleo
// de correo y traduce los errores de conexión a variables exportadas.
package imapx

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/charset"

	"postacontrol/core/internal/neterr"
	"postacontrol/core/model"
)

var (
	// ErrAuth: el servidor rechazó el LOGIN por un motivo que necesita
	// intervención humana (credenciales, contraseña vencida, cuenta bloqueada…).
	ErrAuth = errors.New("imapx: credenciales rechazadas")
	// ErrNetwork: no se pudo conectar, o la conexión expiró o se cortó.
	ErrNetwork = errors.New("imapx: error de red")
	// ErrTLS: falló la negociación o la verificación del certificado.
	ErrTLS = errors.New("imapx: error de TLS")
)

const dialTimeout = 30 * time.Second

// Conn es una sesión IMAP autenticada.
type Conn struct {
	c    *imapclient.Client
	sc   *stallConn   // el socket, para marcar los comandos en vuelo
	rw   bool         // la carpeta seleccionada se abrió con SelectRW
	live *atomic.Bool // solo DialWatch: habilita onChange durante IDLE
}

// busy marca un comando en vuelo (ver stallConn); se usa como
// defer c.busy()() al principio de cada método que habla con el servidor.
func (c *Conn) busy() (end func()) { return c.sc.begin() }

// Dial conecta (TLS implícito o STARTTLS según s.Security) y hace LOGIN.
// tlsCfg nil usa las raíces del sistema; los certificados siempre se verifican.
// Los errores envuelven ErrAuth, ErrNetwork o ErrTLS. Un NO del LOGIN es
// ErrAuth salvo que sea una falla temporal del servidor (ver loginTransient).
func Dial(ctx context.Context, s model.ServerSettings, username, password string, tlsCfg *tls.Config) (*Conn, error) {
	return dial(ctx, s, username, password, tlsCfg, nil)
}

// dial es el cuerpo común de Dial y DialWatch; handler puede ser nil.
func dial(ctx context.Context, s model.ServerSettings, username, password string, tlsCfg *tls.Config, handler *imapclient.UnilateralDataHandler) (*Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	tc := cloneTLS(tlsCfg)
	if tc == nil {
		tc = &tls.Config{}
	}
	if tc.ServerName == "" {
		tc.ServerName = s.Host
	}
	opts := &imapclient.Options{
		TLSConfig: tc,
		// Subject y nombres del ENVELOPE llegan como palabras RFC 2047; sin
		// esto, los charsets legacy (windows-1252, etc.) quedan sin decodificar.
		WordDecoder: &mime.WordDecoder{CharsetReader: charset.Reader},
	}
	if handler != nil {
		opts.UnilateralDataHandler = handler
	}

	type result struct {
		c   *imapclient.Client
		sc  *stallConn
		err error
	}
	ch := make(chan result, 1)
	go func() {
		c, sc, err := connect(ctx, addr, s.Security, opts)
		ch <- result{c, sc, err}
	}()

	var res result
	select {
	case res = <-ch:
	case <-ctx.Done():
		go func() { // cerrar la conexión que llegue tarde
			if r := <-ch; r.c != nil {
				_ = r.c.Close()
			}
		}()
		return nil, fmt.Errorf("%w: %w", ErrNetwork, ctx.Err())
	}
	if res.err != nil {
		return nil, classifyDial(res.err)
	}
	// Si ctx termina durante el LOGIN, cerrar el cliente destraba el Wait.
	stop := context.AfterFunc(ctx, func() { _ = res.c.Close() })
	end := res.sc.begin()
	err := res.c.Login(username, password).Wait()
	end()
	stop()
	if err != nil {
		_ = res.c.Close()
		if ctx.Err() != nil {
			return nil, fmt.Errorf("%w: %w", ErrNetwork, ctx.Err())
		}
		var ierr *imap.Error
		if errors.As(err, &ierr) && loginTransient(ierr) {
			// Falla temporal del servidor ([UNAVAILABLE] y afines): se
			// reintenta con espera, sin pausar la cuenta por contraseña.
			return nil, fmt.Errorf("%w: %w", ErrNetwork, err)
		}
		if ierr != nil {
			return nil, fmt.Errorf("%w: %w", ErrAuth, err)
		}
		return nil, classifyDial(err)
	}
	return &Conn{c: res.c, sc: res.sc}, nil
}

// connect abre el TCP (con keepAlive y envuelto en stallConn), negocia TLS
// según security y devuelve el cliente, todavía sin LOGIN. Hace lo mismo que
// imapclient.DialTLS y DialStartTLS, que no permiten envolver la conexión.
func connect(ctx context.Context, addr string, security model.Security, opts *imapclient.Options) (*imapclient.Client, *stallConn, error) {
	if security != model.SecurityTLS && security != model.SecuritySTARTTLS {
		return nil, nil, fmt.Errorf("seguridad desconocida %q", security)
	}
	d := &net.Dialer{Timeout: dialTimeout, KeepAliveConfig: keepAlive}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	conn := newStallConn(raw, stallTimeout)
	if security == model.SecuritySTARTTLS {
		// NewStartTLS espera la respuesta al STARTTLS y el handshake, sin
		// límite propio.
		defer conn.begin()()
		c, err := imapclient.NewStartTLS(conn, opts)
		if err != nil {
			_ = conn.Close()
			return nil, nil, err
		}
		return c, conn, nil
	}
	tc := opts.TLSConfig.Clone()
	if tc.NextProtos == nil {
		tc.NextProtos = []string{"imap"}
	}
	tlsConn := tls.Client(conn, tc)
	hctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	if err := tlsConn.HandshakeContext(hctx); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	return imapclient.New(tlsConn, opts), conn, nil
}

// loginTransient dice si el NO/BAD del LOGIN es una falla temporal del
// servidor (RFC 5530) que conviene reintentar con espera. Es una lista
// cerrada a propósito (falla segura): cualquier otro caso — sin código,
// [AUTHENTICATIONFAILED], [EXPIRED], [CONTACTADMIN], [ALERT], códigos
// desconocidos — necesita intervención humana y se trata como ErrAuth, para
// no acumular LOGINs fallidos que lleven al proveedor a bloquear la cuenta.
func loginTransient(e *imap.Error) bool {
	switch e.Code {
	case imap.ResponseCodeUnavailable, imap.ResponseCodeServerBug,
		imap.ResponseCodeInUse, imap.ResponseCodeLimit:
		return true
	}
	return false
}

func cloneTLS(c *tls.Config) *tls.Config {
	if c == nil {
		return nil
	}
	return c.Clone()
}

func classifyDial(err error) error {
	if neterr.IsTLSError(err) {
		return fmt.Errorf("%w: %w", ErrTLS, err)
	}
	return fmt.Errorf("%w: %w", ErrNetwork, err)
}

// Close cierra la sesión (LOGOUT best-effort) y la conexión.
func (c *Conn) Close() error {
	defer c.busy()()
	_ = c.c.Logout().Wait()
	return c.c.Close()
}

// opErr envuelve el error de un comando. Las respuestas NO/BAD del servidor
// (*imap.Error) quedan tal cual; cualquier otro error (conexión cortada,
// timeout, respuesta ilegible) deja la sesión inservible y envuelve ErrNetwork.
func opErr(op string, err error) error {
	var ierr *imap.Error
	if errors.As(err, &ierr) {
		return fmt.Errorf("imapx: %s: %w", op, err)
	}
	return fmt.Errorf("imapx: %s: %w: %w", op, ErrNetwork, err)
}

func toUIDs(uids []uint32) imap.UIDSet {
	set := make(imap.UIDSet, 0, len(uids))
	for _, u := range uids {
		set.AddNum(imap.UID(u))
	}
	return set
}

// Abort cierra la conexión de inmediato, sin LOGOUT. Destraba los comandos en
// curso, que terminan con ErrNetwork.
func (c *Conn) Abort() error { return c.c.Close() }

// LocalAddr es la dirección local del socket.
func (c *Conn) LocalAddr() net.Addr { return c.sc.LocalAddr() }

// Done se cierra cuando la conexión terminó (Close, Abort, corte del servidor
// o de stallConn).
func (c *Conn) Done() <-chan struct{} { return c.c.Closed() }

// IsClosed dice si la conexión ya terminó.
func (c *Conn) IsClosed() bool {
	select {
	case <-c.c.Closed():
		return true
	default:
		return false
	}
}
