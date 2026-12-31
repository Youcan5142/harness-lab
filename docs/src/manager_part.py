# ---------------- マネージャー（exec'd from gen.py）
_mgr = _cfg["manager"]
_mgr_out = pre(F + "manager.txt") if os.path.exists(F + "manager.txt") else "<p>（docs/src/build.sh で出力が入る）</p>"
page("manager.html", "マネージャー", f"""
<h1>マネージャー（マネージャーエージェント）：案を出すのはAI、決めるのは人</h1>
<p class="lead">チームの管理の7割をAIに任せたい、という希望をこう形にしました。マネージャーは<strong>案を出すだけ</strong>で、担当者・ステータス・タグ・チケットは書き換えません。人が承認した案だけを、ファクトリーが反映します。</p>

<h2>決めたこと・案のこと</h2>
<div class="grid two">
  <div class="card"><h3>決めたこと</h3><ul><li>管理もAIが7割くらいやる</li></ul></div>
  <div class="card"><h3>案</h3><ul>
    <li>マネージャーは提案ファイルに書くだけ。反映は人の承認のあと</li>
    <li>決まった手順で出せるものはファクトリーのコード、文章の下書きだけマネージャーエージェント</li>
    <li>任せる範囲は、外れの少なさを見ながら段階的に広げる（下の表）</li>
    <li>数字や名前の値は全部 <code>harness/factory.json</code> の <code>manager</code></li>
  </ul></div>
</div>

<h2>誰が何をするか（案）</h2>
<div class="table-wrap"><table>
<tr><th>仕事</th><th>出すのは</th><th>決めるのは</th></tr>
<tr><td>タグとステータスの崩れ・担当なしを見つける</td><td>ファクトリー（決まった手順）</td><td>修正方法が1つに決まるものは「付け直し」の案 → 人が承認</td></tr>
<tr><td>担当の割り振り</td><td>ファクトリー：手持ちの枚数・同じ場所を触ったチケット・過去の通過率から</td><td>人が承認</td></tr>
<tr><td>同じ場所を触りそうなチケットのぶつかり</td><td>ファクトリー：触る場所（<code>touches</code>）の重なり。優先度の高い方を先に</td><td>人（知らせだけ）</td></tr>
<tr><td>詰まり（{e("・".join(_mgr["stuckTags"]))}）</td><td>ファクトリー</td><td>担当の人（知らせだけ）</td></tr>
<tr><td>毎朝の日報（メンバーごとの進み・詰まり・AI代）</td><td>ファクトリーが集計、マネージャーエージェントがひとこと</td><td>—</td></tr>
<tr><td>親チケットの分け方（子チケットと完了条件の下書き）</td><td>マネージャーエージェント（<code>split: true</code> の印があるチケットだけ）</td><td>人が承認。受け入れテストは人が書いて固定</td></tr>
<tr><td>優先度・マージ・ファクトリーのルールの変更</td><td>—</td><td>人だけ（ファクトリーは優先度の変わる案を反映しない）</td></tr>
</table></div>

<h2>流れ</h2>
<pre><code>./factory.sh manager report                    # 案と日報 → .factory/manager/proposals-&lt;時刻&gt;.json と .md
./factory.sh manager decide --id P01 --by bob  # 人が承認（--reject で却下）。decisions.jsonl に残る
./factory.sh manager apply                     # 承認された案だけを反映。反映したことも decisions.jsonl に残る</code></pre>
<ul>
  <li><strong>承認できる人：</strong> チームのメンバー（<code>manager.approvers</code> を書けばその人だけ）。マネージャーエージェントは承認も反映もできない</li>
  <li><strong>反映してよい案の種類：</strong> {e("・".join(_mgr["applyKinds"]))}。ぶつかり・詰まり・崩れの知らせは、承認しても反映しない</li>
  <li><strong>古い案：</strong> 案を出したあとにチケットの状態が変わっていたら、反映せずに飛ばす（もう一度 report）</li>
</ul>

<h2>マネージャーエージェントに勝手をさせない仕組み</h2>
<div class="table-wrap"><table>
<tr><th>しくみ</th><th>どこで</th><th>確かめ方</th></tr>
<tr><td>マネージャーエージェントは使い捨ての worktree で動き、出力は1つの JSON だけ。ファクトリーが形を確かめてから案にする</td><td>ファクトリー</td><td>テスト</td></tr>
<tr><td>動く前後でチケット・設定・チケットの状態を比べ、変わっていたら元に戻して、案をどれも使わない</td><td>ファクトリー</td><td>センサー manager-touch</td></tr>
<tr><td>承認のない案は反映しない。承認した1件だけが反映される</td><td>ファクトリー</td><td>センサー manager-approve</td></tr>
<tr><td>マネージャーが書けるのは提案の置き場所だけ。コマンドは読むだけのもの（{e("・".join(_mgr["allowCommands"]))}）</td><td>フック（Claude Code・Copilot 共通）</td><td>センサー manager-hook</td></tr>
<tr><td>役割定義でも「案を出すだけ」と頼む</td><td><code>.claude/agents/manager.md</code>・<code>.github/agents/manager.agent.md</code></td><td>本文がずれたら検証で落ちる</td></tr>
</table></div>
<p>役割定義はお願いなので、守られないことがあります。守らせたいことは、ファクトリーが動く前後を比べる仕組みとフックで強制しています。フックが効くのは、ファクトリーがマネージャーエージェントを動かしたとき（<code>FACTORY_ROLE=manager</code> が付く）だけです。</p>

<h2>段階的に任せる（案）</h2>
<div class="table-wrap"><table>
<tr><th>ステージ</th><th>AIが自動でやること</th><th>次のステージに進む目安（案）</th></tr>
<tr><td>0（今）</td><td>なし。案を出すだけ</td><td>4週間で、承認された割合が高く、反映のあとで人が戻した数が少ない</td></tr>
<tr><td>1</td><td>表記ゆれの付け直しだけ（修正方法が1つに決まるもの）</td><td>付け直しの外れがほぼない</td></tr>
<tr><td>2</td><td>詰まりのタグを付ける・担当に知らせる</td><td>知らせの外れが少ない</td></tr>
<tr><td>3</td><td>担当なしのチケットの割り振り（担当の人が断れる）</td><td>断られる割合が低い</td></tr>
<tr><td>ずっと人</td><td>優先度・マージ・ファクトリーのルール・チケットの完了条件と受け入れテスト</td><td>—</td></tr>
</table></div>
<p>承認・却下・反映はすべて <code>decisions.jsonl</code> に残るので、「承認された割合」「戻した数」はそこから数えられます。ステージを上げるときは、<code>applyKinds</code> とファクトリーのコードを人が変えます。</p>

<h2>本物のAIにするとき</h2>
<p><code>manager.agentCommand</code> に、Claude Code か Copilot CLI を <code>-p</code>（質問を渡して1回だけ答えさせる）で呼ぶコマンドを書きます。入力は <code>{{input}}</code>（または環境変数 <code>FACTORY_MANAGER_INPUT</code>）、出力は <code>{{output}}</code>（<code>FACTORY_MANAGER_OUTPUT</code>）です。安いモデルで足りる仕事なので、役割ごとのモデル指定（<a href="cost.html">AI代</a>）で小さいモデルにするのが案です。<span class="tag skip">未確認</span> 本物のAIでは動かしていません。</p>

<h2>実際の出力（シナリオのマネージャーエージェント）</h2>
{_mgr_out}
""")
