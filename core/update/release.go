// Package update busca, baja, verifica e instala las versiones nuevas de la
// app, que se publican como releases de GitHub.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Version es la versión que está corriendo. La ponen los Taskfile al compilar
// (-ldflags "-X postacontrol/core/update.Version=X.Y.Z").
var Version = "0.0.0"

const (
	latestURL = "https://api.github.com/repos/codecontrolsas/postacontrol/releases/latest"
	sumsName  = "SHA256SUMS"
	userAgent = "PostaControl"

	checkTimeout = 20 * time.Second
	// stallTimeout corta una descarga que dejó de recibir datos.
	stallTimeout = time.Minute

	maxReleaseJSON = 4 << 20
	maxSums        = 1 << 20
)

// userError es un error con un mensaje en español para mostrar.
type userError struct {
	msg string
	err error
}

func (e *userError) Error() string { return e.msg }
func (e *userError) Unwrap() error { return e.err }

func failure(msg string, err error) error { return &userError{msg: msg, err: err} }

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type release struct {
	version string
	notes   string
	pkg     asset
	sums    asset
}

var versionRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// parseVersion lee "vX.Y.Z" o "X.Y.Z"; lo demás (previas, "dev") no vale.
func parseVersion(s string) (v [3]int, ok bool) {
	m := versionRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return v, false
	}
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// newer dice si a es posterior a b. Una versión que no se entiende no lo es.
func newer(a, b string) bool {
	va, oka := parseVersion(a)
	vb, okb := parseVersion(b)
	if !oka || !okb {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func get(ctx context.Context, client *http.Client, url, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	return client.Do(req)
}

// fetchLatest devuelve la última versión publicada si es más nueva que
// current y ya tiene el paquete de esta plataforma; si no, nil.
func fetchLatest(ctx context.Context, client *http.Client, url, current string, assetName func(version string) string) (*release, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	res, err := get(ctx, client, url, "application/vnd.github+json")
	if err != nil {
		return nil, failure("No pudimos conectarnos para buscar actualizaciones. Revisá tu conexión.", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, nil // todavía no hay versiones publicadas
	case http.StatusForbidden, http.StatusTooManyRequests:
		return nil, failure("GitHub recibió demasiadas consultas desde tu red. Probá de nuevo en un rato.", nil)
	default:
		return nil, failure(fmt.Sprintf("GitHub respondió con un error (%d). Probá de nuevo más tarde.", res.StatusCode), nil)
	}
	var body struct {
		Tag    string  `json:"tag_name"`
		Notes  string  `json:"body"`
		Assets []asset `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxReleaseJSON)).Decode(&body); err != nil {
		return nil, failure("No pudimos leer la respuesta de GitHub. Probá de nuevo más tarde.", err)
	}
	if !newer(body.Tag, current) {
		return nil, nil
	}
	rel := &release{version: strings.TrimPrefix(strings.TrimSpace(body.Tag), "v"), notes: strings.TrimSpace(body.Notes)}
	want := assetName(rel.version)
	for _, a := range body.Assets {
		switch a.Name {
		case want:
			rel.pkg = a
		case sumsName:
			rel.sums = a
		}
	}
	if rel.pkg.URL == "" || rel.sums.URL == "" {
		return nil, nil // publicada, pero falta el paquete de esta plataforma
	}
	return rel, nil
}

// expectedSum busca en SHA256SUMS el hash del paquete.
func expectedSum(ctx context.Context, client *http.Client, rel *release) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	res, err := get(ctx, client, rel.sums.URL, "")
	if err != nil {
		return "", failure("No pudimos bajar la versión nueva. Revisá tu conexión.", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", failure("No pudimos bajar la versión nueva. Probá de nuevo más tarde.", fmt.Errorf("SHA256SUMS: %s", res.Status))
	}
	sc := bufio.NewScanner(io.LimitReader(res.Body, maxSums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == rel.pkg.Name && len(f[0]) == sha256.Size*2 {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", failure("No pudimos verificar la versión nueva, así que no se instaló.", sc.Err())
}

// download baja el paquete a dir y comprueba su SHA-256. Si algo falla no
// deja el archivo.
func download(ctx context.Context, client *http.Client, rel *release, dir string, progress func(pct int)) (path string, err error) {
	want, err := expectedSum(ctx, client, rel)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stall := time.AfterFunc(stallTimeout, cancel)
	defer stall.Stop()

	res, err := get(ctx, client, rel.pkg.URL, "")
	if err != nil {
		return "", failure("No pudimos bajar la versión nueva. Revisá tu conexión.", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", failure("No pudimos bajar la versión nueva. Probá de nuevo más tarde.", errors.New(res.Status))
	}
	const msgSave = "No pudimos guardar la versión nueva. Revisá el espacio en disco."
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", failure(msgSave, err)
	}
	file := filepath.Join(dir, rel.pkg.Name)
	out, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", failure(msgSave, err)
	}
	defer func() {
		if err != nil {
			_ = out.Close()
			_ = os.Remove(file)
		}
	}()

	hash := sha256.New()
	buf := make([]byte, 64<<10)
	var done int64
	last := 0
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			stall.Reset(stallTimeout)
			if _, werr := out.Write(buf[:n]); werr != nil {
				return "", failure(msgSave, werr)
			}
			hash.Write(buf[:n])
			done += int64(n)
			if rel.pkg.Size > 0 {
				if pct := int(min(done*100/rel.pkg.Size, 100)); pct > last {
					last = pct
					progress(pct)
				}
			}
		}
		if errors.Is(rerr, io.EOF) {
			break
		}
		if rerr != nil {
			return "", failure("Se cortó la descarga. Probá de nuevo.", rerr)
		}
	}
	if err := out.Close(); err != nil {
		return "", failure(msgSave, err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != want {
		return "", failure("La descarga llegó dañada, así que no se instaló. Probá de nuevo.", fmt.Errorf("sha256 %s, se esperaba %s", got, want))
	}
	return file, nil
}
