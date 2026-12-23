# Saves the primary screen. Use only on a disposable desktop without private content.
param([Parameter(Mandatory)][string]$Path)
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$area = [Windows.Forms.Screen]::PrimaryScreen.Bounds
$image = [Drawing.Bitmap]::new($area.Width, $area.Height)
$g = [Drawing.Graphics]::FromImage($image)
$g.CopyFromScreen($area.Location, [Drawing.Point]::Empty, $area.Size)
$image.Save((Join-Path (Get-Location) $Path))
$g.Dispose(); $image.Dispose()
