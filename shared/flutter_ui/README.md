# shared/flutter_ui — Dart (Flutter)

The single shared UI package for all four platforms: screens, components,
themes and Dart-side state. Depends only on platform-independent packages and
on the capability interfaces in `../interfaces/` — never on OS APIs.

Platform entrypoints (`windows/src/flutter_app`, `macos/src/flutter_app`,
`android/lib`, `ios/lib`) import this package. Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
package is generated in the first implementation step
(`docs/architecture/TECHNOLOGY-MAP.md` §7). The HTML prototypes under
`../documentation/prototypes/` are the visual reference, not sources.
