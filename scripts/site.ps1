$ErrorActionPreference='Stop'
$target=Join-Path $PSScriptRoot '../scratch/site'
New-Item -ItemType Directory -Path $target -Force | Out-Null
$names=@("index.html","client.js","style.css","pair.js","app.webmanifest","sw.js","icon-180.png","icon-192.png","icon-512.png","_headers")
foreach($name in $names){
  Copy-Item -LiteralPath (Join-Path $PSScriptRoot "../web/$name") -Destination $target -Force
}
Copy-Item -LiteralPath "$PSScriptRoot/../node_modules/jsqr/dist/jsQR.js" -Destination $target -Force
Copy-Item -LiteralPath "$PSScriptRoot/../node_modules/jsqr/LICENSE" -Destination "$target/jsQR-LICENSE.txt" -Force
$names+=@('jsQR.js','jsQR-LICENSE.txt')
foreach($item in Get-ChildItem -LiteralPath $target -Force){
  if($item.Name -notin $names){throw 'Unexpected site file. Inspect scratch/site before publishing.'}
}
$index=Join-Path $target 'index.html'
$markup=(Get-Content -LiteralPath $index -Raw).Replace('<html lang="en">','<html lang="ja" data-hosted="yes">')
if(!$markup.Contains('data-hosted="yes"')){throw 'Hosted page not configured'}
Set-Content -LiteralPath $index -Value $markup -Encoding utf8NoBOM
