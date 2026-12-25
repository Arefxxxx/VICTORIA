# ios/App/NativeModule — Swift (iOS SDK)

iOS native layer in **Swift (iOS SDK)**: `NWPathMonitor` path/interface
facts and foreground ping/sampling, exposed to Dart over the Flutter plugin
channel. Per-app usage is intentionally **Unsupported** on iOS (no such API);
interface detail is entitlement-limited. May link the Rust core static
library for profiled hotspots only.

Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
