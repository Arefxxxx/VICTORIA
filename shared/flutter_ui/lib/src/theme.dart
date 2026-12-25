import 'package:flutter/material.dart';

/// The five VICTORIA colour themes (shared across all platforms).
enum AppThemeKind { blue, red, white, black, green }

class VictoriaPalette {
  const VictoriaPalette({
    required this.kind,
    required this.label,
    required this.brightness,
    required this.background,
    required this.surface,
    required this.onSurface,
    required this.muted,
    required this.accent,
    required this.accent2,
  });

  final AppThemeKind kind;
  final String label;
  final Brightness brightness;
  final Color background;
  final Color surface;
  final Color onSurface;
  final Color muted;
  final Color accent; // download
  final Color accent2; // upload

  static const blue = VictoriaPalette(
    kind: AppThemeKind.blue,
    label: 'Blue',
    brightness: Brightness.dark,
    background: Color(0xFF0A1A2F),
    surface: Color(0xFF10233C),
    onSurface: Color(0xFFEAF2FB),
    muted: Color(0xFF92AAC2),
    accent: Color(0xFF10C98D),
    accent2: Color(0xFF4DA3FF),
  );

  static const red = VictoriaPalette(
    kind: AppThemeKind.red,
    label: 'Red',
    brightness: Brightness.dark,
    background: Color(0xFF210A10),
    surface: Color(0xFF2E1118),
    onSurface: Color(0xFFFBEDEF),
    muted: Color(0xFFC79CA6),
    accent: Color(0xFF10C98D),
    accent2: Color(0xFF4DA3FF),
  );

  static const white = VictoriaPalette(
    kind: AppThemeKind.white,
    label: 'White',
    brightness: Brightness.light,
    background: Color(0xFFF4F7FA),
    surface: Color(0xFFFFFFFF),
    onSurface: Color(0xFF14202E),
    muted: Color(0xFF5D7085),
    accent: Color(0xFF0DA678),
    accent2: Color(0xFF3B82F6),
  );

  static const black = VictoriaPalette(
    kind: AppThemeKind.black,
    label: 'Black',
    brightness: Brightness.dark,
    background: Color(0xFF0B0B0D),
    surface: Color(0xFF151518),
    onSurface: Color(0xFFF4F4F5),
    muted: Color(0xFFA2A2AB),
    accent: Color(0xFF10C98D),
    accent2: Color(0xFF4DA3FF),
  );

  static const green = VictoriaPalette(
    kind: AppThemeKind.green,
    label: 'Green',
    brightness: Brightness.dark,
    background: Color(0xFF081B12),
    surface: Color(0xFF0D281A),
    onSurface: Color(0xFFEAF7F0),
    muted: Color(0xFF96BBA7),
    accent: Color(0xFF10C98D),
    accent2: Color(0xFF4DA3FF),
  );

  static const all = <VictoriaPalette>[blue, red, white, black, green];

  static VictoriaPalette of(AppThemeKind kind) =>
      all.firstWhere((p) => p.kind == kind);
}

ThemeData buildVictoriaTheme(VictoriaPalette p) {
  final scheme = ColorScheme.fromSeed(
    seedColor: p.accent,
    brightness: p.brightness,
    secondary: p.accent2,
  ).copyWith(
    surface: p.surface,
    onSurface: p.onSurface,
    primary: p.accent,
    secondary: p.accent2,
  );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: p.background,
    cardColor: p.surface,
    dividerColor: p.onSurface.withOpacity(0.08),
    textTheme: ThemeData(brightness: p.brightness).textTheme.apply(
          bodyColor: p.onSurface,
          displayColor: p.onSurface,
        ),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: p.surface,
      indicatorColor: p.accent.withOpacity(0.16),
    ),
    navigationRailTheme: NavigationRailThemeData(
      backgroundColor: p.background,
      selectedIconTheme: IconThemeData(color: p.accent),
      indicatorColor: p.accent.withOpacity(0.16),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: p.accent,
        foregroundColor: const Color(0xFF04150D),
      ),
    ),
  );
}
