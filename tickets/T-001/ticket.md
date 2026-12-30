---
id: T-001
title: 機器用IPアドレスの一括割り当て
risk: medium
lang: go
assignee: alice
priority: 高
status: To Do
labels: AI-着手可
acceptance_dir: app/api/internal/ipplan
---

## なぜ（背景）
機器を何十台も並べるとき、IPアドレスを1台ずつ手で決めると重複や打ち間違いが起きる。
サブネット・開始アドレス・台数を入れたら、使えるアドレスを順番に出せるようにしたい。

## やること
- `ipplan.Allocate(s Subnet, start IPv4, count int, reserved []IPv4) ([]IPv4, error)` を追加する
- 戻り値は小さい順

## やらないこと
- HTTPのAPIや画面（別チケット）
- IPv4 / Subnet の既存の関数の変更

## 完了条件（受け入れ条件）
- [ ] AC1: WHEN 開始アドレスから台数分の空きがある THE SYSTEM SHALL 開始アドレスから連続したアドレスを返す
- [ ] AC2: WHEN 予約済みアドレスが範囲にある THE SYSTEM SHALL それを飛ばして次のアドレスを使う
- [ ] AC3: THE SYSTEM SHALL ネットワークアドレスとブロードキャストアドレスを決して返さない
- [ ] AC4: IF サブネットの終わりまでに台数分そろわない THEN THE SYSTEM SHALL エラーを返し、文に「必要数」と「空き数」を入れる
- [ ] AC5: IF 開始アドレスがサブネットの外 THEN THE SYSTEM SHALL エラーを返す
- [ ] AC6: IF 台数が0以下 THEN THE SYSTEM SHALL エラーを返す

## 受け入れテスト
`acceptance/t001_acceptance_test.go`

## 参考
- `Subnet.IsUsable` / `FirstUsable` / `LastUsable` がそのまま使える
