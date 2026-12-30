---
id: T-004
title: 画面でCIDRの書き間違いをその場で知らせる
risk: low
lang: web
assignee: bob
priority: 中
status: To Do
labels: AI-着手可
acceptance_dir: app/web/src
---

## なぜ（背景）
「192.168.0.0」のように /24 を付け忘れたとき、サーバーに聞く前に画面で気づけるようにしたい。

## やること
- `app/web/src/cidr.ts` に `validateCidr(text: string): string | null` を追加する（OKなら null、だめなら日本語の理由）
- 「調べる」を押したとき、だめならAPIを呼ばずに理由を出す

## やらないこと
- サーバー側の検証の変更（サーバーは今のまま最後の砦として残す）

## 完了条件（受け入れ条件）
- [ ] AC1: WHEN 正しいCIDR THE SYSTEM SHALL null を返す
- [ ] AC2: IF 「/」がない THEN THE SYSTEM SHALL 「/24 のようにプレフィックス長を付けてください」と返す
- [ ] AC3: IF プレフィックス長が0〜32の外 THEN THE SYSTEM SHALL 「プレフィックス長は0〜32です」と返す
- [ ] AC4: IF アドレスの各数字が0〜255の外 THEN THE SYSTEM SHALL 「アドレスの数字は0〜255です」と返す
- [ ] AC5: WHEN 画面で書き間違えて「調べる」を押す THE SYSTEM SHALL APIを呼ばずに理由を出す

## 受け入れテスト
`acceptance/cidr.t004.test.tsx`
