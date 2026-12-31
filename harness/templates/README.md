# ハーネス（factory install で入れたもの）

このリポジトリには、ソフトウェアファクトリーのハーネス（AI へのガイドと、チェックの設定）が入っている。
ファクトリーの本体（Go のコマンド）は harness-lab にあり、ここには設定・ルール・ラッパースクリプトだけがある。説明は harness-lab の docs/。

## 使い方
- ファクトリーを動かす：`./factory.sh gate --stage smoke`（Windows の PowerShell は `./factory.ps1`）
- ファクトリーの本体の場所：`FACTORY_HOME` に harness-lab を取り出した場所を入れる。入れなければ `.harness-lab/`（CI が取り出す場所）か、隣の `../harness-lab` を探す
- 入れたもの：`harness/installed.json`（ファイルごとの指紋と、入れたコンポーネント・harness-lab の版）
- 外す：harness-lab で `./factory.sh uninstall --target <このリポジトリ>`。入れたときのままのファイルだけが消え、書き換えたファイルは残る（どれを残したかが出る）

## 入れたあとにやること
1. `./factory.sh gate --stage smoke` が通ることを確かめる
2. `harness/factory.json` の `agentWritable`（AI が触ってよい場所）と `protected` を、自分のコードの置き場所に合わせる
3. `AGENTS.md` の「このリポジトリ」「触っていい場所」を書く（60行まで）
4. `.claude/agents/worker.md` と `.github/agents/worker.agent.md` の「触っていい場所」の行は、手順2の設定を指している。必要なら2つとも同じに直す（ずれると docs のチェックが落ちる）
5. `harness/architecture.json` にアーキテクチャルールを1つ書く（例：計算のパッケージは HTTP を知らない）
6. ファズ・ミューテーションを使うなら、`harness/factory.json` に `mutation.goPackages` を書いて `gate.skip` から外す
7. `harness/factory.json` に `sensors`（わざと壊す場所）を書き、`./factory.sh sensors` でチェックが本当に発火するか確かめる
8. 自分のリポジトリにしかないチェックは、ファクトリーのコードを変えずに `gate.extra` に足す

書き換えたファイルは自分のものになる（外すときに残る）。
