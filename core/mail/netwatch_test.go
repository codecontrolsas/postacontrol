package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"postacontrol/core/imapx"
	"postacontrol/core/model"
)

// poolConn devuelve la conexión del pool de la cuenta (nil = sin conectar).
func poolConn(c *Core, accountID int64) *imapx.Conn {
	pc := c.pooled(accountID)
	pc.mu.Lock()
	defer pc.mu.Unlock()
	return pc.conn
}

// Al reconectar el wifi puede desaparecer la dirección local de una conexión
// (pasó con la IPv6): esa conexión ya no puede recibir nada y hay que tirarla,
// la del pool y la del vigía.
func TestNetworkChanged_DropsConnsWhoseAddressVanished(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	require.NotNil(t, poolConn(c, acc.ID))
	dials := fastWatch(c)
	before := len(n.matching(EventFolderUpdated))
	c.StartWatching(context.Background())
	waitWatching(t, n, dials, 1, before)

	c.networkChanged(map[string]bool{"10.9.9.9": true}, false)

	assert.Nil(t, poolConn(c, acc.ID), "la conexión del pool quedó")
	require.Eventually(t, func() bool { return dials.Load() >= 2 }, 5*time.Second, 10*time.Millisecond,
		"el vigía no volvió a conectar")
}

// Si la dirección de la conexión sigue estando, no se toca nada.
func TestNetworkChanged_KeepsConnsWhoseAddressRemains(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	conn := poolConn(c, acc.ID)
	require.NotNil(t, conn)
	dials := fastWatch(c)
	before := len(n.matching(EventFolderUpdated))
	c.StartWatching(context.Background())
	waitWatching(t, n, dials, 1, before)

	c.networkChanged(map[string]bool{"127.0.0.1": true, "10.9.9.9": true}, false)

	assert.Same(t, conn, poolConn(c, acc.ID))
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, int32(1), dials.Load(), "el vigía reconectó sin motivo")
}

// Después de una suspensión las conexiones suelen estar muertas aunque la
// dirección sea la misma (el servidor o el router ya las olvidaron).
func TestNetworkChanged_AfterResumeDropsAll(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	dials := fastWatch(c)
	before := len(n.matching(EventFolderUpdated))
	c.StartWatching(context.Background())
	waitWatching(t, n, dials, 1, before)

	c.networkChanged(map[string]bool{"127.0.0.1": true}, true)

	assert.Nil(t, poolConn(c, acc.ID))
	require.Eventually(t, func() bool { return dials.Load() >= 2 }, 5*time.Second, 10*time.Millisecond)
}

// Un vigía que espera un escalón largo de backoff (la red estuvo caída un
// rato) vuelve a probar apenas cambia la red, sin esperar los 10 minutos.
func TestNetworkChanged_WakesWatcherInBackoff(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	setupSynced(t, imap, smtp, c)
	c.watchDebounce = 50 * time.Millisecond
	c.watchBackoff = []time.Duration{time.Hour}
	var dials atomic.Int32
	inner := c.dialWatch
	c.dialWatch = func(ctx context.Context, s model.ServerSettings, user, pass string, tlsCfg *tls.Config, onChange func()) (*imapx.Conn, error) {
		if dials.Add(1) == 1 {
			return nil, fmt.Errorf("sin red: %w", imapx.ErrNetwork)
		}
		return inner(ctx, s, user, pass, tlsCfg, onChange)
	}
	c.StartWatching(context.Background())
	require.Eventually(t, func() bool { return dials.Load() == 1 }, 5*time.Second, 10*time.Millisecond)

	c.networkChanged(map[string]bool{"127.0.0.1": true, "192.168.1.5": true}, false)

	require.Eventually(t, func() bool { return dials.Load() >= 2 }, 5*time.Second, 10*time.Millisecond,
		"el vigía siguió esperando el backoff")
}

// El monitor sondea las direcciones locales y avisa cuando cambian.
func TestStartNetworkWatch_DetectsAddressChange(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	var mu sync.Mutex
	addrs := map[string]bool{"127.0.0.1": true, "2803::1": true}
	c.localAddrs = func() (map[string]bool, error) {
		mu.Lock()
		defer mu.Unlock()
		return addrs, nil
	}
	c.netPoll = 20 * time.Millisecond
	dials := fastWatch(c)
	before := len(n.matching(EventFolderUpdated))
	c.StartWatching(context.Background())
	c.StartNetworkWatch(context.Background())
	waitWatching(t, n, dials, 1, before)
	time.Sleep(100 * time.Millisecond) // varias vueltas sin cambios
	require.NotNil(t, poolConn(c, acc.ID))
	require.Equal(t, int32(1), dials.Load())

	mu.Lock()
	addrs = map[string]bool{"2803::2": true} // se fue la dirección de las conexiones
	mu.Unlock()

	require.Eventually(t, func() bool { return poolConn(c, acc.ID) == nil }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return dials.Load() >= 2 }, 5*time.Second, 10*time.Millisecond)
}

func TestResumedFromSleep(t *testing.T) {
	every := 5 * time.Second
	cases := []struct {
		name       string
		mono, wall time.Duration
		want       bool
	}{
		{"tic normal", every, every, false},
		{"tic algo tarde", every + 2*time.Second, every + 2*time.Second, false},
		{"suspensión: el reloj de pared saltó", every, every + 10*time.Minute, true},
		{"proceso congelado mucho tiempo", 10 * time.Minute, 10 * time.Minute, true},
		{"ajuste chico del reloj (NTP)", every, every + time.Second, false},
		{"reloj atrasado a mano", every, every - time.Hour, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, resumedFromSleep(tc.mono, tc.wall, every))
		})
	}
}

// Si la conexión del pool se cortó mientras estaba quieta (el monitor de red
// o stallConn la cerraron), la próxima operación conecta de nuevo en vez de
// fallar: importa para las que no se reintentan, como APPEND.
func TestWithConnNoRetry_ReplacesClosedConn(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	conn := poolConn(c, acc.ID)
	require.NotNil(t, conn)
	require.NoError(t, conn.Abort())
	require.Eventually(t, conn.IsClosed, 5*time.Second, 5*time.Millisecond)

	err := c.withConnNoRetry(context.Background(), acc.ID, func(_ context.Context, conn *imapx.Conn) error {
		return conn.Noop()
	})
	require.NoError(t, err)
}
