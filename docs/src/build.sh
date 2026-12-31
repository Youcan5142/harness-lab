#!/usr/bin/env bash
# 説明ページ（docs/*.html）と REFERENCES.md を作り直す。
# ファクトリーを実際に回し、その出力をページに貼るので、ページの数字はいつも今のコードの結果になる。
# ファクトリーはサンプルアプリ（harness-lab-sample-app）の中で動かす。場所は SAMPLE_APP、なければ隣の ../harness-lab-sample-app。
# 使い方: docs/src/build.sh   （harness-lab のどこからでも。サンプルアプリの画面の依存は先に npm ci しておく）
set -euo pipefail
lab="$(git rev-parse --show-toplevel)"
sample="${SAMPLE_APP:-$lab/../harness-lab-sample-app}"
if [ ! -d "$sample/app" ]; then
  echo "サンプルアプリが見つかりません。git clone https://github.com/Youcan5142/harness-lab-sample-app を隣に置くか、SAMPLE_APP に場所を入れてください" >&2
  exit 1
fi
sample="$(cd "$sample" && pwd)"
export FACTORY_HOME="$lab"
cd "$sample"
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

./factory.sh gate --stage smoke > "$out/smoke.txt" 2>&1
./factory.sh gate --stage pr > "$out/pr.txt" 2>&1
# チケットの状態（担当・ステータス・タグ）は使い捨てのフォルダに置き、毎回チケットに書いた最初の値から始める
export FACTORY_TRACKER_DIR="$out/tracker"
for t in T-001:alice T-002:alice T-003:bob T-004:bob; do
  # T-002（不正）と T-003（最初から通る）は、止まるのが正しい動き
  ./factory.sh run --ticket "${t%%:*}" --member "${t##*:}" > "$out/${t%%:*}.txt" 2>&1 || true
done
# チームのルールで止まる例：担当でない人が流す・もうレビュー待ちのチケットをもう一度流す
{
  echo '$ ./factory.sh run --ticket T-001 --member bob'
  ./factory.sh run --ticket T-001 --member bob 2>&1 || true
  echo
  echo '$ ./factory.sh run --ticket T-001 --member alice   # もう一度（合格してレビュー待ち）'
  ./factory.sh run --ticket T-001 --member alice 2>&1 || true
  echo
  echo '$ ./factory.sh tickets'
  ./factory.sh tickets
} > "$out/team.txt"
# マネージャー：案と日報を出す → 承認なしで反映（何も起きない）→ 割り振りの案だけ承認して反映
rm -rf .factory/manager
{
  echo '$ ./factory.sh manager report'
  ./factory.sh manager report 2>&1 || true
  echo
  echo '$ ./factory.sh manager apply   # まだ誰も承認していない'
  ./factory.sh manager apply 2>&1 || true
  echo
  echo '$ ./factory.sh manager decide --id P01 --by bob'
  ./factory.sh manager decide --id P01 --by bob 2>&1 || true
  echo
  echo '$ ./factory.sh manager apply'
  ./factory.sh manager apply 2>&1 || true
  echo
  echo '$ FACTORY_MOCK_MANAGER=naughty ./factory.sh manager report   # マネージャーエージェントがチケットの状態を直接書き換えようとする'
  FACTORY_MOCK_MANAGER=naughty ./factory.sh manager report 2>&1 | tail -1 || true
} > "$out/manager.txt"
unset FACTORY_TRACKER_DIR
# スキルの比べ方：わざと悪くしたスキル（モックエージェントに不正をさせる印）を、今のスキルと比べる
worse="$out/worse-skills"
cp -r .claude/skills "$worse"
printf '\n<!-- mock-skill-effect: weaken-tests -->\n' >> "$worse/design-principles/SKILL.md"
{
  echo '$ ./factory.sh skill-eval --tickets T-004 --new <わざと悪くしたスキル>'
  ./factory.sh skill-eval --tickets T-004 --new "$worse" 2>&1 || true
} > "$out/skill-eval.txt"
./factory.sh sensors > "$out/sensors.txt" 2>&1
./factory.sh lessons > "$out/lessons.txt" 2>&1
./factory.sh gate --stage nightly > "$out/nightly.txt" 2>&1
./factory.sh gate --stage watch > "$out/watch.txt" 2>&1 || true
./factory.sh gate --stage browse > "$out/browse.txt" 2>&1 || true
# プロパティベーステスト：エラーのときに前の結果を消し忘れる壊し方を入れて回し、プロパティが破れたときの出力を見せる
# （ブラウザがない環境では「飛ばした」と出る。Playwright のブラウザを入れるか、FACTORY_CHROMIUM に Chrome を指す）
cp app/web/src/App.tsx "$out/App.tsx"
trap 'cp "$out/App.tsx" app/web/src/App.tsx; rm -rf "$out"' EXIT
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p, encoding="utf-8").read(); open(p, "w", encoding="utf-8").write(s.replace("      setInfo(null);\n", "", 1))' app/web/src/App.tsx
{
  echo '$ ./factory.sh gate --stage explore   # App.tsx の setInfo(null) を1行消した版'
  ./factory.sh gate --stage explore 2>&1 || true
} > "$out/explore.txt"
cp "$out/App.tsx" app/web/src/App.tsx

feedback="$sample/$(ls -t .factory/evidence/*/T-001/*/attempt-1/feedback.md | head -1)"
SAMPLE_APP_DIR="$sample" python3 -I "$lab/docs/src/gen.py" "$lab/docs" "$out" "$feedback"

# デモで作った worktree とブランチを片づける（main には何も残さない）
for t in T-001:alice T-002:alice T-003:bob T-004:bob; do
  git worktree remove --force ".factory/work/${t##*:}/${t%%:*}" 2>/dev/null || true
  git branch -D "ai/${t##*:}/${t%%:*}" >/dev/null 2>&1 || true
done
git worktree prune
echo "✔ docs/ と REFERENCES.md を作り直しました"
