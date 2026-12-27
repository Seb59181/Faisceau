# Essai de la fenêtre Faisceau (WebView2) : ouverture, transfert des projets, fermeture, avertissement pendant un travail.
param([string]$Exe, [string]$ExeEssai)  # la version publiée, puis la même avec le port de débogage
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type 'using System;using System.Runtime.InteropServices;public class U{[DllImport("user32.dll")]public static extern IntPtr FindWindow(string c,string t);[DllImport("user32.dll")]public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);[DllImport("user32.dll")]public static extern int GetDlgCtrlID(IntPtr h);}'
function Photo($f) { $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds; $i = New-Object System.Drawing.Bitmap $b.Width, $b.Height; $g = [System.Drawing.Graphics]::FromImage($i); try { $g.CopyFromScreen(0, 0, 0, 0, $i.Size); $i.Save("$PWD\$f") } catch { Write-Host "capture d'écran impossible" } }
$d = Join-Path $env:LOCALAPPDATA 'Faisceau'; New-Item $d -ItemType Directory -Force | Out-Null
$cfg = "$d\lanceur.json"; $avant = if (Test-Path $cfg) { Get-Content $cfg -Raw } else { $null }
'{"native":true,"noUpdate":true}' | Set-Content $cfg -Encoding utf8NoBOM
'{"ls":{"faisceau.essai":"ok","faisceau.tour":"1"},"db":{"bedref":"photo"}}' | Set-Content "$d\transfert.json" -Encoding utf8NoBOM
$p = Start-Process $Exe -PassThru
Start-Sleep 12
$r = Invoke-RestMethod 'http://127.0.0.1:47815/api/info' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 5
if (-not $r.fenetreFaisceau -or (Test-Path "$d\transfert.json")) { throw 'La version publiée n''ouvre pas la fenêtre Faisceau.' }
$l = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" | Where-Object { $_.CommandLine -like '*disable-background-timer-throttling*' })
if (-not $l.Count) { throw 'Les options du moteur ne sont pas prises en compte.' }
$p.CloseMainWindow() | Out-Null; if (-not $p.WaitForExit(15000)) { $p.Kill(); throw 'La version publiée ne se ferme pas.' }
Write-Host "Version publiée : fenêtre Faisceau ouverte (WebView2 $($r.webview2)), options actives, fermeture OK"
Start-Sleep 3
'{"ls":{"faisceau.essai":"ok","faisceau.tour":"1"},"db":{"bedref":"photo"}}' | Set-Content "$d\transfert.json" -Encoding utf8NoBOM
$env:FAISCEAU_ARGS = '--remote-debugging-port=9333'; $Exe = $ExeEssai
$p = Start-Process $Exe -PassThru
node installation/essai-fenetre.mjs; if ($LASTEXITCODE) {
  Get-Content $cfg; Photo 'fenetre-ecran.png'; $p.Refresh(); Write-Host "Arrêté : $($p.HasExited), titre : $($p.MainWindowTitle), fenêtre : $($p.MainWindowHandle)"
  try { Invoke-RestMethod 'http://127.0.0.1:47815/api/info' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 5 | ConvertTo-Json } catch { "info : $_" }
  Write-Host "Transfert en attente : $(Test-Path "$d\transfert.json")"; Get-ChildItem $d | ForEach-Object { $_.Name }
  Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" | ForEach-Object { $_.CommandLine.Substring(0, [Math]::Min(900, $_.CommandLine.Length)) }
  Get-NetTCPConnection -State Listen -LocalPort 9333 -ErrorAction SilentlyContinue | Out-String
  $p | Stop-Process -Force; throw 'Fenêtre Faisceau : échec' }
# « Enregistrer sous » des réglages : la fenêtre Windows s'ouvre et renvoie le fichier choisi
$j = Start-Job { Invoke-RestMethod 'http://127.0.0.1:47815/api/syncpick' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 60 | ConvertTo-Json -Compress }
$box = [IntPtr]::Zero; for ($i = 0; $i -lt 60 -and $box -eq [IntPtr]::Zero; $i++) { Start-Sleep -Milliseconds 500; $box = [U]::FindWindow('#32770', 'Fichier de réglages Faisceau') }
if ($box -eq [IntPtr]::Zero) { $p.Kill(); throw 'La fenêtre « Enregistrer sous » ne s''ouvre pas.' }
Start-Sleep 2; Photo 'fenetre-reglages.png'
[U]::PostMessage($box, 0x111, [IntPtr]1, [IntPtr]::Zero) | Out-Null
$r = $j | Wait-Job -Timeout 40 | Receive-Job; Write-Host "Fichier de réglages : $r"
if ($r -notmatch 'Faisceau reglages\.json') { $p.Kill(); throw 'Le fichier choisi n''est pas revenu.' }
Invoke-RestMethod 'http://127.0.0.1:47815/api/sync' -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{"path":""}' | Out-Null
Photo 'fenetre-ecran.png'
$p.Refresh(); Write-Host "Titre : $($p.MainWindowTitle)"
if (Test-Path "$d\transfert.json") { throw 'Le fichier de transfert est resté.' }
$p.CloseMainWindow() | Out-Null
if (-not $p.WaitForExit(15000)) { $p.Kill(); throw 'Faisceau ne s''arrête pas quand on ferme sa fenêtre.' }
Write-Host 'Fermeture normale : OK'
Start-Sleep 3
$projets = Join-Path $env:USERPROFILE 'Faisceau\Projets'; Remove-Item $projets -Recurse -Force -ErrorAction SilentlyContinue
'{"ls":{"faisceau.essai":"ok","faisceau.tour":"1"},"db":{"bedref":"photo"}}' | Set-Content "$d\transfert.json" -Encoding utf8NoBOM
$p = Start-Process $Exe -PassThru
node installation/essai-fenetre.mjs dessin; if ($LASTEXITCODE) { $p | Stop-Process -Force; throw 'Dessin dans la fenêtre : échec' }
$p.Refresh(); [U]::PostMessage($p.MainWindowHandle, 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null; Start-Sleep 5
if ($p.HasExited) { throw 'Faisceau s''est fermé sans proposer d''enregistrer.' }
Photo 'fenetre-enregistrer.png'
node installation/essai-fenetre.mjs question; if ($LASTEXITCODE) { $p | Stop-Process -Force; throw 'Question d''enregistrement : échec' }
if (-not $p.WaitForExit(15000)) { $p.Kill(); throw 'Faisceau ne se ferme pas après l''enregistrement.' }
$f = @(Get-ChildItem $projets -Filter *.faisceau); if ($f.Count -ne 1) { throw 'Le projet n''est pas dans Faisceau\Projets.' }
Write-Host "Enregistrement à la fermeture : OK ($($f[0].Name), $($f[0].Length) octets)"
Remove-Item $projets -Recurse -Force; Start-Sleep 3
'{"ls":{"faisceau.essai":"ok","faisceau.tour":"1"},"db":{"bedref":"photo"}}' | Set-Content "$d\transfert.json" -Encoding utf8NoBOM
$p = Start-Process $Exe -PassThru
node installation/essai-fenetre.mjs travail; if ($LASTEXITCODE) { $p | Stop-Process -Force; throw 'Second lancement : échec' }
$p.Refresh(); $h = $p.MainWindowHandle
[U]::PostMessage($h, 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
Start-Sleep 3
Photo 'fenetre-avertissement.png'
if ($p.HasExited) { throw 'Faisceau s''est fermé pendant un travail sans prévenir.' }
$box = [U]::FindWindow('#32770', 'Faisceau'); if ($box -eq [IntPtr]::Zero) { $p.Kill(); throw 'L''avertissement n''apparaît pas.' }
[U]::PostMessage($box, 0x111, [IntPtr]7, [IntPtr]::Zero) | Out-Null # Non
Start-Sleep 2
if ($p.HasExited) { throw '« Non » n''a pas gardé Faisceau ouvert.' }
[U]::PostMessage($h, 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
Start-Sleep 2
$box = [U]::FindWindow('#32770', 'Faisceau'); [U]::PostMessage($box, 0x111, [IntPtr]6, [IntPtr]::Zero) | Out-Null # Oui
if (-not $p.WaitForExit(15000)) { $p.Kill(); throw '« Oui » ne ferme pas Faisceau.' }
Write-Host 'Avertissement pendant un travail : OK'
$env:FAISCEAU_ARGS = ''
if ($avant) { $avant | Set-Content $cfg -Encoding utf8NoBOM } else { Remove-Item $cfg }
exit 0
