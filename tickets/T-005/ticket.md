---
id: T-005
title: 機器の一覧をCSVで書き出す
risk: medium
lang: go
priority: 中
status: バックログ
split: true # 大きいので、管理役に分け方の案を出してもらう親チケット
touches: app/api/internal/export, app/api/internal/httpapi
acceptance_dir: app/api/internal/export
---

## なぜ（背景）
割り当てた機器とIPアドレスを、表計算ソフトで開ける形で残したい。ひとつのチケットには大きいので、管理役に分け方の案を出してもらう。

## 完了条件
- [ ] AC1: 機器名・IPアドレス・サブネットを1行ずつCSVにする
- [ ] AC2: 機器名にカンマや引用符があっても、CSVとして正しく読める
- [ ] AC3: APIの /export で、CSVをダウンロードできる

## やらないこと
- 画面のボタン（別のチケット）
