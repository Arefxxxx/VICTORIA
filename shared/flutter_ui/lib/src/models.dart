// Platform-neutral data models. Every field is nullable where the OS may
// legitimately hide it; `null` must be rendered as "not available",
// never replaced with an invented value.

enum ConnectionKind { wifi, mobileData, ethernet, other, unknown }

class ConnectionSummary {
  const ConnectionSummary({
    required this.kind,
    required this.status,
    this.name,
    this.linkRateMbps,
  });

  final ConnectionKind kind;

  /// e.g. `connected`, `disconnected`, `unknown`.
  final String status;

  /// SSID / carrier / interface name — null when the OS hides it.
  final String? name;
  final double? linkRateMbps;

  static ConnectionKind parseKind(Object? raw) {
    switch (raw?.toString()) {
      case 'wifi':
        return ConnectionKind.wifi;
      case 'mobile-data':
      case 'cellular':
        return ConnectionKind.mobileData;
      case 'ethernet':
        return ConnectionKind.ethernet;
      case 'other':
        return ConnectionKind.other;
      default:
        return ConnectionKind.unknown;
    }
  }
}

/// One snapshot of OS interface byte counters.
class InterfaceCounters {
  const InterfaceCounters({
    required this.name,
    required this.receivedBytes,
    required this.sentBytes,
    required this.capturedAt,
  });

  final String name;
  final int receivedBytes;
  final int sentBytes;
  final DateTime capturedAt;
}

/// Result of turning two counter snapshots into speeds (see aggregator).
class SpeedSample {
  const SpeedSample({
    required this.downloadMbps,
    required this.uploadMbps,
    required this.deltaReceivedBytes,
    required this.deltaSentBytes,
    required this.at,
    this.counterReset = false,
  });

  final double downloadMbps;
  final double uploadMbps;
  final int deltaReceivedBytes;
  final int deltaSentBytes;
  final DateTime at;

  /// True when a counter decreased (interface reset/reconnect): the delta
  /// is a lower bound, not an exact figure.
  final bool counterReset;
}

class AppUsageInfo {
  const AppUsageInfo({
    required this.id,
    required this.name,
    required this.downloadedBytes,
    required this.uploadedBytes,
    this.isActive = false,
  });

  final String id;
  final String name;
  final int downloadedBytes;
  final int uploadedBytes;

  /// Currently transferring, where the OS exposes that distinction.
  final bool isActive;

  int get totalBytes => downloadedBytes + uploadedBytes;
}

/// Null fields mean "not measured / not permitted" — UI must say so.
class QualityMetrics {
  const QualityMetrics({this.pingMs, this.jitterMs, this.packetLossPercent});

  final double? pingMs;
  final double? jitterMs;
  final double? packetLossPercent;

  bool get isEmpty =>
      pingMs == null && jitterMs == null && packetLossPercent == null;
}

class SpeedTestResult {
  const SpeedTestResult({
    required this.downloadMbps,
    required this.uploadMbps,
    required this.pingMs,
    required this.completedAt,
  });

  final double downloadMbps;
  final double uploadMbps;
  final double pingMs;
  final DateTime completedAt;
}

/// Human-readable byte formatting (GB with 2 decimals above 1 GB).
String formatBytes(int bytes) {
  const gb = 1024 * 1024 * 1024;
  const mb = 1024 * 1024;
  if (bytes >= gb) return '${(bytes / gb).toStringAsFixed(2)} GB';
  if (bytes >= mb) return '${(bytes / mb).toStringAsFixed(1)} MB';
  if (bytes >= 1024) return '${(bytes / 1024).toStringAsFixed(1)} KB';
  return '$bytes B';
}

String formatMbps(double mbps) {
  if (mbps >= 100) return mbps.toStringAsFixed(0);
  if (mbps >= 10) return mbps.toStringAsFixed(1);
  return mbps.toStringAsFixed(2);
}
