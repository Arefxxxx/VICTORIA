import 'models.dart';

/// The honesty contract between the shared Dart UI and each platform.
///
/// Every OS fact is one of four states. The UI renders each distinctly and
/// must never fabricate a value for the non-supported states.
enum CapabilityKind { supported, permissionRequired, restricted, unsupported }

class CapabilityResult<T> {
  const CapabilityResult._(this.kind,
      {this.value, this.reason, this.permission});

  const CapabilityResult.supported(T value)
      : this._(CapabilityKind.supported, value: value);

  const CapabilityResult.permissionRequired({
    required String permission,
    required String reason,
  }) : this._(
          CapabilityKind.permissionRequired,
          permission: permission,
          reason: reason,
        );

  const CapabilityResult.restricted(String reason)
      : this._(CapabilityKind.restricted, reason: reason);

  const CapabilityResult.unsupported(String reason)
      : this._(CapabilityKind.unsupported, reason: reason);

  final CapabilityKind kind;
  final T? value;
  final String? reason;
  final String? permission;

  bool get isSupported => kind == CapabilityKind.supported;

  /// Message suitable for an honest unavailable-state card.
  String get displayReason {
    switch (kind) {
      case CapabilityKind.supported:
        return '';
      case CapabilityKind.permissionRequired:
        return '$reason (permission required: $permission)';
      case CapabilityKind.restricted:
        return reason ?? 'Restricted by the operating system.';
      case CapabilityKind.unsupported:
        return reason ?? 'Not available on this platform.';
    }
  }
}

/// Implemented once per platform (C# .NET / Swift / Kotlin / Swift) behind a
/// Flutter platform channel. The shared UI depends only on this interface.
abstract interface class VictoriaPlatformGateway {
  Future<CapabilityResult<ConnectionSummary>> connectionSummary();

  /// Cumulative byte counters per interface (or one device aggregate where
  /// the OS only exposes that — the native side decides and names it).
  Future<CapabilityResult<List<InterfaceCounters>>> interfaceCounters();

  /// Per-application usage. Android: PermissionRequired until Usage Access is
  /// granted. iOS: Unsupported. Windows/macOS: connection ownership where the
  /// OS exposes it (bytes may be unavailable — see native docs).
  Future<CapabilityResult<List<AppUsageInfo>>> appUsage();

  /// Opens the OS settings screen for the relevant permission, if any.
  Future<CapabilityResult<bool>> openPermissionSettings();

  /// Native monitoring lifecycle hooks. Implementations must start OS
  /// observation on [startNativeMonitoring] and fully release it in
  /// [stopNativeMonitoring] (called when the app leaves the foreground).
  Future<void> startNativeMonitoring();
  Future<void> stopNativeMonitoring();
}
