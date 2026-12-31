# 入れ替えの見本

工場のコードは変えずに、設定（`harness/factory.json`）とチケットの入口だけで自分のリポジトリに合わせるための見本。説明は [docs/adapt.html](../../docs/adapt.html)。

| ファイル | 使いどころ |
|---|---|
| [ticket.json](ticket.json) | `./factory.sh import-ticket --json harness/examples/ticket.json` で入れるチケットの形。Jira などから変換する小さな部品は、この形を作るだけでよい |

動作は手元の Go＋React のサンプルでしか確かめていない。
