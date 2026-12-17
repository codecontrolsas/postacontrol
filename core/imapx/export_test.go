package imapx

import "time"

// SetStallTimeout cambia stallTimeout durante un test y devuelve cómo
// restaurarlo.
func SetStallTimeout(d time.Duration) (restore func()) {
	old := stallTimeout
	stallTimeout = d
	return func() { stallTimeout = old }
}
