# android/app/src/main/kotlin — Kotlin (Android SDK)

Android native layer in **Kotlin**: ConnectivityManager/NetworkCapabilities,
TrafficStats, the Usage Access permission flow + UsageStatsManager, and the
foreground-only sampler — all behind the contracts in
`shared/interfaces/`. JNI glue to the Rust core belongs here only if a
profiled hotspot justifies it.

Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
