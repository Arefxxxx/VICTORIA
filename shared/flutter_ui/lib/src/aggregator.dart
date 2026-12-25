import 'models.dart';

/// Turns cumulative OS byte counters into speeds.
///
/// Counters come from the OS (GetIfTable2 / sysctl / TrafficStats / …).
/// Handles: first sample (no speed yet), non-advancing clock, and counter
/// resets after reconnect (delta is then a lower bound, flagged via
/// [SpeedSample.counterReset]). Applies a short rolling average so the UI
/// does not jitter wildly between samples.
class SpeedAggregator {
  SpeedAggregator({this.window = 4});

  final int window;

  int? _prevRx;
  int? _prevTx;
  DateTime? _prevAt;
  final List<double> _dlWindow = <double>[];
  final List<double> _ulWindow = <double>[];

  /// Feed summed counters. Returns null until two snapshots exist.
  SpeedSample? add({
    required int receivedBytes,
    required int sentBytes,
    required DateTime now,
  }) {
    final prevRx = _prevRx;
    final prevTx = _prevTx;
    final prevAt = _prevAt;
    _prevRx = receivedBytes;
    _prevTx = sentBytes;
    _prevAt = now;
    if (prevRx == null || prevTx == null || prevAt == null) return null;

    final seconds = now.difference(prevAt).inMicroseconds / 1e6;
    if (seconds <= 0) return null;

    var reset = false;
    int delta(int cur, int prev) {
      if (cur >= prev) return cur - prev;
      reset = true; // counter reset/reconnect: current value is a lower bound
      return cur;
    }

    final dRx = delta(receivedBytes, prevRx);
    final dTx = delta(sentBytes, prevTx);
    final dl = dRx * 8 / 1e6 / seconds;
    final ul = dTx * 8 / 1e6 / seconds;

    _push(_dlWindow, dl);
    _push(_ulWindow, ul);

    return SpeedSample(
      downloadMbps: _avg(_dlWindow),
      uploadMbps: _avg(_ulWindow),
      deltaReceivedBytes: dRx,
      deltaSentBytes: dTx,
      at: now,
      counterReset: reset,
    );
  }

  void _push(List<double> list, double v) {
    list.add(v);
    while (list.length > window) {
      list.removeAt(0);
    }
  }

  double _avg(List<double> list) =>
      list.isEmpty ? 0 : list.reduce((a, b) => a + b) / list.length;

  void reset() {
    _prevRx = null;
    _prevTx = null;
    _prevAt = null;
    _dlWindow.clear();
    _ulWindow.clear();
  }
}
