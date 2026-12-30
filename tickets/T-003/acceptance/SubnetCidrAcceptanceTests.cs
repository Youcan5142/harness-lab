// このファイルは T-003 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
namespace CameraKit.Tests.Acceptance;

[Trait("Category", "Acceptance")]
[Trait("Ticket", "T-003")]
public class SubnetCidrAcceptanceTests
{
    [Fact]
    public void AC1_formats_as_cidr()
    {
        Assert.Equal("10.20.0.0/16", Subnet.Parse("10.20.30.40/16").ToString());
    }
}
