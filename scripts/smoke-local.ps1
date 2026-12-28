param(
  [string]$Exe = ".\dist\windows-amd64\ph5ve.exe",
  [int]$AdminPort = 18080,
  [int]$DnsPort = 5353,
  [int]$HttpsPort = 8443
)
$ErrorActionPreference = "Stop"
if (-not (Test-Path $Exe)) { Write-Error "Exe not found: $Exe"; exit 2 }
$proc = $null
try {
  $args = @("-dns-port", "$DnsPort", "-https-port", "$HttpsPort", "-http-port", "0", "-admin-port", "$AdminPort", "-proxy-port", "18088")
  $proc = Start-Process -FilePath $Exe -ArgumentList $args -PassThru -WindowStyle Hidden
  $ok = $false
  for ($i = 0; $i -lt 40; $i++) {
    Start-Sleep -Milliseconds 500
    try {
      $status = Invoke-RestMethod -Uri "http://127.0.0.1:$AdminPort/api/status" -TimeoutSec 2
      $payloads = Invoke-RestMethod -Uri "http://127.0.0.1:$AdminPort/api/payloads" -TimeoutSec 2
      if ($status.app -eq "Ph5ve" -and $null -ne $payloads.total) {
        Write-Host "PASS smoke-local: status.app=$($status.app) payloads.total=$($payloads.total) admin=127.0.0.1:$AdminPort"
        $ok = $true
        break
      }
    } catch { }
  }
  if (-not $ok) { Write-Error "FAIL smoke-local: panel did not answer on 127.0.0.1:$AdminPort"; exit 1 }
} finally {
  if ($proc -and -not $proc.HasExited) { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue }
}
