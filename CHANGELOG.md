# Changelog

All notable changes to VICTORIA are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
versioning follows [Semantic Versioning](https://semver.org/).

## [1.0.0] — development complete, NOT YET RELEASED

Source-complete release candidate. No platform binaries, installers,
signatures, or notarization exist yet — see `OPENCODE_FINAL_HANDOFF.md`
for the exact native-build steps. Do not tag/publish until the gate passes.

### Added
- Shared Flutter/Dart UI (`shared/flutter_ui`): models, speed aggregator,
  MethodChannel gateway (`victoria/network`), manual-only speed-test service
  (TCP-connect latency labelled as such; body-only timing; timeouts +
  cancellation), monitoring controller with foreground-only lifecycle,
  five-theme dark UI with circular gauges/donuts only.
- Windows: C#/.NET 8 native service (`GetIfTable2`/`MIB_IF_ROW2` 64-bit
  counters, unified `receivedBytes/sentBytes` contract, per-app bytes
  explicitly Restricted) + C++ Flutter plugin COM bridge in the generated
  runner; WiX MSI + Inno Setup configs targeting `victoria_windows.exe`.
- macOS: Swift plugin registered in the generated Runner (explicit
  start/stop `NWPathMonitor` lifecycle); counters honestly Restricted
  pending NET_RT_IFLIST2; sandbox `network.client` entitlement.
- Android: Kotlin plugin registered in `MainActivity`; device-total
  counters without double-counting; real Usage Access flow
  (`permission_required` when not granted); real `isActive` from
  UsageStats events; Gradle 8.4 / AGP 8.3 / NDK 23.1 configuration.
- iOS: Swift plugin registered in the Runner; per-app/counters honestly
  Unsupported (no such iOS API); bundle id `com.victoria.app`.
- Branded VICTORIA icon sets for all four platforms; production bundle IDs
  (macOS `com.victoria.macos`) and Windows exe metadata.
- Rust core (`shared/rust_core`): unit-tested C-ABI crate, deliberately not
  linked (no measured hotspot) — see its README.
- Four real GitHub Actions workflows (pinned Flutter 3.24.5, correct
  runners/toolchains, fail-fast audit gate, SHA-256 artifact summaries,
  secure secret-based signing pipelines).
- `scripts/audit_check.py` — 165 integration/security checks.
- `OPENCODE_FINAL_HANDOFF.md` — independent continuation guide.

### Fixed (across the extreme audits)
Explicit per-platform entrypoints; Windows 32-bit counter/struct/contract
defects; Android double-counting and hardcoded `isActive`; Swift monitors
started in `init`; SwiftPM test paths outside package roots; speed-test
setup-time inclusion and “Ping” mislabelling; stale installer executable
references; invalid pubspec YAML; Android Gradle-root/collided build files.

### Known limitations
- No verified production builds/installers/signing/notarization yet (need
  native CI runners + signing secrets — see handoff).
- macOS interface byte counters: Restricted until NET_RT_IFLIST2 lands.
- Windows per-application bytes: Restricted (would require elevated ETW).
- iOS per-application usage: Unsupported (no OS API).
