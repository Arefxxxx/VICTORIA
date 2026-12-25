# windows/src/native_dotnet — C# (.NET)

Windows native layer in **C# on .NET 8**, using Windows Native APIs
(IP Helper tables, interface/process traffic statistics, session events).
Exposed to the Flutter shell through a COM-visible interface; may P/Invoke
the Rust core (`shared/rust_core`) for profiled hotspots only.

Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
