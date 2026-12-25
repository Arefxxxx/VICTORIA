# VICTORIA — Final Technology Map

**Status: APPROVED STACK.** This document supersedes every earlier
"framework decision gate" / alternative (WinUI, Tauri, Electron, fully-native
SwiftUI or Jetpack Compose UIs are **rejected** for this product).
Source implementation exists in every directory below; platform builds are pending proper runners/signing (see AUDIT-REPORT).
Existing prototypes are preserved untouched as design references.

## 1. The stack in one view

```
┌──────────────────────────────────────────────────────────────┐
│  SHARED UI — Flutter / Dart          shared/flutter_ui/      │
│  screens · components · themes · UI state (NO OS APIs)       │
└───────────────┬──────────────────────────────────────────────┘
                │  Dart capability interfaces (shared/interfaces/)
        ┌───────┴────────┬───────────────┬──────────────┐
   Windows shell     macOS shell      Android shell    iOS shell
   (Dart entrypoint) (Dart entrypoint)(Dart entry)  (Dart entry)
        │                │               │              │
  Platform channels / FFI boundary (generated runner glue is thin)
        │                │               │              │
  C# .NET         Swift (macOS)     Kotlin         Swift (iOS)
  Windows APIs    macOS APIs        Android SDK    iOS SDK
        └────────────────┴───────────────┴──────────────┘
        Rust core (shared/rust_core/) — FFI, ONLY where it pays off:
        sample aggregation · rolling stats · heavy parsing
Automation: Python (cross-platform build/release helpers) + YAML (GitHub Actions)
```

Rules that follow from the diagram:

1. Dart UI code is written **once** in `shared/flutter_ui/` and is
   platform-independent. It never calls OS APIs directly.
2. Each platform owns a thin **app shell** (Dart entrypoint + generated
   Flutter runner) inside its own directory and builds/packages independently.
3. All OS facts come from the platform's native layer through the capability
   contracts in `shared/interfaces/`. Unsupported OS features are reported as
   such — never simulated, never forced.
4. Rust is used **only** where profiling shows a meaningful win
   (high-frequency sample processing, aggregation, parsing large tables).
   Everything else stays in Dart or the native language. No Rust-for-its-own-sake.
5. No business logic is duplicated: a rule lives in Dart (UI/session logic),
   in Rust (pure performance logic), or in one native layer (OS facts) — once.

## 2. Exact language per directory

### Root & shared

| Directory / file | Language(s) | Role | Status |
|---|---|---|---|
| `shared/flutter_ui/` | **Dart (Flutter)** | The shared UI: all screens, components, themes, navigation, Dart-side state | Implemented (lib/src: models, aggregator, gateway, speed test, controller, theme, widgets, screens, app); Dart + widget tests pass |
| `shared/flutter_ui/lib/main_*.dart` (future entrypoints live per platform, §3) | Dart | Platform shells import this package | Planned |
| `shared/rust_core/` | **Rust** | Optional FFI monitoring core: aggregation/rolling statistics/parsing. Exposes plain C ABI. No OS APIs. | Implemented + unit-tested (5 tests); not yet linked into platform binaries pending profiling
| `shared/core/` | Markdown (contracts) | Lifecycle/invariant vocabulary for Dart + Rust | Exists |
| `shared/models/` | Markdown/JSON contracts | Data shapes mirrored as Dart models (Flutter UI) and Rust structs (core) | Exists |
| `shared/interfaces/` | Markdown contracts | Capability states; implemented as Dart abstract interfaces + one native impl per platform | Exists |
| `shared/documentation/` | Markdown | Design/architecture references. The HTML prototypes were REMOVED from the final repo (zero-HTML rule); originals remain outside the repo | Exists (no HTML) |

### Windows — `windows/`

| Directory | Language(s) | Role |
|---|---|---|
| `windows/src/flutter_app/` | **Dart** entrypoint (`main_windows.dart`, imports `shared/flutter_ui`) + generated **C++** runner (Flutter tool output; only thin COM-bridge glue is hand-written) | Windows app shell |
| `windows/src/native_dotnet/` | **C# (.NET 8)** | Native layer: Windows Native APIs (IP Helper tables, interface/process statistics, session events). Exposed to the Dart side via a COM-visible interface hosted by the runner glue. |
| `windows/assets/` | SVG | Icons/branding |
| `windows/installer/` | WiX XML / Inno Setup script | Builds the `.msi` and `-Setup.exe` |
| `windows/scripts/` | **PowerShell** (native) + **Python** helpers where cross-platform logic is needed | Validate/build orchestration |
| `windows/tests/` | **C# (xUnit)** for `native_dotnet`, **Dart (flutter_test)** for the entrypoint | Independent Windows tests |
| Rust consumption | **Rust** via P/Invoke from C# into the `shared/rust_core` cdylib — only for approved hotspots | Optional FFI |

### macOS — `macos/`

| Directory | Language(s) | Role |
|---|---|---|
| `macos/src/flutter_app/` | **Dart** entrypoint (`main_macos.dart`) + generated runner (**Swift**/Obj-C++ from Flutter tool) | macOS app shell |
| `macos/src/native_swift/` | **Swift (macOS SDK)** | Native layer: Network framework path monitoring, `getifaddrs`, interface/system facts |
| `macos/assets/` | SVG | Icons/branding |
| `macos/installer/` | Bash + `pkgbuild`/DMG tooling configs | Builds the `.pkg` and `.dmg` (Developer ID + notarization in CI) |
| `macos/scripts/` | **Bash** + **Python** helpers where appropriate | Validate/build orchestration |
| `macos/tests/` | **Swift (XCTest)** + **Dart (flutter_test)** | Independent macOS tests |
| Rust consumption | **Rust** static library linked into the Swift layer (C FFI header/module map) — only for approved hotspots | Optional FFI |

### Android — `android/` (Flutter project root)

| Directory | Language(s) | Role |
|---|---|---|
| `android/lib/` | **Dart** entrypoint (`main_android.dart`, imports `shared/flutter_ui`) | Android app shell entry |
| `android/app/` | Generated Android module (Gradle **Kotlin DSL** `build.gradle.kts`) | Android host project |
| `android/app/src/main/kotlin/…` | **Kotlin (Android SDK)** | Native layer: `ConnectivityManager`/`NetworkCapabilities`, `TrafficStats`, Usage Access flow + `UsageStatsManager`, foreground sampler |
| `android/assets/` | SVG | Icons/branding |
| `android/scripts/` | **Bash** + **Python** helpers where appropriate | Validate/build orchestration |
| `android/tests/` | **Kotlin (JUnit)** + **Dart (flutter_test)** | Independent Android tests |
| Rust consumption | **Rust** `.so` via JNI (thin Kotlin `external fun` glue, built with cargo-ndk) — only for approved hotspots | Optional FFI |

### iOS — `ios/` (Flutter project root)

| Directory | Language(s) | Role |
|---|---|---|
| `ios/lib/` | **Dart** entrypoint (`main_ios.dart`, imports `shared/flutter_ui`) | iOS app shell entry |
| `ios/App/` | Xcode project (generated) — app target glue | iOS host project |
| `ios/App/NativeModule/` | **Swift (iOS SDK)** | Native layer: `NWPathMonitor`, interface facts, foreground ping/sampler. Per-app usage intentionally absent (`Unsupported`) |
| `ios/Assets/` | SVG | Icons/branding |
| `ios/Scripts/` | **Bash** + **Python** helpers where appropriate | Validate/build orchestration |
| `ios/Tests/` | **Swift (XCTest)** + **Dart (flutter_test)** | Independent iOS tests |
| Rust consumption | **Rust** static library linked into the Swift layer (C FFI) — only for approved hotspots | Optional FFI |

### Automation & docs

| Directory | Language(s) | Role |
|---|---|---|
| `.github/workflows/*.yml` | **YAML** | Per-platform CI/CD (windows-latest / macos-latest / ubuntu-latest) |
| `docs/`, per-platform `README.md` files | Markdown | Documentation |
| `LICENSE`, `VERSION`, `CHANGELOG.md` | Text | Legal / versioning |

## 3. Patterns per platform (how the pieces connect)

- **Windows:** Dart → platform channel → generated C++ runner's thin COM bridge →
  C# .NET library (`native_dotnet`) → Windows Native APIs. C# may P/Invoke the
  Rust cdylib for approved hotspots. (The C++ exists only because that is what
  the Flutter Windows runner is; authored logic stays in Dart/C#.)
- **macOS:** Dart → Flutter macOS plugin channel implemented in Swift
  (`native_swift`) → macOS SDK. Rust static lib linked beside the Swift code.
- **Android:** Dart → Flutter plugin channel implemented in Kotlin
  (`android/app/src/main/kotlin`) → Android SDK. Rust `.so` + JNI only where justified.
- **iOS:** Dart → Flutter iOS plugin channel implemented in Swift
  (`ios/App/NativeModule`) → iOS SDK. Rust static lib linked beside the Swift code.

## 4. When Rust is (and is not) used

Use Rust FFI only when **all** are true: the logic is hot (per-sample/per-event),
pure (no OS calls), portable across the four ABIs, and measurably faster than
the Dart/native version. Candidates: rolling-window statistics over samples,
aggregation of per-interface counters, parsing large OS tables.
Not candidates: OS interaction, permissions, UI state, persistence, anything
already cheap in Dart/C#/Swift/Kotlin.

## 5. Conflicts found in the existing codebase — and their resolution

| # | Conflict | Resolution |
|---|---|---|
| 1 | Earlier docs left frameworks open (WinUI/Tauri/Electron options; fully-native SwiftUI/Compose) | **Superseded.** Mandated stack adopted everywhere; alternatives removed from docs/workflows. |
| 2 | Mobile proposal assumed one Flutter project serving Android+iOS, conflicting with independent per-platform projects | `shared/flutter_ui` is the single Dart UI **package**; each platform keeps its own shell, build and package (no screen duplication, independent releases). |
| 3 | Flutter's Windows runner is C++, but the mandated Windows native language is C# | C++ is confined to the generated runner + a thin COM bridge; all authored Windows logic is C#/.NET (§3). |
| 4 | HTML/CSS/JS prototypes are not Dart/Rust/native code | REMOVED from the final repo (zero-HTML rule); originals preserved outside the repo, design captured in `docs/development/DESIGN-SPEC.md`. Native UI is Flutter/Dart. |
| 5 | Earlier workflows said "example .NET / TODO framework" | Workflows updated to the final stack (Flutter + .NET 8 on Windows, Flutter + Xcode/Swift on Apple platforms, Flutter + JDK 17 on Android, Rust toolchain only where the FFI core exists). |
| 6 | Per-app usage parity implied by a single shared UI | Explicitly rejected: capability contracts return `Unsupported`/`Restricted` per OS (iOS per-app usage is the canonical case). Shared UI renders honest states. |

No working code was rewritten — there is no production code yet; only
documents, validators and prototypes changed.

## 6. Automation languages

- **Python** — cross-platform build/release helpers (version stamping,
  artifact naming/verification) added under each platform's `scripts/` only
  where logic is genuinely shared; native scripts remain the entrypoints.
- **Bash/PowerShell** — per-platform validate/build entrypoints (existing).
- **YAML** — GitHub Actions workflows (existing, updated to this stack).

## 7. Incremental integration order (next steps, per platform)

1. `shared/flutter_ui`: generate the Dart package; port screens from the prototypes (sample-data preview build).
2. Per platform shell: generate the Flutter project in its directory; add the Dart entrypoint importing `shared/flutter_ui`.
3. Native layer per platform behind `shared/interfaces/` contracts
   (Windows `native_dotnet` C# · macOS `native_swift` · Android Kotlin · iOS `NativeModule` Swift),
   each with its own tests, then wire its `scripts/build-release.*` and installer.
4. `shared/rust_core`: introduce only after a profiled hotspot is identified;
   wire that platform's FFI consumption and re-measure.
5. Signing/notarization secrets per platform; only then do tag builds publish.
