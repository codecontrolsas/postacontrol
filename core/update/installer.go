package update

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// AfterUpdateFlag es el argumento con que se abre la versión nueva en Linux;
// lleva el pid de la copia vieja, a la que hay que esperar.
const AfterUpdateFlag = "--after-update="

const packageName = "postacontrol"

// runFunc corre un comando y devuelve su salida estándar.
type runFunc func(name string, args ...string) ([]byte, error)

func runCommand(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

// Detect devuelve el instalador de esta copia, o nil si no vino de un paquete
// (desarrollo, ~/.local/bin) o no hay paquetes para esta arquitectura.
func Detect() Installer {
	exe, err := os.Executable()
	if err != nil || runtime.GOARCH != "amd64" {
		return nil
	}
	switch runtime.GOOS {
	case "linux":
		if in := detectLinux(exe, runCommand); in != nil {
			return in
		}
	case "windows":
		if in := detectWindows(exe, os.Getenv); in != nil {
			return in
		}
	}
	return nil
}

type linuxInstaller struct {
	platform string
	exe      string
	run      runFunc
}

func detectLinux(exe string, run runFunc) *linuxInstaller {
	if exe != "/usr/bin/"+packageName {
		return nil
	}
	if out, err := run("rpm", "-qf", "--queryformat", "%{NAME}", exe); err == nil && string(out) == packageName {
		return &linuxInstaller{platform: "rpm", exe: exe, run: run}
	}
	if out, err := run("dpkg-query", "-S", exe); err == nil && strings.HasPrefix(string(out), packageName+":") {
		return &linuxInstaller{platform: "deb", exe: exe, run: run}
	}
	return nil
}

func (l *linuxInstaller) Platform() string { return l.platform }

func (l *linuxInstaller) Asset(version string) string {
	if l.platform == "rpm" {
		return fmt.Sprintf("postacontrol-%s-1.x86_64.rpm", version)
	}
	return fmt.Sprintf("postacontrol_%s_amd64.deb", version)
}

func (l *linuxInstaller) Installed() string {
	var out []byte
	var err error
	if l.platform == "rpm" {
		out, err = l.run("rpm", "-q", "--queryformat", "%{VERSION}", packageName)
	} else {
		out, err = l.run("dpkg-query", "-W", "-f=${Version}", packageName)
	}
	if err != nil {
		return ""
	}
	// El .deb lleva la revisión del paquete: "0.11.0-1".
	v, _, _ := strings.Cut(strings.TrimSpace(string(out)), "-")
	return v
}

// Install pide la contraseña con pkexec e instala el paquete. dnf y apt
// pueden terminar con error habiendo instalado igual, así que decide la
// versión que quedó y no el código de salida.
func (l *linuxInstaller) Install(file, version string) error {
	defer os.Remove(file)
	args := []string{"dnf", "install", "-y", file}
	if l.platform == "deb" {
		args = []string{"apt-get", "install", "-y", file}
	}
	_, err := l.run("pkexec", args...)
	if l.Installed() == version {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return failure("Falta pkexec (polkit) para instalar con permisos de administrador.", err)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		// 126: se cerró el pedido de contraseña; 127: no se autorizó.
		if code := exit.ExitCode(); code == 126 || code == 127 {
			return failure("No se instaló porque se canceló o no se autorizó el pedido de contraseña.", err)
		}
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
	}
	return failure("No se pudo instalar la versión nueva. Puede haber otra instalación en curso: esperá un momento y probá de nuevo.", err)
}

func (l *linuxInstaller) Relaunch(string) error {
	return startDetached(l.exe, fmt.Sprintf("%s%d", AfterUpdateFlag, os.Getpid()))
}

// windowsInstaller usa el instalador NSIS en silencio. Recién se puede
// reemplazar el .exe con la app cerrada: Install no hace nada y Relaunch deja
// corriendo el instalador, que espera el cierre, instala y abre la app.
type windowsInstaller struct{ dir string }

func detectWindows(exe string, getenv func(string) string) *windowsInstaller {
	dir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(dir, "uninstall.exe")); err != nil {
		return nil
	}
	// Una instalación para todos los usuarios (Program Files) no se puede
	// reemplazar con el instalador por usuario que se publica.
	for _, k := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if pf := getenv(k); pf != "" && strings.HasPrefix(strings.ToLower(dir), strings.ToLower(pf)+string(filepath.Separator)) {
			return nil
		}
	}
	return &windowsInstaller{dir: dir}
}

func (w *windowsInstaller) Platform() string { return "windows" }
func (w *windowsInstaller) Asset(version string) string {
	return fmt.Sprintf("postacontrol-%s-amd64-setup.exe", version)
}
func (w *windowsInstaller) Installed() string            { return "" }
func (w *windowsInstaller) Install(string, string) error { return nil }
func (w *windowsInstaller) Relaunch(file string) error   { return startSetup(file, w.dir) }
