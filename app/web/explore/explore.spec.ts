import { test, type BrowserContext, type CDPSession, type Page, type TestInfo } from "@playwright/test";
import cidrs from "./cidrs.json" with { type: "json" };
import { properties, type Snapshot } from "./properties";

// 探索テスト：手順を決めずに画面を操作して、どの状態でも成り立つはずの「性質」（properties.ts）が破れないか探す。
// E2E（e2e/）は決まった手順を1本ずつ確かめる。こちらは書いた人が思いつかなかった操作の組み合わせを探す。
// 操作はシード（種）つきの乱数で選ぶので、同じシードなら同じ操作をくり返せる（破れたときの出力に手順が出る）。
// Playwright だけで動くので、Windows・Mac・Linux のどれでも回る。
//
//   EXPLORE_SECONDS  歩き回る時間（秒）。既定 30
//   EXPLORE_SEED     この種の1本だけを回す（くり返すとき）
//   EXPLORE_STEPS    1本の操作の数（既定 200。くり返すときは破れた手の番号）

declare const process: { env: Record<string, string | undefined> };
const env = process.env;
const seconds = Number(env.EXPLORE_SECONDS ?? "30");
const fixedSeed = env.EXPLORE_SEED ? Number(env.EXPLORE_SEED) : null;
const stepsPerRun = Number(env.EXPLORE_STEPS ?? "200");

// 決まった種から同じ並びを出す乱数（mulberry32）
function rng(seed: number) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

type Rand = () => number;
type Action = {
  name: string;
  weight: number;
  make: (r: Rand) => { label: string; run: (p: Page) => Promise<void> };
};

const pick = <T>(r: Rand, xs: readonly T[]): T => xs[Math.floor(r() * xs.length)] as T;
const CHARS = "0123456789..../////abcxyz -+０１２あ🙂\t";
const input = (p: Page) => p.getByLabel("サブネット（CIDR）");
const button = (p: Page) => p.getByRole("button", { name: "調べる" });

// 操作の一覧。重みが大きいほど選ばれやすい
const actions: Action[] = [
  {
    name: "enterCidr",
    weight: 6,
    make: (r) => {
      const c = pick(r, cidrs as string[]);
      return { label: `入力欄を ${JSON.stringify(c)} にする`, run: (p) => input(p).fill(c) };
    },
  },
  { name: "submit", weight: 6, make: () => ({ label: "「調べる」を押す", run: (p) => button(p).click() }) },
  {
    name: "pressEnter",
    weight: 2,
    make: () => ({ label: "入力欄で Enter", run: (p) => input(p).press("Enter") }),
  },
  {
    name: "type",
    weight: 3,
    make: (r) => {
      const n = 1 + Math.floor(r() * 4);
      let s = "";
      for (let i = 0; i < n; i++) s += pick(r, Array.from(CHARS));
      return {
        label: `入力欄の後ろに ${JSON.stringify(s)} を打つ`,
        run: (p) => input(p).pressSequentially(s),
      };
    },
  },
  {
    name: "backspace",
    weight: 1,
    make: () => ({ label: "入力欄で Backspace", run: (p) => input(p).press("Backspace") }),
  },
  { name: "clear", weight: 1, make: () => ({ label: "入力欄を空にする", run: (p) => input(p).fill("") }) },
  {
    // 結果を待たずに続けて押す（返事の順番が入れ替わる、のような崩れを探す）
    name: "doubleSubmit",
    weight: 2,
    make: (r) => {
      const c = pick(r, cidrs as string[]);
      return {
        label: `${JSON.stringify(c)} にして、待たずに2回押す`,
        run: async (p) => {
          await input(p).fill(c);
          await Promise.all([button(p).click(), button(p).click()]);
        },
      };
    },
  },
  {
    name: "reload",
    weight: 1,
    make: () => ({
      label: "ページを読み直す",
      run: async (p) => {
        await p.reload();
      },
    }),
  },
];
const total = actions.reduce((n, a) => n + a.weight, 0);
function nextAction(r: Rand) {
  let x = r() * total;
  for (const a of actions) {
    x -= a.weight;
    if (x < 0) return a.make(r);
  }
  return actions[0]!.make(r);
}

const readSnapshot = (p: Page): Promise<Snapshot> =>
  p.evaluate(() => {
    const t = document.querySelector('table[aria-label="サブネットの情報"]');
    const cell = (label: string) => {
      for (const row of Array.from(t?.querySelectorAll("tr") ?? [])) {
        if (row.querySelector("th")?.textContent?.trim() === label) {
          return row.querySelector("td")?.textContent?.trim() ?? "";
        }
      }
      return "";
    };
    return {
      table: t
        ? {
            cidr: cell("サブネット"),
            network: cell("ネットワークアドレス"),
            broadcast: cell("ブロードキャスト"),
            range: cell("使える範囲"),
            count: cell("使える台数"),
          }
        : null,
      alert: document.querySelector('[role="alert"]')?.textContent?.trim() ?? null,
    };
  });

type Violation = { property: string; reason: string; snapshot: Snapshot | null };

// ブラウザの側の性質：捕まえていない例外・console.error・サーバーの 5xx・ページ自体の 4xx がない。
// 「Failed to load resource: 400」は、読めない入力に API が 400 を返したときにブラウザが出すもので、画面はエラーとして見せている。
function watchBrowser(p: Page, found: Violation[], inflight: { n: number }) {
  const isApi = (url: string) => new URL(url).pathname.startsWith("/api/");
  p.on("request", (req) => {
    if (isApi(req.url())) inflight.n++;
  });
  const settled = (url: string) => {
    if (isApi(url)) inflight.n = Math.max(0, inflight.n - 1);
  };
  p.on("requestfinished", (req) => settled(req.url()));
  p.on("requestfailed", (req) => settled(req.url()));
  p.on("pageerror", (e) =>
    found.push({ property: "noUncaughtExceptions", reason: e.message, snapshot: null }),
  );
  p.on("console", (m) => {
    if (
      m.type() === "error" &&
      !/Failed to load resource: the server responded with a status of 4\d\d/.test(m.text())
    ) {
      found.push({ property: "noConsoleErrors", reason: m.text(), snapshot: null });
    }
  });
  p.on("response", (res) => {
    const doc = res.request().resourceType() === "document";
    if (res.status() >= 500 || (doc && res.status() >= 400)) {
      found.push({ property: "noHttpErrors", reason: `${res.status()} ${res.url()}`, snapshot: null });
    }
  });
}

// サーバーへの問い合わせが終わり、画面が描き直されるまで待つ（最大2秒）
async function settle(p: Page, inflight: { n: number }) {
  for (let i = 0; i < 100 && inflight.n > 0; i++) await p.waitForTimeout(20);
  await p.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null)))).catch(() => undefined);
}

async function check(p: Page, found: Violation[]) {
  const s = await readSnapshot(p);
  for (const prop of properties) {
    const reason = prop.check(s);
    if (reason) found.push({ property: prop.name, reason, snapshot: s });
  }
}

// CDP（Chrome DevTools Protocol）でしか取れない値を見る：DOM の節の数と、JS のイベントリスナーの数。
// Playwright の API には「メモリやリスナーが増え続けていないか」を測る手がない。Chromium のときだけ CDP の
// セッションを開いて Performance.getMetrics を読む（Firefox・WebKit では飛ばす）。使い分けは .claude/skills/browser-tools
// 数は画面の状態（結果の表やエラーが出ているか）で変わるので、同じ見た目どうしで比べる。同じ見た目なのに増えていたら漏れ
const LEAK = { listeners: 5, nodes: 300, every: 5 };
type Counts = { nodes: number; listeners: number };

async function openCdp(ctx: BrowserContext, p: Page): Promise<CDPSession | null> {
  if (ctx.browser()?.browserType().name() !== "chromium") return null;
  const cdp = await ctx.newCDPSession(p);
  await cdp.send("Performance.enable");
  return cdp;
}

async function counts(cdp: CDPSession): Promise<Counts> {
  await cdp.send("HeapProfiler.collectGarbage").catch(() => undefined); // 片づけ済みのものを数えないように
  const { metrics } = await cdp.send("Performance.getMetrics");
  const m = new Map(metrics.map((x) => [x.name, x.value]));
  return { nodes: m.get("Nodes") ?? 0, listeners: m.get("JSEventListeners") ?? 0 };
}

// 同じページ・同じ見た目のまま、リスナーや DOM が増え続けていないか（読み直すと数え直す）
async function checkLeak(cdp: CDPSession, p: Page, base: Map<string, Counts[]>, found: Violation[]) {
  const look = await p
    .evaluate(
      () =>
        `表${document.querySelector("table") ? "あり" : "なし"}・エラー${document.querySelector("[role=alert]") ? "あり" : "なし"}`,
    )
    .catch(() => null);
  if (!look) return;
  const now = await counts(cdp);
  const seen = base.get(look) ?? [];
  seen.push(now);
  base.set(look, seen);
  // 読み込んだ直後は React などがまだリスナーを付けている途中なので、同じ見た目を3回見てから比べ始める
  if (seen.length < 3) return;
  const was = {
    listeners: Math.max(seen[0]!.listeners, seen[1]!.listeners),
    nodes: Math.max(seen[0]!.nodes, seen[1]!.nodes),
  };
  if (now.listeners - was.listeners > LEAK.listeners || now.nodes - was.nodes > LEAK.nodes) {
    found.push({
      property: "noLeakOverTime",
      reason: `同じページ・同じ見た目（${look}）のまま、イベントリスナーが ${was.listeners}→${now.listeners}、DOM の節が ${was.nodes}→${now.nodes} に増えた（CDP で測定）`,
      snapshot: null,
    });
  }
}

async function report(info: TestInfo, p: Page, result: object) {
  await info.attach("explore-result", {
    body: JSON.stringify(result, null, 2),
    contentType: "application/json",
  });
  const shot = info.outputPath("last.png");
  await p.screenshot({ path: shot }).catch(() => undefined);
  await info.attach("last-screen", { path: shot, contentType: "image/png" }).catch(() => undefined);
}

test("性質が破れないか、画面を歩き回って探す", async ({ browser }, info) => {
  test.setTimeout((seconds + 60) * 1000);
  const end = Date.now() + seconds * 1000;
  const firstSeed = fixedSeed ?? Math.floor(Math.random() * 1_000_000);
  let runs = 0;
  let steps = 0;
  for (let seed = firstSeed; fixedSeed === null ? Date.now() < end : seed === fixedSeed; seed++) {
    runs++;
    const r = rng(seed);
    const ctx = await browser.newContext();
    const p = await ctx.newPage();
    const found: Violation[] = [];
    const inflight = { n: 0 };
    watchBrowser(p, found, inflight);
    // 操作の記録（トレース）。破れたときだけ残す（npx playwright show-trace で1手ずつ見られる）
    await ctx.tracing.start({ screenshots: true, snapshots: true });
    const done: string[] = [];
    await p.goto("/");
    const cdp = await openCdp(ctx, p);
    const base = new Map<string, Counts[]>();
    p.on("framenavigated", (f) => {
      if (f === p.mainFrame()) base.clear(); // 読み直したら数え直す
    });
    for (let i = 1; i <= stepsPerRun && (fixedSeed !== null || Date.now() < end); i++) {
      const a = nextAction(r);
      done.push(`${i}. ${a.label}`);
      await a.run(p).catch((e: Error) => done.push(`   （操作できなかった：${e.message.split("\n")[0]}）`));
      steps++;
      await check(p, found); // 操作の直後
      await settle(p, inflight);
      await check(p, found); // サーバーの返事が画面に出たあと
      if (cdp && i % LEAK.every === 0) await checkLeak(cdp, p, base, found);
      if (found.length > 0) {
        const v = found[0]!;
        const result = { ok: false, seed, step: i, runs, steps, violation: v, actions: done.slice(-15) };
        await report(info, p, result);
        const trace = info.outputPath("explore-trace.zip");
        await ctx.tracing.stop({ path: trace });
        await info.attach("explore-trace", { path: trace, contentType: "application/zip" });
        await ctx.close();
        throw new Error(
          [
            `性質が破れた：${v.property}（${v.reason}）`,
            `画面の値：${JSON.stringify(v.snapshot)}`,
            `種 ${seed} の ${i} 手目（直前の操作）：`,
            ...done.slice(-8),
            `くり返す：EXPLORE_SEED=${seed} EXPLORE_STEPS=${i} npx playwright test -c playwright.explore.config.ts`,
            `（PowerShell：$env:EXPLORE_SEED=${seed}; $env:EXPLORE_STEPS=${i}; npx playwright test -c playwright.explore.config.ts）`,
          ].join("\n"),
        );
      }
    }
    await ctx.tracing.stop();
    await ctx.close();
  }
  await info.attach("explore-result", {
    body: JSON.stringify({ ok: true, firstSeed, runs, steps, seconds }),
    contentType: "application/json",
  });
});
