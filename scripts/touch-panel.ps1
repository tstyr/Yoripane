# Run from PowerShell 7 while a virtual display is connected.
param([string]$HostPath = '.\scratch\Yoripane.exe', [ValidateRange(5,600)][int]$Seconds = 180)
$ErrorActionPreference = 'Stop'
$targets = @(& $HostPath -list | Where-Object { $_ -match '^\\\\\.\\DISPLAY\d+ active=true MTT=true ' })
if ($targets.Count -ne 1) { throw 'Expected one active MTT target' }
Add-Type -AssemblyName System.Windows.Forms
$libs = @('System.Windows.Forms','System.Drawing.Primitives','System.Drawing.Common','System.ComponentModel.Primitives','System.Windows.Forms.Primitives','System.ComponentModel.TypeConverter','System.Console','System.Collections')
if (Test-Path (Join-Path $PSHOME 'System.Private.Windows.Core.dll')) { $libs += 'System.Private.Windows.Core' }
Add-Type -ReferencedAssemblies $libs -Path (Join-Path $PSScriptRoot 'TouchPanel.cs')
[TouchPanel]::Open($targets[0].Split(' ')[0],$Seconds)

