// Package factory はソフトウェアファクトリーの本体。チケットを1枚ずつ、作業AI → 見張り → 検証の段 →
// 人の承認、の順に流す。1つのパッケージに全部入っているので、初めて読むときはこの地図から入る。
//
// # まず読む3つ
//
//   - runner.go   … チケット1枚の流れ（RunWith）。prepareRun → preflight → attempt をくり返す → reportPassed / reportGaveUp
//   - gate.go     … 検証の段（smoke・pr・nightly…）と、段ごとの手の一覧（stageSteps）
//   - config.go   … harness/factory.json の中身。工場の設定はすべてここから読む
//
// # 役割ごとのファイル
//
// チケットと人の流れ
//   - ticket.go・tickets.go … チケットの読み込みと、全チケットの状態の確かめ
//   - team.go・tracker.go   … チームでの分担（担当者・ステータス）と、その読み書き
//   - queue.go              … 合格したブランチを1本ずつ取り込む順番待ち
//   - manager.go            … 管理役AI：案を出す・人が承認する・承認した案だけ反映する
//   - handoff.go            … 外にいる作業者（人や別のAI）への受け渡し
//   - jira.go               … Jira の課題の JSON を工場のチケットに変える
//   - atlassian.go          … Jira の Webhook の受け口と書き戻し、Bitbucket の PR（publish）
//   - fakeatlassian.go      … 偽の Jira・Bitbucket（本物がない場所で通しで試す）
//
// 作業AIを動かす
//   - agent.go・proc.go・shell_*.go … 作業AIや外部コマンドの起動（Windows では cmd.exe の引用符に合わせる）
//   - usage.go                       … 作業AIが使った量（トークン・費用）と予算
//   - mock.go                        … 本物のAIの代わりに台本どおり動くAI（お金をかけずに流れを試す）
//
// 見張り（作業中・作業後に止めるもの）
//   - guard.go    … 保護ファイルの変更とテストの弱体化
//   - hooks.go    … Claude Code・Copilot のフック（書く前に止める）
//   - precedent.go … 悪い前例を探して禁止パターンにする
//
// 検証の段の手（センサー）
//   - gotest.go・web.go … Go と画面のテスト・カバレッジ・型・書式
//   - lint.go           … 静的解析（golangci-lint・oxlint／ESLint）
//   - arch.go           … 層の決まり（フィットネス関数）
//   - size.go           … 関数の大きさ（長さ・分岐・引数。見逃しの一覧は減らす一方）
//   - secrets.go        … 鍵や秘密の書き込み
//   - watch.go          … 毎晩の常時センサー（脆弱性・使われていないコード・重複・古いルール）
//   - record.go・visual.go・explore.go・browse.go … 録画、見た目の比べ、探索テスト、agent-browser
//
// ハーネスそのものを確かめる・育てる
//   - sensors.go  … センサーにわざとバグを入れて、本当に鳴るかを確かめる
//   - coverage.go … ハーネスのカバー率（何割の手が確かめられているか）と、その推移
//   - lessons.go  … 記録から、何度も起きている失敗を数えて改善案にする
//   - skilleval.go … スキルの書き方を変えたら良くなったかを比べる
//   - feedback.go・prbody.go・decisions.go … 作業AIへの直し方、PRの説明文、判断の記録
//
// 入れる・外す
//   - install.go … 別のリポジトリにハーネスを入れる（install）・外す（uninstall）
//   - home.go    … 工場の置き場所（FACTORY_HOME）と、工場が使う Go の道具
//   - glob.go    … "app/**/*.go" のようなパターンの当てはめ
package factory
