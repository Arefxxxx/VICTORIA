# VICTORIA — Go + Fyne Migration Plan

**Status:** Phase 0 audit/inventory complete; Phase 1 foundation validation blocked pending the manually selected GitHub workflow result.
**Target:** one Go application using Fyne for Windows, macOS, Android, and iOS, with honest platform limitations.
**Current branch/base:** `arena/de50a0dd-victoria` at `4e3dde40529013d521d41d62e0efccf1e06a025d`.

## 1. Current repository audit

- Full-tree inventory: 274 files in 134 directories at audit time (273 tracked plus existing untracked `BUILD-REPORT.md`), 801,839 bytes.
- Legacy implementations remain active: Flutter/Dart shells and shared UI, Swift, Kotlin, C#, C/C++, Rust, Python, shell, PowerShell, and Ruby DSL build files.
- A Go 1.22.0/Fyne v2.8.5 foundation now exists under `cmd/`, `internal/`, and `ui/`, plus `go.mod` and `FyneApp.toml`.
- The Go entry point selects `platform.NewUnsupportedProvider`. There is no `go.sum`; no Go test/build has executed and no Fyne dependency has been downloaded.
- No HTML/CSS/JavaScript/TypeScript frontend, WebView, database implementation, authentication implementation, or release artifact was identified.
- Exact duplicate Dart entry points and duplicate Apple plugin files are recorded in `MIGRATION_INVENTORY.md`.

The complete source/feature/API mapping is in `FEATURE_MAPPING.md`. Dependencies are in `DEPENDENCY_INVENTORY.md`; actual build status is in `BUILD-REPORT.md` and `TEST_MATRIX.md`.

## 2. Existing product feature matrix

| Feature | Current implementation | Go + Fyne migration disposition | Validation required |
|---|---|---|---|
| Dashboard and navigation | Flutter screens, responsive rail/bottom navigation | Port to Fyne; preserve six desktop pages, five mobile pages, and 900-pixel breakpoint | UI initialization, responsive, and navigation tests |
| Live download/upload | Dart controller samples native counters every two seconds | Port sampling and aggregation to Go; no timer after stop | Counter, timing, reset, concurrency, and lifecycle tests |
| Session totals and charts | Dart session counters, circular gauges, donut | Port models/aggregation; reproduce gauges/donut with Fyne canvas/widgets | Empty, reset, lower-bound, and rendering tests |
| Connection information | Native platform summaries through `victoria/network` | Define Go provider implementations and preserve nullable values | Real OS data and unavailable-state tests |
| Windows counters | C# `GetIfTable2`/`MIB_IF_ROW2` over COM and C++ bridge | Replace with direct Go-compatible Windows API integration; do not retain C# COM | Windows x64 build, structure/layout, ABI, and counter tests |
| macOS connection/counters | Swift `NWPathMonitor` and `getifaddrs`; byte counters restricted | Investigate Go-compatible path/counter APIs; retain explicit restricted state if unavailable | macOS build and real-device tests |
| Android device totals | Kotlin `TrafficStats` | Implement a strictly Go-owned native-runtime/provider path or an honest unsupported state | Android build and device tests; no retained Kotlin application source |
| Android per-app usage | Kotlin `NetworkStatsManager`/UsageStats and `TrafficStats`, Usage Access | Requires a separately validated Go/JNI/native-runtime integration; never infer per-app bytes | Granted/denied permission and lifecycle tests |
| iOS connection/counters | Swift `NWPathMonitor`; counters/per-app unsupported | Use Fyne lifecycle and the smallest strictly Go-compatible integration; document unsupported metrics | macOS/Xcode/device build and tests |
| Manual speed test | Dart sockets and HTTP client with timeout/cancellation | Port to Go `net`/`net/http`; manual trigger only | Timeout, cancellation, offline, methodology, and manual-only tests |
| Themes | Five in-memory Flutter palettes; shells initially select blue | Port exact palette to Fyne; review existing Go preference persistence as a settings behavior change | Theme persistence/compatibility and UI tests |
| Settings/privacy/about | Theme selection, privacy and legacy technology text | Preserve settings and privacy; update technology text only when Go/Fyne is actually canonical | Settings and content tests |
| Privacy/lifecycle | Foreground controller and native start/stop hooks; no declared background services | Enforce Go lifecycle cancellation and no telemetry/autostart | Close/background/resume tests on each platform |
| Data/security | Local, nullable data contracts; no database or authentication implementation found | Preserve contracts where possible; do not add credentials, telemetry, or a new data store without evidence | Contract, permission, and credential-leak tests |
| Tests | Dart, Kotlin, Swift, C#, Rust, and unexecuted Go tests | Port meaningful cases to Go; old tests are references, not Go evidence | Real test execution |
| CI/release | Flutter/native workflows and installers | Replace only after Go application builds and tests pass | Four target builds, packaging, signing, install validation |

### Product gaps and parity risks

The existing settings screen does not persist theme changes and has no dedicated permission-status or monitoring-control view. The legacy speed-test controller supports cancellation on stop but has no explicit Cancel button. The Go draft adds some of these capabilities but is unvalidated; they must not be reported as existing parity until tested.

`FEATURE_MAPPING.md` records concrete differences to resolve, including aggregation clock/reset behavior, nullable values, counter scope, diagnostics methodology, responsive UI, and settings compatibility. No feature may be removed or replaced with simulated data to make the migration appear complete.

## 3. Platform compatibility findings

Upstream Fyne documentation identifies Go tools, a C compiler/system graphics development tools, Android SDK/NDK, and macOS/Xcode for iOS. Fyne mobile packaging supports Android, iOS device, and iOS simulator targets. These are requirements, not evidence that VICTORIA has been built.

Fyne v2.8.5 exposes `driver.RunNative` and Android VM/environment/context pointers for native-runtime calls. Android APIs such as `TrafficStats`, `NetworkStatsManager`, and Usage Access therefore need a deliberate Go-owned JNI integration design. The existing Kotlin plugin cannot remain under the strict one-language requirement. A provider may report an honest unsupported/restricted state only after the integration approach has been investigated and documented; it must not fabricate data.

No target platform has been built or tested in this environment. See `PLATFORM_COMPATIBILITY.md` for the platform matrix and upstream references.

## 4. Migration phases and safety gates

1. **Phase 0 — Complete audit:** complete. Full-tree inventory, source/feature/API mapping, dependency inventory, and controlled report are delivered.
2. **Phase 1 — Validate foundation:** blocked pending explicit Go/Fyne toolchain approval. Run formatting, module resolution, tests, and a real build; fix actual compiler/API issues.
3. **Phase 2 — Feature parity:** implement and test every shared behavior in Go. Resolve documented parity differences and preserve honest capability states.
4. **Phase 3 — Platform providers:** implement and validate Windows, macOS, Android, and iOS providers on suitable hosts. No support claim without a real build.
5. **Phase 4 — Duplicate removal:** only after each Go replacement is implemented, tested, and verified. Retire old Flutter/native/Rust/automation sources in controlled, recoverable steps; do not leave two active architectures.
6. **Phase 5 — Full validation:** rerun language/UI audits, `gofmt`, dependency validation, unit/integration/privacy tests, and supported-platform builds.
7. **Phase 6 — Packaging/release:** build on suitable hosts, verify installers/architectures/signatures, and publish only with separate permission.

**Removal gate:** no Flutter/Dart/C#/.NET/C++/Swift/Kotlin/Rust/Python application source or obsolete build configuration may be deleted until its replacement has been implemented and validated. Existing personal files, credentials, `.env` files, and unrelated resources remain untouched.

## 5. Immediate blocker and decision

Go, gofmt, Fyne modules, Android SDK/NDK, and Apple build tools are unavailable. The remote GitHub workflow dispatch previously returned HTTP 403 because the integration lacks Actions write authorization. Do not retry it unchanged or bypass permissions.

The user selected manual execution of the existing GitHub `go-validation.yml` workflow on `main`; no run has started and no result exists. The agent will not retry the denied dispatch or change permissions. The current branch has no remote branch, so a `main` run validates only the shared base commit. A later branch push and all platform SDK installations require separate approvals. No download or installation has been performed.
