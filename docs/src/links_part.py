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
    if x.get("used"): meta.append("このサンプルで使用")
    m = f'<span class="lmeta">{" ・ ".join(meta)}</span>' if meta else ""
    extra = ""
    if x.get("tip"): extra += f'<br><span class="ltip">真似したい点：{e(x["tip"])}</span>'
    if x.get("caution"): extra += f'<br><span class="ltip">注意：{e(x["caution"])}</span>'
    if x.get("note"):
        moved = x["note"].endswith("から移った")
        extra += f'<br><span class="tag {"ok" if moved else "skip"}">{"移転" if moved else "要確認"}</span>{e(x["note"])}'
    return (f'<li><span class="tag kind">{KIND[x["kind"]]}</span>{(f'<a href="{e(x["url"])}">{e(x["title"])}</a>' if x["url"] else f'<strong>{e(x["title"])}</strong>（URLなし）')} {m}'
            f'<br>{e(x["desc"])}{extra}</li>')
firsts = sorted([x for x in LINKS if x.get("first")], key=lambda x: x["first"])
body = ['<h1>参考リンク</h1>',
 '<p class="lead">このサンプルを作るときに読んだ記事・公式ドキュメント・リポジトリを、7つの層ごとにまとめました。各リンクに一言ずつ説明をつけています。</p>',
 '<div class="note">2026年12月30日に確認しました。GitHub のリポジトリは API で存在と★数を確かめ、記事とドキュメントは1本ずつ開きました。移転していたものは新しい場所にしてあります。確かめられなかったものには <span class="tag skip">要確認</span> をつけています。★数は確認した日の値です。</div>',
 '<p>同じ一覧は、GitHub でも読める <a href="https://github.com/Youcan5142/harness-lab/blob/main/REFERENCES.md">REFERENCES.md</a> にあります。</p>',
 '<nav class="toc" aria-label="この中の目次"><a href="#first">まず読む</a>' + "".join(f' ・ <a href="#{k}">{t}</a>' for k,t,_ in SECS) + '</nav>',
 '<h2 id="first">まず読む（4本）</h2><p>最初はこの4本で全体がつかめます。</p><ol class="links">' + "".join(link_li(x) for x in firsts) + '</ol>']
for k,t,sub in SECS:
    items = [x for x in LINKS if x["layer"]==k]
    order = {"article":0,"doc":1,"repo":2}
    items.sort(key=lambda x: order[x["kind"]])
    body.append(f'<h2 id="{k}">{t}（{len(items)}本）</h2>' + (f'<p>{sub}</p>' if sub else '') + '<ul class="links">' + "".join(link_li(x) for x in items) + '</ul>')
page("links.html", "参考リンク", "\n".join(body))

# REFERENCES.md (written next to docs/)
def md_line(x):
    meta = [v for v in (x.get("who"), x.get("meta"), "このサンプルで使用" if x.get("used") else None) if v]
    head = f'**[{x["title"]}]({x["url"]})**' if x["url"] else f'**{x["title"]}**（URLなし）'
    s = f'- {head}（{KIND[x["kind"]]}{"・" + "・".join(meta) if meta else ""}）— {x["desc"]}'
    if x.get("tip"): s += f'<br>真似したい点：{x["tip"]}'
    if x.get("caution"): s += f'<br>注意：{x["caution"]}'
    if x.get("note"): s += (f'<br>↪️ {x["note"]}' if x["note"].endswith("から移った") else f'<br>⚠️ 要確認：{x["note"]}')
    return s
md = ["# 参考リンク", "",
 "このサンプルを作るときに読んだ記事・公式ドキュメント・リポジトリを、7つの層ごとにまとめた一覧です。スマホで読みやすい版は [docs/links.html](docs/links.html)（ダウンロードしてブラウザで開く）。", "",
 "> 2026年12月30日に確認。GitHub のリポジトリは API で存在と★数を確かめ、記事とドキュメントは1本ずつ開いた。移転していたものは新しい場所にしてある。確かめられなかったものには ⚠️ をつけた。★数は確認した日の値。", "",
 "## まず読む", ""] + [md_line(x).replace("- **", f'{x["first"]}. **',1) for x in firsts] + [""]
for k,t,sub in SECS:
    items = sorted([x for x in LINKS if x["layer"]==k], key=lambda x: {"article":0,"doc":1,"repo":2}[x["kind"]])
    md += [f"## {t}", ""] + ([sub, ""] if sub else []) + [md_line(x) for x in items] + [""]
open(os.path.join(OUT, "..", "REFERENCES.md"), "w", encoding="utf-8").write("\n".join(md))
