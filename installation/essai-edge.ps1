# Essai avec le vrai Edge, déjà actif sur le même profil : la fenêtre doit rester servie.
param([string]$Exe, [switch]$Attendu)
$prof = Join-Path $env:LOCALAPPDATA 'Faisceau\fenetre'
$edge = @("${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe", "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $edge) { Write-Host 'Edge absent : essai ignoré.'; exit 0 }
function Servi { try { (Invoke-WebRequest 'http://127.0.0.1:47815/api/ping' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 3).StatusCode -eq 200 } catch { $false } }
function Fermer { Get-CimInstance Win32_Process -Filter "Name='msedge.exe'" | Where-Object { $_.CommandLine -like '*Faisceau*fenetre*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue } }
Start-Process $edge -ArgumentList "--user-data-dir=`"$prof`"", '--no-first-run', '--no-default-browser-check', 'about:blank'
Start-Sleep 8
$p = Start-Process $Exe -PassThru
Start-Sleep 25
$fini = $p.HasExited; $ok = -not $fini
Write-Host "$Exe : programme arrêté = $fini, en service = $(Servi)"
Fermer
if ($ok) { if (-not $p.WaitForExit(90000)) { $p.Kill(); if ($Attendu) { throw 'Le programme ne s''arrête pas après la fermeture de la fenêtre.' } } else { Write-Host 'Arrêt propre après fermeture de la fenêtre.' } }
if ($Attendu -and -not $ok) { throw 'La fenêtre ne serait plus servie.' }
exit 0
