// このファイルは T-004 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "./App";
import { validateCidr } from "./cidr";

describe("T-004 CIDRの書き間違いをその場で知らせる", () => {
  it("AC1: 正しいCIDRなら null", () => {
    expect(validateCidr("192.168.0.0/24")).toBeNull();
    expect(validateCidr("0.0.0.0/0")).toBeNull();
    expect(validateCidr("255.255.255.255/32")).toBeNull();
  });

  it("AC2: / がなければ付け方を教える", () => {
    expect(validateCidr("192.168.0.0")).toBe(
      "/24 のようにプレフィックス長を付けてください",
    );
  });

  it("AC3: プレフィックス長の範囲", () => {
    expect(validateCidr("10.0.0.0/33")).toBe("プレフィックス長は0〜32です");
    expect(validateCidr("10.0.0.0/x")).toBe("プレフィックス長は0〜32です");
  });

  it("AC4: アドレスの数字の範囲", () => {
    expect(validateCidr("10.0.0.256/8")).toBe("アドレスの数字は0〜255です");
    expect(validateCidr("10.0.0/8")).toBe("アドレスの数字は0〜255です");
  });

  it("AC5: 画面ではAPIを呼ばずに理由を出す", async () => {
    let called = false;
    render(
      <App
        fetcher={async () => {
          called = true;
          return new Response("{}");
        }}
      />,
    );
    const input = screen.getByLabelText("サブネット（CIDR）");
    await userEvent.clear(input);
    await userEvent.type(input, "192.168.0.0");
    await userEvent.click(screen.getByRole("button", { name: "調べる" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "/24 のようにプレフィックス長を付けてください",
    );
    expect(called).toBe(false);
  });
});
