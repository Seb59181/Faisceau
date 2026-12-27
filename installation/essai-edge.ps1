# Jusqu'à la 3.10, Faisceau s'ouvrait dans Edge : au premier lancement, la page doit passer seule dans la fenêtre Faisceau.
param([string]$Exe)
$ErrorActionPreference = 'Stop'
$d = Join-Path $env:LOCALAPPDATA 'Faisceau'; $cfg = "$d\lanceur.json"; $prof = "$d\fenetre"
$edge = @("${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe", "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $edge) { Write-Host 'Edge absent : essai ignoré.'; exit 0 }
$avant = if (Test-Path $cfg) { Get-Content $cfg -Raw } else { $null }
New-Item "$prof\Default" -ItemType Directory -Force | Out-Null
'{"native":false,"noUpdate":true}' | Set-Content $cfg -Encoding utf8NoBOM
Start-Process $Exe
$r = $null
foreach ($i in 1..90) { Start-Sleep 1; try { $r = Invoke-RestMethod 'http://127.0.0.1:47815/api/info' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 3 } catch { $r = $null }; if ($r.fenetreFaisceau) { break } }
if (-not $r.fenetreFaisceau) { throw 'Faisceau est resté dans Edge.' }
Start-Sleep 6
if (Test-Path "$d\transfert.json") { throw 'Le transfert des projets n''est pas terminé.' }
if (-not (Get-Content $cfg -Raw | ConvertFrom-Json).native) { throw 'Le choix de la fenêtre n''est pas retenu.' }
Write-Host "Passage d'Edge à la fenêtre Faisceau : OK après $i s"
$p = Get-Process | Where-Object { $_.MainWindowTitle -eq 'Faisceau' } | Select-Object -First 1
$t = Get-Date; $p.CloseMainWindow() | Out-Null
if (-not $p.WaitForExit(15000)) { $p.Kill(); throw 'La fenêtre ne se ferme pas.' }
Write-Host ("Fermeture par la page en {0:N1} s" -f ((Get-Date) - $t).TotalSeconds)
Get-CimInstance Win32_Process -Filter "Name='msedge.exe'" | Where-Object { $_.CommandLine -like '*Faisceau*fenetre*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
Remove-Item $prof -Recurse -Force -ErrorAction SilentlyContinue
if ($avant) { $avant | Set-Content $cfg -Encoding utf8NoBOM } else { Remove-Item $cfg }
exit 0
