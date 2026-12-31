---
id: T-000              # チケット番号（Jiraならキー、GitHubならIssue番号）
title: ここに一言で
risk: medium           # low / medium / high（人の承認の数が決まる）
lang: go               # go / web（Red確認と受け入れテストの回し方が変わる）
assignee: alice         # 担当（チーム開発。harness/factory.json の team.members の名前か trackerIds）
priority: 中            # 優先度（チケット管理の値のまま）
status: To Do          # ステータス（team.subStatus.statuses のどれか）
labels: AI-着手可       # サブステータスのタグはちょうど1個（名前は仮。team.subStatus.tags のどれか）
acceptance_dir: app/api/internal/ipplan   # 受け入れテストを置く場所（Goはパッケージのフォルダ）
---

## なぜ（背景）
誰が・何に困っていて・これで何が良くなるか。2〜3行。

## やること
- 1チケット＝1つの振る舞い。大きいなら分ける

## やらないこと
- スコープの外。AIは「ついでに」をやりがちなので明記する

## 完了条件（受け入れ条件）
EARS形式（「〜のとき、システムは〜する」）で、1行＝1テストにできる粒度で書く。
- [ ] AC1: WHEN 〜 THE SYSTEM SHALL 〜
- [ ] AC2: IF 〜 THEN THE SYSTEM SHALL 〜

## 受け入れテスト
`acceptance/` に置いたテストが完了条件そのもの。
- Go：関数名を `TestT000_` で始める。画面：describe の名前を `T-000` で始める
- ファクトリーは作業前にこのテストが **落ちる（Red）** ことを確かめる。最初から通るテストでは何も確かめられないから
- ファクトリーが worktree に入れてコミットで固定する。AIは書き換え禁止（ガードが検出）
- 振る舞いを変えるチケットで既存のテストと食い違うなら、その既存テストも人がチケットと一緒に直しておく
  （AIはテストを触れないので、食い違ったままだと必ず差し戻しになる）

## 参考
- 関係するファイル、似た実装、注意点
