# Installation — VICTORIA

> **Status:** No installers are published yet. The native applications are
> being built per platform. When they are ready, packages will be published
> exclusively on the **GitHub Releases** page of this repository — always one
> file per platform, never a universal installer.

## Windows (planned)

- Download `VICTORIA-Windows-v<version>-Setup.exe` (installer wizard) **or**
  `VICTORIA-Windows-v<version>.msi` (Enterprise deployment).
- Run the installer. VICTORIA starts only when *you* open it — no background
  service, no auto-start is installed.
- SmartScreen may warn until a code-signing certificate is applied; official
  signed builds will show the publisher name.

## macOS (planned)

- Download `VICTORIA-macOS-v<version>.dmg` (drag to Applications) **or**
  `VICTORIA-macOS-v<version>.pkg` (managed rollout).
- Official builds will be Developer-ID signed and notarized; Gatekeeper will
  accept them without workarounds.

## Android (planned)

- `VICTORIA-Android-v<version>.apk` — direct install on a compatible device, or
- `VICTORIA-Android-v<version>.aab` — Play Store bundle (delivered via Play).
- Per-application usage requires the optional **Usage Access** permission,
  granted by you in Android Settings. Without it, VICTORIA shows device totals.

## iOS (planned)

- `VICTORIA-iOS-v<version>.ipa` — distributed via TestFlight/App Store under
  Apple's signing and provisioning requirements (no sideloading instructions
  will be published for store builds).
- Per-application usage is not available on iOS: Apple exposes no such API,
  and the app says so instead of estimating.

## After installing (all platforms)

Open VICTORIA to start monitoring; close it to stop everything. There is no
background agent, telemetry or automatic speed test to configure — by design.
