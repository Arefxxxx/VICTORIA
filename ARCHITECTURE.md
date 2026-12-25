# VICTORIA — Target Go + Fyne Architecture

## Principles

- Go is the sole handwritten application implementation language after migration.
- Fyne owns every screen, widget, navigation control, dialog, form, chart, and interaction.
- Business logic, models, configuration, networking, monitoring, services, tests, and automation are Go packages.
- Platform integration is limited to the smallest strictly Go-owned native-runtime layer needed for real OS facts or lifecycle events. Required declarative manifests and generated packaging glue are documented separately.
- Unsupported or permission-restricted data is represented explicitly; no simulated production measurements.
- Monitoring and diagnostics are foreground-scoped and cancelled on close/background transitions.
- Old implementations remain recoverable until tested Go replacements work; the final tree must not contain duplicate active architectures.

## Current foundation status

The current checkout contains a **source-only, uncompiled and untested** Go/Fyne foundation under `cmd/`, `internal/`, and `ui/`. Its entry point deliberately selects `platform.NewUnsupportedProvider` until real target-platform providers are implemented and validated. This is not a completed feature migration. The legacy Flutter/native architecture remains active.

## Actual foundation layout

```text
version.go                       canonical VERSION embedded into the Go build
cmd/victoria/main.go             process entry point; currently unsupported provider
internal/capability/result.go    capability states and typed results
internal/models/models.go        platform-neutral data contracts and formatting
internal/config/settings.go      local settings validation/defaults
internal/platform/provider.go    provider interface and unsupported fallback
internal/monitoring/             aggregation, foreground controller, and tests
internal/speedtest/              manual TCP/HTTP diagnostics and tests
internal/update/                 signed update repository, manager, history, and tests
ui/app.go                        Fyne screens/navigation/lifecycle wiring
ui/updates.go                    Fyne update status, progress, notes, and history
ui/components/ring.go            Fyne gauge/donut components
ui/theme/theme.go                five Fyne palettes and preferences
FyneApp.toml                     declarative application/package metadata
update-repository/               canonical signed update schemas and registry layout
go.mod                           Go 1.22.0 / Fyne v2.8.5 declaration
go.sum                           required after approved module resolution
```

## Target module boundaries

- `internal/models` and `internal/capability` have no UI or OS dependency.
- `internal/monitoring` depends only on provider interfaces and a clock.
- `internal/speedtest` has no automatic trigger and accepts an explicit context for cancellation.
- `internal/update` coordinates signed metadata, verified staging, history, and
  platform appliers; it never executes packages itself and defaults to no
  repository, trust roots, or installer.
- `internal/platform` exposes one capability contract with OS-specific Go implementations behind build tags/providers.
- `ui` consumes controller snapshots and schedules updates on the Fyne driver; it never invents measurements.
- Configuration is local, versioned, and contains no credentials or telemetry.
- Update metadata is signed; packages require SHA-256 and Ed25519 verification
  before a validated platform applier can install them. Updates are manual.
- Go automation owns equivalent build/audit validation after legacy scripts are retired.

## Platform-native boundary

Fyne v2.8.5 supplies `driver.RunNative`; Android exposes VM/environment/context pointers for native-runtime calls. Any JNI or other OS integration must itself be owned by Go application source, with required Java/Objective-C artifacts limited to generated packaging glue. Existing handwritten Kotlin, Swift, C#, and C++ plugins cannot remain in the final architecture.

If a required OS API cannot be accessed without violating that rule, the implementation must preserve an honest `restricted`/`unsupported` state and document the limitation. It must not silently retain another handwritten application language or fabricate a measurement.

## Temporary migration boundary

The current Flutter/native tree remains untouched during foundation validation. Removal occurs feature-by-feature only after the Go replacement passes equivalent tests and builds. Historical documentation may remain with an explicit legacy label. Git history provides recoverability; no personal files or unrelated resources are removed.
