# Copilot への指示

このリポジトリの決まりは [AGENTS.md](../AGENTS.md) にまとめてある。作業の前に必ず読むこと。ここには Copilot だけに関係することを書く。

- 受け入れテスト・`tickets/`・`harness/`・`factory/`・`.github/` は変更しない。`.github/hooks/factory.json` のフックが止め、止めきれなかったぶんはファクトリーのガード（`factory guard`）が見つける
- 依存の追加（`npm install`・`go get`）と `git push` はしない
- 終わる前に `./factory.sh gate --stage smoke`（Windows は `./factory.ps1 gate --stage smoke`）を回し、結果をPRの説明に貼る
- 判断に迷ったら `.claude/skills/design-principles/SKILL.md`（Copilot も `.claude/skills` のスキルを読む）
