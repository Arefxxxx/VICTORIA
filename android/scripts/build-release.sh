#!/usr/bin/env bash
# VICTORIA Android release build (explicit entrypoint lib/main_android.dart).
# Builds BOTH the APK and the AAB; verifies signatures with apksigner when a
# release keystore is configured (ANDROID_KEYSTORE_PATH +
# key.properties). Unsigned builds are labelled as such and never claimed
# distributable.
set -euo pipefail
# Report only the failing source line; never print arguments or secrets.
trap 'echo "::error::Release build failed at script line $LINENO"' ERR

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
APP_DIR="$ROOT/android"
RELEASE_DIR="$ROOT/releases/android"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
APKSIGNER="${APKSIGNER:-$(command -v apksigner || true)}"

echo "== Flutter pub get / analyze"
(cd "$APP_DIR" && flutter pub get)
(cd "$APP_DIR" && flutter analyze --no-fatal-warnings)
echo "== Shared Flutter tests"
(cd "$ROOT/shared/flutter_ui" && flutter pub get)
(cd "$ROOT/shared/flutter_ui" && flutter test)

echo "== Build APK + AAB (explicit entrypoint)"
(cd "$APP_DIR" && flutter build apk --release -t lib/main_android.dart)
(cd "$APP_DIR" && flutter build appbundle --release -t lib/main_android.dart)

APK="$APP_DIR/build/app/outputs/flutter-apk/app-release.apk"
AAB="$APP_DIR/build/app/outputs/bundle/release/app-release.aab"
[ -f "$APK" ] || { echo "ERROR: APK not found: $APK" >&2; exit 1; }
[ -f "$AAB" ] || { echo "ERROR: AAB not found: $AAB" >&2; exit 1; }

mkdir -p "$RELEASE_DIR"
cp "$APK" "$RELEASE_DIR/VICTORIA-Android-v$VERSION.apk"
cp "$AAB" "$RELEASE_DIR/VICTORIA-Android-v$VERSION.aab"

echo "== Signature verification"
SIGNED="no"
AAB_SIGNATURES="no"
SIGNING_CONFIGURED="no"
if [ -f "$APP_DIR/android/key.properties" ]; then
  SIGNING_CONFIGURED="yes"
  if [ -z "$APKSIGNER" ] && [ -n "${ANDROID_HOME:-}" ]; then
    APKSIGNER="$(ls "$ANDROID_HOME"/build-tools/*/apksigner 2>/dev/null | sort | tail -n1 || true)"
  fi
  if [ -z "$APKSIGNER" ]; then
    echo "ERROR: release signing is configured but apksigner was not found; refusing an unverified release" >&2
    exit 1
  fi
  # Verify the exact packaged APK, not only the Flutter build output.
  "$APKSIGNER" verify --verbose "$RELEASE_DIR/VICTORIA-Android-v$VERSION.apk"
  SIGNED="yes"
else
  echo "WARNING: no key.properties; release signing was not configured or verified. These are validation artifacts, not distribution-ready release packages." >&2
fi

# AAB uses JAR signature entries. Inspect the packaged bundle itself and
# recognize all standard JAR signature algorithms without hiding unzip errors.
AAB_ENTRIES="$(mktemp)"
trap 'rm -f "$AAB_ENTRIES"' EXIT
unzip -Z1 "$RELEASE_DIR/VICTORIA-Android-v$VERSION.aab" > "$AAB_ENTRIES"
if grep -Eq '^META-INF/[^/]+\.(RSA|DSA|EC)$' "$AAB_ENTRIES"; then
  AAB_SIGNATURES="yes"
  echo "AAB signature entries present"
elif [ "$SIGNING_CONFIGURED" = "yes" ]; then
  echo "ERROR: release signing is configured but the AAB has no signature entries" >&2
  exit 1
else
  echo "WARNING: no AAB signature entries found; AAB signature was not verified" >&2
fi
rm -f "$AAB_ENTRIES"
trap - EXIT

ls -la "$RELEASE_DIR"
echo "DONE: VICTORIA-Android-v$VERSION.apk / .aab (APK_SIGNED=$SIGNED AAB_SIGNATURE_ENTRIES=$AAB_SIGNATURES)"
