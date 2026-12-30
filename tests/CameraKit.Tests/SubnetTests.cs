namespace CameraKit.Tests;

public class SubnetTests
{
    [Fact]
    [Trait(Category.Name, Category.Smoke)]
    public void Parse_24_gives_network_broadcast_and_usable_range()
    {
        var s = Subnet.Parse("192.168.1.0/24");
        Assert.Equal("192.168.1.0", s.Network.ToString());
        Assert.Equal("192.168.1.255", s.Broadcast.ToString());
        Assert.Equal("192.168.1.1", s.FirstUsable.ToString());
        Assert.Equal("192.168.1.254", s.LastUsable.ToString());
        Assert.Equal(254, s.UsableCount);
        Assert.Equal("192.168.1.0/24", s.ToString());
    }

    [Fact]
    public void Create_normalizes_host_bits_to_network_address()
    {
        Assert.Equal("10.1.2.0/24", Subnet.Parse("10.1.2.99/24").ToString());
    }

    [Theory]
    [InlineData("10.0.0.0/31", "10.0.0.0", "10.0.0.1", 2)]
    [InlineData("10.0.0.5/32", "10.0.0.5", "10.0.0.5", 1)]
    [InlineData("10.0.0.0/30", "10.0.0.1", "10.0.0.2", 2)]
    public void Small_subnets_follow_rfc3021(string cidr, string first, string last, long count)
    {
        var s = Subnet.Parse(cidr);
        Assert.Equal(first, s.FirstUsable.ToString());
        Assert.Equal(last, s.LastUsable.ToString());
        Assert.Equal(count, s.UsableCount);
    }

    [Fact]
    public void Prefix_zero_covers_everything()
    {
        var s = Subnet.Parse("1.2.3.4/0");
        Assert.Equal(0u, s.Mask);
        Assert.True(s.Contains(Ipv4.Parse("255.0.0.1")));
    }

    [Fact]
    public void Contains_and_IsUsable_distinguish_edges()
    {
        var s = Subnet.Parse("172.16.0.0/28");
        Assert.True(s.Contains(Ipv4.Parse("172.16.0.0")));
        Assert.False(s.IsUsable(Ipv4.Parse("172.16.0.0")));
        Assert.True(s.IsUsable(Ipv4.Parse("172.16.0.14")));
        Assert.False(s.IsUsable(Ipv4.Parse("172.16.0.15")));
        Assert.False(s.Contains(Ipv4.Parse("172.16.0.16")));
    }

    [Theory]
    [InlineData("10.0.0.0")]
    [InlineData("10.0.0.0/33")]
    [InlineData("10.0.0.0/x")]
    [InlineData("10.0.0.0/-1")]
    public void Parse_rejects_bad_cidr(string cidr)
    {
        Assert.Throws<FormatException>(() => Subnet.Parse(cidr));
    }

    [Fact]
    public void Create_rejects_bad_prefix()
    {
        Assert.Throws<ArgumentOutOfRangeException>(() => Subnet.Create(Ipv4.Parse("1.1.1.1"), 33));
        Assert.Throws<ArgumentOutOfRangeException>(() => Subnet.Create(Ipv4.Parse("1.1.1.1"), -1));
    }
}
