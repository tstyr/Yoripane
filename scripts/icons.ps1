# Rasterize the two panes of the in-app mark for iPadOS and the Windows tray.
Add-Type -AssemblyName System.Drawing
foreach ($size in 180,192,512) {
  $bitmap=[Drawing.Bitmap]::new($size,$size)
  $g=[Drawing.Graphics]::FromImage($bitmap)
  $g.SmoothingMode='AntiAlias'
  $g.ScaleTransform(($size / 100),($size / 100))
  $g.Clear([Drawing.ColorTranslator]::FromHtml('#123b3b'))
  foreach ($pane in @(@(15,24,49,43,'#f6f8f2'),@(40,38,47,42,'#123b3b'),@(45,43,37,32,'#67dec2'))) {
    $x,$y,$w,$h,$color=$pane
    $path=[Drawing.Drawing2D.GraphicsPath]::new()
    $path.AddArc($x,$y,16,16,180,90)
    $path.AddArc(($x+$w-16),$y,16,16,270,90)
    $path.AddArc(($x+$w-16),($y+$h-16),16,16,0,90)
    $path.AddArc($x,($y+$h-16),16,16,90,90)
    $path.CloseFigure()
    $brush=[Drawing.SolidBrush]::new([Drawing.ColorTranslator]::FromHtml($color))
    $g.FillPath($brush,$path)
    $brush.Dispose()
    $path.Dispose()
  }
  $bitmap.Save((Join-Path $PSScriptRoot "../web/icon-$size.png"),[Drawing.Imaging.ImageFormat]::Png)
  $g.Dispose()
  $bitmap.Dispose()
}
