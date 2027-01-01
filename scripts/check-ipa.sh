#!/usr/bin/env bash
set -euo pipefail
ipa="${1:-dist/SealTrace-unsigned.ipa}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unzip -tq "$ipa"
ditto -x -k "$ipa" "$work"
app="$work/Payload/SealTrace.app"
plutil -lint "$app/Info.plist"
python3 - "$app" <<'PY'
import json, pathlib, plistlib, sys
app = pathlib.Path(sys.argv[1])
config = json.load(open("mygo.json"))
plugin = json.load(open("internal/nfc/mygo-plugin.json"))["mobile"]["ios"]
plist = plistlib.loads((app / "Info.plist").read_bytes())
assert plist["CFBundleIdentifier"] == config["identifier"]
assert plist["CFBundleShortVersionString"] == config["version"]
assert plist["CFBundleDisplayName"] == "签迹" and plist["CFBundleExecutable"] == "SealTrace"
assert plist["MinimumOSVersion"] == config["ios"]["minimumSystemVersion"]
assert plist["DTPlatformName"] == "iphoneos"
assert plist["NFCReaderUsageDescription"] and "A0000002471001" in plist["com.apple.developer.nfc.readersession.iso7816.select-identifiers"]
assert plugin["entitlements"] == plistlib.loads(pathlib.Path("internal/nfc/ios/SealTrace.entitlements").read_bytes())
assert (app / "THIRD-PARTY.txt").read_bytes() == pathlib.Path("resources/THIRD-PARTY.txt").read_bytes()
assert (app / "Assets.car").stat().st_size > 0
assert (app / "PrivacyInfo.xcprivacy").is_file()
assert not (app / "_CodeSignature").exists() and not (app / "embedded.mobileprovision").exists()
assert not (app / "nsh").exists()
print(plist["CFBundleDisplayName"], plist["CFBundleIdentifier"], plist["CFBundleShortVersionString"], plist["DTSDKName"])
PY
file "$app/SealTrace" | grep arm64
xcrun otool -L "$app/SealTrace" | grep -F 'CoreNFC.framework/CoreNFC'
if codesign -dv "$app" 2>"$work/signature.txt"; then exit 1; fi
grep -Fi 'not signed' "$work/signature.txt"
shasum -a 256 "$ipa"
