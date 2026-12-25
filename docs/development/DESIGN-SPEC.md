# VICTORIA — UI Design Specification (extracted from prototypes)

Source: the former desktop/mobile HTML prototypes (removed from this repo;
design language transferred to Flutter/Dart during implementation).

## Brand and themes

- Premium minimalist dark-first identity. Five colour themes on every platform:
  **Blue (Sapphire), Red (Ruby), White (Pearl), Black (Onyx), Green (Emerald)** —
  Dart `AppThemeKind` in `shared/flutter_ui/lib/src/theme.dart`.
- Download = emerald accent, Upload = electric-blue accent, consistent everywhere.
- Glass cards: translucent gradient surfaces, blur where supported, 1px light
  borders, soft shadows, subtle hover lift on desktop.

## Rules

- **No line charts.** Circular gauges and donuts only; bars only for
  per-app share and last-7-days totals.
- Readable numbers first; sample/demo values are never presented as measurements.
- Unavailable OS data renders honest states (see `shared/interfaces/`).

## Desktop (Windows/macOS shells)

Navigation rail: Home, Applications, Usage, Network, Speed Test, Settings.
Dashboard: live speed gauges, session totals, usage donut, quality row, top apps.

## Mobile (Android/iOS shells)

Bottom navigation: Home, Usage, Network, Speed Test, Settings (portrait,
safe areas, 44pt+ targets). Applications live inside Usage.
Android shows per-app usage only with Usage Access granted; iOS shows an
explicit unsupported state. Widgets: CircularGauge, UsageDonut,
UnsupportedStateCard (`shared/flutter_ui/lib/src/widgets.dart`).
