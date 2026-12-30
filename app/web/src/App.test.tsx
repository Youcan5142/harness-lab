import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "./App";
import type { Fetcher } from "./api";

const ok: Fetcher = async () =>
  new Response(
    JSON.stringify({
      cidr: "10.0.0.0/30",
      network: "10.0.0.0",
      broadcast: "10.0.0.3",
      firstUsable: "10.0.0.1",
      lastUsable: "10.0.0.2",
      usableCount: 2,
    }),
    { status: 200 },
  );

const bad: Fetcher = async () => new Response(JSON.stringify({ error: "読めません: nope" }), { status: 400 });

describe("App", () => {
  it("smoke: 見出しと入力欄が出る", () => {
    render(<App fetcher={ok} />);
    expect(screen.getByRole("heading", { name: "IPアドレスプランナー" })).toBeInTheDocument();
    expect(screen.getByLabelText("サブネット（CIDR）")).toHaveValue("192.168.10.0/24");
  });

  it("調べるとサブネットの情報を表で出す", async () => {
    render(<App fetcher={ok} />);
    await userEvent.click(screen.getByRole("button", { name: "調べる" }));
    const table = await screen.findByRole("table", { name: "サブネットの情報" });
    expect(table).toHaveTextContent("10.0.0.1 〜 10.0.0.2");
    expect(table).toHaveTextContent("2 台");
  });

  it("サーバーのエラーをそのまま知らせる", async () => {
    render(<App fetcher={bad} />);
    const input = screen.getByLabelText("サブネット（CIDR）");
    await userEvent.clear(input);
    await userEvent.type(input, "10.0.0.0/8");
    await userEvent.click(screen.getByRole("button", { name: "調べる" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("読めません: nope");
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
  });
});
