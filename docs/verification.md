# 验证方法与限制

## 从芯片到证书

1. [MyGo 原生界面](../cmd/sealtrace) 校验号码和日期。用户确认扫描后，[NFC 插件](../internal/nfc) 打开系统读卡会话。协议运算在 Go 中完成，平台插件只接收会话标识、APDU 和固定的进度或状态码。iOS 配置 ISO 7816 AID `A0000002471001`，Android 使用 ISO-DEP 读卡模式。
2. [读卡实现](../core/reader.go) 读取 EF.CardAccess，按芯片能力选择 PACE 或 BAC。若 PACE 已实际尝试并失败，停止扫描。建立安全报文通道后读取 EF.SOD。选用 PACE-CAM 时还可能读取 EF.CardSecurity。不读 DG1、DG2、DG3 等个人数据组。
3. [验签实现](../core/trust.go) 解析 EF.SOD 中的 CMS SignedData。只接受单一签名者，按 SignerInfo 选择实际签名证书，验证签名内容、签名属性、证书用途和签发链接，并核对签发者名称。不接受芯片自带的根证书作为信任来源。
4. 信任材料来自锁定的 [gmrtd v1.17.0](https://github.com/gmrtd/gmrtd/blob/v1.17.0/cms/csca.go) 中的德国 BSI 与荷兰 NPKD 主列表。分别按库内的根证书验证两份列表，再取两份都包含、通过自签名检查且属于中国内地护照签发机构的 CSCA 证书。中国香港、澳门和内地使用相同国家代码，不能只比较 CN。参见 [ICAO PKD 常见问题](https://www.icao.int/icao-pkd/frequently-asked-questions)。
5. 读卡结束时仅保留核对所需的证书引用信息。核验签名文件不能证明实体芯片未被复制，也未对护照个人资料做完整的被动认证、主动认证或持证人身份识别。

## 会话与隐私

- NFC 会话最长 60 秒，单次传输最长 8 秒。取消、离开应用或超时后，Go 会请求关闭对应的读卡器，并丢弃旧会话的回调。
- [Swift](../internal/nfc/ios/PassportPlugin.swift) 在主队列串行切换会话，使用 Core NFC 的异步回调。iOS 应用失去焦点时遮盖预览。
- [Kotlin](../internal/nfc/android/PassportPlugin.kt) 在独立线程上读写 IsoDep。Android 使用 `FLAG_SECURE`，离开前台时关闭读卡器。构建时移除未使用的通知和前台服务声明，关闭应用备份与明文网络访问。
- 清空表单、完成查询或切入后台后，界面移除对应数据。Go 的内存由运行时回收，本工具不承诺内存逐字节覆写。请使用信任的系统和输入法。

## 清单选择

- [下载器](../core/network.go) 并发请求固定的两个 HTTPS 地址，禁止跟随重定向，每个请求超时 12 秒，清单上限 2 MiB。没有根据芯片内容生成的 URL，也没有离线放行逻辑。
- [验证器](../core/crl.go) 校验 DER 完整性、CRL 编号、签发者名称、签名公钥标识、签名和时间范围。只接受完整直接清单。增量、分区、间接和未知关键扩展不会用于排除吊销。
- 时间以设备时钟为准，必须满足 `thisUpdate ≤ 当前时间 < nextUpdate`。一个镜像不可用可使用另一个合格镜像。两份有效清单按编号选取新版。同号内容冲突或编号与时间顺序相反时返回无法判断。
- 换钥后，当前 CSCA 签署的清单可覆盖同一签发机构以往密钥签发的证书。CRL 的 AKI 用于寻找验签公钥，DSC 的 AKI 用于寻找它的签发密钥。两者可以不同。参见 [ICAO CSCA 迁移指南第 4.1 节](https://www.icao.int/sites/default/files/TRIP/Publications/Guidance-Document-CSCAs.pdf)。
- 匹配证书序列号使用任意精度整数。列表中没有记录时，若签发证书已经过期、尚未生效、清单早于证书生效日期或上级证书已被列入，则无法确认状态。
- 主列表随应用版本更新。新的 CSCA、公钥算法或未收录的签发者可能导致拒绝验证。更新 gmrtd 后应对照公开主列表复核信任材料，执行离线和在线测试并在真机回归。

## 测试与核查

[离线测试快照](../core/testdata/china-13834.crl) 于 2026-12-30 从用户可访问的 [ICAO PKD](https://pkddownload2.icao.int/CRLs/CHN.crl) 下载，SHA-256 为 `4f31f2a4bb7b266f0293840b909aa37405778bb5abd9ba2eaff1ffcf5bc027a9`。它只在测试中用于固定时间验证，并未作为应用内置查询来源。

```sh
openssl crl -inform DER -in core/testdata/china-13834.crl -noout -issuer -lastupdate -nextupdate -crlnumber
go test -race ./...
SEALTRACE_LIVE=1 go test -count=1 -v -run TestLiveMirrors ./core
```

真机验收建议使用经授权的测试护照。不要上传证件照片、芯片文件、APDU 或密钥。

- [ ] 两端使用正确的三项信息完成读取。将核对结果与受信任的独立读卡器所示签名证书及清单比对。
- [ ] 手机远离芯片、主动取消、NFC 关闭、设备不支持 NFC 时给出清晰提示，且没有上次的结果残留。
- [ ] 断网时单独查看清单及读卡后查询均无法得出未列入结论。恢复网络后可直接重新查询。
- [ ] 在填写、扫描和查看结果时分别切至后台。恢复应用后不应显示上一次输入或结果。
