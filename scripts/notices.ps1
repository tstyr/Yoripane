$ErrorActionPreference = 'Stop'
$modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' . | Sort-Object -Unique
if ($LASTEXITCODE -or !$modules) { throw 'Cannot resolve Go dependencies' }
$lines = @("Go runtime", (Get-Content -Raw (Join-Path (go env GOROOT) LICENSE)))
foreach ($module in $modules) {
  $name, $directory = $module.Split(' ',2)
  $license = Get-ChildItem -LiteralPath $directory -File -Filter 'LICENSE*' | Select-Object -First 1
  if (!$license) { throw "Missing license for $name" }
  $body = Get-Content -Raw $license.FullName
  if ($body -notmatch 'Permission is hereby granted|Redistribution and use in source and binary forms') {
    throw "Review license for $name"
  }
  $lines += @($name,$body.TrimEnd(),'')
}
$lines | Set-Content -Encoding utf8NoBOM scratch/THIRD-PARTY.txt
