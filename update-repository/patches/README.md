# Patches

Patch packages belong here when the signed manifest marks a release with
`kind: "patch"` and supplies an older `baseVersion` that matches the installed
base before offering or downloading it. Matching
`platforms/<platform>/patches/` paths are also accepted. Patch, bug-fix, and
security versions still use the stable `MAJOR.MINOR.PATCH` update profile; no
prerelease or build suffix is accepted by the update manager.

No patch packages are registered in this checkout.
