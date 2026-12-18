# SymList

Worklist DICOM con SQLite, API en `/api/` e interfaz web embebida. Abre http://127.0.0.1:8090 tras arrancar.

## Compilar desde la raíz

Usa Go 1.26.7, Node.js 24 con npm, GNU Make y una shell POSIX (Git Bash en Windows). Para los paquetes Debian instala también `dpkg-deb` con `sudo apt install dpkg`.

```sh
make build                       # ejecutable local en dist/
make run                         # compila y arranca
make windows-amd64
make macos-arm64 macos-amd64
make deb-amd64 deb-arm64         # versión configurable con VERSION=1.2.3
```

## Instalar y arrancar

SymList inicia `wlmscpfs` de DCMTK. Asegúrate de que esté en el PATH. Si falla, la web sigue disponible. Si el puerto DICOM 104 requiere privilegios, guarda el puerto 11112 en **Configuración DICOM y EMR** y usa el mismo en las modalidades.

**Windows x64**. Instala DCMTK, añade su carpeta bin al PATH y ejecuta en PowerShell.

```powershell
Copy-Item .\dist\symlist-windows-amd64.exe "$HOME\symlist.exe"
$env:SYMLIST_STATE_DIR = "$HOME\SymListEstado"
& "$HOME\symlist.exe"
```

**macOS**. Usa arm64 en Apple Silicon y amd64 en Intel.

```sh
brew install dcmtk
install -m 755 dist/symlist-macos-arm64 "$HOME/symlist"
SYMLIST_STATE_DIR="$HOME/SymListEstado" "$HOME/symlist"
```

**Debian amd64 o arm64**. APT instala DCMTK como dependencia.

```sh
sudo apt install "./dist/symlist_1.0.0_$(dpkg --print-architecture).deb"
SYMLIST_STATE_DIR="$HOME/SymListEstado" symlist
```

Por defecto se crean `data/` y `mwl/` en el directorio de trabajo (desde `backend/`, en su padre). Usa una instancia por directorio. Cambia la escucha con `SYMLIST_ADDR=127.0.0.1:9090`. Consulta la [guía de integración y acceso remoto](INTEGRACION.md) antes de exponer el servicio.
