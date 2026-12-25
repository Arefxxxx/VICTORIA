import 'dart:async';
import 'dart:io';

import 'models.dart';

class SpeedTestCancelled implements Exception {
  const SpeedTestCancelled();
  @override
  String toString() => 'Speed test cancelled';
}

/// Real, user-initiated measurements. Nothing here runs automatically.
///
/// Methodology (labelled as such in the UI):
/// - "Ping" values are **TCP connect latency** to a fixed endpoint —
///   they are *not* ICMP ping. Repeated connects give connect-based
///   jitter (standard deviation of samples) and loss (failed probes).
/// - Download timing starts after response headers arrive (connection
///   setup / TLS / TTFB are excluded from the measured body rate).
/// - Upload timing covers sending the request body.
/// - Every phase has timeouts and checks a cancellation flag that
///   [cancel] flips; the controller calls [cancel] when the app leaves
///   the foreground, and [HttpClient.close] force-aborts transfers.
class SpeedTestService {
  SpeedTestService({
    this.host = 'speed.cloudflare.com',
    this.port = 443,
    this.downloadBytes = 25 * 1024 * 1024,
    this.uploadBytes = 10 * 1024 * 1024,
    this.probeCount = 10,
  });

  final String host;
  final int port;
  final int downloadBytes;
  final int uploadBytes;
  final int probeCount;

  bool _cancelled = false;
  Completer<void>? _cancelCompleter;

  void cancel() {
    _cancelled = true;
    final c = _cancelCompleter;
    if (c != null && !c.isCompleted) c.complete();
  }

  void resetCancel() {
    _cancelled = false;
    _cancelCompleter = Completer<void>();
  }

  void _throwIfCancelled() {
    if (_cancelled) throw const SpeedTestCancelled();
  }

  /// One TCP-connect latency sample in milliseconds.
  /// This is **TCP connect latency, not ICMP ping**.
  Future<double> pingOnce() async {
    _throwIfCancelled();
    final cancelCompleter = _cancelCompleter ??= Completer<void>();
    final sw = Stopwatch()..start();
    Socket? socket;
    final connectFuture =
        Socket.connect(host, port, timeout: const Duration(seconds: 5))
            .then((s) {
      socket = s;
      return s;
    });
    try {
      final s = await Future.any<Socket>([
        connectFuture,
        cancelCompleter.future.then<Socket>((_) {
          throw const SpeedTestCancelled();
        }),
      ]);
      sw.stop();
      s.destroy();
      return sw.elapsedMicroseconds / 1000.0;
    } catch (_) {
      socket?.destroy();
      rethrow;
    }
  }

  /// Explicit diagnostic: [probeCount] TCP-connect probes.
  /// jitter = standard deviation of successful connect-time samples;
  /// packetLoss = failed probes / total probes. (Connect-based
  /// methodology — not ICMP echo measurements.)
  Future<QualityMetrics> probeQuality() async {
    resetCancel();
    final samples = <double>[];
    var failures = 0;
    for (var i = 0; i < probeCount; i++) {
      _throwIfCancelled();
      try {
        samples.add(await pingOnce());
      } on SpeedTestCancelled {
        rethrow;
      } catch (_) {
        failures++;
      }
    }
    if (samples.isEmpty) {
      return const QualityMetrics(packetLossPercent: 100);
    }
    final mean = samples.reduce((a, b) => a + b) / samples.length;
    final variance =
        samples.map((s) => (s - mean) * (s - mean)).reduce((a, b) => a + b) /
            samples.length;
    return QualityMetrics(
      pingMs: mean, // TCP connect latency (see class docs / UI label)
      jitterMs: variance <= 0 ? 0 : _sqrt(variance),
      packetLossPercent: failures / probeCount * 100,
    );
  }

  double _sqrt(double v) {
    if (v <= 0) return 0;
    var x = v / 2;
    for (var i = 0; i < 40; i++) {
      x = (x + v / x) / 2;
    }
    return x;
  }

  Future<SpeedTestResult> run({
    void Function(double mbps, String phase)? onProgress,
  }) async {
    resetCancel();
    final quality = await probeQuality();
    _throwIfCancelled();

    final client = HttpClient();
    client.connectionTimeout = const Duration(seconds: 10);
    client.idleTimeout = const Duration(seconds: 15);
    try {
      // ---- Download: time ONLY the body transfer (after headers). ----
      final dlRequest = await client
          .getUrl(Uri.parse('https://$host/__down?bytes=$downloadBytes'))
          .timeout(const Duration(seconds: 15));
      final dlResponse =
          await dlRequest.close().timeout(const Duration(seconds: 15));
      if (dlResponse.statusCode < 200 || dlResponse.statusCode >= 300) {
        throw HttpException(
            'Download endpoint returned ${dlResponse.statusCode}');
      }
      final dlStopwatch = Stopwatch()..start();
      var dlReceived = 0;
      await for (final chunk in dlResponse) {
        _throwIfCancelled();
        dlReceived += chunk.length;
        if (onProgress != null && dlReceived > 0) {
          final secs = dlStopwatch.elapsedMicroseconds / 1e6;
          if (secs > 0) {
            onProgress(dlReceived * 8 / 1e6 / secs, 'download');
          }
        }
      }
      dlStopwatch.stop();
      final dlSecs = dlStopwatch.elapsedMicroseconds / 1e6;
      final downloadMbps = dlSecs > 0 ? dlReceived * 8 / 1e6 / dlSecs : 0.0;

      // ---- Upload: time the request-body send. ----
      _throwIfCancelled();
      final payload = List<int>.filled(64 * 1024, 7);
      final ulRequest = await client
          .postUrl(Uri.parse('https://$host/__up'))
          .timeout(const Duration(seconds: 15));
      ulRequest.headers
          .set(HttpHeaders.contentTypeHeader, 'application/octet-stream');
      final ulStopwatch = Stopwatch()..start();
      var ulSent = 0;
      while (ulSent < uploadBytes) {
        _throwIfCancelled();
        final toSend = (uploadBytes - ulSent) < payload.length
            ? uploadBytes - ulSent
            : payload.length;
        ulRequest.add(payload.sublist(0, toSend));
        ulSent += toSend;
      }
      final ulResponse = await ulRequest
          .close()
          .timeout(Duration(seconds: uploadBytes ~/ (1024 * 1024) + 15));
      await ulResponse.drain<void>();
      ulStopwatch.stop();
      final ulSecs = ulStopwatch.elapsedMicroseconds / 1e6;
      final uploadMbps = ulSecs > 0 ? ulSent * 8 / 1e6 / ulSecs : 0.0;

      return SpeedTestResult(
        downloadMbps: downloadMbps,
        uploadMbps: uploadMbps,
        pingMs: quality.pingMs ?? 0, // TCP connect latency, labelled in UI
        completedAt: DateTime.now(),
      );
    } finally {
      client.close(force: true);
    }
  }
}
