# VICTORIA — OpenCode Final Handoff

**Purpose:** everything an independent engineer needs to inspect, build,
verify, and release VICTORIA v1.0.0 without guessing. Written from the
actual tree in this repository (no Arena-internal assumptions).

**Status in one line:** source-complete and audit-clean (170 checks);
**zero verified native builds/installers/signatures exist**. First job in
OpenCode: run the four GitHub Actions workflows (or local native builds)
and record real evidence. Do not tag v1.0.0 until the release gate at the
end of this document passes.

---

## 1. Project architecture

- **Shared UI (all platforms):** Flutter/Dart package `shared/flutter_ui/`
  — `models.dart` (data + capability states), `aggregator.dart` (counter
  deltas → speeds, reset handling), `method_channel_gateway.dart`
  (MethodChannel `victoria/network`), `speed_test_service.dart` (manual-only
  tests), `monitoring_controller.dart` (foreground-only lifecycle: start on
  resume, stop+cancel on inactive/paused/detached), `theme.dart` (5 themes),
  `widgets.dart` (circular gauges/donuts only — no line charts),
  `screens.dart`, `app.dart`.
- **Platform shells (separate entrypoints, never the default counter app):**
  Windows `windows/src/flutter_app/lib/main_windows.dart`,
  macOS `macos/src/flutter_app/lib/main_macos.dart`,
  Android `android/lib/main_android.dart`,
  iOS `ios/lib/main_ios.dart`.
  All builds MUST pass `-t lib/main_<platform>.dart`.
- **Native layers:**
  - Windows: C#/.NET 8 (`windows/src/native_dotnet/`) — `GetIfTable2` /
    `MIB_IF_ROW2` 64-bit counters, JSON keys `receivedBytes`/`sentBytes`;
    per-app bytes = explicit `restricted` (ETW not enabled — connection
    counts are NEVER presented as bytes). C++ Flutter plugin
    (`windows/src/flutter_app/plugins/victoria_network/`) bridges Dart ↔
    C# over COM (`EnableComHosting`, CLSID/IID must match between
    `INativeNetworkService.cs`/`NativeNetworkService.cs` and the `.cpp` —
    audit-checked) and is linked into the committed generated runner.
  - macOS: Swift plugin (`macos/src/native_swift/VictoriaMacOSPlugin.swift`,
    copy also in `macos/Runner/` + pbxproj-registered). Explicit
    start/stop `NWPathMonitor`; counters **Restricted** pending
    NET_RT_IFLIST2; sandbox entitlements include `network.client`.
  - Android: Kotlin plugin
    (`android/android/app/src/main/kotlin/com/victoria/network/`,
    registered in `MainActivity.configureFlutterEngine`). Device-total
    counters only in summed rows (no own-UID double count); Usage Access
    via AppOps → `permission_required`; `isActive` from real
    `UsageStatsManager` events. No `QUERY_ALL_PACKAGES`.
  - iOS: Swift plugin (`ios/App/NativeModule/`, copy in `ios/ios/Runner/` +
    pbxproj-registered via AppDelegate). Per-app/counters **Unsupported**
    (no such iOS API).
- **Rust:** `shared/rust_core/` — tested C-ABI crate, **deliberately not
  linked** (no measured hotspot at 1 Hz sampling). Do not claim integration;
  link only after on-device profiling justifies it.
- **Capability honesty (core product rule):** every feature reports
  Supported / PermissionRequired / Restricted / Unsupported with a reason.
  Nothing is simulated. Monitoring is foreground-only; speed tests run
  ONLY on explicit user taps (TCP-connect latency labelled as such — not
  ICMP ping; jitter = std. deviation of connect samples, labelled in UI);
  no telemetry/background/autostart anywhere (audit machine-checks this).

## 2. Technology stack (pinned)

Flutter **3.24.5** / Dart 3.5.4 · .NET **8** · Gradle **8.4** · AGP **8.3.0** ·
Kotlin **1.9.22** · Android compile/target SDK **34** · NDK **23.1.7779620** ·
JDK **17** (Gradle 8.3/8.4 do not support JDK 21) · Xcode (latest on
`macos-latest`) · WiX **4.0.5** · Inno Setup 6 · Python 3 (audit).

## 3. Directory structure

```
windows/{src/flutter_app(+plugins/victoria_network),src/native_dotnet,installer,scripts,tests}
macos/{src/flutter_app,src/native_swift,installer,scripts,tests}
android/{lib,android/(gradle root: app/,settings.gradle.kts,...),assets,scripts,tests}
ios/{lib,ios/(Runner),App/NativeModule,Assets,Scripts,Tests}
shared/{flutter_ui,rust_core,core,models,interfaces,documentation}
releases/{windows,macos,android,ios}/   # CI landing zone; binaries NEVER committed
docs/{architecture,development/}        # AUDIT-REPORT.md is the evidence record
.github/workflows/build-{windows,macos,android,ios}.yml
scripts/audit_check.py                  # 170 checks; must pass before/after changes
VERSION                                 # single source of truth: 1.0.0
```

## 4. Build commands (per platform, from a native machine/runner)

- **Windows** (PowerShell): `flutter pub get` → `flutter analyze --no-fatal-warnings`
  → `flutter test` → `dotnet test windows/tests` →
  `flutter build windows --release -t lib/main_windows.dart` →
  `dotnet publish` C# (COM hosting) → stage to `releases/windows/staging` →
  WiX MSI (`-dVersion` from VERSION) + Inno Setup. One-shot:
  `windows/scripts/build-release.ps1 [-CertThumbprint <sha1>]`.
- **macOS** (Bash): `flutter build macos --release -t lib/main_macos.dart`,
  `swift test` in `macos/src/native_swift`, Developer ID sign (hardened
  runtime) → `notarytool submit --wait` → staple → DMG + PKG.
  One-shot: `macos/scripts/build-release.sh` (+ env in §6).
- **Android** (Bash, JDK 17): `flutter build apk --release -t lib/main_android.dart`
  and `flutter build appbundle --release -t lib/main_android.dart`;
  `sdkmanager "platforms;android-34" "build-tools;34.0.0" "ndk;23.1.7779620"`;
  signing via generated `android/android/key.properties`; verify with
  `apksigner verify`. One-shot: `android/scripts/build-release.sh`.
- **iOS** (Bash): `swift test` in `ios/App/NativeModule`; signed:
  temp-keychain import → `xcodebuild archive` (workspace `ios/Runner.xcworkspace`,
  `DEVELOPMENT_TEAM=$TEAM_ID`, Manual) → `-exportArchive` with
  `ios/App/ExportOptions.plist` (TEAMID0000 substituted). Validation-only:
  `flutter build ios --release --no-codesign -t lib/main_ios.dart`.
  One-shot: `ios/Scripts/build-release.sh` (+ env in §6).

Expected artifacts: `VICTORIA-Windows-v1.0.0-Setup.exe` + `.msi`,
`VICTORIA-macOS-v1.0.0.dmg` + `.pkg`, `VICTORIA-Android-v1.0.0.apk` + `.aab`,
`VICTORIA-iOS-v1.0.0.ipa` — in `releases/<platform>/`, published via GitHub
Releases only (never committed).

## 5. Tests (exact commands)

- Dart logic: `cd shared/flutter_ui && dart test test/logic_test.dart` → 6 tests.
- Widget: `flutter test test/widget_test.dart` → 3 tests.
- Rust: `cd shared/rust_core && cargo test` → 5 tests.
- Windows: `dotnet test windows/tests` (xUnit; parses real JSON contract,
  MIB_IF_ROW2 layout guard) — needs .NET 8 SDK on Windows.
- Swift: `swift test` in `macos/src/native_swift` and `ios/App/NativeModule`
  — needs macOS/Xcode.
- Kotlin host test: `android/tests/VictoriaNetworkPluginTest.kt` (JUnit;
  framework-bound paths need device/emulator).
- Audit: `python3 scripts/audit_check.py` (170 checks; zero HTML, secrets,
  entrypoints, COM GUID parity, MethodChannel parity, installer refs,
  bundle IDs, entitlements, CI pins, no-background rules).

## 6. Environment variables / secrets (GitHub Actions secrets only)

| Platform | Secrets |
|---|---|
| Windows | `WINDOWS_CODESIGN_CERT_THUMBPRINT` (optional; omission = unsigned, reported as such) |
| macOS | `MACOS_DEVELOPER_ID_CERT_P12_BASE64`, `MACOS_DEVELOPER_ID_CERT_PASSWORD`, `MACOS_DEVELOPER_ID_APPLICATION`, `MACOS_DEVELOPER_ID_INSTALLER`, `APPLE_ID`, `APPLE_APP_SPECIFIC_PASSWORD`, `APPLE_TEAM_ID` |
| Android | `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` |
| iOS | `IOS_TEAM_ID` (→ `TEAM_ID`), `IOS_DISTRIBUTION_CERT_P12_BASE64`, `IOS_DISTRIBUTION_CERT_PASSWORD`, `IOS_PROVISIONING_PROFILE_BASE64` |

Never commit keystores/certs/`key.properties` (`.gitignore` covers them;
audit scans for leaks). Tag builds fail fast when required secrets are missing.

## 7. Platform-specific requirements

- **Windows:** VS 2022 C++ workload (preinstalled on `windows-latest`),
  .NET 8, WiX 4.0.5, Inno Setup 6. COM server registers via
  `Victoria.WindowsNative.comhost.dll` (regsvr32 in build script).
  Verify: exe metadata (VICTORIA), counters via GetIfTable2, install →
  launch → uninstall, no leftovers. Authenticode needs the cert secret.
- **macOS:** `macos-latest` + Xcode; bundle `com.victoria.macos`; sandbox +
  network.client; Developer ID + hardened runtime + `notarytool` +
  stapling are mandatory for a distributable build — unsigned/ad-hoc is
  local-validation only. Verify lifecycle: monitoring stops on inactive.
- **Android:** JDK 17 (not 21), SDK 34 + NDK 23.1.7779620, Gradle 8.4;
  applicationId/namespace `com.victoria.app`; Usage Access is a
  user-granted special permission — test both granted and denied paths on
  a device/emulator; compilation alone does NOT verify permission handling.
- **iOS:** bundle `com.victoria.app`; distribution requires cert + profile
  matching that ID + `IOS_TEAM_ID`; unsigned validation build
  (`--no-codesign`) must never be shipped as an IPA release.

## 8. Previous audit findings (summary — full record in AUDIT-REPORT.md)

Two extreme audits + Phase 6–9 engineering. Fixed in code (not docs):
explicit entrypoints; Windows 64-bit counters + unified contract + COM
bridge; installer exe name/WiX components/dynamic version; Android
double-counting, `isActive`, UsageStats use; Swift init-started monitors →
explicit lifecycle; SwiftPM test paths; speed-test timing/labels/
cancellation; signing pipelines + secret-name consistency; workflow pinning
(Flutter 3.24.5, WiX 4.0.5, Android SDK packages); Gradle 8.4 wrapper;
Android `android/android` layout; macOS network.client entitlement;
production bundle IDs/names/icons; accessibility semantics on gauges.
Audit grew 30 → 170 checks; every fix has a regression guard.

## 9. Remaining blockers (exact)

1. **No native build has ever completed** — needs `windows-latest`,
   `macos-latest` (×2), `ubuntu-latest` runners (or local equivalents).
2. **No signing identities** — all four platforms (see §6 table).
3. **No install/launch/uninstall/runtime verification** on any platform.
4. Feature limits by OS design: macOS counters Restricted (NET_RT_IFLIST2
   not implemented), Windows per-app bytes Restricted (ETW), iOS per-app
   Unsupported, Rust unlinked pending profiling.

## 10. Exact next steps for OpenCode

1. `python3 scripts/audit_check.py` — expect 166 PASSED. Skim
   `docs/development/AUDIT-REPORT.md` for the full evidence trail.
2. Create the GitHub repo, push, add secrets (§6), run the four workflows
   via workflow_dispatch; record run IDs + artifact SHA-256 (step summaries).
3. Fix any real build failures at root cause (add audit regression checks
   for each — follow the existing pattern in `audit_check.py`).
4. Verify artifacts: install → launch → real data → manual speed test →
   lifecycle (inactive stops everything) → permissions → uninstall →
   no leftovers/background processes.
5. With secrets: signed Windows installers (Authenticode verify), macOS
   Developer ID + notarization ACCEPTED + stapled (`xcrun stapler validate`,
   `spctl`), signed Android APK/AAB (`apksigner verify`), signed IPA
   (`codesign --verify`, provisioning check).
6. Append results (sizes, SHA-256, run IDs, commit SHA) to AUDIT-REPORT.md;
   re-run audit; only then tag `v1.0.0` and publish via GitHub Releases.

## 11. GitHub integration recommendations

- Default branch `main`; protect it; releases only from tag `v1.0.0`
  pushed by a maintainer (workflows already gate publishing on verified
  artifacts and fail without secrets on tags).
- Keep `releases/` in git limited to README/`.gitkeep` (already gitignored
  otherwise) — binaries live in GitHub Releases + Actions artifacts.
- Pin actions by major version as today; consider Dependabot for
  flutter-action/setup-* minor bumps (re-run audit + builds after bumps).
- Environment `release` with required reviewers for tag workflows is a
  good next hardening step (not yet configured — deliberate, documented here).
