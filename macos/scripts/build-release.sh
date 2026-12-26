#!/usr/bin/env bash
# VICTORIA macOS release build (explicit entrypoint, Developer ID signing,
# hardened runtime, notarization, DMG + PKG).
#
# Required environment for a signed+notarized release:
#   MACOS_DEVELOPER_ID_APPLICATION   e.g. "Developer ID Application: VICTORIA (TEAMID1234)"
#   MACOS_DEVELOPER_ID_INSTALLER     e.g. "Developer ID Installer: VICTORIA (TEAMID1234)"
#   APPLE_ID, APPLE_APP_SPECIFIC_PASSWORD, APPLE_TEAM_ID  (notarytool auth)
# Without them the script still builds an ad-hoc-signed app for local
# verification and clearly reports SIGNED=no.
set -euo pipefail
# Report only the failing source line; never print arguments or secrets.
trap 'echo "::error::Release build failed at script line $LINENO"' ERR

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
APP_DIR="$ROOT/macos/src/flutter_app"
RELEASE_DIR="$ROOT/releases/macos"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
APP_NAME="victoria_macos"
APP_PATH="$APP_DIR/build/macos/Build/Products/Release/$APP_NAME.app"
DMG="$RELEASE_DIR/VICTORIA-macOS-v$VERSION.dmg"
PKG="$RELEASE_DIR/VICTORIA-macOS-v$VERSION.pkg"
SIGNED="no"

echo "== Flutter pub get / analyze"
(cd "$APP_DIR" && flutter pub get)
(cd "$APP_DIR" && flutter analyze --no-fatal-warnings)
echo "== Shared Flutter tests"
(cd "$ROOT/shared/flutter_ui" && flutter pub get)
(cd "$ROOT/shared/flutter_ui" && flutter test)

echo "== Swift native core tests"
(cd "$ROOT/macos/src/native_swift" && swift test)

echo "== Build macOS app (explicit entrypoint)"
(cd "$APP_DIR" && flutter build macos --release -t lib/main_macos.dart)

[ -d "$APP_PATH" ] || { echo "ERROR: built app not found at $APP_PATH" >&2; exit 1; }

# --- code signing -----------------------------------------------------------
if [ -n "${MACOS_DEVELOPER_ID_APPLICATION:-}" ]; then
  echo "== Signing (Developer ID, hardened runtime)"
  codesign --force --deep --options runtime --timestamp \
    --sign "$MACOS_DEVELOPER_ID_APPLICATION" "$APP_PATH"
  SIGNED="yes"
else
  echo "== No Developer ID identity: ad-hoc signing for local verification only"
  codesign --force --deep --sign - "$APP_PATH"
fi
codesign --verify --deep --strict --verbose=2 "$APP_PATH"

# --- notarization -----------------------------------------------------------
if [ "$SIGNED" = "yes" ]; then
  if [ -z "${APPLE_ID:-}" ] || [ -z "${APPLE_APP_SPECIFIC_PASSWORD:-}" ] || [ -z "${APPLE_TEAM_ID:-}" ]; then
    echo "ERROR: APPLE_ID / APPLE_APP_SPECIFIC_PASSWORD / APPLE_TEAM_ID required for notarization" >&2
    exit 1
  fi
  echo "== Notarizing app"
  ditto -c -k --keepParent "$APP_PATH" "$RELEASE_DIR/notarize.zip"
  xcrun notarytool submit "$RELEASE_DIR/notarize.zip" \
    --apple-id "$APPLE_ID" --password "$APPLE_APP_SPECIFIC_PASSWORD" \
    --team-id "$APPLE_TEAM_ID" --wait
  xcrun stapler staple "$APP_PATH"
  rm -f "$RELEASE_DIR/notarize.zip"
else
  echo "NOTARIZED=no (no Developer ID signing identity configured)"
fi

mkdir -p "$RELEASE_DIR"

# --- DMG --------------------------------------------------------------------
echo "== Building DMG"
TMP_DMG="$(mktemp -d)"
cp -R "$APP_PATH" "$TMP_DMG/"
ln -s /Applications "$TMP_DMG/Applications"
hdiutil create -volname "VICTORIA" -srcfolder "$TMP_DMG" -ov -format UDZO "$DMG" >/dev/null
rm -rf "$TMP_DMG"
if [ "$SIGNED" = "yes" ]; then
  codesign --force --sign "$MACOS_DEVELOPER_ID_APPLICATION" "$DMG"
fi

# --- PKG --------------------------------------------------------------------
echo "== Building PKG"
if [ "$SIGNED" = "yes" ] && [ -n "${MACOS_DEVELOPER_ID_INSTALLER:-}" ]; then
  pkgbuild --root "$APP_PATH" --identifier "com.victoria.macos" \
    --version "$VERSION" --sign "$MACOS_DEVELOPER_ID_INSTALLER" "$PKG"
else
  pkgbuild --root "$APP_PATH" --identifier "com.victoria.macos" \
    --version "$VERSION" "$PKG"
  echo "PKG SIGNED=no"
fi
ls -la "$RELEASE_DIR"
echo "DONE: $DMG / $PKG (SIGNED=$SIGNED)"
