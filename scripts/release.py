"""Create release notes and a checksum file from the exact downloaded artifacts."""
import hashlib
import json
import os
from pathlib import Path
import re
from zipfile import ZipFile

config = json.loads(Path("mygo.json").read_text())
tag = os.environ["GITHUB_REF_NAME"]
assert re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag) and tag == "v" + config["version"]
base = f"https://github.com/{os.environ['GITHUB_REPOSITORY']}"
run = os.environ["GITHUB_RUN_ID"]
dist = Path("dist")
packages = {
    "SealTrace-arm64.apk": ("Android · ARM64", "已签名，适合大多数新款安卓手机"),
    "SealTrace.apk": ("Android · 通用", "已签名，支持 ARM64、32 位 ARM 和 x86_64"),
    "SealTrace-unsigned.ipa": ("iPhone", "未签名，需自行签名才能安装"),
}
rows, hashes = [], []
for file, (device, hint) in packages.items():
    path = dist / file
    with ZipFile(path) as bundle:
        assert bundle.testzip() is None
        assert ("AndroidManifest.xml" if file.endswith(".apk") else "Payload/SealTrace.app/Info.plist") in bundle.namelist()
    size = path.stat().st_size / 2**20
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    hashes.append(f"{digest}  {file}\n")
    rows.append(f"| {device} | [{file}]({base}/releases/download/{tag}/{file}) | {size:.2f} MiB | {hint} |")
(dist / "SHA256SUMS").write_text("".join(hashes))
changes = Path("docs/releases") / f"{tag}.md"
intro = changes.read_text().strip() if changes.exists() else "签迹通过 NFC 读取中国内地电子护照中的签名文件，并在本机核对签发证书的吊销状态。"
notes = f"""{intro}

### 下载安装

| 设备 | 文件 | 大小 | 说明 |
| --- | --- | ---: | --- |
{chr(10).join(rows)}

需要 Android 8.0 或 iOS {config["ios"]["minimumSystemVersion"]} 及以上。iPhone 真机需要启用 NFC Tag Reading 的 App ID、匹配的签名证书和描述文件，并保留 [TAG 权限]({base}/blob/{tag}/internal/nfc/ios/SealTrace.entitlements) 与 ISO 7816 标识。

### 使用范围

填写护照号码、出生日期和有效期，两个日期均为 `YYMMDD`。点「开始 NFC 扫描」，将手机感应区贴近护照，保持不动直到读取完成。仅查看公开清单可直接点首页的「查看吊销清单」。

**查询对象是护照签发证书（DSC）。** 多本护照可能共用同一张证书。未列入吊销清单不能证明某本护照有效、未挂失或可用于出入境。参见 [验证方法]({base}/blob/{tag}/docs/verification.md)。自动化测试未覆盖实体护照的 NFC 读取。

### 构建与校验

- [GitHub Actions]({base}/actions/runs/{run}) 已完成 Go 测试、两个平台的打包、Android 覆盖升级与清单查询，以及 iPhone 模拟器启动检查。
- [SHA256SUMS]({base}/releases/download/{tag}/SHA256SUMS) 列出三个文件的 SHA-256 校验值。
- Android 发布证书的 SHA-256 指纹为 `A3:85:77:A9:16:11:BC:59:CD:37:B5:71:D5:64:7B:A9:FB:A4:25:13:B5:69:40:D3:61:17:64:D7:44:82:C3:74`。
"""
Path("release.md").write_text(notes)
