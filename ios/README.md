# VICTORIA for iOS

Independent iOS application (own project in this directory; `App/` holds the
Xcode project / app target).

**Status: source implemented** (Flutter/Dart UI + native layer); platform builds, signing and installer verification pending proper runners. See docs/development/AUDIT-REPORT.md.

## Structure
- `App/` — iOS app (Xcode project, Swift module, entry point)
- `Assets/` — iOS assets (incl. `logo.svg`)
- `Scripts/` — `validate-structure.sh`, `build-release.sh`
- `Tests/` — iOS-only test suite

## Planned artifact
`VICTORIA-iOS-v<version>.ipa`, signed under Apple's programme requirements
and distributed via TestFlight / App Store. No IPA exists yet, and none will
be claimed ready until signing/provisioning exist in CI secrets.

## Development
```bash
./Scripts/validate-structure.sh   # repository layout check
./Scripts/build-release.sh        # archives + exports signed .ipa -> ../../releases/ios/
```
The build script uses the explicit per-platform entrypoint
(`-t lib/main_<platform>.dart`), runs tests, builds the real app + native
layer, and fails loudly instead of fabricating an artifact when a toolchain
or signing input is missing. See `docs/development/AUDIT-REPORT.md`.

## Platform notes
- **Per-app usage: Unsupported.** iOS provides no API for it; the UI shows an
  honest unavailable state with device totals instead.
- Interface detail is entitlement-limited (`Restricted` states in
  `shared/interfaces/`).
- No background modes for monitoring. Foreground only, by design.
