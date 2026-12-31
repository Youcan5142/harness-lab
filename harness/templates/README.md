# ハーネスのひな形（scaffold で写す中身）

`./factory.sh scaffold --dest <新しいリポジトリ> --module <Goのモジュール名>` で、ガイド（AIへの指示）とセンサー（見張り）の一式を新しいリポジトリに写す。
写した先には `HARNESS.md`（このファイル）が置かれる。下の「写したあとにやること」を上から順に進める。

## 写すもの
| 種類 | ファイル | 写し方 |
|---|---|---|
| ガイド | `AGENTS.md`・`CLAUDE.md`・`.claude/skills/`・`.claude/agents/`・`.github/agents/`・`.github/copilot-instructions.md` | AGENTS.md はひな形、ほかはそのまま |
| センサー | `factory/`（工場ツール）・`factory.sh`・`factory.ps1`・`harness/hooks/` | そのまま（Go の import だけモジュール名に直す） |
| 決まり | `harness/factory.json`・`harness/architecture.json`・`harness/banned-patterns.json` | ひな形（画面・アプリ固有の設定は外してある） |
| 方針 | `harness/principles.md`・`harness/goals.md`・`harness/lessons.md`・`harness/review-prompt.md` | principles と review-prompt はそのまま、goals と lessons はひな形 |
| CI | `.github/workflows/factory.yml`・`.github/hooks/factory.json`・`.github/PULL_REQUEST_TEMPLATE.md` | CI はひな形（smoke・pr・watch・センサー、Linux と Windows） |
| そのほか | `go.mod`・`go.sum`・`.gitattributes`・`tickets/TEMPLATE.md`・`.gitignore` | go.mod はモジュール名を変えて作る |

写さないもの：サンプルのアプリ（`app/`）、チケットの実物、説明ページ（`docs/`）、改善の記録（`harness/review-log.md`）。

## 写したあとにやること
1. `git init` してから `./factory.sh gate --stage smoke` が通ることを確かめる（Windows の PowerShell は `./factory.ps1`）
2. `harness/factory.json` の `agentWritable`（AI が触ってよい場所）と `protected` を、自分のコードの置き場所に合わせる
3. `AGENTS.md` の「このリポジトリ」「触っていい場所」を書く（60行まで）
4. `.claude/agents/worker.md` と `.github/agents/worker.agent.md` の「触っていい場所」の行を、手順2と同じにする（2つの本文がずれると docs の手が落ちる）
5. `harness/architecture.json` に層の決まりを1つ書く（例：計算のパッケージは HTTP を知らない）
6. 画面（React など）があるなら、`harness/factory.json` の `webDir` を書き、`gate.skip` から `web-*` などを外す
7. `harness/factory.json` の `sensors` に「わざと壊す場所」を書き、`./factory.sh sensors` で見張りが本当に鳴るか確かめる（まだ書いていない見張りは、カバー率の一覧に「まだ確かめていない手」と出る）
8. 自分のリポジトリにしかないチェックは、工場のコードを変えずに `harness/factory.json` の `gate.extra` に足す
