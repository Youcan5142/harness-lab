#!/usr/bin/env bash
# ファクトリーツールのラッパースクリプト（factory install で入れたもの。macOS / Linux / Windows の Git Bash）。
# ファクトリーの本体は harness-lab にある。場所は FACTORY_HOME、なければ .harness-lab/（CI が取り出す場所）か ../harness-lab を探す。
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
home="${FACTORY_HOME:-}"
for c in "$home" "$here/.harness-lab" "$here/../harness-lab"; do
  if [ -n "$c" ] && [ -d "$c/factory/cmd/factory" ]; then home="$(cd "$c" && pwd)"; break; fi
done
if [ ! -d "${home:-/nonexistent}/factory/cmd/factory" ]; then
  echo "ファクトリーの本体（harness-lab）が見つかりません。FACTORY_HOME に harness-lab を取り出した場所を入れてください" >&2
  exit 1
fi
bin="$here/.factory/bin/factory"
case "$(uname -s)" in MINGW* | MSYS* | CYGWIN*) bin="$bin.exe" ;; esac
(cd "$home" && go build -o "$bin" ./factory/cmd/factory)
FACTORY_HOME="$home" exec "$bin" "$@"
