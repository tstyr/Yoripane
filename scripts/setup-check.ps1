# Installs silently, checks the result, starts the app and removes it again.
# It changes drivers, firewall rules and displays. Use a disposable PC only.
# Windows asks a person to accept a new driver publisher. -AcceptPublisher
# answers that beforehand on the disposable PC. The installer never does this.
param([Parameter(Mandatory)][string]$Setup, [switch]$Disposable, [switch]$AcceptPublisher, [switch]$Device)
$ErrorActionPreference = 'Stop'
if (!$Disposable) { throw 'Pass -Disposable on a PC you can reset.' }
New-Item -ItemType Directory -Force scratch | Out-Null
$log = Join-Path (Resolve-Path scratch) 'setup.log'
$app = "$env:ProgramFiles\Yoripane"
function Assert($ok, $what) { if (!$ok) { throw "FAIL $what" }; Write-Output "PASS $what" }
if ($AcceptPublisher) {
  if ((Get-Content -Raw installer/Yoripane.iss) -notmatch 'Source: "(https://[^"]+Driver\.Only\.zip)".*?Hash: "([0-9a-f]{64})"') { throw 'Driver source missing' }
  $url, $hash = $Matches[1], $Matches[2]
  Invoke-WebRequest $url -OutFile scratch/driver.zip
  if ((Get-FileHash scratch/driver.zip).Hash -ne $hash) { throw 'Unexpected driver archive' }
  Expand-Archive scratch/driver.zip scratch/driver -Force
  $signature = Get-ChildItem scratch/driver -Recurse -Filter *.cat | Select-Object -First 1 | Get-AuthenticodeSignature
  Write-Output "Driver signature: $($signature.Status), $($signature.SignerCertificate.Subject)"
  if ($signature.Status -ne 'Valid') { throw 'Driver catalog is not trusted by Windows' }
  $store = [Security.Cryptography.X509Certificates.X509Store]::new('TrustedPublisher', 'LocalMachine')
  $store.Open('ReadWrite'); $store.Add($signature.SignerCertificate); $store.Close()
}
$p = Start-Process $Setup "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /LOG=`"$log`"" -PassThru
if (!$p.WaitForExit(150000)) {
  & "$PSScriptRoot\desktop-picture.ps1" scratch/setup-waiting.png
  throw 'Setup did not finish'
}
Get-Content $log | Select-String 'Step |Exception|fail' | ForEach-Object { $_.Line }
Assert ($p.ExitCode -eq 0) 'silent setup'
Assert ((Get-Content -Raw "$app\receiver.txt").Trim() -eq 'lan') 'easy mode is the default'
Assert (Test-Path "$app\tools\ffmpeg-9.1-essentials_build\bin\ffmpeg.exe") 'verified FFmpeg'
Assert (@(Get-PnpDevice -Class Display | Where-Object { $_.HardwareID -contains 'Root\MttVDD' }).Count -eq 1) 'virtual display adapter'
foreach ($r in @(@('Yoripane.Setup.WebRTC.UDP','UDP','48200-48209'), @('Yoripane.Setup.LAN.TCP','TCP','48199'))) {
  $rule = Get-NetFirewallRule -DisplayName $r[0]
  $port = $rule | Get-NetFirewallPortFilter
  $from = ($rule | Get-NetFirewallAddressFilter).RemoteAddress
  Assert ($port.Protocol -eq $r[1] -and $port.LocalPort -eq $r[2] -and $from -eq 'LocalSubnet' -and "$($rule.Profile)" -eq 'Private') $r[0]
}
Start-Process "$app\Yoripane.exe" '-resident -no-open'
try {
  $ip = (Get-NetIPConfiguration | Where-Object IPv4DefaultGateway | Select-Object -First 1).IPv4Address.IPAddress
  $page = $null
  for ($i = 0; $i -lt 20 -and !$page; $i++) {
    Start-Sleep -Milliseconds 500
    try { $page = Invoke-WebRequest "http://${ip}:48199/" -TimeoutSec 3 } catch { $reason = $_ }
  }
  if (!$page) { Write-Output $reason }
  Assert ($page -and $page.Content.Contains('data-lan="yes"')) 'installed app serves the receiver'
} finally { Get-Process Yoripane -ErrorAction SilentlyContinue | Stop-Process -Force }
& "$PSScriptRoot\..\scratch\Yoripane.exe" -list
if ($Device) {
  $env:YORIPANE_DEVICE = (Resolve-Path scratch/Yoripane.exe).Path
  go test -count=1 -v -run TestVirtualDisplayInput .
  Assert ($LASTEXITCODE -eq 0) 'touch and typing on the real virtual display'
}
Start-Sleep 1
$p = Start-Process "$app\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -PassThru
if (!$p.WaitForExit(120000)) { throw 'Uninstall did not finish' }
Start-Sleep 3
Assert (!(Get-NetFirewallRule -DisplayName 'Yoripane.Setup.*' -ErrorAction SilentlyContinue)) 'uninstall removes the firewall rules'
Assert (!(Test-Path "$app\Yoripane.exe")) 'uninstall removes the app'
