# 入れ替えの見本

工場のコードは変えずに、設定（`harness/factory.json`）とチケットの入口だけで自分のリポジトリに合わせるための見本。説明は [docs/adapt.html](../../docs/adapt.html)。

| ファイル | 使いどころ |
|---|---|
| [ticket.json](ticket.json) | `./factory.sh import-ticket --json harness/examples/ticket.json` で入れるチケットの形。Jira などから変換する小さな部品は、この形を作るだけでよい |
| [factory.dotnet.json](factory.dotnet.json) | C#（.NET）のリポジトリで使うときの `factory.json` の差し替え部分。組み込みの Go・画面の手を外し、dotnet の手を足す |

どちらも動作は手元の Go＋React のサンプルでしか確かめていない。.NET の見本は、コマンドの形を示すもので、このリポジトリでは回していない。
