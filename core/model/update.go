package model

// Estados de la actualización de la app (UpdateState.Status).
const (
	UpdateIdle        = "idle"        // todavía no se buscó
	UpdateChecking    = "checking"    // buscando
	UpdateCurrent     = "current"     // al día
	UpdateAvailable   = "available"   // hay una versión nueva
	UpdateDownloading = "downloading" // bajando (ver Progress)
	UpdateInstalling  = "installing"  // instalando
	UpdateReady       = "ready"       // lista: falta reiniciar
	UpdateError       = "error"       // falló (ver Message)
)

// UpdateState es el estado de la actualización de la app.
type UpdateState struct {
	Status string `json:"status"`
	// Current es la versión que está corriendo.
	Current string `json:"current"`
	// Platform es cómo se instaló la app: "rpm", "deb" o "windows". Vacío si
	// no vino de un paquete: esa copia no se actualiza sola.
	Platform string `json:"platform"`
	// Version y Notes son de la versión nueva; vacíos si no hay.
	Version string `json:"version"`
	Notes   string `json:"notes"`
	// Progress es el porcentaje bajado (0 a 100).
	Progress int `json:"progress"`
	// Message es el motivo del error, en español.
	Message string `json:"message"`
	// CheckedAt es cuándo se buscó por última vez (RFC 3339), o vacío.
	CheckedAt string `json:"checkedAt"`
}
