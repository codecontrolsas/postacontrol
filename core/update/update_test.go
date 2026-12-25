package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"postacontrol/core/model"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v0.11.0", "0.10.1", true},
		{"v0.10.0", "0.9.9", true},
		{"v1.0.0", "0.99.99", true},
		{"v0.10.1", "0.10.1", false},
		{"v0.10.0", "0.10.1", false},
		{"v0.11.0-rc1", "0.10.1", false},
		{"cualquiera", "0.10.1", false},
		{"v0.11.0", "dev", false},
	} {
		assert.Equal(t, c.want, newer(c.a, c.b), "%s > %s", c.a, c.b)
	}
}

type fakeInstaller struct {
	installed  string
	installErr error
	launchErr  error
	installs   int
	relaunched []string
}

func (f *fakeInstaller) Platform() string      { return "rpm" }
func (f *fakeInstaller) Asset(v string) string { return "postacontrol-" + v + "-1.x86_64.rpm" }
func (f *fakeInstaller) Installed() string     { return f.installed }
func (f *fakeInstaller) Relaunch(p string) error {
	f.relaunched = append(f.relaunched, p)
	return f.launchErr
}
func (f *fakeInstaller) Install(file, version string) error {
	f.installs++
	if f.installErr != nil {
		return f.installErr
	}
	if _, err := os.Stat(file); err != nil {
		return err
	}
	f.installed = version
	return nil
}

// fakeGitHub publica un release; los campos permiten romperlo.
type fakeGitHub struct {
	*httptest.Server
	tag    string
	pkg    []byte
	sums   string
	assets []string
	status atomic.Int32
	hits   atomic.Int32
}

func newGitHub(t *testing.T) *fakeGitHub {
	g := &fakeGitHub{tag: "v0.11.0", pkg: []byte(strings.Repeat("paquete", 50_000))}
	name := "postacontrol-0.11.0-1.x86_64.rpm"
	sum := sha256.Sum256(g.pkg)
	g.sums = hex.EncodeToString(sum[:]) + "  " + name + "\n"
	g.assets = []string{name, sumsName}
	g.status.Store(http.StatusOK)
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		g.hits.Add(1)
		w.WriteHeader(int(g.status.Load()))
		var as []asset
		for _, n := range g.assets {
			as = append(as, asset{Name: n, URL: g.URL + "/dl/" + n, Size: int64(len(g.pkg))})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": g.tag, "body": "- Algo nuevo", "assets": as})
	})
	mux.HandleFunc("/dl/"+sumsName, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(g.sums)) })
	mux.HandleFunc("/dl/"+name, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(g.pkg) })
	g.Server = httptest.NewServer(mux)
	t.Cleanup(g.Close)
	return g
}

type harness struct {
	u      *Updater
	in     *fakeInstaller
	states []model.UpdateState
	exits  int
	block  bool
	dir    string
}

func newHarness(t *testing.T, g *fakeGitHub) *harness {
	h := &harness{in: &fakeInstaller{installed: "0.10.1"}, dir: filepath.Join(t.TempDir(), "updates")}
	h.u = New(Config{
		Installer: h.in, Dir: h.dir, Current: "0.10.1", URL: g.URL + "/latest",
		Notify: func(s model.UpdateState) { h.states = append(h.states, s) },
		Restart: func(before func() bool, blocked func()) {
			if h.block {
				blocked()
			} else if before() {
				h.exits++
			}
		},
	})
	return h
}

func (h *harness) statuses() []string {
	var out []string
	for _, s := range h.states {
		if len(out) == 0 || out[len(out)-1] != s.Status {
			out = append(out, s.Status)
		}
	}
	return out
}

func TestCheckAndInstall(t *testing.T) {
	h := newHarness(t, newGitHub(t))
	h.u.Check(t.Context())
	st := h.u.State()
	assert.Equal(t, model.UpdateAvailable, st.Status)
	assert.Equal(t, "0.11.0", st.Version)
	assert.Equal(t, "- Algo nuevo", st.Notes)
	assert.NotEmpty(t, st.CheckedAt)

	h.u.Install(t.Context())
	assert.Equal(t, []string{"checking", "available", "downloading", "installing", "ready"}, h.statuses())
	assert.Equal(t, 100, h.u.State().Progress)
	assert.Equal(t, 1, h.exits)
	assert.Len(t, h.in.relaunched, 1)
}

func TestCheckUpToDate(t *testing.T) {
	g := newGitHub(t)
	for name, prepare := range map[string]func(){
		"misma versión":      func() { g.tag = "v0.10.1" },
		"falta el paquete":   func() { g.tag = "v0.11.0"; g.assets = []string{sumsName} },
		"falta SHA256SUMS":   func() { g.assets = []string{"postacontrol-0.11.0-1.x86_64.rpm"} },
		"todavía no hay 404": func() { g.status.Store(http.StatusNotFound) },
	} {
		prepare()
		h := newHarness(t, g)
		h.u.Check(t.Context())
		assert.Equal(t, model.UpdateCurrent, h.u.State().Status, name)
		g.assets = []string{"postacontrol-0.11.0-1.x86_64.rpm", sumsName}
		g.status.Store(http.StatusOK)
	}
}

func TestCheckErrorsAndRetry(t *testing.T) {
	g := newGitHub(t)
	h := newHarness(t, g)
	g.status.Store(http.StatusForbidden)
	h.u.Check(t.Context())
	assert.Equal(t, model.UpdateError, h.u.State().Status)
	assert.Contains(t, h.u.State().Message, "demasiadas consultas")
	assert.Empty(t, h.u.State().Version, "sin versión, la interfaz no muestra el aviso")

	g.status.Store(http.StatusOK)
	h.u.Check(t.Context())
	assert.Equal(t, model.UpdateAvailable, h.u.State().Status)
	assert.Empty(t, h.u.State().Message)
}

func TestInstallRejectsBadDownload(t *testing.T) {
	for name, breakIt := range map[string]func(*fakeGitHub){
		"contenido cambiado": func(g *fakeGitHub) { g.pkg = append([]byte("x"), g.pkg...) },
		"sin su hash":        func(g *fakeGitHub) { g.sums = strings.Repeat("a", 64) + "  otro.rpm\n" },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub(t)
			breakIt(g)
			h := newHarness(t, g)
			h.u.Check(t.Context())
			h.u.Install(t.Context())
			assert.Equal(t, model.UpdateError, h.u.State().Status)
			assert.Equal(t, "0.11.0", h.u.State().Version, "se puede reintentar")
			assert.Zero(t, h.in.installs)
			assert.Zero(t, h.exits)
			files, _ := os.ReadDir(h.dir)
			assert.Empty(t, files)
		})
	}
}

func TestInstallFailureCanBeRetried(t *testing.T) {
	h := newHarness(t, newGitHub(t))
	h.u.Check(t.Context())
	h.in.installErr = failure("se canceló", nil)
	h.u.Install(t.Context())
	assert.Equal(t, "se canceló", h.u.State().Message)
	h.in.installErr = nil
	h.u.Install(t.Context())
	assert.Equal(t, model.UpdateReady, h.u.State().Status)
	assert.Equal(t, 1, h.exits)
}

func TestInstallSkipsWhenAlreadyInstalled(t *testing.T) {
	h := newHarness(t, newGitHub(t))
	h.u.Check(t.Context())
	h.in.installed = "0.11.0"
	h.u.Install(t.Context())
	assert.Zero(t, h.in.installs)
	assert.Equal(t, 1, h.exits)
}

func TestRestartBlockedByDraft(t *testing.T) {
	h := newHarness(t, newGitHub(t))
	h.block = true
	h.u.Check(t.Context())
	h.u.Install(t.Context())
	assert.Equal(t, model.UpdateReady, h.u.State().Status)
	assert.Contains(t, h.u.State().Message, "borrador")
	assert.Empty(t, h.in.relaunched)

	h.block = false
	h.u.Restart()
	assert.Equal(t, 1, h.exits)
}

func TestRestartStaysOpenIfRelaunchFails(t *testing.T) {
	h := newHarness(t, newGitHub(t))
	h.in.launchErr = errors.New("no")
	h.u.Check(t.Context())
	h.u.Install(t.Context())
	assert.Zero(t, h.exits)
	assert.Equal(t, model.UpdateReady, h.u.State().Status)
	assert.NotEmpty(t, h.u.State().Message)
}

func TestWithoutPackageNeverChecks(t *testing.T) {
	g := newGitHub(t)
	u := New(Config{URL: g.URL + "/latest", Notify: func(model.UpdateState) { t.Error("no debía avisar") }})
	u.Check(t.Context())
	u.CheckAtStartup(t.Context())
	u.Install(t.Context())
	u.Restart()
	assert.Zero(t, g.hits.Load())
	assert.Empty(t, u.State().Platform)
}

func TestCheckAtStartup(t *testing.T) {
	old := startupDelays
	startupDelays = []time.Duration{0, 0, 0}
	t.Cleanup(func() { startupDelays = old })

	g := newGitHub(t)
	newHarness(t, g).u.CheckAtStartup(t.Context())
	assert.EqualValues(t, 1, g.hits.Load(), "con respuesta, busca una sola vez")

	g.hits.Store(0)
	g.status.Store(http.StatusBadGateway)
	newHarness(t, g).u.CheckAtStartup(t.Context())
	assert.EqualValues(t, 3, g.hits.Load(), "sin respuesta, reintenta y se rinde")

	startupDelays = []time.Duration{time.Hour}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	g.hits.Store(0)
	newHarness(t, g).u.CheckAtStartup(ctx)
	assert.Zero(t, g.hits.Load())
}

func TestDetectLinux(t *testing.T) {
	const exe = "/usr/bin/postacontrol"
	rpm := func(name string, _ ...string) ([]byte, error) {
		if name == "rpm" {
			return []byte("postacontrol"), nil
		}
		return nil, exec.ErrNotFound
	}
	deb := func(name string, _ ...string) ([]byte, error) {
		if name == "dpkg-query" {
			return []byte("postacontrol: " + exe + "\n"), nil
		}
		return nil, exec.ErrNotFound
	}
	none := func(string, ...string) ([]byte, error) { return nil, exec.ErrNotFound }

	in := detectLinux(exe, rpm)
	require.NotNil(t, in)
	assert.Equal(t, "rpm", in.Platform())
	assert.Equal(t, "postacontrol-0.11.0-1.x86_64.rpm", in.Asset("0.11.0"))
	in = detectLinux(exe, deb)
	require.NotNil(t, in)
	assert.Equal(t, "deb", in.Platform())
	assert.Equal(t, "postacontrol_0.11.0_amd64.deb", in.Asset("0.11.0"))
	assert.Nil(t, detectLinux(exe, none))
	assert.Nil(t, detectLinux("/home/u/.local/bin/postacontrol", rpm))
}

func TestLinuxInstall(t *testing.T) {
	for _, c := range []struct {
		name, platform, after string
		runErr                error
		wantCmd, wantErr      string
	}{
		{"rpm", "rpm", "0.11.0", nil, "pkexec dnf install -y ", ""},
		{"deb", "deb", "0.11.0-1", nil, "pkexec apt-get install -y ", ""},
		{"instaló aunque salió con error", "rpm", "0.11.0", errors.New("exit 1"), "pkexec dnf", ""},
		{"no instaló", "rpm", "0.10.1", errors.New("exit 1"), "pkexec dnf", "No se pudo instalar"},
		{"sin pkexec", "rpm", "0.10.1", exec.ErrNotFound, "pkexec dnf", "Falta pkexec"},
	} {
		t.Run(c.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "paquete")
			require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
			var got string
			l := &linuxInstaller{platform: c.platform, run: func(name string, args ...string) ([]byte, error) {
				if name == "pkexec" {
					got = name + " " + strings.Join(args, " ")
					return nil, c.runErr
				}
				return []byte(c.after), nil
			}}
			err := l.Install(file, "0.11.0")
			assert.Contains(t, got, c.wantCmd)
			assert.Contains(t, got, file)
			if c.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, c.wantErr)
			}
			assert.NoFileExists(t, file)
		})
	}
}

func TestDetectWindows(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "PostaControl")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	exe := filepath.Join(dir, "postacontrol.exe")
	none := func(string) string { return "" }
	assert.Nil(t, detectWindows(exe, none), "sin desinstalador no vino del instalador")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "uninstall.exe"), nil, 0o600))
	in := detectWindows(exe, none)
	require.NotNil(t, in)
	assert.Equal(t, "postacontrol-0.11.0-amd64-setup.exe", in.Asset("0.11.0"))
	assert.Nil(t, detectWindows(exe, func(k string) string {
		if k == "ProgramFiles" {
			return filepath.Dir(dir)
		}
		return ""
	}), "una instalación para todos no se toca")
}
