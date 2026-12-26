#Requires -Version 5.1
<#
.SYNOPSIS
  VICTORIA Windows release build (explicit entrypoint, native COM plugin,
  WiX MSI + Inno Setup EXE, Authenticode signing when a certificate is given).
.DESCRIPTION
  Runs on Windows (dev machine or windows-latest CI).
  Output: releases\windows\VICTORIA-Windows-v<VER>.msi and -Setup.exe
  Executable inside: victoria_windows.exe (Flutter project name).
.PARAMETER CertThumbprint
  Thumbprint of an Authenticode code-signing certificate in Cert:\CurrentUser\My
  (or LocalMachine\My). Omit to produce unsigned artifacts (verification then
  reports NOT SIGNED — never claimed as signed).
.PARAMETER TimestampUrl
  RFC3161 timestamp server. Defaults to DigiCert.
#>
param(
    [string]$CertThumbprint = "",
    [string]$TimestampUrl = "http://timestamp.digicert.com"
)
$ErrorActionPreference = "Stop"

$Version = (Get-Content "$PSScriptRoot\..\..\VERSION" -Raw).Trim()
$Root    = (Resolve-Path "$PSScriptRoot\..\..").Path
$AppDir  = "$Root\windows\src\flutter_app"
$Native  = "$Root\windows\src\native_dotnet"
$Release = "$Root\releases\windows"
$Staging = "$Release\staging"
$ExeName = "victoria_windows.exe"

function Invoke-Step([string]$Name, [scriptblock]$Body) {
    Write-Host "== $Name"
    & $Body
    if ($LASTEXITCODE -ne 0) {
        [Console]::Error.WriteLine("::error::{0} failed (exit {1})" -f $Name, $LASTEXITCODE)
        throw "Step failed: $Name (exit $LASTEXITCODE)"
    }
}

Invoke-Step "Flutter pub get" { Push-Location $AppDir; flutter pub get; Pop-Location }
Invoke-Step "Flutter analyze" { Push-Location $AppDir; flutter analyze --no-fatal-warnings; Pop-Location }
Invoke-Step "Shared Flutter widget tests" {
    Push-Location "$Root\shared\flutter_ui"
    flutter pub get
    if ($LASTEXITCODE -eq 0) { flutter test }
    Pop-Location
}

Invoke-Step "Build Windows app (explicit entrypoint)" {
    Push-Location $AppDir
    flutter build windows --release -t lib/main_windows.dart
    Pop-Location
}

Invoke-Step ".NET native tests" {
    Push-Location "$Root\windows\tests"
    dotnet test -c Release
    Pop-Location
}

Invoke-Step ".NET native library (COM hosting)" {
    Push-Location $Native
    dotnet publish -c Release -r win-x64 --self-contained false `
        -p:EnableComHosting=true -o "$Staging\native"
    Pop-Location
}

Invoke-Step "Stage release payload" {
    $Bundle = "$AppDir\build\windows\x64\runner\Release"
    if (-not (Test-Path "$Bundle\$ExeName")) { throw "Expected exe not found: $Bundle\$ExeName" }
    New-Item -ItemType Directory -Force -Path $Staging | Out-Null
    Copy-Item "$Bundle\*" $Staging -Recurse -Force
    Copy-Item "$Staging\native\*" $Staging -Recurse -Force
    # Register COM server in-place (per-user registration used by the build).
    $ComHost = "$Staging\Victoria.WindowsNative.comhost.dll"
    if (Test-Path $ComHost) {
        & regsvr32 /s $ComHost
    } else {
        Write-Warning "comhost DLL not found in publish output; COM service will report unavailable"
    }
}

if ($CertThumbprint) {
    Invoke-Step "Sign payload binaries (Authenticode)" {
        $signtool = Get-Command signtool.exe -ErrorAction SilentlyContinue
        if (-not $signtool) { throw "signtool.exe not found (Windows SDK)" }
        Get-ChildItem $Staging -Recurse -Include *.exe, *.dll | ForEach-Object {
            & signtool sign /fd SHA256 /a /t $TimestampUrl /sha1 $CertThumbprint $_.FullName
            if ($LASTEXITCODE -ne 0) { throw "signtool failed for $($_.FullName)" }
        }
    }
} else {
    Write-Warning "No -CertThumbprint given: artifacts will be UNSIGNED"
}

Invoke-Step "Build MSI (WiX)" {
    New-Item -ItemType Directory -Force -Path $Release | Out-Null
    $Msi = "$Release\VICTORIA-Windows-v$Version.msi"
    wix build "$Root\windows\installer\Victoria.wxs" -dVersion=$Version -o $Msi
    if (-not (Test-Path $Msi)) { throw "MSI was not produced" }
    $hex = [System.IO.File]::ReadAllBytes($Msi)[0..1]
    if (-not ($hex[0] -eq 0xD0 -and $hex[1] -eq 0xCF)) {
        throw "MSI magic bytes invalid — not a genuine MSI file"
    }
}

Invoke-Step "Build Setup.exe (Inno Setup)" {
    $issCmd = Get-Command iscc.exe -ErrorAction SilentlyContinue
    $issPath = if ($issCmd) { $issCmd.Source } else {
        @("${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
          "$env:ProgramFiles\Inno Setup 6\ISCC.exe") |
        Where-Object { Test-Path $_ } | Select-Object -First 1
    }
    if (-not $issPath) { throw "iscc.exe not found (Inno Setup)" }
    & $issPath "/DMyAppVersion=$Version" "$Root\windows\installer\Victoria.iss"
    $Setup = "$Release\VICTORIA-Windows-v$Version-Setup.exe"
    if (-not (Test-Path $Setup)) { throw "Setup.exe was not produced" }
    if ((Get-Item $Setup).Length -lt 1048576) {
        throw "Setup.exe is suspiciously small — build likely incomplete"
    }
}

if ($CertThumbprint) {
    Invoke-Step "Sign installers" {
        & signtool sign /fd SHA256 /a /t $TimestampUrl /sha1 $CertThumbprint `
            "$Release\VICTORIA-Windows-v$Version.msi" `
            "$Release\VICTORIA-Windows-v$Version-Setup.exe"
        & signtool verify /pa /v "$Release\VICTORIA-Windows-v$Version-Setup.exe"
    }
}

Write-Host "DONE: releases\windows\VICTORIA-Windows-v$Version.msi / VICTORIA-Windows-v$Version-Setup.exe"
