# harness-lab：ソフトウェアファクトリーのサンプル（Go＋React）

## これは何
チケットを入れると、AIが作業し、機械が検証し、証拠つきで人に返ってくる。その「AIのまわりの仕組み（ハーネス）」を、小さく実際に動く形で組んだサンプル。

- **工場ツール（Go）：** チケットごとに作業場所を分け、受け入れテストを固定し、作業AIを呼び、ズルを見張り、検証して、証拠を残す
- **サンプルアプリ（Go の API＋React の画面）：** 工場に流す題材。IPアドレスの計算をする小さなアプリ
- **AIは台本どおりに動くモック：** AI代ゼロで流れを確かめられる。`--agent copilot` や `--agent claude` で本物に切り替える

仕組みは7つの層に分けて考えている：①入口（チケット）②判断（指示・原則）③実行（作業AI）④検証 ⑤関門（見張りと人の承認）⑥記録 ⑦改善。

## 3分で動かす
必要なもの：Go 1.24 以上、Node.js 22 以上、git。Windows は `./factory.sh` を `./factory.ps1` に読み替える。

```bash
cd app/web && npm ci && cd ../..   # 画面の依存を入れる（最初の1回）
./factory.sh gate --stage pr       # 普段の検証の段（数秒）
./factory.sh tickets               # チケットの担当・ステータス・サブステータスのタグを見る
./factory.sh run --ticket T-001 --member alice   # 担当の alice が流す → 台本のAIが3回目で合格
./factory.sh run --ticket T-002 --member alice   # ズルするAI → 見張りが止め、回路ブレーカーが打ち切る
./factory.sh run --ticket T-003 --member alice   # 担当は bob なので、alice では動かない
./factory.sh manager report        # 管理役が割り振り・ぶつかり・分け方の案と日報を出す（反映は人の承認のあと）
./factory.sh sensors               # わざと壊して、各チェックが本当に鳴るか確かめる
```

結果は `.factory/evidence/<メンバー>/<チケット>/<時刻>/` に残る（`pr-body.md`・`diff.patch`・`decisions.tsv` など）。流したチケットはサブステータスが変わるので、もう一度流すときは `./factory.sh tickets reset --ticket T-001` で最初の状態に戻す。

## どこに何がある
| 読みたいこと | 場所 |
|---|---|
| 全体の説明（7つの層・1チケットの流れ・検証の段・ファイル地図） | [docs/index.html](docs/index.html)（ダウンロードしてブラウザで開く。スマホでも読める） |
| チームで分担する（担当・ステータス・サブステータスのタグ） | [docs/jira.html](docs/jira.html) |
| 管理役（割り振り・ぶつかり・日報の案。決めるのは人） | [docs/manager.html](docs/manager.html) |
| Copilot・Jira・Bitbucket への読み替え | [docs/adapt.html](docs/adapt.html) |
| 参考にした記事・公式ドキュメント・リポジトリ | [REFERENCES.md](REFERENCES.md) |
| AI向けの目次（作業AIが最初に読む） | [AGENTS.md](AGENTS.md) |
| 判断の原則・目標と測り方・失敗から作ったルール | [harness/principles.md](harness/principles.md)・[harness/goals.md](harness/goals.md)・[harness/lessons.md](harness/lessons.md) |
| 作業AIのつなぎ方（mock・copilot・claude） | [harness/agents/README.md](harness/agents/README.md) |
| 入れ替えの見本（Jira などから入れるチケットの JSON） | [harness/examples/](harness/examples/README.md) |
| 画面を手順を決めずに歩き回って壊れ方を探す（探索テスト。性質の書き方・破れたときの見方） | [docs/stages.html#explore](docs/stages.html#explore)・[harness/verify/README.md](harness/verify/README.md) |
| ブラウザの道具の使い分け（Playwright・探索テスト・agent-browser・CDP） | [docs/stages.html#browsers](docs/stages.html#browsers)・[.claude/skills/browser-tools](.claude/skills/browser-tools/SKILL.md) |
| 層の決まり・常時センサー・ハーネスのカバー率 | [docs/stages.html#arch](docs/stages.html#arch)・[harness/architecture.json](harness/architecture.json) |
| ガイドとセンサーだけを新しいリポジトリに写す（ひな形） | [harness/templates/README.md](harness/templates/README.md) |

| フォルダ | 中身 |
|---|---|
| `app/api`・`app/web` | サンプルアプリ（Go の API と React の画面） |
| `factory/` | 工場ツール（Go）。run / gate / guard / sensors / lessons / import-ticket / scaffold |
| `harness/` | 工場の設定（`factory.json`）・禁止パターン・原則・目標・教訓・台本AI |
| `tickets/` | チケット（完了条件つき）と受け入れテスト |
| `.github/` | CI・PRとチケットの型・CODEOWNERS、Copilot 用の指示・役割・フック・作業環境 |
| `.claude/` | Claude Code のフック・禁止ルール、スキル4つ、役割3つ（Copilot と共通） |
| `docs/` | 説明ページ。元は `docs/src/`（手で直さず `docs/src/build.sh` で作り直す） |

## チームで使うときに最初にやる3手順
1. **守る場所を合わせる：** `harness/factory.json` の `protected`（AIに触らせない場所）と `agentWritable`（触ってよい場所）を自分のリポジトリに合わせる。検証の段は `gate.skip`・`gate.extra` で入れ替える。ガイドとセンサーだけを新しいリポジトリに写すなら `./factory.sh scaffold --dest <フォルダ> --module <Goのモジュール名>`
2. **作業AIとメンバーを決める：** `harness/factory.json` の `team.members` に自分を足し、`./factory.sh run --ticket <ID> --member <自分> --agent copilot`（または `claude`）。Copilot のアカウントは各自のものを、それぞれの手元で使う。無人実行してよいかを先に確かめ、CI に guard（`./factory.sh guard`）を入れる
3. **1枚だけ流す：** 完了条件つきのチケットを `./factory.sh import-ticket --json <file>` で入れ、受け入れテストを人が書いてから `run` で1周。証拠フォルダの `pr-body.md` と `diff.patch` を読んで、仕組みが期待どおりか確かめる

## 参考リンク
約100本を7つの層ごとにまとめた一覧は [REFERENCES.md](REFERENCES.md)。最初に読むなら次の4本。

1. [「ソフトウェアファクトリー」とは結局何か](https://atmarkit.itmedia.co.jp/ait/articles/2611/25/news002.html)（@IT）：日本語で一番まとまった解説
2. [Harness engineering for coding agent users](https://martinfowler.com/articles/harness-engineering.html)（Birgitta Böckeler）：ガイドとセンサーの考え方
3. [openai/symphony](https://github.com/openai/symphony)：チケットを監視して隔離した作業場所でAIを動かす参考実装
4. [Copilot CLIをプログラムから動かす](https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically)（GitHub公式）：無人実行と許可の絞り方

## そのほか
- ライセンスは MIT（[LICENSE](LICENSE)）
