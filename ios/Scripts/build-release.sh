#!/usr/bin/env bash
# VICTORIA iOS release build (explicit entrypoint lib/main_ios.dart).
#
# Signed archive + IPA export requires:
#   TEAM_ID                              Apple team id
#   IOS_DISTRIBUTION_CERT_P12_BASE64     base64 .p12 (distribution cert + key)
#   IOS_DISTRIBUTION_CERT_PASSWORD       .p12 password
#   IOS_PROVISIONING_PROFILE_BASE64      base64 .mobileprovision
# Without them the script runs a VALIDATION build only and reports
# IPA=signed:no — an unsigned IPA is never presented as distributable.
set -euo pipefail
# Report only the failing source line; never print arguments or secrets.
trap 'echo "::error::Release build failed at script line $LINENO"' ERR

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
IOS_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
ROOT="$(cd "$IOS_DIR/.." && pwd)"
APP_DIR="$IOS_DIR"
RELEASE_DIR="$ROOT/releases/ios"
VERSION="$(tr -d '[:space:]' < "$ROOT/VERSION")"
KEYCHAIN="$HOME/victoria-ci.keychain-db"
KEYCHAIN_PW="victoria-ci-$$"

echo "== Flutter pub get / analyze"
(cd "$APP_DIR" && flutter pub get)
(cd "$APP_DIR" && flutter analyze --no-fatal-warnings)
echo "== Shared Flutter tests"
(cd "$ROOT/shared/flutter_ui" && flutter pub get)
(cd "$ROOT/shared/flutter_ui" && flutter test)

echo "== Swift native core tests"
(cd "$IOS_DIR/App/NativeModule" && swift test)

create_export_options() {
  local out="$1"
  sed "s/TEAMID0000/${TEAM_ID:-TEAMID0000}/g" "$IOS_DIR/App/ExportOptions.plist" > "$out"
}

# Partial signing configuration is an error, not a reason to silently fall
# back to an unsigned validation build.
if { [ -n "${TEAM_ID:-}" ] || [ -n "${IOS_DISTRIBUTION_CERT_P12_BASE64:-}" ] || [ -n "${IOS_PROVISIONING_PROFILE_BASE64:-}" ]; } && \
   { [ -z "${TEAM_ID:-}" ] || [ -z "${IOS_DISTRIBUTION_CERT_P12_BASE64:-}" ] || [ -z "${IOS_PROVISIONING_PROFILE_BASE64:-}" ]; }; then
  echo "ERROR: incomplete iOS signing configuration; refusing an unsigned fallback" >&2
  exit 1
fi

if [ -n "${TEAM_ID:-}" ] && [ -n "${IOS_DISTRIBUTION_CERT_P12_BASE64:-}" ] && [ -n "${IOS_PROVISIONING_PROFILE_BASE64:-}" ]; then
  echo "== Preparing signing assets (temp keychain, cleaned up afterwards)"
  cleanup() {
    security delete-keychain "$KEYCHAIN" 2>/dev/null || true
    rm -f "$IOS_DIR/ios/Runner/embedded.mobileprovision" 2>/dev/null || true
  }
  trap cleanup EXIT
  echo "$IOS_DISTRIBUTION_CERT_P12_BASE64" | base64 -d > /tmp/victoria-dist.p12
  echo "$IOS_PROVISIONING_PROFILE_BASE64" | base64 -d > /tmp/victoria-profile.mobileprovision
  security create-keychain -p "$KEYCHAIN_PW" "$KEYCHAIN"
  security default-keychain -s "$KEYCHAIN"
  security unlock-keychain -p "$KEYCHAIN_PW" "$KEYCHAIN"
  security import /tmp/victoria-dist.p12 -k "$KEYCHAIN" -P "${IOS_DISTRIBUTION_CERT_PASSWORD:-}" -T /usr/bin/codesign
  security set-key-partition-list -S apple-tool:,apple: -s -k "$KEYCHAIN_PW" "$KEYCHAIN" >/dev/null
  mkdir -p "$APP_DIR/ios/Runner"
  cp /tmp/victoria-profile.mobileprovision "$APP_DIR/ios/Runner/embedded.mobileprovision"
  rm -f /tmp/victoria-dist.p12 /tmp/victoria-profile.mobileprovision

  echo "== Signed archive + IPA export (explicit entrypoint)"
  mkdir -p "$RELEASE_DIR"
  create_export_options /tmp/ExportOptions.plist
  security find-identity -v -p codesigning | grep -i "distribution" || \
    { echo "ERROR: no distribution identity in keychain" >&2; exit 1; }
  # Archive with xcodebuild, then export the signed IPA with our options plist.
  (cd "$APP_DIR" && xcodebuild \
      -workspace ios/Runner.xcworkspace -scheme Runner \
      -configuration Release -archivePath /tmp/VICTORIA.xcarchive \
      archive DEVELOPMENT_TEAM="$TEAM_ID" CODE_SIGN_STYLE=Manual \
      CODE_SIGN_IDENTITY="Apple Distribution" \
      PROVISIONING_PROFILE_SPECIFIER="")
  xcodebuild -exportArchive -archivePath /tmp/VICTORIA.xcarchive \
    -exportPath "$RELEASE_DIR" -exportOptionsPlist /tmp/ExportOptions.plist
  IPA="$RELEASE_DIR/Runner.ipa"
  [ -f "$IPA" ] || { echo "ERROR: IPA export failed" >&2; exit 1; }
  mv "$IPA" "$RELEASE_DIR/VICTORIA-iOS-v$VERSION.ipa"
  echo "== Verifying IPA signature + provisioning"
  TMP_IPA="$(mktemp -d)"; unzip -q "$RELEASE_DIR/VICTORIA-iOS-v$VERSION.ipa" -d "$TMP_IPA"
  APP_BUNDLE="$(find "$TMP_IPA/Payload" -maxdepth 1 -name '*.app')"
  codesign --verify --deep --strict "$APP_BUNDLE"
  security cms -D -i "$APP_BUNDLE/embedded.mobileprovision" >/dev/null
  echo "DONE: VICTORIA-iOS-v$VERSION.ipa (SIGNED=yes)"
else
  echo "== Missing signing env (TEAM_ID / IOS_DISTRIBUTION_CERT_P12_BASE64 / IOS_PROVISIONING_PROFILE_BASE64): validation build only"
  (cd "$APP_DIR" && flutter build ios --release -t lib/main_ios.dart --no-codesign)
  VALIDATION_APP="$(find "$APP_DIR/build" -type d -name 'Runner.app' -print -quit 2>/dev/null || true)"
  if [ -z "$VALIDATION_APP" ]; then
    echo "ERROR: validation build did not produce a Runner.app bundle" >&2
    exit 1
  fi
  echo "VALIDATION=passed APP=$VALIDATION_APP IPA=signed:no (not distributable)"
fi
