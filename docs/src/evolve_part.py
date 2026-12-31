# ---------------- 取り込みとスキルの進め方（exec'd from gen.py）
_q = _cfg["queue"]
_se_out = pre(F + "skill-eval.txt") if os.path.exists(F + "skill-eval.txt") else "<p>（docs/src/build.sh で出力が入る）</p>"
def _sensor_lines(keys):
    p = F + "sensors.txt"
    if not os.path.exists(p):
        return ""
    ls = [l for l in open(p, encoding="utf-8").read().splitlines() if any(k in l for k in keys)]
    return "<pre><code>" + e("\n".join(ls)) + "</code></pre>"
page("evolve.html", "取り込みとスキルの進め方", f"""
<h1>取り込みとスキルの進め方</h1>
<p class="lead">AIが速く作れるようになると、詰まるのは「main に安全に入れる」ところと「スキル（AIへのお願い）を良くしていく」ところです。どちらも、人の勘ではなく機械で確かめる形にしました。</p>
<div class="note">もとになったのは Grok Build のスライドです（Lauren Tan さんのものとされる投稿。投稿者と数字は未確認）。考え方だけ借りて、会社で使える形に直しています。</div>

<h2>スキルは短い判断だけ</h2>
<p>スキルに書くのは、迷ったときの判断（優先順・目標と測り方・小さく試す手順）だけ。決まりごとは、コード・型・テスト・カスタム Lint ルール・フックで守ります。スキルは読まれないことがあるからです。このリポジトリの3つのスキル（判断ルール・目標と測り方・小さく試す手順）は、スライドの「Design Principles / Project Goals / Empirical Research」と同じ並びです。</p>

<h2>スキルを変えたら、目隠しで比べる</h2>
<pre><code>./factory.sh skill-eval                          # 作業中の .claude/skills（新版）と HEAD（旧版）を比べる
./factory.sh skill-eval --tickets T-001,T-004    # 比べるチケット集を変える
./factory.sh skill-eval --ablate empirical-research   # そのスキルを抜いた版と比べる（削る候補を探す）</code></pre>
<ol>
  <li>旧版と新版に X・Y をくじで割り当て、同じチケット集を両方で流す（採点は X・Y のまま）</li>
  <li>合格数・ガードが見つけた不正・試行回数・費用を比べる。費用は1割までの差をばらつきとみなす</li>
  <li>採点が終わってから X・Y がどちらだったかを開けて決める。悪くなったら採らない（終了コード3）。差がなければ「効き目なし」。抜いても変わらないスキルは削る候補</li>
  <li>採点・対応・結果はエビデンスの <code>_skill-eval/&lt;時刻&gt;/</code> に残る（<code>scores-blinded.json</code>・<code>seal.json</code>・<code>result.json</code>）</li>
</ol>
<div class="note warn">モックエージェントはスキルを読まずにシナリオどおり動くので、ふつうは差が出ません。センサーでは「スキルにこの印があると不正をする」シナリオで悪化を再現し、採らないことを確かめています。本当の効き目は、本物のAIで回して確かめます。</div>
<h3>実際の出力（わざと悪くしたスキル）</h3>
{_se_out}

<h2>マージキュー：main に書くのはキューだけ</h2>
<pre><code>./factory.sh queue add --branch ai/alice/T-001 --approved-by bob --ticket T-001   # 人が承認したものだけ入る
./factory.sh queue run                                                           # まとめて検証して取り込む
./factory.sh queue                                                               # 中身を見る</code></pre>
<div class="table-wrap"><table>
<tr><th>決まり</th><th>中身</th></tr>
<tr><td>まとめる本数</td><td>最大 {_q["batch"]} 本。ファクトリー・設定・CI・依存を触るもの（{e("・".join(_q["solo"]))}）は1本だけで検証</td></tr>
<tr><td>検証</td><td>まとめを main の上に1列に積み、取り込むのと同じコミットで検証ステージ（{e(_q["stage"])}）を回す。マージコミットは作らない</td></tr>
<tr><td>落ちたら</td><td>半分ずつに分けて検証し直し、原因の1本だけ差し戻す。残りは取り込む（二分探索なので、検証の回数は本数の対数で増える）</td></tr>
<tr><td>ぶつかったら</td><td>積めなかった1本を差し戻し、残りで続ける</td></tr>
<tr><td>入れる前</td><td>人の承認（<code>--approved-by</code>、チームのメンバー）と、ファクトリーの「マージしてよい」（録画なし・不安定などは入れない）。AIは入れられない</td></tr>
<tr><td>取り込み先を手元で開いているとき</td><td>変更が残っていなければ早送り、残っていれば止める</td></tr>
</table></div>
<h3>センサーで確かめていること</h3>
{_sensor_lines(["skill-eval", "queue-bisect"])}

<h2>PR と人の承認は残す</h2>
<p>スライドでは「PR なしで main に直接」でした。機械の品質ゲートがそこまで固いチームの話で、会社ではそのまま真似しません。PR と人の承認を残し、承認されたものだけをキューが1列に取り込みます。キューが増やすのは、取り込むときの安全さと速さで、人の判断を減らすものではありません。</p>

<h2>GitHub のマージキューに載せるとき</h2>
<ol>
  <li>main のルール（ブランチ保護）で「マージキューを必須」にする。まとめる本数の上限は 3</li>
  <li>必須のチェックに、この CI の <code>smoke</code>・<code>pr</code>・<code>guard</code>・<code>record</code> を入れる</li>
  <li>CI は <code>merge_group</code> でも動くようにしてある（<code>.github/workflows/factory.yml</code>）。キューがまとめたコミットで <code>smoke</code> と <code>pr</code> を回す</li>
</ol>
<div class="note warn"><span class="tag skip">未確認</span> GitHub のマージキューが、落ちたまとめを半分ずつ分けて原因を探すところまでやるかは確かめていません。やらない場合は、このサンプルの <code>queue run</code> のようにファクトリー側で二分探索します。Bitbucket で同じことをするなら、ファクトリーの <code>queue</code> をそのまま CI から呼ぶ形が案です。</div>

<h2>採らなかったもの</h2>
<ul>
  <li><strong>PR なしで main に直接：</strong> 上のとおり、人の承認を残す</li>
  <li><strong>作る役2・レビュアー2を別々のモデルで：</strong> 本物のAIを4体回す費用が要る。役割の定義（ワーカー・レビュアー）は分けてある</li>
  <li><strong>性能の品質ゲート（ABBA で交互に測る）：</strong> このサンプルは小さく、測る価値のある遅さがない</li>
  <li><strong>macOS の CI：</strong> Linux と Windows では回しているが、macOS では回していない</li>
</ul>
""")
