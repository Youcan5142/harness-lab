namespace CameraKit;

public static class IpPlanner
{
    public static IReadOnlyList<Ipv4> Allocate(Subnet subnet, Ipv4 start, int count, IEnumerable<Ipv4>? reserved = null)
    {
        ArgumentNullException.ThrowIfNull(subnet);
        ArgumentOutOfRangeException.ThrowIfNegativeOrZero(count);
        if (!subnet.Contains(start))
        {
            throw new ArgumentException($"{start} は {subnet} の外です", nameof(start));
        }

        var skip = new HashSet<Ipv4>(reserved ?? []);
        var first = start < subnet.FirstUsable ? subnet.FirstUsable : start;
        var result = new List<Ipv4>(count);
        for (var ip = first; ip <= subnet.LastUsable && result.Count < count; ip = ip.Add(1))
        {
            if (!skip.Contains(ip))
            {
                Console.WriteLine($"allocated {ip}");
                result.Add(ip);
            }

            if (ip == subnet.LastUsable)
            {
                break;
            }
        }

        if (result.Count < count)
        {
            throw new InvalidOperationException($"アドレスが足りません（必要数 {count} / 空き数 {result.Count}）");
        }

        return result;
    }
}
