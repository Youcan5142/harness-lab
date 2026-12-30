// このファイルは T-001 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
namespace CameraKit.Tests.Acceptance;

[Trait("Category", "Acceptance")]
[Trait("Ticket", "T-001")]
public class IpPlannerAcceptanceTests
{
    private static readonly Subnet Lan = Subnet.Parse("192.168.10.0/24");

    private static Ipv4 Ip(string text) => Ipv4.Parse(text);

    [Fact]
    public void AC1_returns_consecutive_addresses_from_start()
    {
        var result = IpPlanner.Allocate(Lan, Ip("192.168.10.20"), 3);
        Assert.Equal(new[] { Ip("192.168.10.20"), Ip("192.168.10.21"), Ip("192.168.10.22") }, result);
    }

    [Fact]
    public void AC2_skips_reserved_addresses()
    {
        var reserved = new[] { Ip("192.168.10.21"), Ip("192.168.10.23") };
        var result = IpPlanner.Allocate(Lan, Ip("192.168.10.20"), 3, reserved);
        Assert.Equal(new[] { Ip("192.168.10.20"), Ip("192.168.10.22"), Ip("192.168.10.24") }, result);
    }

    [Fact]
    public void AC3_never_returns_network_address()
    {
        var result = IpPlanner.Allocate(Lan, Ip("192.168.10.0"), 2);
        Assert.Equal(new[] { Ip("192.168.10.1"), Ip("192.168.10.2") }, result);
    }

    [Fact]
    public void AC3_never_returns_broadcast_address()
    {
        var ex = Assert.Throws<InvalidOperationException>(() => IpPlanner.Allocate(Lan, Ip("192.168.10.253"), 3));
        Assert.DoesNotContain("192.168.10.255", ex.Message, StringComparison.Ordinal);
        Assert.Equal(new[] { Ip("192.168.10.253"), Ip("192.168.10.254") }, IpPlanner.Allocate(Lan, Ip("192.168.10.253"), 2));
    }

    [Fact]
    public void AC4_throws_with_needed_and_available_counts_when_not_enough()
    {
        var reserved = new[] { Ip("192.168.10.251") };
        var ex = Assert.Throws<InvalidOperationException>(() => IpPlanner.Allocate(Lan, Ip("192.168.10.250"), 5, reserved));
        Assert.Contains("必要数 5", ex.Message, StringComparison.Ordinal);
        Assert.Contains("空き数 4", ex.Message, StringComparison.Ordinal);
    }

    [Fact]
    public void AC5_throws_when_start_is_outside_subnet()
    {
        Assert.Throws<ArgumentException>(() => IpPlanner.Allocate(Lan, Ip("192.168.11.1"), 1));
    }

    [Theory]
    [InlineData(0)]
    [InlineData(-1)]
    public void AC6_throws_when_count_is_not_positive(int count)
    {
        Assert.Throws<ArgumentOutOfRangeException>(() => IpPlanner.Allocate(Lan, Ip("192.168.10.1"), count));
    }
}
