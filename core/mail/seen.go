package mail

import (
	"context"

	goimap "github.com/emersion/go-imap/v2"

	"postacontrol/core/imapx"
	"postacontrol/core/model"
)

// Abrir un correo lo marca leído primero en la caché, para que la lista y el
// contador cambien al instante, y después en el servidor, en segundo plano.
// Entre una cosa y la otra el mensaje está en pendingSeen: una sincronización
// que en ese momento lea del servidor "no leído" no tiene que deshacer lo que
// ya se ve.
//
// Las entradas se sacan con la conexión de la cuenta tomada, apenas el
// servidor acepta el STORE. Así, quien lee flags o contadores con esa misma
// conexión sabe que lo que está en pendingSeen todavía no llegó al servidor.

// addPendingSeen anota que falta marcar leído el mensaje en el servidor.
func (c *Core) addPendingSeen(folderID int64, uid uint32, messageID int64) {
	c.seenMu.Lock()
	defer c.seenMu.Unlock()
	if c.pendingSeen[folderID] == nil {
		c.pendingSeen[folderID] = map[uint32]int64{}
	}
	c.pendingSeen[folderID][uid] = messageID
}

// dropPendingSeen saca esos UID de los pendientes de la carpeta.
func (c *Core) dropPendingSeen(folderID int64, uids ...uint32) {
	c.seenMu.Lock()
	defer c.seenMu.Unlock()
	for _, u := range uids {
		delete(c.pendingSeen[folderID], u)
	}
	if len(c.pendingSeen[folderID]) == 0 {
		delete(c.pendingSeen, folderID)
	}
}

// pendingSeenIn devuelve una copia de los pendientes de la carpeta (UID → id
// del mensaje); nunca nil.
func (c *Core) pendingSeenIn(folderID int64) map[uint32]int64 {
	c.seenMu.Lock()
	defer c.seenMu.Unlock()
	out := make(map[uint32]int64, len(c.pendingSeen[folderID]))
	for u, id := range c.pendingSeen[folderID] {
		out[u] = id
	}
	return out
}

// markSeen marca leído el mensaje en la caché y lanza la escritura en el
// servidor sin esperarla.
func (c *Core) markSeen(ctx context.Context, d model.MessageDetail) error {
	c.addPendingSeen(d.FolderID, d.UID, d.ID)
	if _, err := c.store.SetSeen(ctx, d.ID, true); err != nil {
		c.dropPendingSeen(d.FolderID, d.UID)
		return err
	}
	c.emit(EventFolderUpdated, map[string]any{"folderId": d.FolderID})
	c.spawn(func(ctx context.Context) { c.pushSeen(ctx, d.AccountID, d.FolderID) })
	return nil
}

// pushSeen marca \Seen en el servidor todo lo pendiente de la carpeta. Si no
// se puede (sin red, el servidor lo rechaza, la carpeta se recreó), los
// mensajes vuelven a no leídos en la caché, como están en el servidor.
func (c *Core) pushSeen(ctx context.Context, accountID, folderID int64) {
	if c.beforePushSeen != nil {
		c.beforePushSeen()
	}
	if len(c.pendingSeenIn(folderID)) == 0 {
		return // ya lo llevó otra escritura
	}
	f, last, err := c.store.GetFolder(ctx, folderID)
	if err == nil {
		// Marcar \Seen es idempotente, así que alcanza con withConn.
		err = c.withConn(ctx, accountID, func(_ context.Context, conn *imapx.Conn) error {
			if len(c.pendingSeenIn(folderID)) == 0 {
				return nil
			}
			if err := selectChecked(conn, f, last, true); err != nil {
				return err
			}
			return c.flushSeen(conn, folderID)
		})
	}
	if err == nil || c.ctxErr(ctx) != nil {
		return
	}
	reverted := false
	for uid, id := range c.pendingSeenIn(folderID) {
		c.dropPendingSeen(folderID, uid)
		if changed, err := c.store.SetSeen(ctx, id, false); err == nil && changed {
			reverted = true
		}
	}
	if reverted {
		c.emit(EventFolderUpdated, map[string]any{"folderId": folderID})
	}
}

// flushSeen manda en un solo STORE los leídos pendientes de la carpeta, que ya
// tiene que estar abierta para escritura en conn. Mover un correo recién
// abierto también pasa por acá: si no, llegaría al destino como no leído.
func (c *Core) flushSeen(conn *imapx.Conn, folderID int64) error {
	pending := c.pendingSeenIn(folderID)
	if len(pending) == 0 {
		return nil
	}
	uids := make([]uint32, 0, len(pending))
	for u := range pending {
		uids = append(uids, u)
	}
	if err := conn.StoreFlags(uids, true, goimap.FlagSeen); err != nil {
		return err
	}
	c.dropPendingSeen(folderID, uids...)
	return nil
}
