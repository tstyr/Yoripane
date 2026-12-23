# Opens the installer on a disposable desktop, saves pictures of its first
# pages and closes it before anything is installed.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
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
    $area = [Windows.Forms.Screen]::PrimaryScreen.Bounds
    $image = [Drawing.Bitmap]::new($area.Width, $area.Height)
    $g = [Drawing.Graphics]::FromImage($image)
    $g.CopyFromScreen($area.Location, [Drawing.Point]::Empty, $area.Size)
    $image.Save((Join-Path (Resolve-Path scratch) "setup-$page.png"))
    $g.Dispose(); $image.Dispose()
    [void]$shell.AppActivate($window.Id)
    $shell.SendKeys('%n')
  }
} finally {
  if ($window) { Stop-Process -Id $window.Id -Force -ErrorAction SilentlyContinue }
  Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
}
