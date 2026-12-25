# VICTORIA Centralized Update System — Implementation Report

**Date:** 2026-12-25
**Branch:** `arena/de50a0dd-victoria`
**Status:** source implementation and central schemas added locally; **not compiled, not tested, not published**.

## 1. Architecture

The update system has one canonical registry at `update-repository/` and one Go
manager at `internal/update/`. The Fyne interface is `ui/updates.go`, mounted as
the **Updates** tab by `ui/app.go`. The canonical product version is embedded
from the existing `VERSION` file through `version.go`; it is not duplicated in
the update manager.

There was no pre-existing update manager or update registry to reuse. Existing
`releases/` directories contain only README/.gitkeep files, and the release
process documentation describes packaging rather than installed updates. Those
files were not moved, deleted, or overwritten.

### Main Go components

| File | Responsibility |
|---|---|
| `internal/update/version.go` | Strict semantic-version parsing and comparison |
| `internal/update/types.go` | Release, package, signature, compatibility, history, and snapshot contracts |
| `internal/update/repository.go` | HTTPS and local repository transports with path/origin limits |
| `internal/update/security.go` | SHA-256 and Ed25519 verification helpers |
| `internal/update/manifest.go` | Signed manifest verification, validation, compatibility, and release selection |
| `internal/update/stage.go` | Bounded download, checksum/signature verification, and safe staging |
| `internal/update/install.go` | Platform applier boundary and explicit unsupported implementation |
| `internal/update/history.go` | Atomic owner-only history and rollback-target lookup |
| `internal/update/manager.go` | Manual check, download, install, rollback, progress, and lifecycle coordination |
| `ui/updates.go` | Fyne version, progress, release-notes, history, and action interface |

## 2. Central storage and versioning

The repository contains JSON schemas and documentation under `manifest/`,
`metadata/`, `releases/`, `patches/`, `checksums/`, `changelogs/`, `rollback/`,
and `platforms/{windows,macos,android,ios}/{releases,patches}/`.

No release instance is registered. In particular, no `v1.0.0` or `v1.1.0`
release entry, package, checksum, signature, or rollback record was invented.
Real releases must be added only after their artifacts and signatures exist.

Versions use the stable `MAJOR.MINOR.PATCH` profile of Semantic Versioning. The
manager accepts a leading `v` on user input and normalizes it, rejects leading
zeroes and prerelease/build suffixes, and orders numeric components without
lexicographic mistakes. Manifest versions are strict and have no `v` prefix.
`kind` distinguishes `release`, `patch`, `bugfix`, and `security`; patches
require an older `baseVersion`, and the installed version must match that base
before a patch is offered or downloaded.

## 3. Distribution mechanism

`Repository` is implemented by:

- `HTTPRepository`: one explicitly configured HTTPS base URL, reading
  `manifest/index.json`; redirects and package URLs must remain on that origin,
  and packages must be under `releases/` or `patches/`;
- `LocalRepository`: the same layout on disk for maintainer/offline validation,
  with relative paths confined to root or matching platform release/patch
  directories. Platform-specific paths must match the package platform.

The manager supports checking the newest compatible release, downloading and
verifying a package, installing through an `Applier`, recording progress and
history, and rolling back through the same verified path. Checks and downloads
are manual; there is no automatic update request or background installer.
Rollback authorization comes from verified history first, then from signed
rollback metadata on the currently installed release. The older target package
is downloaded and verified through the same path before the applier is called.

The default UI configuration deliberately has no repository URL, trusted keys,
or applier. This prevents an unconfigured application from contacting an
invented server or trusting repository-supplied keys. A deployment must supply
those values through its Go configuration before live distribution is enabled.

## 4. Security model

1. The central manifest is an envelope with a signed `payload` and detached
   Ed25519 `signature`; verification uses only the configured metadata public
   key and key ID. `ed25519` covers the exact payload bytes, while
   `ed25519-sha256` covers the SHA-256 digest of those bytes.
2. Every package has an exact size and SHA-256 digest. The downloader hashes the
   received bytes and rejects mismatch or oversize responses.
3. Package signatures use `ed25519-sha256`: Ed25519 verifies the signature over
   the raw 32-byte SHA-256 digest, using the configured package public key.
4. Remote transport is HTTPS-only and same-origin. Local paths are confined to
   `releases/` and `patches/`.
5. Verified files are staged owner-only under ignored `update-repository/.staging/`.
   They are re-hashed and signature-checked before reuse and immediately before
   an applier call. The manager never executes them. A nil or unsupported
   applier blocks install and rollback.
6. History defaults to `VICTORIA/update-history.json` in the OS user
   configuration directory when available, with an in-memory fallback. It is
   written as owner-only JSON through a temporary file and atomic rename where
   supported. Invalid/unreadable existing history is preserved and disabled
   with a visible warning rather than blocking application startup. It contains
   no private keys or package contents.
7. Private signing keys, credentials, provisioning profiles, and keystores are
   not included in the repository.

## 5. Platform-specific limitations

| Platform | Current update status | Required before live installation |
|---|---|---|
| Windows | No applier configured; no package registered | Validated Go/Windows installer integration, Authenticode/signature policy, x64/ARM64 tests, install/rollback tests |
| macOS | No applier configured; no package registered | Developer ID/notarization policy, arm64/x86_64/universal package tests, install/rollback tests |
| Android | No applier configured; no package registered | Android SDK/NDK build, ABI/signing verification, permission/lifecycle and install tests |
| iOS | No applier configured; no package registered | Apple signing/provisioning and a user-mediated or validated installation flow; silent in-app installation is not assumed |

A platform is not claimed supported merely because its package can be
described in a manifest. Real platform builds and installation tests remain
required.

## 6. Fyne integration

The Updates tab displays current version, latest compatible version, update
availability, manual check action, download/verification progress, installation
status, release notes, signed release history, and recent update history.
Download and install are separate actions, and Cancel requests cancellation of
the active operation. Install and rollback buttons remain disabled without a
validated applier and required trust keys. UI callbacks are scheduled on the
Fyne driver, following the existing application pattern.

## 7. Build and test results

- Go source was added, but **Go and gofmt are not installed** in the current
  environment.
- Fyne modules and `go.sum` remain absent; no dependency download was performed.
- **Go formatting, dependency validation, unit tests, integration tests, and
  builds: NOT RUN.**
- Windows, macOS, Android, and iOS builds: **NOT RUN**.
- No update packages or installation artifacts were generated. Go tests use
  only ephemeral synthetic bytes and generated test keys; they do not register
  or publish a release.
- No commit, push, merge, release publication, or application launch was
  performed for this task.

Static JSON/schema and source checks may be run locally, but they are not a
substitute for compilation or tests.

## 8. Required next gates

1. Supply the canonical HTTPS repository URL and trusted Ed25519 public keys
   through an approved configuration process; never add private keys.
2. Implement and validate platform appliers before enabling Install/Rollback.
3. Approve a Go/Fyne toolchain route, then run formatting, dependency
   validation, unit/integration tests, and supported-platform builds.
4. Register only real signed releases and packages. Publish or push this work
   only with separate permission.
