//go:build !windows

package update

import (
	"errors"
	"os/exec"
	"syscall"
)

// startDetached abre un programa en su propia sesión, para que siga cuando
// esta copia se cierre.
func startDetached(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}

func startSetup(string, string) error {
	return errors.New("update: el instalador de Windows solo corre en Windows")
}
