# 工場ツールの呼び出し口（Windows PowerShell / pwsh）
$ErrorActionPreference = "Stop"
$here = $PSScriptRoot
dotnet build "$here/tools/Factory" -nologo -v q -o "$here/.factory/bin" | Out-Null
dotnet "$here/.factory/bin/Factory.dll" @args
exit $LASTEXITCODE
