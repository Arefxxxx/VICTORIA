# VICTORIA — Test Matrix

**Status:** source-only Go tests have been added but not run. Existing tests are legacy implementation tests and are not evidence of Go+Fyne correctness.

## Existing test inventory

| Area | Existing tests | Execution in this environment |
|---|---|---|
| Shared logic | Dart aggregator/capability/format tests | NOT RUN — Dart unavailable |
| Shared UI/lifecycle | Dart widget/controller tests | NOT RUN — Flutter unavailable |
| Windows native | C# xUnit JSON/layout tests and native ABI sources | NOT RUN — .NET/MSVC unavailable |
| Android | Kotlin test source | NOT RUN — JDK/Android SDK unavailable |
| macOS/iOS | Swift test sources | NOT RUN — Swift/Xcode unavailable |
| Rust | Rust unit tests in isolated crate | NOT RUN — Cargo unavailable |
| Repository audit | Python static integration audit | PASS — static checks only |

## Required Go + Fyne test matrix

| Test area | Required coverage | Status |
|---|---|---|
| Models/core | capability states, counter deltas, resets, clock edge cases, rolling windows, formatting, Rust parity | NOT RUN |
| Configuration | defaults, persistence, invalid config, no secrets | NOT RUN |
| Monitoring | first sample, rates, totals, empty/error states | NOT RUN |
| Lifecycle | start/resume/stop/close/background, no surviving timer | NOT RUN |
| Speed test | manual trigger, progress, timeout, cancellation, offline error | NOT RUN |
| Privacy | no telemetry/analytics/autostart/automatic speed test | NOT RUN |
| UI initialization | Fyne app/window/screens, responsive navigation | NOT RUN |
| Windows provider | real counters, x64 layout, unavailable states | NOT RUN |
| macOS provider | real path state, honest counter restriction | NOT RUN |
| Android provider | totals, permission granted/denied, lifecycle | NOT RUN |
| iOS provider | honest unsupported metrics and lifecycle | NOT RUN |
| Packaging | executable/APK/AAB/IPA/DMG/MSI as supported | NOT RUN |

A test is marked passed only when its command actually executes and its output is recorded.
