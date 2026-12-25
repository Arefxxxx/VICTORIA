# VICTORIA — Multi-Platform Repository Architecture

Version coordinated by [`VERSION`](../../VERSION) · Status: **source implemented; platform builds pending (AUDIT-REPORT)**

## 1. Inspection findings (existing work, preserved untouched)

Existing projects were inspected before anything was created. Nothing was
deleted, moved, renamed or overwritten; prototypes were *copied* into this
repository as design references.

| Existing asset | What it actually is | Technology | Production-ready? |
|---|---|---|---|
| Desktop design (`victoria/index.html`, ~62 KB) | Single-file interactive UI prototype: 6 screens, 5 colour themes, glass cards, circular gauges | HTML/CSS/JS, no build system | No — design reference only |
| Mobile design (`victoria-mobile/index.html`, ~64 KB) | Single-file phone prototype: bottom navigation (Home/Usage/Network/Speed Test/Settings), Android↔iOS capability states | HTML/CSS/JS | No — design reference only |
| Mobile architecture note (`victoria-mobile/ARCHITECTURE.md`) | Flutter + Kotlin/Swift platform-channel proposal | Markdown | Proposal only |

No native project files exist anywhere yet: no `package.json`, `pubspec.yaml`,
`.csproj/.sln`, `tauri.conf.json`, Gradle, Xcode project or Cargo manifest.

### Mapping: existing → new repository

| Existing asset | New location in this repo | Role |
|---|---|---|
| Desktop HTML prototype (REMOVED from repo — zero-HTML rule) | originals outside repo; preserved spec in `docs/development/DESIGN-SPEC.md` | Visual/UX reference for Windows & macOS UI |
| Mobile HTML prototype (REMOVED from repo — zero-HTML rule) | originals outside repo; preserved spec in `docs/development/DESIGN-SPEC.md` | Visual/UX reference for Android & iOS UI |
| Mobile `ARCHITECTURE.md` (REMOVED from repo) | capability/channel contract implemented in `shared/core/` + `shared/flutter_ui/` | Capability-layer & channel-contract input |

## 2. Implementation status (audited)

Source exists for every platform (see AUDIT-REPORT). macOS interface byte counters return an explicit Restricted state until NET_RT_IFLIST2 parsing is verified on macOS hardware. Signing/notarization is not configured anywhere yet.

## 3. Incompatibility notes

- The HTML prototypes **cannot be compiled** into `.exe/.dmg/.apk/.ipa`.
  They define look, layout and interaction; native shells must be built per OS.
- A web-view UI may be reused inside a desktop shell, but network facts must
  come from real platform APIs behind the capability contracts in
  `shared/interfaces/` — never from simulated data.
- Mobile previously proposed *one* Flutter codebase for Android+iOS. This
  repository requirement is stricter (independent per-platform projects), so
  Android and iOS each get their own project; sharing is limited to contracts,
  tokens and design references until a shared Dart package is explicitly approved.

## 4. Final repository structure

Exactly as specified in the product brief, adapted only where a framework
requires it (documented per platform README):

```
windows/  src/ assets/ installer/ scripts/ tests/ README.md
macos/    src/ assets/ installer/ scripts/ tests/ README.md
android/  app/ assets/ scripts/ tests/ README.md
ios/      App/ Assets/ Scripts/ Tests/ README.md
shared/   core/ models/ interfaces/ documentation/
docs/     architecture/ installation/ development/ releases/
.github/workflows/build-{windows,macos,android,ios}.yml
releases/{windows,macos,android,ios}/     (CI landing zone; binaries not committed)
README.md  CHANGELOG.md  LICENSE  .gitignore  VERSION
```

## 5. Final technology stack (approved — supersedes all earlier options)

> Full directory-by-directory map: [`TECHNOLOGY-MAP.md`](TECHNOLOGY-MAP.md).
> Earlier alternatives (WinUI/Tauri/Electron, fully-native SwiftUI/Compose UIs)
> are **rejected**. The stack is no longer an open decision.

| Concern | Technology | Where |
|---|---|---|
| Shared UI | **Flutter / Dart** | `shared/flutter_ui/` (single Dart package, no OS APIs) + per-platform Dart entrypoints |
| Core monitoring engine | **Rust** via FFI — only where profiled (aggregation, rolling stats, heavy parsing) | `shared/rust_core/` (C ABI; P/Invoke from C#, static-lib FFI from Swift, JNI from Kotlin) |
| Windows native | **C# (.NET 8) + Windows Native APIs** | `windows/src/native_dotnet/` (via thin COM bridge in the generated runner) |
| macOS native | **Swift + macOS SDK** | `macos/src/native_swift/` |
| Android native | **Kotlin + Android SDK** | `android/app/src/main/kotlin/` |
| iOS native | **Swift + iOS SDK** | `ios/App/NativeModule/` |
| Build automation | **Python** helpers (version/artifact logic) + native PowerShell/Bash entrypoints; **YAML** workflows | `*/scripts/`, `.github/workflows/` |

Integration happens incrementally in the order given by `TECHNOLOGY-MAP.md` §7;
working prototypes are preserved, not rewritten.

## 6. Platform capability honesty

Per-application usage, interface detail depth, and permission flows differ per
OS (see `shared/interfaces/README.md` for the contract states:
Supported / PermissionRequired / Restricted / Unsupported).
Windows/macOS obtain process-level traffic via OS APIs (e.g. Windows IP Helper
tables, macOS `getifaddrs`/endpoint statistics) with the usual admin/permission
limits; iOS per-app usage is **Unsupported** by platform design.
No platform may present simulated measurements as real.

## 7. Build & release strategy

| Platform | Runner | Workflow | Artifacts (only when a real native build succeeds) |
|---|---|---|---|
| Windows | `windows-latest` | `build-windows.yml` | `VICTORIA-Windows-v<ver>-Setup.exe`, `VICTORIA-Windows-v<ver>.msi` |
| macOS | `macos-latest` | `build-macos.yml` | `VICTORIA-macOS-v<ver>.dmg`, `VICTORIA-macOS-v<ver>.pkg` |
| Android | `ubuntu-latest` | `build-android.yml` | `VICTORIA-Android-v<ver>.apk`, `VICTORIA-Android-v<ver>.aab` |
| iOS | `macos-latest` | `build-ios.yml` | `VICTORIA-iOS-v<ver>.ipa` (signed; App Store requirements) |

- Triggers: manual dispatch, relevant-path pushes to `main`, and version tags `v*.*.*`.
- Each workflow validates structure, runs that platform’s tests, builds,
  verifies artifact presence/naming, and uploads **its own** artifacts only.
- Publishing to a GitHub Release happens in a follow-up job **only** on version
  tags and only after a verified build. Failed/incomplete builds never publish.
- Workflows build on proper runners and fail closed: missing toolchain, tests, artifacts or (on tags) signing secrets fail the job and publish nothing.
- Signing secrets live exclusively in GitHub Secrets; nothing credential-shaped
  is committed (see `.gitignore`).
- Binaries are distributed via GitHub Releases, never committed to git.

## 8. Versioning

One product version in `VERSION` (e.g. `1.0.0`) + per-platform build numbers
at packaging time. Release notes are drafted in `docs/releases/` and
summarised in `CHANGELOG.md` before tagging.
