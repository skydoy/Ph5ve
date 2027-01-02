#requires -Version 5.1
<#
  Ph5ve - build the Windows GUI installer (Inno Setup 6).
  Run build.ps1 first so dist\windows-amd64\ has ph5ve.exe + ph5ve-tray.exe.

  Usage:
    .\build\package.ps1 -Version 0.2.1
  Needs Inno Setup 6 (winget install JRSoftware.InnoSetup).
#>
param([string]$Version = '0.0.0')
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$win  = Join-Path $root 'dist\windows-amd64'
foreach ($f in @('ph5ve.exe', 'ph5ve-tray.exe')) {
    if (-not (Test-Path (Join-Path $win $f))) {
        throw "Missing $f in $win. Run build\build.ps1 -Version $Version first."
    }
}

$iss  = Join-Path $PSScriptRoot 'installer\windows\ph5ve.iss'
# winget installs Inno per-user by default, choco/the .exe installer per-machine.
$isccCandidates = @(
    (Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'),
    (Join-Path $env:ProgramFiles 'Inno Setup 6\ISCC.exe'),
    (Join-Path $env:LOCALAPPDATA 'Programs\Inno Setup 6\ISCC.exe')
)
$iscc = $isccCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $iscc) {
    throw "Inno Setup 6 not found. Install it: winget install JRSoftware.InnoSetup"
}

& $iscc "/DMyAppVersion=$Version" $iss
if ($LASTEXITCODE -ne 0) { throw "ISCC failed ($LASTEXITCODE)" }
Write-Host "[+] Installer: dist\installers\Ph5ve-Setup-$Version.exe"
