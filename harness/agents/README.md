# コーディングエージェントのつなぎ方

ファクトリーは1回の試行ごとにコーディングエージェントを起動する。どれを使うかは次の順で決まる。

1. `./factory.sh run --ticket T-001 --member alice --agent copilot` の `--agent`
2. 環境変数 `FACTORY_AGENT`（例：`FACTORY_AGENT=claude`）
3. メンバーの既定（`team.members.<名前>.agent`）
4. `harness/factory.json` の `agentCommand`（既定はモックエージェント）

`--agent` の値が `harness/factory.json` の `agents` にある名前なら、その引数の並びで起動する。**シェルを通さない**ので、指示文に引用符や改行があっても壊れず、Windows でも同じに動く。名前でなく空白を含む文字列なら、1行のシェルコマンドとして動かす（昔の書き方）。名前の打ち間違いは、worktree を作る前に止まる。

引数の中の置き換え：

| 書き方 | 置き換わるもの |
|---|---|
| `{prompt_text}` | その回の指示（チケット＋前回の失敗の要点）の中身 |
| `{prompt}` | 指示ファイルのパス |
| `{evidence}` | その回のエビデンスフォルダ（会話の記録を残す場所に使う） |
| `{factory}` | ファクトリーツール自身 |

環境変数 `FACTORY_TICKET` / `FACTORY_ATTEMPT` / `FACTORY_PROMPT_FILE` も渡る。名前に TOKEN・SECRET などを含む環境変数は外して渡す（`agentEnvAllow` にあるものだけ通す）。

## 用意してあるコーディングエージェント
| 名前 | 中身 | メモ |
|---|---|---|
| `mock` | モックエージェント（`_mock/<チケット>/attempt<N>/` をコピーするだけ） | AI代ゼロで流れを確かめる。先頭の `_` は Go のビルドから外すため |
| `copilot` | GitHub Copilot CLI の `-p` 無人実行 | `--allow-tool` で使える道具を絞り、`--deny-tool` で push と依存の追加を止め、`--share` で会話をエビデンスフォルダに残す |
| `handoff` | 外にいる作業者（人や、別に動いているAIのセッション）に1回分を渡して待つ | `.factory/handoff/request.json` の `prompt` だけを読み、`worktree` だけを書き換えて、`done` のファイルを置いてもらう。止まって人に聞くときは `FACTORY_STOP_FILE` に理由。使用量は分からない |
| `claude` | Claude Code の `-p` 無人実行 | `--allowedTools` で道具を絞る |

**このサンプルでは本物のAIは動かしていない。** フラグはバージョンで変わるので、使う前に `copilot --help` / `claude --help` で確かめる。無人実行してよいかは、ライセンスと所属先のルールで先に確かめる。

## モデル・使用量・予算
`agents` の各項目に、役割ごとのモデル・使用量の読み方・予算の渡し方を書ける。

| 項目 | 意味 | 例 |
|---|---|---|
| `models` | 役割（`worker`・`reviewer`・`summary`）ごとのモデル。空ならツールの既定 | Claude Code：`"worker": "sonnet"`、`"summary": "haiku"` |
| `modelArgs` | モデルを渡す引数。モデルが空なら付けない | `["--model", "{model}"]`（Copilot CLI・Claude Code とも） |
| `usage` | 使用量の読み方 | `claude-json`（Claude Code の `--output-format json`）、`file`（`FACTORY_USAGE_FILE` に書いた JSON）、空＝不明 |
| `budgetArgs` | 残りの予算を道具自身の上限として渡す | Claude Code：`["--max-budget-usd", "{budget_left}"]` |

- 1チケットの予算は `budget`（`maxCostUSDPerTicket`・`maxTokensPerTicket`）。試行の合計が届いたら次の試行をせずに止める。その場で変えるなら `run --max-cost 0.5`
- 今ファクトリーが使う役割は `worker` だけ。`reviewer`・`summary` は CI のAIレビューなどから使うための置き場所
- その場だけモデルを変えるなら環境変数 `FACTORY_MODEL`
- 使用量と費用は `run.json` の `usage` と PR の説明文に出る。数字は道具が出す見積もりで、請求額とずれることがある
- Copilot CLI の使用量：`-p` は既定で終わりに統計を出す（`-s` を付けると消える。このサンプルは付けない）。`--output-format=json` の JSONL にトークンの項目があれば拾い、なければ「不明」（項目名は公式に未記載・未確認）
- Copilot CLI の上限：`budget.maxAICreditsPerAttempt` に30以上を書くと `--max-ai-credits` を渡し、1回の試行の中で Copilot 自身が止まる。ファクトリーの予算（試行のあいだで止める）と一緒に使う。不明のまま止めたいときは `stopWhenUnknown: true`
- モックエージェント（`mock`）は擬似の使用量を出すので、予算で止まる流れを AI代ゼロで確かめられる（`./factory.sh run --ticket T-001 --member alice --max-cost 0.1`）

## Copilot と Claude Code で何が効くか
止めたいことは同じでも、Copilot と Claude Code では止め方が違う。どちらでも止められないものは、書かれたあとでファクトリーのガード（`factory guard`）が見つける。

| 止めたいこと | Copilot | Claude Code | 最後に止めるもの |
|---|---|---|---|
| 保護ファイル（テスト・チケット・設定）を書く | `.github/hooks/factory.json` の preToolUse → `factory hook-copilot` | `.claude/settings.json` の PreToolUse → `factory hook-protect` | guard（差分で見る） |
| push・依存の追加・`--no-verify` | 同じフック（`agentDenyCommands`）と `--deny-tool` | `settings.json` の deny | guard と CI |
| 終わる前に smoke を回す | 指示（copilot-instructions.md）だけ。続けさせるフックは**未確認** | Stop フック → `factory hook-stop` | ファクトリーが毎回 gate を回す |
| 役割（ワーカー・レビュアー） | `.github/agents/*.agent.md` | `.claude/agents/*.md` | 本文がずれると gate の docs で落ちる |
| スキル | `.claude/skills` をそのまま読む（公式ドキュメントに記載。動作は**未確認**） | `.claude/skills` | なし（お願い） |

注意：
- Copilot のフックは**時間切れになると通してしまう**（公式の hooks reference）。最初の1回はファクトリーツールのビルドに時間がかかるので `timeoutSec` を 120 にし、cloud agent では `copilot-setup-steps.yml` で先にビルドしている
- Copilot が渡す道具の名前（`edit`・`create`・`bash` など）と引数の名前（`path`・`command`）は、公式の例から読み取ったもので、全部は**未確認**。`hook-copilot` は `path`・`file_path`・`filePath`・`paths` のどれでも見て、読めない入力は止める
- 禁止コマンドの判定は文字列を含むかどうかだけ。シェルの書き方を工夫すればすり抜けられるので、最後に頼れるのは guard と CI

## マネージャー（manager）

`./factory.sh manager report` が呼ぶマネージャーエージェントは `harness/factory.json` の `manager.agentCommand` で決める（既定はシナリオの `{factory} mock-manager`）。

- 渡すもの：`{input}`（環境変数 `FACTORY_MANAGER_INPUT`）にチケット・日報・決まった手順の案の JSON
- 返してもらうもの：`{output}`（`FACTORY_MANAGER_OUTPUT`）に `{"splits":[…],"notes":"…"}` の JSON だけ
- ファクトリーは使い捨ての worktree で動かし、前後でチケット・設定・チケットの状態を比べる。変わっていたら元に戻し、案は1つも使わない
- フックは環境変数 `FACTORY_ROLE=manager` を見て、提案の置き場所の外への書き込みと、`manager.allowCommands` にないコマンドを止める
- 役割定義は [.claude/agents/manager.md](../../.claude/agents/manager.md) と [.github/agents/manager.agent.md](../../.github/agents/manager.agent.md)
- 本物のAIにするコマンドの形（未確認・例）：Claude Code なら `claude -p --model haiku --allowedTools Read,Write "…"`、Copilot CLI なら `copilot -p "…" --deny-tool shell`。どちらも、指示文で「{input} を読んで {output} に JSON を書く」と頼む
