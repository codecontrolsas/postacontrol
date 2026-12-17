package mail

import (
	"context"
	"net"
	"strconv"
	"sync"
	"time"

	"postacontrol/core/model"
)

const (
	// healthTick es cada cuánto se revisa si toca medir alguna cuenta.
	healthTick = 15 * time.Second
	// healthEvery es cada cuánto se mide una cuenta que anda bien; las demás
	// se miden en cada vuelta, para notar pronto que volvieron.
	healthEvery = time.Minute
	// healthSlow es desde cuánta demora en contestar la conexión es lenta.
	healthSlow = 1500 * time.Millisecond
	// healthTimeout es cuánto se espera la respuesta antes de dar por muerta
	// la conexión.
	healthTimeout = 20 * time.Second
	// healthDialTimeout acota la prueba de llegar al servidor.
	healthDialTimeout = 10 * time.Second
)

// connHealth es lo que se sabe de la conexión de una cuenta. El valor cero es
// una cuenta de la que todavía no se sabe nada.
type connHealth struct {
	state   model.ConnState // "" = conectando
	latency time.Duration
	lastOK  time.Time
	// confirm pide un intento de conexión cuando el servidor vuelva a ser
	// alcanzable. Se gasta en el primero: un servidor alcanzable que no deja
	// entrar no puede recibir un LOGIN en cada vuelta.
	confirm bool
	// unreachable: ni siquiera se pudo abrir el TCP. Al volver, además, se
	// despierta a los vigías que esperan para reconectar.
	unreachable bool
	probedAt    time.Time // última medición
	kicked      bool      // medir en la próxima vuelta, sin esperar
}

// ConnStatus devuelve el estado de la conexión de cada cuenta.
func (c *Core) ConnStatus(ctx context.Context) ([]model.ConnStatus, error) {
	accs, err := c.store.ListAccounts(ctx)
	if err != nil {
		return nil, asUserError(err)
	}
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	out := make([]model.ConnStatus, 0, len(accs))
	for _, a := range accs {
		s := model.ConnStatus{AccountID: a.ID, State: model.ConnConnecting}
		if h := c.health[a.ID]; h != nil {
			if h.state != "" {
				s.State = h.state
			}
			s.LatencyMs = h.latency.Milliseconds()
			if !h.lastOK.IsZero() {
				at := h.lastOK
				s.LastOK = &at
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// updateHealth cambia lo que se sabe de la cuenta y, si cambió el estado,
// avisa con EventConnChanged.
func (c *Core) updateHealth(accountID int64, change func(h *connHealth)) {
	c.healthMu.Lock()
	h := c.health[accountID]
	if h == nil {
		h = &connHealth{}
		c.health[accountID] = h
	}
	before := h.state
	change(h)
	after := h.state
	c.healthMu.Unlock()
	if before != after {
		c.emit(EventConnChanged, map[string]any{"accountId": accountID, "state": string(after)})
	}
}

func (c *Core) healthState(accountID int64) model.ConnState {
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	if h := c.health[accountID]; h != nil {
		return h.state
	}
	return ""
}

// forgetHealth olvida la cuenta (se quitó).
func (c *Core) forgetHealth(accountID int64) {
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	delete(c.health, accountID)
}

// connOK anota que el servidor contestó una operación. No dice nada de la
// demora: una conexión lenta sigue lenta hasta la próxima medición.
func (c *Core) connOK(accountID int64) {
	now := c.now()
	c.updateHealth(accountID, func(h *connHealth) {
		if h.state != model.ConnSlow {
			h.state = model.ConnOnline
		}
		h.lastOK, h.confirm, h.unreachable = now, false, false
	})
}

// connSample anota cuánto tardó el servidor en contestar una medición.
func (c *Core) connSample(accountID int64, d time.Duration) {
	now := c.now()
	c.updateHealth(accountID, func(h *connHealth) {
		h.state = model.ConnOnline
		if d >= c.healthSlow {
			h.state = model.ConnSlow
		}
		h.latency, h.lastOK = d, now
		h.confirm, h.unreachable = false, false
	})
}

// connDown anota que una operación falló por la red. Con la contraseña
// rechazada no cambia nada: eso es lo que el usuario tiene que resolver.
func (c *Core) connDown(accountID int64) {
	if c.authPaused(accountID) {
		return
	}
	c.updateHealth(accountID, func(h *connHealth) {
		if h.state != model.ConnOffline {
			h.confirm = true
		}
		h.state, h.latency = model.ConnOffline, 0
	})
}

// connUnreachable anota que no se pudo ni abrir el TCP.
func (c *Core) connUnreachable(accountID int64) {
	if c.authPaused(accountID) {
		return
	}
	c.updateHealth(accountID, func(h *connHealth) {
		h.state, h.latency = model.ConnOffline, 0
		h.confirm, h.unreachable = true, true
	})
}

func (c *Core) connAuthFailed(accountID int64) {
	c.updateHealth(accountID, func(h *connHealth) {
		h.state, h.latency = model.ConnAuth, 0
		h.confirm, h.unreachable = false, false
	})
}

// watcherDown corre cuando el vigía de la cuenta no pudo conectar o se quedó
// sin conexión. No alcanza para darla por caída (hay servidores que limitan
// las conexiones simultáneas): se mide ya. Si todavía no se sabía nada de la
// cuenta, es lo único que hay.
func (c *Core) watcherDown(accountID int64) {
	if c.healthState(accountID) == "" {
		c.connDown(accountID)
	}
	c.kickProbe(accountID)
}

// StartConnWatch mide cada tanto la conexión de cada cuenta, para que
// ConnStatus diga cómo está aunque nadie esté usando el correo. No bloquea;
// ctx o Close lo frenan.
func (c *Core) StartConnWatch(ctx context.Context) {
	c.spawn(func(life context.Context) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(life, cancel)()
		t := time.NewTicker(c.healthTick)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			case <-c.healthKick:
			}
			c.probeDue(ctx)
		}
	})
}

// kickProbe pide medir ya las cuentas indicadas (todas, sin ninguna): algo
// hace pensar que su conexión cambió.
func (c *Core) kickProbe(accountIDs ...int64) {
	c.healthMu.Lock()
	if len(accountIDs) == 0 {
		for _, h := range c.health {
			h.kicked = true
		}
	}
	for _, id := range accountIDs {
		if c.health[id] == nil {
			c.health[id] = &connHealth{}
		}
		c.health[id].kicked = true
	}
	c.healthMu.Unlock()
	select {
	case c.healthKick <- struct{}{}:
	default:
	}
}

// probeDue mide, en paralelo, las cuentas a las que les toca.
func (c *Core) probeDue(ctx context.Context) {
	accs, err := c.store.ListAccounts(ctx)
	if err != nil {
		return
	}
	var wg sync.WaitGroup
	for _, a := range accs {
		if !c.takeDue(a.ID) {
			continue
		}
		wg.Go(func() { c.probeAccount(ctx, a) })
	}
	wg.Wait()
}

// takeDue dice si a la cuenta le toca una medición y, si es así, la anota.
func (c *Core) takeDue(accountID int64) bool {
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	h := c.health[accountID]
	if h == nil {
		h = &connHealth{}
		c.health[accountID] = h
	}
	if !h.kicked && h.state == model.ConnOnline && time.Since(h.probedAt) < c.healthEvery {
		return false
	}
	h.kicked, h.probedAt = false, time.Now()
	return true
}

// probeAccount mide la conexión de la cuenta: con la conexión del pool si está
// abierta y, si no, probando si se llega al servidor. Nunca hace un LOGIN para
// medir; solo cuando el servidor vuelve después de una caída sincroniza la
// cuenta, una vez.
func (c *Core) probeAccount(ctx context.Context, acc model.Account) {
	if c.healthState(acc.ID) == model.ConnAuth {
		return // sigue igual hasta que un LOGIN salga bien
	}
	if c.probePool(ctx, acc.ID) {
		return
	}
	start := time.Now()
	err := c.probeDial(ctx, net.JoinHostPort(acc.IMAP.Host, strconv.Itoa(acc.IMAP.Port)))
	d := time.Since(start)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		c.connUnreachable(acc.ID)
		return
	}
	switch c.healthState(acc.ID) {
	case model.ConnOnline, model.ConnSlow:
		c.connSample(acc.ID, d)
	case model.ConnOffline:
		c.confirmBack(acc.ID)
	}
}

// probePool mide con un NOOP sobre la conexión del pool. Devuelve false si no
// hay conexión para medir (o se cortó al usarla). Si está ocupada no espera:
// la operación en curso va a decir cómo está.
func (c *Core) probePool(ctx context.Context, accountID int64) (done bool) {
	pc := c.pooled(accountID)
	if !pc.mu.TryLock() {
		return true
	}
	defer pc.mu.Unlock()
	if pc.conn == nil {
		return false
	}
	if pc.conn.IsClosed() {
		pc.conn = nil
		return false
	}
	conn := pc.conn
	ctx, cancel := context.WithTimeout(ctx, c.healthTimeout)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = conn.Abort() })
	// Si tarda, se avisa sin esperar a que conteste.
	slow := time.AfterFunc(c.healthSlow, func() {
		c.updateHealth(accountID, func(h *connHealth) {
			if h.state == model.ConnOnline {
				h.state = model.ConnSlow
			}
		})
	})
	start := time.Now()
	err := conn.Noop()
	d := time.Since(start)
	slow.Stop()
	if aborted := !stop(); aborted || err != nil {
		_ = conn.Abort()
		pc.conn = nil
		return false
	}
	c.connSample(accountID, d)
	return true
}

// confirmBack corre cuando se llega de nuevo al servidor de una cuenta sin
// conexión: la sincroniza, que es lo que confirma que volvió. Solo una vez por
// caída (ver connHealth.confirm).
func (c *Core) confirmBack(accountID int64) {
	var confirm, wake bool
	c.updateHealth(accountID, func(h *connHealth) {
		confirm, wake = h.confirm, h.unreachable
		h.confirm, h.unreachable = false, false
	})
	if wake {
		c.wakeWatchers()
	}
	if confirm && !c.authPaused(accountID) {
		// Aparte: la primera sincronización de una cuenta grande demora.
		c.spawn(func(ctx context.Context) { _ = c.SyncAccount(ctx, accountID) })
	}
}

// dialTCP dice si se llega al servidor, sin hablarle.
func dialTCP(ctx context.Context, addr string) error {
	d := net.Dialer{Timeout: healthDialTimeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return conn.Close()
}
