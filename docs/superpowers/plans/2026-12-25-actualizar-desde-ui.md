# Actualizar desde la app: plan de implementación

**Objetivo:** buscar, bajar, verificar e instalar la versión nueva de PostaControl desde la propia app.

**Arquitectura:** `core/update` (sin Wails) lleva el estado y habla con GitHub; un `Installer` por plataforma instala y reabre. `app/update.go` lo expone y reinicia pasando por `ComposeWindows`. El frontend muestra el estado en un aviso y en Configuración.

**Diseño:** `docs/superpowers/specs/2026-12-25-actualizar-desde-ui-design.md`

## Restricciones

- Se busca al arrancar y con el botón; nunca de forma periódica. Si al arrancar no hay red (inicio con la sesión), se reintenta a los 30 s, 2 min y 5 min, y se corta con la primera respuesta.
- Nada se instala sin coincidir con `SHA256SUMS`.
- `core/` no importa Wails. Textos en español.

## Casos a cuidar

- Sin red al arrancar: sin aviso, y se reintenta.
- Release publicado sin el paquete de esta plataforma: se toma como «al día».
- Contraseña cancelada: mensaje claro y se puede reintentar.
- Borrador que no se puede guardar: no se reinicia y queda «Reiniciar».
- El paquete ya se actualizó por terminal con la app abierta: solo reinicia, sin volver a bajar.

## Tareas

- [x] **1. `core/update`:** `Version` (por `-ldflags -X`), comparación de versiones, consulta, descarga con SHA-256 y máquina de estados (`New`, `State`, `Check`, `CheckAtStartup`, `Install`, `Restart`). Tests con un servidor HTTP local.
- [x] **2. Instaladores:** `Detect() Installer`; Linux (rpm y deb) con `pkexec`, Windows con el instalador en silencio. Tests con comandos simulados.
- [x] **3. `app`:** `ComposeWindows.QuitWith(before func() bool, blocked func())`, `UpdateState`, `CheckUpdate`, `InstallUpdate`, `RestartForUpdate`, evento `app:update-changed` y `--after-update=<pid>`.
- [x] **4. Empaquetado:** la versión en los `BUILD_FLAGS` de Linux y Windows; NSIS espera el cierre en modo silencioso y reabre con `/UPDATE`.
- [x] **5. Interfaz:** `UpdateToast` y `UpdatesSection`, con tests.
- [x] **6. Documentación y verificación:** README, `task check`, paquetes y compilación cruzada a Windows.
