# VICTORIA — Extreme Engineering Audit Report (Second Audit)

**Date:** 2026-12-24 · **Version:** 1.0.0 · **Auditor environment:** Linux sandbox
(Flutter 3.24.5 / Dart 3.5.4, Rust 1.85.1, JDK 21, Python 3 — **no** Windows,
macOS, Xcode, .NET SDK, Swift compiler, Android SDK, WiX/Inno, or signing
identities).

This report supersedes the first-audit report. The first audit checked file
existence; this one reproduced defects in the actual source, fixed them in
code, and re-verified with an expanded integrator-level audit script
(`scripts/audit_check.py`, ~90 checks). Anything that could not be executed
in this environment is listed as an exact blocker — never as a pass.

## Verdict

**NOT READY FOR RELEASE on any platform.** Source is implemented and
natively wired in-tree, and the shared Dart/Rust code is tested, but no
platform binary has been compiled, no installer generated, nothing signed,
and nothing installed/launched anywhere. The four GitHub Actions pipelines
are now real and will produce and verify the genuine artifacts on the
correct runners once signing secrets are configured.

| Platform | Source implemented | Native integrated (in-tree) | Build passed | Tests passed | Installer generated | Installer verified | Signed | Ready |
|---|---|---|---|---|---|---|---|---|
| Windows | Yes | Yes (C# COM + C++ plugin in runner) | **No — no Windows host/SDK here** | Dart/widget/Rust only; xUnit not compiled (no .NET SDK) | No | No | No | **No** |
| macOS | Yes | Yes (plugin in Runner + pbxproj) | **No — no Xcode here** | Dart/widget/Rust only; `swift test` not run (no Swift) | No | No | No | **No** |
| Android | Yes | Yes (Kotlin plugin registered in MainActivity) | **No — no Android SDK/Gradle here** | Dart/widget/Rust only | No | No | No | **No** |
| iOS | Yes | Yes (plugin in Runner + pbxproj) | **No — no Xcode here** | Dart/widget/Rust only; `swift test` not run (no Swift) | No | No | No | **No** |

## Executed evidence (this sandbox)

- `dart test test/logic_test.dart` (shared/flutter_ui): **6 passed**
- `flutter test test/widget_test.dart`: **3 passed** (after lifecycle patches)
- `cargo test` (shared/rust_core): **5 passed**
- `flutter create` generated the real Windows/macOS/iOS runners and the
  Android Gradle wrapper in-tree; plugin registration was then patched into
  `MainFlutterWindow.swift` / `AppDelegate.swift` / `project.pbxproj` files.
- `python3 scripts/audit_check.py`: **PASSED** (0 warnings) — validates
  entrypoints, channel registration, contract keys, installer references,
  WiX components, signing pipelines, SwiftPM layout, zero HTML, hygiene.
- YAML parse of all four workflows: OK.
- `flutter analyze` on the Windows shell did **not** complete in this
  1.9 GiB sandbox (killed by timeout); the only diagnostic emitted was a
  missing-`flutter_lints` include warning, since removed from all shells.
  No full-analyze pass is claimed.

## Confirmed defects found & fixed in this audit

1. **Build entrypoints implicit.** All four build scripts built the default
   counter `main.dart`. Fixed: every script now passes an explicit
   `-t lib/main_<platform>.dart`, and generated counter `main.dart` files
   were deleted from the shells.
2. **Windows contract mismatch.** C# emitted 32-bit `inOctets/outOctets`
   via `GetIfTable`; Dart expected `receivedBytes/sentBytes`. Fixed: real
   `GetIfTable2`/`MIB_IF_ROW2` 64-bit marshalled struct (alignment-checked
   in xUnit test), unified keys, per-app bytes explicitly `restricted`
   (ETW not enabled) — connection counts are never reported as bytes.
3. **Windows native layer not linked.** Wrote the real Flutter C++ plugin
   (`plugins/victoria_network`) bridging Dart `victoria/network` to the C#
   COM service (`CoCreateInstance`, COM hosting enabled in csproj) and
   added it to the shell pubspec. Generated Windows runner committed.
4. **Installer wrong executable.** Inno/WiX referenced stale
   `victoria_app.exe`. Fixed to `victoria_windows.exe`; WiX rewritten with
   a proper `ComponentGroup` harvested from `releases\windows\staging`,
   `$(var.Version)` injected from the root VERSION file by the build
   script, MSI magic-byte verification.
5. **Android double counting.** Counters summed device totals **plus** a
   `victoria-app` own-UID row. Fixed: summed counters are device-total
   only; own-UID traffic appears solely in per-app usage.
6. **Android `isActive` always false / dead import.** Now derived from
   real `UsageStatsManager` `ACTIVITY_RESUMED` events (last 2 min — the
   import the first audit missed is genuinely used), behind a real
   AppOps Usage-Access check returning `permission_required`.
   `QUERY_ALL_PACKAGES` deliberately not declared (least privilege).
7. **Swift monitors started in `init`.** Both plugins created/started
   `NWPathMonitor` at construction (leak + background sampling). Fixed:
   explicit `startMonitoring`/`stopMonitoring` driven by
   `MonitoringController`, idempotent start, cancel+release on stop and
   deinit, Dart gateway contract extended symmetrically.
8. **SwiftPM test paths outside package roots** (`../../tests` — rejected
   by SwiftPM). Tests moved inside `Tests/<target>/` in both packages.
9. **Speed-test timing/labels.** Download rate included connect+TLS+TTFB;
   UI called TCP probes "Ping". Fixed: body-only timing after headers,
   connect/request timeouts, cooperative cancellation, duplicate-run
   guard, latency labelled "TCP connect latency" everywhere; manual-only.
10. **Invalid pubspec YAML.** Unquoted `:` in shell descriptions broke
    every Flutter command for those shells. Fixed and validated.
11. **macOS counters** remain honestly `restricted` (NET_RT_IFLIST2 parsing
    not yet implemented/verified); **iOS** per-app/counters `unsupported`
    (no such API) — both explicit, never estimated.
12. **Signing pipelines were stubs.** Implemented end-to-end (CI + scripts):
    Android keystore secret → temp file → `key.properties` → Gradle signing
    → `apksigner verify` → secret cleanup; macOS Developer ID import,
    hardened-runtime signing, `notarytool` submit/wait, stapling, PKG/DMG;
    iOS temp-keychain import, `TEAM_ID` injection, manual-signed
    `xcodebuild archive` + `exportArchive` IPA, signature/profile checks;
    Windows Authenticode via thumbprint secret. Secret names are now
    consistent between workflows and scripts (the iOS `TEAM_ID` mismatch
    is fixed). Tag builds fail fast without required secrets.
13. **Workflow scaffold detection removed.** The four workflows are now
    unconditional real pipelines (correct runners/toolchains: windows +
    Flutter/.NET 8/WiX/Inno; macos + Xcode; ubuntu + JDK 17/Android SDK).

## Remaining blockers (exact)

- **Compile/run on real OSes:** needs `windows-latest`, `macos-latest`
  (Xcode/Swift), and Android SDK/Gradle — i.e. one green run of each
  workflow in GitHub Actions. Then: install → launch → real data →
  manual speed test → lifecycle → uninstall verification per platform.
- **Signing identities:** Authenticode cert thumbprint (Windows);
  Developer ID certs + notary credentials (macOS); upload keystore
  (Android); distribution cert + provisioning profile + team id (iOS).
  All via GitHub Secrets; none exist in this sandbox.
- **macOS byte counters:** implement + verify `NET_RT_IFLIST2` `if_data`
  parsing on device; until then the UI shows Restricted.
- **Windows per-app bytes:** reliable design = elevated ETW session;
  currently explicit Restricted by design.
- **Rust FFI:** crate is unit-tested but not linked into any platform
  binary. Link only after profiling shows a hot-path benefit (per stack
  rule); status documented honestly in `docs/architecture/TECHNOLOGY-MAP.md`.
- **xUnit / SwiftPM tests:** written, not compiled here (no .NET SDK /
  Swift toolchain in sandbox); CI runs them.

## Repository state

- Zero `.html`/`.htm` in the repo (verified recursively and in the ZIP);
  original prototypes remain untouched outside the repo.
- No signing material, keystores, `key.properties`, or built binaries in
  the source tree; `releases/<platform>/` contains only `.gitkeep`.
- Version 1.0.0 consistent across VERSION and all pubspecs (audit-checked).
- Exact release artifact names are produced only by the platform scripts:
  `VICTORIA-Windows-v1.0.0-Setup.exe` / `.msi`, `VICTORIA-macOS-v1.0.0.dmg`
  / `.pkg`, `VICTORIA-Android-v1.0.0.apk` / `.aab`,
  `VICTORIA-iOS-v1.0.0.ipa` — published via GitHub Releases from tag builds.

---

## Addendum — Re-verification against the repeated second-audit brief (2026-12-24)

The audit brief was re-issued verbatim. Every item was re-checked against the
current tree (not assumed from the previous pass):

- **Entrypoints (§3):** all four build scripts use explicit
  `-t lib/main_<platform>.dart`; iOS validation path uses `--no-codesign`
  exactly as specified; generated counter `main.dart` files deleted.
- **Native integration (§4):** Windows C++ plugin + C# COM service wired in
  the committed runner; macOS/iOS Swift plugins copied into the generated
  Runners, registered (`MainFlutterWindow`/`AppDelegate`) and added to the
  Xcode projects; Android `MainActivity.configureFlutterEngine` registers
  the Kotlin plugin (namespace/applicationId `com.victoria.app` verified in
  `app/build.gradle.kts`). MethodChannel states (supported / restricted /
  permission-required / unsupported / missing-plugin) are exercised by the
  Dart gateway + widget tests.
- **Windows engine (§5):** `GetIfTable2`/`MIB_IF_ROW2` 64-bit, unified
  contract, per-app = explicit Restricted (no ETW fabrication), xUnit tests
  parse the real JSON contract; `dotnet test` added to the release script.
- **Android (§6):** device totals only in summed counters; real
  `UsageStatsManager` activity detection behind AppOps Usage-Access check;
  no `QUERY_ALL_PACKAGES`.
- **Lifecycle (§7):** explicit Dart-driven start/stop; Swift monitors are
  created only in `startMonitoring`, cancelled+released on stop/deinit;
  controller `stop()` also cancels any running speed test.
- **Speed test (§8):** TCP-connect latency labelled (not ICMP); body-only
  download timing; timeouts + cancellation; duplicate-run guard; manual
  only; jitter labelled in-UI as standard deviation of connect samples.
- **Installers (§9):** `victoria_windows.exe` everywhere; WiX ComponentGroup
  over the staging dir with `$(var.Version)`; MSI magic-byte + Setup.exe
  size verification in script and CI; WiX/Inno/.NET 8 installed by the
  workflow.
- **Signing (§10–12):** Android temp keystore + `key.properties` +
  `apksigner`; macOS hardened-runtime Developer ID + `notarytool` + staple;
  iOS temp keychain + `TEAM_ID` (`IOS_TEAM_ID` secret) + manual export;
  secret names consistent script↔workflow; tag builds fail fast.
- **Swift tests (§13):** test targets inside package roots
  (`Tests/VictoriaMacOSNativeCoreTests`, `Tests/VictoriaNativeCoreTests`);
  `swift test` wired into both release scripts — NOT executed here (no
  Swift toolchain in this Linux sandbox); runs in macOS CI.
- **Rust (§14):** decision documented in `shared/rust_core/README.md` —
  implemented + unit-tested, deliberately **not linked** (no measured
  hotspot at 1 Hz foreground sampling); never claimed as integrated.
- **Audit (§15):** `scripts/audit_check.py` now runs **107 checks**,
  including test-evidence bodies, jitter labelling, runner registration,
  and signing-pipeline consistency. Result: **PASSED**.

### Fresh test evidence (this re-verification run)

- `dart test test/logic_test.dart` → **6 passed**
- `flutter test test/widget_test.dart` → **3 passed**
- `cargo test` → **5 passed**
- `python3 scripts/audit_check.py` → **PASSED (107 checks, 0 warnings)**

### Per-platform status (§20 vocabulary) — evidence-based

| Platform | IMPLEMENTED | NATIVE INTEGRATED | BUILD PASSED | TESTS PASSED | INSTALLER GENERATED | INSTALLER VERIFIED | SIGNED | READY FOR RELEASE |
|---|---|---|---|---|---|---|---|---|
| Windows | ✅ source | ✅ in-tree (COM bridge + runner) | ❌ no Windows host/SDK in sandbox | ⚠️ Dart/Rust pass; xUnit uncompiled (no .NET SDK here) | ❌ | ❌ | ❌ no cert | ❌ |
| macOS | ✅ source | ✅ in-tree (Runner + pbxproj) | ❌ no Xcode in sandbox | ⚠️ Dart/Rust pass; Swift tests unrun (no Swift here) | ❌ | ❌ | ❌ no Developer ID | ❌ |
| Android | ✅ source | ✅ in-tree (MainActivity) | ❌ no Android SDK in sandbox | ⚠️ Dart/Rust pass; Kotlin test uncompiled here | ❌ | ❌ | ❌ no keystore | ❌ |
| iOS | ✅ source | ✅ in-tree (Runner + pbxproj) | ❌ no Xcode in sandbox | ⚠️ Dart/Rust pass; Swift tests unrun (no Swift here) | ❌ | ❌ | ❌ no distribution identity | ❌ |

Exact blockers for Phases 6–8 (build → package → install/launch/uninstall):
run the four GitHub Actions workflows on their native runners
(`windows-latest`, `macos-latest` ×2, `ubuntu-latest` + Android SDK) and
configure the signing secrets named in each workflow. No artifact sizes,
signatures, notarization records, or install logs can be honestly reported
until those runs exist. Version 1.0.0 must not be published before then.

---

## Phase 6–8 Addendum — Baseline, real build attempts & release gate (2026-12-24)

### Baseline (inspected before any change)

- VERSION = 1.0.0; zero `.html`/`.htm` in tree (0 found).
- Committed runners present: Windows (`windows/`), macOS (`macos/Runner/`),
  iOS (`ios/Runner/`), Android Gradle wrapper. `releases/<platform>/`
  contained only `.gitkeep` + README — no installers (correct).
- Environment: Linux x86_64 sandbox, **1,982 MB RAM total**, 19 GB disk,
  workspace on JuiceFS (FUSE). JDK 21 system-wide; **no** .NET SDK, Swift,
  Xcode, Android SDK, WiX/Inno, or signing identities.

### Real build attempts executed (exact commands & outcomes)

Toolchains installed in-sandbox for the attempt: Temurin **JDK 17.0.21.1**,
Android cmdline-tools 11076708, SDK packages `platforms;android-34`,
`build-tools;34.0.0`, `ndk;23.1.7779620`, `platform-tools` (Flutter 3.24.5
defaults read from `flutter.groovy`: compileSdk 34, NDK 23.1.7779620).

| Command | Result |
|---|---|
| `flutter build windows --release -t lib/main_windows.dart` (Linux host) | **FAIL (expected)** — `“build windows” only supported on Windows hosts.` (exit 1) |
| `flutter build macos --release -t lib/main_macos.dart` (Linux host) | **FAIL (expected)** — subcommand unavailable off macOS |
| `flutter build ios --release --no-codesign -t lib/main_ios.dart` (Linux host) | **FAIL (expected)** — subcommand unavailable off macOS |
| `flutter build apk --release -t lib/main_android.dart` attempts 1–10 | Progressive real failures (below); final attempt killed at 765 s still resolving dependencies — **no APK produced** |

### Real defects found by building (fixed in source, verified by re-attempt)

1. **Gradle wrapper 8.3 vs AGP 8.3.0** — Flutter rejects the project
   (“unsupported Gradle project”): AGP 8.3 requires Gradle ≥ 8.4
   (`gradle_utils.dart` compat table). Fixed: wrapper → `gradle-8.4-all.zip`.
2. **Android layout incompatible with Flutter** — pubspec/lib at `android/`
   made Flutter look for the Gradle root at `android/android/` while the
   repo had `android/app/…` (and `flutter.source` pointed at the repo root).
   Fixed: Gradle root moved to `android/android/` (`settings.gradle.kts`,
   `build.gradle.kts`, `gradle/`, `app/…`); `key.properties`/
   `local.properties` paths updated in build script, workflow and audit.
3. **Root `build.gradle.kts` contained the app build file** (earlier
   backup-restore basename collision) — Flutter plugin then searched for
   `settings.gradle.kts` in the wrong root. Fixed: proper root project file.
4. **Kotlin-DSL `buildDirectory` assignment incompatible with Gradle 8.4**
   (`value` is a method, not a settable property). Fixed with the
   invocation form `layout.buildDirectory.value(layout.projectDirectory.dir(...).dir(...))`.
   Regression guards for all four now live in `audit_check.py`.

After fixes 1–4 the build passes Flutter project validation and Gradle
settings/plugin application, then stalls in dependency resolution:
evidence = 77 dependency groups cached, CPU time accumulating, but
**28 MB free RAM** at peak (project default `-Xmx4G` vs 1.9 GiB sandbox,
user-home capped to 768 m–1 g) and small-file throughput over JuiceFS.
No APK/AAB was produced; nothing is claimed.

### Installer / signing results (§6 fields)

| Artifact | Filename | Size | SHA-256 | Signed | Installed | Launched | Uninstalled |
|---|---|---|---|---|---|---|---|
| Windows Setup.exe/MSI | `VICTORIA-Windows-v1.0.0-Setup.exe` / `.msi` | — not generated | — | No cert available | Not tested (no Windows host) | — | — |
| macOS DMG/PKG | `VICTORIA-macOS-v1.0.0.dmg` / `.pkg` | — not generated | — | No Developer ID | Not tested (no macOS host) | — | — |
| Android APK/AAB | `VICTORIA-Android-v1.0.0.apk` / `.aab` | — not generated (build blocked, above) | — | No keystore | Not tested (no emulator/device) | — | — |
| iOS IPA | `VICTORIA-iOS-v1.0.0.ipa` | — not generated | — | No distribution identity | Not tested (no macOS host/device) | — | — |

### Per-platform status (§9 fields)

| Platform | IMPLEMENTED | NATIVE INTEGRATED | BUILD PASSED | TESTS PASSED | INSTALLER GENERATED | INSTALLER VERIFIED | SIGNED | NOTARIZED | READY |
|---|---|---|---|---|---|---|---|---|---|
| Windows | ✅ | ✅ in-tree | ❌ Linux host (`only supported on Windows hosts`) | ⚠️ Dart/Rust here; xUnit needs .NET SDK (CI) | ❌ | ❌ | ❌ | n/a | ❌ |
| macOS | ✅ | ✅ in-tree | ❌ no Xcode (subcommand unavailable on Linux) | ⚠️ Dart/Rust here; Swift tests need macOS (CI) | ❌ | ❌ | ❌ | ❌ | ❌ |
| Android | ✅ | ✅ in-tree | ❌ blocked: 1.9 GiB RAM + FUSE starve Gradle (765 s, no APK) after config fixes | ⚠️ Dart/Rust here; Kotlin compile unreached (CI) | ❌ | ❌ | ❌ | n/a | ❌ |
| iOS | ✅ | ✅ in-tree | ❌ no Xcode (subcommand unavailable on Linux) | ⚠️ Dart/Rust here; Swift tests need macOS (CI) | ❌ | ❌ | ❌ | n/a | ❌ |

### Exact remaining steps (CI, in order)

1. Push to GitHub; run each workflow on its native runner
   (`windows-latest`, `macos-latest` ×2, `ubuntu-latest`).
2. Windows: install VS C++ workload (preinstalled on windows-latest) +
   Flutter/.NET 8/WiX/Inno (workflow does) → `build-release.ps1` runs
   `dotnet test`, builds app + COM lib, stages, writes MSI (magic-byte
   verified) + Setup.exe. Add `WINDOWS_CODESIGN_CERT_THUMBPRINT` secret
   for Authenticode; then install→launch→uninstall smoke test.
3. macOS: add Developer ID p12/password + identity names + Apple ID/notary
   secrets → hardened-runtime sign, `notarytool --wait`, staple, DMG/PKG.
4. Android: add keystore secrets → workflow materialises
   `android/android/key.properties`, builds signed APK+AAB, `apksigner
   verify`, cleans secrets. Runners have ≥7 GB RAM + local disk.
5. iOS: add `IOS_TEAM_ID` + distribution p12/password + provisioning
   profile secrets → signed archive + IPA export + verification.
6. Record per-artifact size/SHA-256/run-ID/commit in this report from the
   workflow logs; attach artifacts to a GitHub Release only after gates pass.

**Release gate (§10): NOT MET — status BLOCKED.** No platform build,
installer, signature, notarization, install, launch, or uninstall evidence
exists yet. Do not tag/publish v1.0.0.

---

## Phase 9 Addendum — Real CI execution attempt & workflow closure (2026-12-24)

### Preservation verification (§1, done before any change)

- Previous ZIP SHA-256: `592320ed60c9c034e44c645aea66278861b99646fb3299e8e01b2deefc909cc3`
  (467 KB, 381 files). Extracted to a clean directory and `diff -r` against
  the working tree: **identical** (`diff_rc=0`). No valid work overwritten.

### GitHub capability inspection (§2 — exact missing capabilities)

- Arena GitHub connector: **`unsupported`** for this session (no connected apps).
- `gh` CLI: not installed. `git` present, but `VICTORIA/` is **not a git
  repository** (no remote). No `GITHUB_TOKEN`/`GH_TOKEN` in environment.
- Network: `github.com` HTTP 200, `api.github.com` HTTP 403 (unauthenticated)
  — egress exists, but there are **no credentials and no repository** to push to.
- **Therefore no workflow was triggered and no run ID exists.** Claiming
  otherwise would be fabrication. The workflows were instead inspected,
  defect-fixed, YAML-validated, and are ready to run on first push.

### Workflow defects found & fixed (source-level, regression-guarded in audit)

1. Floating Flutter (`channel: stable`) in all 4 workflows → pinned
   `flutter-version: "3.24.5"` (project config targets Gradle 8.4 / AGP 8.3 /
   NDK 23.1.7779620; floating would drift templates and break the build).
2. Android CI never installed the NDK/platforms Flutter 3.24.5 requires →
   added `sdkmanager` step: `platforms;android-34`, `build-tools;34.0.0`,
   `ndk;23.1.7779620` (+ licence acceptance).
3. Android workflow hardcoded `build-tools/35.0.0/apksigner` env → removed;
   the build script auto-discovers the latest build-tools apksigner.
4. WiX unpinned (latest v5 risk vs our v4-schema `Victoria.wxs`) → pinned
   `wix --version 4.0.5`.
5. Windows script depended solely on `iscc.exe` being on PATH in a later
   step → fallback to known Inno Setup 6 install paths added.
6. No fail-fast audit / no checksum evidence → every workflow now runs
   `scripts/audit_check.py` before building and records artifact SHA-256
   (`sha256sum` / `shasum -a 256` / `Get-FileHash`) into the step summary.
   (One self-inflicted YAML break — unquoted `:` in a step name — was caught
   by local YAML parsing and fixed immediately.)

Audit after fixes: **152 checks PASSED** (132 prior + 20 Phase-9 guards).
Dart/Rust sources were not changed this phase; their last executed results
(6/6, 3/3, 5/5) stand. Zero `.html`/`.htm` re-verified.

### Manual execution instructions (exact, for the repository owner)

1. Create an empty GitHub repo; in `VICTORIA/` run:
   `git init && git add -A && git commit -m "VICTORIA 1.0.0" && git remote add origin <url> && git push -u origin main`
   (`git` + a GitHub PAT with repo scope, or use GitHub Desktop.)
2. Add secrets (Settings → Secrets → Actions) per platform:
   - Android: `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`,
     `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` (optional for unsigned
     validation builds; required for signed tag builds).
   - Windows: `WINDOWS_CODESIGN_CERT_THUMBPRINT` (optional; omission =
     unsigned artifacts, clearly reported).
   - macOS: `MACOS_DEVELOPER_ID_CERT_P12_BASE64`,
     `MACOS_DEVELOPER_ID_CERT_PASSWORD`, `MACOS_DEVELOPER_ID_APPLICATION`,
     `MACOS_DEVELOPER_ID_INSTALLER`, `APPLE_ID`,
     `APPLE_APP_SPECIFIC_PASSWORD`, `APPLE_TEAM_ID`.
   - iOS: `IOS_TEAM_ID`, `IOS_DISTRIBUTION_CERT_P12_BASE64`,
     `IOS_DISTRIBUTION_CERT_PASSWORD`, `IOS_PROVISIONING_PROFILE_BASE64`.
3. Actions tab → run each workflow via **workflow_dispatch** first
   (unsigned validation where secrets are absent); record run IDs.
4. Verify artifacts (names in §16 of the brief), sizes and SHA-256 from the
   step summaries; run install→launch→uninstall smoke tests on
   `windows-latest` self-hosted/device or manual machines; Android emulator
   test via `reactivecircus/android-emulator-runner` if desired (compilation
   alone does NOT verify permission handling).
5. Only after all gates pass: push tag `v1.0.0` to publish signed artifacts
   to the GitHub Release (workflows already gate publishing on artifacts).

### Per-platform status after Phase 9

| Platform | IMPLEMENTED | NATIVE INTEGRATED | BUILD PASSED | TESTS PASSED | INSTALLER GENERATED | INSTALLER VERIFIED | SIGNED | NOTARIZED | READY |
|---|---|---|---|---|---|---|---|---|---|
| Windows | ✅ | ✅ in-tree | ❌ NOT RUN (no GitHub access) | ⚠️ Dart/Rust only | ❌ | ❌ | ❌ | n/a | ❌ |
| macOS | ✅ | ✅ in-tree | ❌ NOT RUN (no GitHub access) | ⚠️ Dart/Rust only | ❌ | ❌ | ❌ | ❌ | ❌ |
| Android | ✅ | ✅ in-tree | ❌ NOT RUN (no GitHub access; sandbox attempt blocked Phase 6) | ⚠️ Dart/Rust only | ❌ | ❌ | ❌ | n/a | ❌ |
| iOS | ✅ | ✅ in-tree | ❌ NOT RUN (no GitHub access) | ⚠️ Dart/Rust only | ❌ | ❌ | ❌ | n/a | ❌ |

**Phase 9 gate: BLOCKED** — missing capability is repository/CI access and
signing credentials, not source readiness. No run IDs, artifacts, sizes, or
checksums (beyond the source ZIP) can be honestly reported.

---

## Final Release Engineering Addendum (2026-12-24)

Executed in the mandated phase order against the actual working tree
(previous ZIP SHA-256 `01b61510…3bc023a` revalidated; audit re-run first).

**Phase 1 — Revalidation:** 152-check audit PASSED on the current tree;
zero `.html`/`.htm`; ZIP/tree equivalence from Phase 9 still held before edits.

**Phase 2 — Defects found & fixed this phase (all verified in source):**
1. **macOS sandbox blocked all speed-test sockets** — `Release.entitlements`
   had `app-sandbox` but no `network.client`. Fixed in Release +
   DebugProfile entitlements (runtime functional defect on macOS).
2. **Android `res/` missing entirely** — manifest references
   `@mipmap/ic_launcher` but no styles/launch-background/icons existed;
   AAPT would fail resource linking (Phase 6 attempts died earlier in
   configuration). Restored the Flutter-template `res/` tree.
3. **Template placeholder identities** — iOS bundle id
   `com.example.victoriaIos`, macOS main target had **no** bundle id,
   iOS display name “Victoria Ios”, Windows exe metadata company
   “com.example”. Fixed: iOS `com.victoria.app`, macOS `com.victoria.macos`
   (all 3 main configs + tests), display names `VICTORIA`, Windows
   CompanyName/ProductName `VICTORIA`.
4. **Template Flutter icons shipped as app icons** — replaced with a
   generated VICTORIA icon set (graphite→sapphire gradient, emerald/blue V):
   Android mipmaps (48–192), iOS + macOS AppIcon sets (16–1024 per
   Contents.json), Windows multi-size `.ico` (8 sizes, verified magic).

**Phase 3 — CI/CD:** unchanged from Phase 9 fixes (pinned Flutter 3.24.5,
Android SDK packages, WiX 4.0.5, audit gate, SHA-256 summaries); YAML
re-validated. Still **not executed** — no GitHub access in this environment
(connector unsupported; no repo/remote/credentials), per Phase 9 evidence.

**Phases 4–7 — Production builds, signing, install testing:** **BLOCKED.**
- Windows/macOS/iOS: impossible on this Linux host (re-confirmed:
  `"build windows" only supported on Windows hosts`; macOS/iOS subcommands
  unavailable off macOS). No Xcode/VS/.NET SDK here.
- Android: Phase 9 instruction stands (do not repeat the constrained
  sandbox attempt that starved at 28 MB free RAM / FUSE in Phase 6).
- Consequently: **zero installers exist, nothing signed, macOS not
  notarized, install/launch/uninstall untested on every platform.**
  No sizes/checksums (beyond the source ZIP) can be reported honestly.

**Phase 8 — Security review (executed):**
- Secrets: audit credential scan clean — no private keys, credential
  literals, keystores, `key.properties`, or `.p12` anywhere in tree.
- Permissions: Android declares only INTERNET / ACCESS_NETWORK_STATE /
  ACCESS_WIFI_STATE / PACKAGE_USAGE_STATS (user-granted); no boot,
  foreground-service, background-mode, login-item, or autostart artifacts
  (machine-checked in audit). macOS sandbox retained; network.client added
  is the minimum for user-initiated tests.
- Network/logging: only user-initiated speed-test traffic to the
  user-selected host; no telemetry/analytics endpoints; no
  `print`/`debugPrint` in shared Dart sources (audit-checked).
- Storage: no persistence layer (no SharedPreferences/file writes in Dart
  or Kotlin sources) — samples live in memory only, matching no-background rule.
- Dependencies: pinned Flutter 3.24.5; `pub outdated` shows newer
  incompatible versions (not treated as vulnerabilities; no changes made
  during release freeze).

**Fresh test evidence this phase:** Dart logic **6 passed**, Flutter widget
**3 passed**, Rust **5 passed**; audit now **161 checks PASSED**
(152 + production-identity guards above).

### Final per-platform status

| Platform | IMPLEMENTED | NATIVE INTEGRATED | BUILD PASSED | TESTS PASSED | INSTALLER GENERATED | INSTALLER VERIFIED | SIGNED | NOTARIZED | READY |
|---|---|---|---|---|---|---|---|---|---|
| Windows | ✅ | ✅ in-tree | ❌ no Windows host | ⚠️ Dart/Rust/widget only | ❌ | ❌ | ❌ | n/a | ❌ |
| macOS | ✅ | ✅ in-tree | ❌ no Xcode | ⚠️ Dart/Rust/widget only | ❌ | ❌ | ❌ | ❌ | ❌ |
| Android | ✅ | ✅ in-tree | ❌ sandbox-blocked (Phase 6); CI not run | ⚠️ Dart/Rust/widget only | ❌ | ❌ | ❌ | n/a | ❌ |
| iOS | ✅ | ✅ in-tree | ❌ no Xcode | ⚠️ Dart/Rust/widget only | ❌ | ❌ | ❌ | n/a | ❌ |

**Release decision: NOT RELEASE READY.** Mandatory gates (real native
builds, generated/signed installers, notarization, install/launch/uninstall
verification) remain unmet for environment/access reasons documented above.
Unblocking requires only: push to GitHub → run the four workflows on native
runners → add signing secrets → verify artifacts. No source rewrite needed.

---

## Final Development Addendum — Repository completion & OpenCode handoff (2026-12-24)

**UI/UX final review (code-inspected, all screens):** no dead buttons
(no `onPressed: null` outside intentional disabled-while-running states),
no TODO/FIXME/placeholder text, debug banner off, no stray logging.
Loading (spinner/progress), error (`lastError` surface), and empty
("NotMeasured") states exist on the relevant screens. One accessibility
defect fixed: `CircularGauge` now merges into a single semantic
announcement (`Semantics(container: true, label: '<label>: <value> <unit>')`);
widget tests re-passed after the change (3/3). Navigation destinations are
text-labelled at both rail and bottom-bar sizes.

**Repository cleanup:** no stray temp/backup files found; `.gitignore`
completed (`key.properties`, `local.properties`, `*.iml` were missing —
signing-config leak risk closed). No source files deleted; platform
plugin copies in Runners are intentional build inputs, not duplicates.

**Documentation:** README wording corrected (TCP-connect latency, not
"ping"); CHANGELOG rewritten for 1.0.0-candidate with honest limitations;
`OPENCODE_FINAL_HANDOFF.md` added at repo root (architecture, stack,
tree, commands, SDKs, env/secrets table, test commands, prior findings,
blockers, exact OpenCode next steps, GitHub recommendations).

**Tests this phase:** widget 3/3 passed (after Semantics change), Dart
logic 6/6 passed; Rust unchanged since its 5/5 pass. Audit: **165 checks
PASSED**. Builds/installers/signing remain NOT RUN — environment limits
unchanged (no Windows/macOS hosts, no GitHub access, no credentials);
see Phase 9 capability inspection. Development is complete and the repo
is ready for independent verification through OpenCode; release readiness
is **not** claimed.

---

## Full-Review Pass (user-requested, 2026-12-24)

Re-inspected the whole tree at the owner's request ("is everything ready
to publish? fix whatever is broken"). Found and fixed:

1. **Inno Setup version was hardcoded** (`AppVersion=1.0.0`,
   `OutputBaseFilename=…v1.0.0…`) while the build script passed a dynamic
   version it never used — silent version drift on any future bump. Fixed:
   `{#MyAppVersion}` define (script now passes `/DMyAppVersion` from VERSION).
2. **Inno installed the wrong payload** — it sourced files from the raw
   Flutter build output, missing the staged .NET COM native library that
   the build script publishes into `releases\windows\staging`. Fixed:
   Inno now installs from staging (single source, same as WiX).
3. **CocoaPods Podfiles missing** for macOS/iOS (Linux `flutter create`
   skips them) — copied the SDK 3.24.5 template Podfiles into both runners
   so `pod install` works deterministically in CI.
4. **Stale documentation** claimed `shared/documentation/prototypes/`
   existed in three docs — corrected (removed under zero-HTML rule;
   design preserved in DESIGN-SPEC.md).

**Static analysis (correct invocation):** `dart analyze` without Flutter
package config produces 636 phantom `undefined_*` errors — diagnosed as
analyzer misconfiguration (tests compile/pass for real). Proper check:
`flutter analyze lib/src/widgets.dart lib/src/models.dart lib/src/aggregator.dart`
(CircularGauge/Semantics area included) → **No issues found**.

Audit after this pass: **170 checks PASSED**. Installers: still none —
this Linux sandbox cannot build Windows/macOS/iOS (host-gated, evidence in
Phase 6), the Android attempt starved on 1.9 GiB RAM/FUSE (Phase 6), and
no signing credentials exist here. Generating/renaming files to imitate
installers is explicitly refused; the four fixed workflows produce the
genuine artifacts on native runners (see OPENCODE_FINAL_HANDOFF.md §10).

---

## Per-Platform Installer Build Pass (owner-directed, 2026-12-24)

Owner asked for installer files for every platform with the mandated
languages, GitHub skipped. Executed everything this environment permits,
with real toolchains downloaded in-sandbox:

**Windows (C#/.NET 8 — real compile achieved):**
- Downloaded .NET SDK 8.0.428; `dotnet publish -r win-x64 -p:EnableComHosting=true`
  initially **FAILED with real errors** — `NativeNetworkService.cs` was
  missing `using System;`/`System.Collections.Generic;` (hand-written
  csproj has no ImplicitUsings) and `INativeNetworkService.cs` needed
  `using System;`. Would have failed in CI too. **Fixed.**
- After fix: publish succeeds → `Victoria.WindowsNative.dll` (8 KB) +
  `Victoria.WindowsNative.comhost.dll` (190 KB, SHA-256 prefix `03be9dc4…`),
  preserved outside the repo at `win-native-compiled/` as compile evidence
  (NOT an installer, NOT the app — the Flutter exe itself is host-gated).
- xUnit test project compiles clean (0 errors; COM hosting disabled only
  for the Linux-side compile check — NETSDK1091 host limitation).
- **WiX defect fixed:** comment contained `--release` (illegal `--` inside
  XML comment → not well-formed). Reworded; `Victoria.wxs` now parses.
  MSI/Setup.exe binaries still require a Windows host (Flutter build +
  WiX/Inno execution) — definitions are complete and validated.

**Android (Kotlin/Gradle — second real attempt, same wall):**
- Reinstalled JDK 17.0.21.1 + SDK 34/NDK; `flutter build apk --debug
  --target-platform android-arm64` ran 763 s in `assembleDebug` and was
  killed with memory at 37 MB free and zero intermediates produced.
  Conclusion stands: 1.9 GiB RAM + JuiceFS FUSE starves Gradle in this
  sandbox. No APK exists. (A debug-signed test APK was the goal — release
  signing needs the owner's keystore regardless.)

**macOS / iOS (Swift/Bash definitions — syntax-verified):**
- `bash -n` passes on all six shell scripts; all plists/entitlements/WiX
  parse as XML. Binaries (DMG/PKG/IPA) require Xcode on macOS — absent here.

Audit after this pass: **174 checks PASSED**. Installer binaries remain
gated on native hosts; everything compilable in this environment now
demonstrably compiles.

---

## Go/Fyne Update Validation Phase (2026-12-25)

**Status: BLOCKED at the missing Go toolchain. This was a read-only source
audit plus offline checks; no Go source was changed in this phase and no
application was launched.**

### Source audit performed

- Inspected all 13 `internal/update/` Go files, `version.go`, `ui/updates.go`,
  and the update integration in `ui/app.go`, including all update tests.
- Reviewed repository/applier interfaces, manifest and package validation,
  SHA-256/Ed25519 paths, staging re-verification, history persistence,
  rollback authorization, cancellation, and manager call sites.
- Reviewed locking source: `mu` precedes `historyMu` when both are held, and
  manager callbacks are invoked after locks are released. This is a source
  review, not a race-detector result.
- Confirmed the Updates tab is registered in `ui/app.go`; Check, Download,
  Install, Rollback, and Cancel controls call the corresponding manager
  methods. A nil applier leaves Install/Rollback disabled in the panel.
- Official Fyne API references checked: `ProgressBar.SetValue(float64)`,
  `Driver.DoFromGoroutine(func(), bool)` (since 2.6), `AppTabs`, `Button`, and
  `Device.IsMobile()`. These references support API compatibility but do not
  replace compilation against Fyne v2.8.5:
  https://docs.fyne.io/api/v2/widget/progressbar/,
  https://docs.fyne.io/api/v2/fyne/driver/,
  https://docs.fyne.io/api/v2/container/apptabs/,
  https://docs.fyne.io/api/v2/widget/button/.

### Offline commands actually run

- `git diff --check` — **PASS**.
- JSON parse of `update-repository/manifest/index.schema.json`,
  `update-repository/metadata/release.schema.json`, and
  `update-repository/metadata/signature.schema.json` — **PASS**.
- Custom delimiter/package structural check over 16 Go files — **PASS**; this
  is not a Go parser, compiler, or test.
- Whitespace check over new update files — **PASS**.
- `python3 scripts/audit_check.py` — **AUDIT PASSED (0 warning(s))**; legacy
  static audit only.

### Toolchain result and unrun gates

`go version` returned:

```text
/bin/bash: line 1: go: command not found
```

`go`, `go1.22`, `go1.22.0`, `go1.23`, `go1.24`, `/usr/local/go/bin/go`, and
`/usr/bin/go` were all missing; no local Go installation was found. `gofmt`
is also missing, and `go.sum` is absent. Therefore **none** of the following
has run: gofmt verification, `go mod tidy`, `go vet ./...`, `go test ./...`,
`go test -race ./...`, or `go build ./...`.

The existing tests cover source-level version, signature/tamper, compatibility,
staging, path, rollback, and history-startup cases, but they have not executed.
Dedicated secure-HTTPS network tests, cancellation tests, persistent-history
round-trip tests, concurrent-operation/race tests, and Fyne integration tests
are still required for the requested Phase 4/5 validation.

**Approval needed:** the smallest next installation is a Go 1.22.x SDK. The
declared Fyne modules and transitive dependencies require separate download
approval before `go mod tidy`, tests, or builds can run.

### SDK-only approval attempt (2026-12-25)

The user approved a Go 1.22.x SDK only. The official
`actions/go-versions` release `1.22.12-13149489080` was found for Linux x64,
but `gh release download` returned `EOF` when GitHub redirected the archive to
`release-assets.githubusercontent.com`, outside the permitted sandbox hosts.
The API asset request had the same redirect failure. No SDK archive exists in
the permitted toolcache repository tree, and no cached Go package or alternative
Go compiler was found. No SDK was installed, no archive was verified/extracted,
and no Fyne or transitive application module was downloaded. A user-provided
SDK or separately authorized CI route is still required.
