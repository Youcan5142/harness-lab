#!/usr/bin/env bash
# ファクトリーツールのラッパースクリプト（macOS / Linux / Windows の Git Bash）。Windows の PowerShell は factory.ps1。
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
bin="$here/.factory/bin/factory"
case "$(uname -s)" in MINGW* | MSYS* | CYGWIN*) bin="$bin.exe" ;; esac # Windows の Git Bash は .exe が要る
(cd "$here" && go build -o "$bin" ./factory/cmd/factory)
exec "$bin" "$@"
