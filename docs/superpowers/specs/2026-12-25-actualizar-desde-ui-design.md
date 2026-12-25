# Actualizar PostaControl desde la app

Aprobado el 25/12/2026. Referencia: `taskapp-desktop` (`app/src/update.rs` y `app/src/ui/update_toast.rs`).

## Para qué

Hoy actualizar exige bajar el paquete de GitHub e instalarlo por terminal. La app tiene que avisar que hay una versión nueva e instalarla con un clic, como Taskapp Desktop.

## Qué hace

- **Cuándo busca:** una vez al arrancar la app y al tocar «Buscar actualizaciones». Nunca de forma periódica. Si la búsqueda del arranque falla (sin red), no molesta con un aviso: el error se ve en Configuración.
- **Aviso** en la esquina, una vez por versión y arranque: «Actualizar ahora», «Qué trae» y «Más tarde». Muestra el avance y los errores, con «Reintentar».
- **Configuración → Actualizaciones:** versión instalada, estado, botón, progreso, notas de la versión nueva y cómo se actualiza.
- **Origen:** `releases/latest` de la API pública de GitHub (`codecontrolsas/postacontrol`). No hay backend ni token. No se manda ningún dato del usuario.
- **Verificación:** el paquete se compara con el `SHA256SUMS` del mismo release. Si falta o no coincide, no se instala.
- **Linux:** `pkexec dnf install -y` o `pkexec apt-get install -y`. El resultado lo decide la versión que informa el gestor de paquetes, no el código de salida.
- **Windows:** el instalador NSIS en silencio, que espera a que la app se cierre y la vuelve a abrir.
- **Reinicio:** pasa por la salida normal (`ComposeWindows.Quit`), que espera a que los redactores guarden. Si uno no puede, la app sigue abierta, el redactor avisa y queda el botón «Reiniciar».
- **Copias que no vienen de un paquete** (desarrollo, `~/.local/bin`): muestran la versión y no ofrecen actualizar.

## Qué no hace

Instalar sin que se lo pidan, volver a una versión anterior, ni actualizaciones por diferencias.

## Enfoques

1. **Instalar el paquete del release (elegido).** El gestor de paquetes queda al día. En Linux pide la contraseña.
2. **Actualizador de Wails.** Reemplaza el binario suelto: `/usr/bin` es de root y `dnf`/`apt` quedarían con la versión vieja anotada.
3. **Repositorio dnf/apt propio.** Lo más prolijo en Linux, pero hay que mantener y firmar un repositorio, y no resuelve Windows.

## Límites

La 0.11.0 se instala a mano; desde la siguiente se actualiza sola. `SHA256SUMS` viene del mismo release: detecta descargas dañadas, no un release comprometido (los paquetes no están firmados). Windows queda sin probar en un equipo real.
