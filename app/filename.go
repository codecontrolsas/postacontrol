package app

import (
	"runtime"
	"strings"
)

// suggestedFilename es el nombre que propone el diálogo "Guardar como" para
// un adjunto: el del correo, con lo que el sistema no acepta reemplazado.
func suggestedFilename(name string) string {
	return suggestedFilenameFor(runtime.GOOS, name)
}

// windowsInvalid son los caracteres que Windows no acepta en un nombre.
const windowsInvalid = `<>:"\|?*`

// suggestedFilenameFor limpia el nombre según el sistema. En todos cambia "/"
// y el carácter nulo por "_". En Windows además los caracteres prohibidos y
// los de control, saca los puntos y espacios del final y antepone "_" a los
// nombres reservados (CON, NUL, COM1…). Si no queda nada, "adjunto".
func suggestedFilenameFor(goos, name string) string {
	win := goos == "windows"
	var b strings.Builder
	for _, r := range name {
		if r == '/' || r == 0 || (win && (r < 0x20 || strings.ContainsRune(windowsInvalid, r))) {
			r = '_'
		}
		b.WriteRune(r)
	}
	out := b.String()
	if win {
		out = strings.TrimRight(out, ". ")
		if windowsReserved(out) {
			out = "_" + out
		}
	}
	if out == "" || out == "." || out == ".." {
		return "adjunto"
	}
	return out
}

// windowsReserved dice si el nombre (sin la extensión) es un dispositivo de
// Windows, que no se puede usar como archivo aunque lleve extensión.
func windowsReserved(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	switch strings.ToUpper(base) {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(base) == 4 {
		p := strings.ToUpper(base[:3])
		return (p == "COM" || p == "LPT") && base[3] >= '1' && base[3] <= '9'
	}
	return false
}
