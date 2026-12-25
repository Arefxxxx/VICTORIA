# VICTORIA for Android

Independent Android application (own project in this directory; the `app/`
folder is the Android application module).

**Status: source implemented** (Flutter/Dart UI + native layer); platform builds, signing and installer verification pending proper runners. See docs/development/AUDIT-REPORT.md.

## Structure
- `app/` — Android app module (manifest, Gradle, Kotlin module)
- `assets/` — Android assets (incl. `logo.svg`)
- `scripts/` — `validate-structure.sh`, `build-release.sh`
- `tests/` — Android-only test suite

## Planned artifacts
`VICTORIA-Android-v<version>.apk` and `VICTORIA-Android-v<version>.aab`
via GitHub Releases / Play. No APK exists yet.

## Development
```bash
./scripts/validate-structure.sh   # repository layout check
./scripts/build-release.sh        # builds .apk/.aab -> ../../releases/android/
```
The build script uses the explicit per-platform entrypoint
(`-t lib/main_<platform>.dart`), runs tests, builds the real app + native
layer, and fails loudly instead of fabricating an artifact when a toolchain
or signing input is missing. See `docs/development/AUDIT-REPORT.md`.

## Platform notes
- Per-app usage requires the user-granted **Usage Access** permission;
  without it the app shows device totals only.
- Foreground-only sampling; no background service, no WorkManager monitoring.
- Release signing keystore is provided to CI via secrets — never commit it.
