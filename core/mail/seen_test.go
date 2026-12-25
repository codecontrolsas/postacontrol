package mail

import (
	"context"
	"testing"
	"time"

	goimap "github.com/emersion/go-imap/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"postacontrol/core/imapx"
)

// waitSeenPushed espera a que no quede ningún leído de la carpeta sin mandar.
func waitSeenPushed(t *testing.T, c *Core, folderID int64) {
	t.Helper()
	require.Eventually(t, func() bool { return len(c.pendingSeenIn(folderID)) == 0 }, 10*time.Second, 5*time.Millisecond)
}

func unreadOf(t *testing.T, c *Core, folderID int64) int {
	t.Helper()
	f, _, err := c.store.GetFolder(context.Background(), folderID)
	require.NoError(t, err)
	return f.Unread
}

// holdPush frena la escritura en el servidor hasta que se llame a release.
func holdPush(t *testing.T, c *Core) (release func()) {
	t.Helper()
	gate := make(chan struct{})
	open := false
	release = func() {
		if !open {
			open = true
			close(gate)
		}
	}
	c.beforePushSeen = func() { <-gate }
	t.Cleanup(release) // corre antes que el Close de newTestCore
	return release
}

func TestGetMessage_DoesNotWaitForServerSeen(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	imap.Deliver(t, "INBOX", mailWith("uno", "text/plain; charset=utf-8", "uno\r\n"))
	imap.Deliver(t, "INBOX", mailWith("dos", "text/plain; charset=utf-8", "dos\r\n"))
	_, inboxID := setupSynced(t, imap, smtp, c)
	release := holdPush(t, c)
	ms := listAll(t, c, inboxID)
	require.Equal(t, 2, unreadOf(t, c, inboxID))

	d, err := c.GetMessage(context.Background(), ms[0].ID)
	require.NoError(t, err)
	assert.True(t, d.Seen)
	assert.Equal(t, 1, unreadOf(t, c, inboxID), "descuenta sin esperar al servidor")
	assert.NotContains(t, serverFlags(t, c, imap, ms[0].UID), goimap.FlagSeen)

	// Abrirlo de nuevo no descuenta dos veces; abrir otro, sí.
	_, err = c.GetMessage(context.Background(), ms[0].ID)
	require.NoError(t, err)
	assert.Equal(t, 1, unreadOf(t, c, inboxID))
	_, err = c.GetMessage(context.Background(), ms[1].ID)
	require.NoError(t, err)
	assert.Equal(t, 0, unreadOf(t, c, inboxID))

	release()
	waitSeenPushed(t, c, inboxID)
	for _, m := range ms {
		assert.Contains(t, serverFlags(t, c, imap, m.UID), goimap.FlagSeen)
	}
}

// Una sincronización que llega antes que el \Seen lee "no leído" del
// servidor: ni el correo ni el contador tienen que volver atrás.
func TestPendingSeen_SurvivesSync(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	imap.Deliver(t, "INBOX", mailWith("uno", "text/plain; charset=utf-8", "uno\r\n"))
	imap.Deliver(t, "INBOX", mailWith("dos", "text/plain; charset=utf-8", "dos\r\n"))
	acc, inboxID := setupSynced(t, imap, smtp, c)
	holdPush(t, c)
	m := listAll(t, c, inboxID)[0]
	_, err := c.GetMessage(context.Background(), m.ID)
	require.NoError(t, err)

	_, err = c.refreshFolders(context.Background(), acc.ID, c.accountEpoch(acc.ID))
	require.NoError(t, err)
	assert.Equal(t, 1, unreadOf(t, c, inboxID), "contador del STATUS")
	require.NoError(t, c.SyncFolder(context.Background(), inboxID))
	assert.Equal(t, 1, unreadOf(t, c, inboxID), "contador del refresco de flags")
	d, _, err := c.store.GetMessage(context.Background(), m.ID)
	require.NoError(t, err)
	assert.True(t, d.Seen)
}

// "Marcar como no leído" justo después de abrir le gana al \Seen pendiente.
func TestPendingSeen_MarkUnreadWins(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	imap.Deliver(t, "INBOX", mailWith("uno", "text/plain; charset=utf-8", "uno\r\n"))
	_, inboxID := setupSynced(t, imap, smtp, c)
	release := holdPush(t, c)
	m := firstMessage(t, c, inboxID)
	_, err := c.GetMessage(context.Background(), m.ID)
	require.NoError(t, err)
	require.NoError(t, c.SetSeen(context.Background(), []int64{m.ID}, false))
	release()

	require.NoError(t, c.Close()) // espera a la goroutine que iba a escribir
	assert.NotContains(t, serverFlags(t, c, imap, m.UID), goimap.FlagSeen)
}

// Mover un correo recién abierto lo lleva leído.
func TestPendingSeen_TravelsWithMove(t *testing.T) {
	c, imap, smtp, _ := newTestCore(t)
	imap.Deliver(t, "INBOX", mailWith("uno", "text/plain; charset=utf-8", "uno\r\n"))
	acc, inboxID := setupSynced(t, imap, smtp, c)
	dest, err := c.CreateFolder(context.Background(), acc.ID, 0, "Destino")
	require.NoError(t, err)
	holdPush(t, c)
	m := firstMessage(t, c, inboxID)
	_, err = c.GetMessage(context.Background(), m.ID)
	require.NoError(t, err)
	require.NoError(t, c.MoveMessages(context.Background(), []int64{m.ID}, dest.ID))

	conn, err := imapx.Dial(context.Background(), imap.Settings, testUser, testPass, c.cfg.TLS)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	_, err = conn.Select(dest.Name)
	require.NoError(t, err)
	uids, err := conn.AllUIDs()
	require.NoError(t, err)
	require.Len(t, uids, 1)
	fl, err := conn.FetchFlags(uids)
	require.NoError(t, err)
	assert.Contains(t, fl[uids[0]], goimap.FlagSeen)
}
