import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:victoria_ui/victoria_ui.dart';

class _FakeGateway implements VictoriaPlatformGateway {
  int counterCalls = 0;

  @override
  Future<CapabilityResult<ConnectionSummary>> connectionSummary() async {
    return const CapabilityResult.supported(ConnectionSummary(
      kind: ConnectionKind.wifi,
      status: 'connected',
      name: 'TestNet',
      linkRateMbps: 866,
    ));
  }

  @override
  Future<CapabilityResult<List<InterfaceCounters>>> interfaceCounters() async {
    counterCalls++;
    final rx = counterCalls * 1250000;
    return CapabilityResult.supported([
      InterfaceCounters(
        name: 'test0',
        receivedBytes: rx,
        sentBytes: rx ~/ 4,
        capturedAt: DateTime.now(),
      ),
    ]);
  }

  @override
  Future<CapabilityResult<List<AppUsageInfo>>> appUsage() async {
    return CapabilityResult.unsupported(
        'Test gateway: per-app usage unavailable on this OS.');
  }

  @override
  Future<CapabilityResult<bool>> openPermissionSettings() async =>
      const CapabilityResult.supported(true);

  @override
  Future<void> startNativeMonitoring() async {}

  @override
  Future<void> stopNativeMonitoring() async {}
}

void main() {
  testWidgets('shows Home, navigates mobile, runs a manual speed test',
      (tester) async {
    tester.view.physicalSize = const Size(400, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      VictoriaApp(
        gateway: _FakeGateway(),
        speedTestRunner: (onProgress) async {
          onProgress?.call(120, 'download');
          return SpeedTestResult(
            downloadMbps: 138.2,
            uploadMbps: 46.8,
            pingMs: 13,
            completedAt: DateTime(2026, 1, 1, 9, 41),
          );
        },
      ),
    );
    await tester.pump();

    // Home (mobile bottom navigation at this width)
    expect(find.text('Home'), findsWidgets);
    expect(find.text('Right now'), findsOneWidget);

    // Navigate to Speed Test and start manually
    await tester.tap(find.text('Speed Test'));
    await tester.pumpAndSettle();
    expect(find.text('Start Test'), findsOneWidget);
    await tester.tap(find.text('Start Test'));
    await tester.pumpAndSettle();
    expect(find.text('Download'), findsWidgets);
    expect(find.textContaining('138'), findsWidgets);
  });

  testWidgets('desktop width uses a navigation rail incl. Applications',
      (tester) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(VictoriaApp(gateway: _FakeGateway()));
    await tester.pump();

    expect(find.text('Applications'), findsWidgets);
    expect(find.text('VICTORIA'), findsWidgets);
  });

  test('controller stop() terminates sampling (lifecycle rule)', () async {
    final gateway = _FakeGateway();
    final controller = MonitoringController(
      gateway: gateway,
      sampleInterval: const Duration(milliseconds: 10),
    );
    controller.start();
    await Future<void>.delayed(const Duration(milliseconds: 60));
    final callsWhileRunning = gateway.counterCalls;
    expect(callsWhileRunning, greaterThan(1));

    controller.stop();
    final callsAtStop = gateway.counterCalls;
    await Future<void>.delayed(const Duration(milliseconds: 50));
    expect(gateway.counterCalls, callsAtStop,
        reason: 'no counter polling may continue after stop()');
    controller.dispose();
  });
}
