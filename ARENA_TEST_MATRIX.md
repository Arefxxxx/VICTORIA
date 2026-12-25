# VICTORIA — Test Matrix

Legend: PASS = executed and passed. FAIL = executed and failed. NOT RUN = not executed (missing toolchain/runner/device). BLOCKED = cannot pass until dependency/permission available.

## Automated tests executed in this handoff

| Area | Command | Result | Notes |
|---|---|---:|---|
| Repo audit | `python scripts/audit_check.py` | PASS | 0 warnings/failures (after cleaning local dotnet build outputs). |
| YAML workflows | Python `yaml.safe_load` over `.github/workflows/*.yml` | PASS | 4/4 parsed. |
| Python syntax | `python -m py_compile scripts/audit_check.py` | PASS |  |
| Secret scan | pattern scan over tracked candidates | PASS | No secret/key token patterns found. |
| >100MB guard | candidate file size scan | PASS | 243 candidate files; max 0.05 MB. |
| Windows .NET tests | `dotnet test windows/tests/Victoria.WindowsNative.Tests.csproj -c Release` | NOT RUN (build compiled, testhost blocked) | Project restored/built (`Victoria.WindowsNative*.dll` produced) but testhost failed: `Microsoft.NETCore.App 8.0.0` runtime missing. Installed runtimes: 7.0.1, 10.0.11. Requires .NET 8 runtime/SDK. |

## Not run (toolchain unavailable in this environment)

| Area | Command / check | Result | Required to run |
|---|---|---:|---|
| Flutter shared tests | `cd shared/flutter_ui && flutter pub get && flutter test` | NOT RUN | Flutter SDK 3.24.5 / Dart 3.5.x |
| Flutter analyze | `flutter analyze` (shared + shells) | NOT RUN | Flutter SDK |
| Windows Flutter build | `flutter build windows -t lib/main_windows.dart` | NOT RUN | Flutter + VS C++ workload + Windows runner |
| macOS/iOS Flutter builds | `flutter build macos/ios ...` | NOT RUN | macOS + Xcode + Flutter + CocoaPods |
| Android Flutter build | `flutter build apk/appbundle ...` | NOT RUN | Flutter + Android SDK/NDK/JDK 17 |
| Swift package tests | `swift test` in macOS/iOS native packages | NOT RUN | Xcode/Swift toolchain (macOS) |
| Kotlin/Gradle tests | Gradle unit tests | NOT RUN | JDK 17 + Android SDK/Gradle environment |
| Rust tests | `cargo test` in `shared/rust_core` | NOT RUN | Rust toolchain (cargo/rustc) |
| Windows installer build | `windows/scripts/build-release.ps1` | NOT RUN | Windows + Flutter + .NET 8 + WiX v4 + Inno Setup 6 (+ optional signing cert) |
| macOS packaging | `macos/scripts/build-release.sh` | NOT RUN | macOS + Xcode + signing/notarization creds |
| Android packaging | `android/scripts/build-release.sh` | NOT RUN | Android SDK/JDK + keystore (release) |
| iOS packaging | `ios/Scripts/build-release.sh` | NOT RUN | macOS + Xcode + Apple signing |

## Manual / platform verification matrix (Arena must execute)

| ID | Platform | Case | Expected | Actual | Status |
|---|---|---|---|---|---|
| W-01 | Windows | Launch app | UI loads, no crash, monitoring starts only while open | Not executed | NOT RUN |
| W-02 | Windows | Live counters | Download/upload Mbps update after 2 samples | Not executed | NOT RUN |
| W-03 | Windows | Per-app usage | Shows explicit restricted/unavailable message (no fake bytes) | Not executed | NOT RUN |
| W-04 | Windows | Speed test | Runs only on Start tap; shows TCP-connect latency label; cancel/close safe | Not executed | NOT RUN |
| W-05 | Windows | Close app | Monitoring stops; no background process | Not executed | NOT RUN |
| M-01 | macOS | Launch + lifecycle | Starts on foreground, stops on hidden/close | Not executed | NOT RUN |
| M-02 | macOS | Counters | Real counters if implemented; else explicit restricted state | Not executed | NOT RUN |
| M-03 | macOS | Speed test | Manual only; network entitlement allows request | Not executed | NOT RUN |
| A-01 | Android | Usage Access denied | Permission-required state + "Open settings" works | Not executed | NOT RUN |
| A-02 | Android | Usage Access granted | Per-app rows visible; active flag reasonable | Not executed | NOT RUN |
| A-03 | Android | Counters | Device totals update; no double-count | Not executed | NOT RUN |
| A-04 | Android | Lifecycle | No monitoring after background/close | Not executed | NOT RUN |
| I-01 | iOS | Launch + connectivity | Connection summary shown; no crash | Not executed | NOT RUN |
| I-02 | iOS | Counters/per-app | Explicit Unsupported (honest) | Not executed | NOT RUN |
| I-03 | iOS | Speed test | Manual only; works on real device/network | Not executed | NOT RUN |
| X-01 | All | No telemetry/startup | No analytics SDK calls, no auto-start, no auto speed test | Source inspection only | PARTIAL |
| X-02 | All | Offline/error handling | Friendly error, no crash/fake values | Not executed | NOT RUN |

## Release blockers
- No platform built/installed/run-verified on real runner/device.
- Windows .NET 8 runtime missing for test execution on this machine (build ok).
- Flutter/Rust toolchains unavailable in this environment.
- macOS/iOS signing/notarization credentials not configured/verified.
- Android release keystore/signing not verified.
- macOS counters remain restricted (by design pending NET_RT_IFLIST2 implementation).
