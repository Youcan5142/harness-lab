# 説明ページの元

`docs/*.html` と `REFERENCES.md` は、ここから作る。HTML や REFERENCES.md を手で直さず、ここを直して `docs/src/build.sh` で作り直す。

| ファイル | 中身 |
|---|---|
| `build.sh` | 工場を実際に回して出力を集め、ページを作る |
| `gen.py` | 全体像・7つの層・流れ・検証の段・ファイル地図・ノウハウのページ |
| `adapt_part.py` | 「ほかの道具に読み替える」のページ |
| `trial_part.py` | 「本物のAIで試運転」のページ（試運転で見つかったことと、戻したもの） |
| `topics_part.py` | 持ち込むときの話題（文脈・プロンプト注入・費用・始め方）のページ |
| `jira_part.py` | チームで分担する（担当・ステータス・タグ）のページ |
| `manager_part.py` | 管理役（割り振り・ぶつかり・日報の案）のページ |
| `evolve_part.py` | 工場そのものを育てる（スキルの比べ方・マージの順番待ち）のページ |
| `links_part.py` / `links.json` | 参考リンク（links.html と REFERENCES.md）。リンクを足すのは links.json だけ |

ページの数字（センサーの数・ミューテーション有効率・カバレッジ）は、回した結果から読むので手で書かない。
