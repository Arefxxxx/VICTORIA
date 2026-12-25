import 'dart:async';

import 'package:flutter/foundation.dart';

import 'aggregator.dart';
import 'capability.dart';
import 'models.dart';
import 'speed_test_service.dart';

typedef SpeedTestRunner = Future<SpeedTestResult> Function(
    void Function(double mbps, String phase)? onProgress);

/// Owns the monitoring lifecycle.
///
/// Lifecycle contract (enforced here, not just documented):
/// - [start] is called by the app shell when the app is open/foreground.
/// - [stop] cancels the sample timer and any running diagnostic, and is
///   called on inactive/paused/detached and on dispose.
/// - Nothing here runs on a schedule while stopped; no test or probe is
///   ever started except from explicit user actions ([runSpeedTest],
///   [measureQuality]).
class MonitoringController extends ChangeNotifier {
  MonitoringController({
    required VictoriaPlatformGateway gateway,
    SpeedTestService? speedTestService,
    SpeedTestRunner? speedTestRunner,
    this.sampleInterval = const Duration(seconds: 2),
  })  : _gateway = gateway,
        _speedTestService = speedTestService ?? SpeedTestService(),
        _speedTestRunner = speedTestRunner;

  final VictoriaPlatformGateway _gateway;
  final SpeedTestService _speedTestService;
  final SpeedTestRunner? _speedTestRunner;
  final Duration sampleInterval;

  final SpeedAggregator _aggregator = SpeedAggregator();

  Timer? _timer;
  bool _running = false;
  bool _refreshing = false;
  bool _testing = false;
  bool _measuringQuality = false;

  ConnectionSummary? connection;
  CapabilityResult<List<InterfaceCounters>>? countersResult;
  CapabilityResult<List<AppUsageInfo>>? appUsageResult;

  double downloadMbps = 0;
  double uploadMbps = 0;
  bool hasSpeedSample = false;
  int sessionDownloadedBytes = 0;
  int sessionUploadedBytes = 0;

  QualityMetrics? quality;
  SpeedTestResult? lastSpeedTest;
  double liveTestMbps = 0;
  String liveTestPhase = '';
  String? lastError;

  bool get isRunning => _running;
  bool get isTesting => _testing;
  bool get isMeasuringQuality => _measuringQuality;

  void start() {
    if (_running) return;
    _running = true;
    unawaited(_gateway.startNativeMonitoring());
    _aggregator.reset();
    unawaited(refresh());
    _timer = Timer.periodic(sampleInterval, (_) => unawaited(refresh()));
    notifyListeners();
  }

  void stop() {
    _timer?.cancel();
    _timer = null;
    if (_testing || _measuringQuality) {
      _speedTestService.cancel();
    }
    _testing = false;
    _measuringQuality = false;
    _running = false;
    unawaited(_gateway.stopNativeMonitoring());
    notifyListeners();
  }

  Future<void> refresh() async {
    if (!_running || _refreshing) return;
    _refreshing = true;
    try {
      final countersFuture = _gateway.interfaceCounters();
      final summaryFuture = _gateway.connectionSummary();
      final counters = await countersFuture;
      countersResult = counters;
      if (counters.isSupported && counters.value!.isNotEmpty) {
        var rx = 0;
        var tx = 0;
        for (final c in counters.value!) {
          rx += c.receivedBytes;
          tx += c.sentBytes;
        }
        final sample = _aggregator.add(
          receivedBytes: rx,
          sentBytes: tx,
          now: DateTime.now(),
        );
        if (sample != null) {
          downloadMbps = sample.downloadMbps;
          uploadMbps = sample.uploadMbps;
          hasSpeedSample = true;
          sessionDownloadedBytes += sample.deltaReceivedBytes;
          sessionUploadedBytes += sample.deltaSentBytes;
        }
      }
      final summary = await summaryFuture;
      if (summary.isSupported) connection = summary.value;
      lastError = null;
    } catch (e) {
      lastError = e.toString();
    } finally {
      _refreshing = false;
      notifyListeners();
    }
  }

  Future<void> refreshAppUsage() async {
    appUsageResult = await _gateway.appUsage();
    notifyListeners();
  }

  Future<CapabilityResult<bool>> openPermissionSettings() =>
      _gateway.openPermissionSettings();

  /// Explicit user action only (Network screen "Measure now").
  Future<void> measureQuality() async {
    if (_measuringQuality || _testing) return;
    _measuringQuality = true;
    notifyListeners();
    try {
      quality = await _speedTestService.probeQuality();
    } on SpeedTestCancelled {
      quality = null;
    } catch (e) {
      lastError = e.toString();
    } finally {
      _measuringQuality = false;
      notifyListeners();
    }
  }

  /// Explicit user action only (Speed Test screen Start button).
  Future<void> runSpeedTest() async {
    if (_testing) return;
    _testing = true;
    liveTestMbps = 0;
    liveTestPhase = 'ping';
    notifyListeners();
    try {
      final runner = _speedTestRunner;
      final result = runner != null
          ? await runner((mbps, phase) {
              liveTestMbps = mbps;
              liveTestPhase = phase;
              notifyListeners();
            })
          : await _speedTestService.run(onProgress: (mbps, phase) {
              liveTestMbps = mbps;
              liveTestPhase = phase;
              notifyListeners();
            });
      lastSpeedTest = result;
      liveTestPhase = 'done';
    } on SpeedTestCancelled {
      liveTestPhase = 'cancelled';
    } catch (e) {
      lastError = e.toString();
      liveTestPhase = 'error';
    } finally {
      _testing = false;
      notifyListeners();
    }
  }

  @override
  void dispose() {
    stop();
    super.dispose();
  }
}
