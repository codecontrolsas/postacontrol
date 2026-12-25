package update

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"postacontrol/core/model"
)

// startupDelays son las esperas antes de cada intento de la búsqueda del
// arranque. Los siguientes solo corren si falló el anterior: al iniciar con la
// sesión, la red puede tardar en estar lista.
var startupDelays = []time.Duration{4 * time.Second, 30 * time.Second, 2 * time.Minute, 5 * time.Minute}

// Installer instala un paquete en esta plataforma.
type Installer interface {
	// Platform es "rpm", "deb" o "windows".
	Platform() string
	// Asset es el nombre del paquete en el release.
	Asset(version string) string
	// Installed es la versión instalada según el sistema, o "" si no se sabe.
	Installed() string
	// Install deja instalada la versión del archivo.
	Install(file, version string) error
	// Relaunch deja en marcha la versión nueva, que espera a que esta copia
	// se cierre. Se llama justo antes de salir.
	Relaunch(file string) error
}

// Config son las dependencias del Updater.
type Config struct {
	// Installer es nil si esta copia no vino de un paquete.
	Installer Installer
	// Dir es la carpeta de las descargas; se vacía al arrancar.
	Dir string
	// Notify avisa cada cambio de estado. No tiene que llamar al Updater.
	Notify func(model.UpdateState)
	// Restart cierra la app: llama a before justo antes de salir (si devuelve
	// false no sale) y a blocked si la salida se canceló.
	Restart func(before func() bool, blocked func())

	// Para tests; vacíos usan los de verdad.
	Current string
	URL     string
	Client  *http.Client
}

// Updater lleva el estado de la actualización de la app.
type Updater struct {
	cfg Config

	mu    sync.Mutex
	state model.UpdateState
	rel   *release
	file  string
}

// New arma el Updater y borra lo que haya quedado de una descarga anterior.
func New(cfg Config) *Updater {
	if cfg.Current == "" {
		cfg.Current = Version
	}
	if cfg.URL == "" {
		cfg.URL = latestURL
	}
	if cfg.Client == nil {
		cfg.Client = http.DefaultClient
	}
	u := &Updater{cfg: cfg, state: model.UpdateState{Status: model.UpdateIdle, Current: cfg.Current}}
	if cfg.Installer != nil {
		u.state.Platform = cfg.Installer.Platform()
		// En Windows el instalador que abrió esta copia puede seguir en uso:
		// se borra en el próximo arranque.
		_ = os.RemoveAll(cfg.Dir)
	}
	return u
}

// State devuelve el estado actual.
func (u *Updater) State() model.UpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

// change modifica el estado y avisa. Con from, solo si el estado actual es uno
// de esos; devuelve si lo cambió. Avisa con el candado tomado para que los
// avisos salgan en orden.
func (u *Updater) change(fn func(s *model.UpdateState), from ...string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	ok := len(from) == 0
	for _, f := range from {
		ok = ok || u.state.Status == f
	}
	if !ok {
		return false
	}
	fn(&u.state)
	u.cfg.Notify(u.state)
	return true
}

func (u *Updater) fail(err error) {
	slog.Warn("actualización", "error", err, "causa", errors.Unwrap(err))
	u.change(func(s *model.UpdateState) {
		s.Status, s.Message, s.Progress = model.UpdateError, err.Error(), 0
	})
}

// Check busca una versión nueva. Si hay algo en curso, no hace nada.
func (u *Updater) Check(ctx context.Context) {
	if u.cfg.Installer == nil {
		return
	}
	if !u.change(func(s *model.UpdateState) {
		s.Status, s.Version, s.Notes, s.Message, s.Progress = model.UpdateChecking, "", "", "", 0
	}, model.UpdateIdle, model.UpdateCurrent, model.UpdateAvailable, model.UpdateError) {
		return
	}
	rel, err := fetchLatest(ctx, u.cfg.Client, u.cfg.URL, u.cfg.Current, u.cfg.Installer.Asset)
	u.mu.Lock()
	u.rel = rel
	u.mu.Unlock()
	if err != nil {
		u.fail(err)
		return
	}
	u.change(func(s *model.UpdateState) {
		s.CheckedAt = time.Now().Format(time.RFC3339)
		if rel == nil {
			s.Status = model.UpdateCurrent
			return
		}
		s.Status, s.Version, s.Notes = model.UpdateAvailable, rel.version, rel.notes
	})
}

// CheckAtStartup hace la búsqueda del arranque: una sola que salga bien, y
// ninguna más hasta que la app se vuelva a abrir.
func (u *Updater) CheckAtStartup(ctx context.Context) {
	if u.cfg.Installer == nil {
		return
	}
	for _, d := range startupDelays {
		select {
		case <-ctx.Done():
			return
		case <-time.After(d):
		}
		// Si ya se buscó desde Configuración, no hace falta.
		if st := u.State(); st.CheckedAt == "" {
			u.Check(ctx)
		}
		if u.State().CheckedAt != "" {
			return
		}
	}
}

// Install baja la versión encontrada, la instala y reinicia la app. Bloquea
// hasta terminar.
func (u *Updater) Install(ctx context.Context) {
	u.mu.Lock()
	rel := u.rel
	u.mu.Unlock()
	if rel == nil || !u.change(func(s *model.UpdateState) {
		s.Status, s.Message, s.Progress = model.UpdateDownloading, "", 0
	}, model.UpdateAvailable, model.UpdateError) {
		return
	}
	// Si ya se actualizó por fuera (dnf, apt), solo falta reiniciar.
	if u.cfg.Installer.Installed() != rel.version {
		file, err := download(ctx, u.cfg.Client, rel, u.cfg.Dir, func(pct int) {
			u.change(func(s *model.UpdateState) { s.Progress = pct })
		})
		if err != nil {
			u.fail(err)
			return
		}
		u.mu.Lock()
		u.file = file
		u.mu.Unlock()
		u.change(func(s *model.UpdateState) { s.Status = model.UpdateInstalling })
		if err := u.cfg.Installer.Install(file, rel.version); err != nil {
			u.fail(err)
			return
		}
	}
	u.change(func(s *model.UpdateState) { s.Status = model.UpdateReady })
	u.Restart()
}

// Restart cierra la app y abre la versión nueva. Si un redactor no puede
// guardar, la app sigue abierta y se puede volver a llamar.
func (u *Updater) Restart() {
	u.mu.Lock()
	ready, file := u.state.Status == model.UpdateReady, u.file
	u.mu.Unlock()
	if !ready {
		return
	}
	u.cfg.Restart(func() bool {
		if err := u.cfg.Installer.Relaunch(file); err != nil {
			slog.Warn("actualización: no se pudo abrir la versión nueva", "error", err)
			u.change(func(s *model.UpdateState) {
				s.Message = "No pudimos reiniciar la app. Salí desde el ícono de la bandeja y volvé a abrirla."
			})
			return false
		}
		return true
	}, func() {
		u.change(func(s *model.UpdateState) {
			s.Message = "Hay un borrador que no se pudo guardar. Revisalo y volvé a reiniciar."
		})
	})
}
