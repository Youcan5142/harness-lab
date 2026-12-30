import { fetchSubnet } from "./api";

describe("fetchSubnet", () => {
  it("CIDRをURLエンコードして送る", async () => {
    let called = "";
    await fetchSubnet("10.0.0.0/8", async (url) => {
      called = url;
      return new Response("{}", { status: 200 });
    });
    expect(called).toBe("/api/subnet?cidr=10.0.0.0%2F8");
  });

  it("エラー本文がなければHTTPステータスを出す", async () => {
    await expect(fetchSubnet("x", async () => new Response("{}", { status: 500 }))).rejects.toThrow(
      "HTTP 500",
    );
  });

  it("エラー本文があればその文を出す", async () => {
    await expect(
      fetchSubnet("x", async () => new Response(JSON.stringify({ error: "だめ" }), { status: 400 })),
    ).rejects.toThrow("だめ");
  });
});
