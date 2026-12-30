#!/usr/bin/env bash
set -euo pipefail
# An unsigned device build. The project retains NFC entitlements for signing
# later with a provisioning profile issued for a matching NFC-enabled App ID.
xcodebuild -project ios/SealTrace.xcodeproj -target SealTrace -configuration Release \
  -sdk iphoneos ARCHS=arm64 SYMROOT="$PWD/.build/ios/Build/Products" OBJROOT="$PWD/.build/ios/Build/Intermediates.noindex" \
  CURRENT_PROJECT_VERSION="${BUILD_NUMBER:-1}" CODE_SIGNING_ALLOWED=NO CODE_SIGNING_REQUIRED=NO build
app="$PWD/.build/ios/Build/Products/Release-iphoneos/SealTrace.app"
test -x "$app/SealTrace"
test -s "$app/nsh/bundle.nshc"
plutil -extract com\\.apple\\.developer\\.nfc\\.readersession\\.iso7816\\.select-identifiers.0 raw "$app/Info.plist" | grep -x A0000002471001
staging=$(mktemp -d "$PWD/.build/package.XXXXXX")
trap 'rm -rf "$staging"' EXIT
mkdir -p "$staging/Payload" dist
ditto "$app" "$staging/Payload/SealTrace.app"
ditto -c -k --keepParent --norsrc "$staging/Payload" "$PWD/dist/SealTrace-unsigned.ipa"
unzip -tq dist/SealTrace-unsigned.ipa
