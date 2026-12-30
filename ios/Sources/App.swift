import UIKit
import NativeShell
import SealCore

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(_ application: UIApplication, configurationForConnecting session: UISceneSession,
                     options: UIScene.ConnectionOptions) -> UISceneConfiguration {
        let config = UISceneConfiguration(name: nil, sessionRole: session.role)
        config.delegateClass = SceneDelegate.self
        return config
    }
}

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?
    private let controller = PassportController()
    private let privacyCover = UIView()

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession,
               options connectionOptions: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        let window = UIWindow(windowScene: scene)
        window.rootViewController = controller
        window.makeKeyAndVisible()
        self.window = window
    }

    func sceneWillResignActive(_ scene: UIScene) {
        guard let window else { return }
        privacyCover.backgroundColor = .systemBackground
        privacyCover.frame = window.bounds
        privacyCover.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        window.addSubview(privacyCover)
    }

    func sceneDidBecomeActive(_ scene: UIScene) {
        privacyCover.removeFromSuperview()
    }

    func sceneDidEnterBackground(_ scene: UIScene) {
        controller.clear()
    }
}

final class PassportController: UIViewController {
    private let app = NshAppView()
    private let reader = PassportReader()
    private var card: CoreScan?

    override func loadView() {
        view = app
        app.params = ["platform": "ios"]
        app.cacheOptions = NshCacheOptions(location: .off, images: .off)
        app.handle("scan") { [weak self] data, reply in
            guard let self, let args = data as? [String: String],
                  let number = args["number"], let birth = args["birth"], let expiry = args["expiry"]
            else { reply.resolve("invalidInput"); return }
            self.card = nil
            self.reader.start(number: number, birth: birth, expiry: expiry, progress: { [weak self] stage in
                self?.app.send("progress", stage)
            }) { [weak self] code, scan in
                self?.card = scan
                reply.resolve(code)
            }
        }
        app.handle("check") { [weak self] _, reply in
            guard let card = self?.card else { reply.reject("missing scan"); return }
            DispatchQueue.global(qos: .userInitiated).async { reply.resolve(card.check()) }
        }
        app.handle("sources") { _, reply in
            DispatchQueue.global(qos: .userInitiated).async { reply.resolve(CoreSources()) }
        }
        app.handle("cancel") { [weak self] _, reply in
            self?.reader.cancel()
            self?.card = nil
            reply.resolve()
        }
        do {
            guard let url = Bundle.main.url(forResource: "bundle", withExtension: "nshc", subdirectory: "nsh")
            else { throw CocoaError(.fileNoSuchFile) }
            try app.loadBundle(at: url)
        } catch {
            let label = UILabel()
            label.textAlignment = .center
            label.text = "应用资源加载失败，请重新安装签迹。"
            label.backgroundColor = .systemBackground
            view = label
        }
    }

    func clear() {
        reader.cancel()
        card = nil
        app.send("clear")
    }
}
