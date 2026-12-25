# macos/src

macOS implementation roots:

- `flutter_app/` — **Dart (Flutter)** macOS shell (entrypoint + generated runner)
- `native_swift/` — **Swift (macOS SDK)** native layer

Shared UI comes from `../../shared/flutter_ui/`; the optional Rust core in
`../../shared/rust_core/` is linked from Swift via C FFI only where profiled.

**Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
`../../docs/architecture/TECHNOLOGY-MAP.md` §7. The HTML prototype in
`../../shared/documentation/prototypes/desktop/` is the visual reference only.
