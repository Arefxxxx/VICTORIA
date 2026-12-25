# Releases

Real release directories are created only for registered, signed releases using
the canonical `MAJOR.MINOR.PATCH` version (for example, a directory named with
a leading `v` is a storage convention, not a separate version format). Root
`releases/` paths and matching `platforms/<platform>/releases/` paths are
accepted; platform-specific paths must match the package platform.

No release directories or packages are registered in this checkout. Package
bytes may be kept in approved central artifact storage and referenced by an
HTTPS URL in the signed manifest; local repositories use relative `path`
values. Every package requires an exact size, SHA-256 digest, and detached
Ed25519 signature over that digest.
