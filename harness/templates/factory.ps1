# 工場ツールの呼び出し口（factory install で入れたもの。Windows PowerShell / pwsh）
# 工場の本体は harness-lab にある。場所は FACTORY_HOME、なければ .harness-lab/（CI が取り出す場所）か ../harness-lab を探す。
$ErrorActionPreference = "Stop"
$home_ = $null
foreach ($c in @($env:FACTORY_HOME, "$PSScriptRoot/.harness-lab", "$PSScriptRoot/../harness-lab")) {
  if ($c -and (Test-Path "$c/factory/cmd/factory")) { $home_ = (Resolve-Path $c).Path; break }
}
if (-not $home_) { Write-Error "工場の本体（harness-lab）が見つかりません。FACTORY_HOME に harness-lab を取り出した場所を入れてください" }
$bin = "$PSScriptRoot/.factory/bin/factory.exe"
Push-Location $home_
try { go build -o $bin ./factory/cmd/factory } finally { Pop-Location }
$env:FACTORY_HOME = $home_
& $bin @args
exit $LASTEXITCODE
