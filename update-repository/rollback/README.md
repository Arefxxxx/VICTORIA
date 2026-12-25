# Rollback information

Rollback data consists of verified earlier packages and rollback metadata
returned by a validated platform applier, or signed rollback metadata on the
currently installed release. The local update history records the connection
between installed and previous versions. History is checked first; signed
current-release metadata is the fallback. The target package is always verified
before the applier receives it.

No rollback packages or placeholder rollback records are registered here.
Rollback is attempted only when a compatible verified package and an applier
are available.
