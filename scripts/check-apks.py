"""Validate MyGo libraries, permissions, package identity and ABI coverage."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
from zipfile import ZIP_DEFLATED, ZipFile

config = json.loads(Path("mygo.json").read_text())
tools = Path(os.environ["ANDROID_HOME"]) / "build-tools/36.0.0"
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
    badging = subprocess.check_output([tools / "aapt2", "dump", "badging", path], text=True)
    require(f"package: name='{package}' versionCode='{code}' versionName='{version}'" in badging,
            "Incorrect package ID or version")
    require("application-label:'签迹'" in badging and f"launchable-activity: name='{package}.MainActivity'" in badging,
            "Incorrect launcher or app label")
    require("application-debuggable" not in badging, "Debug application")
    perms = set(re.findall(r"^uses-permission(?:-\S+)?: name='([^']+)'", badging, re.M))
    require(not (perms - allowed) and {"android.permission.NFC", "android.permission.INTERNET"} <= perms,
            f"Unexpected permissions: {perms}")
    manifest = subprocess.check_output([tools / "aapt2", "dump", "xmltree", "--file", "AndroidManifest.xml", path], text=True)
    for flag in ("allowBackup", "usesCleartextTraffic"):
        require(re.search(rf"android:{flag}[^\n]*=(?:\(type 0x12\))?(?:0x0\b|false)", manifest), f"{flag} must be off")
    require("android.hardware.nfc" in manifest and "dev.mygo.MyGoActivity" in manifest, "Missing MyGo or NFC")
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
