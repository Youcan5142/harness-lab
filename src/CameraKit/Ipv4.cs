using System.Globalization;

namespace CameraKit;

/// <summary>IPv4アドレス。値は32ビットの符号なし整数で持つ。</summary>
public readonly record struct Ipv4(uint Value) : IComparable<Ipv4>
{
    public static Ipv4 Parse(string text)
    {
        if (!TryParse(text, out var ip))
        {
            throw new FormatException($"IPv4アドレスとして読めません: '{text}'");
        }

        return ip;
    }

    public static bool TryParse(string? text, out Ipv4 ip)
    {
        ip = default;
        if (string.IsNullOrWhiteSpace(text))
        {
            return false;
        }

        var parts = text.Split('.');
        if (parts.Length != 4)
        {
            return false;
        }

        uint value = 0;
        foreach (var part in parts)
        {
            if (part.Length is 0 or > 3 || (part.Length > 1 && part[0] == '0'))
            {
                return false;
            }

            if (!byte.TryParse(part, NumberStyles.None, CultureInfo.InvariantCulture, out var octet))
            {
                return false;
            }

            value = (value << 8) | octet;
        }

        ip = new Ipv4(value);
        return true;
    }

    /// <summary>offset 個先のアドレス。0.0.0.0〜255.255.255.255 をはみ出すと例外。</summary>
    public Ipv4 Add(long offset)
    {
        var next = Value + offset;
        if (next is < 0 or > uint.MaxValue)
        {
            throw new OverflowException($"{this} から {offset} 進むとIPv4の範囲を超えます");
        }

        return new Ipv4((uint)next);
    }

    public int CompareTo(Ipv4 other) => Value.CompareTo(other.Value);

    public static bool operator <(Ipv4 left, Ipv4 right) => left.Value < right.Value;

    public static bool operator >(Ipv4 left, Ipv4 right) => left.Value > right.Value;

    public static bool operator <=(Ipv4 left, Ipv4 right) => left.Value <= right.Value;

    public static bool operator >=(Ipv4 left, Ipv4 right) => left.Value >= right.Value;

    public override string ToString() =>
        string.Create(CultureInfo.InvariantCulture, $"{Value >> 24}.{(Value >> 16) & 0xFF}.{(Value >> 8) & 0xFF}.{Value & 0xFF}");
}
