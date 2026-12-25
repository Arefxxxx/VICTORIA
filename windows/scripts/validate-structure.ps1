# Validates the Windows platform directory layout. Exit 1 on any problem.
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$required = @('windows\src','windows\src\flutter_app','windows\src\native_dotnet','windows\assets','windows\installer','windows\scripts','windows\tests','shared\flutter_ui','shared\rust_core',
              'shared\core','shared\models','shared\interfaces','docs',
              'releases\windows', '.github\workflows\build-windows.yml')
$missing = @()
foreach ($r in $required) { if (-not (Test-Path (Join-Path $root $r))) { $missing += $r } }
if ($missing.Count -gt 0) { Write-Error ("Missing: " + ($missing -join ', ')); exit 1 }
Write-Host 'Windows structure OK'
