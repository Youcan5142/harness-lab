# harness-lab：ソフトウェアファクトリーの本体とハーネス

## これは何
チケットを入れると、AIが作業し、機械が検証して、エビデンスつきで人に返ってくる。そのAIのまわりの仕組み（ハーネス）を、小さいながら実際に動く形で組んだ。

- ファクトリー（Go のコマンド、`factory/`）：チケットごとに worktree を分け、受け入れテストを固定し、コーディングエージェントを呼び、不正を検出し、検証して、エビデンスを残す
- ハーネス：ほかのリポジトリに入れる AI 向けのガイド（AGENTS.md・スキル・役割）とチェックの設定。`factory install` で入れ、`factory uninstall` で外す
- サンプルアプリ：別のリポジトリ [harness-lab-sample-app](https://github.com/Youcan5142/harness-lab-sample-app)（Go の API＋React の画面）に分けた。ファクトリーとハーネスを製品のコードから離しておくと、会社のリポジトリに入れるときと同じ形で試せる
- コーディングエージェント：既定は決まった動きだけをするモックで、AI代をかけずに流れを確かめられる。`--agent copilot` や `--agent claude` で本物に切り替える

仕組みは7つの層に分けて考えている：①入口（チケット）②判断（指示・原則）③実行（コーディングエージェント）④検証 ⑤品質ゲート（チェックと人の承認）⑥記録 ⑦改善。

## 初めて読む人へ（読む順番）
1. この README の「3分で動かす」：まず1回動かして、エビデンスフォルダに何が残るかを見る
2. [docs/index.html](docs/index.html)：7つの層とチケット1枚の流れを図で見る（ダウンロードしてブラウザで開く）
3. [factory/internal/factory/doc.go](factory/internal/factory/doc.go)：ファクトリーのコードの地図。ファイルを役割ごとに並べてある
4. [runner.go の RunWith](factory/internal/factory/runner.go)：チケット1枚の流れそのもの。用意、作業前の確認、試行のくり返し、後始末の4つに分けてある
5. [gate.go の stageSteps](factory/internal/factory/gate.go)：検証ステージごとに、どのチェックを回すかの一覧

## 3分で動かす
必要なもの：Go 1.27 以上、Node.js 22 以上、git。Windows は `./factory.sh` を `./factory.ps1` に読み替える。

```bash
git clone https://github.com/Youcan5142/harness-lab
git clone https://github.com/Youcan5142/harness-lab-sample-app   # 隣に置くとファクトリーが見つける（別の場所なら FACTORY_HOME）
cd harness-lab-sample-app
(cd app/web && npm ci)                              # 画面の依存を入れる（最初の1回）
./factory.sh gate --stage pr                        # 普段の検証ステージ（数秒）
./factory.sh run --ticket T-001 --member alice      # 担当の alice が流す → モックエージェントが3回目で合格
./factory.sh run --ticket T-002 --member alice      # 不正をするAI → ガードが止め、サーキットブレーカーが打ち切る
./factory.sh manager report                         # マネージャーが割り振り・ぶつかり・分け方の案と日報を出す（反映は人の承認のあと）
./factory.sh sensors                                # わざと壊して、各チェックが本当に発火するか確かめる
bash harness/verify/atlassian-flow.sh               # 偽の Jira・Bitbucket で Webhook → ファクトリー → PR → 書き戻し（Linux・Mac）
```

結果は `.factory/evidence/<メンバー>/<チケット>/<時刻>/` に残る（`pr-body.md`・`diff.patch`・`decisions.tsv` など）。

## 自分のリポジトリに入れる
```bash
cd harness-lab
./factory.sh install --target ../my-repo --dry-run          # 何が入るかだけ見る
./factory.sh install --target ../my-repo --with e2e,watch   # 基本セット＋選んだコンポーネント（--with を省くと1つずつ聞く）
./factory.sh uninstall --target ../my-repo                  # 入れたときのままのファイルだけ消す
```
- 基本セット（必須）：AGENTS.md・原則・チェックのルール・検証ステージの設定・CI・ラッパースクリプト
- 選べるコンポーネント：`e2e`（ブラウザの E2E と録画）、`explore`（プロパティベーステスト）、`browse`（agent-browser）、`watch`（定期スキャン）、`night`（夜間モード）、`atlassian`（Jira・Bitbucket の設定と見本）
- Windows の PowerShell では `--with "e2e,watch"` のように引用符で囲む（囲まないとカンマで配列になり、1つ目しか渡らない）
- インストール先に同じ名前で中身の違うファイルがあれば、何も書かずに違いを見せて止まる。入れたファイルはハッシュつきで `harness/installed.json` に記録され、あとで書き換えたファイルは外しても消えない
- インストール先にはファクトリーの本体を置かない。ラッパースクリプト（`factory.sh`・`factory.ps1`）が harness-lab を探してビルドする

## どこに何がある
| 読みたいこと | 場所 |
|---|---|
| 全体の説明（7つの層・1チケットの流れ・検証ステージ・ファイル地図） | [docs/index.html](docs/index.html)（ダウンロードしてブラウザで開く。スマホでも読める） |
| チームで分担する（担当・ステータス・サブステータスのタグ） | [docs/jira.html](docs/jira.html) |
| マネージャー（割り振り・ぶつかり・日報の案。決めるのは人） | [docs/manager.html](docs/manager.html) |
| Copilot・Jira・Bitbucket への読み替え（Webhook の受信エンドポイント・PR の出口・接続先の差し替え） | [docs/adapt.html](docs/adapt.html)・[harness/examples/](harness/examples/README.md) |
| 参考にした記事・公式ドキュメント・リポジトリ | [REFERENCES.md](REFERENCES.md) |
| AI向けの目次（コーディングエージェントが最初に読む） | [AGENTS.md](AGENTS.md) |
| 判断の原則・目標と測り方・失敗から作ったルール | [harness/principles.md](harness/principles.md)・[harness/goals.md](harness/goals.md)・[harness/lessons.md](harness/lessons.md) |
| コーディングエージェントのつなぎ方（mock・copilot・handoff・claude） | [harness/agents/README.md](harness/agents/README.md) |
| 入れ替えの見本（Jira などから入れるチケットの JSON） | [harness/examples/](harness/examples/README.md) |
| 手順を決めずに画面を歩き回り、壊れ方を探す（プロパティベーステスト。プロパティの書き方・破れたときの見方） | [docs/stages.html#explore](docs/stages.html#explore) |
| ブラウザの道具の使い分け（Playwright・プロパティベーステスト・agent-browser・CDP） | [docs/stages.html#browsers](docs/stages.html#browsers)・[.claude/skills/browser-tools](.claude/skills/browser-tools/SKILL.md) |
| アーキテクチャルール・定期スキャン・ハーネスのカバレッジ | [docs/stages.html#arch](docs/stages.html#arch)・[harness/architecture.json](harness/architecture.json) |
| ハーネスをインストール・アンインストール（インストール先に置かれる案内のもと） | [harness/templates/README.md](harness/templates/README.md) |

| フォルダ | 中身 |
|---|---|
| `factory/` | ファクトリーツール（Go）。run / gate / guard / sensors / lessons / import-ticket / install / uninstall / serve |
| `harness/` | harness-lab 自身の設定・原則・目標・教訓・改善の記録、インストール先のひな形（`templates/`） |
| `tickets/` | チケットの型（TEMPLATE.md）。チケットの実物はサンプルアプリの側 |
| `.github/` | CI・PRとチケットの型・CODEOWNERS、Copilot 用の指示・役割・フック・作業環境 |
| `.claude/` | Claude Code のフック・禁止ルール、スキル5つ、役割3つ（Copilot と共通） |
| `docs/` | 説明ページ。元は `docs/src/`（手で直さず `docs/src/build.sh` で作り直す） |

## 入れたあと、チームで使い始めるまで
1. **守る場所を合わせる：** `harness/factory.json` の `protected`（AIに触らせない場所）と `agentWritable`（触ってよい場所）を自分のリポジトリに合わせる。検証ステージは `gate.skip`・`gate.extra` で入れ替える（入れる手順は上の「自分のリポジトリに入れる」）
2. **コーディングエージェントとメンバーを決める：** `harness/factory.json` の `team.members` に自分を足し、`./factory.sh run --ticket <ID> --member <自分> --agent copilot`（または `claude`）。Copilot のアカウントは各自のものを、それぞれの手元で使う。無人実行してよいかを先に確かめ、CI に guard（`./factory.sh guard`）を入れる
3. **1枚だけ流す：** 完了条件つきのチケットを `./factory.sh import-ticket --json <file>` で入れ、受け入れテストを人が書いてから `run` で1周。エビデンスフォルダの `pr-body.md` と `diff.patch` を読んで、仕組みが期待どおりか確かめる

## ファクトリーを直すとき
- `./factory.sh gate --stage pr` が通ってから push する。静的解析（golangci-lint）・書式・関数の大きさ・アーキテクチャルールもここで見る
- チェックやセンサーを変えたら、サンプルアプリの側で `./factory.sh sensors` を回して、全部発火することを確かめる
- 長すぎる関数（60行・分岐12・引数5を超えるもの）は、今あるものに限って `harness/factory.json` の `size.allow` に載せ、見逃している。この一覧は減らすだけで増やさない。関数を分けたら一覧から消す（消し忘れると落ちる）
- CI は Linux と Windows の両方で回る。Windows で動かない仕組みは必須にしない

## 用語
このリポジトリで使う言葉。どれも一般的な呼び方にそろえてある。

| 用語 | 意味 |
|---|---|
| ファクトリー（ソフトウェアファクトリー） | チケットを AI に渡し、検証して、人の承認に回す仕組み全体。本体は `factory/` の Go のコマンド |
| ハーネス | AI のまわりに置くガイド（AGENTS.md・スキル・役割）とセンサー（テスト・Lint・ガード）の一式 |
| コーディングエージェント | コードを書く AI（Copilot CLI・Claude Code など）。役割はワーカー・レビュアー・マネージャー |
| モックエージェント | 決まったシナリオどおりに動く偽のエージェント。費用をかけずに流れを試す |
| ステージ | 検証パイプラインの段階（smoke・pr・nightly・record・explore・watch・browse） |
| チェック | ステージの中の1つの検査（go-test・gofmt・arch など） |
| 品質ゲート | マージの前に満たす条件。ステージの合格・ガード・人の承認 |
| ガード（guard） | 保護ファイルの変更とテストの弱体化を見つけて止めるチェック |
| センサー | 動いたあとの結果を見るもの（テスト・Lint・ガード）。ガイドと対になる言葉（Martin Fowler の記事） |
| カスタム Lint ルール | `harness/banned-patterns.json` の正規表現のルール。エラー文に修正方法を書く |
| アーキテクチャルール | 層の依存の決まりをテストにしたもの（フィットネス関数）。`harness/architecture.json` |
| 定期スキャン | 毎晩回す脆弱性・使われていないコード・重複・ルールの古さのチェック（watch ステージ） |
| プロパティベーステスト | 画面をシードつきの乱数で操作し、どの状態でも成り立つはずのプロパティ（不変条件）が破れないか探すテスト（explore ステージ） |
| サーキットブレーカー | 進まない・同じ失敗をくり返すときに試行を打ち切る仕組み |
| エビデンス | 実行ごとに残る記録（差分・ログ・判断ログ・PR の説明文）。置き場所はエビデンスフォルダ（`.factory/evidence/`） |
| ハーネスのカバレッジ | センサーにわざとバグを入れて、何割を検出できたか（検出率）と、何割のチェックを確かめたか |
| 発火する | センサーやチェックが問題を検出して落ちること |
| マージキュー | 合格したブランチを1本ずつ main に積んで検証してから取り込む仕組み |
| ラッパースクリプト | `factory.sh`・`factory.ps1`。ファクトリーの本体を探してビルドし、呼び出す |
| インストール先 | `factory install` でハーネスを入れたリポジトリ |
| サンプルアプリ | ハーネスを試す題材（[harness-lab-sample-app](https://github.com/Youcan5142/harness-lab-sample-app)） |

## 参考リンク
読んだ記事・公式ドキュメント・リポジトリは [REFERENCES.md](REFERENCES.md) にまとめた。先頭に「まず読む20本」を置き、残りは「取り入れた（どのファイルに入れたか）」と「載せただけ」に分けてある。

## そのほか
- ライセンスは MIT（[LICENSE](LICENSE)）
