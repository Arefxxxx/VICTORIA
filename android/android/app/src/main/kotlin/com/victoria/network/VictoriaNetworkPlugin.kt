package com.victoria.network

import android.app.Activity
import android.app.AppOpsManager
import android.app.usage.UsageEvents
import android.app.usage.UsageStatsManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.net.TrafficStats
import android.os.Build
import android.os.Process
import android.provider.Settings
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.BinaryMessenger
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

/**
 * Android native layer (Kotlin, Android SDK).
 *
 * Counter discipline (fixes the double-count defect):
 * - `getInterfaceCounters` returns ONE row: the device-wide TrafficStats
 *   totals. The Dart controller sums rows, so returning VICTORIA's own UID
 *   row alongside device totals would double-count (device totals already
 *   include this app's traffic). Own-app traffic is reported only through
 *   `getAppUsage`, never through the summed counters.
 *
 * Per-app usage:
 * - Requires the user-granted Usage Access permission (AppOps check).
 *   Without it: PermissionRequired — no bytes are estimated.
 * - Byte totals per UID come from TrafficStats.getUidRx/TxBytes.
 * - "Active" comes from real UsageStatsManager events
 *   (ACTIVITY_RESUMED within the last 2 minutes), not a hardcoded false.
 * - Package visibility: on Android 11+ installed-app enumeration is filtered
 *   by the OS unless QUERY_ALL_PACKAGES is declared. VICTORIA deliberately
 *   does NOT declare it (least privilege); the list may therefore omit
 *   some packages, which mirrors what the OS allows this app to see.
 */
class VictoriaNetworkPlugin(
    private val appContext: Context,
    private val activityProvider: () -> Activity?,
) : MethodChannel.MethodCallHandler {

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            "getConnectionSummary" -> result.success(supported(connectionSummary()))
            "getInterfaceCounters" -> result.success(supported(interfaceCounters()))
            "getAppUsage" -> result.success(appUsage())
            "openPermissionSettings" -> result.success(openUsageAccessSettings())
            // Android has no persistent native monitor to start/stop: all
            // sampling is pull-based from Dart while foreground. Accept the
            // lifecycle hooks as no-ops so the contract is symmetric.
            "startMonitoring" -> result.success(true)
            "stopMonitoring" -> result.success(true)
            else -> result.notImplemented()
        }
    }

    private fun connectionSummary(): Map<String, Any?> {
        val cm = appContext.getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager
        val network = cm.activeNetwork
        val caps = network?.let { cm.getNetworkCapabilities(it) }
        val kind = when {
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true -> "wifi"
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) == true -> "mobile-data"
            caps?.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) == true -> "ethernet"
            else -> "other"
        }
        // SSID requires location permission on modern Android and is
        // deliberately not read here; link speed is exposed without it
        // on most builds (null when unavailable).
        val linkRate: Int? = if (kind == "wifi") wifiLinkSpeedMbps() else null
        return mapOf(
            "kind" to kind,
            "status" to if (network != null) "connected" else "disconnected",
            "name" to null,
            "linkRateMbps" to linkRate,
        )
    }

    @Suppress("DEPRECATION")
    private fun wifiLinkSpeedMbps(): Int? {
        return try {
            val wm = appContext.applicationContext
                .getSystemService(Context.WIFI_SERVICE) as android.net.wifi.WifiManager
            @Suppress("MissingPermission")
            wm.connectionInfo?.linkSpeed?.takeIf { it > 0 }
        } catch (e: Exception) {
            null
        }
    }

    private fun interfaceCounters(): List<Map<String, Any?>> {
        // Device-wide totals ONLY (see class doc): the Dart controller sums
        // rows, so overlapping rows would double-count.
        val rx = TrafficStats.getTotalRxBytes().coerceAtLeast(0L)
        val tx = TrafficStats.getTotalTxBytes().coerceAtLeast(0L)
        return listOf(
            mapOf(
                "name" to "device-total",
                "receivedBytes" to rx,
                "sentBytes" to tx,
            ),
        )
    }

    private fun hasUsageAccess(): Boolean {
        val ops = appContext.getSystemService(Context.APP_OPS_SERVICE) as AppOpsManager
        val mode = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            ops.unsafeCheckOpNoThrow(
                AppOpsManager.OPSTR_GET_USAGE_STATS,
                Process.myUid(),
                appContext.packageName,
            )
        } else {
            @Suppress("DEPRECATION")
            ops.checkOpNoThrow(
                AppOpsManager.OPSTR_GET_USAGE_STATS,
                Process.myUid(),
                appContext.packageName,
            )
        }
        return mode == AppOpsManager.MODE_ALLOWED
    }

    /** Packages with a real ACTIVITY_RESUMED event in the last 2 minutes. */
    private fun recentlyActivePackages(): Set<String> {
        if (!hasUsageAccess()) return emptySet()
        val usm = appContext.getSystemService(Context.USAGE_STATS_SERVICE) as? UsageStatsManager
            ?: return emptySet()
        val now = System.currentTimeMillis()
        val events = usm.queryEvents(now - 120_000L, now) ?: return emptySet()
        val ev = UsageEvents.Event()
        val active = mutableSetOf<String>()
        while (events.hasNextEvent()) {
            events.getNextEvent(ev)
            if (ev.eventType == UsageEvents.Event.ACTIVITY_RESUMED) {
                ev.packageName?.let { active.add(it) }
            }
        }
        return active
    }

    private fun appUsage(): Map<String, Any?> {
        if (!hasUsageAccess()) {
            return mapOf(
                "state" to "permission_required",
                "permission" to "PACKAGE_USAGE_STATS",
                "reason" to "Grant Usage Access in system settings to see per-app usage.",
            )
        }
        val pm = appContext.packageManager
        val installed = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            pm.getInstalledApplications(PackageManager.ApplicationInfoFlags.of(0))
        } else {
            @Suppress("DEPRECATION")
            pm.getInstalledApplications(PackageManager.GET_META_DATA)
        }
        val active = recentlyActivePackages()
        val rows = mutableListOf<Map<String, Any?>>()
        for (info in installed) {
            val rx = TrafficStats.getUidRxBytes(info.uid)
            val tx = TrafficStats.getUidTxBytes(info.uid)
            if (rx == TrafficStats.UNSUPPORTED.toLong() ||
                tx == TrafficStats.UNSUPPORTED.toLong() ||
                (rx <= 0 && tx <= 0)
            ) {
                continue
            }
            val label = info.loadLabel(pm)?.toString() ?: info.packageName
            rows.add(
                mapOf(
                    "id" to info.packageName,
                    "name" to label,
                    "downloadedBytes" to rx.coerceAtLeast(0L),
                    "uploadedBytes" to tx.coerceAtLeast(0L),
                    "isActive" to active.contains(info.packageName),
                ),
            )
        }
        rows.sortByDescending { (it["downloadedBytes"] as Long) + (it["uploadedBytes"] as Long) }
        return supported(rows)
    }

    private fun openUsageAccessSettings(): Map<String, Any?> {
        val activity = activityProvider()
        if (activity == null) {
            return mapOf(
                "state" to "restricted",
                "reason" to "No foreground activity is available to open settings.",
            )
        }
        activity.startActivity(Intent(Settings.ACTION_USAGE_ACCESS_SETTINGS))
        return supported(true)
    }

    private fun supported(value: Any): Map<String, Any?> =
        mapOf("state" to "supported", "value" to value)

    companion object {
        fun registerWith(flutterEngine: FlutterEngine, activityProvider: () -> Activity?) {
            val context = flutterEngine.context.applicationContext
            val plugin = VictoriaNetworkPlugin(context, activityProvider)
            MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "victoria/network")
                .setMethodCallHandler(plugin)
        }

        @Suppress("unused")
        fun registerWith(messenger: BinaryMessenger, context: Context) {
            val plugin = VictoriaNetworkPlugin(context) { null }
            MethodChannel(messenger, "victoria/network").setMethodCallHandler(plugin)
        }
    }
}
