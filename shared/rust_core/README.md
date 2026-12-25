# shared/rust_core — Rust (FFI core)

Optional Rust monitoring core, exposed over a plain C ABI and consumed via
FFI (Windows: P/Invoke from C# · macOS/iOS: static lib from Swift ·
Android: JNI `.so` from Kotlin).

Scope is strictly pure, hot logic — sample aggregation, rolling statistics,
heavy parsing. No OS APIs, no permissions, no I/O policy. A component enters
Rust only after profiling shows a meaningful win (`../architecture/TECHNOLOGY-MAP.md` §4).

Status (second-audit decision): **implemented and unit-tested, deliberately
NOT linked into any platform binary.** Profiling has not demonstrated a hot
path where Rust beats the Dart aggregator at VICTORIA's sample rates
(1 Hz foreground sampling), so per the stack rule Rust stays an isolated,
tested crate exposing a C ABI (`src/lib.rs`) until a measured hotspot
justifies FFI linking. It is never reported as integrated while unlinked.
Re-evaluate after first on-device profiling (see AUDIT-REPORT §14).
