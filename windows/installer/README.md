# windows/installer

Windows packaging configuration lives here (e.g. WiX for `.msi`, Inno Setup
for `-Setup.exe`). Produces, per release:

- `VICTORIA-Windows-v<version>-Setup.exe`
- `VICTORIA-Windows-v<version>.msi`

Outputs are written to `../../releases/windows/` by CI and published to GitHub
Releases. Binaries are never committed to git.
