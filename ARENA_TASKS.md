# VICTORIA — Arena Tasks

Priority: P0 = release blocker, P1 = required for v1.0.0 quality, P2 = polish.

## P0 — Build/verify on real runners (no platform claims until done)
1. **Windows build+test (Windows runner)**
   - Install .NET 8 SDK/runtime + Flutter 3.24.5 + VS C++ workload + WiX/Inno.
   - Run: `dotnet test windows/tests/Victoria.WindowsNative.Tests.csproj -c Release`
   - Run: `flutter pub get && flutter analyze && flutter test` in `shared/flutter_ui` and `windows/src/flutter_app` (use `-t lib/main_windows.dart` for build).
   - Run `windows/scripts/build-release.ps1` (unsigned ok for dev; signed for release).
   - Acceptance: tests pass; app launches; live counters update; per-app shows restricted (honest); speed test runs only on tap; closing app stops monitoring; MSI+EXE produced.
2. **macOS build+test (macOS runner)**
   - Xcode + Flutter 3.24.5; `pod install` as needed.
   - Run Swift tests (`macos/src/native_swift` package / Xcode tests) and Flutter tests.
   - Build with `-t lib/main_macos.dart`; verify NWPathMonitor start/stop and honest restricted counters.
   - Acceptance: app runs, no background activity after close, speed test manual, DMG/PKG build scripts succeed.
3. **Android build+test (Ubuntu/macOS runner + device/emulator)**
   - JDK 17 + Android SDK/NDK as workflow; Flutter 3.24.5.
   - Run Kotlin unit tests where present; `flutter analyze/test`.
   - Build APK/AAB via `android/scripts/build-release.sh`.
   - Manual device test: grant/deny Usage Access, confirm permission_required state, confirm per-app rows only when granted, confirm monitoring stops on background/close.
4. **iOS build+test (macOS + Xcode)**
   - `pod install`, Flutter tests, Xcode tests.
   - Build/archive; confirm per-app/counters show Unsupported (honest), connection/quality/speed test behave.
   - Acceptance: IPA export works with signing configured.

## P1 — Functional completeness
5. **macOS real counters**: implement NET_RT_IFLIST2 byte counters in Swift plugin (if feasible) while keeping honest fallback. Acceptance: counters return supported values with `receivedBytes/sentBytes` or remain explicitly restricted with reason.
6. **Windows per-app clarity**: keep restricted unless ETW implemented (requires elevation/complexity). Ensure UI message is clear and non-misleading.
7. **Android permission UX**: verify "Open settings" button works from UI; refresh after returning from settings.
8. **Error/offline states**: verify speed test errors show friendly message; no crash on no-network.
9. **UI polish pass**: spacing/typography consistency, empty/loading/error states, accessibility labels/semantics, responsive at small/large sizes.

## P2 — Release hardening
10. **Signing**: configure Windows Authenticode cert, Apple Developer cert/profiles/notarization, Android upload keystore secrets (CI secrets only).
11. **CI green**: run all 4 workflows on GitHub Actions; fix runner-specific issues.
12. **Version/release**: confirm `VERSION`/changelog, tag `v1.0.0` only after release gate passes.
13. **Rust core decision**: only link if profiling shows measurable benefit; otherwise keep unlinked.

## Dependencies / toolchains (install before build)
- Flutter 3.24.5 (Dart 3.5.x), Git, Python 3.
- Windows: Visual Studio 2022 C++ desktop workload, .NET 8 SDK + .NET 8 Desktop runtime, WiX v4, Inno Setup 6.
- macOS/iOS: Xcode 15+, CocoaPods, Apple Developer account for signing/notarization.
- Android: JDK 17, Android SDK (API 34), build-tools 34.0.0, NDK 23.1.7779620, keystore for release.
- Rust (optional): stable toolchain only if linking core.
