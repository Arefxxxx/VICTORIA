# shared/models — data contracts

Language-neutral shape of the data every platform produces. Each platform maps
these to its own types; fields are never filled with simulated values.

```jsonc
ConnectionSummary {
  interfaceType: "wifi" | "mobile-data" | "ethernet" | "other",
  interfaceName: string | null,        // null when the OS hides it
  status: "connected" | "disconnected" | "unknown",
  linkRateMbps: number | null
}

SpeedSample {            // foreground session only
  downloadMbps: number, uploadMbps: number, timestampMs: number
}

NetworkQuality {
  pingMs: number | null, jitterMs: number | null, packetLossPercent: number | null
}                        // null = not measured / not permitted on this OS

DailyTotals {
  date: "YYYY-MM-DD", downloadedBytes: number, uploadedBytes: number
}

AppUsage {               // only where the OS exposes it (status per interfaces/)
  packageIdOrPath: string, name: string,
  downloadedBytes: number, uploadedBytes: number
}

SpeedTestResult {
  downloadMbps: number, uploadMbps: number, pingMs: number, timestampIso: string,
  platform: "windows" | "macos" | "android" | "ios", buildNumber: string
}
```

## Language bindings

Dart models in `shared/flutter_ui/` mirror these contracts for the UI;
Rust structs in `shared/rust_core/` only for FFI-processed fields;
native DTOs (C#/Swift/Kotlin) exist only at the platform boundary and map to
these shapes — they are not separate model systems.
