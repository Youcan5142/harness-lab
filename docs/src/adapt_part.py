page("adapt.html", "ほかの道具に読み替える", """
<h1>ほかの道具に読み替える</h1>
<p class="lead">このサンプルを、GitHub Copilot・Jira・Bitbucket を使うチームに持ち込むときの手引きです。ファクトリーのコードにはチェックを入れず、設定と、入口・出口の小さなコンポーネントだけを差し替えます。特定の組織の情報は含みません。</p>
<nav class="toc" aria-label="この中の目次"><a href="#map">対応表</a> ・ <a href="#copilot">Copilot で動かす</a> ・ <a href="#cloud">Copilot cloud agent の流れ</a> ・ <a href="#jira">入口を Jira に</a> ・ <a href="#bitbucket">出口を Bitbucket に</a> ・ <a href="#atlassian">接続先の差し替え</a> ・ <a href="#windows">Windows で動かす</a> ・ <a href="#start">小さく始める</a></nav>

<h2 id="map">対応表</h2>
<div class="table-wrap"><table>
<tr><th>このサンプル</th><th>読み替え先の例</th><th>差し替えるところ</th></tr>
<tr><td>tickets/ の ticket.md</td><td>Jira のチケット</td><td>変換する小さなコンポーネントが JSON を作り、<code>factory import-ticket</code> に渡す</td></tr>
<tr><td><code>--agent mock</code></td><td><code>--agent copilot</code>（Copilot CLI）</td><td><code>harness/factory.json</code> の <code>agents</code></td></tr>
<tr><td>git worktree</td><td>同じ</td><td>なし。ネットワークと秘密は分けないので、権限を絞ったbot用アカウントで動かす</td></tr>
<tr><td>ガイドとセンサーの一式</td><td>自分のリポジトリ</td><td><code>factory install --target DIR</code> で入れ、<code>factory uninstall</code> で外す（<a href="index.html#install">インストール・アンインストール</a>）</td></tr>
<tr><td>プロパティベーステスト（Playwright で画面を歩き回る）</td><td>そのまま</td><td>プロパティは <code>app/web/explore/properties.ts</code>。自分の画面に合わせてプロパティと操作を書き直す</td></tr>
<tr><td>guard と human-reviewed ラベル</td><td>Bitbucket のマージチェック＋必須レビュアー</td><td>CI で <code>factory guard --json</code> を回し、必要な承認数を読む</td></tr>
<tr><td>GitHub Actions</td><td>Bitbucket Pipelines</td><td>ステージ（smoke・pr・nightly）の分け方はそのまま</td></tr>
<tr><td>.factory/evidence/</td><td>共有フォルダ（リポジトリの外）</td><td><code>evidenceRoot</code> を絶対パスにする</td></tr>
</table></div>

<h2 id="copilot">Copilot で動かす（Claude Code と同じ守りにする）</h2>
<p>Copilot と Claude Code のどちらにも、同じ止め方を置いています。片方だけ直すと検証ステージ（docs）で落ちるので、両者がずれることはありません。</p>
<div class="table-wrap"><table>
<tr><th>何のため</th><th>Copilot</th><th>Claude Code</th></tr>
<tr><td>全体の指示</td><td><code>.github/copilot-instructions.md</code>（AGENTS.md を指す短いもの）</td><td><code>CLAUDE.md</code>（AGENTS.md を読み込むだけ）</td></tr>
<tr><td>場所ごとの指示</td><td><code>.github/instructions/*.instructions.md</code>（<code>applyTo</code> で Go・画面・テストを分ける）</td><td>AGENTS.md の決まり</td></tr>
<tr><td>役割（ワーカー・レビュアー）</td><td><code>.github/agents/*.agent.md</code></td><td><code>.claude/agents/*.md</code></td></tr>
<tr><td>スキル</td><td><code>.claude/skills</code> をそのまま読む</td><td><code>.claude/skills</code></td></tr>
<tr><td>書く前に止める</td><td><code>.github/hooks/factory.json</code> → <code>factory hook-copilot</code></td><td><code>.claude/settings.json</code> → <code>factory hook-protect</code></td></tr>
<tr><td>push・依存の追加を止める</td><td>同じフックと <code>--deny-tool</code></td><td><code>settings.json</code> の deny</td></tr>
<tr><td>終わる前に smoke</td><td>指示だけ（<span class="tag skip">未確認</span> 続けさせるフック）</td><td>Stop フック → <code>factory hook-stop</code></td></tr>
</table></div>
<ul>
  <li>レビュアーに渡す道具は read と search だけで、本当に読むことしかできません。差分はファクトリーがエビデンスフォルダに <code>diff.patch</code> として残すので、コマンドを使わずに読めます</li>
  <li>Copilot のフックは、時間切れになると通してしまいます（公式の説明にあります）。すり抜けたぶんは、書いた後に guard が見つけます</li>
  <li>Copilot code review は、指示ファイルを PR 側のブランチから読みます。PR の中で指示を書き換えれば、レビューを甘くできてしまいます。<code>.github/</code> は保護してあるので、変えたPRは人の確認（human-reviewed）なしでは通りません</li>
  <li><span class="tag skip">未確認</span> Copilot が渡す道具と引数の名前は、公式の例から読み取ったものです。このサンプルでは本物の Copilot は動かしていません</li>
</ul>

<h2 id="cloud">Copilot cloud agent で回す流れ</h2>
<p>ファクトリーツールを自分で動かさず、GitHub の上だけで回す使い方です（リポジトリが GitHub にあるとき）。</p>
<ol>
  <li><strong>チケット：</strong> Issue の型（<code>.github/ISSUE_TEMPLATE/ticket.yml</code>）で完了条件つきの Issue を作る。受け入れテストは人が先に main に入れておく（<code>tickets/&lt;ID&gt;/acceptance/</code> は保護されているので、AIには直せない）</li>
  <li><strong>割り当て：</strong> Issue を Copilot に割り当て、役割の選択で <code>worker</code> を選ぶ</li>
  <li><strong>作業環境：</strong> <code>.github/workflows/copilot-setup-steps.yml</code> が Go・Node・画面の依存を入れ、ファクトリーツールを先にビルドする（フックの時間切れを避けるため）</li>
  <li><strong>作業中：</strong> <code>.github/hooks/factory.json</code> のフックが、保護ファイルへの書き込みと push・依存の追加を止める</li>
  <li><strong>PR：</strong> Copilot が <code>copilot/</code> で始まるブランチから PR を出す。CI（<code>factory.yml</code>）が smoke・pr を回し、guard は <code>copilot/</code> のブランチを「AIのPR」として全ルールで見る</li>
  <li><strong>レビュー：</strong> Copilot code review や <code>reviewer</code> の役割で見てもらう。どちらも承認の数には入れない</li>
  <li><strong>マージ：</strong> guard が出す必要な承認数（リスクで 1〜2）を人が満たしてマージ</li>
</ol>
<div class="note warn">ファクトリーツールで回すときにある「Red確認」（作業前に受け入れテストが落ちるか）と「サーキットブレーカー」は、cloud agent だけで回すときにはありません。テストを先に入れた時点で、人が一度落ちることを確かめてください。</div>

<h2 id="jira">チケットの入口を Jira に差し替える</h2>
<p>ファクトリーが知っているのは <code>tickets/&lt;ID&gt;/ticket.md</code> だけです。外から入れる口は1つで、決まった形の JSON を渡します。</p>
<pre><code>./factory.sh import-ticket --json ticket.json   # 標準入力なら --json -</code></pre>
<p>形の見本は <code>harness/examples/ticket.json</code>。ID は Jira のキーの形（<code>PROJ-123</code>）のまま使えます。完了条件（<code>- [ ] AC1: …</code>）がない本文は受け付けません。</p>
<div class="table-wrap"><table>
<tr><th>JSON の項目</th><th>Jira の例</th><th>メモ</th></tr>
<tr><td><code>id</code></td><td>課題キー</td><td>英大文字で始まり、<code>-</code> と数字で終わる形だけ</td></tr>
<tr><td><code>title</code></td><td>要約</td><td>改行は不可</td></tr>
<tr><td><code>risk</code></td><td>カスタム項目かラベル</td><td>low・medium・high。承認の数が変わる</td></tr>
<tr><td><code>lang</code> と <code>acceptanceDir</code></td><td>コンポーネントやカスタム項目</td><td>受け入れテストを置く場所（リポジトリの中の相対パス）</td></tr>
<tr><td><code>body</code></td><td>説明（完了条件のチェックリストを含む）</td><td>本文に <code>title:</code> のような行があっても設定としては読まない</td></tr>
</table></div>
<p>受け取り方は2つあります。どちらも、受け入れテストは人が書いて、別の変更として先に入れます（Webhook で取り込んでも、コーディングエージェントはまだ動かしません）。</p>
<ul>
  <li><strong>Webhook（コンポーネントあり）：</strong> <code>./factory.sh jira-webhook --addr 0.0.0.0:8765</code> が <code>POST /jira/webhook</code> を受けて、課題の作成・更新を <code>tickets/&lt;キー&gt;/</code> に取り込み、Jira に「取り込みました」とコメントを書きます。<code>JIRA_WEBHOOK_SECRET</code> を決めると、<code>X-Hub-Signature</code>（sha256 の HMAC）が合わない呼び出しを断ります。ファクトリーが社内ネットワークにあり Jira がクラウドだと届かないことがあります</li>
  <li><strong>取りに行く：</strong> 数分おきに Jira の検索（JQL）で「AI作業可」を探し、結果を <code>import-ticket</code> に渡す。こちらは Webhook が届かない心配がない。コンポーネントはまだ作っていません</li>
</ul>
<p>本文の見本は <code>harness/examples/jira-webhook.json</code>、設定の見本は <code>harness/examples/integrations.json</code>。受け入れテストの置き場所・言語・リスクは Jira の標準の項目にないので、<code>team.jiraFields</code> でカスタム項目を指します。</p>

<h2 id="bitbucket">出口を Bitbucket に差し替える</h2>
<p>ファクトリーは <code>ai/&lt;ID&gt;</code> のブランチにコミットするだけで、外には出しません。人が差分を見たあとに、次の1行で外に出します。</p>
<pre><code>./factory.sh publish --ticket PROJ-123 --member alice   # --dry-run で何をするかだけ見る</code></pre>
<ol>
  <li><strong>push：</strong> そのブランチを push する（<code>--remote</code> で行き先を変えられる。権限を絞った bot 用のアカウントを使う）</li>
  <li><strong>PR：</strong> エビデンスフォルダの <code>pr-body.md</code> を説明にして、Bitbucket の REST API で PR を作る。マージはしない</li>
  <li><strong>書き戻し：</strong> Jira に PR の URL をコメントし、<code>integrations.jira.transitions</code> の <code>published</code> に書いたステータス（例：In Review）に進める</li>
  <li><strong>CI：</strong> Bitbucket Pipelines の見本は <code>harness/examples/bitbucket-pipelines.yml</code>（guard・pr ステージ・夜間）</li>
  <li><strong>承認：</strong> <code>guard.json</code> の必要な承認数をマージチェックの最低承認数に合わせ、テストと CI 設定の変更には必須レビュアーをつけます。<span class="tag skip">未確認</span> パスごとの必須レビュアーが使えるかは、Bitbucket の版とプランで違います</li>
</ol>
<p>Copilot cloud agent は GitHub のリポジトリでしか使えないので、Bitbucket では Copilot CLI をファクトリーツールから呼ぶ形（<code>--agent copilot</code>）になります。</p>

<h2 id="atlassian">接続先とトークンを差し替える（Cloud と Data Center）</h2>
<p>接続先とトークンは環境変数だけで入れ替えます。<code>harness/factory.json</code> には書きません。トークンはログ・エビデンス・相手から返ってきたエラー文に出しません（*** に置き換える。Basic 認証の base64 の形も）。</p>
<div class="table-wrap"><table>
<tr><th>環境変数</th><th>中身</th></tr>
<tr><td><code>JIRA_BASE_URL</code></td><td>Cloud は <code>https://&lt;サイト&gt;.atlassian.net</code>、Data Center は自社サーバーの URL</td></tr>
<tr><td><code>JIRA_AUTH</code></td><td><code>basic</code>（メールと API トークン）か <code>bearer</code>（個人用アクセストークン）</td></tr>
<tr><td><code>JIRA_EMAIL</code>・<code>JIRA_API_TOKEN</code></td><td>bot 用アカウントのメールとトークン</td></tr>
<tr><td><code>JIRA_WEBHOOK_SECRET</code></td><td>Webhook の署名を確かめる秘密（Jira 側の Webhook にも同じものを入れる）</td></tr>
<tr><td><code>BITBUCKET_BASE_URL</code></td><td>Cloud は <code>https://api.bitbucket.org</code>（書かなければこれ）、Data Center は自社サーバーの URL</td></tr>
<tr><td><code>BITBUCKET_TOKEN</code>（と <code>BITBUCKET_USER</code>）</td><td>アクセストークン。<code>BITBUCKET_USER</code> を入れると、名前とトークンの Basic 認証にする</td></tr>
</table></div>
<div class="table-wrap"><table>
<tr><th></th><th>Cloud</th><th>Data Center</th></tr>
<tr><td>Jira の API</td><td colspan="2"><code>/rest/api/2/issue/&lt;キー&gt;/comment</code> と <code>/transitions</code>（v2 はコメントを普通の文字で受け取り、両方にある）</td></tr>
<tr><td>Jira の認証</td><td>メール＋API トークン（basic）</td><td>個人用アクセストークン（bearer）。<span class="tag skip">未確認</span> 古い版はパスワードの Basic 認証だけのことがある</td></tr>
<tr><td>Webhook の署名</td><td><span class="tag skip">未確認</span> 管理画面の Webhook に秘密を入れると <code>X-Hub-Signature</code> が付く、と理解している</td><td><span class="tag skip">未確認</span> 版によって秘密を入れられないことがある。そのときは社内ネットワークの中だけで受ける</td></tr>
<tr><td>Bitbucket の PR</td><td><code>/2.0/repositories/&lt;workspace&gt;/&lt;repo&gt;/pullrequests</code>（<code>kind: cloud</code>）</td><td><code>/rest/api/1.0/projects/&lt;project&gt;/repos/&lt;repo&gt;/pull-requests</code>（<code>kind: datacenter</code>）</td></tr>
<tr><td>Bitbucket の認証</td><td>リポジトリかワークスペースのアクセストークン（bearer）、または名前と API トークン。<span class="tag skip">未確認</span> アプリパスワードは廃止に向かっていると読んだ</td><td>HTTP アクセストークン（bearer）</td></tr>
<tr><td>ステータスの名前</td><td colspan="2">会社のワークフローで違う。<code>integrations.jira.transitions</code> に、遷移の名前か行き先のステータス名を書く。進められないときは、今できる遷移の一覧を出して知らせる（ファクトリーは止めない）</td></tr>
</table></div>
<h3>本物がない場所で通しで試す</h3>
<p><code>./factory.sh fake-atlassian</code> で偽の Jira・Bitbucket を立て、接続先をそこに向けます。サンプルアプリの CI（<code>atlassian</code> のジョブ）と <code>harness/verify/atlassian-flow.sh</code> は、Webhook → 取り込み → ファクトリーで T-001 を流す → push → PR → Jira に書き戻し、を毎回通しで回し、トークンがログとエビデンスに出ていないことも確かめています。ファクトリーの Go のテストは Cloud と Data Center の両方の形で、Linux と Windows で回ります。<span class="tag skip">未確認</span> 本物の Jira・Bitbucket には一度もつないでいません。偽のサーバーは公式ドキュメントの形に合わせて作ったもので、細かい項目の違いは本物で確かめる必要があります。</p>

<h2 id="windows">Windows で動かす</h2>
<p>会社の Windows PC で使う前提なので、Windows で動かない仕組みは入れていません。CI に本物の Windows（GitHub の windows-latest）ステージがあり、PowerShell の <code>factory.ps1</code> から nightly ステージ（普段のステージ・ファズ・ミューテーション・E2E・プロパティベーステスト）とセンサーのテストを回しています。</p>
<div class="table-wrap"><table>
<tr><th>ところ</th><th>Windows での扱い</th></tr>
<tr><td>ファクトリーツール</td><td><code>./factory.ps1</code>（PowerShell）か、Git Bash から <code>./factory.sh</code>。どちらも同じ Go の実行ファイルを作って動かす</td></tr>
<tr><td>改行</td><td><code>.gitattributes</code> で LF にそろえる（CRLF だと gofmt と Prettier が落ちる）。CI で確かめている</td></tr>
<tr><td>worktree の node_modules</td><td>symlink を作れなければジャンクションにする</td></tr>
<tr><td>Claude Code のフック</td><td><code>.claude/settings.json</code> は <code>factory.sh</code> を呼ぶ。Windows の Claude Code は Git Bash で動くので、そのまま動く想定（本物の Windows の Claude Code では確かめていない）</td></tr>
<tr><td>Copilot のフック</td><td><code>.github/hooks/factory.json</code> に PowerShell 用の <code>factory.ps1</code> も書いてある</td></tr>
<tr><td>agent-browser（AI が画面を触る道具）</td><td>Windows x64 の実行ファイルがある。CI の Windows でも browse ステージを回している</td></tr>
<tr><td>install・uninstall</td><td>空のリポジトリに入れて pr ステージを通し、外して何も残らないことを、CI の Windows でも毎回確かめている</td></tr>
<tr><td>説明ページを作り直す <code>docs/src/build.sh</code></td><td>bash と python3 が要る。作り直すのは持ち主だけなので、Windows では Git Bash か WSL で</td></tr>
</table></div>
<div class="note warn">Windows の CI で実際に穴が3つ見つかり、直しました。(1) 受け入れテストの置き場所の確かめ：<code>/etc</code> や <code>C:x</code> を、Windows では絶対パスと見なさず通していた。(2) 設定に書いた1行のコマンド（マネージャーエージェントなど）：引用符つきのパスを cmd.exe が読めず、マネージャーエージェントが動いていなかった。(3) チケットの状態のロック：20人が同時に取ると、消している途中のロックで「Access is denied」になることがあった（共有フォルダでチーム開発するときに問題になる）。</div>

<h2 id="start">小さく始める順番（提案）</h2>
<ol>
  <li><strong>①④⑤だけで回す：</strong> 完了条件つきチケット1枚、検証ステージ、人のマージ</li>
  <li><strong>③を足す：</strong> 手でCLIに渡していたところをファクトリーツールに（<code>--agent copilot</code>）</li>
  <li><strong>②⑦を足す：</strong> AGENTS.md を短く書き、失敗を数えてルールにする</li>
</ol>
<p>無人実行してよいかは、先にライセンスと所属先のルールで確かめてください。</p>
""")
