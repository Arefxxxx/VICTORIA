#!/usr/bin/env bash
# VICTORIA Android release build (explicit entrypoint lib/main_android.dart).
# Builds BOTH the APK and the AAB; verifies signatures with apksigner when a
# release keystore is configured (ANDROID_KEYSTORE_PATH +
# key.properties). Unsigned builds are labelled as such and never claimed
# distributable.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
APP_DIR="$ROOT/android"
RELEASE_DIR="$ROOT/releases/android"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
APKSIGNER="${APKSIGNER:-$(command -v apksigner || true)}"

echo "== Flutter pub get / analyze / test"
(cd "$APP_DIR" && flutter pub get && flutter analyze --no-fatal-warnings && flutter test)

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
if [ -f "$APP_DIR/android/key.properties" ]; then
  if [ -z "$APKSIGNER" ] && [ -n "${ANDROID_HOME:-}" ]; then
    APKSIGNER="$(ls "$ANDROID_HOME"/build-tools/*/apksigner 2>/dev/null | sort | tail -n1 || true)"
  fi
  if [ -n "$APKSIGNER" ]; then
    "$APKSIGNER" verify --verbose "$APK"
    SIGNED="yes"
  else
    echo "WARNING: key.properties present but apksigner not found — cannot verify signature"
  fi
else
  echo "WARNING: no key.properties — release artifacts are UNSIGNED (debug-signed)" >&2
fi
# AAB signature lives in META-INF of the bundle; unzip lists it when signed.
if unzip -l "$AAB" | grep -q 'META-INF/.*\\.RSA\\|META-INF/.*\\.EC'; then
  echo "AAB signature entries present"
else
  echo "WARNING: no signature entries found in AAB"
fi
ls -la "$RELEASE_DIR"
echo "DONE: VICTORIA-Android-v$VERSION.apk / .aab (SIGNED=$SIGNED)"
