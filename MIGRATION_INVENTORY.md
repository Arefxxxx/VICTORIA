# VICTORIA — Complete Migration Inventory

**Audit date:** 2026-12-25
**Branch:** `arena/de50a0dd-victoria`
**Base:** `4e3dde40529013d521d41d62e0efccf1e06a025d`
**Status:** audit complete; **migration not complete**. No application source was changed during this audit.

## 1. Scope and method

A read-only scan walked every directory and file below the repository root, excluding `.git`. Sensitive file contents were not read. The scan counted 274 files in 134 directories (273 tracked files plus the existing untracked `BUILD-REPORT.md`), totaling 801,839 bytes. Of these, 235 were UTF-8 text files and 39 were binary or undecoded files. Source manifests, imports, build files, tests, and duplicate hashes were inspected.

No HTML, HTM, CSS, JavaScript, TypeScript, TSX, or JSX files were found. No database or authentication implementation was identified. No flagged credential, key, keystore, provisioning-profile, `.env`, or local-properties filenames were present in the scan.

## 2. Language inventory — current state versus required end state

Counts include tests, generated glue, and manifests where noted; they are not a claim that every file is handwritten application code.

| Language / file type | Current count | Current role | Required disposition |
|---|---:|---|---|
| Dart | 17 | Shared Flutter UI, four platform entry points, Dart tests | Replace with Go business logic and Fyne UI; remove only after parity validation |
| Go | 16 | Source-only foundation: models, capability states, configuration, monitoring, speed test, Fyne UI, and five test files | Retain and validate as the canonical implementation; currently unbuilt and incomplete |
| Swift | 16 | Apple runners, native plugins, tests, and two SwiftPM manifests | Replace application logic with Go; retain only strictly required generated/platform metadata |
| Kotlin | 3 `.kt` + 3 `.kts` | Android activity/plugin/test and Gradle Kotlin DSL | Replace application logic with Go; minimize generated Android packaging metadata |
| C# | 3 | Windows native service, interface, and xUnit tests | Replace with Go-compatible Windows implementation |
| C/C++ | 13 | Six C/C++ source files and seven headers, including generated Flutter runner glue | Remove handwritten application glue after a validated Go replacement; minimize generated glue |
| Java | 1 | Generated Android plugin registrant | Generated glue only; eliminate if possible through the Go/Fyne packaging path |
| Rust | 1 | Isolated, currently unlinked aggregation core | Do not remove until the Go aggregator passes equivalent tests |
| Python | 1 | Static repository audit script | Replace with a Go audit/validation tool or retire after equivalent validation |
| Shell | 6 | Platform build and validation scripts | Replace with Go automation or required declarative CI configuration |
| PowerShell | 2 | Windows build and validation scripts | Replace with Go automation or required packaging configuration |
| Ruby DSL | 2 Podfiles | CocoaPods/Flutter Apple build configuration | Replace with Go/Fyne packaging configuration; do not treat Ruby DSL as application logic |
| Declarative metadata | YAML, TOML, JSON, XML, plist, xcconfig, pbxproj, storyboard/xib, manifests | CI, packaging, platform metadata, resources | Keep only strictly required build/package metadata; no web frontend |

### Required after-migration inventory

The required end state is **Go as the only handwritten application language and Fyne as the only UI framework**. Declarative build/package metadata and unavoidable generated platform glue must be documented and minimized. The current tree does not meet that end state: legacy implementations remain active and the Go foundation is not validated.

## 3. Source file inventory

### Dart (17)

```text
android/lib/main_android.dart
ios/lib/main_ios.dart
macos/src/flutter_app/lib/main_macos.dart
windows/src/flutter_app/lib/main_windows.dart
shared/flutter_ui/lib/victoria_ui.dart
shared/flutter_ui/lib/src/aggregator.dart
shared/flutter_ui/lib/src/app.dart
shared/flutter_ui/lib/src/capability.dart
shared/flutter_ui/lib/src/method_channel_gateway.dart
shared/flutter_ui/lib/src/models.dart
shared/flutter_ui/lib/src/monitoring_controller.dart
shared/flutter_ui/lib/src/screens.dart
shared/flutter_ui/lib/src/speed_test_service.dart
shared/flutter_ui/lib/src/theme.dart
shared/flutter_ui/lib/src/widgets.dart
shared/flutter_ui/test/logic_test.dart
shared/flutter_ui/test/widget_test.dart
```

The four platform `main_*.dart` files are byte-identical. The shared package contains the main screens, models, aggregation, MethodChannel gateway, monitoring controller, speed-test service, themes, and widgets.

### Go (16)

```text
cmd/victoria/main.go
internal/capability/result.go
internal/capability/result_test.go
internal/config/settings.go
internal/config/settings_test.go
internal/models/models.go
internal/models/models_test.go
internal/monitoring/aggregator.go
internal/monitoring/aggregator_test.go
internal/monitoring/controller.go
internal/platform/provider.go
internal/speedtest/service.go
internal/speedtest/service_test.go
ui/app.go
ui/components/ring.go
ui/theme/theme.go
```

The entry point currently selects `platform.NewUnsupportedProvider`; real target-platform providers are not implemented. No Go test or build has executed.

### Swift (16, including two Package.swift manifests)

```text
ios/App/NativeModule/Package.swift
ios/App/NativeModule/Tests/VictoriaNativeCoreTests/VictoriaNetworkPluginTests.swift
ios/App/NativeModule/VictoriaInterfaces.swift
ios/App/NativeModule/VictoriaNetworkPlugin.swift
ios/ios/Runner/AppDelegate.swift
ios/ios/Runner/VictoriaNetworkPlugin.swift
ios/ios/RunnerTests/RunnerTests.swift
macos/src/flutter_app/macos/Flutter/GeneratedPluginRegistrant.swift
macos/src/flutter_app/macos/Runner/AppDelegate.swift
macos/src/flutter_app/macos/Runner/MainFlutterWindow.swift
macos/src/flutter_app/macos/Runner/VictoriaMacOSPlugin.swift
macos/src/flutter_app/macos/RunnerTests/RunnerTests.swift
macos/src/native_swift/Package.swift
macos/src/native_swift/Tests/VictoriaMacOSNativeCoreTests/VictoriaMacOSPluginTests.swift
macos/src/native_swift/VictoriaInterfaces.swift
macos/src/native_swift/VictoriaMacOSPlugin.swift
```

### Kotlin and Gradle Kotlin DSL

```text
android/android/app/src/main/kotlin/com/victoria/app/MainActivity.kt
android/android/app/src/main/kotlin/com/victoria/network/VictoriaNetworkPlugin.kt
android/tests/VictoriaNetworkPluginTest.kt
android/android/app/build.gradle.kts
android/android/build.gradle.kts
android/android/settings.gradle.kts
```

### C# (3)

```text
windows/src/native_dotnet/INativeNetworkService.cs
windows/src/native_dotnet/NativeNetworkService.cs
windows/tests/NativeNetworkServiceTests.cs
```

### C/C++ (13)

```text
windows/src/flutter_app/windows/flutter/generated_plugin_registrant.cc
windows/src/flutter_app/plugins/victoria_network/windows/victoria_network_plugin.cpp
windows/src/flutter_app/windows/runner/flutter_window.cpp
windows/src/flutter_app/windows/runner/main.cpp
windows/src/flutter_app/windows/runner/utils.cpp
windows/src/flutter_app/windows/runner/win32_window.cpp
ios/ios/Runner/Runner-Bridging-Header.h
windows/src/flutter_app/plugins/victoria_network/windows/include/victoria_network/victoria_network_plugin.h
windows/src/flutter_app/windows/flutter/generated_plugin_registrant.h
windows/src/flutter_app/windows/runner/flutter_window.h
windows/src/flutter_app/windows/runner/resource.h
windows/src/flutter_app/windows/runner/utils.h
windows/src/flutter_app/windows/runner/win32_window.h
```

### Other handwritten automation and generated glue

```text
android/android/app/src/main/java/io/flutter/plugins/GeneratedPluginRegistrant.java
shared/rust_core/src/lib.rs
scripts/audit_check.py
android/scripts/build-release.sh
android/scripts/validate-structure.sh
ios/Scripts/build-release.sh
ios/Scripts/validate-structure.sh
macos/scripts/build-release.sh
macos/scripts/validate-structure.sh
windows/scripts/build-release.ps1
windows/scripts/validate-structure.ps1
ios/ios/Podfile
macos/src/flutter_app/macos/Podfile
```

## 4. Implementation and duplication map

| Area | Current implementation | Duplication / migration concern |
|---|---|---|
| Shared product UI | `shared/flutter_ui` used by four Dart shells | One Flutter implementation, but four active shells; Go/Fyne screens are only a source-only partial counterpart |
| Platform entry points | Four identical Dart `main_*.dart` files | Duplicate shell entry points must become one Go entry point with platform packaging |
| iOS native plugin | `ios/App/NativeModule` and `ios/ios/Runner` | `VictoriaNetworkPlugin.swift` files are byte-identical duplicates |
| macOS native plugin | Flutter runner and `native_swift` | `VictoriaMacOSPlugin.swift` files are byte-identical duplicates |
| Windows native boundary | C#/.NET service plus C++ COM/Flutter bridge | Two language layers implement the same OS contract; replace with the smallest Go-compatible boundary |
| Aggregation | Dart aggregator, isolated Rust core, and Go aggregator | Three conceptual implementations; establish one canonical Go implementation and parity tests before removal |
| Platform OS access | Kotlin, Swift, C#, and C++ plugins | Duplicate capability contracts and lifecycle logic; unify behind Go provider interfaces |
| Tests | Dart, Kotlin, Swift, C#, Rust, and Go tests | Legacy tests are not evidence for the Go/Fyne implementation; port meaningful cases to Go |
| Automation | Python, Bash, PowerShell, Ruby Podfiles, YAML workflows | Non-Go handwritten automation must be replaced or reduced to permitted declarative configuration |

## 5. Product data and feature inventory

Existing features include dashboard/navigation, live counter sampling and session totals, gauges/donuts, connection summaries, per-application usage where permitted, manual TCP-connect quality probes and speed tests, five themes, local settings, foreground lifecycle handling, and explicit unsupported/restricted states.

No database access or authentication/security implementation was identified, so there is no existing database or login behavior to preserve. Local theme/settings behavior must be preserved without adding telemetry, credentials, or background monitoring.

## 6. Validation state

- Full-tree static inventory: **complete**.
- Go formatting, dependency resolution, Go tests, and Go builds: **not run** because Go/gofmt and Fyne modules are unavailable.
- Legacy platform tests/builds: **not run** because their SDKs/toolchains are unavailable.
- Release artifacts: **none**.
- Old source removal: **not performed and not permitted until validated Go replacements exist**.

See `MIGRATION_REPORT.md` for controlled phases and `DEPENDENCY_INVENTORY.md` for dependencies and build systems.
