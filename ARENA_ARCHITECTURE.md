# VICTORIA — Architecture (Arena)

## 1. High-level
VICTORIA is a foreground-only network monitoring app. Shared Flutter/Dart UI talks to per-platform native plugins over a single MethodChannel (`victoria/network`). Native layers read OS network counters/capabilities and return honest capability states.

```
shared/flutter_ui (Dart)
  - UI + state + aggregation + manual speed test
        | MethodChannel 'victoria/network'
        +-------------------+-------------------+-------------------+
   Windows (C#/.NET 8 +   macOS (Swift)      Android (Kotlin)    iOS (Swift)
   C++ Flutter plugin)    Runner plugin      MainActivity plugin  Runner plugin
        |                      |                    |                 |
   GetIfTable2/IPHLPAPI   NWPathMonitor      TrafficStats +     NWPathMonitor
   (counters)             (lifecycle;        UsageStats/AppOps  (connectivity only;
                          counters restricted) (per-app gated)  counters/app unsupported)
```

## 2. Shared Dart modules (`shared/flutter_ui/lib/src/`)
- `models.dart`: DTOs. `ConnectionSummary` (kind/status/name/linkRateMbps). `InterfaceCounters` (name/receivedBytes/sentBytes/capturedAt). `SpeedSample` (mbps, deltas, counterReset). `AppUsageInfo` (id/name/downloaded/uploaded/isActive). `QualityMetrics` (pingMs/jitterMs/packetLossPercent, nullable). `SpeedTestResult`. Format helpers `formatBytes`/`formatMbps`.
- `capability.dart`: `CapabilityKind { supported, permissionRequired, restricted, unsupported }`; `CapabilityResult<T>`; `VictoriaPlatformGateway` interface (`connectionSummary`, `interfaceCounters`, `appUsage`, `openPermissionSettings`, `startNativeMonitoring`, `stopNativeMonitoring`).
- `method_channel_gateway.dart`: `MethodChannelVictoriaGateway` implements gateway. Calls: `getConnectionSummary`, `getInterfaceCounters`, `getAppUsage`, `startMonitoring`, `stopMonitoring`, `openPermissionSettings`. Maps missing plugin / platform exception / null / unknown state to honest unsupported/restricted.
- `aggregator.dart`: `SpeedAggregator` converts cumulative byte counters to Mbps over elapsed time; rolling average window; handles counter reset (lower bound, flagged).
- `speed_test_service.dart`: manual only. TCP connect latency probes to `speed.cloudflare.com:443` (not ICMP). Jitter = stddev of successful connect samples; loss = failed/total. Download times body after headers; upload times request body send. Cancellation + timeouts; `HttpClient.close(force:true)`.
- `monitoring_controller.dart`: owns lifecycle/timer. `start()`/`stop()` control native monitoring + periodic refresh; `refresh()` pulls counters/connection; computes session totals; `refreshAppUsage()` on demand; `runSpeedTest()` / `measureQuality()` explicit user actions only.
- `app.dart`: `VictoriaApp` with `WidgetsBindingObserver` — starts on resumed, stops on inactive/paused/detached/hidden. No background path.
- `screens.dart`/`widgets.dart`/`theme.dart`: UI. Shows `NotMeasured`/`NotAvailableCard` for non-supported states; never shows fake numbers.

## 3. Native contract (MethodChannel `victoria/network`)
Native replies are maps: `{ "state": "supported"|"permission_required"|"restricted"|"unsupported", "reason"?: string, "permission"?: string, "value"?: any }`.
- `getConnectionSummary` value: `{kind, status, name?, linkRateMbps?}`
- `getInterfaceCounters` value: `[{name, receivedBytes, sentBytes}]` (cumulative bytes)
- `getAppUsage` value: `[{id, name, downloadedBytes, uploadedBytes, isActive}]`
- `openPermissionSettings` value: bool
- `startMonitoring`/`stopMonitoring`: lifecycle hooks (may return bool/null).

## 4. Platform integrations
### Windows (`windows/src/native_dotnet/`, `windows/src/flutter_app/plugins/victoria_network/`)
- C# `NativeNetworkService` (COM-visible, ProgId `Victoria.WindowsNative.NetworkService`) uses P/Invoke `GetIfTable2`/`FreeMibTable`, reads `MIB_IF_ROW2` 64-bit counters. Returns interface list with `receivedBytes`/`sentBytes`.
- `GetAppUsageJson()` returns `restricted` (ETW required for per-process bytes; not enabled). Must not report connection counts as bytes.
- C++ plugin `victoria_network_plugin.cpp` bridges Flutter method calls to COM service; registers plugin in Windows runner. CMake links plugin.

### macOS (`macos/src/native_swift/`, `macos/Runner/`)
- Swift `VictoriaMacOSPlugin` registers on channel. Uses `NWPathMonitor` for connection kind/status (start on `startMonitoring`, cancel on `stopMonitoring`).
- Interface counters currently `restricted` (NET_RT_IFLIST2 not implemented) — honest state.
- App usage `unsupported` (macOS process-level byte accounting not exposed like this). 
- Entitlements: `network.client` (and sandbox as configured).

### Android (`android/android/app/src/main/kotlin/com/victoria/`)
- `VictoriaNetworkPlugin` registered in `MainActivity.configureFlutterEngine`.
- Connection: `ConnectivityManager`/`NetworkCapabilities` (wifi/cellular/ethernet). Link speed from WifiManager when available.
- Counters: device-wide `TrafficStats.getTotalRx/TxBytes()` as single `device-total` row (avoids double-counting; own UID not mixed into summed totals).
- App usage: requires Usage Access (`AppOpsManager.OPSTR_GET_USAGE_STATS`). If missing -> `permission_required` with settings intent action. When granted, enumerates installed apps, uses `TrafficStats.getUidRx/TxBytes()`, active flag from recent `UsageEvents.ACTIVITY_RESUMED` (2 min window). No `QUERY_ALL_PACKAGES`.
- `openPermissionSettings` opens Usage Access settings. `start/stopMonitoring` no-op (pull-based).

### iOS (`ios/App/NativeModule/`, `ios/Runner/`)
- Swift `VictoriaNetworkPlugin` uses `NWPathMonitor` for connectivity summary.
- Counters and per-app usage return `unsupported` (iOS does not expose per-process/network byte counters to this app). Honest.

## 5. Data flow
1. App resumes -> `VictoriaApp` calls `MonitoringController.start()` -> native `startMonitoring` + periodic timer.
2. Timer/refresh -> gateway `getInterfaceCounters()` + `getConnectionSummary()`.
3. Controller sums counter rows -> `SpeedAggregator.add()` -> Mbps + session deltas (or waits for second sample).
4. UI listens via `ListenableBuilder` and renders supported values or honest unavailable states.
5. User taps "Measure now" / "Start test" -> controller calls speed service (explicit action only).
6. App goes inactive/paused/detached/hidden -> controller `stop()` cancels timer/tests and calls native `stopMonitoring()`.

## 6. Build/package
- Windows: `windows/scripts/build-release.ps1` (`-t lib/main_windows.dart`, dotnet publish COM host, WiX MSI, Inno Setup EXE). Signing optional via cert thumbprint.
- macOS: `macos/scripts/build-release.sh` (xcodebuild/archive, pkg/dmg as scripted). Signing/notarization via env/secrets.
- Android: `android/scripts/build-release.sh` (Gradle assembleRelease/bundleRelease, signing via key.properties). 
- iOS: `ios/Scripts/build-release.sh` (xcodebuild archive/export IPA). 
- CI: `.github/workflows/build-*.yml` (pinned Flutter 3.24.5; real runners; artifact verification; publish on tag).

## 7. Rust core (`shared/rust_core/`)
C-ABI crate with unit tests; not linked into Flutter/native runtime. Only consider linking after profiling demonstrates a real hotspot.
