#!/usr/bin/env bash
set -euo pipefail
device=$(xcrun simctl list devices available -j | python3 -c '
import json, sys
phones = [d["udid"] for os, devices in json.load(sys.stdin)["devices"].items()
          if ".iOS-" in os for d in devices if d["name"].startswith("iPhone")]
print(phones[-1])')
xcrun simctl boot "$device"
trap 'xcrun simctl shutdown "$device" || true' EXIT
xcodebuild -project ios/SealTrace.xcodeproj -target SealTrace -configuration Release \
  -sdk iphonesimulator ARCHS=arm64 SYMROOT="$PWD/.build/sim/Products" OBJROOT="$PWD/.build/sim/Intermediates" \
  CODE_SIGNING_ALLOWED=NO CODE_SIGNING_REQUIRED=NO build
xcrun simctl bootstatus "$device" -b
xcrun simctl install "$device" .build/sim/Products/Release-iphonesimulator/SealTrace.app
xcrun simctl launch "$device" io.github.jiayx.sealtrace
sleep 5
xcrun simctl io "$device" screenshot .build/iphone.png
xcrun simctl spawn "$device" launchctl list | grep 'io.github.jiayx.sealtrace' | grep -E '^[0-9]+'
