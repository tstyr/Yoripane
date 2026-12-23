# Run with PowerShell 7 on the Windows host during a live hardware check.
param([string]$HostPath='.\scratch\Yoripane.exe',[ValidateRange(5,600)][int]$Seconds=120)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition 'using System.Runtime.InteropServices;public static class YoriDpi{[DllImport("user32.dll")] public static extern System.IntPtr SetThreadDpiAwarenessContext(System.IntPtr value);}'
[void][YoriDpi]::SetThreadDpiAwarenessContext([IntPtr](-4))
$info=& $HostPath -list
$targets=@($info | Where-Object {$_ -match '^\\\\\.\\DISPLAY\d+ active=true MTT=true '})
if($targets.Count -ne 1){throw 'Expected one active MTT target'}
$name=$targets[0].Split(' ')[0]
$screen=[System.Windows.Forms.Screen]::AllScreens | Where-Object {$_.DeviceName -eq $name -and !$_.Primary}
if(!$screen){throw 'no screen'}
$form=[Windows.Forms.Form]::new()
$form.Text='Yoripane · Display check'
$form.StartPosition='Manual'
$form.ClientSize=[Drawing.Size]::new(680,370)
$form.Location=[Drawing.Point]::new(($screen.Bounds.Left+110),($screen.Bounds.Top+130))
$form.BackColor=[Drawing.ColorTranslator]::FromHtml('#103837')
$form.ForeColor=[Drawing.Color]::White
$head=[Windows.Forms.Label]::new()
$head.SetBounds(38,32,620,50)
$head.Font=[Drawing.Font]::new('Segoe UI',24,[Drawing.FontStyle]::Bold)
$head.Text='Yoripane   /   02'
$form.Controls.Add($head)
$label=[Windows.Forms.Label]::new()
$label.SetBounds(42,100,600,60)
$label.Font=[Drawing.Font]::new('Yu Gothic UI',19)
$label.Text="Virtual display   ·   $($screen.Bounds.Width) × $($screen.Bounds.Height)"
$form.Controls.Add($label)
$line=[Windows.Forms.Panel]::new()
$line.SetBounds(42,179,596,8)
$line.BackColor=[Drawing.ColorTranslator]::FromHtml('#42736a')
$form.Controls.Add($line)
$ball=[Windows.Forms.Panel]::new()
$ball.SetBounds(42,169,68,28)
$ball.BackColor=[Drawing.ColorTranslator]::FromHtml('#81e6ba')
$form.Controls.Add($ball)
$ball.BringToFront()
$time=[Windows.Forms.Label]::new()
$time.Font=[Drawing.Font]::new('Consolas',25)
$time.SetBounds(36,252,335,64)
$form.Controls.Add($time)
$btn=[Windows.Forms.Button]::new()
$btn.SetBounds(410,246,222,70)
$btn.Font=[Drawing.Font]::new('Segoe UI',16)
$btn.Text='Tap to test'
$btn.Add_Click({$btn.Text='Tap received';$btn.ForeColor=[Drawing.Color]::Aquamarine;Write-Host 'Click received'})
$form.Controls.Add($btn)
$watch=[Diagnostics.Stopwatch]::StartNew()
$timer=[Windows.Forms.Timer]::new()
$timer.Interval=33
$timer.Add_Tick({
 if($watch.Elapsed.TotalSeconds -gt $Seconds -or [Windows.Forms.Screen]::FromControl($form).DeviceName -ne $name){$form.Close();return}
 $ball.Left=[int](306-264*[Math]::Cos($watch.Elapsed.TotalSeconds*2))
 $time.Text=$watch.Elapsed.ToString('mm\:ss\.ff')
})
$timer.Start()
[Windows.Forms.Application]::Run($form)
$timer.Dispose();$form.Dispose()
