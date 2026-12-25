package update

import (
	"os/exec"
	"syscall"
)

func startDetached(exe string, args ...string) error {
	return exec.Command(exe, args...).Start()
}

// startSetup corre el instalador en silencio. NSIS exige que /D= sea el
// último argumento y vaya sin comillas aunque tenga espacios: por eso se arma
// la línea de comandos a mano.
func startSetup(file, dir string) error {
	cmd := exec.Command(file)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + file + `" /S /UPDATE /D=` + dir}
	return cmd.Start()
}
