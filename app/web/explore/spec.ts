// Bombadil の仕様：画面を自動で歩き回り（クリック・入力・再読み込み）、どの状態でも成り立つはずの「性質」を確かめる。
// E2E（e2e/plan.spec.ts）は決まった手順を1本ずつ確かめる。こちらは手順を決めず、思いつかなかった操作の組み合わせを探す。
// 性質が破れたら、そこまでの操作の記録（トレース）が証拠フォルダに残り、同じ操作をくり返せる（--reproduce）。
// このファイルは保護されている（作業役は書き換えられない）。性質を弱めて通すのを防ぐため。
import { always, weighted } from "@antithesishq/bombadil";
import { extract, registerCustomAction } from "@antithesishq/bombadil/browser";
import { clicks, inputs, reload } from "@antithesishq/bombadil/browser/defaults/actions";
import cidrs from "./cidrs.json";

// 既定の性質：捕まえていない例外・処理されない Promise・console.error・ページ自体の 4xx/5xx がないこと
export {
  noConsoleErrors,
  noHttpErrorCodes,
  noUncaughtExceptions,
  noUnhandledPromiseRejections,
} from "@antithesishq/bombadil/browser/defaults/properties";

// ---- 画面から読む値（毎回の状態で、ブラウザの中で動く） ----

type Shown = {
  cidr: string;
  network: string;
  broadcast: string;
  range: string;
  count: string;
} | null;

// 結果の表（aria-label="サブネットの情報"）。行の見出しで値を拾う
const table = extract((state): Shown => {
  const t = state.document.querySelector('table[aria-label="サブネットの情報"]');
  if (!t) return null;
  const cell = (label: string) => {
    for (const row of Array.from(t.querySelectorAll("tr"))) {
      if (row.querySelector("th")?.textContent?.trim() === label) {
        return row.querySelector("td")?.textContent?.trim() ?? "";
      }
    }
    return "";
  };
  return {
    cidr: cell("サブネット"),
    network: cell("ネットワークアドレス"),
    broadcast: cell("ブロードキャスト"),
    range: cell("使える範囲"),
    count: cell("使える台数"),
  };
});

const alertText = extract(
  (state) => state.document.querySelector('[role="alert"]')?.textContent?.trim() ?? null,
);

// ---- 計算の道具（ここは Bombadil の側で動く） ----

function ip(text: string): number | null {
  const parts = text.split(".");
  if (parts.length !== 4) return null;
  let v = 0;
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p) || Number(p) > 255) return null;
    v = v * 256 + Number(p);
  }
  return v;
}

function parsed(t: NonNullable<Shown>) {
  const [first, last] = t.range.split("〜").map((s) => ip(s.trim()));
  const prefix = Number(t.cidr.split("/")[1]);
  return {
    network: ip(t.network),
    broadcast: ip(t.broadcast),
    first: first ?? null,
    last: last ?? null,
    prefix,
    count: Number(t.count.replace(/[^\d]/g, "")),
    cidrNetwork: ip(t.cidr.split("/")[0] ?? ""),
  };
}

// ---- 性質（どの状態でも成り立つはず） ----

// 表の値がどれも読める（「undefined」や「NaN」が出ていない）
export const tableIsReadable = always(() => {
  const t = table.current;
  if (!t) return true;
  const p = parsed(t);
  return (
    p.network !== null &&
    p.broadcast !== null &&
    p.first !== null &&
    p.last !== null &&
    Number.isInteger(p.prefix) &&
    p.prefix >= 0 &&
    p.prefix <= 32 &&
    /^[\d,]+ 台$/.test(t.count)
  );
});

// サブネット欄のアドレスはネットワークアドレスにそろえてある
export const cidrShowsNetwork = always(() => {
  const t = table.current;
  if (!t) return true;
  const p = parsed(t);
  return p.cidrNetwork === p.network;
});

// ネットワーク〜ブロードキャストの個数は 2^(32-プレフィックス長)、ネットワークは境目にそろっている
export const sizeMatchesPrefix = always(() => {
  const t = table.current;
  if (!t) return true;
  const p = parsed(t);
  if (p.network === null || p.broadcast === null) return true; // 読めないのは tableIsReadable が見る
  const size = 2 ** (32 - p.prefix);
  return p.broadcast - p.network + 1 === size && p.network % size === 0;
});

// 使える範囲：/31・/32 は全部（RFC 3021）、それ以外はネットワークとブロードキャストを除く
export const usableRangeFollowsRule = always(() => {
  const t = table.current;
  if (!t) return true;
  const p = parsed(t);
  if (p.network === null || p.broadcast === null || p.first === null || p.last === null) return true;
  if (p.prefix >= 31) return p.first === p.network && p.last === p.broadcast;
  return p.first === p.network + 1 && p.last === p.broadcast - 1;
});

// 使える台数は、使える範囲の個数と一致する
export const countMatchesRange = always(() => {
  const t = table.current;
  if (!t) return true;
  const p = parsed(t);
  if (p.first === null || p.last === null) return true;
  return p.count === p.last - p.first + 1;
});

// エラーと結果の表を同時に出さない（古い結果が残って、エラーと食い違って見えるのを防ぐ）
export const errorOrResultNotBoth = always(() => !(alertText.current !== null && table.current !== null));

// エラーを出すなら、空でない理由を出す
export const errorHasReason = always(() => alertText.current === null || alertText.current.length > 0);

// ---- 操作（Bombadil はここから毎回ランダムに選ぶ。export したものだけが使われる） ----

// サブネット欄を丸ごと書き換える。React の入力欄は value を直接入れても気づかないので、元の setter を通す
const enterCidr = registerCustomAction("enterCidr", async (document, w, text: string) => {
  const window = w as Window & typeof globalThis;
  const input = document.querySelector<HTMLInputElement>("form input");
  if (!input) throw new Error("サブネットの入力欄がありません");
  const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, "value")?.set;
  setter?.call(input, text);
  input.dispatchEvent(new window.Event("input", { bubbles: true }));
  input.focus();
});

const submit = registerCustomAction("submit", async (document) => {
  const button = document.querySelector<HTMLButtonElement>('form button[type="submit"]');
  if (!button) throw new Error("「調べる」ボタンがありません");
  button.click();
});

// 境目の値（/0・/31・/32・255.255.255.255 など）と、よくある書き間違いを入れる。リストは cidrs.json
const enterInterestingCidr = weighted<ReturnType<typeof enterCidr>>(
  (cidrs as string[]).map((c): [number, ReturnType<typeof enterCidr>] => [1, enterCidr(c)]),
);

export const actionsToTry = weighted([
  [6, enterInterestingCidr],
  [6, weighted([[1, submit()]])],
  [4, clicks],
  [3, inputs],
  [1, reload],
]);
