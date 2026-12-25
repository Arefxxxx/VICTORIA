# VICTORIA — Target Go + Fyne Architecture

## Principles

- Go is the sole application implementation language after migration.
- Fyne owns the cross-platform interface.
- Business logic, models, configuration, networking, monitoring, services, and tests are Go packages.
- Native integration is limited to the smallest Go-compatible platform layer needed for real OS facts or lifecycle events.
- Unsupported or permission-restricted data is represented explicitly; no simulated production measurements.
- Monitoring and diagnostics are foreground-scoped and cancelled on close/background transitions.

## Source-only foundation status

The layout below has been added as new source under `cmd/`, `internal/`, and `ui/`. It has not been compiled or tested. The current entry point deliberately uses an unsupported provider until a real target-platform provider is implemented and validated; this is not a completed feature migration.

## Proposed module layout

```text
cmd/victoria/main.go             process entry point
internal/app/                   application composition and lifecycle
internal/core/                  capability states and shared domain rules
internal/models/                immutable network/usage/result models
internal/services/              application services and preferences
internal/network/               platform-neutral network contracts/providers
internal/monitoring/            sampling, aggregation, foreground lifecycle
internal/speedtest/             manual HTTP/TCP measurement and cancellation
internal/config/                versioned local configuration
internal/platform/windows/      minimal Windows API integration
internal/platform/macos/        minimal macOS integration, if available
internal/platform/android/      minimal Android integration, if available
internal/platform/ios/          minimal iOS integration, if available
ui/screens/                     Fyne screens
ui/components/                  gauges, donuts, state cards
ui/theme/                       Fyne palettes/theme
ui/navigation/                  responsive navigation
assets/                         branding/resources
tests/                          Go tests and test helpers
go.mod / go.sum                 Go module and locked dependencies
```

## Boundaries

- `internal/models` and `internal/core` have no UI or OS dependency.
- `internal/monitoring` depends only on counter-provider interfaces and a clock.
- `internal/speedtest` has no automatic trigger and accepts an explicit context for cancellation.
- Platform packages expose the same capability contract; unavailable capabilities return a reason and state.
- `ui` consumes application state and never invents measurements.
- Configuration is local, versioned, and contains no credentials or telemetry.

## Temporary migration boundary

The current Flutter/native tree remains untouched during foundation work. It will be removed only after the Go replacement passes build and feature tests. Historical documentation may remain with an explicit legacy label.
