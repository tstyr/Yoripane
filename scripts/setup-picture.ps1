# Opens the installer on a disposable desktop, saves pictures of its first
# pages and closes it before anything is installed.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force scratch | Out-Null
$shell = New-Object -ComObject WScript.Shell
$p = Start-Process $Setup '/LANG=japanese' -PassThru
try {
  $window = $null
  for ($i = 0; $i -lt 40 -and !$window; $i++) {
    Start-Sleep -Milliseconds 500
    $window = Get-Process | Where-Object { $_.Path -like "*\is-*.tmp\*" -and $_.MainWindowHandle -ne 0 } | Select-Object -First 1
  }
  if (!$window) { throw 'Installer window did not open' }
  foreach ($page in 1..3) {
    Start-Sleep -Milliseconds 800
    & "$PSScriptRoot\desktop-picture.ps1" "scratch/setup-$page.png"
    [void]$shell.AppActivate($window.Id)
    $shell.SendKeys('%n')
  }
} finally {
  if ($window) { Stop-Process -Id $window.Id -Force -ErrorAction SilentlyContinue }
  Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
}
