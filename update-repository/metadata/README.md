# Update metadata

`signature.schema.json` defines detached Ed25519 signatures. Manifest signatures
use either the exact payload bytes or its SHA-256 digest according to the
algorithm field; package signatures always cover the raw package digest.
`release.schema.json`
defines the signed payload, including releases, patches, bug fixes, security
updates, compatibility, platform packages, checksums, and optional rollback
information. `../manifest/index.schema.json` defines the signed envelope.

These are schemas, not release instances. No private signing key, public key
pair, release, package, checksum, or signature is stored here. Trust roots are
configured in the application out of band; a manifest cannot introduce its own
trust root.
