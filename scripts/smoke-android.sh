#!/usr/bin/env bash
set -euo pipefail
app=io.github.jiayx.sealtrace
# Keep the menu item and both list rows visible on the CI emulator.
adb shell wm size 1080x2400
adb shell wm density 400
adb install -r SealTrace.apk
adb shell am start -W -n "$app/.MainActivity"
sleep 4
if ! adb shell pidof "$app"; then
  adb logcat -d -b crash
  exit 1
fi
adb shell uiautomator dump /sdcard/home.xml
adb exec-out cat /sdcard/home.xml > .build-home.xml
python3 - <<'PY'
import re, subprocess, xml.etree.ElementTree as ET
nodes = list(ET.parse('.build-home.xml').iter('node'))
def title(node):
    return node.get('text', '') + node.get('content-desc', '')
assert any('NFC' in title(n) for n in nodes), [title(n) for n in nodes]
item = next(n for n in nodes if '查看吊销清单' in title(n))
x1,y1,x2,y2 = map(int,re.findall(r'\d+',item.get('bounds')))
subprocess.run(['adb','shell','input','tap',str((x1+x2)//2),str((y1+y2)//2)],check=True)
PY
# Exercise the real Go binding. A network outage may change the verdict,
# but both list rows must be present and no passport is needed.
for attempt in {1..10}; do
  sleep 2
  adb shell uiautomator dump /sdcard/result.xml
  adb exec-out cat /sdcard/result.xml > .build-result.xml
  if grep -q 'CHN_CHN.crl' .build-result.xml && grep -q 'CHN.crl' .build-result.xml; then
    grep -oE '清单可用|暂无可用清单|验签通过|验签失败|下载失败' .build-result.xml || true
    exit 0
  fi
done
adb logcat -d -b crash
exit 1
