package imapx

import (
	"log/slog"
	"net"
	"sync"
	"time"
)

// stallTimeout es cuánto puede pasar sin ningún dato en el socket mientras
// hay un comando esperando respuesta antes de dar la conexión por muerta. Sin
// esto, si la red se cae con un comando en vuelo (por ejemplo, la IP local
// cambió al reconectar el wifi), el comando espera hasta que el kernel agota
// los reintentos de TCP (~15 minutos) y, como la conexión de la cuenta es una
// sola, todo lo demás de la cuenta queda en fila detrás. Es variable para los
// tests.
var stallTimeout = 2 * time.Minute

// keepAlive son las sondas TCP de las conexiones IMAP. Cubren la conexión
// quieta (por ejemplo, en IDLE) cuyo otro extremo desapareció: con estos
// valores se nota en ~1 minuto en vez de las ~2 horas por defecto del
// sistema. No sirven si hay datos nuestros sin confirmar (ahí TCP retransmite
// y no sondea): eso lo cubre stallConn.
var keepAlive = net.KeepAliveConfig{Enable: true, Idle: 30 * time.Second, Interval: 10 * time.Second, Count: 3}

// stallConn corta la conexión si, con algún comando en vuelo (ver begin), el
// socket pasa stallTimeout sin leer ni escribir nada. Fuera de los comandos no
// mira nada: una sesión quieta o un IDLE ya aceptado pueden pasar mucho tiempo
// sin datos. No alcanza con mirar los bytes, porque go-imap manda comandos en
// tanda y una respuesta no dice si quedan otros pendientes.
type stallConn struct {
	net.Conn
	timeout time.Duration

	mu       sync.Mutex
	inflight int         // comandos en curso
	lastSeen time.Time   // último dato leído o escrito, o último begin
	timer    *time.Timer // armado mientras inflight > 0
	closed   bool
}

func newStallConn(c net.Conn, timeout time.Duration) *stallConn {
	return &stallConn{Conn: c, timeout: timeout}
}

// begin marca un comando en vuelo. Devuelve la función que marca que terminó.
func (s *stallConn) begin() (end func()) {
	s.mu.Lock()
	s.inflight++
	s.lastSeen = time.Now()
	if s.inflight == 1 && !s.closed {
		if s.timer == nil {
			s.timer = time.AfterFunc(s.timeout, s.check)
		} else {
			s.timer.Reset(s.timeout)
		}
	}
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			s.inflight--
			if s.inflight == 0 && s.timer != nil {
				s.timer.Stop()
			}
			s.mu.Unlock()
		})
	}
}

func (s *stallConn) seen() {
	s.mu.Lock()
	s.lastSeen = time.Now()
	s.mu.Unlock()
}

func (s *stallConn) Read(p []byte) (int, error) {
	n, err := s.Conn.Read(p)
	if n > 0 {
		s.seen()
	}
	return n, err
}

func (s *stallConn) Write(p []byte) (int, error) {
	n, err := s.Conn.Write(p)
	if n > 0 {
		s.seen()
	}
	return n, err
}

// check corre cuando vence el timer. Si hubo actividad en el medio, lo vuelve
// a armar por lo que falta; si no, corta la conexión (los comandos en curso
// fallan como error de red).
func (s *stallConn) check() {
	s.mu.Lock()
	if s.closed || s.inflight == 0 {
		s.mu.Unlock()
		return
	}
	if left := s.timeout - time.Since(s.lastSeen); left > 0 {
		s.timer.Reset(left)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	slog.Warn("imap: el servidor no contesta, se corta la conexión",
		"servidor", s.RemoteAddr().String(), "espera", s.timeout)
	_ = s.Close()
}

func (s *stallConn) Close() error {
	s.mu.Lock()
	s.closed = true
	if s.timer != nil {
		s.timer.Stop()
	}
	s.mu.Unlock()
	return s.Conn.Close()
}
