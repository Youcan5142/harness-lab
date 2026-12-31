---
name: browser-tools
description: 画面（harness/factory.json の webDir）をブラウザで確かめるときの道具の選び方。Playwright のテスト・プロパティベーステスト・agent-browser・Chrome CDP のどれを使うか迷ったとき、画面を変えたあと動かして確かめたいとき、E2E を書くときに読む。
---

# ブラウザの道具の使い分け

どれもプログラムからブラウザを動かす道具だが、役目が違う。手順を残すなら Playwright のテスト、作業中に触るなら agent-browser、数字を測るなら CDP。

| 場面 | 使う道具 | どこにある | 回し方 |
|---|---|---|---|
| 決まった手順を毎回確かめる（受け入れ条件・直したバグ） | Playwright のテスト | `<webDir>/e2e/`（例：app/web/e2e/） | `./factory.sh gate --stage nightly`（録画は `--stage record`） |
| 手順を決めずに、壊れ方を探す | Playwright のプロパティベーステスト | `<webDir>/explore/` | `./factory.sh gate --stage explore` |
| 作業中に画面を動かして、思った通りか試す | agent-browser | `npx agent-browser@0.45.1` | 下の「agent-browser で試す」 |
| Playwright では取れない値を測る（リスナーや DOM の増え方、性能の数字） | Chrome CDP | プロパティベーステストの `openCdp`・`counts` | Playwright の `newCDPSession` 経由で使う |

## 決め方
1. **あとでも毎回確かめたいこと**なら Playwright のテストに書く。agent-browser で確かめただけのことは、次の変更で壊れても気づけない
2. **どの状態でも成り立つはずのこと**（エラーと結果が同時に出ない、など）は、プロパティベーステストのプロパティ（`<webDir>/explore/properties.ts`）にする。プロパティと E2E は人が書く場所（AI は変えない）
3. **作業中の確認**は agent-browser。1ステップずつ短いコマンドで動かせて、画面を丸ごと読むより文字数が少ない。試して分かったことは、最後に E2E の追加を人に提案する（自分では E2E を書き換えない）
4. **CDP は直接書かない**。Playwright の `context.newCDPSession(page)` から呼ぶ。Chromium だけで動くので、ほかのブラウザでは飛ばす作りにする

## agent-browser で試す
アプリを立ててから、同じ `--session` で順に呼ぶ。`--allowed-domains 127.0.0.1` を必ずつけて、外のサイトへ行かないようにする。

```bash
./factory.sh gate --stage browse          # この版がこのリポジトリで動くかの確認（アプリも立てて閉じる）
./factory.sh serve &                        # アプリを 127.0.0.1:8080 で立てる（画面は先に npx vite build）
npx agent-browser@0.45.1 --session try --allowed-domains 127.0.0.1 open http://127.0.0.1:8080/
npx agent-browser@0.45.1 --session try snapshot -i      # 触れるコンポーネントと ref（@e3 など）が出る
npx agent-browser@0.45.1 --session try fill @e4 10.0.0.0/30
npx agent-browser@0.45.1 --session try click @e3
npx agent-browser@0.45.1 --session try snapshot
npx agent-browser@0.45.1 --session try close
```

- ref（`@e3`）は snapshot を取り直すと変わることがある。押す前に取り直す
- ブラウザは `AGENT_BROWSER_EXECUTABLE_PATH`（なければ Playwright の Chromium）を使う。勝手に別のブラウザを入れない
- 版を上げるときは `harness/factory.json` の `browse.package` を変えて、`gate --stage browse` を回してから

## 守ること
- どの道具も Windows・Mac・Linux で動くものだけを必須にする（agent-browser は Windows x64 版がある）
- 画面を見て「できた」と言わない。言うのは、テストか gate の結果が出てから（[design-principles](../design-principles/SKILL.md) の1）
