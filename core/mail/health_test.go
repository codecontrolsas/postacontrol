package mail

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"postacontrol/core/model"
)

func connStatus(t *testing.T, c *Core) model.ConnStatus {
	t.Helper()
	ss, err := c.ConnStatus(context.Background())
	require.NoError(t, err)
	require.Len(t, ss, 1)
	return ss[0]
}

func waitState(t *testing.T, c *Core, want model.ConnState) {
	t.Helper()
	require.Eventually(t, func() bool { return connStatus(t, c).State == want }, 5*time.Second, 10*time.Millisecond,
		"el estado no llegó a %q", want)
}

func TestConnStatus_FollowsOperations(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, err := c.AddAccount(context.Background(), inputFor(imap, smtp, testPass))
	require.NoError(t, err)
	s := connStatus(t, c)
	assert.Equal(t, acc.ID, s.AccountID)
	assert.Equal(t, model.ConnConnecting, s.State)
	assert.Nil(t, s.LastOK)

	require.NoError(t, c.SyncAccount(context.Background(), acc.ID))
	s = connStatus(t, c)
	assert.Equal(t, model.ConnOnline, s.State)
	require.NotNil(t, s.LastOK)

	imap.Stop()
	require.Error(t, c.SyncAccount(context.Background(), acc.ID))
	s = connStatus(t, c)
	assert.Equal(t, model.ConnOffline, s.State)
	assert.NotNil(t, s.LastOK, "se tiene que seguir sabiendo cuándo anduvo")

	evs := n.matching(EventConnChanged)
	require.Len(t, evs, 2, "un aviso por cambio de estado, no por operación")
	assert.Equal(t, "online", evs[0]["state"])
	assert.Equal(t, "offline", evs[1]["state"])
}

// Con la app quieta, la medición nota la caída y la vuelta del servidor.
func TestProbe_DetectsOutageAndRecovery(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	ctx := context.Background()

	c.probeAccount(ctx, acc)
	assert.Equal(t, model.ConnOnline, connStatus(t, c).State)

	imap.Stop()
	c.probeAccount(ctx, acc)
	assert.Equal(t, model.ConnOffline, connStatus(t, c).State)

	imap.Restart(t)
	c.probeAccount(ctx, acc)
	waitState(t, c, model.ConnOnline)
}

// Medir usa la conexión abierta: no inicia sesión de nuevo.
func TestProbe_DoesNotLogIn(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	conn := poolConn(c, acc.ID)
	require.NotNil(t, conn)
	before := imap.Sessions()
	for range 3 {
		c.probeAccount(context.Background(), acc)
	}
	assert.Equal(t, before, imap.Sessions())
	assert.Same(t, conn, poolConn(c, acc.ID))
}

// Un servidor alcanzable que no deja entrar recibe un solo intento por caída,
// no uno por medición: repetir el LOGIN puede bloquear la cuenta.
func TestProbe_ConfirmsOnlyOncePerOutage(t *testing.T) {
	c, imap, smtp, n := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	imap.Stop()
	require.Error(t, c.SyncAccount(context.Background(), acc.ID))
	c.probeDial = func(context.Context, string) error { return nil }
	before := len(n.matching(EventSyncError))

	c.probeAccount(context.Background(), acc)
	require.Eventually(t, func() bool { return len(n.matching(EventSyncError)) == before+1 }, 5*time.Second, 10*time.Millisecond)
	for range 3 {
		c.probeAccount(context.Background(), acc)
	}
	time.Sleep(200 * time.Millisecond)
	assert.Len(t, n.matching(EventSyncError), before+1)
	assert.Equal(t, model.ConnOffline, connStatus(t, c).State)
}

func TestProbe_SlowAndBack(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	c.healthSlow = 0 // cualquier demora cuenta como lenta
	c.probeAccount(context.Background(), acc)
	assert.Equal(t, model.ConnSlow, connStatus(t, c).State)

	// Que ande una operación no dice que ya no sea lenta.
	require.NoError(t, c.SyncAccount(context.Background(), acc.ID))
	assert.Equal(t, model.ConnSlow, connStatus(t, c).State)

	c.healthSlow = time.Hour
	c.probeAccount(context.Background(), acc)
	assert.Equal(t, model.ConnOnline, connStatus(t, c).State)
}

// Una conexión que no contesta la medición se descarta, para que la próxima
// operación abra otra. Si al servidor se llega, la cuenta no está caída.
func TestProbe_DropsUnresponsiveConn(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	imap.Mute(t)
	c.healthTimeout = 200 * time.Millisecond
	c.probeAccount(context.Background(), acc)
	assert.Nil(t, poolConn(c, acc.ID))
	assert.Equal(t, model.ConnOnline, connStatus(t, c).State)
}

func TestProbe_DoesNotWaitForBusyConn(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	pc := c.pooled(acc.ID)
	pc.mu.Lock()
	defer pc.mu.Unlock()
	done := make(chan struct{})
	go func() { c.probeAccount(context.Background(), acc); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("la medición esperó a la operación en curso")
	}
	assert.Equal(t, model.ConnOnline, connStatus(t, c).State)
}

// Con la contraseña rechazada el estado lo dice, aunque además falle la red, y
// no se mide.
func TestConnStatus_AuthFailure(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, _ := setupSynced(t, imap, smtp, c)
	c.dropConn(acc.ID)
	require.NoError(t, c.cfg.Secrets.Set(acc.Email, "mala"))
	require.Error(t, c.SyncAccount(context.Background(), acc.ID))
	assert.Equal(t, model.ConnAuth, connStatus(t, c).State)

	var dials atomic.Int32
	c.probeDial = func(context.Context, string) error { dials.Add(1); return errors.New("sin red") }
	c.probeAccount(context.Background(), acc)
	c.connDown(acc.ID)
	assert.Zero(t, dials.Load())
	assert.Equal(t, model.ConnAuth, connStatus(t, c).State)

	require.NoError(t, c.cfg.Secrets.Set(acc.Email, testPass))
	require.NoError(t, c.SyncAccount(context.Background(), acc.ID))
	assert.Equal(t, model.ConnOnline, connStatus(t, c).State)
}

// El ciclo completo: un cambio de red adelanta la medición, sin esperar la
// vuelta, y cuando el servidor vuelve la cuenta se recupera sola.
func TestStartConnWatch_KickAndRecover(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	setupSynced(t, imap, smtp, c)
	c.healthTick = time.Hour
	c.StartConnWatch(context.Background())
	imap.Stop()
	c.networkChanged(map[string]bool{}, false)
	waitState(t, c, model.ConnOffline)

	imap.Restart(t)
	c.kickProbe()
	waitState(t, c, model.ConnOnline)
}

// Si la app arranca sin red, el primer vigía que no conecta alcanza para
// saberlo: no queda "conectando" hasta la sincronización periódica.
func TestWatcherDown_AtStartup(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	acc, err := c.AddAccount(context.Background(), inputFor(imap, smtp, testPass))
	require.NoError(t, err)
	c.watcherDown(acc.ID)
	assert.Equal(t, model.ConnOffline, connStatus(t, c).State)
}
