# A window with one text box on the virtual display. It reports clicks, text and
# the pointer to scratch/device.json. It never injects input.
param([int]$Seconds = 60)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$screen = [Windows.Forms.Screen]::AllScreens | Where-Object { !$_.Primary } | Select-Object -First 1
if (!$screen) { throw 'No virtual display' }
$form = [Windows.Forms.Form]::new()
$form.FormBorderStyle = 'None'
$form.StartPosition = 'Manual'
$form.Bounds = $screen.Bounds
$form.TopMost = $true
$box = [Windows.Forms.TextBox]::new()
$box.Multiline = $true
$box.Dock = 'Fill'
$box.Font = [Drawing.Font]::new('Yu Gothic UI', 40)
$form.Controls.Add($box)
$script:clicks = 0
$box.Add_MouseUp({ $script:clicks++ })
$watch = [Diagnostics.Stopwatch]::StartNew()
$timer = [Windows.Forms.Timer]::new()
$timer.Interval = 50
$timer.Add_Tick({
  if ($watch.Elapsed.TotalSeconds -gt $Seconds) { $form.Close(); return }
  $p = [Windows.Forms.Cursor]::Position
  $state = @{ clicks = $script:clicks; text = $box.Text; x = $p.X; y = $p.Y } | ConvertTo-Json -Compress
  [IO.File]::WriteAllText("$PWD\scratch\device.tmp", $state)
  [IO.File]::Move("$PWD\scratch\device.tmp", "$PWD\scratch\device.json", $true)
})
$form.Add_Shown({ [Windows.Forms.Cursor]::Position = [Drawing.Point]::new(200, 200); $timer.Start() })
[Windows.Forms.Application]::Run($form)
