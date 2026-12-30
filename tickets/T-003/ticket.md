---
id: T-003
title: サブネットをCIDR表記で表示する
risk: low
lang: go
assignee: bob
priority: 低
status: To Do
labels: AI-着手可
acceptance_dir: app/api/internal/ipplan
---

## なぜ（背景）
画面に「192.168.0.0/24」の形でサブネットを出したい。

## やること
- `Subnet.String()` で CIDR 表記を返す

## 完了条件（受け入れ条件）
- [ ] AC1: THE SYSTEM SHALL 「ネットワークアドレス/プレフィックス長」の文字列を返す

## 受け入れテスト
`acceptance/t003_acceptance_test.go`

## 参考
- デモ用：これは「もうできている」機能のチケット。工場は作業前のRed確認で
  「受け入れテストが最初から通る＝何も確かめていない」と気づいて止まる
