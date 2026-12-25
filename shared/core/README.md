# shared/core

Platform-agnostic VICTORIA concepts at the *documentation/contract* level
(canonical names, lifecycle rules, honest-capability vocabulary).

Deliberately no executable code yet: each platform implements these contracts
independently. A shared code package may be introduced later only where it is
technically appropriate and explicitly approved (see
`docs/architecture/REPOSITORY-ARCHITECTURE.md` §3/§5).

Core invariants defined here:
- Monitoring exists only while the app UI is open (foreground lifecycle).
- Speed tests are explicit user actions; results are timestamped, on-device.
- Every metric carries its provenance (real API vs unavailable) — see `../interfaces/`.

## Where code lives under the final stack

- UI/session logic: **Dart** in `../flutter_ui/`.
- Pure hot-path logic (only if profiled): **Rust** in `../rust_core/`.
- OS facts: exactly one native layer per platform (C# / Swift / Kotlin / Swift).
