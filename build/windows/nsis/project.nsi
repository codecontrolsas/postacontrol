Unicode true

####
## Instalador de PostaControl para Windows. Se arma con `task windows:package`
## (también desde Linux, con makensis instalado), que pasa:
##   -DARG_WAILS_AMD64_BINARY=<ruta al .exe>
##   -DINFO_PRODUCTVERSION=<versión del último tag>
##   -DWAILS_INSTALL_SCOPE=user (por defecto; "machine" instala para todos)
##
## Este archivo está editado a mano: no correr `wails3 task
## common:update:build-assets`, que lo regenera. wails_tools.nsh sí es el
## generado por Wails y no se toca.
####
!define INFO_PROJECTNAME "postacontrol"
!define INFO_COMPANYNAME "CodeControl"
!define INFO_PRODUCTNAME "PostaControl"
!ifndef INFO_PRODUCTVERSION
    !define INFO_PRODUCTVERSION "0.1.0"
!endif
!define INFO_COPYRIGHT "© 2026 CodeControl"

!define WAILS_WIN10_REQUIRED "PostaControl necesita Windows 10 o posterior."
!define WAILS_ARCHITECTURE_NOT_SUPPORTED "PostaControl solo se puede instalar en Windows de 64 bits (x64)."
!define WAILS_INSTALL_WEBVIEW_DETAILPRINT "Instalando WebView2 Runtime"

!include "wails_tools.nsh"

# Registro como cliente de correo (Aplicaciones predeterminadas → mailto).
!define MAILTO_PROGID "PostaControl.mailto"
!define MAIL_CLIENT_KEY "Software\Clients\Mail\PostaControl"
!define REGISTERED_APP_NAME "PostaControl"

# Claves que crea la propia app (Wails) y se borran al desinstalar.
!define TOAST_KEY "Software\Classes\AppUserModelId\${INFO_PRODUCTNAME}"
!define RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define AUTOSTART_VALUE "postacontrol"

# La versión de los recursos debe tener cuatro partes.
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "Instalador de ${INFO_PRODUCTNAME}"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# HiDPI. https://nsis.sourceforge.io/Reference/ManifestDPIAware
ManifestDPIAware true

!include "MUI2.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING

# Página final: abrir la app y, opcional, elegirla como app de correo.
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "Abrir PostaControl"
!define MUI_FINISHPAGE_SHOWREADME ""
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Elegir PostaControl para los enlaces de correo (mailto:)"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION OpenDefaultApps

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Spanish"

## Para firmar el instalador y el desinstalador (la ruta llega en %1):
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
!if "${WAILS_INSTALL_SCOPE}" == "user"
    InstallDir "$LOCALAPPDATA\Programs\${INFO_PRODUCTNAME}"
!else
    InstallDir "$PROGRAMFILES64\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}"
!endif
ShowInstDetails show
ShowUninstDetails show

# Con la app abierta (cerrar la ventana la deja en la bandeja) no se puede
# reemplazar el .exe. No se la cierra a la fuerza: podría tener un borrador
# sin guardar.
# En silencio (/S, como lo corre la propia app al actualizarse) no hay a quién
# preguntarle: espera hasta un minuto a que termine de cerrarse.
!macro postacontrol.waitClosed
    StrCpy $2 0
    check:
        nsExec::ExecToStack 'cmd /c tasklist /FI "IMAGENAME eq ${PRODUCT_EXECUTABLE}" /NH | find /I "${PRODUCT_EXECUTABLE}"'
        Pop $0
        Pop $1
        ${If} $0 == 0
            ${If} ${Silent}
                IntOp $2 $2 + 1
                ${If} $2 > 120
                    SetErrorLevel 2
                    Abort
                ${EndIf}
                Sleep 500
                Goto check
            ${EndIf}
            MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "PostaControl está abierto.$\r$\n$\r$\nCerralo desde el ícono de la bandeja (Salir) y tocá Reintentar." /SD IDCANCEL IDRETRY check
            Abort
        ${EndIf}
!macroend

Function .onInit
    !insertmacro wails.checkArchitecture
    !insertmacro postacontrol.waitClosed
FunctionEnd

Function un.onInit
    !insertmacro postacontrol.waitClosed
FunctionEnd

Function OpenDefaultApps
    !if "${WAILS_INSTALL_SCOPE}" == "user"
        ExecShell "open" "ms-settings:defaultapps?registeredAppUser=${REGISTERED_APP_NAME}"
    !else
        ExecShell "open" "ms-settings:defaultapps?registeredAppMachine=${REGISTERED_APP_NAME}"
    !endif
FunctionEnd

!macro postacontrol.registerMailClient
    SetRegView 64
    WriteRegStr SHELL_CONTEXT "Software\Classes\${MAILTO_PROGID}" "" "Enlace de correo"
    WriteRegStr SHELL_CONTEXT "Software\Classes\${MAILTO_PROGID}" "URL Protocol" ""
    WriteRegStr SHELL_CONTEXT "Software\Classes\${MAILTO_PROGID}\DefaultIcon" "" "$INSTDIR\${PRODUCT_EXECUTABLE},0"
    WriteRegStr SHELL_CONTEXT "Software\Classes\${MAILTO_PROGID}\shell\open\command" "" '"$INSTDIR\${PRODUCT_EXECUTABLE}" "%1"'

    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}" "" "${INFO_PRODUCTNAME}"
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\DefaultIcon" "" "$INSTDIR\${PRODUCT_EXECUTABLE},0"
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\shell\open\command" "" '"$INSTDIR\${PRODUCT_EXECUTABLE}"'
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\Capabilities" "ApplicationName" "${INFO_PRODUCTNAME}"
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\Capabilities" "ApplicationDescription" "Cliente de correo de escritorio"
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\Capabilities" "ApplicationIcon" "$INSTDIR\${PRODUCT_EXECUTABLE},0"
    WriteRegStr SHELL_CONTEXT "${MAIL_CLIENT_KEY}\Capabilities\URLAssociations" "mailto" "${MAILTO_PROGID}"
    WriteRegStr SHELL_CONTEXT "Software\RegisteredApplications" "${REGISTERED_APP_NAME}" "${MAIL_CLIENT_KEY}\Capabilities"

    # SHCNE_ASSOCCHANGED: el Explorador relee las asociaciones.
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
!macroend

!macro postacontrol.unregisterMailClient
    SetRegView 64
    DeleteRegKey SHELL_CONTEXT "Software\Classes\${MAILTO_PROGID}"
    DeleteRegKey SHELL_CONTEXT "${MAIL_CLIENT_KEY}"
    DeleteRegValue SHELL_CONTEXT "Software\RegisteredApplications" "${REGISTERED_APP_NAME}"
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
!macroend

# Lo que la app escribe en HKCU del usuario que desinstala: el inicio con la
# sesión y el registro de las notificaciones (AppUserModelId y su activador).
!macro postacontrol.removeAppKeys
    SetRegView 64
    DeleteRegValue HKCU "${RUN_KEY}" "${AUTOSTART_VALUE}"
    ReadRegStr $0 HKCU "${TOAST_KEY}" "CustomActivator"
    ${If} $0 != ""
        DeleteRegKey HKCU "Software\Classes\CLSID\$0"
    ${EndIf}
    DeleteRegKey HKCU "${TOAST_KEY}"
    DeleteRegKey HKCU "Software\${INFO_PRODUCTNAME}"
!macroend

Section
    !insertmacro wails.setShellContext

    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR

    !insertmacro wails.files

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro postacontrol.registerMailClient

    !insertmacro wails.writeUninstaller

    # La app se actualizó sola: se vuelve a abrir.
    ${If} ${Silent}
        ${GetParameters} $R0
        ClearErrors
        ${GetOptions} $R0 "/UPDATE" $R1
        ${IfNot} ${Errors}
            Exec '"$INSTDIR\${PRODUCT_EXECUTABLE}"'
        ${EndIf}
    ${EndIf}
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    # Los datos (%LOCALAPPDATA%\PostaControl: base, correos, respaldos) se
    # conservan, como en Linux. Solo se borra la caché de WebView2, que es
    # del usuario aunque la instalación sea para todos.
    SetShellVarContext current
    RMDir /r "$LOCALAPPDATA\${INFO_PRODUCTNAME}\webview"
    !insertmacro wails.setShellContext

    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"

    !insertmacro postacontrol.unregisterMailClient
    !insertmacro postacontrol.removeAppKeys

    !insertmacro wails.deleteUninstaller
SectionEnd
