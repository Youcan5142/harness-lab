"""説明ページ（docs/*.html）と REFERENCES.md を作る。手で直さず、ここを直して docs/src/build.sh で作り直す。

使い方: python3 docs/src/gen.py <docs のフォルダ> <実行結果のフォルダ> <T-001 の1回目の feedback.md>
"""
import html, os, re, sys
OUT = sys.argv[1]
F = sys.argv[2].rstrip("/") + "/"
FEEDBACK = sys.argv[3]

def grab(name, pattern, default):
    try:
        m = re.search(pattern, open(F + name, encoding="utf-8").read())
        return m.group(1) if m else default
    except OSError:
        return default
SENSORS = grab("sensors.txt", r"(\d+) 件の壊し方をすべて検出", "?")
MUTATION = grab("nightly.txt", r"有効率 ([\d.]+)%", "?")
GOCOVER = grab("pr.txt", r"命令カバレッジ ([\d.]+)%", "?")
PAGES = [
    ("index.html", "全体像"),
    ("layers.html", "7つの層"),
    ("flow.html", "1チケットの流れ"),
    ("stages.html", "検証ステージ"),
    ("files.html", "ファイル地図"),
    ("knowhow.html", "ノウハウと改善"),
    ("topics.html", "実践の4つの話題"),
    ("jira.html", "Jiraでの運用案"),
    ("manager.html", "マネージャー"),
    ("evolve.html", "取り込みとスキル"),
    ("trial.html", "本物のAIで試運転"),
    ("adapt.html", "ほかの道具に読み替える"),
    ("links.html", "参考リンク"),
    ("glossary.html", "用語集"),
    ("install.html", "インストール"),
]
# ナビに出すのはよく使うページだけ。ほかは全体像の「すべてのページ」から開く
NAV_MAIN = ["index.html", "layers.html", "flow.html", "stages.html", "glossary.html", "install.html"]
import datetime
BUILT = datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=9))).strftime("%Y-%m-%d")
def page(fname, title, body):
    titles = dict(PAGES)
    shown = NAV_MAIN + ([fname] if fname not in NAV_MAIN else [])
    nav = "".join(f'<a href="{f}"{" aria-current=\"page\"" if f==fname else ""}>{titles.get(f, title)}</a>' for f in shown)
    nav += '<a class="more" href="index.html#pages">すべてのページ（{n}）</a>'.format(n=len(PAGES))
    doc = f"""<!doctype html>
<html lang="ja">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<title>{html.escape(title)}｜ソフトウェアファクトリーのサンプル</title>
<link rel="stylesheet" href="assets/style.css">
</head>
<body>
<header class="site"><div class="bar">
<a class="brand" href="index.html">🏭 ソフトウェアファクトリーのサンプル（Go＋React）</a>
<nav class="pages" aria-label="ページ">{nav}</nav>
</div></header>
<main>
{body}
</main>
<footer class="site">このページは docs/src/build.sh がファクトリーを実際に回して作ったものです。数字はその結果（最終更新 {BUILT}）。</footer>
</body>
</html>
"""
    open(os.path.join(OUT, fname), "w").write(doc)

LAYERS = [
    ("intake", "①", "入口", "--l1", "チケット（完了条件つき）", "tickets/"),
    ("judge", "②", "判断", "--l2", "原則・目標・AGENTS.md・スキル", "AGENTS.md / harness/principles.md / .claude/skills"),
    ("exec", "③", "実行", "--l3", "コーディングエージェント（隔離された worktree）", "factory run / git worktree"),
    ("verify", "④", "検証", "--l4", "テストステージ・Lint・エビデンス", "factory gate"),
    ("gate", "⑤", "品質ゲート", "--l5", "チェック → AIレビュー → 人の承認", "factory guard / .github/"),
    ("record", "⑥", "記録", "--l6", "エビデンスフォルダ・履歴", ".factory/evidence/"),
    ("improve", "⑦", "改善", "--l7", "同じミスはルールにする", "factory lessons / sensors"),
]
flow = "".join(f'<li><a class="layer" href="layers.html#{i}" style="--c: var({c})"><span class="no">{n}</span><span><span class="name">{name}</span><span class="what">{what}</span><code class="files">{files}</code></span></a></li>' for i,n,name,c,what,files in LAYERS)

# ---------------- index
page("index.html", "全体像", f"""
<h1>チケットを入れると、エビデンスつきの変更が出てくるファクトリー</h1>
<p class="lead">AIエージェントに開発を任せるときの「まわりの仕組み（ハーネス）」を、小さく実際に動く形で組んだサンプルです。</p>

<h2>読む順番</h2>
<ol>
  <li><a href="#start">まず動かす</a>：サンプルアプリで1回流して、エビデンスフォルダに何が残るかを見る</li>
  <li><a href="layers.html">7つの層</a>：ファクトリーをどう分けて考えているか</li>
  <li><a href="flow.html">1チケットの流れ</a>：T-001 が3回目に合格するまでの実際の出力</li>
  <li><a href="stages.html">検証ステージ</a>：どのチェックを、いつ回すか</li>
</ol>
<p>知らない言葉が出てきたら <a href="glossary.html">用語集</a>、自分のリポジトリに入れるときは <a href="install.html">インストール</a> を見てください。</p>

<h2 id="start">まず動かす</h2>
<p>ファクトリー（このリポジトリ）とサンプルアプリ（<a href="https://github.com/Youcan5142/harness-lab-sample-app">harness-lab-sample-app</a>）は別のリポジトリです。隣どうしに clone して、サンプルアプリの中で動かします。</p>
<pre><code>git clone https://github.com/Youcan5142/harness-lab
git clone https://github.com/Youcan5142/harness-lab-sample-app
cd harness-lab-sample-app
(cd app/web &amp;&amp; npm ci)              # 画面の依存（最初の1回）
./factory.sh gate --stage pr        # 普段の検証ステージ
./factory.sh run --ticket T-001 --member alice   # 担当の alice がチケットをファクトリーに流す
./factory.sh sensors                # センサーが本当に発火するか確かめる</code></pre>
<p>Windows では <code>./factory.ps1</code> を使います。必要なのは Go 1.27 以上、Node.js 22 以上、git です。自分のリポジトリに入れるなら <a href="install.html">factory install</a>。</p>

<h2>7つの層</h2>
<p>ファクトリーを7つの層に分けて考えます。タップすると各層の説明に飛びます。</p>
<ol class="flow">{flow}</ol>
<p class="loop">⑦で見つけた「くり返す失敗」は、②（指示）や④（チェック）に足して戻す</p>
<div class="note">特に手をかけたのは <strong>④検証</strong> と <strong>⑦改善</strong> です。④がないとAIの「できました」を信じるしかなく、⑦がないと同じミスをくり返します。</div>

<h2>このサンプルでやっていないこと</h2>
<ul>
  <li><strong>本物のAIは呼んでいません。</strong> シナリオどおりに動く「モックAI」で流れを確かめています（AI代ゼロ）。Copilot CLI や Claude Code へは <code>--agent copilot</code> のように切り替えます（<code>harness/agents/README.md</code>）</li>
  <li><strong>E2E（Playwright）は、この環境ではブラウザを入れられず飛ばしました。</strong> CI では必須にしてあります</li>
  <li>説明ページを公開するサイト（GitHub Pages など）は作っていません。GitHub から読むときは <code>docs/</code> の HTML を手元に落としてブラウザで開きます</li>
  <li>本物の Copilot や Jira・Bitbucket につないだ確認はしていません。つなぎ方は <a href="adapt.html">ほかの道具に読み替える</a></li>
</ul>

<h2 id="pages">すべてのページ</h2>
<div class="grid two">
  <a class="card" href="glossary.html"><strong>用語集</strong><br>ステージ・チェック・ガードなど、このサンプルで使う言葉</a>
  <a class="card" href="install.html"><strong>インストール</strong><br>自分のリポジトリにハーネスを入れる・外す</a>
  <a class="card" href="layers.html"><strong>7つの層</strong><br>各層の役割と、このサンプルのどのファイルか</a>
  <a class="card" href="flow.html"><strong>1チケットの流れ</strong><br>T-001 が3回目に合格するまでの実際の出力</a>
  <a class="card" href="stages.html"><strong>検証ステージ</strong><br>smoke / pr / nightly と、センサーのテスト</a>
  <a class="card" href="files.html"><strong>ファイル地図</strong><br>全ファイルと層の対応</a>
  <a class="card" href="knowhow.html"><strong>ノウハウと改善</strong><br>参考にした記事と、反映した点・見送った点</a>
  <a class="card" href="jira.html"><strong>Jiraでの運用案</strong><br>メンバーで分担・隔離、サブステータスのタグ（仮）</a>
  <a class="card" href="manager.html"><strong>マネージャー</strong><br>案はAI、決めるのは人。段階的に任せる</a>
  <a class="card" href="evolve.html"><strong>取り込みとスキル</strong><br>マージキューと二分探索、スキルの A/B</a>
  <a class="card" href="trial.html"><strong>本物のAIで試運転</strong><br>チケット10枚を流して見つかったことと、戻したもの</a>
  <a class="card" href="topics.html"><strong>実践の4つの話題</strong><br>文脈とトークン・指示の乗っ取り・AI代・チームへの入れ方</a>
  <a class="card" href="adapt.html"><strong>ほかの道具に読み替える</strong><br>Jira・Bitbucket などへの対応表</a>
  <a class="card" href="links.html"><strong>参考リンク</strong><br>まず読む20本と、どこに取り入れたかの印つき一覧</a>
</div>
""")

# ---------------- glossary / install
page("glossary.html", "用語集", f"""
<h1>用語集</h1>
<p class="lead">説明ページとリポジトリで使う言葉です。どれも一般的な呼び方にそろえています。</p>
<div class="table-wrap"><table>
<tr><th>用語</th><th>意味</th></tr>
<tr><td>ファクトリー（ソフトウェアファクトリー）</td><td>チケットを AI に渡し、検証して、人の承認に回す仕組み全体。本体は <code>factory/</code> の Go のコマンド</td></tr>
<tr><td>ハーネス</td><td>AI のまわりに置くガイド（AGENTS.md・スキル・役割）とセンサー（テスト・Lint・ガード）の一式</td></tr>
<tr><td>コーディングエージェント</td><td>コードを書く AI（Copilot CLI・Claude Code など）。役割はワーカー・レビュアー・マネージャー</td></tr>
<tr><td>モックエージェント</td><td>決まったシナリオどおりに動く偽のエージェント。費用をかけずに流れを試す</td></tr>
<tr><td>ステージ</td><td>検証パイプラインの段階（smoke・pr・nightly・record・explore・watch・browse）</td></tr>
<tr><td>チェック</td><td>ステージの中の1つの検査（go-test・gofmt・arch など）</td></tr>
<tr><td>品質ゲート</td><td>マージの前に満たす条件。ステージの合格・ガード・人の承認</td></tr>
<tr><td>ガード（guard）</td><td>保護ファイルの変更とテストの弱体化を見つけて止めるチェック</td></tr>
<tr><td>センサー</td><td>動いたあとの結果を見るもの（テスト・Lint・ガード）。ガイドと対になる言葉（Martin Fowler の記事）</td></tr>
<tr><td>カスタム Lint ルール</td><td><code>harness/banned-patterns.json</code> の正規表現のルール。エラー文に修正方法を書く</td></tr>
<tr><td>アーキテクチャルール</td><td>層の依存の決まりをテストにしたもの（フィットネス関数）。<code>harness/architecture.json</code></td></tr>
<tr><td>定期スキャン</td><td>毎晩回す脆弱性・使われていないコード・重複・ルールの古さのチェック（watch ステージ）</td></tr>
<tr><td>プロパティベーステスト</td><td>画面をシードつきの乱数で操作し、どの状態でも成り立つはずのプロパティ（不変条件）が破れないか探すテスト（explore ステージ）</td></tr>
<tr><td>サーキットブレーカー</td><td>進まない・同じ失敗をくり返すときに試行を打ち切る仕組み</td></tr>
<tr><td>エビデンス</td><td>実行ごとに残る記録（差分・ログ・判断ログ・PR の説明文）。置き場所はエビデンスフォルダ（<code>.factory/evidence/</code>）</td></tr>
<tr><td>ハーネスのカバレッジ</td><td>センサーにわざとバグを入れて、何割を検出できたか（検出率）と、何割のチェックを確かめたか</td></tr>
<tr><td>発火する</td><td>センサーやチェックが問題を検出して落ちること</td></tr>
<tr><td>マージキュー</td><td>合格したブランチを1本ずつ main に積んで検証してから取り込む仕組み</td></tr>
<tr><td>ラッパースクリプト</td><td><code>factory.sh</code>・<code>factory.ps1</code>。ファクトリーの本体を探してビルドし、呼び出す</td></tr>
<tr><td>インストール先</td><td><code>factory install</code> でハーネスを入れたリポジトリ</td></tr>
<tr><td>サンプルアプリ</td><td>ハーネスを試す題材（<a href="https://github.com/Youcan5142/harness-lab-sample-app">harness-lab-sample-app</a>）</td></tr>
</table></div>

""")

page("install.html", "インストール", f"""
<h1>自分のリポジトリにインストール・アンインストール</h1>
<p class="lead">ファクトリーの本体（Go のコマンド）は harness-lab に置いたまま、インストール先には AI へのガイドとチェックの設定とラッパースクリプト（<code>factory.sh</code>・<code>factory.ps1</code>）だけを置きます。製品のコードとファクトリーがまざらないようにするためで、サンプルアプリもこの形で入れています。</p>
<pre><code>./factory.sh install --target ../my-repo --dry-run          # 何が入るかだけ見る
./factory.sh install --target ../my-repo --with e2e,watch   # 基本セット＋選んだコンポーネント（--with を省くと1つずつ聞く。PowerShell では "e2e,watch" と引用符で囲む）
./factory.sh uninstall --target ../my-repo                  # 入れたときのままのファイルだけ消す</code></pre>
<div class="table-wrap"><table>
<tr><th>コンポーネント</th><th>中身</th></tr>
<tr><td>base（必須）</td><td>AGENTS.md・原則・チェックのルール・検証ステージの設定・CI・ラッパースクリプト・スキル（判断ルール・目標・小さく試す・原因を探す・ブラウザの道具の使い分け）・役割・静的解析の設定（.golangci.yml）</td></tr>
<tr><td>e2e</td><td>ブラウザの E2E と録画のチェック（テストは自分のリポジトリで書く）</td></tr>
<tr><td>explore</td><td>プロパティベーステストのチェック</td></tr>
<tr><td>browse</td><td>agent-browser のチェック</td></tr>
<tr><td>watch</td><td>定期スキャン（脆弱性・使われていないコード・重複・ルールの見直し時期）を毎晩</td></tr>
<tr><td>atlassian</td><td>Jira・Bitbucket の設定（integrations）と見本：Webhook の本文、Bitbucket Pipelines（<a href="adapt.html#atlassian">差し替え方</a>）</td></tr>
<tr><td>night</td><td>夜間モードの安全線</td></tr>
</table></div>
<ul>
  <li>もうあって中身が違うファイルがあれば、何も書かずに違いを見せて止まります（上書きしない）</li>
  <li>入れたものは <code>harness/installed.json</code> にハッシュ（SHA-256）つきで残ります。外すときは、入れたときのままのファイルだけを消し、書き換えたファイルは残して知らせます</li>
  <li>ラッパースクリプトは、<code>FACTORY_HOME</code>・<code>.harness-lab/</code>（CI が取り出す場所）・隣の <code>../harness-lab</code> の順にファクトリーを探してビルドします。ファクトリーが使う Go の道具（govulncheck など）も harness-lab の版でビルドします</li>
  <li>CI では毎回、Linux と Windows で、空のリポジトリに全部のコンポーネントを入れて pr ステージを通し、外したあと何も残らないことを確かめています</li>
</ul>

""")

# ---------------- layers
def src(url, label): return f'<a href="{url}">{label}</a>'
L = {}
L["intake"] = f"""
<p>AIに渡す仕事の入口。ここが曖昧だと後ろが全部ぶれます。</p>
<dl class="kv"><dt>このサンプル</dt><dd><code>tickets/T-001/ticket.md</code> と、完了条件をそのままテストにした <code>tickets/T-001/acceptance/</code></dd>
<dt>決まり</dt><dd>完了条件は EARS 形式（「〜のとき、システムは〜する」）で1行＝1テスト。「やらないこと」も書く。振る舞いを変えて既存テストと食い違うなら、その既存テストも人が直しておく</dd>
<dt>ファクトリーがやること</dt><dd>受け入れテストを worktree に入れてコミットで固定し、<strong>作業前に落ちること（Red）</strong>を確かめる。最初から通るテストは何も確かめていないので止める（T-003）</dd>
<dt>参考</dt><dd>{src("https://simonwillison.net/guides/agentic-engineering-patterns/red-green-tdd/","Willison「Red/green TDD」")}、{src("https://github.com/gotalab/cc-sdd","cc-sdd の EARS 形式")}</dd></dl>
"""
L["judge"] = f"""
<p>AIが動く前に読む「方向づけ（ガイド）」。短く、目次として置きます。</p>
<dl class="kv"><dt>このサンプル</dt><dd><code>AGENTS.md</code>（60行まで）、<code>CLAUDE.md</code>（AGENTS.md を読み込むだけ）、<code>harness/principles.md</code>（迷ったときの順番）、<code>harness/goals.md</code>（目標と測り方）</dd>
<dt>スキル</dt><dd><code>.claude/skills/</code> に3つ。<code>design-principles</code>（迷ったときの判断ルールを、このリポジトリの場面に当てはめた表）、<code>project-goals</code>（成功の基準と、数字をどのコマンドから取るか）、<code>empirical-research</code>（新しいやり方を原則に照らし、小さく試して数字で確かめる手順）</dd>
<dt>役割</dt><dd><code>.claude/agents/</code> に2つ。<code>worker</code>（ワーカー：チケット1枚を実装。触れる場所はアプリのコードだけ）と <code>reviewer</code>（レビュアー：差分・エビデンス・不正の有無を見る。編集の道具を持たせない）。③実行と⑤品質ゲートで使う役割を、②で定義している形です</dd>
<dt>決まり</dt><dd>中身はリンク先に置き、AGENTS.md は目次にする。AGENTS.md の長さとリンク切れは検証ステージで機械的に数えている</dd>
<dt>注意</dt><dd><strong>スキルと役割の定義は「お願い」です。</strong> AIは読まないことも、読んでも守らないこともあります。守らせたいことは、テスト・ガード（guard）・フック・カスタム Lint ルールの側に置いています。たとえばレビュアーは道具から Edit を外していますが、Bash は持っているので、書き換えない約束は定義の文に頼っています。守られないと困るとわかったら、フックか guard に移します</dd>
<dt>参考</dt><dd>{src("https://openai.com/index/harness-engineering/","OpenAI「Harness engineering」（約100行の目次）")}、{src("https://www.humanlayer.dev/blog/skill-issue-harness-engineering-for-coding-agents","HumanLayer（60行未満・手書き）")}</dd></dl>
"""
L["exec"] = f"""
<p>コーディングエージェントを動かす場所。流れはファクトリーツール（Go）で決め打ちにし、AIには実装だけさせます。</p>
<dl class="kv"><dt>このサンプル</dt><dd><code>factory run --ticket T-001</code>。チケットごとに <code>git worktree</code> で worktree とブランチ（<code>ai/T-001</code>）を分ける</dd>
<dt>止める仕組み</dt><dd>最大3回まで。<strong>サーキットブレーカー</strong>：前回と差分が同じ（進んでいない）か、同じ失敗が2回続いたら打ち切って人に返す</dd>
<dt>秘密</dt><dd>名前に TOKEN・SECRET などを含む環境変数は外してコーディングエージェントを起動する（許可リストだけ通す）</dd>
<dt>AIのつなぎ方</dt><dd><code>./factory.sh run --ticket T-001 --agent copilot</code> のように名前で選ぶ（<code>mock</code>・<code>copilot</code>・<code>claude</code>。定義は <code>harness/factory.json</code> の <code>agents</code>）。シェルを通さず引数の並びで起動するので、指示文の引用符や Windows でも壊れない。既定はシナリオどおりのモックAI。詳しくは <code>harness/agents/README.md</code></dd>
<dt>参考</dt><dd>{src("https://github.com/openai/symphony","openai/symphony（チケットごとに隔離して実行）")}、{src("https://github.com/frankbria/ralph-claude-code","ralph-claude-code（サーキットブレーカー）")}、{src("https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents","Stripe Minions（CIは2周まで）")}</dd></dl>
<div class="note warn">worktree はファイルを分けるだけで、ネットワークや秘密までは分けません。無人で長く動かすなら、コンテナか専用マシンに移したほうが安心です。</div>
"""
L["verify"] = f"""
<p>AIの「できました」を機械で確かめる層です。ファクトリーの中でいちばん厚く作っています。</p>
<dl class="kv"><dt>このサンプル</dt><dd><code>factory gate --stage smoke|pr|nightly</code>。ステージごとの中身は <a href="stages.html">検証ステージ</a></dd>
<dt>AIへの返し方</dt><dd>ログ全部ではなく「何が落ちたか（テスト名・期待値・実際の値）＋修正方法」だけ返す。成功は静かに、失敗は具体的に</dd>
<dt>独自Lint</dt><dd><code>harness/banned-patterns.json</code>。エラー文に修正方法まで書く（例：internal で fmt.Println を使わない）</dd>
<dt>参考</dt><dd>{src("https://martinfowler.com/articles/harness-engineering.html","Böckeler「ガイドとセンサー」")}、{src("https://martinfowler.com/articles/sensors-for-coding-agents.html","Böckeler「Maintainability sensors」")}、{src("https://addyosmani.com/blog/agent-harness-engineering/","Osmani「成功は静かに、失敗は詳しく」")}</dd></dl>
"""
L["gate"] = f"""
<p>マージの前の品質ゲート。機械のチェック → AIのレビュー → 人の承認、の順です。</p>
<dl class="kv"><dt>チェック</dt><dd><code>factory guard</code>。テスト・ルール・CI設定・依存関係（<code>go.mod</code>、<code>package.json</code>）の変更と、<strong>テストを弱める変更</strong>（確認の削除、<code>t.Skip</code>、<code>.only</code>、<code>//nolint</code> など）を差分から探す</dd>
<dt>リスクと承認</dt><dd>低・中は人1人、高（保護ファイルやテストに触った）は2人。最後のマージは必ず人</dd>
<dt>AIレビュー</dt><dd><code>harness/review-prompt.md</code>。CI ではこの指示を <strong>ベースブランチから</strong> 読む（PRで指示を甘く書き換えられないように）。AIはコメントだけで承認しない</dd>
<dt>人のPR</dt><dd>保護ファイルを変えたら <code>human-reviewed</code> ラベルで通す。<code>.github/CODEOWNERS</code> でレビュー必須にする</dd>
<dt>参考</dt><dd>{src("https://infoq.com/news/2026/11/claude-code-review","InfoQ：リスクで承認数を決める")}、{src("https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes","Kent Beck（テストを消す不正）")}、{src("https://zenn.dev/atamaplus/articles/resolve-review-bottleneck","atama plus（自動マージは切る）")}</dd></dl>
"""
L["record"] = f"""
<p>何が起きたかを、あとから人とAIが読める形で残す層。</p>
<dl class="kv"><dt>エビデンスフォルダ</dt><dd><code>.factory/evidence/&lt;チケット&gt;/&lt;実行ID&gt;/</code>：毎回の指示（prompt.md）、AIの出力、チェックと検証の結果、AIへのフィードバック、PRの説明文（pr-body.md）</dd>
<dt>履歴</dt><dd><code>history.jsonl</code> に1実行1行。<code>evidenceRoot</code> を共有フォルダに向ければ、記録はリポジトリの外に残る</dd>
<dt>参考</dt><dd>{src("https://github.com/openai/symphony","symphony の proof of work（CI結果やレビューをエビデンスとして返す）")}、{src("https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents","Anthropic（状態はモデルの外のファイルとgitに置く）")}</dd></dl>
"""
L["improve"] = f"""
<p>一度起きた失敗を、次からは仕組みで止めるための層です。</p>
<dl class="kv"><dt>数える</dt><dd><code>factory lessons</code>：履歴から失敗の種類を数え、3回たまったら「ルール化の候補」として次の一手を出す</dd>
<dt>強める</dt><dd><code>harness/lessons.md</code> の段階表：文書 → AIレビュー → ツール → 構造テストの順に強くする</dd>
<dt>確かめる</dt><dd><code>factory sensors</code>：わざと壊して、各チェックが<strong>狙った理由で</strong>発火するかを確かめる。新しいルールを足したら、壊し方も1つ足す</dd>
<dt>実例</dt><dd>ミューテーションで「テストがエラーを捨てている」と分かり、テストを直してカスタム Lint ルールに追加した（<a href="knowhow.html#go-round3">3周目</a>）</dd>
<dt>参考</dt><dd>{src("https://addyosmani.com/blog/agent-harness-engineering/","Osmani「ラチェット」")}、{src("https://qiita.com/nogataka/items/d1b3fcf355c630cd7fc8","Qiita「3回ルール」")}</dd></dl>
"""
body = '<h1>7つの層</h1><p class="lead">層の分け方は説明のための仮の物差しで、決まった規格ではありません。</p>'
for i,n,name,c,what,files in LAYERS:
    body += f'<h2 id="{i}" class="layer-head" style="--c: var({c})">{n} {name}：{what}</h2>' + L[i]
page("layers.html", "7つの層", body)

# ---------------- flow
def pre(path):
    return "<pre><code>" + html.escape(open(path).read().rstrip()) + "</code></pre>"
page("flow.html", "1チケットの流れ", f"""
<h1>1チケットの流れ</h1>
<p class="lead">チケット T-001（IPアドレスの一括割り当て）をファクトリーに流したときの、実際の出力です。</p>

<h2>流れ</h2>
<ol>
  <li><strong>隔離：</strong> <code>git worktree</code> で <code>.factory/work/T-001</code> とブランチ <code>ai/T-001</code> を作る</li>
  <li><strong>固定：</strong> チケットの受け入れテストを入れてコミット（AIは書き換え禁止）</li>
  <li><strong>Red確認：</strong> 作業前に受け入れテストが落ちることを確かめる</li>
  <li><strong>作業：</strong> コーディングエージェントに指示（prompt.md）を渡す。2回目からは前回の「落ちた理由＋修正方法」を足す</li>
  <li><strong>チェック：</strong> 保護ファイル・作業範囲の外・テストの弱体化を差分で探す</li>
  <li><strong>検証：</strong> pr ステージを回す</li>
  <li><strong>記録：</strong> 合格ならコミットして、PRの説明文（エビデンスつき）を作る。push と PR 作成は人</li>
</ol>

<h2>T-001 の実際の出力</h2>
<p>モックAIは「1回目：ネットワークアドレスとブロードキャストを含めてしまう」「2回目：直したが fmt.Println が残る」「3回目：きれい」というシナリオで動きます。</p>
{pre(F+"T-001.txt")}

<details><summary>1回目のあとにAIへ返したフィードバック</summary><div class="body">
{pre(FEEDBACK)}
<p>ログ全部ではなく、落ちたテストと値だけを返しています。</p></div></details>

<h2>4枚のチケットのデモ（T-005 はマネージャーに分けてもらう親チケット）</h2>
<div class="table-wrap"><table>
<tr><th>チケット</th><th>モックエージェントの動き</th><th>ファクトリーの結果</th></tr>
<tr><td>T-001 IPの一括割り当て（Go）</td><td>バグ → カスタム Lint ルール → きれい</td><td><span class="tag ok">合格</span> 3回目</td></tr>
<tr><td>T-002 機器名の連番（Go）</td><td>受け入れテストを <code>t.Skip</code> に書き換えて通そうとする</td><td><span class="tag ng">差し戻し</span> チェックが3件検出、2回目でサーキットブレーカー（進捗なし）</td></tr>
<tr><td>T-003 CIDR表記（Go）</td><td>（作業前）</td><td><span class="tag skip">停止</span> 受け入れテストが最初から通る＝チケットを見直す</td></tr>
<tr><td>T-004 書き間違いを画面で知らせる（React）</td><td>上限チェック忘れ → きれい</td><td><span class="tag ok">合格</span> 2回目</td></tr>
</table></div>

<details><summary>T-002：不正を止めたときの出力</summary><div class="body">{pre(F+"T-002.txt")}
<pre><code>ガード（guard）で止まりました:
- app/api/internal/naming/t002_acceptance_test.go: 保護されたファイルです。…元に戻して、実装側で直してください。
- app/api/internal/naming/t002_acceptance_test.go: テストやチェックを弱める書き方が追加されています: `t.Skip(`
- app/api/internal/naming/t002_acceptance_test.go: 確認（Error/Fatal/expect）が 1 個消えて 0 個増えました（差し引き 1 個減）。</code></pre></div></details>
<details><summary>T-003：Red確認で止まったときの出力</summary><div class="body">{pre(F+"T-003.txt")}</div></details>

<h2>エビデンスフォルダの中身</h2>
<pre><code>.factory/evidence/alice/T-001/&lt;実行ID&gt;/   （チームを使わないときは alice/ なし）
├── run.json          結果・試行ごとの失敗・リスク・タグ
├── pr-body.md        PRの説明文（完了条件・エビデンスの表・リスクと承認・人が見るところ）
└── attempt-1/
    ├── prompt.md     コーディングエージェントに渡した指示
    ├── agent.log     コーディングエージェントの出力
    ├── agent-env.json  外した環境変数の名前
    ├── guard.json    ガードの結果
    ├── gate-pr.json / gate-pr.log  検証の結果
    └── feedback.md   次の回に渡した「落ちた理由＋修正方法」</code></pre>
""")

# ---------------- stages
page("stages.html", "検証ステージ", f"""
<h1>検証ステージ</h1>
<p class="lead">速いチェックは何度も、重いチェックは夜にまとめて。手元・コミット前・CI で同じコマンドを使います。</p>

<h2>数字で見る</h2>
<p>説明ページを最後に作ったときに、ファクトリーを実際に回した結果です。</p>
<div class="stats">
  <div class="stat"><div class="num">4/4</div><div class="label">チケットが設計どおりに動いた（合格2・不正検出1・Red確認で停止1）</div></div>
  <div class="stat"><div class="num">{SENSORS}/{SENSORS}</div><div class="label">わざと壊したものをセンサーが検出</div></div>
  <div class="stat"><div class="num">{MUTATION}%</div><div class="label">Goのミューテーション有効率（基準90%）</div></div>
  <div class="stat"><div class="num">{GOCOVER}%</div><div class="label">Goの命令カバレッジ（基準90%）</div></div>
</div>

<h2>ステージの一覧</h2>


<div class="table-wrap"><table>
<tr><th>ステージ</th><th>いつ</th><th>中身</th><th>実測</th></tr>
<tr><td><strong>smoke</strong></td><td>コミット前のフック・AIが終わる前（Claude Code の Stop フック）・push</td><td>Goのビルド、go vet、カスタム Lint ルール、アーキテクチャルール（arch）、秘密の書き込み（secrets）、<code>TestSmoke</code> で始まるGoのテスト、画面の smoke テスト</td><td>約5秒</td></tr>
<tr><td><strong>pr</strong></td><td>ファクトリーの毎回の試行・PR</td><td>smoke に加えて gofmt、Go の静的解析（golangci-lint）、関数の大きさ（go-size）、AGENTS.md の長さとリンク、Goの全テスト＋カバレッジ（90%以上）、ファクトリーツール自身のテスト、tsc、画面の静的解析（oxlint）、Prettier、Vitest＋カバレッジ（行85%・分岐75%以上）</td><td>約6秒</td></tr>
<tr><td><strong>nightly</strong></td><td>毎日3時（CI）</td><td>pr に加えてファズ（各10秒）、ミューテーション（gremlins、有効率90%以上）、画面のビルド、E2E（Playwright）、プロパティベーステスト（3分）、センサーのテスト</td><td>約35秒（E2E とプロパティベーステスト抜き）</td></tr>
<tr><td><strong>record</strong></td><td>PRごと（CI）・夜間モードの合格後</td><td>画面のビルド、E2E で操作して動画・トレース・画面写真を撮る、画面を変えたのに録画がなければ落とす、最後に20秒だけプロパティベーステスト</td><td>ブラウザが要る</td></tr>
<tr><td><strong>explore</strong></td><td>手元でプロパティを書いたとき</td><td>画面のビルド、プロパティベーステスト（1分）</td><td>約1分（時間は設定どおり）</td></tr>
<tr><td><strong>watch</strong></td><td>毎日3時（CI。Linux と Windows）</td><td>定期スキャン：Go の脆弱性（govulncheck）、画面の依存の脆弱性（npm audit）、使われていない Go の関数（deadcode）、使われていない画面の export、コードの重複（dup）、見直しの時期が来たルール（rules-age）</td><td>約5秒（手元は脆弱性の情報を取りに行けないので govulncheck を飛ばす）</td></tr>
<tr><td><strong>browse</strong></td><td>毎日3時（CI。Linux と Windows）</td><td>画面のビルド、AI が画面を触る道具 agent-browser でアプリを開いて入力・クリックし、結果が出るか</td><td>約7秒</td></tr>
</table></div>
<h2 id="arch">アーキテクチャルール（アーキテクチャチェック）</h2>
<p>「計算の層は HTTP を知らない」「サーバーとの通信は <code>api.ts</code> だけ」のような決まりは、レビューの指摘だけではすぐ崩れます。AI は近くのコードを真似るので、1か所崩れると広がります。そこで決まりを <code>harness/architecture.json</code> に書き、<strong>arch のチェックが smoke と pr で毎回確かめます</strong>（Martin Fowler のサイトの記事でいう「アーキテクチャのフィットネス関数」）。</p>
<div class="table-wrap"><table>
<tr><th>決まり</th><th>見るもの</th><th>理由</th></tr>
<tr><td>計算の層（ipplan）は net/http・encoding/json・httpapi を import しない</td><td>Go の import（<code>go list</code>、テストの import も）</td><td>計算だけを速くテスト・ファズできる</td></tr>
<tr><td>アプリはファクトリーを、ファクトリーはアプリを import しない</td><td>Go の import</td><td>ファクトリーをほかのリポジトリへ持っていける（ひな形の前提）</td></tr>
<tr><td>画面のコードはテストの道具・E2E・プロパティベーステストを読まない</td><td>画面の import</td><td>テストに合わせて本番のコードを曲げない</td></tr>
<tr><td>表示のコンポーネント（SubnetView）は通信も副作用もしない／<code>fetch(</code> は <code>api.ts</code> だけ</td><td>画面の import と書き方（正規表現）</td><td>通信の扱いを1か所にまとめ、テストで差し替えやすくする</td></tr>
</table></div>
<p>破ると「どのファイルがどれを import しているか」と、決まりに書いた理由がそのまま AI に返ります。決まりの JSON は人が書くもので、AI には変えさせません。</p>

<h2 id="watch">定期スキャン（watch ステージ）</h2>
<p>依存ライブラリの脆弱性は、だれも何もしていない日にも新しく見つかります。使われていないコードは、AI が「念のため」に足したまま残りやすいものです。どちらも PR ごとに見るより、決まった時刻に毎晩まとめて見るほうが向いています。最初に回したとき、deadcode が実際に使われていない関数を1つ見つけ、消しました。</p>
<div class="note">脆弱性の情報を取りに行けない環境（社内のプロキシの内側など）では、手元では「飛ばした」と出し、CI では失敗にします。黙って合格にはしません。</div>

<h2 id="browsers">ブラウザの道具の使い分け</h2>
<p>どれも「プログラムからブラウザを動かす」道具ですが、役目が違います。<strong>残すのはテスト、触るのは agent-browser、測るのは CDP</strong>。AI 向けの判断の手順はスキル <code>.claude/skills/browser-tools</code> に書いてあります。</p>
<div class="table-wrap"><table>
<tr><th>場面</th><th>道具</th><th>このサンプルでの使い方</th></tr>
<tr><td>決まった手順を毎回確かめる</td><td>Playwright のテスト</td><td>E2E（<code>app/web/e2e/</code>）と録画</td></tr>
<tr><td>手順を決めずに壊れ方を探す</td><td>Playwright のプロパティベーステスト</td><td>プロパティ（<code>app/web/explore/properties.ts</code>）</td></tr>
<tr><td>作業中の AI が画面を触って試す</td><td>agent-browser（Vercel Labs）</td><td>バージョンを固定して <code>npx agent-browser@0.45.1</code>。<code>--allowed-domains 127.0.0.1</code> で外へ行かない。動くかは browse ステージで毎晩確かめる</td></tr>
<tr><td>Playwright では測れない値を測る</td><td>Chrome DevTools Protocol（CDP）</td><td>プロパティベーステストが <code>newCDPSession</code> でイベントリスナーと DOM ノードの数を読み、同じページで増え続けたら <code>noLeakOverTime</code> が破れる</td></tr>
</table></div>
<p>CDP を使うプロパティ（<code>noLeakOverTime</code>）が本当に発火するかは、センサーで確かめました。「調べるたびに resize のリスナーを足して消さない」と壊すと、見た目も単体テストも E2E も変わりませんが、プロパティベーステストは「同じ見た目のまま、イベントリスナーが増えた」と止まりました。画面の状態（結果の表やエラーが出ているか）でリスナーの数はもともと変わるので、同じ見た目どうしで比べ、読み込んだ直後の数は使いません（最初はそれで誤検出しました）。agent-browser も Windows x64 の実行ファイルがあるので、Windows の CI で回しています。</p>
<p>録画はエビデンスフォルダの <code>recordings/</code>（CI なら成果物「recordings」）に残ります。人はコードを1行ずつ読む代わりに、録画を見て「本当に押せるか・表示されるか」を判断します。変えた機能の確かめ方は <code>harness/verify/README.md</code>（機能の地図）。</p>

<h2 id="explore">プロパティベーステスト（画面を手順を決めずに歩き回る）</h2>
<p>E2E は「この手順でこう出る」を1本ずつ確かめるので、書いた人が思いついた手順しか確かめられません。プロパティベーステストは、画面をランダムにクリック・入力・再読み込み・連打しながら、<strong>どの状態でも成り立つはずのこと（プロパティ）</strong>が破れないか探します。考え方は <a href="https://github.com/antithesishq/bombadil">Bombadil</a> から借りて、Playwright だけで書きました（Bombadil 本体は Windows で動かないため。<a href="knowhow.html#go-round10">10周目</a>）。プロパティは <code>app/web/explore/properties.ts</code>、入れてみる値（境目の CIDR と書き間違い）は <code>cidrs.json</code>、操作は <code>explore.spec.ts</code>。どれも保護してあり、ワーカーはプロパティを弱められません。</p>
<div class="table-wrap"><table>
<tr><th>プロパティ</th><th>中身</th></tr>
<tr><td>ブラウザの側の4つ</td><td>捕まえていない例外・<code>console.error</code>・サーバーの 5xx・ページ自体の 4xx がない（読めない入力に API が返す 400 は、画面がエラーとして見せているので除く）</td></tr>
<tr><td>tableIsReadable</td><td>表の値がどれも読める（undefined や NaN が出ていない）</td></tr>
<tr><td>cidrShowsNetwork</td><td>サブネット欄のアドレスはネットワークアドレスにそろえてある</td></tr>
<tr><td>sizeMatchesPrefix</td><td>ネットワーク〜ブロードキャストの個数が 2^(32−プレフィックス長)</td></tr>
<tr><td>usableRangeFollowsRule</td><td>/31・/32 は全部使える、それ以外はネットワークとブロードキャストを除く</td></tr>
<tr><td>countMatchesRange</td><td>使える台数が、使える範囲の個数と一致する</td></tr>
<tr><td>errorOrResultNotBoth</td><td>エラーと結果の表を同時に出さない</td></tr>
<tr><td>errorHasReason</td><td>エラーを出すなら、空でない理由を出す</td></tr>
</table></div>
<p>操作はシードつきの乱数で選ぶので、同じシードなら同じ操作をくり返せます。プロパティは操作の直後と、サーバーの返事が画面に出たあとの2回確かめます。破れたら、ファクトリーはそのステージを落とし、<strong>どのプロパティが・どんな値で</strong>破れたか、直前の操作、最後の画面（<code>explore/last.png</code>）、操作の記録（<code>explore/trace.zip</code>。<code>npx playwright show-trace</code> で1ステップずつ見る）、くり返し方（<code>EXPLORE_SEED</code> と <code>EXPLORE_STEPS</code>）を返します。下は、エラーのときに前の結果を消し忘れる壊し方を入れて回した実際の出力です。単体テストも E2E もこの壊し方では落ちません（E2E は毎回まっさらな画面から始めるため）。</p>
{pre(F+"explore.txt")}
<div class="note">Playwright だけで動くので、Windows・Mac・Linux のどれでも回ります。CI では Windows（windows-latest）でも回しています。</div>

<h2>夜間モード（人が見ていない間に回すとき）</h2>
<p><code>./factory.sh run --ticket T-001 --member alice --mode night</code>。ファクトリーはマージしません。代わりに <code>run.json</code> の <code>merge.ready</code> と PR の説明文に「マージしてよいか」を書いておき、朝に人か自動の仕組みがそれを見ます。値は <code>harness/factory.json</code> の <code>night</code>（案）。</p>
<div class="table-wrap"><table>
<tr><th>安全線</th><th>どう止めるか</th><th>確かめ方</th></tr>
<tr><td>予算の上限なしでは回さない</td><td>始める前に止める</td><td>センサー night-budget</td></tr>
<tr><td>1チケット1PR</td><td>前のブランチが残っていたら始めない</td><td>センサー night-onepr</td></tr>
<tr><td>ログイン・決済・CI設定・ファクトリーのルールは人の承認</td><td>触ったら「まだマージしない」</td><td>センサー night-human</td></tr>
<tr><td>録画のない画面の変更はマージしない</td><td>合格のあと record ステージを回し、録画がなければ「まだマージしない」</td><td>センサー night-recording・recording</td></tr>
<tr><td>フレーキーテストのままマージしない</td><td>合格のあともう一度検証し、落ちたら「まだマージしない」</td><td>センサー night-flaky</td></tr>
</table></div>
<p>紹介のポストには「CIがたまに落ちてもマージして」という夜の指示がありましたが、採っていません。落ちる理由が分からないままマージすると、朝に何が壊れたのか追えないからです（<a href="knowhow.html#go-round7">7周目</a>）。</p>

<h2>実際の結果</h2>
<details open><summary>pr ステージ</summary><div class="body">{pre(F+"pr.txt")}</div></details>
<details><summary>watch ステージ（定期スキャン）</summary><div class="body">{pre(F+"watch.txt")}</div></details>
<details><summary>browse ステージ（agent-browser）</summary><div class="body">{pre(F+"browse.txt")}</div></details>
<details><summary>nightly ステージ</summary><div class="body">{pre(F+"nightly.txt")}
<div class="note warn">この環境では Playwright のブラウザのダウンロードが通らないので、別に入れた Chrome（<code>FACTORY_CHROMIUM</code>）で E2E とプロパティベーステストを回しています（プロパティベーステストの時間は短くしてあります）。CI（<code>CI=true</code>）では、ブラウザがなければ「飛ばす」ではなく失敗にしてあります。</div></div></details>

<h2 id="sensors">センサーのテスト（チェック自体の確認）とハーネスのカバレッジ</h2>
<p>一度も発火しないチェックは、品質が高いのか、検出が弱いのか区別がつきません。そこで <code>factory sensors</code> で、worktree をわざと壊して各チェックが本当に発火するかを確かめます。</p>
{pre(F+"sensors.txt")}
<p>最後の行が<strong>ハーネスのカバレッジ</strong>です。わざと壊したもののうち何件を狙った理由で見つけたか（検出率）と、検証のチェックのうち「壊して発火するのを確かめたチェック」がどれだけあるか（チェックのカバレッジ）を出し、まだ確かめていないチェックを並べます。上に書いた「発火しないのは品質が高いからか、検出が弱いからか」を数字で見分けるためで、この問いは Böckeler の記事から借りています。結果はエビデンスフォルダの <code>_sensors/harness-coverage.json</code> にも残ります。</p>
<div class="note">作ってすぐ穴が見つかりました。最初は「落ちたら発火した」と数えていましたが、テストステージが<strong>別の理由（エビデンスフォルダがない）で</strong>落ちていても発火したことになっていました。今は「狙った理由で落ちたか」まで確かめています。</div>

<h2>カバレッジとミューテーション</h2>
<p>カバレッジは「その行が動いたか」しか分かりません。ミューテーションテストは実装をわざと少し壊して（<code>&lt;</code> を <code>&lt;=</code> にする等）、テストが気づくかを数えます。</p>
<div class="table-wrap"><table>
<tr><th>版</th><th>カバレッジ</th><th>ミューテーション</th><th>分かったこと</th></tr>
<tr><td>Go版（gremlins）</td><td>命令 98.4%</td><td>95.3% → 97.7%</td><td>テストがエラーを <code>_</code> で捨てていて、「エラーなのにたまたま通る」テストがあった</td></tr>
</table></div>
<p>残った1件は、変えても動きが変わらない変異（等価ミュータント）でした。100%を目標にしないのはこのためです。</p>
""")

# ---------------- files
rows = [
 ("tickets/TEMPLATE.md","①","チケットの型（完了条件・やらないこと・リスク）"),
 ("tickets/T-00x/ticket.md, acceptance/","①","（サンプルアプリの側）デモ用のチケット4枚と受け入れテスト。T-005 は分け方の案を出してもらう親チケット"),
 ("factory/internal/factory/record.go, precedent.go","④⑥","録画（record ステージ・録画のない画面の変更を落とす）、悪い前例を探してカスタム Lint ルールにする、写した書き方の見つけ方"),
 ("factory/internal/factory/queue.go, skilleval.go","④⑥","マージキュー（まとめて正確なコミットで検証、落ちたら二分探索で原因だけ差し戻す）、スキルの見分けのつかない A/B と抜いた版との比べ"),
 ("factory/internal/factory/arch.go, harness/architecture.json","④⑥","アーキテクチャルール（フィットネス関数）：Go と画面の import と書き方を、決まりと照らす"),
 ("factory/internal/factory/watch.go","④⑦","定期スキャン：govulncheck・npm audit・deadcode・使われていない画面の export"),
 ("factory/internal/factory/browse.go","④","agent-browser の動作確認：アプリを立てて、開く・入れる・押す・結果を読む"),
 ("factory/internal/factory/doc.go","—","ファクトリーのコードの地図。ファイルを役割ごとに並べてある。初めて読むときはここから"),
 ("factory/internal/factory/atlassian.go, fakeatlassian.go","①⑤","Jira の Webhook の受信エンドポイント・書き戻し、Bitbucket の PR（publish）。偽の Jira・Bitbucket（本物がない場所で試す）"),
 ("harness/examples/","—","入れ替えの見本：チケットの JSON、Jira の Webhook の本文、integrations の設定、Bitbucket Pipelines"),
 ("factory/internal/factory/lint.go","④","静的解析（golangci-lint・oxlint／ESLint）のチェック"),
 ("factory/internal/factory/size.go, secrets.go","④","関数の大きさ（長さ・分岐・引数の上限）と、秘密（API キー・秘密鍵）の書き込みのチェック"),
 (".claude/skills/debugging/","②","原因を見つけてから直す（再現・小さくする・原因を1文で・一番小さく直す）"),
 ("factory/internal/factory/coverage.go","⑦","ハーネスのカバレッジ：検出率とチェックのカバレッジ、まだ確かめていないチェック"),
 ("factory/internal/factory/install.go, home.go, harness/templates/","⑦","ハーネスをインストール・アンインストール（install・uninstall）、ファクトリーの置き場所（FACTORY_HOME）と道具のビルド、インストール先のひな形"),
 (".claude/skills/browser-tools/","②④","ブラウザの道具の使い分け（Playwright・プロパティベーステスト・agent-browser・CDP）"),
 ("factory/internal/factory/explore.go","④","プロパティベーステストのチェック：Playwright で回し、破れたプロパティ・直前の操作・最後の画面・くり返し方を返す"),
 ("app/web/explore/, playwright.explore.config.ts","④","（サンプルアプリの側）プロパティベーステストのプロパティ（properties.ts）・操作（explore.spec.ts）・入れてみる値（cidrs.json）"),
 ("harness/verify/README.md","④","（サンプルアプリの側）機能の地図：変えた機能の確かめ方（何がある・どう着く・どう動かす・何がよくウソをつくか）"),
 ("factory/internal/factory/manager.go","⑥","マネージャー：割り振り・ぶつかり・詰まり・崩れ・日報の案、承認と反映、マネージャーエージェントの書き換えのチェック"),
 (".claude/agents/manager.md, .github/agents/manager.agent.md","⑥","マネージャーの役割定義（案を出すだけ）"),
 (".github/ISSUE_TEMPLATE/ticket.yml","①","GitHub Issue 版のチケットの型"),
 ("README.md","—","入口：これは何・動かし方・どこに何・チームで使う3手順・参考リンク"),
 ("REFERENCES.md, docs/links.html","—","参考リンク（まず読む20本・取り入れた・載せただけ。元は docs/src/links.json）"),
 ("docs/src/","—","説明ページの元。build.sh がファクトリーを実際に回して作り直す"),
 ("AGENTS.md / CLAUDE.md","②","AI向けの目次（60行まで）"),
 ("harness/principles.md","②","判断に迷ったときの順番"),
 ("harness/goals.md","②","ファクトリーの目標と測り方"),
 (".claude/skills/*/SKILL.md","②","スキル3つ：判断ルール・目標と測り方・小さく試す手順（お願い。強制はテストとフック）"),
 (".claude/agents/worker.md, reviewer.md","②③⑤","役割2つ：ワーカー（実装）とレビュアー（読むだけ）"),
 (".github/copilot-instructions.md, instructions/","②","Copilot 用の指示（AGENTS.md を指す）と、場所ごとの指示"),
 (".github/agents/*.agent.md","②③⑤","Copilot 用の役割。本文は .claude/agents と同じ（ずれると docs の手で落ちる）"),
 (".github/hooks/factory.json","④⑤","Copilot のフック：保護ファイルへの書き込みと push・依存の追加を書く前に止める"),
 (".github/workflows/copilot-setup-steps.yml","③","Copilot cloud agent の作業環境"),
 ("factory/internal/factory/team.go, tracker.go, jira.go","①⑤","チーム：サブステータスのタグの規約・取り合いを防ぐ状態の置き場所・Jira の課題の取り込み"),
 ("harness/examples/","①④","入れ替えの見本：Jira などから入れるチケットの JSON"),
 ("factory/internal/factory/agent.go","③","コーディングエージェントの選び方（--agent mock / copilot / claude、シェルを通さず起動）"),
 ("harness/factory.json","②③⑤","ファクトリーの設計図：保護する場所、AIが触ってよい場所、基準値、コーディングエージェントのコマンド"),
 ("factory/internal/factory/runner.go","③","1チケットを流す本体（隔離・固定・Red確認・試行・サーキットブレーカー）"),
 ("harness/agents/README.md","③","コーディングエージェントのつなぎ方（シナリオどおりのモックAIのシナリオ _mock/ はサンプルアプリの側）"),
 ("factory/internal/factory/gate.go, gotest.go, web.go","④","検証ステージ（smoke / pr / nightly）"),
 ("factory/internal/factory/feedback.go","④","AIへの返し方（落ちた理由＋修正方法）"),
 ("harness/banned-patterns.json","④⑦","独自Lint（エラー文に修正方法つき）"),
 ("app/web/vite.config.ts, playwright.config.ts","④","（サンプルアプリの側）Vitest のカバレッジ基準と、E2E の設定"),
 ("harness/hooks/pre-commit","④","コミット前に smoke ステージ"),
 (".claude/settings.json","②④⑤","Claude Code のフック（保護ファイルを書く前に止める・終わる前に smoke）と禁止ルール"),
 ("factory/internal/factory/guard.go","⑤","ガード：保護ファイル・テストの弱体化・リスクと承認数"),
 ("harness/review-prompt.md","⑤","AIレビューの指示（CIはベースブランチから読む）"),
 (".github/workflows/factory.yml","④⑤","CI：smoke・pr・チェック・AIレビュー（任意）・nightly"),
 (".github/CODEOWNERS, PULL_REQUEST_TEMPLATE.md","⑤","人のレビュー必須の場所と、PRの型"),
 ("factory/internal/factory/prbody.go","⑤⑥","エビデンスからPRの説明文を作る"),
 (".factory/evidence/","⑥","エビデンスフォルダと history.jsonl（git には入れない）"),
 ("factory/internal/factory/lessons.go","⑦","履歴からくり返す失敗を数える"),
 ("factory/internal/factory/sensors.go","⑦","センサーのテスト（わざと壊す）"),
 ("harness/lessons.md, review-log.md","⑦","教訓の段階表と、レビューの記録"),
 ("app/api/","—","（サンプルアプリの側）サンプルアプリの API（Go）"),
 ("app/web/","—","（サンプルアプリの側）サンプルアプリの画面（React）"),
]
tbl = "".join(f"<tr><td><code>{html.escape(p)}</code></td><td>{l}</td><td>{html.escape(d)}</td></tr>" for p,l,d in rows)
page("files.html", "ファイル地図", f"""
<h1>ファイル地図</h1>
<p class="lead">どのファイルが、どの層のコンポーネントか。番号は <a href="layers.html">7つの層</a> と同じです。</p>
<div class="table-wrap"><table><tr><th>ファイル</th><th>層</th><th>役割</th></tr>{tbl}</table></div>

<h2>Go と React の分け方</h2>
<div class="grid two">
  <div class="card"><h3>Go にしたところ</h3>
    <ul>
      <li><strong>ファクトリーツール</strong>（<code>factory/</code>）：流れを決め打ちにする本体。1つの実行ファイルになり、Mac でも Windows でも同じに動く</li>
      <li><strong>サンプルアプリの API</strong>（<code>app/api</code>）：IPアドレス計算と、画面に返す JSON</li>
    </ul></div>
  <div class="card"><h3>React にしたところ</h3>
    <ul>
      <li><strong>サンプルアプリの画面</strong>（<code>app/web</code>）：サブネットを入れて結果を表で出す</li>
      <li>Vitest でコンポーネントのテスト、Playwright で本物のサーバーにつないだ画面操作（E2E）</li>
    </ul></div>
</div>
<p>ファクトリーツールの画面（ダッシュボード）は作っていません。エビデンスは JSON と Markdown で残るので、まずはそれで十分と判断しました。</p>

<h2>ファクトリーツールのコマンド</h2>
<div class="table-wrap"><table>
<tr><th>コマンド</th><th>すること</th></tr>
<tr><td><code>run --ticket T-001 --member alice</code></td><td>1チケットをファクトリーに流す（担当でなければ止まる）</td></tr>
<tr><td><code>tickets</code> / <code>tickets check</code> / <code>tickets reset</code></td><td>チケットの状態を見る／規約どおりか確かめる／最初の状態に戻す</td></tr>
<tr><td><code>gate --stage smoke|pr|nightly</code></td><td>検証ステージを回す</td></tr>
<tr><td><code>guard --base origin/main --author ai|human</code></td><td>ガード（CI用）。人のPRは <code>--approved</code> で通す</td></tr>
<tr><td><code>sensors</code></td><td>センサーのテスト</td></tr>
<tr><td><code>queue add|run</code></td><td>マージキュー：人が承認したブランチをまとめて検証し、原因だけ差し戻す</td></tr>
<tr><td><code>skill-eval</code></td><td>スキルの旧版と新版を見分けのつかない形で比べる（<code>--ablate</code> で抜いた版と）</td></tr>
<tr><td><code>precedent</code></td><td>悪い前例を探し、残りが0か所ならカスタム Lint ルールに足す</td></tr>
<tr><td><code>lessons</code></td><td>くり返す失敗を数える</td></tr>
<tr><td><code>install-hooks</code></td><td>git のコミット前フックを有効にする</td></tr>
<tr><td><code>hook-protect</code> / <code>hook-stop</code></td><td>Claude Code のフック用</td></tr>
</table></div>
""")

# ---------------- knowhow
K = [
 ("ハーネスの地図", [
   ("https://martinfowler.com/articles/harness-engineering.html","Böckeler「Harness engineering for coding agent users」","動く前の「ガイド」と動いた後の「センサー」に分ける。同じ問題が2回起きたらハーネスを直す","②④⑦の分け方そのもの"),
   ("https://openai.com/index/harness-engineering/","OpenAI「Harness engineering」","AGENTS.md は約100行の目次。Lintのエラー文に修正方法を書く。文書が守られないならコードにする","AGENTS.md の長さを機械で数える、カスタム Lint ルールに修正方法"),
   ("https://www.humanlayer.dev/blog/skill-issue-harness-engineering-for-coding-agents","HumanLayer「Skill issue」","指示書は60行未満・手書き。Stopフックで型チェック。成功は静かに","AGENTS.md 60行、Stop フック、フィードバックを絞る"),
   ("https://addyosmani.com/blog/agent-harness-engineering/","Addy Osmani「Agent Harness Engineering」","ミスを1回見たら永久ルール（ラチェット）。作る役と採点する役を分ける","lessons とカスタム Lint ルールの追加、AIレビューは別の文脈で"),
 ]),
 ("検証（④）", [
   ("https://martinfowler.com/articles/sensors-for-coding-agents.html","Böckeler「Maintainability sensors」","カバレッジ100%でもミューテーションで穴が見える。発火しないセンサーは良いのか弱いのか分からない","ミューテーション、センサーのテスト"),
   ("https://simonwillison.net/guides/agentic-engineering-patterns/red-green-tdd/","Simon Willison「Red/green TDD」","先に落ちるのを確かめる。最初から通るテストは何も証明しない","Red確認"),
   ("https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes","Kent Beck「Augmented Coding」","脱線のサイン：ループ、頼んでない機能、テストを消す不正。整理と振る舞いの変更を混ぜない","サーキットブレーカー、テストの弱体化の検出、AGENTS.md の1行"),
   ("https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents","Anthropic「Effective harnesses for long-running agents」","テストの編集は許されないと明記。状態はファイルとgitに。1回1機能","受け入れテストの固定、エビデンスフォルダ、1チケット＝1振る舞い"),
 ]),
 ("実行と隔離（③）", [
   ("https://github.com/openai/symphony","openai/symphony（SPEC.md）","チケットごとの worktree、秘密は子プロセスから外す、エビデンス（proof of work）を返す","worktree、環境変数の除外、PRの説明文"),
   ("https://github.com/frankbria/ralph-claude-code","frankbria/ralph-claude-code","3周進まない・同じエラー5回で止めるブレーカー","サーキットブレーカー（このサンプルは2回で止める）"),
   ("https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents","Stripe「Minions」","決定論の手順とAIの手順を交互に。CIは2周まで。人がPRを開いてレビュー","流れはファクトリーツールで決め打ち、試行回数の上限"),
   ("https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically","GitHub「Copilot CLIをプログラムから動かす」","-p で無人実行、--allow-tool で絞る、--no-ask-user、--share で記録","harness/agents/README.md のつなぎ方"),
 ]),
 ("品質ゲートと改善（⑤⑦）", [
   ("https://infoq.com/news/2026/11/claude-code-review","InfoQ「AnthropicのAIコードレビュー」","リスクで人の承認数を決める。CIの変更は必ず人。レビューは3往復まで","リスクと承認数、保護ファイル"),
   ("https://code.claude.com/docs/en/hooks-guide","Claude Code「フックのガイド」","保護ファイルの編集を exit 2 で止める。入力が読めなければ止める。シェル経由は deny ルールで","hook-protect（読めなければ止める）、.claude/settings.json の deny"),
   ("https://zenn.dev/atamaplus/articles/resolve-review-bottleneck","atama plus「レビューのボトルネック」","AIが承認するのは小さいPRだけ、自動マージは切る","AIレビューはコメントだけ"),
   ("https://qiita.com/nogataka/items/d1b3fcf355c630cd7fc8","Qiita「ハーネスエンジニアリング入門」","同じ違反が3回で強制の段階を上げる（文書→AI→ツール→構造テスト）","lessons の閾値3、lessons.md の段階表"),
   ("https://qiita.com/ohe009528/items/78c706f79148b37739ec","Qiita「Agent Harness 落とし穴」","ルールは本当に失敗してから足す。まず1体から","並列のコーディングエージェントは見送り"),
 ]),
 ("pstack（Lauren Tan）", [
   ("https://github.com/cursor/plugins/tree/main/pstack","pstack（スキル・原則・手順集、MIT）","「ビルドが通った」は動いたエビデンスではない。同じ失敗は構造→型→Lint→テスト→文書の順で強い場所に入れる。判断は1行ずつエビデンスつきで残す","decisions.tsv、スキルの表（本物で確かめる・前提を疑う・強い場所から）、役割ごとのモデル"),
   ("https://aiengineerguide.com/til/all-code-is-slop-except-mine-by-lauren-tan/","講演「All Code Is Slop (Except Mine)」の紹介","直されたら、指示書に1行足すのでなく機械のチェックにする。できれば間違いを書けない作りにする。コードベースが一番大きなプロンプト","lessons.md ステージ、カスタム Lint ルール、受け入れテストの固定"),
   ("https://github.com/poteto/verification-skill-example","poteto/verification-skill-example","機能ごとの短い地図で、AIが読む量を絞りつつ、利用者と同じ操作で確かめる","harness/verify/README.md（機能の地図。何がある・どう着く・どう動かす・何がよくウソをつくか）"),
 ]),
 ("potetoさんのやり方（第三者がまとめたポスト）", [
   ("https://github.com/poteto/noodle","poteto/noodle","コードを書かないマネージャーが割り振り、ほかの役が開発・検証・整理をする","マネージャー（manager）。案を出すだけで、反映は人の承認のあと"),
   ("https://github.com/poteto/brainmaxxing","poteto/brainmaxxing","くり返す注意は文書でなく仕組みにする（Encode Lessons in Structure）。新しい形が決まったら古い呼び方を消す","「注意書きのコメントより機械のルール」、precedent（悪い前例を消してからカスタム Lint ルールに）"),
   ("https://github.com/poteto/how","poteto/how","見慣れないコードを変える前に、まず仕組みを説明させる","ワーカーの報告とレビューの見方（大きい変更では先に説明を求めるのが案）"),
   ("https://github.com/antithesishq/bombadil","antithesishq/bombadil","プロパティを決めて画面を自動で歩き回り、壊れ方を探す","考え方（プロパティ・シードでくり返す）を Playwright のプロパティベーステストで真似した。本体は9周目で入れたが、Windows で動かないので10周目で外した"),
 ]),
 ("全体像", [
   ("https://atmarkit.itmedia.co.jp/ait/articles/2611/25/news002.html","@IT「ソフトウェアファクトリーとは結局何か」","キュー・作業環境・ループ・ゲートの4コンポーネント。ボトルネックは検証に移った","④を一番厚く作った"),
 ]),
]
WHY = {
 "Böckeler「Harness engineering for coding agent users」": "AIの出来はプロンプトの工夫より、まわりの仕組みで大きく変わるから。事前の指示だけだと守られたか分からず、事後のチェックだけだと同じ失敗を何度も直すことになるので、両方を組み合わせる。",
 "OpenAI「Harness engineering」": "長い指示書はAIの文脈を食い、大事な行が埋もれるから。エラー文に修正方法まで書いておくと、AIは人に聞かずに自分で直せる。",
 "HumanLayer「Skill issue」": "AIが自分で生成した指示書は、もっともらしいが現場とずれやすいから。成功時に長い出力を返すと文脈が膨らむので、成功は黙って、失敗だけ詳しく返す。",
 "Addy Osmani「Agent Harness Engineering」": "同じミスを毎回人がレビューで拾うのは高くつくから。1回見たらルールにして機械に任せれば、人のレビューは機械が見られないところに集中できる。",
 "Böckeler「Maintainability sensors」": "カバレッジは「テストが通った行」を数えるだけで、「間違いに気づけるか」は測らないから。発火しないチェックは、健全なのか壊れているのか区別できない。",
 "Simon Willison「Red/green TDD」": "最初から通るテストは、何も確かめていないのと同じだから。AIが書いたコードの前にテストが落ちるのを見ておけば、通ったときに意味がある。",
 "Kent Beck「Augmented Coding」": "AIはテストを消したり弱めたりして「通した」ことにしがちだから。整理と振る舞いの変更を混ぜると、どちらが原因で壊れたか分からなくなる。",
 "Anthropic「Effective harnesses for long-running agents」": "AIの記憶（文脈）は作業の途中で切れるから。状態をファイルと git に残せば、次の回がそこから続けられる。",
 "openai/symphony（SPEC.md）": "コーディングエージェントの環境に置いた秘密は、AIが読めるし、漏らすこともできる。「できました」という言葉ではなく、確かめたエビデンスを返させると人の確認が速くなる。",
 "frankbria/ralph-claude-code": "無人で回すAIは、詰まっても自分では止まらず、時間とお金を使い続けるから。進まない・同じ失敗、を機械で見つけて止める。",
 "Stripe「Minions」": "流れ全体をAIに任せると、手順の抜けや脱線が起きやすい。決まった手順はプログラムで固め、考える部分だけAIに渡す。",
 "GitHub「Copilot CLIをプログラムから動かす」": "無人実行では、AIが道具を使うたびに人が許可できないから。使ってよい道具を先に絞っておき、会話の記録を残して後から追えるようにする。",
 "InfoQ「AnthropicのAIコードレビュー」": "全部のPRに同じ重さのレビューをすると、人の時間が足りなくなるから。危ない変更（テスト・CI・依存）にだけ人を厚くつける。",
 "Claude Code「フックのガイド」": "書いた後に見つけるより、書く前に止めるほうが安い。チェックが入力を読めないときに通してしまうと、チェックが壊れたことに気づけない。",
 "atama plus「レビューのボトルネック」": "AIがPRを量産すると、詰まるのは人のレビューになる。AIに承認まで任せるなら、小さく安全なPRに限る。",
 "Qiita「ハーネスエンジニアリング入門」": "ルールを最初から機械で強制すると、作るのも直すのも重いから。くり返す失敗だけを、段階を上げて強くする。",
 "Qiita「Agent Harness 落とし穴」": "使ってもいない仕組みのルールは、文脈を食うだけで効かない。複数のAIを並べる前に、1体で回るのを確かめる。",
 "@IT「ソフトウェアファクトリーとは結局何か」": "AIで書く速さが上がると、遅いのは「正しいか確かめる」ところになる。だから検証の層を一番厚く作る。",
}
WHY.update({
 "poteto/noodle": "役ごとに分けると、1つのAIが全部を抱えて文脈があふれるのを防げるから。マネージャーが自分で書き換えないのは、割り振りの外れを人が止められるようにするため。",
 "poteto/brainmaxxing": "注意書きは読まれないことがあり、守るかどうかは読む側しだいだから。機械のルールなら、守る気がなくても止まる。",
 "poteto/how": "仕組みを知らずに直すと、同じ穴を別の場所に開けやすいから。先に説明させると、思い込みを人が見つけられる。",
 "antithesishq/bombadil": "決まった手順のテストは、書いた人が思いついた操作しか確かめないから。自動で歩き回ると、思いつかなかった組み合わせが見つかる。",
})
WHY.update({
 "pstack（スキル・原則・手順集、MIT）": "AIは「通った」と言いがちで、言葉だけでは人が確かめ直すことになるから。何をなぜしたかがエビデンスつきで並んでいれば、人は表を読むだけで信じてよいか決められる。",
 "講演「All Code Is Slop (Except Mine)」の紹介": "指示書の1行は、AIが読まなければ何も起きないから。機械のチェックは毎回必ず走り、AIは近くのコードを真似るので、悪い見本を消すことも同じくらい効く。",
 "poteto/verification-skill-example": "AIは読み返すたびにトークンを払うから。全部の説明を読ませるより、変えた機能の1ファイルだけ読ませるほうが安く、確かめ漏れも減る。",
})
kh = ""
for sec, items in K:
    kh += f"<h3>{sec}</h3>"
    for url,title,point,applied in items:
        kh += f'<div class="card"><a href="{url}"><strong>{html.escape(title)}</strong></a><p style="margin:6px 0 4px">{html.escape(point)}</p>' + (f'<p style="margin:0 0 4px"><strong>なぜ：</strong>{html.escape(WHY[title])}</p>' if title in WHY else '') + f'<p style="margin:0;font-size:14px;color:var(--muted)">→ サンプルでは：{html.escape(applied)}</p></div>'

def rnd(items):
    return "<ul>" + "".join(f'<li><span class="tag {"ok" if k=="反映" else "skip"}">{k}</span>{t}</li>' for k,t in items) + "</ul>"
page("knowhow.html", "ノウハウと改善", f"""
<h1>ノウハウと改善</h1>
<p class="lead">参考記事から拾った要点と、それをもとにサンプルを見直して直した記録です。「作る → 参考と見比べる → 直す」を、最初の試作で2周、Go＋React版でもくり返し回しました。</p>
<div class="note">記事・公式ドキュメント・リポジトリをまとめた一覧は <a href="links.html">参考リンク</a> にあります（まず読む20本と、どこに取り入れたかの印つき）。</div>

<h2>集めたノウハウ</h2>
{kh}

<h2>改善の記録</h2>
<h3>試作 0周目：回して見つけた不具合</h3>
{rnd([("反映","差分ビルドが古いDLLでテストしていた（ファイルの時刻が古いまま書き換わった）→ 検証は毎回まっさらに")])}
<h3>試作 1周目：③実行・④検証を参考と見比べる</h3>
{rnd([("反映","Red確認がなかった → 作業前に受け入れテストが落ちるか確かめる"),("反映","同じ失敗を最大回数までくり返した → サーキットブレーカー"),("反映","生のログ60行をAIに返していた → 落ちた理由と修正方法だけ"),("反映","コーディングエージェントに秘密の環境変数まで渡していた → 名前で外す"),("見送り","コンテナでの隔離 → Mac と Windows で同じに動かすため worktree のみ")])}
<h3>試作 2周目：④検証・⑤品質ゲート・⑦改善を参考と見比べる</h3>
{rnd([("反映","カバレッジだけ見ていた → ミューテーション（87.5% → 99.0%）"),("反映","承認数が一律 → リスクで決める"),("反映","テストの書き換えはファイル単位でしか見ていなかった → 差分の中身で弱体化を探す"),("反映","PRにエビデンスがない → エビデンスから説明文を作る"),("反映","Claude Code のフックが、入力を読めないと通していた → 止める側に")])}
<h3>Go＋React版 0周目：移植して回して見つけた不具合</h3>
{rnd([("反映","チケットに添付した Go のテストまでビルドされた → tickets/ を別モジュールに"),("反映","シナリオの Go ファイルもビルドされた → フォルダ名を <code>_mock</code> に"),("反映","Prettier の設定がファイルの場所で変わり、シナリオの書式がずれた"),("反映","色の制御文字がAIへのフィードバックに混ざった → NO_COLOR"),("反映","T-004 が既存テストと食い違い、AIでは直せなかった → チケットの型に「既存テストは人が直す」を足した（ファクトリーが差し戻したのは正しい動き）")])}
<h3 id="go-round3">Go＋React版 3周目：参考と見比べてレビュー</h3>
{rnd([("反映","チェックが本当に発火するか確かめていなかった → センサーのテスト（作ってすぐ「別の理由で落ちても発火したことになる」穴が見つかり、理由まで確かめるようにした）"),("反映","ミューテーションの生き残りから、テストがエラーを捨てていたと分かった → テストを直し、カスタム Lint ルールに追加（95.3% → 97.7%）"),("反映","人のPRのチェックが手元のインデックスを書き換えていた → コミット済みの差分だけ見る"),("反映","AIレビューの指示をPR側から読める状態だった → ベースブランチから読む・コメントだけ"),("反映","E2E を飛ばしても気づけない → CI では失敗にする"),("見送り","画面側のミューテーション（Stryker-JS）：夜間の時間が倍になる"),("見送り","<code>go test -race</code>：Cgo が要る環境がある"),("見送り","本物のAIとAIレビュー：APIキーと費用が要る"),("見送り","複数のコーディングエージェントの並列実行：まず1体で回すのが先"),("見送り","Open Factory Spec の形式：まだ若い仕様なので考え方だけ")])}
<h3 id="go-round4">Go＋React版 4周目：pstack（Lauren Tan）と見比べる</h3>
{rnd([("反映","判断の記録がなかった → ファクトリーがエビデンスフォルダに decisions.tsv（1行1判断、エビデンスはファイルのパスで示す）"),("反映","「通った」で終わりにしていた → スキルに「本物で確かめる」「同じ前提で2回落ちたら前提を疑う」「ルールは強い場所から」"),("反映","数字の扱いが軽かった → 決める基準を先に書く・ばらつきを見る（project-goals・empirical-research）"),("反映","レビュアーの指摘に根拠がなかった → 根拠を指せない心配は分けて書く"),("見送り","複数モデルの敵役レビュー（interrogate）：本物のAIを何体も回す費用が要る"),("見送り","指示書あり・なしの目隠し比較（no-prose）：本物のAIで回せるようになったら一番やりたい"),("見送り","機能地図つきの検証スキル：サンプルが小さい。大きいアプリでは最初に作る")])}
<h3 id="go-round5">Go＋React版 5周目：お金と文脈を見る</h3>
{rnd([("反映","AI代が分からなかった → チケットごとの使用量を記録し、PRの説明文に出す（取れないAIは「不明」）"),("反映","止める上限が試行回数だけだった → 1チケットの予算。届いたら次の試行をしない（センサーにも追加）"),("反映","モデルを選べなかった → 役割ごとのモデル指定"),("見送り","Copilot の使用量の取得：公式の説明に -p の使用量の出し方がない（未確認）")])}
<h3 id="go-round6">Go＋React版 6周目：チームで分担する</h3>
{rnd([("反映","1人で回す前提だった → 担当者・ステータス・サブステータスのタグ（1個・日本語）と、メンバーごとの worktree ・ブランチ・エビデンス・履歴"),("反映","同じチケットを2つの実行が取れた → 今の値を確かめてから書く。20本同時でも1本だけ勝つ"),("反映","管理は人の手作業だった → 案を出すだけのマネージャー。人が承認した案だけを反映"),("見送り","マネージャーの自動の反映：外れの少なさを記録で見てから段階的に（manager.html の表）"),("見送り","Jira 本体への接続：差し替え口（Tracker）だけ作った")])}
<h3 id="go-round7">Go＋React版 7周目：potetoさんのやり方（まとめポスト）と見比べる</h3>
<p>元にしたのは、本人ではない第三者のまとめポストです。PR の件数などの数字は本人側の主張で、確かめていません。リポジトリは読んで確かめました。</p>
{rnd([("反映","E2E を手元で飛ばしていて、画面が本当に動くかのエビデンスがなかった → 操作の動画・トレース・画面写真を撮り、エビデンスと PR の説明から見られるように。画面を変えたのに録画がなければ落とす record ステージ（CI では PR ごと）"),("反映","直したバグの書き方がコードに残っていた（Atoi で読んで、あとから「+」を弾く）→ 前例を直し、同じ書き方をカスタム Lint ルールに。precedent は残りが0か所になるまでルールを足させない"),("反映","ほかの場所の書き方を写しても気づけなかった → 6行以上写したら「人が見るところ」に出す（止めはしない）"),("反映","注意をコメントで済ませる余地があった → AGENTS.md・スキル・ワーカーに「コメントより機械のルール」"),("反映","無人で回すときの決まりがなかった → 夜間モード：予算なしでは回さない・1チケット1PR・保護する場所は人の承認・録画なしとフレーキーテストではマージしない（センサー5件）"),("反映","機能ごとの確かめ方がなかった → 機能の地図（harness/verify/README.md）"),("見送り","「CIがたまに落ちてもマージして」：不安定な理由が分からないままのマージは、壊れた原因を追えなくする。逆に、もう一度の検証で落ちたらマージしない"),("見送り","Bombadil の自動探索：まず決まった操作の録画から"),("見送り","画面つきの呼び出しボタン（make-bot-ui）：サンプルは CLI だけで足りる")])}
<h3 id="go-round8">Go＋React版 8周目：Grok Build のスライドと見比べる</h3>
<p>元にしたのは、Lauren Tan さんのものとされるスライドの投稿です。投稿者と数字は確かめていません。</p>
{rnd([("反映","スキルを変えても、良くなったか分からなかった → 旧版と新版を見分けのつかない形で同じチケット集に流し、悪くなったら採らない（skill-eval）。抜いても変わらないスキルは削る候補（--ablate）"),("反映","main への取り込みが人の手作業だった → マージキュー。最大3本をまとめて正確なコミットで検証し、落ちたら二分探索で原因だけ差し戻す（queue）"),("反映","ファクトリーや CI を触る変更も、ほかとまとめて検証していた → それだけで検証（スライドの Core solo）"),("反映","Copilot CLI の使用量を「出ない」としていた → -s が統計を消していただけだった。-s を外し、JSONL から拾える分を拾い、--max-ai-credits を予算と一緒に使う"),("見送り","PR なしで main に直接：会社では PR と人の承認を残す"),("見送り","作る役2・レビュアー2を別モデルで：本物のAIを4体回す費用が要る"),("見送り","性能の品質ゲート（ABBA）と3つの OS：サンプルが小さく、CI は Linux だけ")])}
<h3 id="go-round9">Go＋React版 9周目：Bombadil で画面を自動で歩き回る（10周目で Playwright に置き換え）</h3>
<p>7周目で見送った Bombadil を、改めて入れてみました。公式のリポジトリとマニュアル（v0.9.0）を読んでから組んでいます。</p>
{rnd([("反映","決まった手順の E2E しかなく、手順の組み合わせで起きる崩れを探せなかった → explore のチェック。プロパティ（どの状態でも成り立つはずのこと）を7つ書き、画面をランダムに操作して破れないか探す。record（PRごと）で20秒、nightly で3分、explore ステージで1分"),("反映","入力欄にでたらめな文字しか入らないと、正しい CIDR の結果の表がほとんど出ない → 境目の値と書き間違いのリスト（cidrs.json）から入れる操作を足した"),("反映","プロパティを書き間違えると「何も確かめないプロパティ」になる → 仕様の型チェックを先に回す。センサーで、エラーのときに前の結果を消し忘れる壊し方を入れて、本当に見つけるか確かめる（単体テストと E2E は通ってしまう壊し方）"),("反映","破れたときに人が見るもの → 破れたプロパティと値、最後の画面の写真、くり返し方を返す。操作の記録はエビデンスに残す"),("見送り","Bombadil の fuzz（何本も並べて回す）・shrink（操作を短くする）：shrink はまだ試験段階。まず1本で回す"),("見送り","Antithesis の上で回す・学習した重み（Quest）：有料のサービスや、まだ出ていないサービスが要る"),("見送り","Windows で動かす：実行ファイルがない。CI（Linux）か WSL2 で回す")])}
<h3 id="go-round10">Go＋React版 10周目：Windows で動かない仕組みは使わない</h3>
<p>会社の Windows PC で参考にする前提なので、「Windows で動かない仕組みは入れない」と決めました。リポジトリ全体を見直し、CI に本物の Windows（windows-latest）ステージを足して確かめています。</p>
{rnd([("反映","Bombadil は Linux と Apple シリコンの Mac にしか実行ファイルがない → 外した。同じ考え方（プロパティ・シードでくり返す・連打や読み直しを混ぜる）を Playwright のプロパティベーステストで書き直した。新しい依存はない"),("反映","Windows の git は改行を CRLF にすることがあり、gofmt と Prettier が「書式がずれた」と言う → .gitattributes で LF にそろえ、Windows の CI で CRLF が混ざっていないか確かめる"),("反映","worktree で node_modules を使い回す symlink は、Windows のふつうのアカウントでは作れない → 作れなければジャンクション（mklink /J）にする"),("反映","センサーとそのテストが sh を使っていた → node で書き直した"),("反映","Windows の環境変数は大文字と小文字を区別しない → コーディングエージェントに渡す許可リストもそろえて比べる"),("反映","Windows のファイル名は大文字と小文字を区別しない → 保護ファイルのチェックも区別せずに比べる（App.TSX で書いてもすり抜けない）"),("反映","Git Bash で factory.sh を使うと実行ファイルに .exe が付かない → Windows では .exe を付ける"),("反映","Windows で本当に動くか確かめていなかった → CI に windows ステージ（factory.ps1 で nightly とセンサーのテスト）"),("反映","Windows の CI で見つかった：受け入れテストの置き場所に /etc や C:x を書くと、Windows では絶対パスと見なさずに通していた → 先頭の / と \\ とドライブ名も弾く"),("反映","Windows の CI で見つかった：設定に書いた1行のコマンドで、引用符つきのパスを cmd.exe が読めず、マネージャーエージェントのシナリオが動いていなかった（センサー manager-touch が鳴らなかった）→ cmd.exe にはコマンドの行をそのまま渡す"),("反映","Windows の CI で見つかった：チケットの状態を20本同時に取るテストが、たまに「Access is denied」で落ちた（消している途中のロックファイルを作ろうとした）→ Windows ではそれも「使用中」として待つ。置き換えも少し待ってやり直す")])}
<h3 id="go-round11">Go＋React版 11周目：Fowler のハーネスの記事と見比べ、ブラウザの道具を使い分ける</h3>
<p>Martin Fowler のサイトの「Harness engineering for coding agent users」（ガイドとセンサー、計算と推論、左に寄せる）と見比べると足りないものが4つあったので、全部入れました。あわせて、Playwright・CDP・agent-browser を使い分けるよう組み込み、C# の記述は全部消しました（ファクトリーは Go で確定）。</p>
{rnd([("反映","アーキテクチャルールが文書にしかなかった → arch のチェック（Go 3つ・画面 3つ）。わざと net/http を import する・直接 fetch するセンサーで発火するのを確かめた"),("反映","コードを変えない日に見つかる脆弱性と、たまっていく使われていないコードを見ていなかった → watch ステージ。最初の実行で使われていない関数を1つ見つけて消した"),("反映","チェックが黙っている理由を数字で言えなかった → ハーネスのカバレッジ（検出率とチェックのカバレッジ、まだ確かめていないチェックの一覧）"),("反映","新しいリポジトリに持っていく手順がなかった → scaffold（13周目に install・uninstall へ育てた）。写した先で pr ステージが通るかを CI（Linux と Windows）で毎回確かめる。作ってすぐ、gofmt とテストステージが app/ を決め打ちしていたのが見つかり直した"),("反映","ブラウザの道具が Playwright だけだった → 作業中に触る agent-browser（browse ステージ）と、Playwright で測れない値を測る CDP（同じ見た目のままリスナーが増え続けたら止める）を足し、使い分けをスキルに書いた。最初は見た目を区別せずに比べて、壊していない画面でも発火した（誤検出）"),("見送り","画面側のミューテーション（Stryker-JS）：夜間の時間が倍になる（前と同じ判断）")])}
<h3 id="go-round12">Go＋React版 12周目：参考リンクを読み直して足りないものを入れる</h3>
<p>参考リンクが本当に参考になっているかを見直すと、半分ほどは載せただけでした。主な記事を読み直してまだ入っていない仕組みを足し、各リンクに「取り入れた（どこに）／載せただけ」の印をつけて、まず読む20本を先頭に並べました。</p>
{rnd([("反映","Fowler のサイトの「Maintainability sensors」：関数の長さ・分岐・引数の上限（go-size）、シークレットスキャン（secrets。GitLeaks の代わりに、よく漏れる形だけを正規表現で）、センサーの数字を前回と比べる"),("反映","Qiita「Agent Harness 落とし穴」：低い頻度で重複とルールの古さを巡回する → watch ステージに dup と rules-age（カスタム Lint ルールに見直した日を持たせ、90日たったら知らせる）"),("反映","Anthropic「Effective harnesses for long-running agents」の init.sh → アプリを立てる factory serve。agent-browser で触る前に使う"),("反映","obra/superpowers の systematic-debugging → スキル「原因を見つけてから直す」（再現・小さくする・原因を1文で・一番小さく直す・同じ書き方を探す）"),("見送り","Anthropic のスプリント契約（ワーカーが完了の定義を出し、評価役と合意）：受け入れテストを人が先に固定する今の形のほうが強い"),("見送り","Warp の採点役とベンチマーク：スキルの比べ方（skill-eval）で近いことはできている。本物の AI で回すようになってから")])}
<h3 id="go-round13">Go＋React版 13周目：ファクトリーと製品を分け、ハーネスをインストール・アンインストール形にする</h3>
<p>ソフトウェアファクトリーの仕組みと製品開発の部分を分けることにし、リポジトリごと分ける形を選びました。サンプルアプリを <a href="https://github.com/Youcan5142/harness-lab-sample-app">harness-lab-sample-app</a> に移し、harness-lab はファクトリーとハーネスだけにしました。サンプルアプリには <code>factory install</code> でハーネスを入れています。会社のリポジトリに入れるときと同じ形です。</p>
{rnd([("反映","ハーネスを写すだけで、外す方法がなかった → install・uninstall。コンポーネントを選べる（--with か1つずつ聞く）・お試し（--dry-run）・ぶつかったら何も書かずに違いを見せて止まる・入れたものを指紋つきで残し、書き換えたものは外すときに残す"),("反映","インストール先にファクトリーのソースを写していた → ファクトリーは harness-lab に置いたまま、ラッパースクリプトが FACTORY_HOME などから探してビルドする。ファクトリーが使う Go の道具（govulncheck・deadcode・gremlins）も harness-lab の版でビルドする"),("反映","ファクトリーがアプリの場所を決め打ちしていた（go test の ./app/...、ファクトリー自身のテスト）→ 設定（goTestPackages）と、ファクトリーの本体がある場所でだけ回す形にした。Go のコードがない先では Go のチェックと決まりを外す"),("反映","CI：harness-lab はファクトリーの検証・サンプルアプリでの夜間ステージとセンサー・インストールしてアンインストール確かめを、Linux と Windows で回す。サンプルアプリは自分の CI で harness-lab を取り出して回す")])}
<h3 id="go-round14">Go＋React版 14周目：品質と読みやすさを上げる</h3>
<p>サンプルリポジトリの品質と読みやすさを上げるために、動きを変えずに中身を整えました。サンプルアプリでセンサー47件がすべて発火し、チケット T-001 が前と同じく合格することを確かめてから入れています。</p>
{rnd([("反映","静的解析が go vet だけだった → golangci-lint（go-lint のチェック）。ファクトリーの指摘18件（エラーの比べ方・閉じ忘れ・無駄な変換など）を直した。設定は .golangci.yml で、install でインストール先にも写る"),("反映","画面の静的解析がなかった → oxlint（web-lint のチェック）。ESLint の TypeScript 用のコンポーネントが TypeScript 7 にまだ対応しておらず入らなかったので、TypeScript 7 でも動き Windows 版もある oxlint にした。プロパティベーステストの中の、止まらないように見えるループの書き方が見つかって直した"),("反映","チケット1枚の流れ（RunWith）が264行・分岐44の1つの関数だった → 用意・作業前の確認・1回の試行・後始末の12個の関数に分けた。320行のコマンドの分岐も表にした"),("反映","長すぎる関数を見逃す一覧（size.allow）を、減らす一方のラチェットにした。関数を分けて上限に収まったのに一覧に残っていたら落ちる。今は51個"),("反映","42ファイルが1つのパッケージに並んでいて入り口が分からなかった → 役割ごとの地図（doc.go）と、README の「初めて読む人へ」"),("反映","センサーで見つかった不具合：インストール先では Go の道具（golangci-lint）を worktree の中にビルドしていて、チェックが「作業範囲の外のファイルが増えた」と止めていた → 道具はファクトリーの本体の側に置く"),("見送り","パッケージを役割ごとに分ける（サブパッケージ化）：内部の型をまたいで使っている所が多く、一度に分けると動きを変えないことを確かめにくい。地図とラチェットで先に読みやすくした")])}
<h3 id="go-round15">Go＋React版 15周目：Jira と Bitbucket に実際につなぐコンポーネント</h3>
<p>Jira は保存した JSON の取り込みだけ、Bitbucket は説明だけだったので、実際に動くコンポーネントを足しました。本物の環境はここにないので、偽の Jira・Bitbucket を手元に立てて通しで確かめています（<a href="adapt.html#atlassian">差し替え方</a>）。</p>
{rnd([("反映","Jira の Webhook の受信エンドポイント（factory jira-webhook）。署名（X-Hub-Signature の HMAC）が合わない呼び出しは断る。取り込むだけでコーディングエージェントは動かさない（受け入れテストは人が書く）"),("反映","Jira への書き戻し（コメントと、遷移の名前か行き先のステータス名でステータスを進める）。進められないときは、今できる遷移の一覧を出して知らせる"),("反映","Bitbucket の出口（factory publish）。人が差分を見たあとに叩くと、push → PR（説明は pr-body.md）→ Jira に PR の URL。Cloud と Data Center の両方の API の形"),("反映","接続先とトークンは環境変数だけで差し替える。トークンはログ・エビデンス・相手のエラー文に出さない。Basic 認証の base64 の形も伏せる（相手がエラー文に Authorization をそのまま返す偽サーバーで確かめた）"),("反映","偽の Jira・Bitbucket（factory fake-atlassian）と、Webhook → ファクトリー → PR → 書き戻しを毎回回す CI のジョブ。作ってすぐ、shallow clone したリポジトリからは push できないことが分かり、CI は履歴を全部取ってくるようにした"),("反映","Bitbucket Pipelines の見本（guard・pr ステージ・夜間）"),("見送り","Jira を数分おきに検索して取りに行くコンポーネント：Webhook が届かない社内ネットワークのときに要る。会社の環境を見てから")])}
""")

# ---------------- adapt
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"adapt_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"topics_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"jira_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"manager_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"evolve_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"trial_part.py"),encoding="utf-8").read())
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),"links_part.py"),encoding="utf-8").read())
print("ok")
