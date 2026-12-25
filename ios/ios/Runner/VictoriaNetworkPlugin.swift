import Flutter
import Foundation
import Network

/// iOS native layer (Swift, iOS SDK).
///
/// Lifecycle (explicit, Dart-driven): no monitor exists after init.
/// `startMonitoring` creates exactly one NWPathMonitor (second call is a
/// no-op); `stopMonitoring` cancels and releases it; `deinit` cancels.
/// Dart drives this from MonitoringController.start()/stop() on app
/// resume/inactive/paused/detached — no background sampling, ever.
///
/// iOS exposes NO per-application usage API and NO per-interface byte
/// counters to ordinary apps — both return explicit Unsupported states.
public class VictoriaNetworkPlugin: NSObject, FlutterPlugin {
    private var monitor: NWPathMonitor?
    private var currentPath: NWPath?
    private let queue = DispatchQueue(label: "victoria.pathmonitor")

    public static func register(with registrar: FlutterPluginRegistrar) {
        let channel = FlutterMethodChannel(
            name: "victoria/network", binaryMessenger: registrar.messenger)
        let instance = VictoriaNetworkPlugin()
        registrar.addMethodCallDelegate(instance, channel: channel)
    }

    deinit {
        monitor?.cancel()
    }

    func startMonitoring() {
        guard monitor == nil else { return }
        let m = NWPathMonitor()
        m.pathUpdateHandler = { [weak self] path in self?.currentPath = path }
        m.start(queue: queue)
        monitor = m
    }

    func stopMonitoring() {
        monitor?.cancel()
        monitor = nil
        currentPath = nil
    }

    public func handle(_ call: FlutterMethodCall, result: @escaping FlutterResult) {
        switch call.method {
        case "startMonitoring":
            startMonitoring()
            result(true)
        case "stopMonitoring":
            stopMonitoring()
            result(true)
        case "getConnectionSummary":
            result(Self.supported(connectionSummary()))
        case "getInterfaceCounters":
            result(Self.unsupported(
                "iOS does not expose interface byte counters to apps."))
        case "getAppUsage":
            result(Self.unsupported(
                "iOS provides no API for one app to read another app's network usage."))
        case "openPermissionSettings":
            result(Self.unsupported(
                "No permission from the user is required for the data iOS allows here."))
        default:
            result(FlutterMethodNotImplemented)
        }
    }

    private func connectionSummary() -> [String: Any] {
        guard let path = currentPath else {
            return ["kind": "other", "status": "unknown",
                    "name": NSNull(), "linkRateMbps": NSNull()]
        }
        var kind = "other"
        if path.usesInterfaceType(.wifi) { kind = "wifi" }
        else if path.usesInterfaceType(.cellular) { kind = "mobile-data" }
        else if path.usesInterfaceType(.wiredEthernet) { kind = "ethernet" }
        return [
            "kind": kind,
            "status": path.status == .satisfied ? "connected" : "unsatisfied",
            "name": NSNull(),
            "linkRateMbps": NSNull(),
        ]
    }

    static func supported(_ value: Any) -> [String: Any] {
        ["state": "supported", "value": value]
    }
    static func unsupported(_ reason: String) -> [String: Any] {
        ["state": "unsupported", "reason": reason]
    }
}
