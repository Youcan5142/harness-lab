// このファイルは T-002 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
namespace CameraKit.Tests.Acceptance;

[Trait("Category", "Acceptance")]
[Trait("Ticket", "T-002")]
public class CameraNamesAcceptanceTests
{
    [Fact]
    public void AC1_returns_prefix_and_zero_padded_numbers()
    {
        Assert.Equal(new[] { "CAM-008", "CAM-009", "CAM-010" }, CameraNames.Sequence("CAM", 8, 3));
    }

    [Fact]
    public void AC3_rejects_numbers_that_do_not_fit_digits()
    {
        Assert.Throws<ArgumentOutOfRangeException>(() => CameraNames.Sequence("CAM", 998, 3, digits: 3));
    }

    [Fact]
    public void AC4_rejects_non_positive_count()
    {
        Assert.Throws<ArgumentOutOfRangeException>(() => CameraNames.Sequence("CAM", 1, 0));
    }
}
