# VICTORIA — Arena AI Handoff

## Repository (canonical)
- GitHub: https://github.com/Arefxxxx/VICTORIA.git
- Branch: `main`
- Local canonical path used for this handoff: `D:\ALF4xxxPanel\06_PROJECT_TEMPLATES\APP\victoria\VICTORIA`
- Current release version: `1.0.0` (`VERSION`)
- Git state at handoff: clean working tree synced with `origin/main` (see Final Report for commit hash).

## Product objective
VICTORIA is a premium, privacy-first internet usage & network monitoring app for Windows, macOS, Android, and iOS. It shows live download/upload speeds, session totals, connection info, network quality, and manual speed tests. It must be honest about OS-limited capabilities (never fabricate data).

## Non-negotiable product constraints
- Monitoring runs **only while app is open/foreground**. No background service, no tray/background execution after close.
- **No automatic startup**.
- **No telemetry/analytics/tracking/cloud sync/auto update checks**.
- **Speed tests only on explicit user action** (manual tap). No automatic tests.
- **No unnecessary internet traffic** by the app itself.
- **Never fake unavailable network statistics**. Use explicit states: supported / permission_required / restricted / unsupported.
- Preserve existing architecture and implemented features; do not migrate to Go/Fyne.

## Actual architecture (verified)
- **Shared UI:** Flutter/Dart (`shared/flutter_ui/`)
  - `lib/src/models.dart` — data models (`ConnectionSummary`, `InterfaceCounters`, `SpeedSample`, `AppUsageInfo`, `QualityMetrics`, `SpeedTestResult`), formatters.
  - `lib/src/capability.dart` — honesty contract (`CapabilityKind`, `CapabilityResult<T>`, `VictoriaPlatformGateway`).
  - `lib/src/method_channel_gateway.dart` — MethodChannel `victoria/network` gateway; maps missing plugin/empty reply/errors to honest unsupported/restricted states.
  - `lib/src/aggregator.dart` — counter-delta to Mbps (rolling window), handles first sample/reset/non-advancing clock.
  - `lib/src/speed_test_service.dart` — manual-only TCP-connect latency probes ("ping" = TCP connect latency, not ICMP), body-only download timing, upload timing, timeouts + cancellation.
  - `lib/src/monitoring_controller.dart` — foreground lifecycle owner; starts/stops native monitoring, periodic refresh, explicit `runSpeedTest()` / `measureQuality()` only.
  - `lib/src/app.dart` — app shell + `WidgetsBindingObserver` lifecycle enforcement (start on resumed, stop on inactive/paused/detached/hidden).
  - `lib/src/screens.dart`, `widgets.dart`, `theme.dart` — UI (circular gauges/donuts, 5 themes).
  - Entrypoint export: `lib/victoria_ui.dart`.
- **Windows:** C#/.NET 8 native (`windows/src/native_dotnet/`) via `GetIfTable2`/`MIB_IF_ROW2` 64-bit counters; JSON keys `receivedBytes`/`sentBytes`. Per-app bytes = explicit `restricted` (ETW not enabled). C++ Flutter plugin bridge (`windows/src/flutter_app/plugins/victoria_network/windows/`) over COM (`EnableComHosting`, CLSID/IID must match C#). Flutter runner in `windows/src/flutter_app/windows/`.
- **macOS:** Swift plugin (`macos/src/native_swift/` and Runner copy `macos/src/flutter_app/macos/Runner/VictoriaMacOSPlugin.swift`, pbxproj-registered). Explicit start/stop `NWPathMonitor`; counters restricted pending NET_RT_IFLIST2. Sandbox entitlements include `network.client`.
- **Android:** Kotlin plugin (`android/android/app/src/main/kotlin/com/victoria/network/VictoriaNetworkPlugin.kt`, registered in `MainActivity`). Device-total counters only (no own-UID double count); Usage Access via AppOps -> `permission_required` when not granted; real `isActive` from `UsageStatsManager` events; opens usage-access settings. No `QUERY_ALL_PACKAGES`.
- **iOS:** Swift plugin (`ios/App/NativeModule/` and Runner copy `ios/ios/Runner/VictoriaNetworkPlugin.swift`, pbxproj-registered). Per-app/counters **Unsupported** by iOS API (honest). Monitoring lifecycle hooks no-op/symmetric.
- **Rust core:** `shared/rust_core/` C-ABI crate (tests present). **Intentionally not linked**; do not link without measured hotspot.
- **Automation/CI:** `scripts/audit_check.py`; workflows `.github/workflows/build-{windows,macos,android,ios}.yml`; platform build scripts under each platform `scripts/`.

## What is implemented (source)
- Shared Flutter UI screens: Home, Applications (desktop rail), Usage, Network, Speed Test, Settings.
- Monitoring controller with foreground-only start/stop and native lifecycle hooks.
- Counter aggregation (delta/smoothing/reset handling).
- Manual speed test (TCP connect latency/jitter/loss + download/upload) with cancellation.
- Honest capability rendering (`NotAvailableCard` / `NotMeasured`).
- Native platform plugins/wiring for all 4 platforms (source-level).
- Installer/build config: WiX + Inno (Windows), macOS packaging scripts/entitlements, Android Gradle/signing config hooks, iOS export options/Xcode project.
- Docs, tests, audit script, CI workflows.

## Incomplete / not verified (must be completed by Arena AI on proper runners)
- **No verified native build/install/sign/notarization artifact for any platform.**
- Windows: real build + COM registration + runtime validation on Windows runner; .NET 8 runtime not installed on this machine (see test evidence); MSIX/installer signing not configured here.
- macOS: real counters (NET_RT_IFLIST2) still restricted; build/sign/notarize/DMG+PKG verification requires macOS+Xcode+Apple signing.
- Android: end-to-end Usage Access flow and real device/app usage validation; signed APK/AAB requires Android SDK/JDK/keystore secrets.
- iOS: real-device behavior validation; IPA archive/export/sign requires macOS+Xcode+Apple Developer signing.
- Flutter analyze/tests and Rust tests not executed here (Flutter/Rust toolchains not installed).

## Known issues / risks
- `dotnet test` for Windows native tests cannot run on this machine: build compiled, but testhost requires `Microsoft.NETCore.App 8.0.0` runtime (machine has 7.0.1 and 10.0.11). Install .NET 8 runtime/SDK to execute tests.
- Flutter/Dart toolchain absent locally; cannot run `flutter pub get/analyze/test` here.
- Rust toolchain absent locally; cannot run `cargo test` here.
- Android Gradle local.properties/SDK not present locally (expected; CI supplies).
- Speed test uses `speed.cloudflare.com` (real network). This is user-initiated only; ensure UX clearly states data transfer and handle offline/errors.
- iOS/macOS per-app byte counters are OS-restricted/unsupported by design; do not invent values.
- Windows per-app bytes are restricted (no ETW). Do not present connection counts as bytes.

## Security & privacy audit (source-level)
- No telemetry/analytics SDKs found in source. No background service/startup registration.
- No secrets/keystore/cert/private-key patterns found in tracked candidate files (scanned common patterns).
- `.gitignore` excludes secrets/signing material, local toolchains, build outputs, and release binaries.
- Android does not declare `QUERY_ALL_PACKAGES`; uses least-privilege Usage Access flow.
- macOS sandbox includes `network.client` entitlement (required for speed test sockets); no unnecessary entitlements added.
- Release/signing secrets must remain in CI secrets / local secure stores, never committed.

## How to work (required)
1. `git fetch origin` and confirm `origin/main`.
2. Read this file + `ARENA_TASKS.md` + `ARENA_ARCHITECTURE.md` + `ARENA_TEST_MATRIX.md` + `docs/development/AUDIT-REPORT.md`.
3. Make small, verified changes; run relevant tests/builds on real platform runners.
4. Commit meaningful changes; push to `origin/main` (no force-push).
5. Do not claim a platform works until built and tested.
