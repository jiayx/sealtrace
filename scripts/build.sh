#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
source scripts/tools.sh

setup_nsh
case "${1:-test}" in
  test)
    go mod verify
    go vet ./...
    go test -race ./...
    nsh check ui
    nsh test ui --release
    exit 0 ;;
  preview) exec nsh run ui ;;
  android|ios) ;;
  *) echo "Usage: $0 {test|preview|android|ios}" >&2; exit 2 ;;
esac

mkdir -p dist .build/assets
nsh check ui
nsh build ui --release --out .build/assets/nsh
# The native hosts load only bytecode and the capability manifest.
mv .build/assets/nsh/bundle.js .build/assets/nsh/bundle.js.map .build/
test -s .build/assets/nsh/bundle.nshc
cp docs/THIRD-PARTY.txt .build/assets/nsh/
go build -trimpath -o .build/bin/ golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind

if [[ "$1" == android ]]; then
  setup_android
  gomobile bind -target=android/arm64,android/amd64,android/arm -androidapi=26 \
    -javapkg io.github.jiayx -trimpath -ldflags="-s -w" -o .build/core.aar ./core
  android/gradlew -p android --no-daemon :app:assembleRelease
  apks=android/app/build/outputs/apk
  cp "$apks/universal/release/app-universal-release-unsigned.apk" dist/SealTrace-unsigned.apk
  cp "$apks/arm64/release/app-arm64-release-unsigned.apk" dist/SealTrace-arm64-unsigned.apk
  if [[ -f "${SEALTRACE_KEYS:-$HOME/.local/share/sealtrace-signing}/sealtrace.p12" ]]; then
    bash scripts/sign-android.sh
  fi
else
  setup_ios
  gomobile bind -target=ios/arm64,iossimulator/arm64 -iosversion=15.0 -trimpath \
    -ldflags="-s -w -X=runtime.godebugDefault=asyncpreemptoff=1" -o .build/SealCore.xcframework ./core
  xcodegen generate --spec ios/project.yml
  bash scripts/ipa.sh
fi
