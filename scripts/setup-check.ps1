# Installs silently, checks the result, starts the app and removes it again.
# It changes drivers, firewall rules and displays. Use a disposable PC only.
param([Parameter(Mandatory)][string]$Setup, [switch]$Disposable)
$ErrorActionPreference = 'Stop'
if (!$Disposable) { throw 'Pass -Disposable on a PC you can reset.' }
New-Item -ItemType Directory -Force scratch | Out-Null
$log = Join-Path (Resolve-Path scratch) 'setup.log'
$app = "$env:ProgramFiles\Yoripane"
function Assert($ok, $what) { if (!$ok) { throw "FAIL $what" }; Write-Output "PASS $what" }
$p = Start-Process $Setup "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /LOG=`"$log`"" -PassThru
if (!$p.WaitForExit(300000)) { throw 'Setup did not finish' }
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
Start-Sleep 1
$p = Start-Process "$app\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -PassThru
if (!$p.WaitForExit(120000)) { throw 'Uninstall did not finish' }
Start-Sleep 3
Assert (!(Get-NetFirewallRule -DisplayName 'Yoripane.Setup.*' -ErrorAction SilentlyContinue)) 'uninstall removes the firewall rules'
Assert (!(Test-Path "$app\Yoripane.exe")) 'uninstall removes the app'
