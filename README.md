# harness-lab：ソフトウェアファクトリーの工場とハーネス

## これは何
チケットを入れると、AIが作業し、機械が検証し、証拠つきで人に返ってくる。その「AIのまわりの仕組み（ハーネス）」を、小さく実際に動く形で組んだもの。

- **工場（Go のコマンド、`factory/`）：** チケットごとに作業場所を分け、受け入れテストを固定し、作業AIを呼び、ズルを見張り、検証して、証拠を残す
- **ハーネス：** ほかのリポジトリに入れる AI へのガイド（AGENTS.md・スキル・役割）と見張りの設定。`factory install` で入れ、`factory uninstall` で外す
- **題材アプリは別のリポジトリ：** [harness-lab-sample-app](https://github.com/Youcan5142/harness-lab-sample-app)（Go の API＋React の画面）。工場とハーネスを製品のコードと分けて、会社のリポジトリに入れるときと同じ形で試せるようにした
- **AIは台本どおりに動くモック：** AI代ゼロで流れを確かめられる。`--agent copilot` や `--agent claude` で本物に切り替える

仕組みは7つの層に分けて考えている：①入口（チケット）②判断（指示・原則）③実行（作業AI）④検証 ⑤関門（見張りと人の承認）⑥記録 ⑦改善。

## 初めて読む人へ（この順で読むと迷わない）
1. **この README の「3分で動かす」：** まず1回動かして、証拠フォルダに何が残るかを見る
2. **[docs/index.html](docs/index.html)：** 7つの層と、チケット1枚の流れを図で読む（ダウンロードしてブラウザで開く）
3. **[factory/internal/factory/doc.go](factory/internal/factory/doc.go)：** 工場のコードの地図。ファイルを役割ごとに並べてある
4. **[runner.go の RunWith](factory/internal/factory/runner.go)：** チケット1枚の流れそのもの。用意 → 作業前の確認 → 試行のくり返し → 後始末、の4つに分けてある
5. **[gate.go の stageSteps](factory/internal/factory/gate.go)：** 検証の段ごとに、どの手を回すかの一覧

## 3分で動かす
必要なもの：Go 1.27 以上、Node.js 22 以上、git。Windows は `./factory.sh` を `./factory.ps1` に読み替える。

```bash
git clone https://github.com/Youcan5142/harness-lab
git clone https://github.com/Youcan5142/harness-lab-sample-app   # 隣に置くと工場が見つける（別の場所なら FACTORY_HOME）
cd harness-lab-sample-app
(cd app/web && npm ci)                              # 画面の依存を入れる（最初の1回）
./factory.sh gate --stage pr                        # 普段の検証の段（数秒）
./factory.sh run --ticket T-001 --member alice      # 担当の alice が流す → 台本のAIが3回目で合格
./factory.sh run --ticket T-002 --member alice      # ズルするAI → 見張りが止め、回路ブレーカーが打ち切る
./factory.sh manager report                         # 管理役が割り振り・ぶつかり・分け方の案と日報を出す（反映は人の承認のあと）
./factory.sh sensors                                # わざと壊して、各チェックが本当に鳴るか確かめる
bash harness/verify/atlassian-flow.sh               # 偽の Jira・Bitbucket で Webhook → 工場 → PR → 書き戻し（Linux・Mac）
```

結果は `.factory/evidence/<メンバー>/<チケット>/<時刻>/` に残る（`pr-body.md`・`diff.patch`・`decisions.tsv` など）。

## 自分のリポジトリに入れる
```bash
cd harness-lab
./factory.sh install --target ../my-repo --dry-run          # 何が入るかだけ見る
./factory.sh install --target ../my-repo --with e2e,watch   # 基本セット＋選んだ部品（--with を省くと1つずつ聞く）
./factory.sh uninstall --target ../my-repo                  # 入れたときのままのファイルだけ消す
```
- 基本セット（必須）：AGENTS.md・原則・見張りのルール・検証の段の設定・CI・呼び出し口
- 選べる部品：`e2e`（ブラウザの E2E と録画）、`explore`（探索テスト）、`browse`（agent-browser）、`watch`（常時センサー）、`night`（夜間モード）、`atlassian`（Jira・Bitbucket の設定と見本）
- Windows の PowerShell では `--with "e2e,watch"` のように引用符で囲む（囲まないとカンマで配列になり、1つ目しか渡らない）
- もうあって中身が違うファイルがあれば、何も書かずに違いを見せて止まる。入れたものは `harness/installed.json` に指紋つきで残り、書き換えたファイルは外すときに残る
- 入れる先には工場の本体を置かない。呼び出し口（`factory.sh`・`factory.ps1`）が harness-lab を探してビルドする

## どこに何がある
| 読みたいこと | 場所 |
|---|---|
| 全体の説明（7つの層・1チケットの流れ・検証の段・ファイル地図） | [docs/index.html](docs/index.html)（ダウンロードしてブラウザで開く。スマホでも読める） |
| チームで分担する（担当・ステータス・サブステータスのタグ） | [docs/jira.html](docs/jira.html) |
| 管理役（割り振り・ぶつかり・日報の案。決めるのは人） | [docs/manager.html](docs/manager.html) |
| Copilot・Jira・Bitbucket への読み替え（Webhook の受け口・PR の出口・接続先の差し替え） | [docs/adapt.html](docs/adapt.html)・[harness/examples/](harness/examples/README.md) |
| 参考にした記事・公式ドキュメント・リポジトリ | [REFERENCES.md](REFERENCES.md) |
| AI向けの目次（作業AIが最初に読む） | [AGENTS.md](AGENTS.md) |
| 判断の原則・目標と測り方・失敗から作ったルール | [harness/principles.md](harness/principles.md)・[harness/goals.md](harness/goals.md)・[harness/lessons.md](harness/lessons.md) |
| 作業AIのつなぎ方（mock・copilot・claude） | [harness/agents/README.md](harness/agents/README.md) |
| 入れ替えの見本（Jira などから入れるチケットの JSON） | [harness/examples/](harness/examples/README.md) |
| 画面を手順を決めずに歩き回って壊れ方を探す（探索テスト。性質の書き方・破れたときの見方） | [docs/stages.html#explore](docs/stages.html#explore) |
| ブラウザの道具の使い分け（Playwright・探索テスト・agent-browser・CDP） | [docs/stages.html#browsers](docs/stages.html#browsers)・[.claude/skills/browser-tools](.claude/skills/browser-tools/SKILL.md) |
| 層の決まり・常時センサー・ハーネスのカバー率 | [docs/stages.html#arch](docs/stages.html#arch)・[harness/architecture.json](harness/architecture.json) |
| ハーネスを入れる・外す（入れた先に置かれる案内のもと） | [harness/templates/README.md](harness/templates/README.md) |

| フォルダ | 中身 |
|---|---|
| `factory/` | 工場ツール（Go）。run / gate / guard / sensors / lessons / import-ticket / install / uninstall / serve |
| `harness/` | harness-lab 自身の設定・原則・目標・教訓・改善の記録、入れる先のひな形（`templates/`） |
| `tickets/` | チケットの型（TEMPLATE.md）。チケットの実物は題材アプリの側 |
| `.github/` | CI・PRとチケットの型・CODEOWNERS、Copilot 用の指示・役割・フック・作業環境 |
| `.claude/` | Claude Code のフック・禁止ルール、スキル4つ、役割3つ（Copilot と共通） |
| `docs/` | 説明ページ。元は `docs/src/`（手で直さず `docs/src/build.sh` で作り直す） |

## チームで使うときに最初にやる3手順（入れたあと）
1. **守る場所を合わせる：** `harness/factory.json` の `protected`（AIに触らせない場所）と `agentWritable`（触ってよい場所）を自分のリポジトリに合わせる。検証の段は `gate.skip`・`gate.extra` で入れ替える（入れる手順は上の「自分のリポジトリに入れる」）
2. **作業AIとメンバーを決める：** `harness/factory.json` の `team.members` に自分を足し、`./factory.sh run --ticket <ID> --member <自分> --agent copilot`（または `claude`）。Copilot のアカウントは各自のものを、それぞれの手元で使う。無人実行してよいかを先に確かめ、CI に guard（`./factory.sh guard`）を入れる
3. **1枚だけ流す：** 完了条件つきのチケットを `./factory.sh import-ticket --json <file>` で入れ、受け入れテストを人が書いてから `run` で1周。証拠フォルダの `pr-body.md` と `diff.patch` を読んで、仕組みが期待どおりか確かめる

## 工場を直すとき
- `./factory.sh gate --stage pr` が通ってから push する。静的解析（golangci-lint）・書式・関数の大きさ・層の決まりもここで見る
- 見張りやセンサーを変えたら、題材アプリの側で `./factory.sh sensors` を回して、全部鳴ることを確かめる
- 長すぎる関数（60行・分岐12・引数5を超えるもの）は、今あるものだけ `harness/factory.json` の `size.allow` に載せて見逃している。一覧は減らす一方で、関数を分けたら一覧から消す（消し忘れると落ちる）
- CI は Linux と Windows の両方で回る。Windows で動かない仕組みは必須にしない

## 参考リンク
読んだ記事・公式ドキュメント・リポジトリは [REFERENCES.md](REFERENCES.md)。**まず読む20本**を先頭に置き、残りは「取り入れた（どのファイルに入れたか）」と「載せただけ」に分けてある。

## そのほか
- ライセンスは MIT（[LICENSE](LICENSE)）
