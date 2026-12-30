# レビュー記録（作る → 参考と照らす → 直す）

docs/knowhow.html の元データ。出典のリンクは docs/knowhow.html にまとめてある。

## 最初の試作（C#。ブランチ csharp-v1 に残してある。その後の改善は入っていない）
### 0周目：実際に回して見つけた不具合
- [反映] 差分ビルドが古いDLLでテストしていた → 検証を毎回まっさらに
### 1周目：③実行・④検証
- [反映] Red確認（Willison「Red/green TDD」）
- [反映] 回路ブレーカー（frankbria/ralph-claude-code、Kent Beck、Stripe「CIは2周まで」）
- [反映] フィードバックを「落ちた理由＋直し方」だけに（Osmani・HumanLayer「成功は静かに」、OpenAI「Lintに直し方」）
- [反映] 作業AIから秘密の環境変数を外す（openai/symphony SPEC）
- [見送り] コンテナ隔離（dagger/container-use、Stripe devbox）
### 2周目：④検証・⑤関門・⑦改善
- [反映] ミューテーション（Stryker.NET）：行カバレッジ99%でも生き残り12 → 境界のテストを人が足して 87.5% → 99.0%
- [反映] リスクで承認数を決める（InfoQ：Anthropic のレビュー運用）
- [反映] テストの弱体化を差分の中身で検出（Kent Beck「テストを消すズル」、Anthropic「テストの編集は許されない」）
- [反映] PRの説明文を証拠から作る（symphony「proof of work」）
- [反映] 記録から同じ失敗を数える（Osmani「ラチェット」、Qiita「3回ルール」）
- [反映] Claude Code のフック（公式ガイド：入力が読めなければ止める・$CLAUDE_PROJECT_DIR・deny ルール・stop_hook_active）

## Go＋React版（いまの形）
### 引き継いだもの
Red確認・回路ブレーカー・絞ったフィードバック・秘密の環境変数を外す・見張り（保護ファイル＋弱体化）・リスクと承認数・PR説明文・記録と lessons・フック・ミューテーション

### 0周目：移植して回して見つけた不具合
- [反映] チケットに添付した Go のテストまで `go vet ./...` がビルドしていた → tickets/ を別モジュールに
- [反映] 台本の Go ファイルもビルドされた → フォルダ名を `_mock`（Go は `_` で始まるフォルダを無視する）
- [反映] 消えた作業場所の記録が残ってブランチを消せない → 作業前に `git worktree prune`
- [反映] Prettier の設定がファイルの場所で変わり、台本の書式がずれた
- [反映] 色の制御文字がフィードバックに混ざった → NO_COLOR で動かして消す
- [反映] T-004 が既存テストと食い違い、AIでは直せない → 既存テストは人が直す、をチケットの型に追加（工場が差し戻したのは正しい動き）

### 3周目：参考と照らしたレビュー
- [反映] センサーのテスト `factory sensors`（Böckeler「鳴らないセンサーは品質が高いのか検出が弱いのか分からない」）
  - 作ってすぐ「別の理由で落ちているのに鳴ったことになる」穴が見つかった → 狙った理由で落ちたかまで確かめる
- [反映] gremlins の生き残りから「テストでエラーを捨てている」を発見 → テストを直し、禁止パターンに追加（ラチェット）。有効率 95.3% → 97.7%
- [反映] 人のPRの見張りは、コミット済みの差分だけ見る（手元のインデックスを書き換えない）
- [反映] AIレビューの指示はベースブランチから読む（Claude Code Review の公式ドキュメント）。AIはコメントだけで承認しない（atama plus）
- [反映] 手元とCIで同じコマンド（pre-commit の考え方）。CIでは E2E のブラウザがなければ失敗にする
- [反映] Copilot CLI のつなぎ方を公式ドキュメントのフラグで書いた（`-p`、`--allow-tool`、`--no-ask-user`、`--share`）
- [反映] 整理と振る舞いの変更を混ぜない（Kent Beck「Tidy First」）を AGENTS.md に1行
- [見送り] 画面側のミューテーション（Stryker-JS）：夜間の時間が倍になる。Go側で考え方は試せる
- [見送り] `go test -race`：Cgo が要る環境がある。必要になったら夜間の段に足す
- [見送り] 本物のAIでの実行とAIレビュー：APIキーと費用が要る。台本AIで流れだけ確かめた
- [見送り] 複数の作業AIを並べて動かす（gastown、claude-squad）：まず1体で回すのが先（Qiita「落とし穴」）
- [見送り] マージキュー・機能フラグ・段階リリース：アプリが小さく、リリースの仕組みがない
- [見送り] Open Factory Spec の factory.yaml 形式：まだ若い仕様。考え方だけ harness/factory.json に取り入れた

## Go＋React版 4周目：pstack（Lauren Tan）と照らす
出典：pstack（github.com/cursor/plugins の pstack/、MIT）、本人の講演「All Code Is Slop (Except Mine)」の紹介記事
- [反映] 判断の記録（show-me-your-work）→ 工場が証拠フォルダに `decisions.tsv` を書く。1行1判断、証拠はファイルへの指し示し、追記だけ
- [反映] 本物で確かめる（Prove It Works）・前提を疑う（Attack the Premise）・ルールは強い場所から（correct）→ スキル design-principles の表に足した
- [反映] 数字を説明する（Explain the Number）→ スキル project-goals と empirical-research に「決める基準を先に書く・ばらつきを見る」
- [反映] 役割ごとにモデルを選ぶ（setup-pstack）→ `agents` の `models`
- [反映] 指摘には根拠を（interrogate の「動かして示せた指摘だけ残す」）→ レビュー役は読むだけなので「根拠を指せない心配は分けて書く」に置き換えた
- [見送り] interrogate そのもの（複数モデルの敵役が壊しにかかる）：本物のAIを何体も回す費用が要る。まず1体で回してから
- [見送り] no-prose の目隠し比較（指示書あり・なしで3回ずつ回して採点）：本物のAIでしか意味がない。本物で回せるようになったら一番やりたい
- [見送り] 例外の書き方（違反の行に理由・期限・人の承認）：まだ例外がない。最初の例外が出たときに型を決める
- [見送り] 検証スキルと機能地図（create-verification-skill）：サンプルアプリが小さく、E2E 1本で足りる。大きいアプリに持ち込むときは真っ先に作る

