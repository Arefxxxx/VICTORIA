import FlutterMacOS
import Foundation
import Network

/// macOS native layer (Swift, macOS SDK).
///
/// Lifecycle (explicit, Dart-driven):
/// - No monitor exists after init. `startMonitoring` creates exactly one
///   NWPathMonitor; calling it twice is a no-op.
/// - `stopMonitoring` cancels and releases it; `deinit` also cancels.
/// - Dart calls these from MonitoringController.start()/stop(), which the
///   app shell invokes on resume / inactive / paused / detached.
///
/// Real data: path status via NWPathMonitor, interface names via the
/// pure core in VictoriaInterfaces. Byte counters require NET_RT_IFLIST2
/// `if_data` parsing (architecture-dependent layout) and on-device
/// verification — until then they return Restricted, never estimates.
public class VictoriaMacOSPlugin: NSObject, FlutterPlugin {
    private var monitor: NWPathMonitor?
    private var currentPath: NWPath?
    private let queue = DispatchQueue(label: "victoria.pathmonitor")

    public static func register(with registrar: FlutterPluginRegistrar) {
        let channel = FlutterMethodChannel(
            name: "victoria/network", binaryMessenger: registrar.messenger)
        let instance = VictoriaMacOSPlugin()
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
            result(Self.restricted(
                "macOS interface byte counters (NET_RT_IFLIST2) are not enabled in this build; totals are shown only where the OS provides them."))
        case "getAppUsage":
            result(Self.restricted(
                "macOS does not expose per-application byte counts to unentitled apps."))
        case "openPermissionSettings":
            result(Self.unsupported("No permission flow is required by the macOS module."))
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
        else if path.usesInterfaceType(.wiredEthernet) { kind = "ethernet" }
        else if path.usesInterfaceType(.cellular) { kind = "mobile-data" }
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
    static func restricted(_ reason: String) -> [String: Any] {
        ["state": "restricted", "reason": reason]
    }
    static func unsupported(_ reason: String) -> [String: Any] {
        ["state": "unsupported", "reason": reason]
    }
}
