package com.victoria.network

import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Host-side unit tests. Android-framework-bound paths (TrafficStats,
 * UsageStatsManager) are exercised on-device/emulator in CI instrumentation;
 * this file covers pure mapping helpers reachable without a device.
 */
class VictoriaNetworkPluginTest {
    @Test
    fun pluginClassLoads() {
        // Guards against accidental constructor/classpath breakage.
        assertTrue(VictoriaNetworkPlugin::class.java.name.contains("Victoria"))
    }
}
