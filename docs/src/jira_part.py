# ---------------- Jiraでの運用案（exec'd from gen.py）
import json as _json2
# 設定はサンプルアプリ（harness-lab-sample-app）のもの。build.sh が SAMPLE_APP_DIR に場所を入れる
_cfg = _json2.load(open(os.path.join(os.environ.get("SAMPLE_APP_DIR") or os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."), "harness", "factory.json"), encoding="utf-8"))
_team = _cfg["team"]
_ss = _team["subStatus"]
e = html.escape
MEANING = {
 "人-仕様待ち": "人がチケットや受け入れテストを書いている",
 "AI-着手可": "AIが始めてよい（ファクトリーが取れるのはこれだけ）",
 "AI-作業中": "ファクトリーがAIに作業させている。ほかの実行は取れない",
 "AI-検証中": "ファクトリーが検証ステージを回している",
 "AI-停止": "サーキットブレーカー・予算・ガードで止まった。人が見る",
 "人-回答待ち": "AIが人に質問している",
 "AI-レビュー中": "AIのレビュアーが見ている",
 "人-レビュー待ち": "合格。人のレビューを待っている",
 "人-修正依頼": "人がレビューで直しを頼んだ",
}
def _tags_by_status():
    rows = ""
    for st in _ss["statuses"]:
        tags = _ss["byStatus"].get(st, [])
        rows += f'<tr><td>{e(st)}</td><td>{e("・".join(tags)) if tags else "付けない（0個）"}</td></tr>'
    return rows
def _tag_rows():
    return "".join(f'<tr><td><code>{e(t)}</code></td><td>{e(MEANING.get(t, ""))}</td><td>{e("・".join(_ss["transitions"].get(t, [])) or "（ファクトリーは変えない）")}</td></tr>' for t in _ss["tags"])
def _flow_rows():
    names = {"start": "始める", "verify": "検証を始める", "work": "次の試行に戻る", "passed": "合格", "stopped": "止まった", "notRed": "受け入れテストが最初から通った"}
    return "".join(f'<tr><td>{names.get(k, k)}</td><td>{e(v.get("status") or "変えない")}</td><td><code>{e(v.get("tag") or "変えない")}</code></td></tr>' for k, v in _ss["flow"].items())
_team_out = pre(F + "team.txt") if os.path.exists(F + "team.txt") else "<p>（docs/src/build.sh で出力が入る）</p>"

page("jira.html", "Jiraでの運用案", f"""
<h1>Jiraでの運用案（チームで分担する）</h1>
<p class="lead">チケットをメンバーで分担し、Jira の担当者・優先度・ステータス・タグ（ラベル）で、人とAIのどちらの番かを表します。ファクトリーは担当者とタグを見て、動かしてよいチケットだけを動かします。</p>

<h2>決めたこと・案のこと</h2>
<div class="grid two">
  <div class="card"><h3>決めたこと</h3><ul>
    <li>チケットはメンバーで分担する。Copilot のアカウントもメンバーごと</li>
    <li>チケットごとに、メンバーで worktree を分ける</li>
    <li>Jira の担当者・優先度・ステータス・タグを使う</li>
    <li>ステータスは {e("・".join(_ss["statuses"]))} の6つ</li>
    <li>サブステータスはタグで表し、<strong>同時に1個だけ</strong>。名前は日本語で「AI-○○／人-○○」の形</li>
  </ul></div>
  <div class="card"><h3>案（仮の値）</h3><ul>
    <li>タグの名前と意味、ステータスとの対応、遷移表</li>
    <li>ファクトリーがどの場面でどのタグに付け替えるか</li>
    <li>状態の置き場所（このサンプルはフォルダの JSON。Jira への書き戻しは差し替え口だけ）</li>
  </ul><p>全部 <code>harness/factory.json</code> の <code>team.subStatus</code> 1か所で決めています。名前が決まったら、そこを書き換えるだけです。英数字のタグでも動きます。</p></div>
</div>

<h2>サブステータスのタグ（仮）</h2>
<div class="table-wrap"><table>
<tr><th>タグ</th><th>意味（案）</th><th>次に進めるタグ</th></tr>
{_tag_rows()}
</table></div>
<h3>ステータスごとに付けてよいタグ（仮）</h3>
<div class="table-wrap"><table><tr><th>ステータス</th><th>タグ</th></tr>{_tags_by_status()}</table></div>
<h3>ファクトリーが付け替える値（仮）</h3>
<div class="table-wrap"><table><tr><th>場面</th><th>ステータス</th><th>タグ</th></tr>{_flow_rows()}</table></div>
<p>ファクトリーが始められるのは、ステータスが {e("・".join(_ss["runnable"]["status"]))} で、タグが {e("・".join(_ss["runnable"]["tags"]))} のときだけです。</p>

<h2>ファクトリーが止めること</h2>
<div class="table-wrap"><table>
<tr><th>ルール</th><th>止まり方</th><th>確かめ方</th></tr>
<tr><td>担当者が自分（<code>--member</code>）でないチケットは動かさない</td><td>終了コード 6</td><td>センサー team-owner</td></tr>
<tr><td>作業中のタグが付いたチケットは、ほかの実行が取れない</td><td>終了コード 6</td><td>センサー team-taken</td></tr>
<tr><td>同時に取ろうとしたら、片方だけが勝つ（比べてから書く）</td><td>負けたほうは終了コード 6</td><td>テスト：20本同時に取って1本だけ勝つ</td></tr>
<tr><td>サブステータスのタグはちょうど1個（ステータスによっては0個）</td><td>動かさない・検証で落とす</td><td>センサー team-labels・tickets</td></tr>
<tr><td>遷移表にない変化はしない</td><td>付け替えずに止める</td><td>テスト</td></tr>
<tr><td>規約そのものの崩れ（ファクトリーが付け替える値が一覧にない、など）</td><td>動かさない</td><td>テスト</td></tr>
</table></div>
<p>取ったチケットは、途中でエラーになっても「作業中」のまま残さず、「止まった」に付け替えて返します。</p>

<h2>メンバーごとに分けるもの</h2>
<div class="table-wrap"><table>
<tr><th>もの</th><th>場所</th></tr>
<tr><td>worktree</td><td><code>.factory/work/&lt;メンバー&gt;/&lt;チケット&gt;</code></td></tr>
<tr><td>ブランチ</td><td><code>ai/&lt;メンバー&gt;/&lt;チケット&gt;</code></td></tr>
<tr><td>エビデンス</td><td><code>.factory/evidence/&lt;メンバー&gt;/&lt;チケット&gt;/&lt;時刻&gt;/</code></td></tr>
<tr><td>履歴</td><td><code>history-&lt;メンバー&gt;.jsonl</code>（共有フォルダで同時に書いても混ざらない）</td></tr>
<tr><td>AIのアカウント</td><td>各自の手元で、各自の Copilot にログインして動かす。エビデンスと PR の説明文には種類だけ残し、トークンは残さない</td></tr>
</table></div>
<p><code>./factory.sh lessons</code> は、メンバーごとの実行数・合格数・費用も出します。チケットの割り振りの案を出すマネージャーは<a href="manager.html">別のページ</a>にあります。</p>

<h2>タグ運用の落とし穴と、機械での見つけ方</h2>
<div class="table-wrap"><table>
<tr><th>落とし穴</th><th>何が起きるか</th><th>ファクトリーの検証（tickets のチェック・tickets check）</th></tr>
<tr><td>表記ゆれ（ai-着手可・AI：着手可・ＡＩ－着手可）</td><td>検索やフィルターから漏れる</td><td>頭（AI-・人-）の書き間違いに見えるタグを見つける</td></tr>
<tr><td>付け忘れ・付けすぎ</td><td>誰の番か分からない</td><td>ちょうど1個か（完了・キャンセル・バックログは0個）</td></tr>
<tr><td>規約にないタグ（AI-寝てる）</td><td>意味が人によって変わる</td><td>tags にあるか</td></tr>
<tr><td>ステータスとの二重管理</td><td>「完了」なのに「AI-作業中」</td><td>ステータスごとに許すタグか</td></tr>
<tr><td>担当者なし</td><td>誰も動かさない、または誰でも動かす</td><td>タグが付いているのに担当者がいない</td></tr>
<tr><td>人が手で飛ばす（人-仕様待ち → 人-レビュー待ち）</td><td>確かめていない変更がレビューに来る</td><td>ファクトリーは遷移表にない付け替えをしない。手での変更は Jira の自動化で止めるのが案（未確認）</td></tr>
</table></div>
<p>リポジトリの中のチケット（<code>tickets/*/ticket.md</code>）は検証ステージ（pr）で、チケット管理の今の値は <code>./factory.sh tickets check</code> で確かめます。</p>

<h2>Jira につなぐときの差し替え口</h2>
<ul>
  <li><strong>取り込み：</strong> <code>./factory.sh import-ticket --json issue.json</code> は Jira の課題の JSON（<code>key</code> と <code>fields</code>）を読みます。担当者は <code>team.members</code> の <code>trackerIds</code>（表示名・メール・アカウントID）でメンバーに合わせ、受け入れテストの置き場所・言語・リスクは <code>team.jiraFields</code> のカスタム項目から読みます。説明文は Jira Cloud の形（ADF）でも文字にします</li>
  <li><strong>状態の読み書き：</strong> ファクトリーは <code>Tracker</code>（Get と Update の2つ）だけを使います。このサンプルはフォルダの JSON（<code>FileTracker</code>）。Jira 版はこの2つを Jira の API で作ります</li>
  <li><span class="tag skip">未確認</span> Jira のラベルに日本語を使えるか、取り合いを防ぐ「今の値を確かめてから書く」を Jira の API でどう作るか（更新の前後で読み直す、など）は確かめていません</li>
</ul>

<h2>実際の出力</h2>
{_team_out}
""")
