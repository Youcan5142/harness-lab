# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: explore.spec.ts >> 性質が破れないか、画面を歩き回って探す
- Location: explore/explore.spec.ts:197:1

# Error details

```
Error: 性質が破れた：errorOrResultNotBoth（エラーと結果の表が同時に出ている）
画面の値：{"table":{"cidr":"192.168.10.0/24","network":"192.168.10.0","broadcast":"192.168.10.255","range":"192.168.10.1 〜 192.168.10.254","count":"254 台"},"alert":"IPv4アドレスとして読めません: \"１９２.168.50.0\""}
種 416616 の 2 手目（直前の操作）：
1. 「調べる」を押す
2. "１９２.168.50.0/24" にして、待たずに2回押す
くり返す：EXPLORE_SEED=416616 EXPLORE_STEPS=2 npx playwright test -c playwright.explore.config.ts
（PowerShell：$env:EXPLORE_SEED=416616; $env:EXPLORE_STEPS=2; npx playwright test -c playwright.explore.config.ts）
```

# Test source

```ts
  131 |             broadcast: cell("ブロードキャスト"),
  132 |             range: cell("使える範囲"),
  133 |             count: cell("使える台数"),
  134 |           }
  135 |         : null,
  136 |       alert: document.querySelector('[role="alert"]')?.textContent?.trim() ?? null,
  137 |     };
  138 |   });
  139 | 
  140 | type Violation = { property: string; reason: string; snapshot: Snapshot | null };
  141 | 
  142 | // ブラウザの側の性質：捕まえていない例外・console.error・サーバーの 5xx・ページ自体の 4xx がない。
  143 | // 「Failed to load resource: 400」は、読めない入力に API が 400 を返したときにブラウザが出すもので、画面はエラーとして見せている。
  144 | function watchBrowser(p: Page, found: Violation[], inflight: { n: number }) {
  145 |   const isApi = (url: string) => new URL(url).pathname.startsWith("/api/");
  146 |   p.on("request", (req) => {
  147 |     if (isApi(req.url())) inflight.n++;
  148 |   });
  149 |   const settled = (url: string) => {
  150 |     if (isApi(url)) inflight.n = Math.max(0, inflight.n - 1);
  151 |   };
  152 |   p.on("requestfinished", (req) => settled(req.url()));
  153 |   p.on("requestfailed", (req) => settled(req.url()));
  154 |   p.on("pageerror", (e) =>
  155 |     found.push({ property: "noUncaughtExceptions", reason: e.message, snapshot: null }),
  156 |   );
  157 |   p.on("console", (m) => {
  158 |     if (
  159 |       m.type() === "error" &&
  160 |       !/Failed to load resource: the server responded with a status of 4\d\d/.test(m.text())
  161 |     ) {
  162 |       found.push({ property: "noConsoleErrors", reason: m.text(), snapshot: null });
  163 |     }
  164 |   });
  165 |   p.on("response", (res) => {
  166 |     const doc = res.request().resourceType() === "document";
  167 |     if (res.status() >= 500 || (doc && res.status() >= 400)) {
  168 |       found.push({ property: "noHttpErrors", reason: `${res.status()} ${res.url()}`, snapshot: null });
  169 |     }
  170 |   });
  171 | }
  172 | 
  173 | // サーバーへの問い合わせが終わり、画面が描き直されるまで待つ（最大2秒）
  174 | async function settle(p: Page, inflight: { n: number }) {
  175 |   for (let i = 0; i < 100 && inflight.n > 0; i++) await p.waitForTimeout(20);
  176 |   await p.evaluate(() => new Promise((r) => requestAnimationFrame(() => r(null)))).catch(() => undefined);
  177 | }
  178 | 
  179 | async function check(p: Page, found: Violation[]) {
  180 |   const s = await readSnapshot(p);
  181 |   for (const prop of properties) {
  182 |     const reason = prop.check(s);
  183 |     if (reason) found.push({ property: prop.name, reason, snapshot: s });
  184 |   }
  185 | }
  186 | 
  187 | async function report(info: TestInfo, p: Page, result: object) {
  188 |   await info.attach("explore-result", {
  189 |     body: JSON.stringify(result, null, 2),
  190 |     contentType: "application/json",
  191 |   });
  192 |   const shot = info.outputPath("last.png");
  193 |   await p.screenshot({ path: shot }).catch(() => undefined);
  194 |   await info.attach("last-screen", { path: shot, contentType: "image/png" }).catch(() => undefined);
  195 | }
  196 | 
  197 | test("性質が破れないか、画面を歩き回って探す", async ({ browser }, info) => {
  198 |   test.setTimeout((seconds + 60) * 1000);
  199 |   const end = Date.now() + seconds * 1000;
  200 |   const firstSeed = fixedSeed ?? Math.floor(Math.random() * 1_000_000);
  201 |   let runs = 0;
  202 |   let steps = 0;
  203 |   for (let seed = firstSeed; fixedSeed === null ? Date.now() < end : seed === fixedSeed; seed++) {
  204 |     runs++;
  205 |     const r = rng(seed);
  206 |     const ctx = await browser.newContext();
  207 |     const p = await ctx.newPage();
  208 |     const found: Violation[] = [];
  209 |     const inflight = { n: 0 };
  210 |     watchBrowser(p, found, inflight);
  211 |     // 操作の記録（トレース）。破れたときだけ残す（npx playwright show-trace で1手ずつ見られる）
  212 |     await ctx.tracing.start({ screenshots: true, snapshots: true });
  213 |     const done: string[] = [];
  214 |     await p.goto("/");
  215 |     for (let i = 1; i <= stepsPerRun && (fixedSeed !== null || Date.now() < end); i++) {
  216 |       const a = nextAction(r);
  217 |       done.push(`${i}. ${a.label}`);
  218 |       await a.run(p).catch((e: Error) => done.push(`   （操作できなかった：${e.message.split("\n")[0]}）`));
  219 |       steps++;
  220 |       await check(p, found); // 操作の直後
  221 |       await settle(p, inflight);
  222 |       await check(p, found); // サーバーの返事が画面に出たあと
  223 |       if (found.length > 0) {
  224 |         const v = found[0]!;
  225 |         const result = { ok: false, seed, step: i, runs, steps, violation: v, actions: done.slice(-15) };
  226 |         await report(info, p, result);
  227 |         const trace = info.outputPath("explore-trace.zip");
  228 |         await ctx.tracing.stop({ path: trace });
  229 |         await info.attach("explore-trace", { path: trace, contentType: "application/zip" });
  230 |         await ctx.close();
> 231 |         throw new Error(
      |               ^ Error: 性質が破れた：errorOrResultNotBoth（エラーと結果の表が同時に出ている）
  232 |           [
  233 |             `性質が破れた：${v.property}（${v.reason}）`,
  234 |             `画面の値：${JSON.stringify(v.snapshot)}`,
  235 |             `種 ${seed} の ${i} 手目（直前の操作）：`,
  236 |             ...done.slice(-8),
  237 |             `くり返す：EXPLORE_SEED=${seed} EXPLORE_STEPS=${i} npx playwright test -c playwright.explore.config.ts`,
  238 |             `（PowerShell：$env:EXPLORE_SEED=${seed}; $env:EXPLORE_STEPS=${i}; npx playwright test -c playwright.explore.config.ts）`,
  239 |           ].join("\n"),
  240 |         );
  241 |       }
  242 |     }
  243 |     await ctx.tracing.stop();
  244 |     await ctx.close();
  245 |   }
  246 |   await info.attach("explore-result", {
  247 |     body: JSON.stringify({ ok: true, firstSeed, runs, steps, seconds }),
  248 |     contentType: "application/json",
  249 |   });
  250 | });
  251 | 
```