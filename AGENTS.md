# AGENTS.md

AIエージェント向けの目次。中身は各リンク先にある。ここは短く保つ（60行まで。ファクトリーの検証で数えている）。

## このリポジトリ
- ソフトウェアファクトリーの**ファクトリー**（Go のコマンド、`factory/`）と、ほかのリポジトリに入れる**ハーネス**（ガイドとセンサーの設定、`harness/templates/` と `.claude/`・`.github/` の一部）
- 製品のコードはない。サンプルアプリは [harness-lab-sample-app](https://github.com/Youcan5142/harness-lab-sample-app)（`factory install` でハーネスを入れてある）
- 全体の説明は [docs/index.html](docs/index.html)。用語は [README の「用語」](README.md#用語)

## 作業のしかた
1. チケットの「完了条件」と「やらないこと」を読む（型は [tickets/TEMPLATE.md](tickets/TEMPLATE.md)）
2. ファクトリーを変えたら、ファクトリー自身のテスト（`go test ./factory/...`）と、サンプルアプリでの動き（下の「サンプルアプリで確かめる」）の両方を見る
3. 終わる前に `./factory.sh gate --stage pr` を自分で回す
4. 1つの変更＝1つの振る舞い。頼まれていない機能は足さない
5. 整理（名前変更・移動）と振る舞いの変更は混ぜない
6. チェックを足したら、`factory/internal/factory/sensors.go` に「わざと壊す」例も足す（発火するかの確認）

## 触っていい場所 / だめな場所
- 人が見てから入れる：`factory/`、`harness/`、`.github/`、`.claude/`、`docs/src/`、`go.mod`
- 説明ページ（`docs/*.html`）と `REFERENCES.md` は手で直さない。`docs/src/` を直して `docs/src/build.sh` で作り直す
- 一覧の正本は [harness/factory.json](harness/factory.json) の `protected`

## コードの決まり
- ファクトリーの中身（`factory/internal/`）はプロセスを止めない。error か終了コードを返す（[harness/banned-patterns.json](harness/banned-patterns.json)）
- アーキテクチャルールは [harness/architecture.json](harness/architecture.json)。地図は [doc.go](factory/internal/factory/doc.go)
- 静的解析は golangci-lint（`.golangci.yml`）。長すぎる関数の見逃し（`size.allow`）は減らすだけで、増やさない
- Windows・Mac・Linux で動かないものは必須にしない（CI に Windows ステージがある）
- 注意書きのコメントで済ませない。くり返す注意はカスタム Lint ルールかテストにする（[harness/lessons.md](harness/lessons.md)）

## コマンド
- ファクトリーのテスト：`go test ./factory/...`
- 検証ステージ：`./factory.sh gate --stage smoke|pr`
- Jira・Bitbucket：`./factory.sh jira-webhook`（受信エンドポイント）・`./factory.sh publish --ticket <ID>`（PR）・`./factory.sh fake-atlassian`（偽物で試す）
- ハーネスをインストール・アンインストール：`./factory.sh install --target <リポジトリ> [--with e2e,explore,browse,watch,night,atlassian] [--dry-run]`、`./factory.sh uninstall --target <リポジトリ>`

## サンプルアプリで確かめる
- `git clone https://github.com/Youcan5142/harness-lab-sample-app ../harness-lab-sample-app` してから、その中で `FACTORY_HOME=<このリポジトリ> ./factory.sh gate --stage nightly`・`./factory.sh sensors`
- CI でも同じことをしている（`.github/workflows/factory.yml` の sample と windows）

## 方針と目標
- 判断に迷ったら [harness/principles.md](harness/principles.md)
- ファクトリーの目標と測り方は [harness/goals.md](harness/goals.md)

## スキルと役割（Copilot と Claude Code で共通。install でインストール先にも写る）
- スキル：[判断ルール](.claude/skills/design-principles/SKILL.md)・[目標と測り方](.claude/skills/project-goals/SKILL.md)・[小さく試す手順](.claude/skills/empirical-research/SKILL.md)・[ブラウザの道具](.claude/skills/browser-tools/SKILL.md)・[原因を見つけてから直す](.claude/skills/debugging/SKILL.md)
- 役割：[ワーカー](.claude/agents/worker.md)・[レビュアー](.claude/agents/reviewer.md)・[マネージャー](.claude/agents/manager.md)（Copilot 用は [.github/agents](.github/agents/worker.agent.md) に同じ本文。ずれると検証で落ちる）
- スキルと役割は守られないこともある。必ず守らせたいことは、テスト・guard・フックで止めている
