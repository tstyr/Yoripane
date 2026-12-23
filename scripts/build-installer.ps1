param([string]$Compiler)
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if (!$Compiler) {
  $Compiler = @("$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe","$env:ProgramFiles\Inno Setup 6\ISCC.exe","${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe") |
    Where-Object {Test-Path -LiteralPath $_} | Select-Object -First 1
}
if (!$Compiler) {throw 'Install Inno Setup 6.5 or newer with the Japanese language file.'}
New-Item -ItemType Directory -Force scratch | Out-Null
$env:CGO_ENABLED='0'
$env:GOARCH='amd64'
go build -trimpath -ldflags="-H=windowsgui" -o scratch/YoripaneInstalled.exe .
if ($LASTEXITCODE) {throw 'Windows build failed'}
./scripts/notices.ps1
& $Compiler /Q installer/Yoripane.iss
if ($LASTEXITCODE) {throw 'Installer compilation failed'}
# The version lives in one place. Publish the checksum next to the installer.
if ((Get-Content -Raw installer/Yoripane.iss) -notmatch '#define Version "([^"]+)"') {throw 'Installer version missing'}
$setup = "Yoripane-$($Matches[1])-Setup-x64.exe"
$hash = (Get-FileHash "scratch/$setup" -Algorithm SHA256).Hash.ToLower()
"$hash  $setup" | Set-Content -Encoding ascii "scratch/$setup.sha256"
Write-Output "$hash  $setup"
