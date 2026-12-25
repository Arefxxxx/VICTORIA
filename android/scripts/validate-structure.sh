#!/bin/sh
# Validates the android platform directory layout. Exit 1 on any problem.
set -eu
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
missing=0
for d in "android/android/app" "android/lib" "android/android/app/src/main/kotlin" "shared/flutter_ui" "shared/rust_core" "android/assets" "android/scripts" "android/tests" "shared/core" "shared/models" "shared/interfaces" "docs" "releases/android" ".github/workflows/build-android.yml"; do
  # assets dir is capitalised on iOS
  case "android" in ios) d=$(printf '%s' "$d" | sed 's|android/assets|android/Assets|');; esac
  if [ ! -e "$ROOT/$d" ]; then echo "Missing: $d" >&2; missing=1; fi
done
[ "$missing" -eq 0 ] || exit 1
echo "android structure OK"
