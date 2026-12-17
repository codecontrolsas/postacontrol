package mail

import (
	"context"
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"time"

	"postacontrol/core/imapx"
)

// netPoll es cada cuánto el monitor de red mira las direcciones locales.
const netPoll = 5 * time.Second

// StartNetworkWatch vigila la red de la PC: si desaparece la dirección local
// de una conexión IMAP (por ejemplo, el wifi se reconectó y cambió la IPv6) o
// la PC vuelve de una suspensión, corta esas conexiones en vez de esperar a
// que TCP se dé por vencido, y despierta a los vigías IDLE que estén
// esperando para reconectar. Mira las direcciones con un sondeo (netPoll)
// para andar igual en Linux y en Windows. No bloquea; ctx o Close lo frenan.
func (c *Core) StartNetworkWatch(ctx context.Context) {
	every := c.netPoll
	if every <= 0 {
		return
	}
	c.spawn(func(life context.Context) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(life, cancel)()
		prev, err := c.localAddrs()
		if err != nil {
			prev = nil
		}
		last := time.Now()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			now := time.Now()
			// Round(0) quita la lectura monotónica: la resta da el reloj de pared.
			resumed := resumedFromSleep(now.Sub(last), now.Round(0).Sub(last.Round(0)), every)
			last = now
			addrs, err := c.localAddrs()
			if err != nil {
				slog.Warn("red: no se pudieron leer las direcciones locales", "err", err)
				if !resumed {
					continue
				}
				addrs = prev
			}
			if resumed || !maps.Equal(addrs, prev) {
				c.networkChanged(addrs, resumed)
			}
			prev = addrs
		}
	})
}

// resumedFromSleep dice si entre dos vueltas del monitor la PC estuvo
// suspendida o el proceso congelado: mono y wall son lo que pasó según el
// reloj monotónico y el de pared, y every la espera entre vueltas. En Linux el
// monotónico no avanza durante la suspensión y el de pared sí; en Windows
// avanzan los dos, así que una vuelta muy demorada también cuenta. Los
// ajustes chicos del reloj (NTP) o hacia atrás no cuentan.
func resumedFromSleep(mono, wall, every time.Duration) bool {
	slack := max(30*time.Second, 6*every)
	return wall-mono > slack || mono > slack
}

// networkChanged corta las conexiones IMAP cuya dirección local ya no está
// en addrs (todas, si resumed) y despierta a los vigías que esperan para
// reconectar. Las del pool que no se están usando se sacan del pool; las que
// están en uso fallan como error de red y su operación se reintenta con una
// conexión nueva.
func (c *Core) networkChanged(addrs map[string]bool, resumed bool) {
	cut := map[*imapx.Conn]bool{}
	c.connsMu.Lock()
	for conn := range c.conns {
		if resumed || !addrs[addrKey(conn.LocalAddr())] {
			cut[conn] = true
		}
	}
	c.connsMu.Unlock()
	for conn := range cut {
		_ = conn.Abort()
	}

	c.poolMu.Lock()
	pcs := make([]*pooledConn, 0, len(c.pool))
	for _, pc := range c.pool {
		pcs = append(pcs, pc)
	}
	c.poolMu.Unlock()
	for _, pc := range pcs {
		if pc.mu.TryLock() { // en uso: la operación en curso ve el corte
			if cut[pc.conn] {
				pc.conn = nil
			}
			pc.mu.Unlock()
		}
	}

	c.wakeWatchers()
	c.kickProbe()
	slog.Info("red: cambió la conexión", "cortadas", len(cut), "suspension", resumed)
}

// trackConn anota conn para que networkChanged pueda cortarla. Se borra sola
// cuando la conexión termina.
func (c *Core) trackConn(conn *imapx.Conn) {
	c.connsMu.Lock()
	c.conns[conn] = struct{}{}
	c.connsMu.Unlock()
	go func() {
		<-conn.Done()
		c.connsMu.Lock()
		delete(c.conns, conn)
		c.connsMu.Unlock()
	}()
}

// netWake devuelve el canal que se cierra en el próximo cambio de red.
func (c *Core) netWake() <-chan struct{} {
	c.connsMu.Lock()
	defer c.connsMu.Unlock()
	return c.wake
}

// wakeWatchers cierra el canal de netWake y deja uno nuevo para el próximo
// cambio.
func (c *Core) wakeWatchers() {
	c.connsMu.Lock()
	defer c.connsMu.Unlock()
	close(c.wake)
	c.wake = make(chan struct{})
}

// systemAddrs devuelve las direcciones IP de las interfaces de la PC.
func systemAddrs() (map[string]bool, error) {
	as, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	m := make(map[string]bool, len(as))
	for _, a := range as {
		if k := addrKey(a); k != "" {
			m[k] = true
		}
	}
	return m, nil
}

// addrKey es la IP de a, normalizada para comparar direcciones de interfaz
// (*net.IPNet) con las de un socket (*net.TCPAddr): sin zona y con las IPv4
// mapeadas en IPv6 como IPv4.
func addrKey(a net.Addr) string {
	var ip net.IP
	switch v := a.(type) {
	case *net.IPNet:
		ip = v.IP
	case *net.TCPAddr:
		ip = v.IP
	case *net.IPAddr:
		ip = v.IP
	default:
		return ""
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return ""
	}
	return addr.Unmap().WithZone("").String()
}
