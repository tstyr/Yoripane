# Run from an extracted Windows release with normal user privileges.
param([string]$Site, [string]$Peer, [switch]$Startup)
$ErrorActionPreference = 'Stop'
$exe = Join-Path $PSScriptRoot 'YoripaneTray.exe'
if (!(Test-Path -LiteralPath $exe)) {throw 'Extract the release ZIP first.'}
if (!(Get-Command ffmpeg.exe -ErrorAction Ignore)) {throw 'Install a trusted FFmpeg build on PATH first.'}
if (!$Site) {$Site = Read-Host 'Trusted receiver origin (https://...)'}
if (!$Peer) {$Peer = Read-Host 'Tablet private IPv4 address'}
$Site = $Site.Trim().TrimEnd('/')
$Peer = $Peer.Trim()
if ($Site -notmatch '^https://[a-zA-Z0-9.-]+$') {throw 'Use an HTTPS origin without a path or port.'}
$addr = $null
if (![Net.IPAddress]::TryParse($Peer,[ref]$addr) -or $addr.ToString() -ne $Peer -or $Peer -notmatch '^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)') {throw 'Use a private IPv4 address.'}
$arguments = @('-resident','-site',$Site,'-peer',$Peer)
if ($Startup) {$arguments += '-startup'}
Start-Process -FilePath $exe -WorkingDirectory $PSScriptRoot -ArgumentList $arguments -WindowStyle Hidden
