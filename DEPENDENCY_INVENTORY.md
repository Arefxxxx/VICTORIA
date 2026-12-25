# VICTORIA — Dependency and Build System Inventory

**Audit date:** 2026-12-25
**Status:** read-only inventory; no dependencies were downloaded or installed.

## 1. Go + Fyne foundation

| Dependency / tool | Declared version or requirement | Status |
|---|---|---|
| Go module | `github.com/Arefxxxx/VICTORIA`, `go 1.22.0` in `go.mod` | Source present; Go SDK unavailable |
| Fyne | `fyne.io/fyne/v2 v2.8.5` | Declared in `go.mod`; no `go.sum`, no downloaded modules, no build |
| Fyne metadata | `FyneApp.toml`: ID `com.victoria.app`, version `1.0.0`, build `1` | Declarative packaging metadata |
| Fyne native requirements | Go 1.22+, C compiler and system graphics development tools; mobile packaging tools | Not provisioned; actual platform compatibility unverified |

## 2. Flutter / Dart legacy stack

| Dependency / tool | Declared version or requirement | Location |
|---|---|---|
| Flutter SDK | `>=3.24.0`; CI pins `3.24.5` | Shared UI and all four platform shells |
| Dart SDK | `>=3.5.0 <4.0.0` | pubspec manifests |
| Flutter SDK packages | `flutter`, `flutter_test` | pubspec manifests |
| Dart test/lint packages | `flutter_lints ^4.0.0`, `test ^1.25.0` | `shared/flutter_ui/pubspec.yaml` |
| Local packages | `victoria_ui`, `victoria_network` path dependencies | Shared UI and Windows plugin |
| Flutter rendering | Flutter widgets, Material Design, platform channels | `shared/flutter_ui` and generated runners |

## 3. Windows legacy stack

| Dependency / tool | Declared version or requirement | Location |
|---|---|---|
| .NET | `net8.0-windows`, x64, COM hosting enabled | `windows/src/native_dotnet` |
| .NET tests | `Microsoft.NET.Test.Sdk 17.11.0`, `xunit 2.9.2`, `xunit.runner.visualstudio 2.8.2` | `windows/tests` |
| C/C++ runner | CMake and generated Flutter Windows runner | `windows/src/flutter_app/windows` |
| COM bridge | Handwritten C++ plugin and C# service | `victoria_network` plugin and `native_dotnet` |
| Installers | WiX `4.0.5` in current CI; Inno Setup 6 | `.github/workflows/build-windows.yml`, `windows/installer` |
| Automation/signing | PowerShell and Windows SDK `SignTool` | `windows/scripts`, release workflow |

## 4. Android legacy stack

| Dependency / tool | Declared version or requirement | Location |
|---|---|---|
| Gradle | Wrapper distribution `gradle-8.4-all.zip` | `android/android/gradle/wrapper` |
| Android Gradle Plugin | `8.3.0` | `android/android/settings.gradle.kts` |
| Kotlin Android plugin | `1.9.22` | `android/android/settings.gradle.kts` |
| Flutter Gradle integration | `dev.flutter.flutter-gradle-plugin` and plugin loader `1.0.0` | Android Gradle files |
| Android SDK/NDK | Versions supplied by Flutter; CI installs required packages | Android build configuration/workflow |
| JDK | 17 in CI | `.github/workflows/build-android.yml` |
| Repositories | Google, Maven Central, Gradle Plugin Portal | Android Gradle files |
| Packaging/signing | APK/AAB, `apksigner`, release keystore configuration | Android scripts/workflow; no key material inspected |

## 5. Apple legacy stack

| Dependency / tool | Declared version or requirement | Location |
|---|---|---|
| SwiftPM | `swift-tools-version:5.9`; macOS 13 and iOS 15 pure-core packages | `macos/src/native_swift`, `ios/App/NativeModule` |
| Apple frameworks | Foundation, Network, Flutter/FlutterMacOS, Cocoa/UIKit | Swift runners and plugins |
| CocoaPods | Flutter iOS/macOS pod helpers and pods | `ios/ios/Podfile`, `macos/src/flutter_app/macos/Podfile` |
| Xcode | Runner projects, schemes, xcconfig, entitlements, storyboards/xib | Apple project directories |
| Signing/package | `codesign`, `hdiutil`, `pkgbuild`, `notarytool`, provisioning profiles | Apple build scripts/workflows; no credentials inspected |

## 6. Rust and automation

| Dependency / tool | Declared version or requirement | Status |
|---|---|---|
| Rust crate | `victoria_rust_core 1.0.0`, edition 2021, `cdylib`, `staticlib`, `rlib` | Isolated and unlinked; no Cargo dependencies declared |
| Python | `scripts/audit_check.py` | Static audit only; Python unavailable as a project runtime requirement for the target architecture |
| Shell / PowerShell | Platform build and validation scripts | Non-Go handwritten automation requiring replacement or permitted declarative replacement |
| GitHub Actions | YAML workflows for Windows, macOS, Android, iOS, and Go validation | Declarative CI configuration; legacy workflows remain active |

## 7. Available host tools versus required tools

Available in the current Linux environment: Git, GitHub CLI, Python 3, GCC/G++, Make, Node/npm. No Go/gofmt, Flutter/Dart, .NET, CMake, PowerShell, JDK/Gradle, Android SDK, Swift/Xcode, Rust, or Apple packaging/signing tools were found. No SDK caches were found in the inspected standard locations.

## 8. Dependency migration rules

- Do not download or install anything without a specific prior approval describing the item, size, location, effects, and alternative.
- Pin and lock the Go/Fyne dependency graph only after approval and actual module resolution.
- Remove Flutter, native-language, Rust, and legacy automation dependencies only after equivalent Go functionality and tests are verified.
- Keep platform manifests and generated glue only where required for packaging; do not use them as a workaround for another application language or UI framework.
