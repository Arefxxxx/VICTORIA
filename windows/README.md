# VICTORIA for Windows

Independent Windows application. Entry point, UI adaptations, system
integrations, build config, dependencies, tests and installer all live in
this directory and nowhere else.

**Status: source implemented** (Flutter/Dart UI + native layer); platform builds, signing and installer verification pending proper runners. See docs/development/AUDIT-REPORT.md.

## Structure
- `src/flutter_app/` — Dart (Flutter) Windows shell + `src/native_dotnet/` — C# (.NET) native layer
- `assets/` — Windows assets (incl. `logo.svg`)
- `installer/` — packaging config (WiX `.msi`, Inno Setup `-Setup.exe`)
- `scripts/` — `validate-structure.ps1`, `build-release.ps1`
- `tests/` — Windows-only test suite

## Planned artifacts
`VICTORIA-Windows-v<version>-Setup.exe` and `VICTORIA-Windows-v<version>.msi`
via GitHub Releases. No installer exists yet — never trust a loose `.exe`
claiming to be VICTORIA from elsewhere.

## Development
```powershell
./scripts/validate-structure.ps1   # repository layout check
./scripts/build-release.ps1        # full release build -> ../../releases/windows/
```
The build script uses the explicit per-platform entrypoint
(`-t lib/main_<platform>.dart`), runs tests, builds the real app + native
layer, and fails loudly instead of fabricating an artifact when a toolchain
or signing input is missing. See `docs/development/AUDIT-REPORT.md` for the
exact verified/unverified status per platform.

## Platform notes
- Monitoring runs only while the app window is open. No service, no auto-start.
- Process-level traffic uses Windows APIs; some processes may require
  elevation — the app surfaces that instead of hiding data.
- Code signing via CI secrets when releases begin.
