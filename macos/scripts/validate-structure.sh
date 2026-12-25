#!/bin/sh
# Validates the macos platform directory layout. Exit 1 on any problem.
set -eu
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
missing=0
for d in "macos/src" "macos/src/flutter_app" "macos/src/native_swift" "shared/flutter_ui" "shared/rust_core" "macos/assets" "macos/scripts" "macos/tests" "shared/core" "shared/models" "shared/interfaces" "docs" "releases/macos" ".github/workflows/build-macos.yml"; do
  # assets dir is capitalised on iOS
  case "macos" in ios) d=$(printf '%s' "$d" | sed 's|macos/assets|macos/Assets|');; esac
  if [ ! -e "$ROOT/$d" ]; then echo "Missing: $d" >&2; missing=1; fi
done
[ "$missing" -eq 0 ] || exit 1
echo "macos structure OK"
