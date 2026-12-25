# VICTORIA central update repository

This directory is the canonical registry for VICTORIA update metadata and
package references. It is intentionally separate from the legacy `releases/`
packaging directories and from the Flutter/native source trees.

**Current contents:** schemas and documentation only. No releases, patches,
packages, checksums, signatures, or rollback artifacts are registered. No fake
release or placeholder installer has been created.

## Layout

```text
update-repository/
  manifest/index.schema.json       signed envelope schema
  metadata/                       payload and signature schemas
  releases/                       real release storage when registered
  patches/                        patch storage when registered
  checksums/                      optional maintainer checksum files
  changelogs/                     optional human-readable notes
  rollback/                       rollback metadata when available
  platforms/{windows,macos,android,ios}/
    releases/                     real platform release packages when registered
    patches/                      real platform patch packages when registered
  .staging/                       ignored, temporary verified downloads
```

The application reads `manifest/index.json` from one configured repository.
That file is a signed envelope containing a `payload` and a detached `signature`.
The payload schema is in `metadata/release.schema.json`; the envelope schema is
in `manifest/index.schema.json`. Package paths may use root `releases/` or
`patches/`, or the matching `platforms/<platform>/releases/` or
`platforms/<platform>/patches/` directory. A platform-specific path must match
the package's `platform` field; paths cannot escape or cross platforms.

## Versioning

Versions are strict `MAJOR.MINOR.PATCH` semantic versions. A leading `v` is
accepted when reading installed/version input and normalized by the Go manager;
manifest schema versions do not include it. Prerelease and build suffixes are
rejected. Releases use `kind: "release"`; patches use `kind: "patch"` and a
`baseVersion`, and the installed version must match that base before a patch is
offered or downloaded. Bug fixes and security updates use their corresponding
kinds.

Every release entry requires a release date, supported platforms, changelog,
compatibility range with a minimum supported version, and platform packages.
Packages require platform, architecture, kind, filename, size, SHA-256, and a
detached signature. Optional rollback metadata identifies a previous version.

## Distribution

A maintainer publishes one signed manifest and registers every platform package
in that manifest. The Go manager supports:

- an HTTPS repository URL, with same-origin HTTPS redirects and package URLs;
- a local repository using the same directory layout for offline validation;
- manual checks, download/verification, installation through a platform
  applier, persistent history, and verified rollback through that applier.

The existing GitHub release workflows and `releases/` directories remain
legacy packaging configuration. They are not a second update manager and have
not been moved or deleted. Publishing this new repository or changing release
workflows requires separate permission.

## Security model

- Manifest `ed25519` signatures cover the exact payload JSON bytes;
  `ed25519-sha256` signatures cover the SHA-256 digest of those bytes.
- Package SHA-256 values are checked while downloading.
- Package Ed25519 signatures cover the raw 32-byte SHA-256 digest.
- Only configured trusted public keys are accepted; a manifest cannot supply
  its own trust root. Private signing keys are never stored in this repository.
- Remote repositories require HTTPS and reject cross-origin redirects/packages.
- Package bytes are ignored by Git and belong in approved artifact storage;
  schemas, signed metadata, and documentation remain trackable. Downloads have
  size limits, are written with owner-only permissions where supported to
  ignored staging storage, and are never executed by the manager itself.
  Staged files are verified again before reuse and applier calls.
- A package is passed to an applier only after both integrity checks pass.
- Update history defaults to `VICTORIA/update-history.json` in the OS user
  configuration directory when available, with an in-memory fallback. It is
  written with owner-only permissions and atomic replacement where supported.
  If an existing history file is unreadable or invalid, it is preserved and
  persistent history/old rollback data are disabled with a visible warning.
  History contains metadata, not private keys or packages.

## Platform limitations

The manager has an `Applier` interface because installation is platform-specific
and signing-restricted. The current application does not configure a validated
applier, so Install and Rollback are disabled and report an honest error if
invoked programmatically. Windows, macOS, Android, and iOS installers must be
implemented and tested separately; iOS in particular has no silent in-app
installation path.

## Validation status

The Go update manager and Fyne panel are source-only at this point. Go/gofmt and
Fyne modules are unavailable in the current environment, and no dependency
download was approved for this task. No Go tests, builds, platform packages, or
live update distribution have been validated. See `../UPDATE_REPORT.md`.
