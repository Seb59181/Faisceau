# Installe, lance avec le vrai Edge, vérifie, puis désinstalle.
param([string]$Setup, [string]$Version)
$ErrorActionPreference = 'Stop'
$app = "$env:LOCALAPPDATA\Programs\Faisceau"
$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\{7C1E4B52-6D0E-4C39-9B0A-FA15CEA0C24D}_is1'
function Demande($p) { try { (Invoke-RestMethod "http://127.0.0.1:47815/api/$p" -Method Post -Headers @{ 'X-Faisceau' = '1' } -Body '{}' -TimeoutSec 3) } catch { $null } }
function Verifie($ok, $quoi) { if (-not $ok) { throw "Échec : $quoi" }; Write-Host "OK : $quoi" }
$p = Start-Process $Setup '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -PassThru -Wait
Verifie ($p.ExitCode -eq 0) 'installation silencieuse'
Verifie (Test-Path "$app\Faisceau.exe") 'programme installé dans le profil'
Verifie (Test-Path "$([Environment]::GetFolderPath('Programs'))\Faisceau.lnk") 'raccourci du menu Démarrer'
Verifie (Test-Path "$([Environment]::GetFolderPath('Desktop'))\Faisceau.lnk") 'icône du Bureau'
Verifie ((Get-ItemProperty $key).DisplayVersion -eq $Version) 'présent dans les applications installées'
Set-ItemProperty $key DisplayVersion '0.1'
$f = Start-Process "$app\Faisceau.exe" -PassThru
$v = $null; foreach ($i in 1..40) { Start-Sleep 1; $v = (Demande 'version').v; if ($v) { break } }
Verifie ($v -eq $Version) "Faisceau $v démarre avec Edge"
Start-Sleep 5
Verifie ((Get-ItemProperty $key).DisplayVersion -eq $Version) 'numéro de version tenu à jour dans Windows'
$p = Start-Process $Setup '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -PassThru -Wait
Verifie ($p.ExitCode -eq 0) 'réinstallation par-dessus un Faisceau ouvert'
Get-Process msedge, Faisceau -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep 2
Start-Process "$app\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait; Start-Sleep 4
Verifie (-not (Test-Path "$app\Faisceau.exe")) 'désinstallation'
Verifie (-not (Test-Path $key)) 'retiré des applications installées'
Verifie (Test-Path "$env:LOCALAPPDATA\Faisceau") 'projets et réglages conservés'
exit 0
