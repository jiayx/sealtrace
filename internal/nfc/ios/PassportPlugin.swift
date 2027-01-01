@preconcurrency import CoreNFC
import UIKit

// MyGo calls this plugin on the main queue. Core NFC uses the same delegate
// queue. A cancelled session cannot answer a newer session's pending call.
final class PassportPlugin: NSObject, MyGoPlugin, NFCTagReaderSessionDelegate {
    private var reader: NFCTagReaderSession?
    private var chip: NFCISO7816Tag?
    private var pending: PluginReply?
    private var connecting = false
    private var id = ""
    private var observing = false
    private var cover: UIView?

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        let token = args["id"] as? String ?? ""
        switch method {
        case "protect":
            observeVisibility()
            reply(.success(nil))
        case "open":
            guard reader == nil else { reply(.failure(PluginFailure("busy"))); return }
            guard NFCTagReaderSession.readingAvailable,
                  let session = NFCTagReaderSession(pollingOption: .iso14443, delegate: self, queue: .main)
            else { reply(.failure(PluginFailure("unsupported"))); return }
            id = token
            reader = session
            pending = reply
            session.alertMessage = "将 iPhone 顶部贴近护照封面，保持不动。"
            session.begin()
        case "exchange":
            guard token == id, let session = reader, let chip, pending == nil,
                  let raw = args["data"] as? String, let data = Data(base64Encoded: raw),
                  let apdu = NFCISO7816APDU(data: data)
            else { reply(.failure(PluginFailure("interrupted"))); return }
            pending = reply
            chip.sendCommand(apdu: apdu) { [weak self] data, sw1, sw2, error in
                DispatchQueue.main.async {
                    guard let self, session === self.reader else { return }
                    if error != nil {
                        self.finish(session, "interrupted")
                        return
                    }
                    let response = data + Data([sw1, sw2])
                    self.answer(.success(["data": response.base64EncodedString()]))
                }
            }
        case "progress":
            if token == id, let session = reader {
                switch args["stage"] as? String {
                case "reading": session.alertMessage = "正在读取签发证书，请保持不动。"
                case "verifying": session.alertMessage = "正在核对芯片签名。"
                default: session.alertMessage = "正在连接护照芯片，请保持不动。"
                }
            }
            reply(.success(nil))
        case "close":
            if token == id, let session = reader {
                finish(session, args["stage"] as? String ?? "cancelled")
            }
            reply(.success(nil))
        default:
            reply(.failure(PluginFailure("NoMethod")))
        }
    }

    private func answer(_ result: Result<Any?, PluginFailure>) {
        let callback = pending
        pending = nil
        callback?(result)
    }

    private func finish(_ session: NFCTagReaderSession, _ reason: String, invalidated: Bool = false) {
        guard session === reader else { return }
        reader = nil
        chip = nil
        connecting = false
        id = ""
        if !invalidated {
            if reason == "ready" || reason == "cancelled" {
                session.alertMessage = reason == "ready" ? "读取完成，可以移开护照。" : "已取消扫描。"
                session.invalidate()
            } else {
                session.invalidate(errorMessage: reason == "accessDenied"
                    ? "无法建立安全连接，请核对护照信息。" : "读取未完成，请查看应用中的说明。")
            }
        }
        answer(.failure(PluginFailure(reason)))
    }

    func tagReaderSessionDidBecomeActive(_ session: NFCTagReaderSession) {}

    func tagReaderSession(_ session: NFCTagReaderSession, didInvalidateWithError error: Error) {
        let reason: String
        switch (error as? NFCReaderError)?.code {
        case .readerSessionInvalidationErrorUserCanceled: reason = "cancelled"
        case .readerSessionInvalidationErrorSessionTimeout: reason = "timeout"
        case .readerErrorUnsupportedFeature, .readerErrorSecurityViolation: reason = "unsupported"
        default: reason = "interrupted"
        }
        finish(session, reason, invalidated: true)
    }

    func tagReaderSession(_ session: NFCTagReaderSession, didDetect tags: [NFCTag]) {
        guard session === reader, !connecting, chip == nil else { return }
        guard tags.count == 1, let tag = tags.first, case let .iso7816(card) = tag else {
            finish(session, "notPassport")
            return
        }
        connecting = true
        session.connect(to: tag) { [weak self] error in
            DispatchQueue.main.async {
                guard let self, session === self.reader else { return }
                if error != nil {
                    self.finish(session, "interrupted")
                    return
                }
                self.chip = card
                self.answer(.success(nil))
            }
        }
    }

    private func observeVisibility() {
        guard !observing else { return }
        observing = true
        let nc = NotificationCenter.default
        nc.addObserver(self, selector: #selector(hideContent), name: UIApplication.willResignActiveNotification, object: nil)
        nc.addObserver(self, selector: #selector(showContent), name: UIApplication.didBecomeActiveNotification, object: nil)
        nc.addObserver(self, selector: #selector(stopReading), name: UIApplication.didEnterBackgroundNotification, object: nil)
    }

    @objc private func hideContent() {
        guard let window = PluginHost.window, cover == nil else { return }
        let view = UIView(frame: window.bounds)
        view.backgroundColor = UIColor(red: 0.027, green: 0.36, blue: 0.31, alpha: 1)
        view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        window.addSubview(view)
        cover = view
    }
    @objc private func showContent() {
        cover?.removeFromSuperview()
        cover = nil
    }
    @objc private func stopReading() {
        if let session = reader { finish(session, "cancelled") }
    }
}
