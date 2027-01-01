#!/usr/bin/env bash
set -euo pipefail
mkdir -p .build
./scripts/build.sh ios/simulator
device=$(xcrun simctl list devices available -j | python3 -c '
import json, sys
phones = [(tuple(int(v) for v in os.split(".iOS-")[-1].split("-")), d["name"]=="iPhone 16e", d["udid"])
          for os,devices in json.load(sys.stdin)["devices"].items() if ".iOS-" in os
          for d in devices if d["name"].startswith("iPhone") and d["state"]=="Shutdown"]
print(max(phones)[-1])')
xcrun simctl boot "$device"
trap 'xcrun simctl shutdown "$device" || true' EXIT
xcrun simctl bootstatus "$device" -b
xcrun simctl install "$device" build/ios-simulator/SealTrace.app
xcrun simctl launch "$device" io.github.jiayx.sealtrace
swiftc scripts/check-screen.swift -o .build/check-screen
for attempt in {1..12}; do
  sleep 3
  xcrun simctl io "$device" screenshot .build/iphone.png
  if .build/check-screen .build/iphone.png; then
    xcrun simctl spawn "$device" launchctl list | grep 'io.github.jiayx.sealtrace' | grep -E '^[0-9]+'
    exit 0
  fi
done
echo "The MyGo passport form did not appear" >&2
exit 1
