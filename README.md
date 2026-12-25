<p align="center">
  <img src="build/brand/png/icon-128.png" width="96" alt="Ícono de PostaControl">
</p>

<h1 align="center">PostaControl</h1>

<p align="center">
  Cliente de correo de escritorio para Linux, moderno y liviano.<br>
  Todas tus cuentas IMAP en una sola ventana.
</p>

<p align="center">
  <a href="https://github.com/fspiritosi/postacontrol/releases/latest"><img src="https://img.shields.io/github/v/release/fspiritosi/postacontrol?label=versi%C3%B3n" alt="Última versión"></a>
  <a href="https://github.com/fspiritosi/postacontrol/actions/workflows/check.yml"><img src="https://github.com/fspiritosi/postacontrol/actions/workflows/check.yml/badge.svg" alt="Estado de la verificación"></a>
  <img src="https://img.shields.io/badge/plataforma-Linux-informational" alt="Plataforma: Linux">
</p>

---

## ¿Qué es?

PostaControl es un cliente de correo para el escritorio, pensado como reemplazo
de Thunderbird para quien en el día a día **recibe, lee y manda correo** y
quiere una interfaz actual. Se conecta a cualquier servidor **IMAP/SMTP**
(Hostinger, Gmail con contraseña de aplicación, servidores propios, etc.) y
maneja varias cuentas a la vez.

El servidor sigue siendo la fuente de verdad: la app guarda una copia local
para leer y buscar rápido, incluso sin conexión, y nunca mueve ni borra correo
en el servidor si no se lo pedís.

## Capturas

<p align="center">
  <img src="docs/img/principal.png" alt="Ventana principal: tres cuentas con sus carpetas, la lista de correos y un correo abierto con un adjunto" width="900">
</p>

| Redactor | Tema oscuro |
|---|---|
| <img src="docs/img/redactor.png" alt="Redactor respondiendo un correo, con la cita del mensaje original" width="440"> | <img src="docs/img/oscuro.png" alt="Ventana principal en tema oscuro" width="440"> |

<sub>Las capturas usan cuentas y correos de demostración.</sub>

## Para qué sirve

- **Juntar varias cuentas** en una sola app, cada una con su color y su
  contador de no leídos, o en una bandeja unificada.
- **Leer y ordenar** el correo con etiquetas, colores de carpeta, reglas
  automáticas y vista por conversaciones.
- **Escribir rápido** con un redactor de texto enriquecido, firmas, plantillas
  y autocompletado de contactos.
- **No perderse nada:** el correo nuevo llega al instante (IMAP IDLE) con
  notificación del escritorio, y la app sigue en la bandeja del sistema al
  cerrar la ventana.

## Funciones

**Bandeja y lectura**

- Varias cuentas IMAP/SMTP con autoconfiguración de servidores.
- Bandeja unificada opcional o un árbol de carpetas por cuenta.
- Indicador de conexión al pie de la barra lateral: si cada cuenta está
  conectada, lenta o sin respuesta, y cuánto tarda su servidor en contestar.
- Conversaciones, etiquetas, destacados y colores por carpeta.
- Sidebar plegable a una columna de íconos para pantallas chicas.
- Imágenes remotas bloqueadas por defecto, con permiso por remitente.
- HTML aislado y sin scripts: un correo malicioso no puede ejecutar código.
- Invitaciones de calendario (`.ics`) legibles dentro del correo.
- Desuscribirse de un newsletter con un clic.
- Imprimir o guardar como PDF, ver el código fuente y guardar como `.eml`.

**Organización**

- Reglas por cuenta: mover, marcar como leído, destacar, etiquetar o mandar a
  la Papelera según remitente, destinatario o asunto.
- Archivar, posponer un correo hasta la hora que elijas y vaciar la Papelera
  de una vez.
- Deshacer la última acción (`z`).

**Redacción**

- Redactor de texto enriquecido con menú `/` y corrector ortográfico.
- Firmas por cuenta, plantillas y respuestas rápidas.
- Programar el envío y deshacer un envío durante 10 segundos.
- Arrastrar destinatarios entre Para, CC y CCO.
- Atiende los enlaces `mailto:` del sistema.

**Búsqueda**

- Búsqueda local, rápida y sin conexión, con filtros: `de:`, `para:`,
  `asunto:`, `tiene:adjunto`, `es:no-leído`, `es:destacado`, `desde:` y
  `hasta:`.
- Si el índice local no cubre todo, busca también en el servidor.

**Tareas**

- Tareas locales con aviso de escritorio y anticipación configurable.
- Crear una tarea o un ticket de Taskapp desde un correo, con el original
  adjunto y el proyecto sugerido según el remitente.
- Sumar las respuestas posteriores del hilo a la tarea.
- Ver tus tareas pendientes de Taskapp.
- Conectar con Taskapp desde Configuración → Taskapp.

**Calendario**

- Vista Calendario: semana laboral por defecto, y día, semana, mes o agenda.
- Eventos con repetición y aviso de escritorio antes de que empiecen.
- Invitaciones por correo: mandalas, recibilas y respondé desde el correo
  (Aceptar, Tal vez, Rechazar). Usan el formato estándar (iCalendar/iMIP) que
  entienden Google Calendar y Outlook; la prueba con cuentas reales todavía
  está pendiente.
- Las tareas con fecha aparecen en el calendario.
- Reuniones de Taskapp: verlas y crearlas, con invitados externos y aviso
  cuando alguien cambia la hora en Taskapp.
- Importar desde Google Calendar (el `.zip` o los `.ics` que exporta), en
  Configuración → Calendario.
- Limitación: no hay sincronización con Google ni CalDAV, y no hay app móvil.
  Los eventos viven en esta PC (van en el respaldo).

**Tus datos**

- Contraseñas en el llavero del sistema (KWallet o GNOME Keyring), nunca en
  texto plano.
- Respaldo de contactos, firmas, etiquetas, reglas, plantillas, tareas locales y eventos,
  manual o automático cada semana.
- Tema Sistema, Claro u Oscuro.

### Atajos de teclado

| Tecla | Acción |
|---|---|
| `j` / `k` | Correo siguiente / anterior |
| `r` / `a` / `f` | Responder / Responder a todos / Reenviar |
| `e` | Archivar |
| `Supr` | Mandar a la Papelera |
| `s` / `u` | Destacar / Marcar como no leído |
| `n` | Redactar |
| `t` | Crear tarea desde el correo |
| `/` | Buscar |
| `z` | Deshacer |
| `?` | Ver todos los atajos |

## Instalación

PostaControl se distribuye para **Linux (x86_64)** y, en prueba, para
**Windows 10 y 11 (64 bits)**. Los paquetes de cada versión están en
[Releases](https://github.com/fspiritosi/postacontrol/releases/latest).

| Sistema | Paquete | Estado |
|---|---|---|
| Ubuntu 24.04 o posterior | `.deb` | ✅ Disponible |
| Debian 13 o posterior | `.deb` | ✅ Disponible |
| Fedora 42 o posterior | `.rpm` | ✅ Disponible |
| Otras distribuciones | Compilar desde el código | ⚙️ Ver más abajo |
| Windows 10 / 11 (64 bits) | Instalador `.exe` | 🧪 En prueba |
| macOS | — | ❌ No disponible por ahora |

En Linux, el gestor de paquetes instala solo lo que la app necesita: GTK4,
WebKitGTK 6, los diccionarios del corrector (español e inglés) y `xdg-utils`.
En Windows, el instalador agrega WebView2 si falta (Windows 11 ya lo trae).

### Ubuntu y Debian

1. Bajá el archivo `postacontrol_X.Y.Z_amd64.deb` de la
   [última versión](https://github.com/fspiritosi/postacontrol/releases/latest).
2. Instalalo desde la carpeta donde lo bajaste:

   ```sh
   sudo apt install ./postacontrol_X.Y.Z_amd64.deb
   ```

### Fedora

1. Bajá el archivo `postacontrol-X.Y.Z-1.x86_64.rpm` de la
   [última versión](https://github.com/fspiritosi/postacontrol/releases/latest).
2. Instalalo:

   ```sh
   sudo dnf install ./postacontrol-X.Y.Z-1.x86_64.rpm
   ```

### Windows

1. Bajá el archivo `postacontrol-X.Y.Z-amd64-setup.exe` de la
   [última versión](https://github.com/fspiritosi/postacontrol/releases/latest).
2. Abrilo con doble clic. Como el instalador no está firmado, Windows puede
   mostrar **«Windows protegió su PC»**: tocá **Más información** y después
   **Ejecutar de todas formas**.
3. Seguí los pasos del instalador. Se instala solo para tu usuario, en
   `%LOCALAPPDATA%\Programs\PostaControl`, y no pide permisos de
   administrador. Si a tu Windows le falta WebView2, lo baja e instala en el
   mismo paso (hace falta conexión a internet).
4. En la última pantalla podés dejar marcado **Abrir PostaControl** y, si
   querés que los enlaces `mailto:` abran la app, marcar **Elegir PostaControl
   para los enlaces de correo** (ver [Primeros pasos](#primeros-pasos)).

El instalador crea accesos en el menú Inicio y en el escritorio.

### Desde la terminal, con `gh`

Si tenés la [CLI de GitHub](https://cli.github.com/), esto baja la última
versión sin pasar por el navegador:

```sh
# Ubuntu / Debian
gh release download -R fspiritosi/postacontrol -p '*.deb' -D /tmp/postacontrol
sudo apt install /tmp/postacontrol/postacontrol_*_amd64.deb

# Fedora
gh release download -R fspiritosi/postacontrol -p '*.rpm' -D /tmp/postacontrol
sudo dnf install /tmp/postacontrol/postacontrol-*.x86_64.rpm
```

En Windows, desde PowerShell:

```powershell
gh release download -R fspiritosi/postacontrol -p '*-setup.exe' -D "$env:TEMP\postacontrol"
Get-ChildItem "$env:TEMP\postacontrol\postacontrol-*-setup.exe" | Select-Object -First 1 | ForEach-Object { Start-Process $_.FullName }
```

### Verificar la descarga

Cada versión trae un archivo `SHA256SUMS`. En Linux, con el paquete y ese
archivo en la misma carpeta:

```sh
sha256sum -c SHA256SUMS --ignore-missing
```

En Windows, desde PowerShell en la carpeta de la descarga, calculá el hash y
comparalo con la línea del instalador en `SHA256SUMS`:

```powershell
(Get-FileHash .\postacontrol-X.Y.Z-amd64-setup.exe -Algorithm SHA256).Hash.ToLower()
Select-String -Path .\SHA256SUMS -Pattern 'setup.exe'
```

### Actualizar

Desde la 0.11.0, PostaControl busca una versión nueva cada vez que se abre y
avisa si hay una: con **Actualizar ahora** la baja, comprueba su `SHA256SUMS`,
la instala y se reinicia. En Linux el sistema pide la contraseña de
administrador. También se puede buscar a mano en *Configuración →
Actualizaciones*. Las copias que no vienen de un paquete no se actualizan solas.

Para actualizar a mano:

- **Linux:** el mismo comando de instalación, con el paquete nuevo, actualiza
  la versión anterior. Después, salí de la app desde el ícono de la bandeja
  (**Salir**) y volvé a abrirla.
- **Windows:** abrí el instalador nuevo y seguí los pasos: se instala encima
  de la versión anterior. Si PostaControl está abierto, el instalador te pide
  cerrarlo desde el ícono de la bandeja (**Salir**) y tocar **Reintentar**.

Tus cuentas y tu correo se conservan.

> [!NOTE]
> Algunas versiones actualizan la base de datos local. Cuando eso pasa, las
> notas de la versión lo avisan, y una versión anterior ya no puede abrirla.

### Desinstalar

En Linux:

```sh
sudo apt remove postacontrol   # Ubuntu / Debian
sudo dnf remove postacontrol   # Fedora
```

En Windows: *Configuración → Aplicaciones → Aplicaciones instaladas*
(en Windows 10, *Aplicaciones y características*), buscá **PostaControl** y
tocá **Desinstalar**. Si la app está abierta, primero salí desde la bandeja.

Tus datos locales (caché del correo, contactos, firmas y configuración) quedan
guardados por si volvés a instalarla:

| Sistema | Datos | Contraseñas |
|---|---|---|
| Linux | `~/.local/share/postacontrol` | Llavero del sistema |
| Windows | `%LOCALAPPDATA%\PostaControl` | Administrador de credenciales → *Credenciales de Windows*, las que empiezan con `postacontrol:` |

Para borrarlos también, eliminá esa carpeta y esas contraseñas.

## Primeros pasos

1. Abrí **PostaControl** desde el menú de aplicaciones (en Windows, desde el
   menú Inicio).
2. Agregá una cuenta con tu correo y tu contraseña. La app intenta detectar
   los servidores IMAP y SMTP; si no puede, los cargás a mano. Antes de
   guardar, prueba la conexión.
3. Opcional: elegila como **cliente de correo predeterminado** para que los
   enlaces `mailto:` la abran.
   - **KDE:** *Preferencias del sistema → Aplicaciones predeterminadas →
     Cliente de correo*.
   - **GNOME:** *Configuración → Aplicaciones predeterminadas → Correo*.
   - **Terminal (Linux):**

     ```sh
     xdg-mime default ar.com.codecontrol.postacontrol.desktop x-scheme-handler/mailto
     ```

   - **Windows 11:** *Configuración → Aplicaciones → Aplicaciones
     predeterminadas*, buscá **PostaControl** y elegila para **MAILTO**.
   - **Windows 10:** *Configuración → Aplicaciones → Aplicaciones
     predeterminadas → Correo electrónico → PostaControl*.

4. Opcional: en *Configuración → General*, activá **Iniciar al abrir sesión**.

Al cerrar la ventana, la app queda en la bandeja del sistema y sigue
recibiendo correo. Para cerrarla del todo, usá **Salir** desde el ícono de la
bandeja. En Windows, si no ves el ícono, tocá la flecha **^** junto al reloj;
podés arrastrarlo a la barra de tareas para que quede siempre a la vista.

## Compilar desde el código

Para otras distribuciones o para desarrollar. Hace falta:

- [Go](https://go.dev/dl/) 1.27 o posterior
- [Node.js](https://nodejs.org/) 22
- [Task](https://taskfile.dev/)
- La CLI de [Wails 3](https://v3.wails.io/), en la misma versión que figura
  en `go.mod`
- Las librerías de desarrollo de GTK4 y WebKitGTK 6:

  ```sh
  sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev        # Ubuntu / Debian
  sudo dnf install gtk4-devel webkitgtk6.0-devel            # Fedora
  ```

Instalar Task y Wails:

```sh
go install github.com/go-task/task/v3/cmd/task@latest
go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
```

Comandos principales:

| Comando | Qué hace |
|---|---|
| `wails3 dev` | Abre la app en modo desarrollo, con recarga en caliente |
| `task build` | Compila el binario en `bin/postacontrol` |
| `task check` | Verificación completa: `go vet`, tests de Go, tipos, tests y lint del frontend |
| `task package` | Arma el `.deb` y el `.rpm` en `bin/` |
| `task install:desktop` | Instala la app en `~/.local` (binario, íconos y lanzador), sin paquete |
| `task windows:package GOOS=windows` | Arma el instalador de Windows en `bin/postacontrol-amd64-installer.exe` (desde Linux; necesita `makensis`: `sudo apt install nsis` o `sudo dnf install mingw32-nsis`) |

## Tecnología

| Parte | Herramientas |
|---|---|
| Escritorio | [Wails 3](https://v3.wails.io/) sobre GTK4 y WebKitGTK 6 |
| Núcleo de correo | Go: IMAP, SMTP, MIME y SQLite con búsqueda FTS5 |
| Interfaz | React, TypeScript, Vite, Tailwind y shadcn/ui |
| Redactor | TipTap |

El núcleo de correo (`core/`) no depende de Wails: la cáscara de escritorio
(`app/`) solo lo conecta con la interfaz (`frontend/`). Así el mismo núcleo se
podría exponer como API para otra interfaz.

```
core/       núcleo de correo: IMAP, SMTP, MIME, almacenamiento, llavero
app/        servicios de Wails, bandeja del sistema, notificaciones, mailto:
frontend/   interfaz en React
build/      íconos, lanzador y configuración de paquetes por plataforma
docs/       diseños, planes y notas de cada versión
```

## Versiones

Las novedades de cada versión están en
[Releases](https://github.com/fspiritosi/postacontrol/releases) y en
[`docs/releases/`](docs/releases/). Cómo publicar una versión nueva está en
[`docs/releases/README.md`](docs/releases/README.md).
