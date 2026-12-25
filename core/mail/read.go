package mail

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	goimap "github.com/emersion/go-imap/v2"

	"postacontrol/core/htmlx"
	"postacontrol/core/imapx"
	"postacontrol/core/mimex"
	"postacontrol/core/model"
	"postacontrol/core/store"
)

const snippetLen = 160

// GetMessage devuelve el detalle de un mensaje. Si el cuerpo no está en la
// caché lo baja del servidor, lo sanea y lo guarda. Si el mensaje no está
// leído, lo marca en la caché y manda el \Seen al servidor en segundo plano,
// sin esperarlo (ver seen.go): un correo cacheado se abre sin tocar la red.
// Los adjuntos no se bajan.
func (c *Core) GetMessage(ctx context.Context, messageID int64) (model.MessageDetail, error) {
	ctx, cancel := c.lifeCtx(ctx)
	defer cancel()
	if err := c.ctxErr(ctx); err != nil {
		return model.MessageDetail{}, err
	}
	d, cached, err := c.store.GetMessage(ctx, messageID)
	if err != nil {
		return model.MessageDetail{}, c.ctxOrUserError(ctx, err)
	}
	if !cached {
		row, err := c.fetchBody(ctx, d)
		if err != nil {
			return model.MessageDetail{}, err
		}
		if err := c.store.SetBody(ctx, messageID, row); err != nil {
			return model.MessageDetail{}, c.ctxOrUserError(ctx, err)
		}
		if len(row.Calendar) > 0 {
			c.noteInvite(ctx, d, row.Calendar)
		}
		d.HTML, d.Text, d.HasRemoteImages, d.Attachments = row.HTML, row.Text, row.HasRemoteImages, row.Attachments
		if row.Snippet != "" {
			d.Snippet = row.Snippet
		}
		d.HasAttachments = len(row.Attachments) > 0
	}
	if !d.Seen {
		if err := c.markSeen(ctx, d); err != nil {
			return model.MessageDetail{}, c.ctxOrUserError(ctx, err)
		}
		d.Seen = true
	}
	if d.HasRemoteImages && d.From.Email != "" {
		// Si no se puede leer la lista, las imágenes quedan bloqueadas.
		d.RemoteImagesTrusted, _ = c.store.ImageSenderTrusted(ctx, d.From.Email)
	}
	return normalizeDetail(d), nil
}

func normalizeDetail(d model.MessageDetail) model.MessageDetail {
	if d.References == nil {
		d.References = []string{}
	}
	if d.To == nil {
		d.To = []model.Address{}
	}
	if d.Cc == nil {
		d.Cc = []model.Address{}
	}
	if d.ReplyTo == nil {
		d.ReplyTo = []model.Address{}
	}
	if d.Attachments == nil {
		d.Attachments = []model.Attachment{}
	}
	return d
}

// selectChecked abre la carpeta y verifica que el UIDVALIDITY siga siendo el
// de la caché: si cambió, los UID guardados ya no apuntan a lo mismo.
func selectChecked(conn *imapx.Conn, f model.Folder, last store.FolderSync, rw bool) error {
	_, err := selectInfoChecked(conn, f, last, rw)
	return err
}

// selectInfoChecked es selectChecked pero además devuelve lo que informó el
// servidor al abrir la carpeta.
func selectInfoChecked(conn *imapx.Conn, f model.Folder, last store.FolderSync, rw bool) (imapx.SelectInfo, error) {
	var (
		info imapx.SelectInfo
		err  error
	)
	if rw {
		info, err = conn.SelectRW(f.Name)
	} else {
		info, err = conn.Select(f.Name)
	}
	if err != nil {
		return imapx.SelectInfo{}, err
	}
	if last.UIDValidity != 0 && info.UIDValidity != last.UIDValidity {
		return imapx.SelectInfo{}, &UserError{Code: "stale", Msg: "El mensaje cambió en el servidor. Actualizá la carpeta."}
	}
	return info, nil
}

// fetchPart baja y devuelve la cabecera MIME y el cuerpo de una parte. Si el
// mensaje no es multipart, la única parte es el mensaje mismo: se baja con
// FetchPart(uid, nil) y la cabecera devuelta es la del mensaje.
func fetchPart(conn *imapx.Conn, uid uint32, part []int, multipart bool) ([]byte, []byte, error) {
	if !multipart {
		part = nil
	}
	return conn.FetchPart(uid, part)
}

func (c *Core) fetchBody(ctx context.Context, d model.MessageDetail) (store.BodyRow, error) {
	f, last, err := c.store.GetFolder(ctx, d.FolderID)
	if err != nil {
		return store.BodyRow{}, c.ctxOrUserError(ctx, err)
	}
	var row store.BodyRow
	err = c.withConn(ctx, d.AccountID, func(_ context.Context, conn *imapx.Conn) error {
		if err := selectChecked(conn, f, last, false); err != nil {
			return err
		}
		if c.beforeFetchBody != nil {
			c.beforeFetchBody(conn, d.UID)
		}
		bs, err := conn.FetchStructure(d.UID)
		if err != nil {
			return err
		}
		_, multipart := bs.(*goimap.BodyStructureMultiPart)
		plan := mimex.Plan(bs)

		// Todo lo que hace falta para mostrar el correo va en un solo FETCH:
		// una parte por vez, un correo con varias imágenes en línea esperaba
		// una ida y vuelta al servidor por cada una.
		var want [][]int
		add := func(part []int) {
			if part != nil {
				want = append(want, part)
			}
		}
		add(plan.TextPart)
		add(plan.HTMLPart)
		if plan.HTMLPart != nil {
			for _, in := range plan.Inline {
				if isImage(in.MIMEType) {
					add(in.Part)
				}
			}
		}
		calPart, calInline := calendarPart(plan)
		add(calPart)
		got, err := fetchParts(conn, d.UID, want, multipart)
		if err != nil {
			return err
		}

		var text, html string
		if plan.TextPart != nil {
			p := got[partKey(plan.TextPart)]
			if text, err = mimex.DecodeText(p.Header, p.Body); err != nil {
				return err
			}
		}
		if plan.HTMLPart != nil {
			p := got[partKey(plan.HTMLPart)]
			if html, err = mimex.DecodeText(p.Header, p.Body); err != nil {
				return err
			}
		}
		if html != "" {
			cids := map[string]string{}
			for _, in := range plan.Inline {
				if !isImage(in.MIMEType) {
					continue
				}
				p := got[partKey(in.Part)]
				raw, err := mimex.DecodeBinary(p.Header, p.Body)
				if err != nil {
					continue // imagen ilegible: queda el cid: sin resolver
				}
				cids[in.ContentID] = "data:" + in.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(raw)
			}
			html = mimex.ResolveCID(html, cids)
		}

		row = store.BodyRow{Attachments: plan.Attachments}
		if calPart != nil {
			row.Calendar = decodeCalendar(got[partKey(calPart)], calInline)
		}
		if html != "" {
			row.HTML, row.HasRemoteImages = htmlx.Sanitize(html)
		}
		row.Text = text
		if row.Text == "" && row.HTML != "" {
			row.Text = htmlx.ToText(row.HTML)
		}
		row.Snippet = htmlx.Snippet(row.Text, snippetLen)
		return nil
	})
	return row, err
}

// maxCalendarSize es el tamaño máximo de un .ics adjunto que se baja al abrir
// el correo.
const maxCalendarSize = 1 << 20

func isImage(mimeType string) bool {
	return strings.HasPrefix(strings.ToLower(mimeType), "image/")
}

func partKey(part []int) string { return fmt.Sprint(part) }

// fetchParts baja las partes en un solo FETCH y las devuelve por partKey. Si el
// mensaje no es multipart, la única parte es el mensaje mismo (ver fetchPart).
func fetchParts(conn *imapx.Conn, uid uint32, parts [][]int, multipart bool) (map[string]imapx.PartData, error) {
	out := make(map[string]imapx.PartData, len(parts))
	if len(parts) == 0 {
		return out, nil
	}
	ask := parts
	if !multipart {
		ask = [][]int{nil}
	}
	got, err := conn.FetchParts(uid, ask)
	if err != nil {
		return nil, err
	}
	for i, p := range got {
		out[partKey(parts[i])] = p
	}
	return out, nil
}

// calendarPart es la parte con el .ics del correo: la text/calendar en línea
// (inline) o, si no hay, el primer adjunto de calendario. nil si no hay.
func calendarPart(plan mimex.PartPlan) (part []int, inline bool) {
	if plan.Calendar != nil {
		return plan.Calendar, true
	}
	if a, ok := calendarAttachment(plan.Attachments); ok {
		return a.Part, false
	}
	return nil, false
}

// decodeCalendar decodifica el .ics. Un error no es fatal: sin ICS el correo
// se muestra igual.
func decodeCalendar(p imapx.PartData, inline bool) []byte {
	if inline {
		txt, err := mimex.DecodeText(p.Header, p.Body)
		if err != nil {
			return nil
		}
		return []byte(txt)
	}
	raw, err := mimex.DecodeBinary(p.Header, p.Body)
	if err != nil {
		return nil
	}
	return raw
}

// calendarAttachment es el primer adjunto de calendario (por tipo o por
// extensión .ics) de hasta maxCalendarSize.
func calendarAttachment(atts []model.Attachment) (model.Attachment, bool) {
	for _, a := range atts {
		mt := strings.ToLower(a.MIMEType)
		if mt != "text/calendar" && mt != "application/ics" && !strings.HasSuffix(strings.ToLower(a.Filename), ".ics") {
			continue
		}
		if a.Size <= maxCalendarSize {
			return a, true
		}
	}
	return model.Attachment{}, false
}

// SaveAttachment baja el adjunto index del mensaje y lo escribe en destPath
// (0644). Si el archivo existe lo reemplaza: el diálogo nativo de guardar ya
// pidió confirmación.
func (c *Core) SaveAttachment(ctx context.Context, messageID int64, index int, destPath string) error {
	_, data, err := c.attachmentBytes(ctx, messageID, index)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(destPath, data, 0o644); err != nil {
		return &UserError{Code: "io", Msg: "No pudimos guardar el archivo en esa ubicación.", Err: err}
	}
	return nil
}

// writeFileAtomic escribe en un temporal del mismo directorio y lo renombra,
// así un corte a mitad de camino no deja destPath a medio escribir.
func writeFileAtomic(destPath string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(destPath), ".postacontrol-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(perm)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, destPath)
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}

// MaxPreviewBytes es el tope de un adjunto para verlo en memoria en el visor.
const MaxPreviewBytes = 50 << 20

const msgTooBig = "Es muy grande para verlo acá."

// AttachmentData devuelve el contenido del adjunto index para mostrarlo en el
// visor. Corta por el tamaño estimado antes de bajar nada y vuelve a chequear
// con el tamaño real ya decodificado.
func (c *Core) AttachmentData(ctx context.Context, messageID int64, index int) (model.AttachmentData, error) {
	d, err := c.GetMessage(ctx, messageID)
	if err != nil {
		return model.AttachmentData{}, err
	}
	if index < 0 || index >= len(d.Attachments) {
		return model.AttachmentData{}, &UserError{Code: "not_found", Msg: msgNotFound}
	}
	if decodedEstimate(d.Attachments[index].Size) > MaxPreviewBytes {
		return model.AttachmentData{}, &UserError{Code: "too_big", Msg: msgTooBig}
	}
	att, data, err := c.attachmentBytes(ctx, messageID, index)
	if err != nil {
		return model.AttachmentData{}, err
	}
	if len(data) > MaxPreviewBytes {
		return model.AttachmentData{}, &UserError{Code: "too_big", Msg: msgTooBig}
	}
	return model.AttachmentData{Filename: att.Filename, MIMEType: att.MIMEType, Data: data}, nil
}

// decodedEstimate estima el tamaño decodificado de un adjunto a partir de su
// Size, que es el de la parte en el servidor. No sabemos su codificación: se
// supone base64 (decodificado ≈ 3/4), la usual en adjuntos. Si no lo era, el
// chequeo posterior con los bytes reales lo corta igual.
func decodedEstimate(size int64) int64 {
	return size / 4 * 3
}

// attachmentBytes baja y decodifica un adjunto. Lo usa SaveAttachment y el
// reenvío (Task 13). Funciona aunque el adjunto no tenga nombre.
func (c *Core) attachmentBytes(ctx context.Context, messageID int64, index int) (model.Attachment, []byte, error) {
	d, err := c.GetMessage(ctx, messageID)
	if err != nil {
		return model.Attachment{}, nil, err
	}
	if index < 0 || index >= len(d.Attachments) {
		return model.Attachment{}, nil, &UserError{Code: "not_found", Msg: msgNotFound}
	}
	att := d.Attachments[index]
	f, last, err := c.store.GetFolder(ctx, d.FolderID)
	if err != nil {
		return model.Attachment{}, nil, c.ctxOrUserError(ctx, err)
	}
	var data []byte
	err = c.withConn(ctx, d.AccountID, func(_ context.Context, conn *imapx.Conn) error {
		if err := selectChecked(conn, f, last, false); err != nil {
			return err
		}
		multipart := true
		if len(att.Part) == 1 && att.Part[0] == 1 { // ambiguo: hijo 1 o mensaje simple
			bs, err := conn.FetchStructure(d.UID)
			if err != nil {
				return err
			}
			_, multipart = bs.(*goimap.BodyStructureMultiPart)
		}
		hdr, body, err := fetchPart(conn, d.UID, att.Part, multipart)
		if err != nil {
			return err
		}
		data, err = mimex.DecodeBinary(hdr, body)
		if err != nil {
			return fmt.Errorf("decodificar adjunto: %w", err)
		}
		return nil
	})
	if err != nil {
		return model.Attachment{}, nil, err
	}
	return att, data, nil
}
