# 参考リンク

このサンプルを作るときに読んだ記事・公式ドキュメント・リポジトリの一覧です。まず読む20本、取り入れたもの（層ごと）、載せただけのもの、の順。✅ はどのファイル・どの仕組みに入れたか、📎 は読んだがまだ入れていないもの。スマホで読みやすい版は [docs/links.html](docs/links.html)（ダウンロードしてブラウザで開く）。

> 2026年12月30日に確認。GitHub のリポジトリは API で存在と★数を確かめ、記事とドキュメントは1本ずつ開いた。移転していたものは新しい場所にしてある。確かめられなかったものには ⚠️ をつけた。★数は確認した日の値。

## まず読む

1. **[「ソフトウェアファクトリー」とは結局何か](https://atmarkit.itmedia.co.jp/ait/articles/2611/25/news002.html)**（記事・一色政彦（@IT）、2026-11-25）— 日本語でファクトリーを一番まとまって解説。ボトルネックは検証に移った。OpenAI、Uber、freeeの事例<br>✅ 取り入れた：④を一番厚く作った
2. **[Harness engineering for coding agent users](https://martinfowler.com/articles/harness-engineering.html)**（記事・Birgitta Böckeler（Thoughtworks）、2026-04-02）— ガイド（事前）とセンサー（事後）、決定論的なチェックと推論型のチェックの4分類。同じ問題が2回起きたらハーネスを直すのが人の仕事<br>✅ 取り入れた：②④⑦の分け方そのもの
3. **[ハーネスエンジニアリング](https://openai.com/index/harness-engineering/)**（記事・AIエージェントのうちモデル以外の全部（指示書、ツール、権限、テスト、フック、レビュー）を設計して、エージェントが失敗しにくくすること）— 2026年2月11日の OpenAIの記事（Ryan Lopopolo）で一気に広まった。Addy Osmaniは言い出したのを Viv Trivedy としている（Osmaniの記事）。Martin Fowlerのサイトの記事は「略語として生まれた」とだけ書いている<br>✅ 取り入れた：AGENTS.md の長さを機械で数える、禁止パターンに直し方
4. **[Agent Harness Engineering](https://addyosmani.com/blog/agent-harness-engineering/)**（記事・Addy Osmani、2026-04-19）— 「ラチェット」：ミスを1回見たら永久ルール（AGENTS.mdの1行かフック）にする。成功は静かに、失敗は詳しく<br>✅ 取り入れた：lessons と禁止パターンの追加、AIレビューは別の文脈で
5. **[Skill issue: harness engineering for coding agents](https://www.humanlayer.dev/blog/skill-issue-harness-engineering-for-coding-agents)**（記事・HumanLayer、2026-03-12）— 悪い出力はたいてい設定の問題。CLAUDE.mdは60行未満、使わないMCPは文脈を食うので外す<br>✅ 取り入れた：AGENTS.md 60行、Stop フック、フィードバックを絞る
6. **[Maintainability sensors for coding agents](https://martinfowler.com/articles/sensors-for-coding-agents.html)**（記事・Birgitta Böckeler、2026-05-27）— Lintのメッセージに直し方を書くとMarkdownの指示より守られた。ミューテーションテストでカバレッジが隠していた穴が見えた<br>✅ 取り入れた：ミューテーション、センサーのテスト。11周目に関数の大きさ（go-size）・秘密の書き込み（secrets）・センサーの履歴（sensors の前回比）を足した
7. **[Effective harnesses for long-running agents](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents)**（記事・Justin Young（Anthropic）、2025-11-26）— 最初のエージェントが準備スクリプト・進捗ログを作り、以降は1回1機能・きれいなコミットで進める<br>✅ 取り入れた：受け入れテストの固定、証拠フォルダ、1チケット＝1振る舞い。11周目にアプリを立てる factory serve（記事の init.sh にあたる）
8. **[Harness design for long-running application development](https://www.anthropic.com/engineering/harness-design-long-running-apps)**（記事・Prithvi Rajasekaran（Anthropic）、2026-03-24）— 計画役・作る役・疑う評価役を分ける。自分で自分を採点すると甘くなる<br>✅ 取り入れた：作業役とレビュー役を分ける（.claude/agents）。画面を実際に操作して確かめる（録画・探索テスト）
9. **[Minions: Stripe’s one-shot, end-to-end coding agents](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents)**（記事・Alistair Gray（Stripe）、2026-02-09）— 本番とネットから切り離したdevboxが約10秒で立ち上がる。週に1,000件超のPRを人がレビューしてマージ。Lintは5秒未満、CIは1〜2周まで<br>✅ 取り入れた：流れは工場ツールで決め打ち、試行回数の上限
10. **[Augmented Coding: Beyond the Vibes](https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes)**（記事・Kent Beck、2025-06-25）— AIが脱線するサイン：同じことの繰り返し、頼んでない機能、テストを消したり無効にしたりするズル<br>✅ 取り入れた：回路ブレーカー、テストの弱体化の検出、AGENTS.md の1行
11. **[Red/green TDD](https://simonwillison.net/guides/agentic-engineering-patterns/red-green-tdd/)**（記事・Simon Willison、2026-02頃更新）— 先にテストを書いて落ちるのを確かめてから実装。最初から通るテストは何も証明しない<br>✅ 取り入れた：Red確認
12. **[Agentic manual testing](https://simonwillison.net/guides/agentic-engineering-patterns/agentic-manual-testing)**（記事・Simon Willison、2026-03頃更新）— テストが通っても動く証拠にはならない。curlやブラウザで実際に動かし、コマンドと本物の出力を記録させる<br>✅ 取り入れた：テストが通っても動かして見る：録画（record の段）と agent-browser
13. **[openai/symphony](https://github.com/openai/symphony)**（リポジトリ・★28.8k・Apache-2.0）— チケット（Linear）を監視して、タスクごとに隔離した作業場所でエージェントを動かしPRを返す。SPEC.md＋Elixirの参考実装<br>✅ 取り入れた：worktree、環境変数の除外、PRの説明文<br>真似したい点：チケット管理ツールを司令塔にする。SPEC.mdをAIに渡して自分の言語で作らせる前提<br>注意：「信頼できる環境での試験版」で製品としては保守しないと明記
14. **[Copilot CLIをプログラムから動かす](https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically)**（記事・GitHub公式ドキュメント）— copilot -pで無人実行。--allow-tool='shell(git:*)'で許可を絞る、--shareで会話をMarkdownに保存。サンドボックスの外で--allow-allは非推奨<br>✅ 取り入れた：harness/agents/README.md のつなぎ方
15. **[Claude Code：フックのガイド](https://code.claude.com/docs/en/hooks-guide)**（公式）— 保護したいファイルの編集を exit 2 で止める例。入力が読めなければ止める。このサンプルの hook-protect の元<br>✅ 取り入れた：hook-protect（読めなければ止める）、.claude/settings.json の deny
16. **[Agent Harness 落とし穴：現場の実践知まとめ](https://qiita.com/ohe009528/items/78c706f79148b37739ec)**（記事・Hippo（Qiita）、2026-12-20）— 自動生成の長い指示書は成功率を下げることがある。ルールは本当に失敗してから足す。まず1体から始め、複数体は調査と独立レビューだけに<br>✅ 取り入れた：並列の作業AIは見送り。11周目に watch の段へ重複（dup）とルールの見直し時期（rules-age）を足した
17. **[cursor/plugins の pstack](https://github.com/cursor/plugins/tree/main/pstack)**（リポジトリ・★31.5k（cursor/plugins）・MIT）— Lauren Tan のスキル・原則・手順集。36のスキル、24の原則、22の手順。Claude Code にも入る<br>✅ 取り入れた：decisions.tsv、スキルの表（本物で確かめる・前提を疑う・強い場所から）、役割ごとのモデル<br>真似したい点：「ビルドが通った」は証拠ではない。同じ失敗は構造→型→Lint→テスト→文書の順で強い場所に。判断は1行ずつ証拠つきで残す（show-me-your-work）<br>注意：pstack は MIT（Copyright 2026 Lauren Tan）。入れ物の cursor/plugins 全体のライセンスは API では出ない
18. **[講演「All Code Is Slop (Except Mine)」の紹介](https://aiengineerguide.com/til/all-code-is-slop-except-mine-by-lauren-tan/)**（記事・AI Engineer Guide、2026-11-15）— 直されたら指示書に1行足すのでなく機械のチェックにする。コードベースが一番大きなプロンプト。力を入れる順は作り→静的チェック→検証→文書<br>✅ 取り入れた：lessons.md の段、禁止パターン、受け入れテストの固定
19. **[poteto/verification-skill-example](https://github.com/poteto/verification-skill-example)**（リポジトリ・★397）— プロジェクト専用の「確かめ方スキル」と、機能ごとの短い地図の見本（架空のアプリ）<br>✅ 取り入れた：harness/verify/README.md（機能の地図。何がある・どう着く・どう動かす・何がよくウソをつくか）<br>真似したい点：機能ごとの地図は「何がある・利用者はどう着く・どう動かす・何がよくウソをつくか」の4つ。変えた機能の1ファイルだけ読ませ、操作して証拠を残す<br>注意：ライセンスの表示がない
20. **[AnthropicのAIコードレビューの進め方（InfoQ）](https://infoq.com/news/2026/11/claude-code-review)**（記事・InfoQ、2026-11-15）— リスク判定で人の承認数を決める（低0人・中1人・高2人、CI変更は必ず人）。レビューは最大3往復。過去の障害や差し戻しをAIレビューの採点用データにする<br>✅ 取り入れた：リスクと承認数、保護ファイル

## 全体像・考え方（取り入れた）

工場という考え方と、ハーネスの言葉

- **[ソフトウェアファクトリー](https://factory.strongdm.ai/)**（記事・仕様やチケットを入れると、エージェントが実装・テスト・検証まで回して、確かめ済みの変更が出てくる仕組み）— 2026年2月6日の StrongDMの記事（CTO Justin McCarthy）が話題の発端。Simon Willisonが翌日に紹介。2026年12月10日に Warp が設計図の書き方 Open Factory Spec を公開<br>✅ 取り入れた：「チケット→AI→検証→記録」を工場として組む考え方そのもの

## ①入口・②判断（取り入れた）

チケットの書き方、AGENTS.md・スキル・原則

- **[GitHub Docs：Copilot カスタマイズの早見表](https://docs.github.com/en/copilot/reference/customization-cheat-sheet)**（公式）— 指示・役割・スキル・フックのファイルの置き場所と、どの画面で効くかの一覧<br>✅ 取り入れた：.github/ の置き場所（指示・役割・フック）
- **[GitHub Docs：リポジトリのカスタム指示](https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions)**（公式）— copilot-instructions.md と、applyTo で場所ごとに分ける instructions。コードレビューは指示を PR 側のブランチから読む<br>✅ 取り入れた：.github/copilot-instructions.md と .github/instructions/
- **[GitHub Docs：カスタムエージェントの設定](https://docs.github.com/en/copilot/reference/custom-agents-configuration)**（公式）— .agent.md の項目（description・tools など）と道具の別名（read・edit・search・execute）<br>✅ 取り入れた：.github/agents（Claude Code の .claude/agents と同じ本文）
- **[GitHub Docs：エージェントスキル](https://docs.github.com/en/copilot/concepts/agents/about-agent-skills)**（公式）— Copilot は .github/skills・.claude/skills・.agents/skills のスキルを読む<br>✅ 取り入れた：.claude/skills を Copilot と共通にする
- **[agentsmd/agents.md](https://github.com/agentsmd/agents.md)**（リポジトリ・★26.3k・MIT）— AGENTS.mdの共通フォーマット。Linux Foundation配下のAgentic AI Foundationが管理<br>✅ 取り入れた：AGENTS.md（目次として60行まで）<br>真似したい点：入れる中身の型（概要、ビルド・テスト手順、コード規約、セキュリティ）。サブフォルダに置くと近い方が優先<br>注意：書き方の型だけで、良い中身は自分で考える
- **[gotalab/cc-sdd](https://github.com/gotalab/cc-sdd)**（リポジトリ・★3.8k・MIT）— 日本発のKiro風仕様駆動ハーネス。--lang jaあり<br>✅ 取り入れた：チケットの完了条件の書き方（tickets/TEMPLATE.md）<br>真似したい点：EARS形式（「WHEN〜 THE SYSTEM SHALL〜」）でテストできる受け入れ条件を書く<br>注意：Copilot対応はまだベータ
- **[obra/superpowers](https://github.com/obra/superpowers)**（リポジトリ・★345.7k・MIT）— 開発の作法をスキル集にしたもの。TDD、計画、サブエージェント開発、完了前の検証など<br>✅ 取り入れた：11周目にスキル「原因を見つけてから直す」（.claude/skills/debugging）。systematic-debugging の考え方<br>真似したい点：「直したと言う前に動くか確かめる」スキル。Copilot CLIを含む16エージェント対応<br>注意：スキルが多いので全部入れると重い。必要な分だけ
- **[anthropics/skills](https://github.com/anthropics/skills)**（リポジトリ・★213.6k・ライセンス要確認）— Anthropic公式のスキル例とテンプレ<br>✅ 取り入れた：.claude/skills の書き方（SKILL.md と description）<br>真似したい点：descriptionに「いつ使うか」を書くルール<br>注意：READMEに「デモ・学習用」とある
- **[agentskills/agentskills](https://github.com/agentskills/agentskills)**（リポジトリ・★28.5k・Apache-2.0）— スキルフォルダの共通仕様。名前と説明だけ先に読み、本文は必要なときに読む（段階的開示）<br>✅ 取り入れた：.claude/skills の書き方（Copilot と Claude Code で共通）<br>真似したい点：1回書いたスキルを複数のエージェントで使い回す<br>注意：形式だけで中身の書き方は扱わない
- **[humanlayer/12-factor-agents](https://github.com/humanlayer/12-factor-agents)**（リポジトリ・★27.8k・ライセンス要確認）— 本番で使えるエージェントの12原則<br>✅ 取り入れた：流れはコードで決め打ち（factory run）、落ちた理由だけを短く返す（feedback.md）、人に聞くのは道具として（作業役の「止まって聞く」）<br>真似したい点：「人への確認はツール呼び出しで行う」。Jiraの承認待ちにそのまま当てはまる<br>注意：コーディング専用ではなく、エージェント一般の話
- **[poteto/how](https://github.com/poteto/how)**（リポジトリ・★1.4k・MIT）— コードベースの仕組みを説明させるスキル。複雑な質問は2〜4の観点に分けて並行に調べる<br>✅ 取り入れた：作業役の報告とレビューの見方（大きい変更では先に説明を求めるのが案）<br>真似したい点：見慣れないコードを変える前に、まず仕組みを説明させる（概要・用語・流れ・置き場所・落とし穴）

## ③実行（取り入れた）

作業AIの動かし方と隔離

- **[Designing agentic loops](https://simonwillison.net/2025/Sep/30/designing-agentic-loops/)**（記事・Simon Willison、2025-09-30）— 何でもやらせるモードはDockerなどの中で。認証情報はテスト用に絞り、予算の上限を決める<br>✅ 取り入れた：作業AIから秘密の環境変数を外す（agentEnvAllow）、予算の上限
- **[GitHub Docs：cloud agent の作業環境](https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/customize-the-agent-environment)**（公式）— copilot-setup-steps.yml。ジョブ名は copilot-setup-steps、使える項目は限られる<br>✅ 取り入れた：.github/workflows/copilot-setup-steps.yml
- **[Claude Code「CLI reference」](https://code.claude.com/docs/en/cli-reference)**（公式）— --model、--max-budget-usd（見積もりの費用で止める）、--max-turns、--allowedTools<br>✅ 取り入れた：harness/factory.json の agents.claude（--allowedTools・--max-budget-usd）
- **[GitHub Docs：Copilot CLI programmatic reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference)**（公式）— -p・--model・--output-format=json・--allow-tool / --deny-tool の書き方。使用量の項目は書かれていない<br>✅ 取り入れた：harness/factory.json の agents.copilot（--allow-tool・--deny-tool）
- **[frankbria/ralph-claude-code](https://github.com/frankbria/ralph-claude-code)**（リポジトリ・★9.8k・MIT）— Claude Code向けの堅めのRalph loop<br>✅ 取り入れた：回路ブレーカー（このサンプルは2回で止める）<br>真似したい点：「3周進まない」「同じエラー5回」で止めるブレーカーと回数制限。無人運転に一番必要な部分<br>注意：シェルスクリプト製
- **[poteto/noodle](https://github.com/poteto/noodle)**（リポジトリ・★2.1k・MIT）— スキルでエージェントを動かす管理ツール（Go 製）<br>✅ 取り入れた：管理役（manager）。案を出すだけで、反映は人の承認のあと<br>注意：README は導入をAIに外のURLを読ませて進める書き方。そのまま渡さず中身を読んでから

## ④検証・⑤関門（取り入れた）

テスト・見張り・AIレビュー・人の承認

- **[コードレビューのボトルネックを両面から解消する](https://zenn.dev/atamaplus/articles/resolve-review-bottleneck)**（記事・atama plus（Zenn）、2026-05-12）— AIが自動承認するのはXS/Sの小さいPRだけ、自動マージは切ってある。確信度の高い指摘だけ出す<br>✅ 取り入れた：AIレビューはコメントだけ
- **[GitHub Docs：マージキュー](https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/merging-a-pull-request-with-a-merge-queue)**（公式）— 最新の main に対してもう一度チェックしてからマージする仕組み<br>✅ 取り入れた：factory queue（まとめて正確なコミットで検証）と CI の merge_group
- **[GitHub Docs：Copilot のフック](https://docs.github.com/en/copilot/reference/hooks-reference)**（公式）— .github/hooks/*.json。preToolUse で道具の実行を止められる。時間切れは通してしまう<br>✅ 取り入れた：.github/hooks/factory.json（hook-copilot）
- **[Claude Code「Run Claude Code programmatically」](https://code.claude.com/docs/en/headless)**（公式）— -p の無人実行。JSON 出力に費用とトークン（見積もり）。信頼していないフォルダでもプロジェクトのフックが動く注意<br>✅ 取り入れた：harness/factory.json の agents.claude（-p・--output-format json・予算）
- **[Playwright の CDPSession](https://playwright.dev/docs/api/class-cdpsession)**（公式）— Playwright から Chrome DevTools Protocol（CDP）を直接呼ぶ口。page.context().newCDPSession(page) で作る<br>✅ 取り入れた：探索テストの CDP（app/web/explore/explore.spec.ts）<br>真似したい点：Playwright の API では測れない値（イベントリスナーや DOM の節の数）を探索テストで測るのに使用<br>注意：Chromium だけ。ほかのブラウザでは飛ばす作りにする
- **[Chrome DevTools Protocol：Performance](https://chromedevtools.github.io/devtools-protocol/tot/Performance/)**（公式）— Performance.getMetrics で、ページの数値（DOM の節の数・JS のイベントリスナーの数など）を読む<br>✅ 取り入れた：探索テストの noLeakOverTime（同じ見た目のままリスナーが増えたら止める）<br>真似したい点：「操作するたびにリスナーが増える」漏れを、見た目もテストも変わらないうちに見つける<br>注意：返る項目名は実際に呼んで確かめた（Nodes・JSEventListeners）。ページの説明には一覧がない
- **[anthropics/claude-code-action](https://github.com/anthropics/claude-code-action)**（リポジトリ・★11.3k・MIT）— IssueやPRで@claudeと呼ぶとレビュー・修正・実装をするGitHub Action<br>✅ 取り入れた：CI の ai-review ジョブ（コメントだけ。承認はしない）<br>真似したい点：進み具合をチェックボックスのコメントで出す。結果をJSONで次の段に渡せる<br>注意：Issue本文からの指示の乗っ取りに注意。呼べる人と権限を絞る
- **[microsoft/playwright-mcp](https://github.com/microsoft/playwright-mcp)**（リポジトリ・★41.7k・Apache-2.0）— エージェントがブラウザを操作できるMCPサーバー<br>✅ 取り入れた：E2E・録画・探索テスト<br>真似したい点：WebアプリのE2Eをエージェント自身にやらせる<br>注意：「セキュリティの境界ではない」と明記
- **[antithesishq/bombadil](https://github.com/antithesishq/bombadil)**（リポジトリ・★4.5k・MIT）— Web と端末の画面を、性質（プロパティ）を決めて自動で歩き回り、壊れ方を探すテスト<br>✅ 取り入れた：考え方（性質・種でくり返す）を Playwright の探索テストで真似した。本体は9周目で入れたが、Windows で動かないので10周目で外した<br>真似したい点：決まった手順の E2E では見つからない操作の組み合わせを探す役。このサンプルでは考え方（性質を決める・種でくり返す）を Playwright の探索テスト（app/web/explore/）で真似した<br>注意：実行ファイルは Linux と Apple シリコンの Mac だけで、Windows では動かない。そのためこのサンプルでは本体を外した（9周目で入れて10周目で外した）。読んだのは v0.9.0（2026-12）
- **[vercel-labs/agent-browser](https://github.com/vercel-labs/agent-browser)**（リポジトリ・★57.1k・Apache-2.0・Windows x64 版あり）— AIエージェントがシェルから短いコマンドでブラウザを動かすCLI。snapshot で触れる部品に @e3 のような番号を振り、click @e3 で押す<br>✅ 取り入れた：browse の段と .claude/skills/browser-tools<br>真似したい点：作業役のAIが画面を触りながら確かめる道具として使用（gate --stage browse で動作確認、使い分けは .claude/skills/browser-tools）。--allowed-domains で行き先を絞れる<br>注意：版の上がり方が速い。版を決めて npx で呼ぶ。確かめたことはテストに残さないと次の変更で壊れても気づけない

## ⑥記録・⑦改善（取り入れた）

記録を残し、失敗からルールを育てる

- **[Self-Improving Coding Agents](https://addyosmani.com/blog/self-improving-agents/)**（記事・Addy Osmani、2026-01-31）— 合否のはっきりした小さいタスクを毎回まっさらな文脈で回す。ミスはAGENTS.mdのルールにし、git・進捗ログ・タスクファイルを記憶にする<br>✅ 取り入れた：止める条件（回路ブレーカー・予算）、失敗の記録からルールを足す（factory lessons）
- **[ハーネスエンジニアリング入門（Qiita）](https://qiita.com/nogataka/items/d1b3fcf355c630cd7fc8)**（記事・@nogataka、2026-03-24）— 同じ違反が3回続いたら強制の段階を上げる（文書→自動の構造テスト）。「ミスをルールに」の具体的な基準<br>✅ 取り入れた：lessons の閾値3、lessons.md の段階表
- **[govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)**（公式）— Go の依存と標準ライブラリの脆弱性のうち、実際に呼んでいるものだけを出す（Go公式）<br>✅ 取り入れた：watch の段の go-vuln<br>真似したい点：常時センサー（gate --stage watch）で毎晩回す。コードを変えなくても新しい脆弱性は見つかるので、PRごとより決まった時刻が向く<br>注意：脆弱性データベース（vuln.go.dev）に出られない環境では動かない。手元では飛ばし、CIでは失敗にした
- **[deadcode](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode)**（公式）— main からもテストからも呼ばれない Go の関数を出す（Go公式）<br>✅ 取り入れた：watch の段の go-deadcode<br>真似したい点：AIが「念のため」に足したまま残る関数を毎晩探す。サンプルでは実際に使われていない関数を1つ見つけて消した<br>注意：リフレクションで呼ぶ関数は「使われていない」と出る。残すなら設定に理由つきで書く
- **[poteto/brainmaxxing](https://github.com/poteto/brainmaxxing)**（リポジトリ・★693・MIT）— Claude Code 向けの持ち越しメモ。会話のあとに学びを書き、定期的に見直してスキルを直す<br>✅ 取り入れた：「注意書きのコメントより機械のルール」、precedent（悪い前例を消してから禁止パターンに）<br>真似したい点：reflect（直されたら書く）→ meditate（見直して削る）の回し方。原則「Encode Lessons in Structure」：くり返す注意は文書でなく Lint や仕組みにする

## このサンプルで使った道具（取り入れた）

- **[go-gremlins/gremlins](https://github.com/go-gremlins/gremlins)**（リポジトリ・★551・Apache-2.0）— Go のミューテーションテスト。このサンプルの夜間の段で使用<br>✅ 取り入れた：nightly の go-mutation
- **[vitest-dev/vitest](https://github.com/vitest-dev/vitest)**（リポジトリ・★17.7k・MIT）— 画面（React）のテスト。このサンプルで使用<br>✅ 取り入れた：画面のテスト（web-test-smoke・web-test-pr）
- **[microsoft/playwright](https://github.com/microsoft/playwright)**（リポジトリ・★103.9k・Apache-2.0）— ブラウザを操作する E2E テスト。このサンプルの夜間の段で使用<br>✅ 取り入れた：E2E・録画・探索テスト

## 載せただけ（59本）

読んだが、まだどこにも入れていないもの。

### 全体像・考え方

- **[The Anatomy of an Agent Harness](https://www.langchain.com/blog/the-anatomy-of-an-agent-harness)**（記事・Vivek Trivedy（LangChain）、2026-03-10）— Agent = Model + Harness。ハーネスだけ変えてTerminal Benchで約30位→5位<br>📎 載せただけ（まだどこにも入れていない）
- **[Simon Willisonの紹介と批判](https://simonwillison.net/2026/Feb/7/software-factory/)**（記事・Simon Willison、2026-02-07）— 人がレビューしない危うさと、1人月2万ドル級のトークン代を指摘<br>📎 載せただけ（まだどこにも入れていない）
- **[ハーネスエンジニアリングを理解する](https://blog.serverworks.co.jp/harness-engineering-overview)**（記事・針生泰有（Serverworks）、2026-04-03）— 日本語の入門に一番いい。ルールファイル・フィードバック（テスト、Lint）・文脈管理が中心<br>📎 載せただけ（まだどこにも入れていない）
- **[AIエージェントを“使える戦力”に変えるハーネスエンジニアリング](https://www.nttdata.com/jp/ja/trends/data-insight/2026/0625)**（記事・岡本隆史（NTT DATA）、2026-06-25）— 知識・実行・制約・検証・運用の5領域。失敗を記録してテスト・Lint・ドキュメント修正に変える<br>📎 載せただけ（まだどこにも入れていない）
- **[Agentic Codingとハーネスエンジニアリング](https://gihyo.jp/article/2026/10/agentic-coding-and-harness-engineering)**（記事・渡邉洋平（gihyo.jp）、2026-10-02）— ベンダーが作る内側のハーネスと、チームが作る外側のハーネスを分けて考える<br>📎 載せただけ（まだどこにも入れていない）
- **[AIエージェントに頼るだけでは失敗する](https://atmarkit.itmedia.co.jp/ait/spv/2609/28/news027.html)**（記事・@IT（ITR 甲元宏明氏インタビュー）、2026-09-29）— 日本企業のハーネスの取り組みは「ほぼ皆無」。企業目線ではガードレール・セキュリティ・人の確認まで含む<br>📎 載せただけ（まだどこにも入れていない）
- **[ハーネスエンジニアリングとは？](https://weel.co.jp/media/harness-engineering/)**（記事・WEEL編集部、2026-09-21更新）— ルール化→機械チェック化→観察と改善の3段。ルールの入れすぎと「完成扱い」が落とし穴<br>📎 載せただけ（まだどこにも入れていない）
- **[ハーネスエンジニアリング入門（Zenn）](https://zenn.dev/zenchaine/articles/harness-engineering-intro)**（記事・zenchaine、2026-04-12）— CLAUDE.mdのルールは「お願い」、フックは「強制」。テストが落ちたらコミットを止める例<br>📎 載せただけ（まだどこにも入れていない）
- **[ハーネス・エンジニアリング — AIを“使う”から“操る”へ（Zenn本・有料）](https://zenn.dev/kenimo49/books/harness-engineering-guide)**（記事）— 日本語の有料本。著者と日付はページで確認できなかった<br>📎 載せただけ（まだどこにも入れていない）
- **[Lauren Tan: 11,000 Agent PRs a Month, 0.5% Reverted](https://www.teamday.ai/ai/lauren-tan-spacexsi-grok-bot-11000-agent-prs-lint-rules)**（記事・Teamday（講演の紹介記事））— 月1.1万件のPR、差し戻し約0.5%。useEffect の禁止、コメントの禁止、機能地図を使った検証、トークンの多くは検証に<br>📎 載せただけ（まだどこにも入れていない）<br>⚠️ 要確認：講演そのものは見ていない。紹介記事どうしで数字や所属が食い違う箇所がある
- **[Lauren Tan の紹介ページ](https://www.teamday.ai/ai/people/lauren-tan)**（記事・Teamday）— X は @poteto。pstack の作者<br>📎 載せただけ（まだどこにも入れていない）<br>⚠️ 要確認：GitHub の poteto が同じ人かは、pstack の README（x.com/poteto へのリンク）とリポジトリの中身からの推測。所属は情報源で食い違う（Cursor・SpaceXSI）

### ①入口・②判断

- **[Advanced Context Engineering for Coding Agents](https://humanlayer.dev/blog/advanced-context-engineering)**（記事・Dex Horthy（HumanLayer）、2025-08-29）— 調査→計画→実装の3段。人が見るのは調査と計画が一番効く。進み具合はMarkdownに書き出して文脈をこまめに作り直す<br>📎 載せただけ（まだどこにも入れていない）
- **[Effective context engineering for AI agents](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents)**（記事・Anthropic、2025-09-29）— 文脈が長いほど思い出す力が落ちる（context rot）。要約・メモ・サブエージェントで絞る<br>📎 載せただけ（まだどこにも入れていない）
- **[Kiro の仕様（Specs）の考え方](https://kiro.dev/docs/specs/concepts)**（記事・Kiro公式ドキュメント）— requirements・design・tasksの3ファイルと段ごとの関門。チケットの型の参考になる<br>📎 載せただけ（まだどこにも入れていない）
- **[A deep dive into pstack（Flavio Copes）](https://flaviocopes.com/pstack/)**（記事）— CursorのLauren Tanさんのスキル集 pstack の解説。過去のミスを集めて、できるだけ強い場所（型→Lint・テスト→文書）で再発を防ぐ<br>📎 載せただけ（まだどこにも入れていない）
- **[https://github.github.com/spec-kit/](https://github.github.com/spec-kit/)**（リポジトリ）— 仕様駆動開発（Specify→Plan→Tasks→Implement）のツール。Copilotを含む41エージェント対応<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：各段がMarkdownを出して次の段に渡す流れ<br>注意：段が多くて小さな修正には重い
- **[humanlayer/humanlayer](https://github.com/humanlayer/humanlayer)**（リポジトリ・★13.1k・Apache-2.0）— Claude Code・Codexなどを自分のPCで動かして操る道具。調査→計画→実装のスキル付き<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：実物のCLAUDE.md・AGENTS.mdが読める<br>注意：製品の形がよく変わっているので最新のREADMEから
- **[hesreallyhim/awesome-claude-code](https://github.com/hesreallyhim/awesome-claude-code)**（リポジトリ・★61.1k・ライセンス要確認）— スキル・フック・プラグインのまとめリスト<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：探す入口として便利<br>注意：質はまちまちなので1つずつ確かめる

### ③実行

- **[How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system)**（記事・Anthropic、2025-06-13）— リーダーが子エージェントに並列で振る。トークンは通常チャットの約15倍なので、価値の高い並列作業向き<br>📎 載せただけ（まだどこにも入れていない）
- **[Ralph loop（Thoughtworks Technology Radar）](https://www.thoughtworks.com/en-sg/radar/techniques/ralph-loop)**（記事・Thoughtworks、2026-04-15）— 同じ指示を毎回まっさらな文脈で回し続ける手法。評価は「Assess」。トークン代が高く、収束する保証はない<br>📎 載せただけ（まだどこにも入れていない）
- **[Codexの非対話モード](https://learn.chatgpt.com/docs/non-interactive-mode)**（記事・OpenAI公式ドキュメント）— codex exec。CIでは「読み取り専用のジョブで差分を作り、書き込み権限のある別ジョブでPRを出す」分け方<br>📎 載せただけ（まだどこにも入れていない）
- **[strongdm/attractor](https://github.com/strongdm/attractor)**（リポジトリ・★1.4k・Apache-2.0）— ファクトリー向けの無人コーディングエージェントの仕様書だけ（コードなし）<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：エージェントのループを自然言語の仕様にしてAIに実装させる<br>注意：参考実装がないので、出来は作らせたAI次第
- **[gastownhall/gastown](https://github.com/gastownhall/gastown)**（リポジトリ・★19.2k・MIT）— Steve Yeggeのマルチエージェント管理。管理役Mayor、作業役Polecat、監視役Witness、マージ待ち行列Refinery<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：作業役はmainに直接pushしない。止まった作業役を見つけて立て直す役がいる。管理AI＋作業AI構想に一番近い<br>注意：tmux前提でWindowsは最小限。「20〜30体まで」は本人たちの主張
- **[smtg-ai/claude-squad](https://github.com/smtg-ai/claude-squad)**（リポジトリ・★9.0k・AGPL-3.0）— 複数のエージェントをtmux＋worktreeで並べて動かすターミナル画面<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：「1タスク＝1worktree＋1ブランチ」が一番シンプルな隔離<br>注意：AGPL-3.0なので自分たちのツールに組み込むのは要注意。worktreeはネットや秘密情報までは分けない
- **[dagger/container-use](https://github.com/dagger/container-use)**（リポジトリ・★4.1k・Apache-2.0）— エージェントごとに新しいコンテナとブランチを渡す<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：失敗した試みは捨てるだけ。レビューはブランチをcheckout<br>注意：実験的、初期開発段階<br>⚠️ 要確認：アーカイブ済み（更新停止）
- **[OpenHands/OpenHands](https://github.com/OpenHands/OpenHands)**（リポジトリ・★96.7k・MIT）— 複数のエージェントをローカル・クラウドで動かす管理画面。会話ごとにコンテナを分けられる<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：会話ごとにまっさらなコンテナ<br>注意：READMEが名前変更の途中っぽい。サンドボックスなしだとPC全体に触れる
- **[SWE-agent/mini-swe-agent](https://github.com/SWE-agent/mini-swe-agent)**（リポジトリ・★11.0k・MIT）— 100行のエージェント。bashだけで動く<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：エージェントのループが読んで分かる大きさ。学習に最適<br>注意：隔離や権限は自分で。旧版のSWE-agentはこちらに置き換え済み
- **[snarktank/ralph](https://github.com/snarktank/ralph)**（リポジトリ・★22.5k・MIT）— Ralph loopの実装。prd.jsonの未完了ストーリーを1つずつ実装→確認→コミット<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：機械が読めるタスク一覧＋追記だけの学びメモ<br>注意：隔離はないのでサンドボックスで
- **[ghuntley/how-to-ralph-wiggum](https://github.com/ghuntley/how-to-ralph-wiggum)**（リポジトリ）— Ralph loopの手引き。仕様→計画→実装の3段<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：計画モードではコードを触らせない<br>注意：似た名前の別アカウントがあるのでghuntleyのものだけ<br>⚠️ 要確認：今日の確認ではリポジトリを見つけられなかった（名前が変わったか消えた可能性）
- **[openai/codex](https://github.com/openai/codex)**（リポジトリ・★140.7k・Apache-2.0）— OpenAIのコーディングCLI<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：サンドボックスの初期値が読み取り専用<br>注意：MCPサーバーはサンドボックスの外でコマンドを動かせる
- **[anomalyco/opencode](https://github.com/anomalyco/opencode)**（リポジトリ・★237.8k・MIT）— オープンソースのコーディングエージェント<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：書ける「build」と読むだけの「plan」を権限で分ける<br>注意：組織名が変わった（anomalyco）<br>↪️ sst/opencode から移った
- **[anthropics/claude-agent-sdk-python](https://github.com/anthropics/claude-agent-sdk-python)**（リポジトリ・★8.9k・MIT）— Claude CodeをPythonから部品として使うSDK<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：ツール実行前に止めるフックを無人作業役の関所にする<br>注意：allowed_toolsは自動承認だけで禁止にはならない。禁止はdisallowed_tools
- **[Aider-AI/aider](https://github.com/Aider-AI/aider)**（リポジトリ・★50.7k・Apache-2.0）— ターミナルのペアプログラミングAI<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：変更ごとに自動コミットで戻しやすい<br>注意：無人実行の話はREADMEにない
- **[ruvnet/claude-flow](https://github.com/ruvnet/claude-flow)**（リポジトリ）— マルチエージェントの管理ツール<br>📎 載せただけ（まだどこにも入れていない）<br>⚠️ 要確認：根拠のない数字が多く、採用はおすすめしない。今日の確認ではリポジトリを見つけられなかった
- **[BloopAI/vibe-kanban](https://github.com/BloopAI/vibe-kanban)**（リポジトリ・★29.1k・Apache-2.0）— エージェントの作業をカンバンで管理する画面<br>📎 載せただけ（まだどこにも入れていない）<br>⚠️ 要確認：「終了予定」と書かれていたので、アイデアだけ参考にする

### ④検証・⑤関門

- **[まだPRで疲弊してるの？（同じ話の日本語版）](https://atmarkit.itmedia.co.jp/ait/articles/2611/30/news027.html)**（記事・@IT、2026-11-30）— マージキューで最新のmainに対して再チェック、すり抜けは機能フラグと段階リリースで受ける<br>📎 載せただけ（まだどこにも入れていない）
- **[Claude Code GitHub ActionsでAIレビュー](https://zenn.dev/dely_jp/articles/aa9f6cd5e05a0d)**（記事・クラシル（Zenn）、2025-08-27）— 最初の1週間で83PR、1PR約0.31ドル。must/should/imo/nitのラベルで日本語指摘にして使えるようになった<br>📎 載せただけ（まだどこにも入れていない）
- **[Claude Code を安定運用するために「ハーネス」を育てる](https://zenn.dev/mita_hiro/articles/fc2ae0a318c019)**（記事・三谷浩康（Zenn）、2026-05-18）— pre-commitで読み取り専用のAIに仕様と実装が合っているか判定させ、BLOCK/WARN/OKを返す<br>📎 載せただけ（まだどこにも入れていない）
- **Grok Build で回すソフトウェア工場のスライド（Lauren Tan さんのものとされる投稿）**（URLなし）（記事）— スキルは短い判断だけ、決まりごとはコード・型・テストで。作る役2とレビュー役2を別のモデルに、取り込みは1列のマージキュー（最大3本、正確なコミットで検証、落ちたら二分探索）、スキルの書き換えは見分けのつかない A/B で比べる<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：スキルの書き換えを数字で採るか決める（skill-eval）、マージキューと二分探索（queue）<br>注意：ユーザーが貼った画像で読んだ。投稿者が本人かは未確認。7日で4,654コミット・エージェント67,223体・差し戻し1件などの数字は投稿者の主張で、確かめていない。「PRなしで main に直接」は採っていない
- **[GitHub Docs：Copilot coding agent](https://docs.github.com/copilot/concepts/coding-agent/about-copilot-coding-agent)**（公式）— Issue を任せると PR を作る Copilot の機能<br>📎 載せただけ（まだどこにも入れていない）<br>⚠️ 要確認：今日開くと別の題名のページが出た（ページが移った可能性）
- **[GitHub Docs：Copilot code review](https://docs.github.com/en/copilot/concepts/agents/code-review)**（公式）— Copilot のコードレビュー。既定では必須の承認に数えない<br>📎 載せただけ（まだどこにも入れていない）
- **[Claude Code：Code Review](https://code.claude.com/docs/en/code-review)**（公式）— レビューの指示はベースブランチから読み、PR 側の変更からは読まない。レビュー自体は承認もブロックもしない<br>📎 載せただけ（まだどこにも入れていない）
- **[Atlassian：Rovo Code Reviewer](https://support.atlassian.com/rovo/docs/activate-code-reviews-in-your-repository/)**（公式）— Bitbucket の AI レビュー。有料プランと Rovo クレジットが要る<br>📎 載せただけ（まだどこにも入れていない）
- **[The Bombadil Manual](https://antithesishq.github.io/bombadil/)**（公式）— Bombadil の公式マニュアル。性質は always・eventually・next で書き、操作は既定のもの（クリック・入力・戻る）に自分の操作を足す。破れたら --reproduce でくり返し、inspect で1手ずつ見る<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：性質を状態ごとに確かめる・破れたら同じ操作をくり返す、という考え方をこのサンプルの探索テストが借りた（本体は使っていない）
- **[anthropics/claude-code-security-review](https://github.com/anthropics/claude-code-security-review)**（リポジトリ・★7.5k・MIT）— PRの差分だけをセキュリティ観点でレビュー<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：「出さない指摘」の一覧を決めてノイズを減らす<br>注意：README自身が指示の乗っ取りに強くないと明記。信頼できるPRだけに使う
- **[openai/codex-action](https://github.com/openai/codex-action)**（リポジトリ・★1.4k・Apache-2.0）— Codex CLIをGitHub Actionsで動かす<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：サンドボックスの段階と、呼べるユーザー・botの許可リスト<br>注意：使い回しのself-hosted runnerだと設定が残る。Windowsは安全モードなし
- **[The-PR-Agent/pr-agent](https://github.com/The-PR-Agent/pr-agent)**（リポジトリ・★17.4k・MIT）— オープンソースのPRレビュー役。/review /improve など<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：Bitbucket対応、モデルを選べる、1ツール1回の呼び出しで安い<br>注意：コミュニティ保守の旧プロジェクト扱いで運営が移行中<br>↪️ qodo-ai/pr-agent から移った
- **[pre-commit/pre-commit](https://github.com/pre-commit/pre-commit)**（リポジトリ・★15.8k・MIT）— git commit前のチェックをまとめて回す仕組み<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：人とAIが同じチェックを通る<br>注意：手元では飛ばせるので、同じものをCIでも回す
- **[stryker-mutator/stryker-js](https://github.com/stryker-mutator/stryker-js)**（リポジトリ・★3.6k・Apache-2.0）— JavaScript・TypeScript のミューテーションテスト（React側で使える）<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：AIが書いたテストの強さを数字で見る。カバレッジはごまかせるがこちらは難しい<br>注意：一時的にソースを書き換えるのでコミット済みのコードで。夜間の時間が倍ほどになったので見送った
- **[promptfoo/promptfoo](https://github.com/promptfoo/promptfoo)**（リポジトリ・★29.0k・MIT）— プロンプトやエージェントの評価をCIで回す<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：スキルや指示を変える前に点数で比べる<br>注意：現在はOpenAI傘下（MITのまま）
- **[SWE-bench/SWE-bench](https://github.com/SWE-bench/SWE-bench)**（リポジトリ・★6.4k・MIT）— 実際のIssueを直させて隠しテストで採点するベンチマーク<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：「Issueを入れてパッチを出し、隠したテストで判定」を自分たちの評価の型に<br>注意：約120GBのディスクが要る
- **[harbor-framework/terminal-bench](https://github.com/harbor-framework/terminal-bench)**（リポジトリ・★1.4k・Apache-2.0）— ターミナル作業のベンチマーク<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：課題ごとに正解例を付けて課題自体が正しいか確かめる<br>注意：版で課題が変わるので点数を比べにくい

### ⑥記録・⑦改善

- **[Closing the loop with self-improving cloud software factories](https://warp.dev/blog/agent-self-improving-software-factories)**（記事・Warp、2026-08-27）— 工場の設定をコード（factory.yaml）にして、正しさ・コスト・冗長さで採点。改善役のAIが設定の差分を提案し、人がマージ<br>📎 載せただけ（まだどこにも入れていない）
- **[gastownhall/beads](https://github.com/gastownhall/beads)**（リポジトリ・★30.0k・MIT）— エージェント用の課題管理。依存関係つきのグラフで「今着手できる仕事」を出す<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：bd readyで着手可能な仕事を出し、--claimで取り合いを防ぐ。複数の作業AIで役立つ<br>注意：Doltというデータベースが前提。Jiraの代わりではなく横に置く形。gastownhall側に移った様子<br>↪️ steveyegge/beads から移った
- **[strongdm/cxdb](https://github.com/strongdm/cxdb)**（リポジトリ・★537・Apache-2.0）— エージェントの会話とツール出力を保存する場所。分岐と重複排除つき<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：実行履歴を巻き戻したり分岐させたりできる<br>注意：小さいプロジェクトでリリースなし
- **[langfuse/langfuse](https://github.com/langfuse/langfuse)**（リポジトリ・★39.2k・ライセンス要確認）— LLMとエージェントの記録・評価を自前サーバーで持てる<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：自分たちのサーバーに置けば記録が外に出ない<br>注意：Copilotの記録をどうつなぐかは自分で確かめる
- **[open-telemetry/semantic-conventions-genai](https://github.com/open-telemetry/semantic-conventions-genai)**（リポジトリ・★644・Apache-2.0）— 生成AIの記録の共通項目名（OpenTelemetry）<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：項目名をそろえておくとツールを乗り換えやすい<br>注意：まだ確定前の様子
- **[https://awesome.ecosyste.ms/projects/github.com%2Fdisler%2Fclaude-code-hooks-multi-agent-observability](https://awesome.ecosyste.ms/projects/github.com%2Fdisler%2Fclaude-code-hooks-multi-agent-observability)**（リポジトリ）— Claude Codeのフックから出来事をSQLiteに貯めて画面に流す<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：フックで出来事を拾い、ログはリポジトリ外に置く。共有フォルダ案に近い<br>注意：GitHubのページは直接は見ていない。最終更新2026-02-08、Claude Code専用
- **[warpdotdev/open-factory-spec](https://github.com/warpdotdev/open-factory-spec)**（リポジトリ・★2.0k・MIT）— 工場全体の設計図の書き方（factory.yaml）<br>📎 載せただけ（まだどこにも入れていない）<br>真似したい点：役割・流れ・きっかけ・権限・評価を1か所に書く。⑦の採点と改善もここに入る<br>注意：書き方の仕様なので単体では動かない。2コミットのみで若い
