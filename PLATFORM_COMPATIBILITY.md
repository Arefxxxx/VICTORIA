# VICTORIA — Platform Compatibility

**Status:** research/audit only; no target platform build has been performed.

Fyne upstream documents Go 1.22+, a C compiler/system development tools, and mobile packaging support. Actual network APIs, permissions, lifecycle behavior, and packaging still require platform validation.

| Platform | Go + Fyne feasibility | Required integration/tooling | Known data limitations | Current evidence |
|---|---|---|---|---|
| Windows | Feasible desktop target, not built | Go, C compiler/graphics development tools, Windows API layer, executable/installer tooling | Per-app byte accounting currently restricted; must not fabricate it | Existing C# uses `GetIfTable2`; Go provider not implemented |
| macOS | Feasible desktop target on macOS, not built | Go/Fyne, macOS host/Xcode for signing/package, optional native counter integration | Byte counters currently restricted pending real counter implementation | Existing Swift monitor and `getifaddrs`; Go provider not implemented |
| Android | Mobile packaging is documented by Fyne, not built here | Go mobile/Fyne tooling, Android SDK/NDK, device/emulator, signing | Per-app usage depends on Usage Access and OS APIs | Existing Kotlin uses `TrafficStats`, `NetworkStatsManager`, UsageStats; Go provider not implemented |
| iOS | Mobile packaging is documented by Fyne, not built here | macOS/Xcode, Apple Developer signing/provisioning, device/simulator | Per-app and interface byte counters currently unsupported | Existing Swift reports unsupported states; Go provider not implemented |

## Rules

- Do not claim that a desktop Go executable runs on Android or iOS without a mobile build.
- Do not claim per-application statistics where the OS does not expose them.
- Do not use a simulated counter or speed test as a production fallback.
- Android and iOS packaging/signing require separate toolchain approval and suitable runners.
- If a required OS API cannot be accessed from the smallest Go-compatible layer, ship the explicit `restricted`/`unsupported` state and document the limitation.

## References inspected

- Fyne upstream README and `v2.8.5` module metadata: `https://github.com/fyne-io/fyne`
- Go mobile overview: `https://go.dev/wiki/Mobile`
