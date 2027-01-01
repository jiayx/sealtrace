#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')
mkdir -p dist
case "${1:-}" in
  android|android/arm64)
    export GRADLE_USER_HOME="$PWD/.build/gradle"
    mkdir -p "$GRADLE_USER_HOME/init.d"
    cp scripts/android.init.gradle "$GRADLE_USER_HOME/init.d/sealtrace.gradle"
    go tool mygo build -platform android/arm64
    cp "build/android/sealtrace-$version.apk" dist/SealTrace-arm64-intermediate.apk
    if [[ "$1" == android ]]; then
      go tool mygo build -platform android
      cp "build/android/sealtrace-$version.apk" dist/SealTrace-intermediate.apk
    fi
    ;;
  ios)
    go tool mygo build -platform ios
    cp "build/ios-arm64/sealtrace-$version.ipa" dist/SealTrace-unsigned.ipa
    ;;
  ios/simulator) go tool mygo build -platform ios/simulator ;;
  *) echo "Usage: $0 android|android/arm64|ios|ios/simulator" >&2; exit 2 ;;
esac
