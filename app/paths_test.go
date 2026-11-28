package app

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// skipOnWindows: en Windows DataDir no mira XDG_DATA_HOME ni HOME.
func skipOnWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("DataDir usa LOCALAPPDATA en Windows (ver TestDataDirFor_*)")
	}
}

func TestDataDir_UsesXDG(t *testing.T) {
	skipOnWindows(t)
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	dir, err := DataDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(tmp, "postacontrol"), dir)
}

func TestDataDir_FallbackHome(t *testing.T) {
	skipOnWindows(t)
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", home)
	dir, err := DataDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, ".local", "share", "postacontrol"), dir)
}

func TestValidateExternalURL(t *testing.T) {
	for _, ok := range []string{"http://a.com", "https://a.com/x?y=1", "HTTPS://A.COM"} {
		assert.NoError(t, validateExternalURL(ok), ok)
	}
	for _, bad := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "ftp://a.com", "data:text/html,x", "a.com", "http://", "https:///x", "mailto:", "mailto:a@b.com"} {
		assert.Error(t, validateExternalURL(bad), bad)
	}
}

// env arma un getenv con valores fijos.
func env(vals map[string]string) func(string) string {
	return func(k string) string { return vals[k] }
}

func fixedHome(h string) func() (string, error) { return func() (string, error) { return h, nil } }

func TestDataDirFor_WindowsUsesLocalAppData(t *testing.T) {
	dir, err := dataDirFor("windows", env(map[string]string{
		"LOCALAPPDATA":  `C:\Users\ana\AppData\Local`,
		"XDG_DATA_HOME": "/no/se/usa",
	}), fixedHome(`C:\Users\ana`))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(`C:\Users\ana\AppData\Local`, "PostaControl"), dir)
}

func TestDataDirFor_WindowsWithoutLocalAppData(t *testing.T) {
	dir, err := dataDirFor("windows", env(nil), fixedHome(`C:\Users\ana`))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(`C:\Users\ana`, "AppData", "Local", "PostaControl"), dir)
}

func TestDataDirFor_LinuxIgnoresLocalAppData(t *testing.T) {
	dir, err := dataDirFor("linux", env(map[string]string{"LOCALAPPDATA": "/x"}), fixedHome("/home/ana"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/home/ana", ".local", "share", "postacontrol"), dir)
}

func TestWebviewDataDir(t *testing.T) {
	skipOnWindows(t)
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	assert.Equal(t, filepath.Join(tmp, "postacontrol", "webview"), WebviewDataDir())
}
