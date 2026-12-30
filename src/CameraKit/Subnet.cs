using System.Globalization;

namespace CameraKit;

/// <summary>IPv4サブネット（例: 192.168.0.0/24）。</summary>
public sealed record Subnet
{
    private Subnet(Ipv4 network, int prefixLength)
    {
        Network = network;
        PrefixLength = prefixLength;
    }

    public Ipv4 Network { get; }

    public int PrefixLength { get; }

    public uint Mask => PrefixLength == 0 ? 0u : uint.MaxValue << (32 - PrefixLength);

    public Ipv4 Broadcast => new(Network.Value | ~Mask);

    /// <summary>機器に割り当てられる最初のアドレス。/31と/32は全アドレスが使える（RFC 3021）。</summary>
    public Ipv4 FirstUsable => PrefixLength >= 31 ? Network : Network.Add(1);

    /// <summary>機器に割り当てられる最後のアドレス。</summary>
    public Ipv4 LastUsable => PrefixLength >= 31 ? Broadcast : Broadcast.Add(-1);

    public long UsableCount => (long)LastUsable.Value - FirstUsable.Value + 1;

    public static Subnet Parse(string cidr)
    {
        ArgumentNullException.ThrowIfNull(cidr);
        var slash = cidr.IndexOf('/', StringComparison.Ordinal);
        if (slash < 0)
        {
            throw new FormatException($"'/プレフィックス長' がありません: '{cidr}'");
        }

        var ip = Ipv4.Parse(cidr[..slash]);
        if (!int.TryParse(cidr[(slash + 1)..], NumberStyles.None, CultureInfo.InvariantCulture, out var prefix) || prefix > 32)
        {
            throw new FormatException($"プレフィックス長は0〜32です: '{cidr}'");
        }

        return Create(ip, prefix);
    }

    /// <summary>ホスト部が入っていても、ネットワークアドレスにそろえて作る。</summary>
    public static Subnet Create(Ipv4 anyAddressInSubnet, int prefixLength)
    {
        ArgumentOutOfRangeException.ThrowIfNegative(prefixLength);
        ArgumentOutOfRangeException.ThrowIfGreaterThan(prefixLength, 32);
        var mask = prefixLength == 0 ? 0u : uint.MaxValue << (32 - prefixLength);
        return new Subnet(new Ipv4(anyAddressInSubnet.Value & mask), prefixLength);
    }

    public bool Contains(Ipv4 ip) => (ip.Value & Mask) == Network.Value;

    /// <summary>ネットワークアドレス・ブロードキャストを除いた、割り当てに使えるアドレスか。</summary>
    public bool IsUsable(Ipv4 ip) => ip >= FirstUsable && ip <= LastUsable;

    public override string ToString() => $"{Network}/{PrefixLength}";
}
