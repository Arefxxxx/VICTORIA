import 'package:flutter/material.dart';

import 'capability.dart';
import 'models.dart';
import 'monitoring_controller.dart';
import 'theme.dart';
import 'widgets.dart';

Widget _heading(String title, String sub) {
  return Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title,
            style: const TextStyle(fontSize: 24, fontWeight: FontWeight.w700)),
        const SizedBox(height: 2),
        Text(sub, style: const TextStyle(fontSize: 13)),
      ],
    ),
  );
}

Widget _sectionTitle(String title, [Widget? trailing]) {
  return Padding(
    padding: const EdgeInsets.only(bottom: 10),
    child: Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(title,
            style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700)),
        if (trailing != null) trailing,
      ],
    ),
  );
}

// ---------------------------------------------------------------- Home ----
class HomeScreen extends StatelessWidget {
  const HomeScreen({
    super.key,
    required this.controller,
    required this.gateway,
    required this.onOpenUsage,
    required this.onOpenNetwork,
  });

  final MonitoringController controller;
  final VictoriaPlatformGateway gateway;
  final VoidCallback onOpenUsage;
  final VoidCallback onOpenNetwork;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final c = controller;
        final total = c.sessionDownloadedBytes + c.sessionUploadedBytes;
        final frac = total > 0 ? c.sessionDownloadedBytes / total : 0.0;
        final conn = c.connection;
        return ListView(
          padding: const EdgeInsets.all(18),
          children: [
            _heading('Home', 'Live session overview'),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    _sectionTitle('Connection'),
                    if (conn != null)
                      Text(
                        '${conn.status} · ${conn.kind.name}'
                        '${conn.name != null ? ' · ${conn.name}' : ''}'
                        '${conn.linkRateMbps != null ? ' · ${formatMbps(conn.linkRateMbps!)} Mb/s link' : ''}',
                      )
                    else if (c.countersResult != null &&
                        !c.countersResult!.isSupported)
                      Text(c.countersResult!.displayReason)
                    else
                      const NotMeasured(hint: 'Waiting for OS network data…'),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  children: [
                    _sectionTitle('Right now'),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                      children: [
                        CircularGauge(
                          valueText: c.hasSpeedSample
                              ? formatMbps(c.downloadMbps)
                              : '—',
                          unit: 'Mb/s',
                          label: 'Download',
                          color: Theme.of(context).colorScheme.primary,
                          progress: c.hasSpeedSample ? c.downloadMbps / 200 : 0,
                        ),
                        CircularGauge(
                          valueText:
                              c.hasSpeedSample ? formatMbps(c.uploadMbps) : '—',
                          unit: 'Mb/s',
                          label: 'Upload',
                          color: Theme.of(context).colorScheme.secondary,
                          progress: c.hasSpeedSample ? c.uploadMbps / 100 : 0,
                        ),
                      ],
                    ),
                    if (!c.hasSpeedSample)
                      const Padding(
                        padding: EdgeInsets.only(top: 8),
                        child: NotMeasured(
                            hint:
                                'Speed appears after two OS counter samples.'),
                      ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: _TotalCard(
                    label: 'Downloaded this session',
                    bytes: c.sessionDownloadedBytes,
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: _TotalCard(
                    label: 'Uploaded this session',
                    bytes: c.sessionUploadedBytes,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  children: [
                    _sectionTitle(
                      'Session usage',
                      TextButton(
                          onPressed: onOpenUsage, child: const Text('Details')),
                    ),
                    Row(
                      children: [
                        UsageDonut(
                          downloadFraction: frac,
                          centerText: formatBytes(total),
                          centerLabel: 'this session',
                          size: 120,
                        ),
                        const SizedBox(width: 18),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              _LegendRow(
                                  'Download',
                                  formatBytes(c.sessionDownloadedBytes),
                                  Theme.of(context).colorScheme.primary),
                              const SizedBox(height: 8),
                              _LegendRow(
                                  'Upload',
                                  formatBytes(c.sessionUploadedBytes),
                                  Theme.of(context).colorScheme.secondary),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  children: [
                    _sectionTitle(
                      'Network quality',
                      TextButton(
                          onPressed: onOpenNetwork, child: const Text('Open')),
                    ),
                    _QualityRow(controller: c),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    _sectionTitle('Applications'),
                    AppUsageList(gateway: gateway, compact: true),
                  ],
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}

class _LegendRow extends StatelessWidget {
  const _LegendRow(this.label, this.value, this.color);
  final String label;
  final String value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Container(
            width: 9,
            height: 9,
            decoration: BoxDecoration(color: color, shape: BoxShape.circle)),
        const SizedBox(width: 8),
        Text(label),
        const Spacer(),
        Text(value, style: const TextStyle(fontWeight: FontWeight.w700)),
      ],
    );
  }
}

class _TotalCard extends StatelessWidget {
  const _TotalCard({required this.label, required this.bytes});
  final String label;
  final int bytes;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(label.toUpperCase(),
                style: TextStyle(
                    fontSize: 10,
                    letterSpacing: 1.4,
                    color: Theme.of(context)
                        .colorScheme
                        .onSurface
                        .withOpacity(0.55))),
            const SizedBox(height: 8),
            Text(formatBytes(bytes),
                style:
                    const TextStyle(fontSize: 22, fontWeight: FontWeight.w700)),
            const Text('while VICTORIA is open',
                style: TextStyle(fontSize: 11)),
          ],
        ),
      ),
    );
  }
}

class _QualityRow extends StatelessWidget {
  const _QualityRow({required this.controller});
  final MonitoringController controller;

  @override
  Widget build(BuildContext context) {
    final q = controller.quality;
    if (q == null || q.isEmpty) {
      return const NotMeasured(
          hint: 'Not measured yet — open Network and tap “Measure now”.');
    }
    Widget cell(String label, double? value, String unit) {
      return Expanded(
        child: Column(
          children: [
            Text(label.toUpperCase(),
                style: TextStyle(
                    fontSize: 10,
                    letterSpacing: 1.4,
                    color: Theme.of(context)
                        .colorScheme
                        .onSurface
                        .withOpacity(0.55))),
            const SizedBox(height: 6),
            Text(
                value == null
                    ? '—'
                    : '${value.toStringAsFixed(value >= 10 ? 0 : 1)} $unit',
                style:
                    const TextStyle(fontSize: 18, fontWeight: FontWeight.w700)),
          ],
        ),
      );
    }

    return Row(
      children: [
        cell('Connect', q.pingMs, 'ms'),
        cell('Jitter', q.jitterMs, 'ms'),
        cell('Loss', q.packetLossPercent, '%'),
      ],
    );
  }
}

// ------------------------------------------------------- App usage list ----
/// Fetches per-app usage exactly once per mount and renders the honest
/// capability state (supported / permission-required / restricted / unsupported).
class AppUsageList extends StatefulWidget {
  const AppUsageList({super.key, required this.gateway, this.compact = false});

  final VictoriaPlatformGateway gateway;
  final bool compact;

  @override
  State<AppUsageList> createState() => _AppUsageListState();
}

class _AppUsageListState extends State<AppUsageList> {
  late Future<CapabilityResult<List<AppUsageInfo>>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.gateway.appUsage();
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<CapabilityResult<List<AppUsageInfo>>>(
      future: _future,
      builder: (context, snap) {
        if (!snap.hasData) {
          return const Padding(
            padding: EdgeInsets.symmetric(vertical: 16),
            child: Center(child: CircularProgressIndicator()),
          );
        }
        final result = snap.data!;
        switch (result.kind) {
          case CapabilityKind.supported:
            final apps = result.value!;
            if (apps.isEmpty) {
              return const NotMeasured(
                  hint: 'No application traffic reported by the OS yet.');
            }
            final shown = widget.compact ? apps.take(3) : apps;
            final maxTotal = apps.fold<int>(
                0, (m, a) => a.totalBytes > m ? a.totalBytes : m);
            return Column(
              children: shown.map((a) {
                return Padding(
                  padding: const EdgeInsets.symmetric(vertical: 9),
                  child: Row(
                    children: [
                      CircleAvatar(
                        radius: 19,
                        child: Text(
                          a.name.isNotEmpty ? a.name[0].toUpperCase() : '?',
                          style: const TextStyle(fontWeight: FontWeight.w700),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Flexible(
                                  child: Text(a.name,
                                      overflow: TextOverflow.ellipsis,
                                      style: const TextStyle(
                                          fontWeight: FontWeight.w600)),
                                ),
                                if (a.isActive) ...[
                                  const SizedBox(width: 8),
                                  const Icon(Icons.circle,
                                      size: 8, color: Colors.green),
                                ],
                              ],
                            ),
                            const SizedBox(height: 5),
                            ClipRRect(
                              borderRadius: BorderRadius.circular(99),
                              child: LinearProgressIndicator(
                                value:
                                    maxTotal > 0 ? a.totalBytes / maxTotal : 0,
                                minHeight: 5,
                              ),
                            ),
                            const SizedBox(height: 4),
                            Text(
                              '↓ ${formatBytes(a.downloadedBytes)} · ↑ ${formatBytes(a.uploadedBytes)}',
                              style: const TextStyle(fontSize: 11),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(width: 10),
                      Text(formatBytes(a.totalBytes),
                          style: const TextStyle(fontWeight: FontWeight.w700)),
                    ],
                  ),
                );
              }).toList(),
            );
          case CapabilityKind.permissionRequired:
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(result.displayReason),
                const SizedBox(height: 10),
                FilledButton(
                  onPressed: () async {
                    await widget.gateway.openPermissionSettings();
                    if (!mounted) return;
                    setState(() {
                      _future = widget.gateway.appUsage();
                    });
                  },
                  child: const Text('Open permission settings'),
                ),
              ],
            );
          case CapabilityKind.restricted:
          case CapabilityKind.unsupported:
            return UnsupportedStateCard(
              title: 'Not available on this platform',
              message: result.displayReason,
            );
        }
      },
    );
  }
}

// ---------------------------------------------------------- Applications ----
class ApplicationsScreen extends StatelessWidget {
  const ApplicationsScreen({super.key, required this.gateway});
  final VictoriaPlatformGateway gateway;

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(18),
      children: [
        _heading(
            'Applications', 'Network use per app — where the OS allows it'),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: AppUsageList(gateway: gateway),
          ),
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------- Usage ----
class UsageScreen extends StatelessWidget {
  const UsageScreen(
      {super.key, required this.controller, required this.gateway});
  final MonitoringController controller;
  final VictoriaPlatformGateway gateway;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final c = controller;
        final total = c.sessionDownloadedBytes + c.sessionUploadedBytes;
        final frac = total > 0 ? c.sessionDownloadedBytes / total : 0.0;
        return ListView(
          padding: const EdgeInsets.all(18),
          children: [
            _heading(
                'Usage', 'Recorded on-device, only while VICTORIA is open'),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  children: [
                    UsageDonut(
                      downloadFraction: frac,
                      centerText: formatBytes(total),
                      centerLabel: 'this session',
                      size: 170,
                    ),
                    const SizedBox(height: 16),
                    _LegendRow(
                        'Download',
                        formatBytes(c.sessionDownloadedBytes),
                        Theme.of(context).colorScheme.primary),
                    const SizedBox(height: 8),
                    _LegendRow('Upload', formatBytes(c.sessionUploadedBytes),
                        Theme.of(context).colorScheme.secondary),
                    if (total == 0) ...[
                      const SizedBox(height: 10),
                      const NotMeasured(
                          hint: 'No OS counter samples yet this session.'),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    _sectionTitle('Applications'),
                    AppUsageList(gateway: gateway),
                  ],
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}

// -------------------------------------------------------------- Network ----
class NetworkScreen extends StatelessWidget {
  const NetworkScreen({super.key, required this.controller});
  final MonitoringController controller;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final c = controller;
        final conn = c.connection;
        final q = c.quality;
        return ListView(
          padding: const EdgeInsets.all(18),
          children: [
            _heading(
                'Network', 'Connection quality — measured only on your tap'),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    _sectionTitle('Connection'),
                    if (conn != null)
                      Text(
                        '${conn.status} · ${conn.kind.name}'
                        '${conn.name != null ? '\n${conn.name}' : ''}'
                        '${conn.linkRateMbps != null ? '\n${formatMbps(conn.linkRateMbps!)} Mb/s link rate' : ''}',
                      )
                    else
                      const NotMeasured(
                          hint: 'No connection data from the OS yet.'),
                    const Divider(height: 24),
                    _sectionTitle('Quality probes'),
                    if (q == null || q.isEmpty)
                      const NotMeasured(
                          hint:
                              'Not measured. Probes run only when you tap below.')
                    else
                      _QualityRow(controller: c),
                    const SizedBox(height: 14),
                    FilledButton.icon(
                      onPressed: c.isMeasuringQuality ? null : c.measureQuality,
                      icon: const Icon(Icons.network_check),
                      label: Text(
                          c.isMeasuringQuality ? 'Measuring…' : 'Measure now'),
                    ),
                    const SizedBox(height: 8),
                    const Text(
                      'TCP connect latency (not ICMP ping). Jitter = std. deviation of connect samples; Loss = failed probes. Nothing is probed automatically.',
                      style: TextStyle(fontSize: 11),
                    ),
                  ],
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}

// ------------------------------------------------------------ Speed test ----
class SpeedTestScreen extends StatelessWidget {
  const SpeedTestScreen({super.key, required this.controller});
  final MonitoringController controller;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final c = controller;
        final result = c.lastSpeedTest;
        final valueText = c.isTesting
            ? formatMbps(c.liveTestMbps)
            : (result == null ? '0.00' : formatMbps(result.downloadMbps));
        final progress = c.isTesting
            ? c.liveTestMbps / 200
            : (result == null ? 0.0 : result.downloadMbps / 200);
        return ListView(
          padding: const EdgeInsets.all(18),
          children: [
            _heading('Speed Test',
                'Runs only when you start it — never automatically'),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  children: [
                    CircularGauge(
                      valueText: valueText,
                      unit: 'Mb/s',
                      label: c.isTesting
                          ? c.liveTestPhase
                          : (result == null ? 'Ready' : 'Download'),
                      color: Theme.of(context).colorScheme.primary,
                      progress: progress,
                      size: 210,
                    ),
                    const SizedBox(height: 18),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        onPressed: c.isTesting ? null : c.runSpeedTest,
                        style: FilledButton.styleFrom(
                          padding: const EdgeInsets.symmetric(vertical: 16),
                        ),
                        child: Text(c.isTesting
                            ? 'Testing…'
                            : (result == null ? 'Start Test' : 'Run Again')),
                      ),
                    ),
                    const SizedBox(height: 10),
                    const Text(
                      'A test transfers real data and runs only after your tap. Latency is TCP connect time, not ICMP ping.',
                      style: TextStyle(fontSize: 11),
                      textAlign: TextAlign.center,
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                    child: _ResultCard(
                        'Download',
                        result == null
                            ? null
                            : '${formatMbps(result.downloadMbps)} Mb/s')),
                const SizedBox(width: 12),
                Expanded(
                    child: _ResultCard(
                        'Upload',
                        result == null
                            ? null
                            : '${formatMbps(result.uploadMbps)} Mb/s')),
                const SizedBox(width: 12),
                Expanded(
                    child: _ResultCard(
                        'Connect',
                        result == null
                            ? null
                            : '${result.pingMs.toStringAsFixed(0)} ms')),
              ],
            ),
            if (c.lastError != null) ...[
              const SizedBox(height: 12),
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text('Last test error: ${c.lastError}'),
                ),
              ),
            ],
          ],
        );
      },
    );
  }
}

class _ResultCard extends StatelessWidget {
  const _ResultCard(this.label, this.value);
  final String label;
  final String? value;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          children: [
            Text(label.toUpperCase(),
                style: TextStyle(
                    fontSize: 10,
                    letterSpacing: 1.3,
                    color: Theme.of(context)
                        .colorScheme
                        .onSurface
                        .withOpacity(0.55))),
            const SizedBox(height: 8),
            if (value != null)
              Text(value!,
                  style: const TextStyle(
                      fontSize: 17, fontWeight: FontWeight.w700))
            else
              const NotMeasured(),
          ],
        ),
      ),
    );
  }
}

// -------------------------------------------------------------- Settings ----
class SettingsScreen extends StatelessWidget {
  const SettingsScreen({
    super.key,
    required this.themeKind,
    required this.onThemeChanged,
  });

  final AppThemeKind themeKind;
  final ValueChanged<AppThemeKind> onThemeChanged;

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(18),
      children: [
        _heading('Settings', 'Appearance and this device'),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _sectionTitle('Theme'),
                const Text('Five colour themes, identical on every platform.'),
                const SizedBox(height: 12),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: VictoriaPalette.all.map((p) {
                    final selected = p.kind == themeKind;
                    return ChoiceChip(
                      label: Text(p.label),
                      selected: selected,
                      onSelected: (_) => onThemeChanged(p.kind),
                    );
                  }).toList(),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 12),
        const Card(
          child: Padding(
            padding: EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Privacy by design',
                    style:
                        TextStyle(fontSize: 15, fontWeight: FontWeight.w700)),
                SizedBox(height: 10),
                Text(
                    '• Background monitoring — never. Monitoring stops when the app closes.'),
                SizedBox(height: 6),
                Text('• Automatic startup — not included.'),
                SizedBox(height: 6),
                Text(
                    '• Telemetry & analytics — none. Nothing leaves this device.'),
                SizedBox(height: 6),
                Text('• Automatic speed tests — never. Tests need your tap.'),
              ],
            ),
          ),
        ),
        const SizedBox(height: 12),
        const Card(
          child: Padding(
            padding: EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('VICTORIA 1.0.0',
                    style:
                        TextStyle(fontSize: 15, fontWeight: FontWeight.w700)),
                SizedBox(height: 6),
                Text(
                    'Flutter UI · Rust core (where profiled) · C#/.NET (Windows) · '
                    'Swift (macOS/iOS) · Kotlin (Android).'),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
