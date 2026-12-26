# VICTORIA — Source-by-Source Feature and API Mapping

**Audit date:** 2026-12-25
**Status:** mapping complete; all Go items remain uncompiled and untested.
**Rule:** the legacy files remain the behavioral references until their Go replacements pass parity tests.

## 1. Shared Dart application sources

| Legacy source | Existing behavior/API to preserve | Go destination | Current state and required verification |
|---|---|---|---|
| `shared/flutter_ui/lib/victoria_ui.dart` | Public exports for shared UI, models, gateway, controller, diagnostics, and themes | Package-level Go API is not required; compose through `internal` and `ui` | Documentation only; verify no Flutter dependency remains in target imports |
| `lib/src/models.dart` | `ConnectionKind`, `ConnectionSummary`, `InterfaceCounters`, `SpeedSample`, `AppUsageInfo`, `QualityMetrics`, `SpeedTestResult`; binary byte/rate formatting | `internal/models/models.go` | Partial source counterpart. Preserve field meanings and unavailable values; add contract/parity tests for all formatting and null cases |
| `lib/src/capability.dart` | Four capability states and reasons; `VictoriaPlatformGateway` methods | `internal/capability/result.go`, `internal/platform/provider.go` | Result type and provider interface exist. Real providers and permission-state tests do not |
| `lib/src/aggregator.dart` | First-sample baseline, two-second deltas, reset lower bound, four-sample rolling average | `internal/monitoring/aggregator.go` | Source exists but is untested. Reconcile non-positive-time baseline behavior and reset/window behavior with Dart before declaring parity |
| `lib/src/method_channel_gateway.dart` | Channel `victoria/network`; capability envelope `{state,reason,permission,value}` and six methods | Replace channel transport with direct Go provider calls; keep the old envelope as a compatibility reference during migration | No MethodChannel target may remain. Add golden contract tests for state names and value field names |
| `lib/src/monitoring_controller.dart` | Two-second foreground polling; no overlapping refresh; session totals; manual-only diagnostics; cancellation on stop | `internal/monitoring/controller.go` | Substantial draft exists but has no tests and is not compiled. Verify late-callback suppression, stop/restart, totals, errors, and cancellation |
| `lib/src/speed_test_service.dart` | Ten TCP-connect probes; mean/standard-deviation jitter/failure loss; Cloudflare download/upload; body-only download timing; upload timing; timeouts and cancellation | `internal/speedtest/service.go` | Draft exists but is untested. Preserve methodology and defaults; compare timeout/error behavior and avoid adding automatic activity |
| `lib/src/theme.dart` | Five exact palettes and Material color roles | `ui/theme/theme.go`, `internal/config/settings.go` | Draft exists but is untested. Verify colors and light/dark roles; document that legacy shells initially select blue while Go draft also persists a theme preference |
| `lib/src/widgets.dart` | Circular gauge, two-segment donut, unavailable-state card, not-measured text | `ui/components/ring.go`, labels/cards in `ui/app.go` | Draft exists but is untested. Add Fyne test-driver rendering/interaction tests and verify no fabricated values |
| `lib/src/screens.dart` | Home, Applications, Usage, Network, Speed Test, Settings screens; app list; permission-settings action; privacy/about content | `ui/app.go` and any subsequent Go screen files | Partial UI exists but is unbuilt. Port every screen and empty/error/permission state; update About text only after the Go architecture actually replaces legacy labels |
| `lib/src/app.dart` | Responsive 900-pixel breakpoint; six desktop pages with Applications, five mobile pages; foreground start/stop hooks | `ui/app.go`, `cmd/victoria/main.go` | Draft uses Fyne tabs and lifecycle hooks but is unbuilt. Add responsive/navigation/lifecycle tests |

The four files `android/lib/main_android.dart`, `ios/lib/main_ios.dart`, `macos/src/flutter_app/lib/main_macos.dart`, and `windows/src/flutter_app/lib/main_windows.dart` are identical eight-line entry points. Each initializes Flutter and mounts `VictoriaApp` with `MethodChannelVictoriaGateway`. Their single Go counterpart is `cmd/victoria/main.go`; it currently selects `UnsupportedProvider` and therefore does not yet provide equivalent OS behavior.

## 2. Platform data/API contract mapping

The existing wire method names are the compatibility baseline:

| Method | Value contract | Windows legacy source | macOS/iOS legacy source | Android legacy source | Go target |
|---|---|---|---|---|---|
| `getConnectionSummary` | `kind`, `status`, optional `name`, optional `linkRateMbps` | C++ bridge derives a summary from the first `GetIfTable2` row; type 71 → Wi-Fi, type 6 → Ethernet, otherwise other | Swift `NWPathMonitor`; unknown before first path update | Kotlin `ConnectivityManager`/`NetworkCapabilities`; nullable Wi-Fi link rate; SSID intentionally not read | `internal/platform` providers; preserve nullable values and actual OS facts |
| `getInterfaceCounters` | Array of `name`, `receivedBytes`, `sentBytes`; optional `capturedAt` is added by Dart | C# `GetIfTable2`/`MIB_IF_ROW2`, 64-bit `InOctets`/`OutOctets` | iOS unsupported; macOS restricted pending `NET_RT_IFLIST2` implementation | Kotlin returns one device-total row from `TrafficStats` | Go provider per OS; no duplicate overlapping rows and no estimates |
| `getAppUsage` | Array of `id`, `name`, `downloadedBytes`, `uploadedBytes`, `isActive`, or capability error | C# returns restricted: elevated ETW is not enabled | iOS unsupported; macOS restricted | Kotlin checks Usage Access, UID byte counters, and real activity events; returns permission-required without permission | Go provider per OS; permission and lifecycle tests required |
| `openPermissionSettings` | Boolean or capability error | Restricted; no flow exists | iOS unsupported; macOS unsupported | Kotlin opens Android Usage Access settings when a foreground activity exists | Explicit provider result; test activity/window availability |
| `startMonitoring` / `stopMonitoring` | Lifecycle release operations | Pull-based no-op hooks | Create/cancel one `NWPathMonitor`; idempotent | Pull-based no-op hooks | Go controller lifecycle and provider hooks; prove no work after stop |

## 3. Native implementation sources

| Legacy sources | Function to migrate | Disposition after validated Go replacement |
|---|---|---|
| `windows/src/native_dotnet/INativeNetworkService.cs`, `NativeNetworkService.cs` | Windows interface enumeration, 64-bit counters, restricted app-usage result, COM GUID contract | Replace COM/.NET with direct Go Windows API integration; preserve field meanings and restricted state |
| `windows/src/flutter_app/plugins/victoria_network/windows/victoria_network_plugin.cpp` and its public header | COM activation, JSON parsing, MethodChannel adaptation, connection-summary derivation | Remove application bridge after Go provider tests/build pass; no handwritten C++ remains in final application |
| `windows/src/flutter_app/windows/runner/*`, generated registrant files, CMake/window sources | Flutter window and generated runner glue | Replace with Go/Fyne executable/package; retain only required declarative packaging metadata |
| `macos/src/native_swift/VictoriaInterfaces.swift`, `VictoriaMacOSPlugin.swift`, `Package.swift` | Interface names, path monitor, restricted counters/app usage | Replace with Go/macOS integration or explicit capability result; remove Swift only after macOS validation |
| Duplicate `macos/src/flutter_app/macos/Runner/VictoriaMacOSPlugin.swift` | Byte-identical copy of the Flutter-facing plugin | Duplicate active implementation; remove only with the validated replacement |
| `ios/App/NativeModule/VictoriaInterfaces.swift`, `VictoriaNetworkPlugin.swift`, `Package.swift` | Interface names, path monitor, unsupported counters/app usage | Replace with Go/iOS integration or explicit capability result; validate on macOS/Xcode |
| Duplicate `ios/ios/Runner/VictoriaNetworkPlugin.swift` | Byte-identical copy of the iOS plugin | Duplicate active implementation; remove only with the validated replacement |
| `android/android/app/src/main/kotlin/com/victoria/network/VictoriaNetworkPlugin.kt` | Connectivity, device counters, Usage Access, per-UID counters, activity state, settings intent | Replace with Go/JNI or another strictly Go-owned native-runtime integration proven by Android builds/tests; do not silently retain Kotlin |
| `android/.../MainActivity.kt`, generated registrant, Gradle Kotlin DSL | Flutter activity and generated/build glue | Replace with Fyne mobile packaging and declarative manifest/build metadata where required |
| `shared/rust_core/src/lib.rs` | Counter delta, rolling average, C ABI, Rust unit tests | Port test cases to Go; remove Rust/C ABI only after Go aggregator parity and target builds pass |

Generated Flutter runner files are inventoried separately from handwritten product logic. They still violate the strict final language inventory if left as active application source; generated declarative/platform glue must be explicitly accounted for rather than ignored.

## 4. Automation and tests

| Legacy source | Function to migrate | Disposition after validated Go replacement |
|---|---|---|
| `scripts/audit_check.py` | Static integration/privacy/structure audit | Rewrite equivalent checks in Go or replace with declarative CI validation; keep Python only as historical reference until then |
| `android/scripts/*.sh`, `ios/Scripts/*.sh`, `macos/scripts/*.sh` | Build/structure validation | Replace with Go automation or declarative CI after equivalent checks pass |
| `windows/scripts/*.ps1` | Windows build/validation | Replace with Go automation or declarative packaging configuration |
| Apple `Podfile` files and CocoaPods/Flutter project files | Native dependency/build integration | Remove with Flutter/Swift replacement; retain only required Fyne packaging metadata |
| `shared/flutter_ui/test/logic_test.dart`, `widget_test.dart` | Aggregator/model cases, responsive UI, manual speed test, lifecycle stop | Port every meaningful case to Go with Fyne test driver |
| Android Kotlin, Apple Swift/XCTest, Windows xUnit tests, Rust unit tests | Native counters, lifecycle, JSON/COM contracts, aggregation | Port meaningful cases to Go; run old tests only where useful as a reference, never as Go validation |

## 5. Parity issues requiring explicit tests

1. **Aggregation edge cases:** Dart updates its previous snapshot before rejecting a non-positive elapsed interval; the Go draft currently returns before updating it. Dart also retains rolling windows on a reset while the Go draft clears them. These differences must be resolved deliberately and tested rather than hidden.
2. **Model availability:** nullable OS values must remain unavailable, not become zero. Verify connection names/rates, quality fields, app activity, and empty counter lists.
3. **Counter consistency:** Android returns one device-total row to avoid double counting. Preserve that rule; verify Windows and any future provider does not sum overlapping scopes.
4. **Session totals:** counter resets must be marked as lower bounds. Add reset, reconnect, clock, empty-list, and unsupported-provider tests.
5. **Diagnostics:** TCP-connect latency is not ICMP ping. Download excludes connection/TLS/TTFB time; tests never start automatically; stop cancels active operations.
6. **UI parity:** all six desktop pages and five mobile pages, five themes, app list/permission action, empty states, errors, and privacy text require Fyne interaction tests.
7. **Settings compatibility:** identify and migrate any persisted theme data if present on user devices. No existing database or authentication store was found; do not invent a migration format without evidence.

No source in this mapping has been removed or rewritten by this audit.
