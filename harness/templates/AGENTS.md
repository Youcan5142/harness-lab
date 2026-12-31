# AGENTS.md

AIエージェント向けの目次。中身は各リンク先にある。ここは短く保つ（60行まで。ファクトリーの検証で数えている）。

## このリポジトリ
- （ここに、何のリポジトリかを1〜3行で書く）
- ファクトリーツール：チケットを AI に渡して、検証して、エビデンスを残す仕組み。本体は harness-lab にあり、ここには設定とラッパースクリプト（`factory.sh`・`factory.ps1`）だけがある
- 入れたものと次にやることは [HARNESS.md](HARNESS.md)、詳しい説明は harness-lab の docs/

## 入っているコンポーネント
<!-- parts -->

## 作業のしかた
1. チケット（`tickets/<ID>/ticket.md`）の「完了条件」と「やらないこと」を読む
2. 受け入れテストは固定済み。テストを読んで、実装で通す
3. 終わる前に `./factory.sh gate --stage smoke` を自分で回す
4. 1チケット＝1つの振る舞い。頼まれていない機能は足さない
5. 整理（名前変更・移動）と振る舞いの変更は混ぜない
6. バグを直したら、同じ書き方がほかにないか探す（`./factory.sh precedent --pattern '…'`）

## 触っていい場所 / だめな場所
- 触っていい：（ここに書く。harness/factory.json の agentWritable と同じにする）
- だめ：テスト、`tickets/`、`harness/`、`.github/`、`go.mod`
- 一覧の正本は [harness/factory.json](harness/factory.json) の `protected`。触るとガード（guard）が止める

## コードの決まり
- 決まりの正本は [harness/banned-patterns.json](harness/banned-patterns.json)（エラー文に修正方法が書いてある）
- アーキテクチャルールは [harness/architecture.json](harness/architecture.json)。破ると arch のチェックが止める
- 静的解析の設定（`.golangci.yml`・画面の `.oxlintrc.json`）は変えない。指摘はコードの側で直す
- 関数は 60 行・分岐 12・引数 5 まで（go-size のチェックが数える）
- 注意書きのコメントで済ませない。くり返す注意はカスタム Lint ルールかテストにする（[harness/lessons.md](harness/lessons.md)）

## コマンド
- 検証ステージ：`./factory.sh gate --stage smoke|pr|watch`（Windows の PowerShell は `./factory.ps1`）
- チェックが本当に発火するか：`./factory.sh sensors`

## 方針と目標
- 判断に迷ったら [harness/principles.md](harness/principles.md)
- 目標と測り方は [harness/goals.md](harness/goals.md)

## スキルと役割（Copilot と Claude Code で共通）
- スキル：[判断ルール](.claude/skills/design-principles/SKILL.md)・[目標と測り方](.claude/skills/project-goals/SKILL.md)・[小さく試す手順](.claude/skills/empirical-research/SKILL.md)・[ブラウザの道具](.claude/skills/browser-tools/SKILL.md)・[原因を見つけてから直す](.claude/skills/debugging/SKILL.md)
- 役割：[ワーカー](.claude/agents/worker.md)・[レビュアー](.claude/agents/reviewer.md)・[マネージャー](.claude/agents/manager.md)（Copilot 用は [.github/agents](.github/agents/worker.agent.md) に同じ本文）
- スキルと役割は守られないこともある。必ず守らせたいことは、テスト・guard・フックで止めている
