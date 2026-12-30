# 作業AIのつなぎ方

工場は `harness/factory.json` の `agentCommand` を、作業場所（git worktree）をカレントにして実行する。
`{prompt}` はその回の指示ファイル、`{factory}` は工場ツール自身に置き換わる。
環境変数 `FACTORY_TICKET` / `FACTORY_ATTEMPT` / `FACTORY_PROMPT_FILE` も渡る。
名前に TOKEN・SECRET などを含む環境変数は外して渡す（`agentEnvAllow` にあるものだけ通す）。

## 台本どおりのAI（既定）
```json
"agentCommand": "{factory} mock-agent"
```
`_mock/<チケット>/attempt<N>/` のファイルを作業場所にコピーするだけ。AI代ゼロで工場の流れを確かめられる。
（フォルダ名の先頭の `_` は、Go のビルドから外すため）

## GitHub Copilot CLI
```json
"agentCommand": "copilot -p \"$(cat {prompt})\" --allow-tool='write' --allow-tool='shell(go:*)' --allow-tool='shell(npx:*)' --allow-tool='shell(./factory.sh:*)' --no-ask-user -s --share=\"$(dirname {prompt})/transcript.md\""
```
- `-p` で無人実行、`--allow-tool` で使える道具を絞る、`--no-ask-user` で質問待ちで止まらない、`--share` で会話を証拠フォルダに残す
- 出典：GitHub公式「Copilot CLIをプログラムから動かす」。`--allow-all-tools` はサンドボックスの中だけで使う
- チームで使うときは、無人実行してよいかをライセンスと所属先のルールで先に確かめる

## Claude Code
```json
"agentCommand": "claude -p \"$(cat {prompt})\" --allowedTools Edit Write \"Bash(go test:*)\" \"Bash(npx vitest:*)\" \"Bash(./factory.sh gate:*)\""
```
- 作業場所の `.claude/settings.json` のフック（保護ファイルを書く前に止める・終わる前に smoke 段）がそのまま効く
- フラグの細かい書き方はバージョンで変わるので、使う前に `claude --help` で確かめる（このサンプルでは本物のAIは動かしていない）
