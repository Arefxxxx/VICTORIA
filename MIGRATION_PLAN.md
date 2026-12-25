# VICTORIA — Go + Fyne Migration Plan

**Status:** Phase 1 repository audit documented. No Go/Fyne implementation has been built or validated yet.
**Target:** one Go application using Fyne for Windows, macOS, Android, and iOS, with honest platform limitations.

## 1. Repository audit

### Canonical repository and history

- Remote verified: `https://github.com/Arefxxxx/VICTORIA.git`.
- GitHub default branch: `main`.
- `origin/main` was fetched and matches local base `3a9151921daad7c9a81986952a999f219890ae46`.
- Local checkout is shallow/grafted. Remote history visible through GitHub contains the initial source snapshot and the subsequent documentation commit.
- The session checkout is `/home/user/VICTORIA`, on `arena/e809f8e0-victoria`; no repository was copied, moved, renamed, or switched.
- The working tree already contains uncommitted repairs and untracked files. They are preserved and must be reconciled before any old architecture is removed.

### Inventory

The checkout contains 256 files (including untracked files), approximately 833 KB. There are no `.go`, `go.mod`, or `go.sum` files. No Go or Fyne toolchain/dependency is installed in the available environment.

Active implementation technologies currently present:

| Area | Current implementation |
|---|---|
| Shared UI and business logic | Flutter/Dart under `shared/flutter_ui/` |
| Platform entry points | Dart under `windows/`, `macos/`, `android/`, and `ios/` |
| Windows native | C#/.NET 8, C++ Flutter runner/COM bridge, WiX/Inno/PowerShell |
| macOS native | Swift/Flutter runner, Network framework, SwiftPM |
| Android native | Kotlin/Flutter/Gradle, Android APIs |
| iOS native | Swift/Flutter/Xcode |
| Optional core | Rust C-ABI crate, currently documented as unlinked |
| Automation | Python audit/helper, Bash/PowerShell scripts, GitHub Actions |

### Existing product features and migration matrix

| Feature | Current implementation | Go + Fyne migration disposition | Validation required |
|---|---|---|---|
| Dashboard and navigation | Flutter screens, responsive rail/bottom navigation | Port to Fyne screens/navigation; preserve responsive layout | UI initialization and responsive tests |
| Live download/upload | Dart controller samples native counters every 2 seconds | Port sampling and aggregator to Go; no timer after stop | Counter, timing, reset, and lifecycle tests |
| Session totals and charts | Dart session counters, circular gauges, donut | Port models/aggregation; reproduce gauges/donut with Fyne canvas/widgets | Empty, loading, error, and data tests |
| Connection information | Native platform summaries through `victoria/network` | Define Go capability models and platform providers | Real OS data and unavailable-state tests |
| Windows counters | C# `GetIfTable2`/`MIB_IF_ROW2` over COM | Replace with smallest Go-compatible Windows API layer; do not retain C# | Windows x64 build, ABI/counter tests |
| macOS connection/counters | Swift `NWPathMonitor` and `getifaddrs`; byte counters restricted | Investigate Go-compatible path/counter APIs; retain explicit restricted state if unavailable | macOS build and real-device tests |
| Android device totals | Kotlin `TrafficStats` | Implement Go-compatible Android counter source or honest unsupported state | Android build and device tests |
| Android per-app usage | Kotlin `NetworkStatsManager` + Usage Access | Requires a Go-compatible Android integration; never infer per-app bytes | Granted/denied permission and lifecycle tests |
| iOS connection/counters | Swift `NWPathMonitor`; counters/per-app unsupported | Use Go/Fyne mobile lifecycle and smallest necessary integration; document unsupported metrics | macOS/Xcode/device build and tests |
| Manual speed test | Dart sockets and HTTP client with timeout/cancellation | Port to Go `net`/`net/http`; manual trigger only | Timeout, cancellation, offline, and manual-only tests |
| Themes | Five in-memory Flutter palettes | Port palette to Fyne theme and persistent configuration | Theme persistence and UI tests |
| Settings | Theme selection and privacy/about text | Add preferences, monitoring controls, permission status, and complete About information | Settings and permission-state tests |
| Privacy/lifecycle | Foreground controller and native start/stop hooks; no declared background services | Enforce Go lifecycle cancellation and no telemetry/autostart | Close/background/resume tests on each platform |
| Tests | Dart, Kotlin, Swift, C# tests | Replace with Go unit/integration tests; preserve historical records only | Real test execution, not source presence |
| CI/release | Flutter/native workflows and installers | Replace only after Go application builds and tests pass | Four target builds, packaging, signing, install validation |

### Product gaps to close during migration

The existing settings screen does not yet provide persistent preferences, monitoring controls, or a dedicated permission-status view. Speed-test cancellation exists in the controller/service but there is no explicit Cancel button in the current screen. These are migration requirements, not features to claim as already complete.

## 2. Platform compatibility findings

Upstream Fyne documentation identifies Go 1.22 or later, a C compiler/system development tools, and mobile packaging commands for Android and iOS. That does **not** make a desktop binary automatically usable on mobile. Android requires Android SDK/NDK tooling; iOS requires macOS/Xcode and signing/provisioning. Network counter and permission APIs remain platform-specific.

No target platform has been built or tested in this environment. Compatibility statements below are therefore investigation findings, not build claims.

## 3. Migration phases and safety gates

1. **Phase 1 — Audit:** complete with this document and the companion status/architecture/test/release documents.
2. **Phase 2 — Foundation:** source-only Go module, models, configuration, lifecycle, monitoring, speed-test, and Fyne UI structure has been added. It is **not compiled or tested**. Do not download dependencies without explicit approval.
3. **Phase 3 — Features:** port each feature and its tests; document any OS limitation instead of simulating data.
4. **Phase 4 — Platforms:** validate actual Go/Fyne builds and packaging on suitable Windows, macOS, Android, and iOS environments.
5. **Phase 5 — Tests:** run core, UI, lifecycle, privacy, network, and platform tests.
6. **Phase 6 — Release:** replace old workflows/installer configuration only after replacement validation; distinguish unsigned from signed artifacts.

**Removal gate:** no Flutter/Dart/C#/.NET/C++/Swift/Kotlin/Rust/Python application source or obsolete build configuration may be deleted until its replacement has been implemented and validated. Git history and useful documentation will be preserved.

## 4. Immediate blocker

Go, gofmt, Fyne modules, Android SDK/NDK, and Apple build tools are unavailable. The sandbox also cannot reach the official Go download host. The next executable step requires explicit approval for a specific reachable installation or remote-CI toolchain setup, with size, location, effects, and alternatives explained to the user. No download or installation has been performed.
