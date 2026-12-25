# macos/installer

macOS packaging configuration lives here (DMG layout, PKG component,
Developer ID signing + notarization steps). Produces, per release:

- `VICTORIA-macOS-v<version>.dmg`
- `VICTORIA-macOS-v<version>.pkg`

Outputs are written to `../../releases/macos/` by CI and published to GitHub
Releases. Binaries are never committed to git.
