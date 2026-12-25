package imapx

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/textproto"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
)

// ErrNoMessage: el UID ya no existe en la carpeta del servidor.
var ErrNoMessage = errors.New("imapx: mensaje inexistente")

type RemoteHeader struct {
	UID            uint32
	Flags          []imap.Flag
	Date           time.Time // INTERNALDATE; si falta, la fecha del ENVELOPE
	Size           int64
	Envelope       *imap.Envelope
	References     []string
	HasAttachments bool
}

// AllUIDs devuelve los UID de la carpeta seleccionada (UID SEARCH ALL), en
// orden ascendente.
func (c *Conn) AllUIDs() ([]uint32, error) {
	defer c.busy()()
	data, err := c.c.UIDSearch(&imap.SearchCriteria{}, nil).Wait()
	if err != nil {
		return nil, opErr("UID SEARCH", err)
	}
	uids := data.AllUIDs()
	out := make([]uint32, len(uids))
	for i, u := range uids {
		out[i] = uint32(u)
	}
	// El servidor debería devolverlos ordenados, pero no lo damos por sentado.
	slices.Sort(out)
	return out, nil
}

// FetchHeaders pide UID, FLAGS, ENVELOPE, INTERNALDATE, RFC822.SIZE,
// BODYSTRUCTURE y la cabecera References de cada UID.
func (c *Conn) FetchHeaders(uids []uint32) ([]RemoteHeader, error) {
	defer c.busy()()
	if len(uids) == 0 {
		return []RemoteHeader{}, nil
	}
	refs := &imap.FetchItemBodySection{
		Specifier:    imap.PartSpecifierHeader,
		HeaderFields: []string{"References"},
		Peek:         true,
	}
	msgs, err := c.c.Fetch(toUIDs(uids), &imap.FetchOptions{
		UID: true, Flags: true, Envelope: true, InternalDate: true, RFC822Size: true,
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
		BodySection:   []*imap.FetchItemBodySection{refs},
	}).Collect()
	if err != nil {
		return nil, opErr("UID FETCH headers", err)
	}
	out := make([]RemoteHeader, 0, len(msgs))
	for _, m := range msgs {
		h := RemoteHeader{
			UID:            uint32(m.UID),
			Flags:          m.Flags,
			Date:           m.InternalDate,
			Size:           m.RFC822Size,
			Envelope:       m.Envelope,
			References:     []string{},
			HasAttachments: hasAttachments(m.BodyStructure),
		}
		if h.Date.IsZero() && m.Envelope != nil {
			h.Date = m.Envelope.Date
		}
		for _, bs := range m.BodySection {
			h.References = parseReferences(bs.Bytes)
		}
		out = append(out, h)
	}
	return out, nil
}

func parseReferences(raw []byte) []string {
	if len(raw) == 0 {
		return []string{}
	}
	hdr, _ := textproto.NewReader(bufio.NewReader(bytes.NewReader(raw))).ReadMIMEHeader()
	return append([]string{}, strings.Fields(strings.Join(hdr.Values("References"), " "))...)
}

func hasAttachments(bs imap.BodyStructure) bool {
	if bs == nil {
		return false
	}
	found := false
	bs.Walk(func(_ []int, p imap.BodyStructure) bool {
		sp, ok := p.(*imap.BodyStructureSinglePart)
		if !ok {
			return true
		}
		if d := sp.Disposition(); d != nil && strings.EqualFold(d.Value, "attachment") {
			found = true
		} else if !strings.HasPrefix(sp.MediaType(), "text/") && sp.Filename() != "" {
			found = true
		}
		return true
	})
	return found
}

// FetchFlags devuelve los flags actuales de cada UID.
func (c *Conn) FetchFlags(uids []uint32) (map[uint32][]imap.Flag, error) {
	defer c.busy()()
	out := make(map[uint32][]imap.Flag, len(uids))
	if len(uids) == 0 {
		return out, nil
	}
	msgs, err := c.c.Fetch(toUIDs(uids), &imap.FetchOptions{UID: true, Flags: true}).Collect()
	if err != nil {
		return nil, opErr("UID FETCH flags", err)
	}
	for _, m := range msgs {
		out[uint32(m.UID)] = m.Flags
	}
	return out, nil
}

// FetchStructure devuelve la BODYSTRUCTURE del mensaje.
func (c *Conn) FetchStructure(uid uint32) (imap.BodyStructure, error) {
	defer c.busy()()
	msgs, err := c.c.Fetch(toUIDs([]uint32{uid}), &imap.FetchOptions{
		UID: true, BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
	}).Collect()
	if err != nil {
		return nil, opErr("UID FETCH bodystructure", err)
	}
	if len(msgs) == 0 || msgs[0].BodyStructure == nil {
		return nil, fmt.Errorf("%w: UID %d", ErrNoMessage, uid)
	}
	return msgs[0].BodyStructure, nil
}

// errMissingPart: el servidor contestó sin una de las partes pedidas.
var errMissingPart = errors.New("imapx: el servidor no devolvió la parte pedida")

// PartData es una parte bajada: su cabecera MIME y su cuerpo sin decodificar.
type PartData struct {
	Header, Body []byte
}

// FetchPart baja la cabecera MIME y el cuerpo (sin decodificar) de una parte,
// sin marcar el mensaje como leído. Con part vacío baja HEADER y TEXT del
// mensaje completo.
func (c *Conn) FetchPart(uid uint32, part []int) (mimeHeader []byte, body []byte, err error) {
	defer c.busy()()
	ps, err := c.FetchParts(uid, [][]int{part})
	if err != nil {
		return nil, nil, err
	}
	return ps[0].Header, ps[0].Body, nil
}

// FetchParts es FetchPart para varias partes en un solo FETCH: una ida y
// vuelta al servidor en vez de una por parte. Devuelve los datos en el orden
// de parts.
func (c *Conn) FetchParts(uid uint32, parts [][]int) ([]PartData, error) {
	defer c.busy()()
	if len(parts) == 0 {
		return []PartData{}, nil
	}
	secs := make([]*imap.FetchItemBodySection, 0, 2*len(parts))
	for _, part := range parts {
		hdrSpec, bodySpec := partSpecs(part)
		secs = append(secs,
			&imap.FetchItemBodySection{Specifier: hdrSpec, Part: part, Peek: true},
			&imap.FetchItemBodySection{Specifier: bodySpec, Part: part, Peek: true})
	}
	msgs, err := c.c.Fetch(toUIDs([]uint32{uid}), &imap.FetchOptions{UID: true, BodySection: secs}).Collect()
	if err != nil {
		return nil, opErr(fmt.Sprintf("UID FETCH partes %v", parts), err)
	}
	if len(msgs) == 0 {
		return nil, fmt.Errorf("%w: UID %d", ErrNoMessage, uid)
	}
	out := make([]PartData, len(parts))
	for i, part := range parts {
		hdrSpec, bodySpec := partSpecs(part)
		out[i].Header = []byte{}
		gotBody := false
		for _, s := range msgs[0].BodySection {
			if !slices.Equal(s.Section.Part, part) {
				continue
			}
			switch s.Section.Specifier {
			case hdrSpec:
				if s.Bytes != nil {
					out[i].Header = s.Bytes
				}
			case bodySpec:
				out[i].Body, gotBody = s.Bytes, true
			}
		}
		if !gotBody {
			return nil, fmt.Errorf("%w: %v", errMissingPart, part)
		}
	}
	return out, nil
}

// partSpecs dice qué secciones son la cabecera y el cuerpo de part (vacío = el
// mensaje completo).
func partSpecs(part []int) (header, body imap.PartSpecifier) {
	if len(part) == 0 {
		return imap.PartSpecifierHeader, imap.PartSpecifierText
	}
	return imap.PartSpecifierMIME, imap.PartSpecifierNone
}

// FetchHeaderFields baja solo esos encabezados del mensaje, sin marcarlo leído
// (BODY.PEEK[HEADER.FIELDS (...)]). Devuelve el bloque de encabezados tal
// como viene, vacío si el mensaje no tiene ninguno.
func (c *Conn) FetchHeaderFields(uid uint32, fields ...string) ([]byte, error) {
	defer c.busy()()
	sec := &imap.FetchItemBodySection{Specifier: imap.PartSpecifierHeader, HeaderFields: fields, Peek: true}
	msgs, err := c.c.Fetch(toUIDs([]uint32{uid}), &imap.FetchOptions{
		UID: true, BodySection: []*imap.FetchItemBodySection{sec},
	}).Collect()
	if err != nil {
		return nil, opErr("UID FETCH encabezados", err)
	}
	if len(msgs) == 0 {
		return nil, fmt.Errorf("%w: UID %d", ErrNoMessage, uid)
	}
	for _, s := range msgs[0].BodySection {
		if s.Section.Specifier == imap.PartSpecifierHeader {
			return s.Bytes, nil
		}
	}
	return []byte{}, nil
}

// FetchRaw baja el mensaje entero, tal como está en el servidor, sin marcarlo
// leído (BODY.PEEK[]).
func (c *Conn) FetchRaw(uid uint32) ([]byte, error) {
	defer c.busy()()
	sec := &imap.FetchItemBodySection{Peek: true}
	msgs, err := c.c.Fetch(toUIDs([]uint32{uid}), &imap.FetchOptions{
		UID: true, BodySection: []*imap.FetchItemBodySection{sec},
	}).Collect()
	if err != nil {
		return nil, opErr("UID FETCH mensaje", err)
	}
	if len(msgs) == 0 {
		return nil, fmt.Errorf("%w: UID %d", ErrNoMessage, uid)
	}
	for _, s := range msgs[0].BodySection {
		return s.Bytes, nil
	}
	return nil, errors.New("imapx: el servidor no devolvió el mensaje")
}
