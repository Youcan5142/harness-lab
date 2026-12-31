# ファクトリーツールのラッパースクリプト（Windows PowerShell / pwsh）
$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try { go build -o .factory/bin/factory.exe ./factory/cmd/factory } finally { Pop-Location }
& "$PSScriptRoot/.factory/bin/factory.exe" @args
exit $LASTEXITCODE
