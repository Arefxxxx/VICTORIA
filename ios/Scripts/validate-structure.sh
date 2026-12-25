#!/bin/sh
# Validates the ios platform directory layout. Exit 1 on any problem.
set -eu
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
missing=0
for d in "ios/App" "ios/App/NativeModule" "ios/lib" "shared/flutter_ui" "shared/rust_core" "ios/assets" "ios/Scripts" "ios/Tests" "shared/core" "shared/models" "shared/interfaces" "docs" "releases/ios" ".github/workflows/build-ios.yml"; do
  # assets dir is capitalised on iOS
  case "ios" in ios) d=$(printf '%s' "$d" | sed 's|ios/assets|ios/Assets|');; esac
  if [ ! -e "$ROOT/$d" ]; then echo "Missing: $d" >&2; missing=1; fi
done
[ "$missing" -eq 0 ] || exit 1
echo "ios structure OK"
