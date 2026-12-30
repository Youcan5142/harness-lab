#!/usr/bin/env bash
# 工場ツールの呼び出し口（macOS / Linux / Git Bash）。Windows の PowerShell は factory.ps1。
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
dotnet build "$here/tools/Factory" -nologo -v q -o "$here/.factory/bin" >/dev/null
exec dotnet "$here/.factory/bin/Factory.dll" "$@"
