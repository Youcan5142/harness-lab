#!/usr/bin/env bash
# 工場ツールの呼び出し口（macOS / Linux / Git Bash）。Windows の PowerShell は factory.ps1。
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
(cd "$here" && go build -o .factory/bin/factory ./factory/cmd/factory)
exec "$here/.factory/bin/factory" "$@"
