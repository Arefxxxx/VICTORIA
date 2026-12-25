using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text.Json;

namespace Victoria.WindowsNative;

/// <summary>NET_LUID: 64-bit locally-unique interface identifier.</summary>
[StructLayout(LayoutKind.Sequential)]
public struct NetLuid
{
    public ulong Value;
}

/// <summary>
/// MIB_IF_ROW2 (Iphlpapi.h) — 64-bit counters. Field order/alignment is
/// load-bearing: Guid(16) + Luid(8) = 24, Alias 33 WCHARs (66) -> 90,
/// Description 257 WCHARs (514) -> 604, PhysicalAddressLength(4) -> 608,
/// PhysicalAddress[32] -> 640, then seven ULONGs -> 668, IPv6IfIndex -> 672,
/// Version+Reserved (2+2) -> 676, padding to 8-byte alignment -> 680 where
/// the 64-bit speeds/counters begin. Marshal supplies pack-8 padding.
/// </summary>
[StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
public struct MibIfRow2
{
    public Guid InterfaceGuid;
    public NetLuid InterfaceLuid;
    [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 33)]
    public string Alias;
    [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 257)]
    public string Description;
    public uint PhysicalAddressLength;
    [MarshalAs(UnmanagedType.ByValArray, SizeConst = 32)]
    public byte[] PhysicalAddress;
    public uint MaximumTransmissionUnit;
    public uint InterfaceType;
    public uint TunnelType;
    public uint MediaType;
    public uint PhysicalMediaType;
    public uint AccessType;
    public uint DirectionType;
    public uint IPv6InterfaceIndex;
    public ushort Version;
    public ushort Reserved0;
    public ulong ReceiveLinkSpeed;
    public ulong SendLinkSpeed;
    public ulong InOctets;
    public ulong InUcastPkts;
    public ulong InMulticastPkts;
    public ulong InBroadcastPkts;
    public ulong InDiscards;
    public ulong InErrors;
    public ulong InUnknownProtos;
    public ulong OutOctets;
    public ulong OutUcastPkts;
    public ulong OutMulticastPkts;
    public ulong OutBroadcastPkts;
    public ulong OutDiscards;
    public ulong OutErrors;
    public ulong OutUnknownProtos;
    public ulong OutLinkSpeed;
}

[ComVisible(true)]
[Guid("B41D8E52-3C7A-4F09-A6E1-9D2C5407BE18")]
[ProgId("Victoria.WindowsNative.NetworkService")]
[ClassInterface(ClassInterfaceType.None)]
public sealed class NativeNetworkService : INativeNetworkService
{
    [DllImport("iphlpapi.dll", SetLastError = true)]
    private static extern uint GetIfTable2(out IntPtr pIfTable);

    [DllImport("iphlpapi.dll", SetLastError = true)]
    private static extern void FreeMibTable(IntPtr pTable);

    public string GetInterfacesJson()
    {
        var result = new List<object>();
        var rc = GetIfTable2(out var table);
        if (rc != 0)
        {
            throw new InvalidOperationException($"GetIfTable2 failed (rc={rc})");
        }
        try
        {
            var count = (int)Marshal.PtrToStructure<uint>(table);
            var rowSize = Marshal.SizeOf<MibIfRow2>();
            var offset = Marshal.SizeOf<uint>();
            for (var i = 0; i < count; i++)
            {
                var row = Marshal.PtrToStructure<MibIfRow2>(table + offset + i * rowSize);
                result.Add(new
                {
                    name = string.IsNullOrWhiteSpace(row.Alias) ? row.Description : row.Alias,
                    type = row.InterfaceType,
                    // Keys MUST match the Dart gateway contract exactly.
                    receivedBytes = row.InOctets,
                    sentBytes = row.OutOctets,
                });
            }
        }
        finally
        {
            FreeMibTable(table);
        }
        return JsonSerializer.Serialize(result);
    }

    public string GetAppUsageJson()
    {
        // Accurate per-process byte accounting on Windows requires an ETW
        // trace session (typically elevated) — not enabled in VICTORIA.
        // TCP connection counts are not bandwidth and are never reported
        // as downloaded/uploaded bytes.
        return JsonSerializer.Serialize(new Dictionary<string, object>
        {
            ["state"] = "restricted",
            ["reason"] = "Windows per-application byte accounting requires an elevated ETW session and is not enabled in this build.",
        });
    }
}
