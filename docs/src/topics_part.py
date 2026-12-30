# ---------------- 実践の4つの話題（exec'd from gen.py）
def srcs(items):
    return '<h2>出典</h2><ul class="links">' + "".join(f'<li><a href="{u}">{html.escape(t)}</a>：{html.escape(d)}</li>' for u, t, d in items) + "</ul>"

TOPICS = [
 ("context.html", "文脈とトークンを守る", "AIが一度に読める量には限りがある。詰め込むほど判断が鈍り、お金もかかる"),
 ("injection.html", "指示の乗っ取りを防ぐ", "チケットやコメントに紛れた文字が、AIへの命令として読まれる"),
 ("cost.html", "AI代を管理する", "無人で回すAIは、止めなければ払い続ける"),
 ("adoption.html", "チームに入れる", "道具より先に、信じてよい証拠が出る環境を作る"),
]
page("topics.html", "実践の4つの話題", '<h1>実践の4つの話題</h1><p class="lead">仕組みの7つの層とは別に、持ち込むときに必ず話題になる4つをまとめました。どれも「このサンプルでやったこと」と「やっていない・確かめていないこと」を分けて書いています。</p><div class="grid two">' +
     "".join(f'<a class="card" href="{f}"><strong>{t}</strong><br>{d}</a>' for f, t, d in TOPICS) + "</div>")

page("context.html", "文脈とトークンを守る", f"""
<h1>文脈とトークンを守る</h1>
<p class="lead">結論：<strong>AIに読ませるものを、その回に要るものだけにする。</strong> 指示書は短い目次にし、失敗は理由と直し方だけ返し、1チケットごとにまっさらな作業場所で始めます。</p>
<h2>なぜ</h2>
<ul>
  <li>文脈（AIが一度に見ている文字の量）があふれると、判断の質が落ち、要約で大事なことが抜ける</li>
  <li>長い指示書は、大事な1行を埋もれさせる。読み返すたびにトークン代もかかる</li>
  <li>AIは近くのコードを真似る。コードベースそのものが一番大きなプロンプトなので、悪い見本を残すと何度でも真似される</li>
</ul>
<h2>このサンプルでやっていること</h2>
<div class="table-wrap"><table>
<tr><th>工夫</th><th>場所</th></tr>
<tr><td>AGENTS.md は60行までの目次。超えたら検証で落ちる</td><td>gate の docs の手</td></tr>
<tr><td>場所ごとの指示は、その場所を触るときだけ読ませる</td><td><code>.github/instructions/*.instructions.md</code>（applyTo）、スキル</td></tr>
<tr><td>落ちたときは生のログでなく「落ちた理由＋直し方」だけ返す</td><td><code>feedback.md</code></td></tr>
<tr><td>1チケット＝1つの振る舞い、毎回まっさらな作業場所</td><td>git worktree</td></tr>
<tr><td>判断の記録は説明文でなく、証拠ファイルへの指し示し</td><td><code>decisions.tsv</code></td></tr>
<tr><td>成功は静かに（Stop フックは合格なら何も出さない）</td><td><code>factory hook-stop</code></td></tr>
</table></div>
<h2>持ち込むときに足したいこと</h2>
<ul>
  <li><strong>大きな読み込みは別のAIに：</strong> ファイルを大量に読む調べものはサブエージェント（子のAI）に任せ、要約だけ受け取る</li>
  <li><strong>機能ごとの短い地図：</strong> 全部の説明を読ませるのでなく、変えた機能の1ファイルだけ読ませる（verification-skill-example の考え方）</li>
  <li><strong>古い書き方を消す：</strong> 回避策や古いパターンは、AIが真似る前に消す</li>
</ul>
<div class="note warn"><span class="tag skip">未確認</span> このサンプルでは本物のAIを動かしていないので、これらでトークンがどれだけ減るかは測っていません。</div>
{srcs([("https://github.com/cursor/plugins/tree/main/pstack","pstack「Guard the Context Window」","大量の読み込みはサブエージェントへ、本筋には要約だけ"),
       ("https://openai.com/index/harness-engineering/","OpenAI「Harness engineering」","AGENTS.md は目次。中身はリンク先へ"),
       ("https://www.humanlayer.dev/blog/skill-issue-harness-engineering-for-coding-agents","HumanLayer「Skill issue」","成功は静かに、失敗だけ詳しく"),
       ("https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents","Anthropic「Effective harnesses for long-running agents」","状態はファイルと git に。1回1機能"),
       ("https://github.com/poteto/verification-skill-example","poteto/verification-skill-example","AIは読み返すたびに払う。機能ごとの短い地図"),
       ("https://aiengineerguide.com/til/all-code-is-slop-except-mine-by-lauren-tan/","講演「All Code Is Slop (Except Mine)」の紹介","コードベースが一番大きなプロンプト")])}
""")

page("injection.html", "指示の乗っ取りを防ぐ", f"""
<h1>指示の乗っ取りを防ぐ</h1>
<p class="lead">結論：<strong>AIが読む文字は全部、命令として読まれうると考え、AIに「できること」を小さくする。</strong> 文字で防ぎきるのは無理なので、権限・見張り・人の承認で受け止めます。</p>
<h2>どこから入ってくるか</h2>
<ul>
  <li>チケットや Issue の本文、PR のコメント、依存パッケージの README、テストの出力、Web ページ</li>
  <li>リポジトリの中の設定そのもの：Claude Code は <code>-p</code> で動かすと、まだ信頼していないフォルダでもそのプロジェクトのフックを動かす（公式の注意書き）。Copilot code review は、指示ファイルを PR 側のブランチから読む</li>
  <li>「このURLの手順に従って」のように、AIに外の文字を取りに行かせる書き方</li>
</ul>
<h2>このサンプルでやっていること</h2>
<div class="table-wrap"><table>
<tr><th>守り</th><th>何を防ぐか</th></tr>
<tr><td>作業AIには、名前に TOKEN・SECRET などを含む環境変数を渡さない</td><td>乗っ取られても、秘密を持ち出せない</td></tr>
<tr><td>テスト・チケット・CI・指示書・工場の設定は保護。フックが書く前に止め、guard が書いた後に見つける</td><td>AIが自分の見張りや指示を書き換える</td></tr>
<tr><td>push・依存の追加・フックの迂回は禁止（フック・deny・<code>--deny-tool</code>）</td><td>外に出す、外のコードを入れる</td></tr>
<tr><td>AIレビューの指示はベースブランチから読み、レビューはコメントだけ</td><td>PR の中でレビューの基準を甘くする</td></tr>
<tr><td><code>import-ticket</code> は設定を先頭の --- の中だけ読み、ID の形と題名の改行を確かめる</td><td>チケットの本文に紛れた「risk: low」のような行で設定を変える</td></tr>
<tr><td>マージは人。承認の数はリスクで決まる</td><td>最後の一歩をAIに渡さない</td></tr>
</table></div>
<h2>やっていない・確かめていないこと</h2>
<ul>
  <li><span class="tag skip">未確認</span> チケット本文の中の命令そのものは止めていない。AIが従うかもしれない前提で、上の権限側で受け止めている</li>
  <li><span class="tag skip">未確認</span> ネットワークの出口の制限（作業AIがどのサイトに行けるか）はしていない。Copilot cloud agent にはファイアウォールがあるが、中身は確かめていない。Copilot CLI は <code>--allow-tool='url(…)'</code> で行き先を絞れる</li>
  <li>禁止コマンドの判定は文字列を含むかだけ。書き方を変えればすり抜けられるので、本当の砦は guard と CI と人のレビュー</li>
  <li>Copilot のフックは時間切れだと通してしまう（公式の説明）</li>
</ul>
<h2>持ち込むときの考え方</h2>
<p>「読める・書ける・外に出せる」の3つを、1つのAIに同時に持たせないのが基本です。たとえば、差分を作るジョブは読み取り専用で動かし、PR を出すのは書き込み権限のある別のジョブにします（Codex の公式の分け方）。</p>
{srcs([("https://code.claude.com/docs/en/headless","Claude Code「Run Claude Code programmatically」","-p はまだ信頼していないフォルダでもプロジェクトのフックを動かす。--bare で読み込みを減らせる"),
       ("https://docs.github.com/en/copilot/how-tos/configure-custom-instructions/add-repository-instructions","GitHub Docs：リポジトリのカスタム指示","コードレビューは指示を PR 側のブランチから読む"),
       ("https://docs.github.com/en/copilot/reference/hooks-reference","GitHub Docs：Copilot のフック","preToolUse で止められる。時間切れは通る"),
       ("https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference","GitHub Docs：Copilot CLI programmatic reference","--allow-tool・--deny-tool の書き方（shell・write・url など）"),
       ("https://learn.chatgpt.com/docs/non-interactive-mode","Codex の非対話モード","読み取り専用のジョブで差分を作り、別ジョブで PR を出す"),
       ("https://simonwillison.net/2025/Sep/30/designing-agentic-loops/","Simon Willison「Designing agentic loops」","何でもやらせるモードは隔離した中で。認証情報は絞る")])}
""")

page("cost.html", "AI代を管理する", f"""
<h1>AI代を管理する</h1>
<p class="lead">結論：<strong>役割ごとにモデルを選び、使った量をチケットごとに記録し、予算に届いたら止める。</strong> 取れない数字は「不明」と書き、推測で埋めません。</p>
<h2>なぜ</h2>
<ul>
  <li>無人で回すAIは、詰まっても自分では止まらず、払い続ける</li>
  <li>全部の作業に一番高いモデルは要らない。要約は安いモデル、難しい判断は上のモデル、のように分けられる</li>
  <li>記録がないと、「AIで速くなった」がお金に見合うか誰にも分からない</li>
</ul>
<h2>このサンプルでやっていること</h2>
<div class="table-wrap"><table>
<tr><th>しくみ</th><th>場所</th><th>Claude Code</th><th>Copilot CLI</th></tr>
<tr><td>役割ごとのモデル</td><td><code>agents.*.models</code></td><td><code>--model sonnet</code> など</td><td><code>--model</code>（空なら既定）</td></tr>
<tr><td>使用量の記録</td><td><code>run.json</code> の <code>usage</code>、PRの説明文</td><td><code>--output-format json</code> の費用とトークン（見積もり）</td><td><code>-s</code> を付けなければ終わりに統計が出る（agent.log に残る）。<code>--output-format=json</code> の JSONL にトークンの項目があれば拾う。項目名は公式に書かれていないので、なければ「不明」</td></tr>
<tr><td>1チケットの予算で止める</td><td><code>budget</code>、<code>run --max-cost</code></td><td>止める。残りを <code>--max-budget-usd</code> でも渡す</td><td><code>--max-ai-credits</code>（30以上）で1回の試行の中で Copilot 自身が止まる（<code>budget.maxAICreditsPerAttempt</code>）。工場の予算は使用量が読めたときだけ効く</td></tr>
<tr><td>暴走を止める</td><td>試行回数・回路ブレーカー</td><td colspan="2">どちらでも効く</td></tr>
</table></div>
<p>台本AIは擬似の使用量を出すので、予算で止まる流れを AI代ゼロで確かめられます（<code>./factory.sh run --ticket T-001 --member alice --max-cost 0.1</code>）。センサーのテストでも、予算をほぼゼロにすると1回目で止まることを毎回確かめています。</p>
<h2>Copilot CLI の使用量を見る3つの場所</h2>
<ul>
  <li><strong>1回ごと：</strong> <code>-p</code> は既定で終わりに統計（stats）を出し、<code>-s</code>（<code>--silent</code>）がそれを消す。以前のこのサンプルは <code>-s</code> を付けていたので消えていた。今は付けていない。<span class="tag skip">未確認</span> 統計にどの項目が出るかは公式に書かれていない</li>
  <li><strong>1回の上限：</strong> <code>--max-ai-credits 数</code>（無人のとき）か <code>/limits set max-ai-credits 数</code>（対話のとき）。30以上。上限に届くと止まり、90%を超えると次は道具を使わない最後の返事になる。少し超えることがある（柔らかい上限）</li>
  <li><strong>月ごと・人ごと：</strong> 自分の分は GitHub の Copilot の設定の「Usage」（個人のプランは課金の「AI usage」）。組織は Copilot の usage metrics（IDE・Copilot CLI などをまとめた利用状況。API と NDJSON の書き出しあり、2日ほど遅れる）。<span class="tag skip">未確認</span> 人ごとに CLI の分をどこまで分けて見られるかは公式の説明にない</li>
</ul>
<h2>数字の読み方</h2>
<ul>
  <li><strong>1回あたりでなく、マージされた1件あたりで見る：</strong> 差し戻しや打ち切りの費用も含めないと、安く見える</li>
  <li><strong>見積もりと請求はずれる：</strong> Claude Code の費用は手元の見積もりで、請求額と違うことがある（公式の説明）</li>
  <li><strong>使い道を見る：</strong> Lauren Tan は、トークンの多くが「確かめる」ことに使われていると話している。検証に払うのは無駄ではない</li>
</ul>
<div class="note warn"><span class="tag skip">未確認</span> 本物のAIで回していないので、1チケットいくらかかるかの実績はありません。Copilot の課金（AIクレジット）がこの使い方でどう数えられるか、統計や JSONL にどの項目が出るかも、本物の CLI を回していないので確かめていません。</div>
{srcs([("https://code.claude.com/docs/en/cli-reference","Claude Code「CLI reference」","--model、--max-budget-usd（見積もりで止める）、--output-format"),
       ("https://code.claude.com/docs/en/headless","Claude Code「Run Claude Code programmatically」","JSON 出力に費用（total_cost_usd）。見積もりで請求とずれることがある"),
       ("https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference","GitHub Docs：Copilot CLI programmatic reference","-p は既定で統計を出し、-s で消える。--output-format=json は JSONL。使用量の項目名は書かれていない"),
       ("https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/set-session-limit","GitHub Docs：Copilot CLI の AIクレジットの上限","--max-ai-credits（30以上）、/limits set。90%を超えると道具なしの最後の返事"),
       ("https://docs.github.com/en/copilot/how-tos/manage-and-track-spending/monitor-ai-usage","GitHub Docs：AIクレジットの使用量を見る","Copilot の設定の Usage、個人は課金の AI usage"),
       ("https://docs.github.com/en/copilot/concepts/billing-and-usage/copilot-usage-metrics/copilot-metrics","GitHub Docs：Copilot usage metrics","IDE と Copilot CLI などの利用をまとめる。API と NDJSON、2日ほど遅れる"),
       ("https://github.com/cursor/plugins/tree/main/pstack","pstack「setup-pstack」","役割ごとにモデルと考える深さを決める"),
       ("https://github.com/frankbria/ralph-claude-code","frankbria/ralph-claude-code","進まない・同じ失敗で止めるブレーカーと回数制限"),
       ("https://www.teamday.ai/ai/lauren-tan-spacexsi-grok-bot-11000-agent-prs-lint-rules","講演の紹介（Teamday）","トークンの多くは検証に使われている")])}
""")

page("adoption.html", "チームに入れる", f"""
<h1>チームに入れる</h1>
<p class="lead">結論：<strong>いきなり自動化せず、まず1人・1リポジトリで「信じてよい証拠が出る環境」を作る。</strong> 手で回して雑なものが出るなら、自動化しても雑なものが増えるだけです。</p>
<h2>力を入れる順番</h2>
<p>Lauren Tan の講演では、力を入れる場所を次の順にしています（上ほど先・強い）。</p>
<ol>
  <li><strong>コードベースの作り：</strong> 境界・型・API。間違いを書けない作りにする</li>
  <li><strong>静的なチェック：</strong> Lint・テスト・CI。直されたことは機械のチェックにする</li>
  <li><strong>動かして確かめる：</strong> 実際に操作する検証、必要なら形式検証</li>
  <li><strong>文書（指示書・スキル）：</strong> 機械で確かめられない判断だけ</li>
</ol>
<p>同じ講演では、AIを信頼できるまでに約6か月かけて環境を整えたと話しています。</p>
<h2>このサンプルを使った入れ方（提案）</h2>
<ol>
  <li><strong>1人・1リポジトリ・1チケット：</strong> README の「最初の3手順」で、台本AI → 本物のAIの順に1周させる</li>
  <li><strong>読むだけから：</strong> 最初はAIのPRを全部人がレビュー。AIレビューはコメントだけで、承認の数に入れない</li>
  <li><strong>数字を取る：</strong> 差し戻し率、試行回数、1件あたりの費用、レビューにかかった時間。<code>history.jsonl</code> と <code>decisions.tsv</code> から出す</li>
  <li><strong>くり返す失敗をルールにする：</strong> <code>./factory.sh lessons</code> で数え、強い場所に入れる</li>
  <li><strong>任せる範囲を少しずつ広げる：</strong> 低リスクの変更から。テスト・CI・依存の変更は最後まで人</li>
</ol>
<h2>先に確かめること</h2>
<ul>
  <li>AIの無人実行を、ライセンスと所属先のルールが認めているか</li>
  <li>コードとチケットを、どのAIのサービスに送ってよいか</li>
  <li>bot 用アカウントの権限（push できるブランチ、使える秘密）</li>
</ul>
<div class="note warn"><span class="tag skip">未確認</span> 講演の数字（月1.1万件のPR、差し戻し約0.5%）は紹介記事からの引用で、元の講演そのものは見ていません。紹介記事どうしで数字が食い違う箇所もあります。講演者の所属も情報源で食い違っていて（Cursor と SpaceXSI）、確かめていません。</div>
{srcs([("https://aiengineerguide.com/til/all-code-is-slop-except-mine-by-lauren-tan/","講演「All Code Is Slop (Except Mine)」の紹介（AI Engineer Guide）","直されたら機械のチェックに。力を入れる順番"),
       ("https://www.teamday.ai/ai/lauren-tan-spacexsi-grok-bot-11000-agent-prs-lint-rules","講演の紹介（Teamday）","約6か月の環境づくり、差し戻し約0.5%"),
       ("https://zenn.dev/atamaplus/articles/resolve-review-bottleneck","atama plus「レビューのボトルネック」","AIが承認するのは小さいPRだけ、自動マージは切る"),
       ("https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents","Stripe「Minions」","人がPRを開いてレビューしてマージ"),
       ("https://infoq.com/news/2026/11/claude-code-review","InfoQ「AnthropicのAIコードレビュー」","リスクで人の承認数を決める")])}
""")
