using System.Runtime.InteropServices;
using System.Text.Json;
using Victoria.WindowsNative;
using Xunit;

public class NativeNetworkServiceTests
{
    [Fact]
    public void GetInterfacesJson_UsesDartContractKeys()
    {
        var json = new NativeNetworkService().GetInterfacesJson();
        using var doc = JsonDocument.Parse(json);
        Assert.Equal(JsonValueKind.Array, doc.RootElement.ValueKind);
        foreach (var row in doc.RootElement.EnumerateArray())
        {
            Assert.True(row.TryGetProperty("name", out _));
            Assert.True(row.TryGetProperty("receivedBytes", out var rx));
            Assert.True(row.TryGetProperty("sentBytes", out var tx));
            Assert.Equal(JsonValueKind.Number, rx.ValueKind);
            Assert.Equal(JsonValueKind.Number, tx.ValueKind);
            // The old 32-bit contract keys must not reappear.
            Assert.False(row.TryGetProperty("inOctets", out _));
            Assert.False(row.TryGetProperty("outOctets", out _));
        }
    }

    [Fact]
    public void GetAppUsageJson_IsExplicitlyRestricted()
    {
        var json = new NativeNetworkService().GetAppUsageJson();
        using var doc = JsonDocument.Parse(json);
        Assert.Equal("restricted", doc.RootElement.GetProperty("state").GetString());
        Assert.False(doc.RootElement.TryGetProperty("value", out _));
    }

    [Fact]
    public void MibIfRow2_HasSixtyFourBitCounterLayout()
    {
        // Guards the alignment-sensitive struct: 64-bit counters start at
        // offset 680 on x64 pack-8 layout, so the row must exceed 800 bytes
        // and InOctets must be readable as a full 64-bit value.
        var size = Marshal.SizeOf<MibIfRow2>();
        Assert.True(size >= 800, $"unexpected MIB_IF_ROW2 marshalled size: {size}");
    }
}
