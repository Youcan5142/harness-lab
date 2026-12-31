// 探索テスト（explore.spec.ts）が、操作のたびに確かめる「性質」。どの状態でも成り立つはずのこと。
// E2E は「この手順でこう出る」を確かめる。性質は手順によらない。機能を足したら、その機能の性質も1つ足す。
// このフォルダは保護されている（作業役は書き換えられない）。性質を弱めて通すのを防ぐため。

// 画面から読んだ値（ブラウザの中で集める。すべて文字列のまま）
export type Snapshot = {
  table: { cidr: string; network: string; broadcast: string; range: string; count: string } | null;
  alert: string | null;
};

// 性質は「成り立てば null、破れたら理由」を返す
export type Property = { name: string; check: (s: Snapshot) => string | null };

export function property(name: string, check: (s: Snapshot) => string | null): Property {
  return { name, check };
}

export function ip(text: string): number | null {
  const parts = text.split(".");
  if (parts.length !== 4) return null;
  let v = 0;
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p) || Number(p) > 255) return null;
    v = v * 256 + Number(p);
  }
  return v;
}

type Parsed = {
  network: number;
  broadcast: number;
  first: number;
  last: number;
  prefix: number;
  count: number;
  cidrNetwork: number | null;
};

// 表の値を数にする。読めなければ null（読めないこと自体は tableIsReadable が見る）
export function parse(t: NonNullable<Snapshot["table"]>): Parsed | null {
  const [a, b] = t.range.split("〜").map((x) => ip(x.trim()));
  const [addr, prefixText] = t.cidr.split("/");
  const network = ip(t.network);
  const broadcast = ip(t.broadcast);
  const prefix = Number(prefixText);
  if (network === null || broadcast === null || a == null || b == null) return null;
  if (!/^\d{1,2}$/.test(prefixText ?? "") || prefix > 32 || !/^[\d,]+ 台$/.test(t.count)) return null;
  return {
    network,
    broadcast,
    first: a,
    last: b,
    prefix,
    count: Number(t.count.replace(/[^\d]/g, "")),
    cidrNetwork: ip(addr ?? ""),
  };
}

const withTable = (s: Snapshot, f: (p: Parsed) => string | null) => {
  if (!s.table) return null;
  const p = parse(s.table);
  return p ? f(p) : null;
};

export const properties: Property[] = [
  // 表の値がどれも読める（undefined・NaN・空が出ていない）
  property("tableIsReadable", (s) =>
    s.table && !parse(s.table) ? `表に読めない値がある: ${JSON.stringify(s.table)}` : null,
  ),
  // サブネット欄のアドレスはネットワークアドレスにそろえてある
  property("cidrShowsNetwork", (s) =>
    withTable(s, (p) => (p.cidrNetwork === p.network ? null : "サブネット欄とネットワークアドレスが違う")),
  ),
  // ネットワーク〜ブロードキャストの個数は 2^(32-プレフィックス長)、ネットワークは境目にそろっている
  property("sizeMatchesPrefix", (s) =>
    withTable(s, (p) => {
      const size = 2 ** (32 - p.prefix);
      return p.broadcast - p.network + 1 === size && p.network % size === 0
        ? null
        : `/${p.prefix} なのに大きさが ${p.broadcast - p.network + 1}`;
    }),
  ),
  // 使える範囲：/31・/32 は全部（RFC 3021）、それ以外はネットワークとブロードキャストを除く
  property("usableRangeFollowsRule", (s) =>
    withTable(s, (p) => {
      const ok =
        p.prefix >= 31
          ? p.first === p.network && p.last === p.broadcast
          : p.first === p.network + 1 && p.last === p.broadcast - 1;
      return ok ? null : `/${p.prefix} の使える範囲が決まりと違う`;
    }),
  ),
  // 使える台数は、使える範囲の個数と一致する
  property("countMatchesRange", (s) =>
    withTable(s, (p) =>
      p.count === p.last - p.first + 1 ? null : `台数 ${p.count} と範囲の個数 ${p.last - p.first + 1} が違う`,
    ),
  ),
  // エラーと結果の表を同時に出さない（古い結果が残って、エラーと食い違って見えるのを防ぐ）
  property("errorOrResultNotBoth", (s) =>
    s.alert !== null && s.table !== null ? "エラーと結果の表が同時に出ている" : null,
  ),
  // エラーを出すなら、空でない理由を出す
  property("errorHasReason", (s) => (s.alert !== null && s.alert.trim() === "" ? "エラーの理由が空" : null)),
];
