package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSuggestedFilename(t *testing.T) {
	assert.Equal(t, "adjunto", suggestedFilename(""))
	assert.Equal(t, "factura.pdf", suggestedFilename("factura.pdf"))
}

func TestSuggestedFilenameFor_Linux(t *testing.T) {
	for in, want := range map[string]string{
		"":                   "adjunto",
		"factura.pdf":        "factura.pdf",
		"informe: marzo.pdf": "informe: marzo.pdf", // en Linux es un nombre válido
		"CON.txt":            "CON.txt",
		"a/b.pdf":            "a_b.pdf",
		"a\x00b.pdf":         "a_b.pdf",
		".":                  "adjunto",
		"..":                 "adjunto",
	} {
		assert.Equal(t, want, suggestedFilenameFor("linux", in), "%q", in)
	}
}

func TestSuggestedFilenameFor_Windows(t *testing.T) {
	for in, want := range map[string]string{
		"":                      "adjunto",
		"factura.pdf":           "factura.pdf",
		"informe: marzo.pdf":    "informe_ marzo.pdf",
		`a<b>c"d|e?f*g\h/i.pdf`: "a_b_c_d_e_f_g_h_i.pdf",
		"tab\tx.pdf":            "tab_x.pdf",
		"informe. ":             "informe",
		"CON":                   "_CON",
		"con.txt":               "_con.txt",
		"COM1.pdf":              "_COM1.pdf",
		"lpt9":                  "_lpt9",
		"CONSOLA.txt":           "CONSOLA.txt",
		"...":                   "adjunto",
		"ñandú.pdf":             "ñandú.pdf",
	} {
		assert.Equal(t, want, suggestedFilenameFor("windows", in), "%q", in)
	}
}
