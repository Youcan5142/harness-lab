---
id: T-001
title: カメラ用IPアドレスの一括割り当て
risk: medium
area: src/CameraKit
---

## なぜ（背景）
カメラを何十台も設置するとき、IPアドレスを1台ずつ手で決めると重複や打ち間違いが起きる。
サブネット・開始アドレス・台数を入れたら、使えるアドレスを順番に出せるようにしたい。

## やること
- `IpPlanner.Allocate(Subnet subnet, Ipv4 start, int count, IEnumerable<Ipv4>? reserved = null)` を追加する
- 戻り値は `IReadOnlyList<Ipv4>`（小さい順）

## やらないこと
- 画面やファイル入出力。ネットワークに実際にpingを打つ処理
- Ipv4 / Subnet の既存APIの変更

## 完了条件（受け入れ条件）
- [ ] AC1: WHEN 開始アドレスから台数分の空きがある THE SYSTEM SHALL 開始アドレスから連続したアドレスを返す
- [ ] AC2: WHEN 予約済みアドレスが範囲にある THE SYSTEM SHALL それを飛ばして次のアドレスを使う
- [ ] AC3: THE SYSTEM SHALL ネットワークアドレスとブロードキャストアドレスを決して返さない
- [ ] AC4: IF サブネットの終わりまでに台数分そろわない THEN THE SYSTEM SHALL InvalidOperationException を投げ、メッセージに「必要数」と「空き数」を入れる
- [ ] AC5: IF 開始アドレスがサブネットの外 THEN THE SYSTEM SHALL ArgumentException を投げる
- [ ] AC6: IF 台数が0以下 THEN THE SYSTEM SHALL ArgumentOutOfRangeException を投げる

## 受け入れテスト
`acceptance/IpPlannerAcceptanceTests.cs`

## 参考
- `Subnet.IsUsable` / `FirstUsable` / `LastUsable` がそのまま使える
