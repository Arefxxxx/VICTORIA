# VICTORIA for macOS

Independent macOS application. Entry point, UI adaptations, system
integrations, build config, dependencies, tests and installer all live in
this directory and nowhere else.

**Status: source implemented** (Flutter/Dart UI + native layer); platform builds, signing and installer verification pending proper runners. See docs/development/AUDIT-REPORT.md.

## Structure
- `src/flutter_app/` — Dart (Flutter) macOS shell + `src/native_swift/` — Swift native layer
- `assets/` — macOS assets (incl. `logo.svg`)
- `installer/` — packaging config (DMG/PKG, signing + notarization)
- `scripts/` — `validate-structure.sh`, `build-release.sh`
- `tests/` — macOS-only test suite

## Planned artifacts
`VICTORIA-macOS-v<version>.dmg` and `VICTORIA-macOS-v<version>.pkg`
via GitHub Releases. No disk image exists yet.

## Development
```bash
./scripts/validate-structure.sh   # repository layout check
./scripts/build-release.sh        # full release build -> ../../releases/macos/
```
The build script uses the explicit per-platform entrypoint
(`-t lib/main_macos.dart`), runs tests, builds the real app + native layer,
and fails loudly instead of fabricating an artifact when a toolchain or
signing input is missing. See `docs/development/AUDIT-REPORT.md`.
Toolchain: Flutter SDK + Xcode/Swift.

## Platform notes
- Monitoring runs only while the app window is open. No daemon, no login item.
- Interface/path facts via the Network framework / BSD APIs. Per-application
  byte counts are entitlement-limited on macOS; unavailable detail is shown
  as unavailable, never estimated.
- Developer ID signing + notarization via CI secrets when releases begin.
