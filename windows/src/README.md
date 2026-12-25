# windows/src

Windows implementation roots:

- `flutter_app/` — **Dart (Flutter)** Windows shell (entrypoint + generated runner)
- `native_dotnet/` — **C# (.NET 8)** native layer using Windows Native APIs

Shared UI comes from `../../shared/flutter_ui/`; the optional Rust core in
`../../shared/rust_core/` is consumed via P/Invoke from C# only where profiled.

**Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
`../../docs/architecture/TECHNOLOGY-MAP.md` §7. The HTML prototype in
`../../shared/documentation/prototypes/desktop/` is the visual reference only.
