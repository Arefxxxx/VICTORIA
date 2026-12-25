# Development — VICTORIA

## Repository rules

- One GitHub repository, four independent platform projects (`windows/`,
  `macos/`, `android/`, `ios/`). Never mix binaries or build outputs across platforms.
- Shared material lives in `shared/` (contracts, models, design references).
  Platform code must not depend on another platform's code.
- The original HTML design prototypes were removed from this repo (zero-HTML
  rule); their design spec is preserved in `docs/development/DESIGN-SPEC.md`.
  not production sources. Do not ship them as apps.
- No generated binaries in git. Releases are built by GitHub Actions and
  published to GitHub Releases (`releases/` folders are CI landing zones).
- Version source of truth: `VERSION` at the root.

## Prerequisites (final stack — see `docs/architecture/TECHNOLOGY-MAP.md`)

- **All platforms:** Flutter SDK (Dart shared UI in `shared/flutter_ui/`), Python 3 (build/release helpers).
- **Rust (conditional):** Rust toolchain only for platforms that link `shared/rust_core/` FFI — and only after a profiled hotspot justifies it.
- **Windows:** .NET 8 SDK + Visual Studio C++ workload (generated Flutter runner).
- **macOS:** Xcode (Swift native layer) + Flutter SDK.
- **Android:** JDK 17 + Flutter SDK (+ Android SDK via Flutter).
- **iOS:** Xcode + Flutter SDK; Apple Developer Program for signing.

## Workflow

1. Branch per platform concern (`windows/feature-…`, `ios/fix-…`, …).
2. Keep changes inside the owning platform directory (+ `shared/` contracts if needed).
3. Run that platform's validation/tests (`<platform>/scripts/` and `tests/`).
4. CI: the matching `build-<platform>.yml` runs on relevant path changes.
5. Releases: bump `VERSION`, update `CHANGELOG.md` + `docs/releases/`, tag `vX.Y.Z`.

## Product invariants (code review checklist)

- [ ] No background service/timer that survives the app being closed.
- [ ] No auto-start registration of any kind.
- [ ] No telemetry/analytics SDKs or endpoints.
- [ ] Speed tests start only from an explicit user action.
- [ ] Unavailable OS capabilities render honest states (see `shared/interfaces/`).
