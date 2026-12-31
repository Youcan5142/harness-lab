# ---------------- links (exec'd from gen.py)
import json as _json
LINKS = _json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "links.json"), encoding="utf-8"))
SECS = [("overview","全体像・考え方","工場という考え方と、ハーネスの言葉"),
        ("L12","①入口・②判断","チケットの書き方、AGENTS.md・スキル・原則"),
        ("L3","③実行","作業AIの動かし方と隔離"),
        ("L45","④検証・⑤関門","テスト・見張り・AIレビュー・人の承認"),
        ("L67","⑥記録・⑦改善","記録を残し、失敗からルールを育てる"),
        ("tools","このサンプルで使った道具","")]
KIND = {"article":"記事","doc":"公式","repo":"リポジトリ"}
e = html.escape
def link_li(x):
    meta = []
    if x.get("who"): meta.append(e(x["who"]))
    if x.get("meta"): meta.append(e(x["meta"]))
    m = f'<span class="lmeta">{" ・ ".join(meta)}</span>' if meta else ""
    extra = ""
    if x.get("adopted"): extra += f'<br><span class="tag ok">取り入れた</span>{e(x["adopted"])}'
    else: extra += '<br><span class="tag skip">載せただけ</span>読んだが、このサンプルにはまだ入れていない'

    if x.get("tip"): extra += f'<br><span class="ltip">真似したい点：{e(x["tip"])}</span>'
    if x.get("caution"): extra += f'<br><span class="ltip">注意：{e(x["caution"])}</span>'
    if x.get("note"):
        moved = x["note"].endswith("から移った")
        extra += f'<br><span class="tag {"ok" if moved else "skip"}">{"移転" if moved else "要確認"}</span>{e(x["note"])}'
    return (f'<li><span class="tag kind">{KIND[x["kind"]]}</span>{(f'<a href="{e(x["url"])}">{e(x["title"])}</a>' if x["url"] else f'<strong>{e(x["title"])}</strong>（URLなし）')} {m}'
            f'<br>{e(x["desc"])}{extra}</li>')
firsts = sorted([x for x in LINKS if x.get("first")], key=lambda x: x["first"])
body = ['<h1>参考リンク</h1>',
 '<p class="lead">このサンプルを作るときに読んだ記事・公式ドキュメント・リポジトリです。まず読む20本、取り入れたもの（層ごと）、載せただけのもの、の順に並べています。取り入れたものには、どのファイル・どの仕組みに入れたかを書いています。</p>',
 '<div class="note">2026年12月30日に確認しました。GitHub のリポジトリは API で存在と★数を確かめ、記事とドキュメントは1本ずつ開きました。移転していたものは新しい場所にしてあります。確かめられなかったものには <span class="tag skip">要確認</span> をつけています。★数は確認した日の値です。</div>',
 '<p>同じ一覧は、GitHub でも読める <a href="https://github.com/Youcan5142/harness-lab/blob/main/REFERENCES.md">REFERENCES.md</a> にあります。</p>',
 '<nav class="toc" aria-label="この中の目次"><a href="#first">まず読む</a>' + "".join(f' ・ <a href="#{k}">{t}</a>' for k,t,_ in SECS) + ' ・ <a href="#listed">載せただけ</a></nav>',
 '<h2 id="first">まず読む（20本）</h2><p>上から順に読むと、全体の考え方 → 見張りの作り方 → 長く走らせる工夫 → テストの考え方 → 道具の公式、と進みます。</p><ol class="links">' + "".join(link_li(x) for x in firsts) + '</ol>']
order = {"article":0,"doc":1,"repo":2}
for k,t,sub in SECS:
    items = sorted([x for x in LINKS if x["layer"]==k and x.get("adopted") and not x.get("first")], key=lambda x: order[x["kind"]])
    if items:
        body.append(f'<h2 id="{k}">{t}（取り入れた {len(items)}本）</h2>' + (f'<p>{sub}</p>' if sub else '') + '<ul class="links">' + "".join(link_li(x) for x in items) + '</ul>')
listed = [x for x in LINKS if not x.get("adopted") and not x.get("first")]
body.append(f'<h2 id="listed">載せただけ（{len(listed)}本）</h2><p>読んだが、まだどこにも入れていないもの。考え方の背景や、別のやり方の例として残している。</p>')
for k,t,sub in SECS:
    items = sorted([x for x in listed if x["layer"]==k], key=lambda x: order[x["kind"]])
    if items:
        body.append(f'<h3>{t}</h3><ul class="links">' + "".join(link_li(x) for x in items) + '</ul>')
page("links.html", "参考リンク", "\n".join(body))

# REFERENCES.md (written next to docs/)
def md_line(x):
    meta = [v for v in (x.get("who"), x.get("meta")) if v]
    head = f'**[{x["title"]}]({x["url"]})**' if x["url"] else f'**{x["title"]}**（URLなし）'
    s = f'- {head}（{KIND[x["kind"]]}{"・" + "・".join(meta) if meta else ""}）— {x["desc"]}'
    s += f'<br>✅ 取り入れた：{x["adopted"]}' if x.get("adopted") else '<br>📎 載せただけ（まだどこにも入れていない）'
    if x.get("tip"): s += f'<br>真似したい点：{x["tip"]}'
    if x.get("caution"): s += f'<br>注意：{x["caution"]}'
    if x.get("note"): s += (f'<br>↪️ {x["note"]}' if x["note"].endswith("から移った") else f'<br>⚠️ 要確認：{x["note"]}')
    return s
md = ["# 参考リンク", "",
 "このサンプルを作るときに読んだ記事・公式ドキュメント・リポジトリの一覧です。まず読む20本、取り入れたもの（層ごと）、載せただけのもの、の順。✅ はどのファイル・どの仕組みに入れたか、📎 は読んだがまだ入れていないもの。スマホで読みやすい版は [docs/links.html](docs/links.html)（ダウンロードしてブラウザで開く）。", "",
 "> 2026年12月30日に確認。GitHub のリポジトリは API で存在と★数を確かめ、記事とドキュメントは1本ずつ開いた。移転していたものは新しい場所にしてある。確かめられなかったものには ⚠️ をつけた。★数は確認した日の値。", "",
 "## まず読む", ""] + [md_line(x).replace("- **", f'{x["first"]}. **',1) for x in firsts] + [""]
for k,t,sub in SECS:
    items = sorted([x for x in LINKS if x["layer"]==k and x.get("adopted") and not x.get("first")], key=lambda x: order[x["kind"]])
    if items:
        md += [f"## {t}（取り入れた）", ""] + ([sub, ""] if sub else []) + [md_line(x) for x in items] + [""]
md += [f"## 載せただけ（{len(listed)}本）", "", "読んだが、まだどこにも入れていないもの。", ""]
for k,t,sub in SECS:
    items = sorted([x for x in listed if x["layer"]==k], key=lambda x: order[x["kind"]])
    if items:
        md += [f"### {t}", ""] + [md_line(x) for x in items] + [""]
open(os.path.join(OUT, "..", "REFERENCES.md"), "w", encoding="utf-8").write("\n".join(md))
