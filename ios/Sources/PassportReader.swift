@preconcurrency import CoreNFC
import Foundation
import SealCore

// All session transitions and delegate callbacks are serialized on .main.
// Only the blocking Go read runs on a different queue.
@MainActor
final class PassportReader: NSObject, @preconcurrency NFCTagReaderSessionDelegate {
    private var current: NFCTagReaderSession?
    private var progress: ((String) -> Void)?
    private var complete: ((String, CoreScan?) -> Void)?
    private var input: (String, String, String)?
    private var connecting = false

    func start(number: String, birth: String, expiry: String,
               progress: @escaping (String) -> Void,
               complete: @escaping (String, CoreScan?) -> Void) {
        guard current == nil else { complete("busy", nil); return }
        guard NFCTagReaderSession.readingAvailable,
              let session = NFCTagReaderSession(pollingOption: .iso14443, delegate: self, queue: .main)
        else { complete("unsupported", nil); return }
        current = session
        self.complete = complete
        self.progress = progress
        input = (number, birth, expiry)
        session.alertMessage = "将 iPhone 顶部贴近护照封面，保持不动。"
        session.begin()
    }

    func cancel() {
        if let current { finish(current, "cancelled") }
    }

    private func finish(_ session: NFCTagReaderSession, _ code: String, scan: CoreScan? = nil,
                        invalidated: Bool = false) {
        guard session === current else { return }
        let callback = complete
        current = nil
        complete = nil
        progress = nil
        input = nil
        connecting = false
        if !invalidated {
            if code == "ready" || code == "cancelled" {
                session.alertMessage = code == "ready" ? "读取完成，可以移开护照。" : "已取消扫描。"
                session.invalidate()
            } else {
                session.invalidate(errorMessage: code == "accessDenied"
                    ? "无法建立安全连接，请核对护照信息。" : "读取未完成，请查看应用中的说明。")
            }
        }
        callback?(code, code == "ready" ? scan : nil)
    }

    func tagReaderSessionDidBecomeActive(_ session: NFCTagReaderSession) {}

    func tagReaderSession(_ session: NFCTagReaderSession, didInvalidateWithError error: Error) {
        let code: String
        switch (error as? NFCReaderError)?.code {
        case .readerSessionInvalidationErrorUserCanceled: code = "cancelled"
        case .readerSessionInvalidationErrorSessionTimeout: code = "timeout"
        case .readerErrorUnsupportedFeature, .readerErrorSecurityViolation: code = "unsupported"
        default: code = "interrupted"
        }
        finish(session, code, invalidated: true)
    }

    func tagReaderSession(_ session: NFCTagReaderSession, didDetect tags: [NFCTag]) {
        guard session === current, !connecting, let fields = input else { return }
        guard tags.count == 1, let tag = tags.first, case let .iso7816(chip) = tag else {
            finish(session, "notPassport")
            return
        }
        connecting = true
        input = nil
        Task { @MainActor [weak self] in
            guard let self, session === self.current else { return }
            do { try await session.connect(to: tag) }
            catch { self.finish(session, "interrupted"); return }
            guard session === self.current else { return }
            let link = PassportTag(chip) { [weak self] stage in
                guard let self, session === self.current else { return }
                switch stage {
                case "reading": session.alertMessage = "正在读取签发证书，请保持不动。"
                case "verifying": session.alertMessage = "正在核对芯片签名。"
                default: session.alertMessage = "正在连接护照芯片，请保持不动。"
                }
                self.progress?(stage)
            }
            let scan = await withCheckedContinuation { continuation in
                DispatchQueue.global(qos: .userInitiated).async {
                    continuation.resume(returning: CoreRead(link, fields.0, fields.1, fields.2))
                }
            }
            self.finish(session, scan?.status() ?? "invalidSod", scan: scan)
        }
    }
}

// Core NFC answers on the delegate queue. Never wait on that queue.
// Immutable adapter. Only one worker issues commands, one at a time.
private final class PassportTag: NSObject, CoreTagProtocol, @unchecked Sendable {
    private let chip: NFCISO7816Tag
    private let onProgress: @MainActor (String) -> Void

    init(_ chip: NFCISO7816Tag, onProgress: @escaping @MainActor (String) -> Void) {
        self.chip = chip
        self.onProgress = onProgress
    }

    func exchange(_ command: Data?) -> Data? {
        guard !Thread.isMainThread, let command, let apdu = NFCISO7816APDU(data: command) else { return nil }
        let reply = DispatchSemaphore(value: 0)
        var bytes: Data?
        chip.sendCommand(apdu: apdu) { data, sw1, sw2, error in
            if error == nil { bytes = data + Data([sw1, sw2]) }
            reply.signal()
        }
        guard reply.wait(timeout: .now() + 8) == .success else { return nil }
        return bytes
    }

    func progress(_ stage: String?) {
        guard let stage else { return }
        DispatchQueue.main.async { self.onProgress(stage) }
    }
}
