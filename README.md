# ソフトウェアファクトリーのサンプルハーネス（Go＋React）

チケットを入れると、AIが作業し、機械が検証し、証拠つきで人に返ってくる流れを、小さく再現したサンプル。
説明は [docs/index.html](docs/index.html)（ブラウザで開く。スマホでも読める）。参考にした記事・リポジトリは [REFERENCES.md](REFERENCES.md) にまとめてある。

## すぐ試す
```bash
cd app/web && npm ci && cd ../..       # 画面の依存を入れる（最初の1回）
./factory.sh gate --stage pr            # 普段の検証の段
./factory.sh run --ticket T-001         # チケットを工場に流す（台本どおりのAIが3回目で合格。--agent copilot で本物に）
./factory.sh run --ticket T-002         # ズルするAI → 見張りが止め、回路ブレーカーが打ち切る
./factory.sh sensors                    # わざと壊して、各チェックが本当に鳴るか確かめる
./factory.sh lessons                    # 記録から、くり返している失敗を数える
```
Windows は `./factory.ps1`。必要なもの：Go 1.24 以上、Node.js 22 以上、git。

## チームで使うときに最初にやる3手順
1. **守る場所を合わせる：** `harness/factory.json` の `protected`（AIに触らせない場所）と `agentWritable`（触ってよい場所）を自分のリポジトリに合わせ、検証の段を `gate.skip`・`gate.extra` で入れ替える（.NET の見本は [harness/examples/factory.dotnet.json](harness/examples/factory.dotnet.json)）
2. **作業AIを決める：** `./factory.sh run --ticket <ID> --agent copilot`（または `claude`）。無人実行してよいかを先に確かめ、CI に guard（`./factory.sh guard`）を入れる
3. **1枚だけ流す：** 完了条件つきのチケットを `./factory.sh import-ticket --json <file>` で入れ、受け入れテストを人が書いてから `run` で1周。証拠フォルダ（`.factory/evidence/`）の `pr-body.md` と `diff.patch` を読んで、仕組みが期待どおりか確かめる

Copilot・Jira・Bitbucket・C# への読み替えは [docs/adapt.html](docs/adapt.html)。

## 中身
| 場所 | 役割 |
|---|---|
| `app/api` | Go のAPI（サンプルアプリ） |
| `app/web` | React の画面（サンプルアプリ） |
| `factory/` | 工場ツール（Go）。run / gate / guard / sensors / lessons |
| `harness/` | 工場の設計図・禁止パターン・原則・目標・教訓・台本AI |
| `tickets/` | チケット（完了条件つき）と受け入れテスト |
| `.github/` | CI・PRとチケットの型・CODEOWNERS・Copilot 用の指示・役割・フック・作業環境 |
| `.claude/` | Claude Code のフック・禁止ルール・スキル3つ・役割2つ（作業役とレビュー役） |

## ライセンス
MIT（[LICENSE](LICENSE)）
