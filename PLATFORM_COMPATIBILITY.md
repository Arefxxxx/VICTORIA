# VICTORIA — Platform Compatibility Report

**Status:** upstream research and source audit only; **no target platform build has been performed**.
**Date:** 2026-12-25

## Requirements matrix

| Platform | Go + Fyne feasibility | Required integration/tooling | Existing data limitations | Current evidence |
|---|---|---|---|---|
| Windows | Feasible desktop target, **not built** | Go, C compiler/graphics development tools, direct Go Windows API integration, executable/installer tooling | Per-app byte accounting currently restricted; must not fabricate it | Existing C# uses `GetIfTable2`; C++ COM bridge exists; Go provider not implemented |
| macOS | Feasible desktop target on macOS, **not built** | Go/Fyne, macOS host/Xcode for package/signing, Go-compatible path/counter integration | Byte counters currently restricted; per-app usage restricted | Existing Swift monitor and `getifaddrs`; Go provider not implemented |
| Android | Mobile packaging is documented by Fyne, **not built** | Go mobile/Fyne tooling, Android SDK/NDK, device/emulator, signing, Go-owned JNI/native-runtime integration for OS APIs | Device totals and per-app usage depend on OS APIs and Usage Access | Existing Kotlin uses `TrafficStats`, `NetworkStatsManager`, UsageStats; no validated Go provider |
| iOS | Mobile packaging is documented by Fyne, **not built** | macOS/Xcode, Apple Developer signing/provisioning, device/simulator, Go-owned native-runtime integration where required | Per-app and interface byte counters currently unsupported | Existing Swift reports unsupported states; Go provider not implemented |

A desktop Go executable is not automatically usable on Android or iOS. Fyne documents separate `fyne package` flows for Android, iOS device, and iOS simulator. Android requires SDK/NDK tooling; iOS requires macOS/Xcode and appropriate signing/provisioning.

## Native API constraint

Fyne v2.8.5 documents `driver.RunNative(func(any) error) error`. Its `driver.AndroidContext` contains `VM`, `Env`, and `Ctx` `uintptr` values for JVM/JNI calls. This makes a strictly Go-owned Android provider possible only if the JNI call design is implemented and validated in Go; it does not authorize retaining the existing handwritten Kotlin plugin.

The Windows, macOS, and iOS providers likewise need real API/layout/lifecycle validation. Unsupported values must remain explicit rather than becoming zero or estimates.

## Validation gates

- Do not claim support from source inspection or a `ci`-tagged in-memory build.
- Windows: run x64 tests/build, verify counter layouts and real API results, then validate packaging/install/signing.
- macOS: run on macOS, verify arm64 and x86_64 outputs if both are intended, test path/counter states, then sign/notarize/package.
- Android: run on a configured device/emulator, test totals, permission granted/denied, activity changes, and background transitions; verify ABI and release signing.
- iOS: run on macOS/Xcode simulator and device where available, verify lifecycle and honest unsupported metrics, then archive/sign/export only with valid provisioning.

## Upstream references

- Fyne quick start and platform prerequisites: https://docs.fyne.io/started/quick/
- Fyne mobile packaging: https://docs.fyne.io/started/mobile/
- Fyne native runtime API: https://docs.fyne.io/api/v2/driver/pkg/
- Fyne Android context: https://docs.fyne.io/api/v2/driver/androidcontext/
- Fyne iOS window context: https://docs.fyne.io/api/v2/driver/ioswindowcontext/
- Go mobile overview: https://go.dev/wiki/Mobile
- Fyne repository and v2.8.5 release: https://github.com/fyne-io/fyne
