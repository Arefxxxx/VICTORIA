import 'dart:math' as math;

import 'package:flutter/material.dart';

/// Circular speed gauge. [progress] is 0..1 of the display scale; the caller
/// owns the scale choice (e.g. download /200, upload /100).
class CircularGauge extends StatelessWidget {
  const CircularGauge({
    super.key,
    required this.valueText,
    required this.unit,
    required this.label,
    required this.color,
    required this.progress,
    this.size = 132,
  });

  final String valueText;
  final String unit;
  final String label;
  final Color color;
  final double progress;
  final double size;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Semantics(
      container: true,
      excludeSemantics: true,
      label: '$label: $valueText $unit',
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          SizedBox(
            width: size,
            height: size,
            child: Stack(
              alignment: Alignment.center,
              children: [
                SizedBox(
                  width: size,
                  height: size,
                  child: CircularProgressIndicator(
                    value: progress.clamp(0.0, 1.0),
                    strokeWidth: 9,
                    color: color,
                    backgroundColor: scheme.onSurface.withOpacity(0.08),
                    strokeCap: StrokeCap.round,
                  ),
                ),
                Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(valueText,
                        style: const TextStyle(
                            fontSize: 23, fontWeight: FontWeight.w700)),
                    Text(unit,
                        style: TextStyle(
                            fontSize: 11,
                            color: scheme.onSurface.withOpacity(0.6))),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 8,
                height: 8,
                decoration: BoxDecoration(color: color, shape: BoxShape.circle),
              ),
              const SizedBox(width: 7),
              Text(label, style: const TextStyle(fontWeight: FontWeight.w600)),
            ],
          ),
        ],
      ),
    );
  }
}

/// Two-segment donut (download/upload). No line charts anywhere in VICTORIA.
class UsageDonut extends StatelessWidget {
  const UsageDonut({
    super.key,
    required this.downloadFraction,
    required this.centerText,
    required this.centerLabel,
    this.size = 150,
  });

  final double downloadFraction; // 0..1
  final String centerText;
  final String centerLabel;
  final double size;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return SizedBox(
      width: size,
      height: size,
      child: Stack(
        alignment: Alignment.center,
        children: [
          CustomPaint(
            size: Size.square(size),
            painter: _DonutPainter(
              downloadFraction: downloadFraction.clamp(0.0, 1.0),
              downloadColor: scheme.primary,
              uploadColor: scheme.secondary,
              trackColor: scheme.onSurface.withOpacity(0.08),
            ),
          ),
          Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(centerText,
                  style: const TextStyle(
                      fontSize: 19, fontWeight: FontWeight.w700)),
              Text(centerLabel,
                  style: TextStyle(
                      fontSize: 11, color: scheme.onSurface.withOpacity(0.6))),
            ],
          ),
        ],
      ),
    );
  }
}

class _DonutPainter extends CustomPainter {
  _DonutPainter({
    required this.downloadFraction,
    required this.downloadColor,
    required this.uploadColor,
    required this.trackColor,
  });

  final double downloadFraction;
  final Color downloadColor;
  final Color uploadColor;
  final Color trackColor;

  @override
  void paint(Canvas canvas, Size size) {
    const stroke = 14.0;
    final rect = Offset.zero & size;
    final inset = stroke / 2;
    final arcRect = rect.deflate(inset);
    final track = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..color = trackColor;
    canvas.drawArc(arcRect, 0, math.pi * 2, false, track);

    const gap = 0.035;
    final dlPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..color = downloadColor;
    final ulPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..color = uploadColor;

    final dlSweep = math.max(0.0, downloadFraction - gap);
    canvas.drawArc(
        arcRect, -math.pi / 2, dlSweep * math.pi * 2, false, dlPaint);
    final ulSweep = math.max(0.0, (1 - downloadFraction) - gap);
    canvas.drawArc(
      arcRect,
      -math.pi / 2 + downloadFraction * math.pi * 2,
      ulSweep * math.pi * 2,
      false,
      ulPaint,
    );
  }

  @override
  bool shouldRepaint(covariant _DonutPainter old) =>
      old.downloadFraction != downloadFraction ||
      old.downloadColor != downloadColor ||
      old.uploadColor != uploadColor;
}

/// Honest unavailable state for Restricted/Unsupported capabilities.
class UnsupportedStateCard extends StatelessWidget {
  const UnsupportedStateCard({
    super.key,
    required this.title,
    required this.message,
  });

  final String title;
  final String message;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Icon(Icons.lock_outline,
                size: 34, color: scheme.onSurface.withOpacity(0.55)),
            const SizedBox(height: 12),
            Text(title,
                style:
                    const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
                textAlign: TextAlign.center),
            const SizedBox(height: 8),
            Text(message,
                textAlign: TextAlign.center,
                style: TextStyle(
                    color: scheme.onSurface.withOpacity(0.65), height: 1.5)),
          ],
        ),
      ),
    );
  }
}

/// Shown in place of a metric the OS has not provided. Never a fake number.
class NotMeasured extends StatelessWidget {
  const NotMeasured({super.key, this.hint = 'Not measured yet'});

  final String hint;

  @override
  Widget build(BuildContext context) {
    final muted = Theme.of(context).colorScheme.onSurface.withOpacity(0.55);
    return Text(hint, style: TextStyle(color: muted));
  }
}
