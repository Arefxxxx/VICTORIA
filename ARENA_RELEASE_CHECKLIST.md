# VICTORIA — Release Checklist (Arena)

## Global gates (must be true before any release claim)
- [ ] Source on `main` in `https://github.com/Arefxxxx/VICTORIA.git` is the exact build source.
- [ ] `python scripts/audit_check.py` passes.
- [ ] `flutter test` passes for `shared/flutter_ui` and each platform shell.
- [ ] Platform-native tests pass where toolchain exists (Windows .NET, Swift, Kotlin, Rust as applicable).
- [ ] No secrets/certs/keystores/.env in git. No generated binaries committed.
- [ ] No file > 100 MB in git.
- [ ] Manual smoke tests on real devices/runners completed (see `ARENA_TEST_MATRIX.md`).
- [ ] No fake/unavailable metrics displayed as real values.
- [ ] Monitoring stops when app closes; no auto-start; no telemetry; speed test manual only.

## Windows (MSI/EXE)
- [ ] Windows runner with .NET 8 SDK/runtime, VS C++ workload, Flutter 3.24.5, WiX v4, Inno Setup 6.
- [ ] `dotnet test windows/tests/Victoria.WindowsNative.Tests.csproj -c Release` passes.
- [ ] `windows/scripts/build-release.ps1` produces `VICTORIA-Windows-v1.0.0.msi` and `VICTORIA-Windows-v1.0.0-Setup.exe`.
- [ ] Authenticode signing (cert thumbprint / CI secret) applied and verified (`signtool verify /pa`).
- [ ] Install/uninstall tested; app launches; counters update; COM bridge works.
- [ ] SmartScreen/reputation noted (unsigned dev builds will warn).

## macOS (DMG/PKG)
- [ ] macOS runner with Xcode + Flutter 3.24.5 + CocoaPods.
- [ ] Swift tests pass; Flutter tests pass.
- [ ] `macos/scripts/build-release.sh` produces DMG/PKG.
- [ ] Apple Developer ID signing, hardened runtime, notarization, stapling completed.
- [ ] Gatekeeper install/open verified on clean Mac.
- [ ] Network entitlement present (`network.client`).

## Android (APK/AAB)
- [ ] JDK 17 + Android SDK (API 34, build-tools 34.0.0, NDK 23.1.7779620) + Flutter 3.24.5.
- [ ] `android/scripts/build-release.sh` produces signed APK/AAB.
- [ ] Release keystore supplied via CI secrets / local `key.properties` (never committed); `apksigner verify` passes.
- [ ] Usage Access permission flow tested on real device.
- [ ] Play Console / sideload install tested.

## iOS (IPA)
- [ ] macOS + Xcode + Flutter 3.24.5 + CocoaPods.
- [ ] Apple Developer Team ID, provisioning profile, signing cert configured.
- [ ] `ios/Scripts/build-release.sh` archives and exports IPA.
- [ ] TestFlight/internal install tested on real device.
- [ ] Honest unsupported states for per-app/counters confirmed.

## Versioning / publish
- [ ] `VERSION` matches release (1.0.0).
- [ ] `CHANGELOG.md` updated with real, verified changes.
- [ ] Tag `v1.0.0` only after all required platform gates pass.
- [ ] GitHub Release assets attached by CI; checksums recorded.
- [ ] README/install docs match actual artifact names and real availability.
