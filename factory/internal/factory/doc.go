// Package factory はソフトウェアファクトリーの本体。チケットを1枚ずつ、コーディングエージェント → チェック → 検証ステージ →
// 人の承認、の順に流す。1つのパッケージに全部入っているので、初めて読むときはこの地図から入る。
//
// # まず読む3つ
//
//   - runner.go   … チケット1枚の流れ（RunWith）。prepareRun → preflight → attempt をくり返す → reportPassed / reportGaveUp
//   - gate.go     … 検証ステージ（smoke・pr・nightly…）と、ステージごとのチェックの一覧（stageSteps）
//   - config.go   … harness/factory.json の中身。ファクトリーの設定はすべてここから読む
//
// # 役割ごとのファイル
//
// チケットと人の流れ
//   - ticket.go・tickets.go … チケットの読み込みと、全チケットの状態の確かめ
//   - team.go・tracker.go   … チームでの分担（担当者・ステータス）と、その読み書き
//   - queue.go              … 合格したブランチを1本ずつ取り込むマージキュー
//   - manager.go            … マネージャーAI：案を出す・人が承認する・承認した案だけ反映する
//   - handoff.go            … 外にいる作業者（人や別のAI）への受け渡し
//   - jira.go               … Jira の課題の JSON をファクトリーのチケットに変える
//   - atlassian.go          … Jira の Webhook の受信エンドポイントと書き戻し、Bitbucket の PR（publish）
//   - fakeatlassian.go      … 偽の Jira・Bitbucket（本物がない場所で通しで試す）
//
// コーディングエージェントを動かす
//   - agent.go・proc.go・shell_*.go … コーディングエージェントや外部コマンドの起動（Windows では cmd.exe の引用符に合わせる）
//   - usage.go                       … コーディングエージェントが使った量（トークン・費用）と予算
//   - mock.go                        … 本物のAIの代わりにシナリオどおり動くAI（お金をかけずに流れを試す）
//
// チェック（作業中・作業後に止めるもの）
//   - guard.go    … 保護ファイルの変更とテストの弱体化
//   - hooks.go    … Claude Code・Copilot のフック（書く前に止める）
//   - precedent.go … 悪い前例を探してカスタム Lint ルールにする
//
// 検証ステージのチェック（センサー）
//   - gotest.go・web.go … Go と画面のテスト・カバレッジ・型・書式
//   - lint.go           … 静的解析（golangci-lint・oxlint／ESLint）
//   - arch.go           … アーキテクチャルール（フィットネス関数）
//   - size.go           … 関数の大きさ（長さ・分岐・引数。見逃しの一覧は減らす一方）
//   - secrets.go        … 鍵や秘密の書き込み
//   - watch.go          … 毎晩の定期スキャン（脆弱性・使われていないコード・重複・古いルール）
//   - record.go・visual.go・explore.go・browse.go … 録画、見た目の比べ、プロパティベーステスト、agent-browser
//
// ハーネスそのものを確かめる・育てる
//   - sensors.go  … センサーにわざとバグを入れて、本当に発火するかを確かめる
//   - coverage.go … ハーネスのカバレッジ（何割のチェックが確かめられているか）と、その推移
//   - lessons.go  … 記録から、何度も起きている失敗を数えて改善案にする
//   - skilleval.go … スキルの書き方を変えたら良くなったかを比べる
//   - feedback.go・prbody.go・decisions.go … コーディングエージェントへの修正方法、PRの説明文、判断の記録
//
// インストール・アンインストール
//   - install.go … 別のリポジトリにハーネスを入れる（install）・外す（uninstall）
//   - home.go    … ファクトリーの置き場所（FACTORY_HOME）と、ファクトリーが使う Go の道具
//   - glob.go    … "app/**/*.go" のようなパターンの当てはめ
package factory
