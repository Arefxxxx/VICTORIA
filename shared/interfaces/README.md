# shared/interfaces — capability contracts

Every platform feature is requested through a capability result. The UI must
render each state distinctly and must never substitute simulated numbers.

| State | Meaning | UI treatment |
|---|---|---|
| `Supported(value)` | Real value available now | Show value |
| `PermissionRequired(permission, rationale)` | User can grant it (e.g. Android Usage Access) | Explain + system prompt path |
| `Restricted(reason)` | OS policy/entitlement blocks it (e.g. iOS SSID detail) | Honest unavailable card |
| `Unsupported(reason)` | No such API exists on this OS (e.g. iOS per-app usage) | Honest unavailable card |

Per-platform expectations (details in each platform README):

- **Windows:** process/network tables via OS APIs; limited processes may need
  elevation — surface that, don't hide it.
- **macOS:** interface & path info via Network framework / BSD APIs; per-app
  bytes are limited by OS entitlements — show totals honestly.
- **Android:** per-app usage = `PermissionRequired` until Usage Access is granted.
- **iOS:** per-app usage = `Unsupported`; interface detail = `Restricted` without entitlement.

Channel-level specifications (mobile) live in the preserved mobile architecture
note under `../documentation/prototypes/mobile/ARCHITECTURE.md`.

## Language bindings

The abstract capability interface is Dart (`shared/flutter_ui/`). Each
platform implements it exactly once in its native language
(Windows C# · macOS Swift · Android Kotlin · iOS Swift) behind the
Flutter plugin channel. See `docs/architecture/TECHNOLOGY-MAP.md` §3.
