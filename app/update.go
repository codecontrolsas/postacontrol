package app

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"postacontrol/core/model"
	"postacontrol/core/update"
)

// EventUpdateChanged avisa que cambió el estado de la actualización de la
// app; data es un model.UpdateState.
const EventUpdateChanged = "app:update-changed"

// oldInstanceWait es cuánto espera la versión nueva a que cierre la vieja.
const oldInstanceWait = 30 * time.Second

// startUpdater arma la actualización y busca una versión nueva en segundo
// plano. ctx se corta al salir.
func (s *MailService) startUpdater(ctx context.Context, dataDir string) {
	s.lifetime = ctx
	s.updater = update.New(update.Config{
		Installer: update.Detect(),
		Dir:       filepath.Join(dataDir, "updates"),
		Notify:    func(st model.UpdateState) { s.app.Event.Emit(EventUpdateChanged, st) },
		Restart:   s.composes.QuitWith,
	})
	go s.updater.CheckAtStartup(ctx)
}

// UpdateState devuelve la versión instalada y el estado de la actualización.
func (s *MailService) UpdateState() model.UpdateState { return s.updater.State() }

// CheckUpdate busca una versión nueva y devuelve cómo quedó. Los errores van
// en el estado.
func (s *MailService) CheckUpdate(ctx context.Context) model.UpdateState {
	s.updater.Check(ctx)
	return s.updater.State()
}

// InstallUpdate baja e instala la versión nueva y reinicia la app. No espera:
// el avance llega por EventUpdateChanged. No usa el contexto de la llamada,
// que se corta al volver.
func (s *MailService) InstallUpdate() { go s.updater.Install(s.lifetime) }

// RestartForUpdate vuelve a intentar el reinicio que frenó un borrador.
func (s *MailService) RestartForUpdate() { go s.updater.Restart() }

// WaitForOldInstance espera a que cierre la copia que abrió a esta después de
// actualizarse (--after-update=<pid>): mientras siga abierta, esta sería una
// segunda instancia. La copia vieja es el proceso padre, así que terminó
// cuando el padre pasa a ser otro.
func WaitForOldInstance(args []string) {
	waitForParentExit(args, os.Getppid, oldInstanceWait)
}

func waitForParentExit(args []string, getppid func() int, timeout time.Duration) {
	for _, a := range args {
		v, ok := strings.CutPrefix(a, update.AfterUpdateFlag)
		if !ok {
			continue
		}
		pid, err := strconv.Atoi(v)
		if err != nil {
			return
		}
		for deadline := time.Now().Add(timeout); getppid() == pid && time.Now().Before(deadline); {
			time.Sleep(50 * time.Millisecond)
		}
		// Un respiro para que el bus de sesión suelte el nombre de la vieja.
		time.Sleep(300 * time.Millisecond)
		return
	}
}
