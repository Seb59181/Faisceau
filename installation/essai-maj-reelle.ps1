# Après publication : une ancienne version réelle doit passer seule à la nouvelle, depuis GitHub, avec le vrai Edge.
param([string]$Ancienne, [string]$Version)
$ErrorActionPreference = 'Stop'
$d = Join-Path $env:TEMP 'maj-reelle'; New-Item $d -ItemType Directory -Force | Out-Null
Start-Sleep 45 # GitHub met un moment à désigner la nouvelle version
Invoke-WebRequest "https://github.com/Seb59181/Faisceau/releases/download/v$Ancienne/Faisceau.exe" -OutFile "$d\Faisceau.exe"
Start-Process "$d\Faisceau.exe"
$v = $null
foreach ($i in 1..90) { Start-Sleep 1; try { $v = (Invoke-RestMethod 'http://127.0.0.1:47815/api/version' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 3).v } catch { $v = $null }; if ($v -eq $Version) { break } }
if ($v -ne $Version) { throw "La mise à jour réelle $Ancienne -> $Version n'a pas eu lieu (en service : $v)" }
Start-Sleep 20
$v = $null; foreach ($i in 1..25) { try { $v = (Invoke-RestMethod 'http://127.0.0.1:47815/api/version' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 3).v; break } catch { Start-Sleep 1 } }
if ($v -ne $Version) { throw 'Faisceau ne répond plus après la mise à jour.' }
Write-Host "OK : mise à jour réelle $Ancienne -> $v, toujours en service 20 s après"
Get-Process msedge, Faisceau -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
exit 0
