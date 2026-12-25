import 'package:test/test.dart';
import 'package:victoria_ui/src/aggregator.dart';
import 'package:victoria_ui/src/capability.dart';
import 'package:victoria_ui/src/models.dart';

void main() {
  group('SpeedAggregator', () {
    test('first sample yields no speed, second yields exact delta speed', () {
      final agg = SpeedAggregator();
      final t0 = DateTime(2026, 1, 1, 12);
      expect(agg.add(receivedBytes: 0, sentBytes: 0, now: t0), isNull);
      final s = agg.add(
        receivedBytes: 12500000, // 100 Mbit in 1s
        sentBytes: 6250000, // 50 Mbit in 1s
        now: t0.add(const Duration(seconds: 1)),
      )!;
      expect(s.downloadMbps, closeTo(100, 0.001));
      expect(s.uploadMbps, closeTo(50, 0.001));
      expect(s.counterReset, isFalse);
    });

    test('counter reset is flagged and uses current value as lower bound', () {
      final agg = SpeedAggregator();
      final t0 = DateTime(2026, 1, 1, 12);
      agg.add(receivedBytes: 100000000, sentBytes: 0, now: t0);
      final s = agg.add(
        receivedBytes: 1250000, // counter reset (reconnect) -> 10 Mbit in 1s
        sentBytes: 0,
        now: t0.add(const Duration(seconds: 1)),
      )!;
      expect(s.counterReset, isTrue);
      expect(s.downloadMbps, closeTo(10, 0.001));
    });

    test('zero elapsed time yields no sample', () {
      final agg = SpeedAggregator();
      final t0 = DateTime(2026, 1, 1, 12);
      agg.add(receivedBytes: 0, sentBytes: 0, now: t0);
      expect(agg.add(receivedBytes: 100, sentBytes: 0, now: t0), isNull);
    });
  });

  group('CapabilityResult', () {
    test('unsupported carries its reason for honest UI', () {
      const r = CapabilityResult<List<AppUsageInfo>>.unsupported(
          'iOS exposes no per-app usage API.');
      expect(r.isSupported, isFalse);
      expect(r.displayReason, contains('iOS exposes no per-app usage API'));
    });

    test('permissionRequired surfaces permission name', () {
      const r = CapabilityResult<bool>.permissionRequired(
        permission: 'PACKAGE_USAGE_STATS',
        reason: 'Grant Usage Access',
      );
      expect(r.displayReason, contains('PACKAGE_USAGE_STATS'));
    });
  });

  group('formatBytes', () {
    test('formats GB/MB/B', () {
      expect(formatBytes(1536 * 1024 * 1024), '1.50 GB');
      expect(formatBytes(2 * 1024 * 1024), '2.0 MB');
      expect(formatBytes(512), '512 B');
    });
  });
}
