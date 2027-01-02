# 签迹 · SealTrace

[![Release](https://img.shields.io/github/v/release/jiayx/sealtrace)](https://github.com/jiayx/sealtrace/releases/latest)
[下载应用](https://github.com/jiayx/sealtrace/releases/latest) · [构建记录](https://github.com/jiayx/sealtrace/actions/workflows/mobile.yml) · [验证方法](docs/verification.md)

用手机 NFC 读取中国内地电子护照的签名文件，在本机核对签发证书（Document Signer Certificate，DSC）是否出现在 ICAO 发布的证书吊销清单中。界面、交互、芯片协议和查询都用 Go 编写，基于 [MyGo](https://github.com/egoist/mygo) 原生 UI。Swift 和 Kotlin 插件分别连接 Core NFC 和 Android IsoDep。

[首版 v1.0.0](https://github.com/jiayx/sealtrace/releases/tag/v1.0.0) 与 [nsh 分支](https://github.com/jiayx/sealtrace/tree/nsh) 保留了迁移前的实现。

**查询对象是签发证书。** 多本护照可能共用同一张证书。本工具无法查询个人护照是否挂失、注销、被限制出境或仍可用于旅行。请向签发机关确认这些事项。签迹是独立工具，与 ICAO 及签发机关没有隶属关系。

<p align="center"><img src="docs/preview.png" width="320" alt="签迹的护照信息输入与 NFC 扫描界面"></p>

## 使用

1. 准备本人或经持有人同意的中国内地电子护照，确认封面有芯片标志。手机应支持 NFC 并能联网。
2. 填写 9 位护照号码、出生日期和有效期。日期均为 6 位年月日，例如 1990 年 5 月 8 日填 `900508`。
3. 点击「开始 NFC 扫描」。将 iPhone 顶部或 Android 手机的 NFC 感应区贴近封面、资料页或封底。感应后保持不动，收到读取完成提示即可移开。
4. 查看结果、证书序列号和清单时间。网络暂时不可用时可重新查询，无需再次读卡。点击「完成并清除」结束。

首页的「查看吊销清单」可在没有护照时单独检查两个公开来源及其签名。在清单或证书结果页下拉即可刷新，刷新期间仍显示上次查询的结果。

| 结果 | 含义 |
| --- | --- |
| 签发证书已吊销 | 已验证的签发证书序列号出现在适用的有效清单中。请联系签发机关了解影响。 |
| 未列入吊销清单 | 本次采用的已签名清单中未找到该证书。结论限于清单发布时的记录。 |
| 无法判断 | 未取得可用清单、来源冲突、证书已过期或证据不足。读卡和验签失败也不会给出未列入的结论。 |

## 安装

- **Android 8.0 及以上**。64 位 ARM 手机优先下载 [SealTrace-arm64.apk](https://github.com/jiayx/sealtrace/releases/latest/download/SealTrace-arm64.apk)。32 位 ARM、x86_64 设备或不确定架构时下载 [SealTrace.apk](https://github.com/jiayx/sealtrace/releases/latest/download/SealTrace.apk)。两种包功能相同，通用版额外包含两套架构的原生库。正式构建使用固定项目密钥签名，支持覆盖升级。发布证书 SHA-256 指纹为 `A3:85:77:A9:16:11:BC:59:CD:37:B5:71:D5:64:7B:A9:FB:A4:25:13:B5:69:40:D3:61:17:64:D7:44:82:C3:74`。
- **iPhone，iOS 17 及以上**。[SealTrace-unsigned.ipa](https://github.com/jiayx/sealtrace/releases/latest/download/SealTrace-unsigned.ipa) 是未签名的 arm64 设备包，不能直接安装。需要使用具备 Near Field Communication Tag Reading 能力的 App ID、签名证书和匹配的描述文件签名。重签时保留 [TAG 权限](internal/nfc/ios/SealTrace.entitlements) 和 [ISO 7816 应用标识](internal/nfc/mygo-plugin.json)。
- [SHA256SUMS](https://github.com/jiayx/sealtrace/releases/latest/download/SHA256SUMS) 用于核对安装包。每个版本的 Release 都标明对应文件的实际大小。
- 模拟器可用于检查界面和清单查询。实体护照的感应距离、芯片兼容性及读卡成功率需要用真机验证。

## 隐私与数据源

读卡使用系统 NFC 接口。连接信息只在内存中参与 PACE 或 BAC。签迹不读取姓名、照片、指纹数据组，也不建立查询历史。成功读取后清空表单，取消或失败时可返回修改，切到后台时清除本次查询。请勿在反馈或日志中附上护照信息。

只有在读卡成功、手动查看或刷新清单时，应用才会下载以下两个文件。HTTPS 请求不含护照号码、日期、芯片文件或证书序列号。网络服务仍可看到常规网络信息，例如来源 IP。

- [ICAO PKD · CHN_CHN.crl](https://pkddownload1.icao.int/CRLs/CHN_CHN.crl)
- [ICAO PKD · CHN.crl](https://pkddownload2.icao.int/CRLs/CHN.crl)

两个来源可能发布相同的清单。应用核对签名、签发机构和更新时间，使用有效的较新版本，不把镜像条目相加。详见 [签名验证、边界与测试清单](docs/verification.md) 和 [ICAO 电子护照基础知识](https://www.icao.int/icao-pkd/epassport-basics)。

## 开发与打包

| 路径 | 职责 |
| --- | --- |
| [mygo.json](mygo.json) | 应用标识、版本、图标、iOS 和 Android 打包设置 |
| [cmd/sealtrace](cmd/sealtrace) | MyGo 原生组件、SVG 插画、输入校验、扫描和结果页面 |
| [internal/nfc](internal/nfc) | MyGo 手机插件。Swift 和 Kotlin 处理标签发现、APDU 传输、取消和隐私保护 |
| [core](core) | 两端共用的 Go 核心。[gmrtd](https://github.com/gmrtd/gmrtd) 负责芯片协议与签名文件解析，标准库验证 CRL 并比对序列号 |
| [icon](icon) | 同一份芯片标志生成应用图标、Android 自适应前景和页头图标 |
| [scripts](scripts) | 构建、验包、模拟器测试和发布 |
| [resources/THIRD-PARTY.txt](resources/THIRD-PARTY.txt) | 随应用打包的第三方许可 |

使用 Go 1.27.5、Python 3、Bash 和 OpenSSL。MyGo CLI 与库由 [go.mod](go.mod) 一起锁定，用 `go tool mygo` 调用。首次构建需要联网下载依赖。

```sh
go mod download
go mod verify
go vet ./...
go test -race ./...
SEALTRACE_LIVE=1 go test -count=1 -v -run TestLiveMirrors ./core
```

普通测试使用离线快照和临时生成的签名数据，覆盖证书校验、两个镜像的冲突、输入、取消、清空和刷新。最后一条命令才会访问 ICAO。可在桌面上运行 `go run ./cmd/sealtrace` 预览界面和公开清单，NFC 需使用支持读卡的手机。

在 macOS 上运行 `swift scripts/icon.swift` 重新生成图标。更新依赖后运行 `python3 scripts/notices.py` 更新安装包内的许可清单。

### Android

安装 JDK 17、Android SDK 36、Command-line Tools (latest)、Build Tools 36.0.0 和 NDK 29.0.14206865，设置 `ANDROID_HOME` 和 `ANDROID_NDK_HOME`。验包脚本通过 `apkanalyzer` 读取 APK 中的实际清单，核对启动入口、包名和权限。

```sh
./scripts/build.sh android
python3 scripts/check-apks.py dist --intermediate
```

需要单一架构时用 `./scripts/build.sh android/arm64` 和 `python3 scripts/check-apks.py dist --intermediate --arm64-only`。脚本调用官方 MyGo 工具生成项目，使用项目独立的 Gradle 目录。`scripts/android.init.gradle` 只调整签迹的临时清单，保留中文名称和 NFC 声明，关闭备份、明文流量以及未使用的通知和前台服务。

`dist/*-intermediate.apk` 由 MyGo 使用临时调试证书签名。正式 APK 在独立的签名任务中产生。维护者也可将 `SEALTRACE_KEYS` 指向含 `sealtrace.p12` 和 `password` 的本机私有目录，运行 `./scripts/sign-android.sh`。签名文件和口令不要放在仓库内。运行 `python3 scripts/check-apks.py dist` 检查正式 APK。

### iOS

使用带匹配 iOS 模拟器运行时的 Xcode 26 和 macOS。设备构建使用 MyGo 的 `unsigned` 分发方式，无需在 GitHub 存放 Apple 凭据。

```sh
./scripts/build.sh ios
./scripts/check-ipa.sh
./scripts/smoke-ios.sh
```

输出为 `dist/SealTrace-unsigned.ipa`。模拟器构建位于 `build/ios-simulator`。真机签名配置见 [Apple Core NFC 指南](https://developer.apple.com/documentation/corenfc/building-an-nfc-tag-reader-app)。

### 发布

[Mobile release](.github/workflows/mobile.yml) 只监听形如 `v1.1.0` 的版本标签推送。分支更新和 PR 不触发构建。发布前更新 `mygo.json` 的版本，可在 `docs/releases/v版本号.md` 准备说明。将变更提交到主分支后执行以下命令。

```sh
git push origin main
tag="v$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')"
git tag -a "$tag" -m "SealTrace $tag"
git push origin "refs/tags/$tag"
```

工作流核对标签和应用版本，测试 Go 代码，打包两种架构组合的 APK 和未签名 IPA。签名任务只在本仓库运行，使用 `ANDROID_KEYSTORE_BASE64` 和 `ANDROID_KEYSTORE_PASSWORD` 两项 Actions Secrets。独立签名任务不检出应用代码。Android 模拟器从已校验的 v1.0.0 覆盖升级并打开清单页，iPhone 模拟器确认应用进程存活且真正显示首页。最后一个任务才有发布写权限，核对附件摘要后公开 Release。工作流不会覆盖已发布的同名版本。
