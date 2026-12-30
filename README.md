# 签迹 · SealTrace

[![Mobile](https://github.com/jiayx/sealtrace/actions/workflows/mobile.yml/badge.svg)](https://github.com/jiayx/sealtrace/actions/workflows/mobile.yml)
[下载应用](https://github.com/jiayx/sealtrace/releases/latest) · [构建记录](https://github.com/jiayx/sealtrace/actions/workflows/mobile.yml) · [验证方法](docs/verification.md)

用手机 NFC 读取中国内地电子护照的签名文件，在本机核对签发证书（Document Signer Certificate，DSC）是否出现在 ICAO 发布的证书吊销清单中。界面和交互用 [Native Shell（nsh）](https://github.com/longbridge/nsh) 编写。

**查询对象是签发证书。** 多本护照可能共用同一张证书。本工具无法查询个人护照是否挂失、注销、被限制出境或仍可用于旅行。请向签发机关确认这些事项。签迹是独立工具，与 ICAO 及签发机关没有隶属关系。

<p align="center"><img src="docs/preview.png" width="320" alt="签迹的护照信息输入与 NFC 扫描界面"></p>

## 使用

1. 准备本人或经持有人同意的中国内地电子护照，确认封面有芯片标志。手机应支持 NFC 并能联网。
2. 填写 9 位护照号码、出生日期和有效期。日期均为 6 位年月日，例如 1990 年 5 月 8 日填 `900508`。
3. 点击「开始 NFC 扫描」。将 iPhone 顶部或 Android 手机的 NFC 感应区贴近封面、资料页或封底。感应后保持不动，收到读取完成提示即可移开。
4. 查看结果、证书序列号和清单时间。网络暂时不可用时可重新查询，无需再次读卡。点击「完成并清除」结束。

首页的「查看吊销清单」可在没有护照时单独检查两个公开来源及其签名。

| 结果 | 含义 |
| --- | --- |
| 签发证书已吊销 | 已验证的签发证书序列号出现在适用的有效清单中。请联系签发机关了解影响。 |
| 未列入吊销清单 | 本次采用的已签名清单中未找到该证书。结论限于清单发布时的记录。 |
| 无法判断 | 未取得可用清单、来源冲突、证书已过期或证据不足。读卡和验签失败也不会给出未列入的结论。 |

## 安装

- **Android 8.0 及以上**。64 位 ARM 手机优先下载 [SealTrace-arm64.apk](https://github.com/jiayx/sealtrace/releases/latest/download/SealTrace-arm64.apk)（约 27 MiB）。32 位 ARM、x86_64 设备或不确定架构时下载 [SealTrace.apk](https://github.com/jiayx/sealtrace/releases/latest/download/SealTrace.apk)（约 80 MiB）。两种包功能相同，通用版额外包含两套架构的原生库。正式构建使用固定项目密钥签名，支持覆盖升级。发布证书 SHA-256 指纹为 `A3:85:77:A9:16:11:BC:59:CD:37:B5:71:D5:64:7B:A9:FB:A4:25:13:B5:69:40:D3:61:17:64:D7:44:82:C3:74`。
- **iPhone，iOS 15 及以上**。`SealTrace-unsigned.ipa` 是未签名的 arm64 设备包，不能直接安装。需要使用具备 Near Field Communication Tag Reading 能力的 App ID、签名证书和匹配的描述文件签名。重签时保留 [TAG 权限](ios/SealTrace.entitlements) 和 [ISO 7816 应用标识](ios/Info.plist)。也可按下方步骤用 Xcode 运行到已注册的 iPhone。
- 模拟器可用于检查界面和清单查询。实体护照的感应距离、芯片兼容性及读卡成功率需要用真机验证。

## 隐私与数据源

读卡使用系统 NFC 接口。连接信息只在内存中参与 PACE 或 BAC。签迹不读取姓名、照片、指纹数据组，也不建立查询历史。成功读取后清空表单，取消或失败时可返回修改，切到后台时清除本次查询。请勿在反馈或日志中附上护照信息。

只有在读卡成功、手动查看或刷新清单时，应用才会下载以下两个文件。HTTPS 请求不含护照号码、日期、芯片文件或证书序列号。网络服务仍可看到常规网络信息，例如来源 IP。

- [ICAO PKD · CHN_CHN.crl](https://pkddownload1.icao.int/CRLs/CHN_CHN.crl)
- [ICAO PKD · CHN.crl](https://pkddownload2.icao.int/CRLs/CHN.crl)

两个来源可能发布相同的清单。应用核对签名、签发机构和更新时间，使用有效的较新版本，不把镜像条目相加。详见 [签名验证、边界与测试清单](docs/verification.md) 和 [ICAO 电子护照基础知识](https://www.icao.int/icao-pkd/epassport-basics)。

## 开发与打包

| 目录 | 职责 |
| --- | --- |
| [ui](ui) | nsh TSX 原生界面、Canvas 插图、表单、读卡流程、结果与来源展示。仅授予四个本机宿主调用权限。 |
| [ios](ios) | Swift、Core NFC、`NshAppView`。 |
| [android](android) | Java、IsoDep、`NshView`。 |
| [core](core) | Go、[gmrtd](https://github.com/gmrtd/gmrtd) 和标准库。双端共用的安全读卡、签名和 CRL 验证逻辑。 |
| [scripts](scripts) | 固定版本并校验 SHA-256 的 nsh CLI、移动端 SDK、XcodeGen，以及编译和验包脚本。 |

使用 Go 1.27.5、pnpm 12.3.4、OpenSSL、curl、unzip 和 shasum。在 macOS 或 x86-64 Linux 上运行以下命令。首次构建需要联网获取开发工具。

```sh
pnpm install --frozen-lockfile
pnpm test
pnpm test:live
pnpm preview
```

`pnpm test` 使用测试快照和临时签名数据，不依赖 ICAO 在线服务。`pnpm test:live` 会实际访问两份清单。桌面预览展示 nsh 界面，读卡和清单下载由移动端宿主提供。

### Android

安装 JDK 17、Android SDK 36、Build Tools 36.0.0 和 NDK 29.0.14206865。设置 `ANDROID_HOME`，如有多个 NDK 版本请设置 `ANDROID_NDK_HOME`。

```sh
pnpm android
```

默认生成 `dist/SealTrace-arm64-unsigned.apk` 和 `dist/SealTrace-unsigned.apk`。若 `SEALTRACE_KEYS`（默认 `~/.local/share/sealtrace-signing`）指向含有 `sealtrace.p12` 和 `password` 的私有目录，脚本还会生成两份已签名 APK。密钥别名为 `sealtrace`，口令文件只含一行。密钥不得放进源码仓库。

运行 `python3 scripts/check-apks.py dist --unsigned` 可核查两份 APK 的架构、nsh 资源和 ARM64 库是否一致，并统计各部分压缩后的体积。检查已签名包时去掉 `--unsigned`。

### iOS

在 Apple Silicon Mac 上安装带匹配 iOS 运行时的 Xcode，执行 `pnpm ios`，生成 `ios/SealTrace.xcodeproj` 和 `dist/SealTrace-unsigned.ipa`。要在真机调试，打开该工程，选择自己的开发团队和 App ID，在 Signing & Capabilities 中核对 NFC 权限后选择真机运行。使用 [Apple 的 Core NFC 配置说明](https://developer.apple.com/documentation/corenfc/building-an-nfc-tag-reader-app) 核对开发者账号配置。nsh 官方模拟器框架只包含 arm64。

### GitHub Actions

[Mobile](.github/workflows/mobile.yml) 在主分支推送和手动触发时生成 APK 和未签名 IPA。签名任务独立运行，使用 `ANDROID_KEYSTORE_BASE64` 和 `ANDROID_KEYSTORE_PASSWORD` 两个仓库 Secrets，并校验公开签名指纹。PR 运行测试及未签名构建，无法使用签名任务。派生仓库需要配置自己的签名身份、指纹和工作流仓库条件。
