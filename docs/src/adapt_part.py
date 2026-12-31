page("adapt.html", "ほかの道具に読み替える", """
<h1>ほかの道具に読み替える</h1>
<p class="lead">このサンプルを、GitHub Copilot・Jira・Bitbucket・C#（.NET）を使うチームに持ち込むときの手引きです。工場のコードは変えず、<strong>設定と入口・出口の小さな部品だけを差し替える</strong>形にしてあります。特定の組織の情報は含みません。</p>
<nav class="toc" aria-label="この中の目次"><a href="#map">対応表</a> ・ <a href="#copilot">Copilot で動かす</a> ・ <a href="#cloud">Copilot cloud agent の流れ</a> ・ <a href="#jira">入口を Jira に</a> ・ <a href="#bitbucket">出口を Bitbucket に</a> ・ <a href="#windows">Windows で動かす</a> ・ <a href="#dotnet">C#（.NET）に</a> ・ <a href="#start">小さく始める</a></nav>

<h2 id="map">対応表</h2>
<div class="table-wrap"><table>
<tr><th>このサンプル</th><th>読み替え先の例</th><th>差し替えるところ</th></tr>
<tr><td>tickets/ の ticket.md</td><td>Jira のチケット</td><td>変換する小さな部品が JSON を作り、<code>factory import-ticket</code> に渡す</td></tr>
<tr><td><code>--agent mock</code></td><td><code>--agent copilot</code>（Copilot CLI）</td><td><code>harness/factory.json</code> の <code>agents</code></td></tr>
<tr><td>git worktree</td><td>同じ</td><td>なし。ネットワークと秘密は分けないので、権限を絞ったbot用アカウントで動かす</td></tr>
<tr><td>gate（go test・Vitest）</td><td>dotnet build・dotnet test・Coverlet</td><td><code>gate.skip</code> と <code>gate.extra</code>（見本 <code>harness/examples/factory.dotnet.json</code>）</td></tr>
<tr><td>gremlins</td><td>Stryker.NET</td><td><code>gate.extra</code> で nightly に足す</td></tr>
<tr><td>Playwright（画面）</td><td>FlaUI などの UI 自動操作</td><td>デスクトップアプリの E2E は重いので、まず API・ロジック層を厚く</td></tr>
<tr><td>探索テスト（Playwright で画面を歩き回る）</td><td>Web の画面ならそのまま。デスクトップアプリには使えない</td><td>性質は <code>app/web/explore/properties.ts</code>。自分の画面に合わせて性質と操作を書き直す</td></tr>
<tr><td>guard と human-reviewed ラベル</td><td>Bitbucket のマージチェック＋必須レビュアー</td><td>CI で <code>factory guard --json</code> を回し、必要な承認数を読む</td></tr>
<tr><td>GitHub Actions</td><td>Bitbucket Pipelines</td><td>段（smoke・pr・nightly）の分け方はそのまま</td></tr>
<tr><td>.factory/evidence/</td><td>共有フォルダ（リポジトリの外）</td><td><code>evidenceRoot</code> を絶対パスにする</td></tr>
</table></div>

<h2 id="copilot">Copilot で動かす（Claude Code と同じ守りにする）</h2>
<p>Copilot と Claude Code のどちらでも、同じ「止める」が効くように置いてあります。片方だけ直すと検証の段（docs）で落ちるので、ずれません。</p>
<div class="table-wrap"><table>
<tr><th>何のため</th><th>Copilot</th><th>Claude Code</th></tr>
<tr><td>全体の指示</td><td><code>.github/copilot-instructions.md</code>（AGENTS.md を指す短いもの）</td><td><code>CLAUDE.md</code>（AGENTS.md を読み込むだけ）</td></tr>
<tr><td>場所ごとの指示</td><td><code>.github/instructions/*.instructions.md</code>（<code>applyTo</code> で Go・画面・テストを分ける）</td><td>AGENTS.md の決まり</td></tr>
<tr><td>役割（作業役・レビュー役）</td><td><code>.github/agents/*.agent.md</code></td><td><code>.claude/agents/*.md</code></td></tr>
<tr><td>スキル</td><td><code>.claude/skills</code> をそのまま読む</td><td><code>.claude/skills</code></td></tr>
<tr><td>書く前に止める</td><td><code>.github/hooks/factory.json</code> → <code>factory hook-copilot</code></td><td><code>.claude/settings.json</code> → <code>factory hook-protect</code></td></tr>
<tr><td>push・依存の追加を止める</td><td>同じフックと <code>--deny-tool</code></td><td><code>settings.json</code> の deny</td></tr>
<tr><td>終わる前に smoke</td><td>指示だけ（<span class="tag skip">未確認</span> 続けさせるフック）</td><td>Stop フック → <code>factory hook-stop</code></td></tr>
</table></div>
<ul>
  <li><strong>レビュー役は本当に読むだけ：</strong> 道具を read と search だけにしてあります。差分は工場が証拠フォルダに <code>diff.patch</code> として残すので、コマンドを使わずに読めます</li>
  <li><strong>フックは時間切れだと通してしまう：</strong> Copilot の公式の説明にそうあります。そのぶんは書いた後に guard が見つけます</li>
  <li><strong>コードレビューの指示は PR 側から読まれる：</strong> Copilot code review は、指示ファイルをPRの先のブランチから読みます。PR の中で指示を書き換えれば、レビューを甘くできてしまいます。<code>.github/</code> は保護してあるので、変えたPRは人の確認（human-reviewed）なしでは通りません</li>
  <li><span class="tag skip">未確認</span> Copilot が渡す道具と引数の名前は、公式の例から読み取ったものです。このサンプルでは本物の Copilot は動かしていません</li>
</ul>

<h2 id="cloud">Copilot cloud agent で回す流れ</h2>
<p>工場ツールを自分で動かさず、GitHub の上だけで回す使い方です（リポジトリが GitHub にあるとき）。</p>
<ol>
  <li><strong>チケット：</strong> Issue の型（<code>.github/ISSUE_TEMPLATE/ticket.yml</code>）で完了条件つきの Issue を作る。<strong>受け入れテストは人が先に main に入れておく</strong>（<code>tickets/&lt;ID&gt;/acceptance/</code> は保護されているので、AIには直せない）</li>
  <li><strong>割り当て：</strong> Issue を Copilot に割り当て、役割の選択で <code>worker</code> を選ぶ</li>
  <li><strong>作業環境：</strong> <code>.github/workflows/copilot-setup-steps.yml</code> が Go・Node・画面の依存を入れ、工場ツールを先にビルドする（フックの時間切れを避けるため）</li>
  <li><strong>作業中：</strong> <code>.github/hooks/factory.json</code> のフックが、保護ファイルへの書き込みと push・依存の追加を止める</li>
  <li><strong>PR：</strong> Copilot が <code>copilot/</code> で始まるブランチから PR を出す。CI（<code>factory.yml</code>）が smoke・pr を回し、guard は <code>copilot/</code> のブランチを「AIのPR」として全ルールで見る</li>
  <li><strong>レビュー：</strong> Copilot code review や <code>reviewer</code> の役割で見てもらう。どちらも承認の数には入れない</li>
  <li><strong>マージ：</strong> guard が出す必要な承認数（リスクで 1〜2）を人が満たしてマージ</li>
</ol>
<div class="note warn">工場ツールで回すときにある「Red確認」（作業前に受け入れテストが落ちるか）と「回路ブレーカー」は、cloud agent だけで回すときにはありません。テストを先に入れた時点で、人が一度落ちることを確かめてください。</div>

<h2 id="jira">チケットの入口を Jira に差し替える</h2>
<p>工場が知っているのは <code>tickets/&lt;ID&gt;/ticket.md</code> だけです。外から入れる口は1つで、決まった形の JSON を渡します。</p>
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
<p>受け取り方は2つあります。</p>
<ul>
  <li><strong>Webhook：</strong> ステータスが「AI作業可」になったら Jira から呼んでもらう。ただし工場が社内ネットワークにあり、Jira がクラウドだと届かないことがある</li>
  <li><strong>取りに行く：</strong> 数分おきに Jira の検索（JQL）で「AI作業可」を探す。届かない心配がなく、最初はこちらが簡単</li>
</ul>
<p>どちらでも、変換する部品は「Jira の課題 → この JSON」を作るだけです。言語は自由。受け入れテストは人が書いて、別の変更として先に入れます。</p>

<h2 id="bitbucket">出口を Bitbucket に差し替える</h2>
<ol>
  <li><strong>push：</strong> 工場は <code>ai/&lt;ID&gt;</code> のブランチにコミットするだけで、push はしません。権限を絞ったbot用アカウントで push する部品を足します</li>
  <li><strong>PR：</strong> 証拠フォルダの <code>pr-body.md</code> を PR の説明にして、Bitbucket の API で PR を作ります</li>
  <li><strong>CI：</strong> Bitbucket Pipelines で <code>./factory.sh gate --stage pr</code> と <code>./factory.sh guard --base origin/main --author ai --json guard.json</code> を回します。夜間は nightly</li>
  <li><strong>承認：</strong> <code>guard.json</code> の必要な承認数をマージチェックの最低承認数に合わせ、テストと CI 設定の変更には必須レビュアーをつけます。<span class="tag skip">未確認</span> パスごとの必須レビュアーが使えるかは、Bitbucket の版とプランで違います</li>
</ol>
<p>Copilot cloud agent は GitHub のリポジトリでしか使えないので、Bitbucket では Copilot CLI を工場ツールから呼ぶ形（<code>--agent copilot</code>）になります。</p>

<h2 id="windows">Windows で動かす</h2>
<p>会社の Windows PC で使う前提なので、Windows で動かない仕組みは入れていません。CI に本物の Windows（GitHub の windows-latest）の段があり、PowerShell の <code>factory.ps1</code> から nightly の段（普段の段・ファズ・ミューテーション・E2E・探索テスト）とセンサーのテストを回しています。</p>
<div class="table-wrap"><table>
<tr><th>ところ</th><th>Windows での扱い</th></tr>
<tr><td>工場ツール</td><td><code>./factory.ps1</code>（PowerShell）か、Git Bash から <code>./factory.sh</code>。どちらも同じ Go の実行ファイルを作って動かす</td></tr>
<tr><td>改行</td><td><code>.gitattributes</code> で LF にそろえる（CRLF だと gofmt と Prettier が落ちる）。CI で確かめている</td></tr>
<tr><td>作業場所の node_modules</td><td>symlink を作れなければジャンクションにする</td></tr>
<tr><td>Claude Code のフック</td><td><code>.claude/settings.json</code> は <code>factory.sh</code> を呼ぶ。Windows の Claude Code は Git Bash で動くので、そのまま動く想定（本物の Windows の Claude Code では確かめていない）</td></tr>
<tr><td>Copilot のフック</td><td><code>.github/hooks/factory.json</code> に PowerShell 用の <code>factory.ps1</code> も書いてある</td></tr>
<tr><td>説明ページを作り直す <code>docs/src/build.sh</code></td><td>bash と python3 が要る。作り直すのは持ち主だけなので、Windows では Git Bash か WSL で</td></tr>
</table></div>
<div class="note warn">Windows の CI で本物の穴が3つ見つかり、直しました。(1) 受け入れテストの置き場所の確かめ：<code>/etc</code> や <code>C:x</code> を、Windows では絶対パスと見なさず通していた。(2) 設定に書いた1行のコマンド（管理AIなど）：引用符つきのパスを cmd.exe が読めず、管理AIが動いていなかった。(3) チケットの状態のロック：20人が同時に取ると、消している途中のロックで「Access is denied」になることがあった（共有フォルダでチーム開発するときに効く）。</div>

<h2 id="dotnet">C#（.NET）に差し替える</h2>
<p>検証の段は設定で入れ替えられます。組み込みの Go・画面の手を <code>gate.skip</code> で外し、自分の手を <code>gate.extra</code> で足します。見本は <code>harness/examples/factory.dotnet.json</code>。</p>
<div class="table-wrap"><table>
<tr><th>段</th><th>足す手の例</th></tr>
<tr><td>smoke</td><td><code>dotnet build -warnaserror --no-incremental</code>（前の結果を使わない）</td></tr>
<tr><td>pr</td><td><code>dotnet format --verify-no-changes</code>、<code>dotnet test</code> ＋ Coverlet のカバレッジ基準</td></tr>
<tr><td>nightly</td><td>Stryker.NET のミューテーションテスト（<code>--break-at 90</code>）</td></tr>
</table></div>
<p>最初に C# で作った試作がブランチ <code>csharp-v1</code> に残っていて、.NET でのテスト・カバレッジ・Stryker.NET の組み方の参考になります。ただし、その後の改善（Copilot 対応・差し替え口など）は入っていません。</p>
<p><code>detailPattern</code> に合う行が、AIに返す「落ちた理由」になります。.NET の見本はコマンドの形を示すもので、このリポジトリでは回していません。</p>

<h2 id="start">小さく始める順番（提案）</h2>
<ol>
  <li><strong>①④⑤だけで回す：</strong> 完了条件つきチケット1枚、検証の段、人のマージ</li>
  <li><strong>③を足す：</strong> 手でCLIに渡していたところを工場ツールに（<code>--agent copilot</code>）</li>
  <li><strong>②⑦を足す：</strong> AGENTS.md を短く書き、失敗を数えてルールにする</li>
</ol>
<p>順番や範囲は提案です。無人実行してよいかは、ライセンスと所属先のルールで先に確かめてください。</p>
""")
