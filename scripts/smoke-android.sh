#!/usr/bin/env bash
set -euo pipefail
app=io.github.jiayx.sealtrace
# Only contact the fresh CI emulator. Never change an attached phone.
[[ "$(adb -e shell getprop ro.kernel.qemu | tr -d '\r')" == 1 ]]
adb -e shell wm size 1080x2400
adb -e shell wm density 400
if [[ -f previous.apk ]]; then
  adb -e install previous.apk
fi
adb -e install -r SealTrace.apk
adb -e shell am start -W -n "$app/.MainActivity"
sleep 4
if ! adb -e shell pidof "$app"; then
  adb -e logcat -d -b crash
  exit 1
fi
# Find MyGo accessibility labels instead of relying on screen coordinates.
python3 - <<'PY'
import re
import subprocess
import time
import xml.etree.ElementTree as ET

def adb(*args):
    return subprocess.check_output(["adb", "-e", *args], timeout=20)

def labels(tree):
    for node in tree.iter("node"):
        yield node.get("text", "") + node.get("content-desc", ""), node

def screen(wanted, previous=None):
    entries = []
    for _ in range(12):
        # A cold emulator can be between windows while accessibility attaches.
        # Use only a fresh dump and never mistake a previous screen for this one.
        try:
            path = f"/sdcard/sealtrace-{time.monotonic_ns()}.xml"
            adb("shell", "uiautomator", "dump", path)
            tree = ET.fromstring(adb("exec-out", "cat", path))
        except (subprocess.SubprocessError, ET.ParseError) as error:
            print("Retrying screen check", error)
            time.sleep(1)
            continue
        entries = list(labels(tree))
        if all(any(token in label for label, _ in entries) for token in wanted) and not any(label == previous for label, _ in entries):
            return entries
        time.sleep(1)
    raise AssertionError((wanted, [label for label, _ in entries]))

def tap(entries, name):
    item = next(n for label, n in entries if name in label)
    x1,y1,x2,y2 = map(int,re.findall(r"\d+",item.get("bounds")))
    adb("shell","input","tap",str((x1+x2)//2),str((y1+y2)//2))

home = screen(["NFC", "查看吊销清单"])
tap(home, "查看吊销清单")
sources = screen(["CHN_CHN.crl", "CHN.crl"])
print([s for s,_ in sources if any(k in s for k in ("清单可用","暂无可用清单","验签通过","验签失败","下载失败"))])
# The timestamp changes only after a new query has completed.
before = next(s for s, _ in sources if "查询于" in s)
time.sleep(1)
adb("shell", "input", "swipe", "540", "510", "540", "1920", "600")
updated = screen(["查询于", "CHN_CHN.crl", "CHN.crl"], previous=before)
print("Pull to refresh", before, next(s for s, _ in updated if "查询于" in s))
adb("shell","input","keyevent","KEYCODE_BACK")
screen(["NFC","查看吊销清单"])
PY
