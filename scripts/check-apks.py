"""Validate MyGo libraries, permissions, package identity and ABI coverage."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import xml.etree.ElementTree as ET
from zipfile import ZIP_DEFLATED, ZipFile

config = json.loads(Path("mygo.json").read_text())
sdk = Path(os.environ["ANDROID_HOME"])
tools = sdk / "build-tools/36.0.0"
analyzer = sdk / "cmdline-tools/latest/bin/apkanalyzer"
android = "{http://schemas.android.com/apk/res/android}"
package = config["identifier"]
version = config["version"]
major, minor, patch = map(int, version.split("."))
code = major * 10000 + minor * 100 + patch
allowed = {
    "android.permission.INTERNET",
    "android.permission.ACCESS_NETWORK_STATE",
    "android.permission.NFC",
    package + ".DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION",
}


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def check_manifest(path):
    # aapt2 dump badging omits activity-alias launchers and can omit
    # application-label for literal labels. Inspect the packaged XML instead.
    tree = ET.fromstring(subprocess.check_output([analyzer, "manifest", "print", path]))
    require(tree.get("package") == package and tree.get(android + "versionCode") == str(code)
            and tree.get(android + "versionName") == version, "Incorrect package ID or version")
    app = tree.find("application")
    require(app is not None and app.get(android + "label") == "签迹", "Incorrect app label")
    require(app.get(android + "debuggable", "false") == "false", "Debug application")
    for flag in ("allowBackup", "usesCleartextTraffic"):
        require(app.get(android + flag) == "false", f"{flag} must be off")
    target = "dev.mygo.MyGoActivity"
    require(any(a.get(android + "name") == target for a in app.findall("activity")), "Missing MyGo activity")
    launchers = []
    for entry in list(app.findall("activity")) + list(app.findall("activity-alias")):
        for intent in entry.findall("intent-filter"):
            actions = {a.get(android + "name") for a in intent.findall("action")}
            categories = {c.get(android + "name") for c in intent.findall("category")}
            if "android.intent.action.MAIN" in actions and "android.intent.category.LAUNCHER" in categories:
                launchers.append(entry)
    require(len(launchers) == 1 and launchers[0].tag == "activity-alias"
            and launchers[0].get(android + "name") == package + ".MainActivity"
            and launchers[0].get(android + "targetActivity") == target
            and launchers[0].get(android + "exported") == "true", "Incorrect launcher alias or target")
    require(any(f.get(android + "name") == "android.hardware.nfc" and f.get(android + "required") == "false"
                for f in tree.findall("uses-feature")), "Missing optional NFC declaration")
    perms = {e.get(android + "name") for e in tree if e.tag.startswith("uses-permission")}
    require(perms <= allowed and {"android.permission.NFC", "android.permission.INTERNET"} <= perms,
            f"Unexpected permissions: {perms}")
    return perms


def inspect(path, abis):
    required = {f"lib/{abi}/libmygoapp.so" for abi in abis}
    notice = "assets/resources/THIRD-PARTY.txt"
    with ZipFile(path) as apk:
        names = apk.namelist()
        actual = {name for name in names if name.endswith(".so")}
        require(len(set(names)) == len(names) and required == actual,
                f"{path}: duplicate entries or unexpected libraries: {actual ^ required}")
        require(all(not n.endswith((".js", ".map", ".nshc", ".p12", ".jks", ".keystore")) for n in names),
                f"{path}: unexpected source, bundle or key")
        require(apk.read(notice) == Path("resources/THIRD-PARTY.txt").read_bytes(), "Missing notices")
        for name in required:
            file = apk.getinfo(name)
            require(file.file_size > 0 and file.compress_type == ZIP_DEFLATED, f"{name}: empty or uncompressed")
        digest = hashlib.sha256(apk.read("lib/arm64-v8a/libmygoapp.so")).hexdigest()
    perms = check_manifest(path)
    subprocess.run([tools / "zipalign", "-c", "-P", "16", "4", path], check=True)
    print(f"{path.name}: {path.stat().st_size / 2**20:.2f} MiB, {version} ({code}), {sorted(abis)}")
    print("Permissions:", ", ".join(sorted(perms)))
    return digest


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--intermediate", action="store_true")
    parser.add_argument("--arm64-only", action="store_true")
    args = parser.parse_args()
    suffix = "-intermediate.apk" if args.intermediate else ".apk"
    small = inspect(args.directory / f"SealTrace-arm64{suffix}", ["arm64-v8a"])
    if not args.arm64_only:
        full = inspect(args.directory / f"SealTrace{suffix}", ["arm64-v8a", "armeabi-v7a", "x86_64"])
        require(small == full, "Different ARM64 libraries between builds")
