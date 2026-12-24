#requires -Version 5.1
<#
  Ph5ve - script de build (Windows PowerShell 5.1+)
  -----------------------------------------------------------------------------
  1. Copia o site HenKatio (..\JB-Henkatio\V1.0) e o certificado TLS para
     core\internal\webroot\assets (embutido no binário com go:embed).
  2. Compila o core (Go) para os alvos pedidos.

  Uso:
    .\build\build.ps1                       # Windows amd64
    .\build\build.ps1 -Targets all         # todas as plataformas
    .\build\build.ps1 -Version 0.1.0 -Targets windows-amd64,linux-amd64

  O Go pode ser indicado com -Go ou com a variável GO (caminho completo do go.exe);
  caso contrário é procurado no PATH.
#>
param(
    [string]$Version = '0.1.0',
    [string[]]$Targets = @('windows-amd64'),
    [string]$Go = ''
)

$ErrorActionPreference = 'Stop'

$root     = Split-Path -Parent $PSScriptRoot
$core     = Join-Path $root 'core'
$testkit  = Split-Path -Parent $root
$jbSrc    = Join-Path $testkit 'JB-Henkatio\V1.0'
$assets   = Join-Path $core 'internal\webroot\assets'
$jbDest   = Join-Path $assets 'jb'
$tlsDest  = Join-Path $assets 'tls'
$dist     = Join-Path $root 'dist'

# --- Locate Go -------------------------------------------------------------
$goExe = $Go
if (-not $goExe) { $goExe = $env:GO }
if (-not $goExe) {
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) { $goExe = $cmd.Source }
}
if (-not $goExe -or -not (Test-Path $goExe)) {
    throw 'Go não encontrado. Instala o Go (https://go.dev/dl/) ou indica o caminho com -Go C:\caminho\go.exe'
}
Write-Host "[*] Go: $goExe"

# --- 1. Assets -------------------------------------------------------------
if (-not (Test-Path $jbSrc)) {
    throw "Pasta do jailbreak não encontrada: $jbSrc"
}
if (-not (Test-Path (Join-Path $jbSrc 'index.html')) -or
    -not (Test-Path (Join-Path $jbSrc 'elfldr.elf')) -or
    -not (Test-Path (Join-Path $jbSrc 'cert.pem')) -or
    -not (Test-Path (Join-Path $jbSrc 'key.pem'))) {
    throw "Faltam ficheiros em $jbSrc (index.html, elfldr.elf, cert.pem, key.pem)"
}

if (Test-Path $jbDest) { Remove-Item -Recurse -Force $jbDest }
if (Test-Path $tlsDest) { Remove-Item -Recurse -Force $tlsDest }
New-Item -ItemType Directory -Force -Path $jbDest, $tlsDest | Out-Null

$skipNames = @('README.md', 'serve.py', 'install-service.ps1', 'run-forever.ps1', 'start.ps1')
$copied = 0
Get-ChildItem -Path $jbSrc -Recurse -File | ForEach-Object {
    $rel = $_.FullName.Substring($jbSrc.Length).TrimStart('\')
    if ($_.Extension -in @('.pem', '.zip')) { return }
    if ($skipNames -contains $_.Name) { return }
    if ($rel -match '(^|\\)logs\\') { return }
    $dest = Join-Path $jbDest $rel
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $dest) | Out-Null
    Copy-Item -LiteralPath $_.FullName -Destination $dest -Force
    $copied++
}
Copy-Item -LiteralPath (Join-Path $jbSrc 'cert.pem') -Destination (Join-Path $tlsDest 'cert.pem') -Force
Copy-Item -LiteralPath (Join-Path $jbSrc 'key.pem')  -Destination (Join-Path $tlsDest 'key.pem')  -Force
Write-Host "[*] Assets copiados: $copied ficheiros do site + cert.pem/key.pem"

foreach ($required in @('index.html', 'styles.css', 'elfldr.elf', 'src\main.js')) {
    if (-not (Test-Path (Join-Path $jbDest $required))) {
        throw "Asset obrigatório em falta depois da cópia: $required"
    }
}

# --- 2. Build --------------------------------------------------------------
function Resolve-Targets([string[]]$names) {
    if ($names -contains 'all') {
        return @('windows-amd64', 'linux-amd64', 'linux-arm64', 'linux-arm',
                 'darwin-amd64', 'darwin-arm64', 'android-arm64', 'android-arm', 'android-amd64')
    }
    return $names
}

$targetMap = @{
    'windows-amd64' = @{ GOOS = 'windows'; GOARCH = 'amd64'; Out = 'dist\windows-amd64\ph5ve.exe' }
    'linux-amd64'   = @{ GOOS = 'linux';   GOARCH = 'amd64'; Out = 'dist\linux-amd64\ph5ve' }
    'linux-arm64'   = @{ GOOS = 'linux';   GOARCH = 'arm64'; Out = 'dist\linux-arm64\ph5ve' }
    'linux-arm'     = @{ GOOS = 'linux';   GOARCH = 'arm';   Out = 'dist\linux-arm\ph5ve' }
    'darwin-amd64'  = @{ GOOS = 'darwin';  GOARCH = 'amd64'; Out = 'dist\darwin-amd64\ph5ve' }
    'darwin-arm64'  = @{ GOOS = 'darwin';  GOARCH = 'arm64'; Out = 'dist\darwin-arm64\ph5ve' }
    'android-arm64' = @{ GOOS = 'linux';   GOARCH = 'arm64'; Out = 'platform\android\app\src\main\jniLibs\arm64-v8a\libph5ve.so' }
    'android-arm'   = @{ GOOS = 'linux';   GOARCH = 'arm';   Out = 'platform\android\app\src\main\jniLibs\armeabi-v7a\libph5ve.so' }
    'android-amd64' = @{ GOOS = 'linux';   GOARCH = 'amd64'; Out = 'platform\android\app\src\main\jniLibs\x86_64\libph5ve.so' }
}

Push-Location $core
try {
    $oldGOOS = $env:GOOS; $oldGOARCH = $env:GOARCH; $oldCGO = $env:CGO_ENABLED
    $env:CGO_ENABLED = '0'
    foreach ($name in (Resolve-Targets $Targets)) {
        if (-not $targetMap.ContainsKey($name)) { throw "Alvo desconhecido: $name" }
        $t = $targetMap[$name]
        $out = Join-Path $root $t.Out
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $out) | Out-Null
        $env:GOOS = $t.GOOS
        $env:GOARCH = $t.GOARCH
        $ldflags = "-s -w -X main.version=$Version"
        Write-Host "[*] A compilar $name -> $($t.Out)"
        & $goExe build -trimpath -ldflags $ldflags -o $out .
        if ($LASTEXITCODE -ne 0) { throw "go build falhou para $name" }
        $size = (Get-Item $out).Length
        Write-Host ("    OK ({0:N0} bytes)" -f $size)
    }
    $env:GOOS = $oldGOOS; $env:GOARCH = $oldGOARCH; $env:CGO_ENABLED = $oldCGO
} finally {
    Pop-Location
}

# --- 3. Copiar ficheiros de apoio para a distribuição Windows -------------
if ($Targets -contains 'all' -or $Targets -contains 'windows-amd64') {
    $winDist = Join-Path $dist 'windows-amd64'
    New-Item -ItemType Directory -Force -Path $winDist | Out-Null
    Copy-Item -Path (Join-Path $root 'platform\windows\*') -Destination $winDist -Recurse -Force
    Write-Host "[*] Distribuição Windows em $winDist"
}

Write-Host "[+] Build concluído (versão $Version)."
