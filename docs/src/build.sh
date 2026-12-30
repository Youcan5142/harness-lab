#!/usr/bin/env bash
# 説明ページ（docs/*.html）と REFERENCES.md を作り直す。
# 工場を実際に回し、その出力をページに貼るので、ページの数字はいつも今のコードの結果になる。
# 使い方: docs/src/build.sh   （リポジトリのどこからでも。画面の依存は先に npm ci しておく）
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

./factory.sh gate --stage smoke > "$out/smoke.txt" 2>&1
./factory.sh gate --stage pr > "$out/pr.txt" 2>&1
for t in T-001 T-002 T-003 T-004; do
  # T-002（ズル）と T-003（最初から通る）は、止まるのが正しい動き
  ./factory.sh run --ticket "$t" > "$out/$t.txt" 2>&1 || true
done
./factory.sh sensors > "$out/sensors.txt" 2>&1
./factory.sh lessons > "$out/lessons.txt" 2>&1
./factory.sh gate --stage nightly > "$out/nightly.txt" 2>&1

feedback="$(ls -t .factory/evidence/T-001/*/attempt-1/feedback.md | head -1)"
python3 -I docs/src/gen.py docs "$out" "$feedback"

# デモで作った作業場所とブランチを片づける（main には何も残さない）
for t in T-001 T-002 T-003 T-004; do
  git worktree remove --force ".factory/work/$t" 2>/dev/null || true
  git branch -D "ai/$t" >/dev/null 2>&1 || true
done
git worktree prune
echo "✔ docs/ と REFERENCES.md を作り直しました"
