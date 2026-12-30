"""Check release ABIs, report compressed sizes and compare shared components."""
import argparse
import hashlib
from pathlib import Path
from zipfile import ZipFile


def inspect(path, abis):
    libs = ("libnsh.so", "libgojni.so")
    required = {f"lib/{abi}/{lib}" for abi in abis for lib in libs}
    size = path.stat().st_size
    with ZipFile(path) as apk:
        names = apk.namelist()
        actual = {n for n in names if n.endswith(".so")}
        if actual != required or len(names) != len(set(names)):
            raise SystemExit(f"{path}: duplicate or unexpected files: {actual ^ required}")
        if any(n.endswith((".js", ".map")) for n in names):
            raise SystemExit(f"{path}: release contains JS source or source maps")
        common = {
            "lib/arm64-v8a/libgojni.so", "lib/arm64-v8a/libnsh.so",
            "assets/nsh/bundle.nshc", "assets/nsh/app.json", "assets/nsh/capabilities.json",
            "assets/nsh/THIRD-PARTY.txt",
        }
        hashes = {name: hashlib.sha256(apk.read(name)).digest() for name in common}
        if any(apk.getinfo(n).file_size == 0 for n in common | required):
            raise SystemExit(f"{path}: empty library or asset")
        print(f"{path.name}: {size / 2**20:.2f} MiB")
        for lib in (*libs, "bundle.nshc"):
            packed = sum(f.compress_size for f in apk.infolist() if f.filename.endswith("/" + lib))
            print(f"  {lib}: {packed / 2**20:.3f} MiB ({packed / size:.2%})")
        return hashes


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--unsigned", action="store_true")
    args = parser.parse_args()
    suffix = "-unsigned.apk" if args.unsigned else ".apk"
    full = inspect(args.directory / f"SealTrace{suffix}", ["arm64-v8a", "armeabi-v7a", "x86_64"])
    small = inspect(args.directory / f"SealTrace-arm64{suffix}", ["arm64-v8a"])
    if small != full:
        raise SystemExit("Different ARM64 libraries or NSH resources between builds")
