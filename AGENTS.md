# AGENTS.md

AIエージェント向けの目次。中身は各リンク先にある。ここは短く保つ（60行まで。工場の検証で数えている）。

## このリポジトリ
- IPアドレスプランナー：Goの API（`app/api`）と React の画面（`app/web`）
- 工場ツール（`factory/`）：チケットを AI に渡して、検証して、証拠を残す仕組み
- 全体の説明は [docs/index.html](docs/index.html)

## 作業のしかた
1. チケット（`tickets/<ID>/ticket.md`）の「完了条件」と「やらないこと」を読む
2. 受け入れテストは固定済み。テストを読んで、実装で通す
3. 終わる前に `./factory.sh gate --stage smoke` を自分で回す
   - チケットの状態（担当・ステータス・サブステータスのタグ）は工場と人が変える。AIは変えない（[docs/jira.html](docs/jira.html)）
4. 1チケット＝1つの振る舞い。頼まれていない機能は足さない
5. 整理（名前変更・移動）と振る舞いの変更は混ぜない。整理が要るなら先に別でやる
6. バグを直したら、同じ書き方がほかにないか探す（`./factory.sh precedent --pattern '…'`）。見つけたら報告に書く

## 触っていい場所 / だめな場所
- 触っていい：`app/api/internal/**`、`app/web/src/**`（テストファイルを除く）
- だめ：テスト（`*_test.go`、`*.test.ts(x)`、`app/web/e2e/`、性質 `app/web/explore/`）、`tickets/`、`harness/`、`factory/`、`.github/`、`go.mod`、`package.json`
- 一覧の正本は [harness/factory.json](harness/factory.json) の `protected`。触ると見張り（guard）が止める

## コードの決まり
- Go：internal は画面に出力しない・プロセスを止めない。エラーは `fmt.Errorf` で返し、文に入力値を入れる
- React：`any` を使わない。`console.log` を残さない。サーバーとの型は `src/api.ts` に集める
- 決まりの正本は [harness/banned-patterns.json](harness/banned-patterns.json)（エラー文に直し方が書いてある）
- 層の決まり（計算は HTTP を知らない、通信は `src/api.ts` だけ、など）は [harness/architecture.json](harness/architecture.json)。破ると arch の手が止める
- 注意書きのコメントで済ませない。くり返す注意は禁止パターンかテストにする（[harness/lessons.md](harness/lessons.md)）

## コマンド
- Go のテスト：`go test ./app/...`
- 画面のテスト：`cd app/web && npx vitest run`
- 検証の段：`./factory.sh gate --stage smoke|pr|nightly|record|explore|watch|browse`（record は録画、explore は画面を歩き回って性質を確かめる、watch は脆弱性と使われていないコード、browse は agent-browser の動作確認）
- 画面をブラウザで確かめるときの道具の選び方は [ブラウザの道具](.claude/skills/browser-tools/SKILL.md)（残すのは Playwright のテスト、作業中に触るのは agent-browser、測るのは CDP）

## 方針と目標
- 判断に迷ったら [harness/principles.md](harness/principles.md)
- 工場の目標と測り方は [harness/goals.md](harness/goals.md)

## スキルと役割（Copilot と Claude Code で共通）
- スキル：[判断ルール](.claude/skills/design-principles/SKILL.md)・[目標と測り方](.claude/skills/project-goals/SKILL.md)・[小さく試す手順](.claude/skills/empirical-research/SKILL.md)・[ブラウザの道具](.claude/skills/browser-tools/SKILL.md)・[原因を見つけてから直す](.claude/skills/debugging/SKILL.md)
- 役割：[作業役](.claude/agents/worker.md)・[レビュー役](.claude/agents/reviewer.md)・[管理役](.claude/agents/manager.md)（案を出すだけ。反映は人の承認のあと）（Copilot 用は [.github/agents](.github/agents/worker.agent.md) に同じ本文。ずれると検証で落ちる）
- これらはお願い。守らせたいことはテスト・guard・フックの側にある
- スキルは短い判断だけ。書き換えたら `./factory.sh skill-eval` で旧版と比べ、悪くなったら採らない（人が決める）
