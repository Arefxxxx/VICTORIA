# Release process — VICTORIA

## Versioning

- Single product version in `VERSION` (SemVer, e.g. `1.0.0`).
- Each platform adds its own build number at packaging time.
- Artifact names: `VICTORIA-<Platform>-v<version><build>.<ext>`

## Artifacts per platform

| Platform | Files | Destination |
|---|---|---|
| Windows | `VICTORIA-Windows-v<version>-Setup.exe`, `VICTORIA-Windows-v<version>.msi` | GitHub Release assets |
| macOS | `VICTORIA-macOS-v<version>.dmg`, `VICTORIA-macOS-v<version>.pkg` | GitHub Release assets |
| Android | `VICTORIA-Android-v<version>.apk`, `VICTORIA-Android-v<version>.aab` | GitHub Release assets / Play |
| iOS | `VICTORIA-iOS-v<version>.ipa` | GitHub Release assets / TestFlight / App Store |

## Process

1. Draft release notes in `docs/releases/` and update `CHANGELOG.md`.
2. Bump `VERSION`; commit on `main`.
3. Tag `vX.Y.Z`. The four workflows trigger independently per platform.
4. Each workflow: validate → test → build → verify artifacts → upload artifact.
5. A publish job runs **only** on the tag and **only** after a verified build;
   it attaches that platform's files to the GitHub Release.
6. Failed or incomplete builds publish nothing. Fix, bump build number, re-run.

## Signing (GitHub Secrets only — never commit secrets)

- Windows: code-signing certificate for `.exe/.msi`.
- macOS: Developer ID certificate + notarization credentials.
- Android: upload keystore (base64 secret) for `.aab`/release `.apk`.
- iOS: distribution certificate + provisioning profiles + App Store Connect keys.

Until these exist for a platform, its workflow performs validation only and
publishes nothing — by design.
