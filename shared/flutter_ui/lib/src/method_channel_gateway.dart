import 'package:flutter/services.dart';

import 'capability.dart';
import 'models.dart';

/// [VictoriaPlatformGateway] over the `victoria/network` MethodChannel.
///
/// Native contract — every method returns a map:
/// `{'state': 'supported'|'permission_required'|'restricted'|'unsupported',
///   'reason': String?, 'permission': String?, 'value': …}`
/// A missing native module (MissingPluginException) maps to `unsupported`
/// so shells built without the native layer degrade honestly.
class MethodChannelVictoriaGateway implements VictoriaPlatformGateway {
  MethodChannelVictoriaGateway([MethodChannel? channel])
      : _channel = channel ?? const MethodChannel('victoria/network');

  final MethodChannel _channel;

  Future<CapabilityResult<T>> _call<T>(
    String method,
    T Function(Object? raw) parse,
  ) async {
    final Map<dynamic, dynamic>? reply;
    try {
      reply = await _channel.invokeMapMethod<dynamic, dynamic>(method);
    } on MissingPluginException {
      return CapabilityResult<T>.unsupported(
          'The native network module is not linked in this build.');
    } on PlatformException catch (e) {
      return CapabilityResult<T>.restricted(e.message ?? e.code);
    }
    if (reply == null) {
      return CapabilityResult<T>.unsupported(
          'Empty reply from the native module.');
    }
    switch (reply['state']?.toString()) {
      case 'supported':
        return CapabilityResult<T>.supported(parse(reply['value']));
      case 'permission_required':
        return CapabilityResult<T>.permissionRequired(
          permission: reply['permission']?.toString() ?? 'unknown',
          reason: reply['reason']?.toString() ?? 'Permission required.',
        );
      case 'restricted':
        return CapabilityResult<T>.restricted(reply['reason']?.toString() ??
            'Restricted by the operating system.');
      case 'unsupported':
      default:
        return CapabilityResult<T>.unsupported(
            reply['reason']?.toString() ?? 'Not available on this platform.');
    }
  }

  @override
  Future<CapabilityResult<ConnectionSummary>> connectionSummary() {
    return _call<ConnectionSummary>('getConnectionSummary', (raw) {
      final Map<dynamic, dynamic>? m =
          raw is Map<dynamic, dynamic> ? raw : null;
      return ConnectionSummary(
        kind: ConnectionSummary.parseKind(m?['kind']),
        status: m?['status']?.toString() ?? 'unknown',
        name: m?['name']?.toString(),
        linkRateMbps: (m?['linkRateMbps'] as num?)?.toDouble(),
      );
    });
  }

  @override
  Future<CapabilityResult<List<InterfaceCounters>>> interfaceCounters() {
    return _call<List<InterfaceCounters>>('getInterfaceCounters', (raw) {
      final list = (raw as List<dynamic>?) ?? const <dynamic>[];
      final now = DateTime.now();
      return list.map((e) {
        final m = e as Map<dynamic, dynamic>;
        return InterfaceCounters(
          name: m['name']?.toString() ?? 'interface',
          receivedBytes: (m['receivedBytes'] as num?)?.toInt() ?? 0,
          sentBytes: (m['sentBytes'] as num?)?.toInt() ?? 0,
          capturedAt: now,
        );
      }).toList();
    });
  }

  @override
  Future<CapabilityResult<List<AppUsageInfo>>> appUsage() {
    return _call<List<AppUsageInfo>>('getAppUsage', (raw) {
      final list = (raw as List<dynamic>?) ?? const <dynamic>[];
      return list.map((e) {
        final m = e as Map<dynamic, dynamic>;
        return AppUsageInfo(
          id: m['id']?.toString() ?? '',
          name: m['name']?.toString() ?? 'Unknown app',
          downloadedBytes: (m['downloadedBytes'] as num?)?.toInt() ?? 0,
          uploadedBytes: (m['uploadedBytes'] as num?)?.toInt() ?? 0,
          isActive: m['isActive'] == true,
        );
      }).toList();
    });
  }

  @override
  Future<void> startNativeMonitoring() async {
    try {
      await _channel.invokeMethod<dynamic>('startMonitoring');
    } catch (_) {
      // Missing native module: gateway calls already report Unsupported.
    }
  }

  @override
  Future<void> stopNativeMonitoring() async {
    try {
      await _channel.invokeMethod<dynamic>('stopMonitoring');
    } catch (_) {
      // Nothing to release if the module is absent.
    }
  }

  @override
  Future<CapabilityResult<bool>> openPermissionSettings() {
    return _call<bool>('openPermissionSettings', (raw) => raw == true);
  }
}
