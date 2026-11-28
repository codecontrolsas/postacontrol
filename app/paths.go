// Package app es la cáscara Wails: expone el núcleo de correo al frontend.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// DataDir devuelve el directorio de datos. En Linux, $XDG_DATA_HOME/postacontrol
// o ~/.local/share/postacontrol; en Windows, %LOCALAPPDATA%\PostaControl.
func DataDir() (string, error) {
	return dataDirFor(runtime.GOOS, os.Getenv, os.UserHomeDir)
}

func dataDirFor(goos string, getenv func(string) string, home func() (string, error)) (string, error) {
	if goos == "windows" {
		// Local y no Roaming: la base y los correos bajados no deben viajar
		// con el perfil de un dominio.
		if x := getenv("LOCALAPPDATA"); x != "" {
			return filepath.Join(x, "PostaControl"), nil
		}
	} else if x := getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "postacontrol"), nil
	}
	h, err := home()
	if err != nil {
		return "", fmt.Errorf("app: no se pudo ubicar el directorio personal: %w", err)
	}
	if goos == "windows" {
		return filepath.Join(h, "AppData", "Local", "PostaControl"), nil
	}
	return filepath.Join(h, ".local", "share", "postacontrol"), nil
}

// WebviewDataDir es la carpeta de datos de WebView2 (Windows): dentro de la
// de la app y no en %APPDATA%\postacontrol.exe, que viaja con el perfil. ""
// si no se puede ubicar (WebView2 usa entonces la suya). En Linux no se usa.
func WebviewDataDir() string {
	dir, err := DataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "webview")
}
