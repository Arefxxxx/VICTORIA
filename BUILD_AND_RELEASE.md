# VICTORIA — Build and Release

**Status:** legacy build configuration is present. A source-only Go + Fyne foundation exists, but it is not built or tested. No Go release artifacts are present.

## Current legacy configuration

- Four GitHub Actions workflows build Flutter applications with platform-native toolchains.
- Windows uses .NET/C++/WiX/Inno; macOS/iOS use Flutter/Xcode/Swift; Android uses Flutter/Gradle/Kotlin.
- These workflows must be replaced only after the Go + Fyne application is implemented and validated.
- Existing release directories contain only README/.gitkeep files; no installation artifacts exist.

## Target release gates

| Platform | Required output | Required validation |
|---|---|---|
| Windows | Go executable and installer | x64 build/tests, launch, counter/COM replacement validation, install/upgrade/uninstall, signature status |
| macOS | application bundle and DMG where supported | macOS build/tests, lifecycle/privacy checks, Developer ID/notarization if releasing |
| Android | APK and AAB where supported | Android SDK/NDK build, device/emulator tests, Usage Access tests, signature verification |
| iOS | IPA where supported and properly signed | macOS/Xcode build, device/simulator tests, Apple signing/provisioning verification |

## Rules

- Unsigned artifacts must be labelled unsigned and are not release-ready.
- No artifact is committed to Git; CI landing directories are for generated outputs only.
- No tag or GitHub Release publication until all required build, test, privacy, packaging, and signing gates pass.
- Record actual command, runner, commit, artifact hash, and signature result for every release candidate.
- Do not download or install packaging toolchains without separate explicit approval.
