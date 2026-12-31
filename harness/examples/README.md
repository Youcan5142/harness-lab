# 入れ替えの見本

ファクトリーのコードは変えずに、設定（`harness/factory.json`）とチケットの入口だけで自分のリポジトリに合わせるための見本。説明は [docs/adapt.html](../../docs/adapt.html)。

| ファイル | 使いどころ |
|---|---|
| [ticket.json](ticket.json) | `./factory.sh import-ticket --json harness/examples/ticket.json` で入れるチケットの形。Jira などから変換する小さなコンポーネントは、この形を作るだけでよい |
| [jira-webhook.json](jira-webhook.json) | Jira の Webhook の本文の見本（課題の作成）。`factory jira-webhook` に送って取り込みを試す |
| [bitbucket-pipelines.yml](bitbucket-pipelines.yml) | Bitbucket Pipelines で GitHub Actions と同じステージ（guard・pr・夜間）を回す見本。本物の Bitbucket では未確認 |
| [integrations.json](integrations.json) | `harness/factory.json` に足す `integrations` の見本（Jira の書き戻し・Bitbucket の PR） |

動作は手元の Go＋React のサンプルと、偽の Jira・Bitbucket（`factory fake-atlassian`）でしか確かめていない。
