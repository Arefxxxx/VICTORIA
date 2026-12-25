using System;
using System.Runtime.InteropServices;

namespace Victoria.WindowsNative;

/// <summary>
/// COM-visible surface consumed by the Flutter Windows runner's C++ plugin
/// bridge and marshalled to Dart as JSON over the `victoria/network` channel.
/// All values come from real Windows APIs — nothing is estimated here.
/// </summary>
[ComImport]
[Guid("7F3A2B14-9E4D-4C1A-8B5E-2D6A91F0C3B7")]
[InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
public interface INativeNetworkService
{
    /// JSON array: [{name, receivedBytes, sentBytes}] (64-bit counters)
    /// via GetIfTable2 / MIB_IF_ROW2 (IP Helper).
    string GetInterfacesJson();

    /// Per-application byte accounting on Windows requires an elevated ETW
    /// session and is NOT enabled. Returns a JSON capability object:
    /// {"state":"restricted","reason":"..."} — connection counts are never
    /// reported as downloaded/uploaded bytes.
    string GetAppUsageJson();
}
