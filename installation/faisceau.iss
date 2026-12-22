; Programme d'installation de Faisceau (Inno Setup 6). Version passée par : ISCC /DVersion=x.y faisceau.iss
; Installation par utilisateur, sans droits d'administrateur : le programme peut ainsi se mettre à jour seul.
#ifndef Version
  #error Version manquante
#endif
[Setup]
AppId={{7C1E4B52-6D0E-4C39-9B0A-FA15CEA0C24D}
AppName=Faisceau
AppVersion={#Version}
AppVerName=Faisceau {#Version}
AppPublisher=Seb59181
AppPublisherURL=https://github.com/Seb59181/Faisceau
AppUpdatesURL=https://github.com/Seb59181/Faisceau/releases/latest
DefaultDirName={localappdata}\Programs\Faisceau
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
SourceDir=..
OutputDir=.
OutputBaseFilename=Faisceau-Installation
SetupIconFile=installation\faisceau.ico
UninstallDisplayIcon={app}\Faisceau.exe
UninstallDisplayName=Faisceau
VersionInfoVersion={#Version}
VersionInfoProductName=Faisceau
VersionInfoDescription=Installation de Faisceau
WizardStyle=modern
Compression=lzma2/max
SolidCompression=yes
CloseApplications=force
RestartApplications=no
ChangesAssociations=yes

[Languages]
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"

[Messages]
fr.WelcomeLabel2=Faisceau {#Version} va être installé pour ton compte Windows, sans droits d'administrateur.%n%nLes versions suivantes s'installeront toutes seules au lancement.%n%nFerme Faisceau s'il est ouvert avant de continuer.
fr.ConfirmUninstall=Désinstaller %1 ?%n%nTes projets et réglages restent sur le PC (dossiers « Faisceau » de ton profil) et seront retrouvés si tu réinstalles.

[Tasks]
Name: "bureau"; Description: "Créer une icône sur le Bureau"
Name: "fai"; Description: "Ouvrir les sauvegardes .fai avec Faisceau"

[Files]
Source: "Faisceau.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "LICENCES-POLICES.txt"; DestDir: "{app}"; Flags: ignoreversion

[InstallDelete]
Type: files; Name: "{app}\Faisceau.exe.ancien"
Type: files; Name: "{app}\Faisceau.exe.nouveau"

[Icons]
Name: "{autoprograms}\Faisceau"; Filename: "{app}\Faisceau.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\Faisceau"; Filename: "{app}\Faisceau.exe"; WorkingDir: "{app}"; Tasks: bureau

[Registry]
Root: HKCU; Subkey: "Software\Classes\.fai"; ValueType: string; ValueData: "Faisceau.Sauvegarde"; Flags: uninsdeletevalue; Tasks: fai
Root: HKCU; Subkey: "Software\Classes\Faisceau.Sauvegarde"; ValueType: string; ValueData: "Sauvegarde Faisceau"; Flags: uninsdeletekey; Tasks: fai
Root: HKCU; Subkey: "Software\Classes\Faisceau.Sauvegarde\DefaultIcon"; ValueType: string; ValueData: "{app}\Faisceau.exe,0"; Tasks: fai
Root: HKCU; Subkey: "Software\Classes\Faisceau.Sauvegarde\shell\open\command"; ValueType: string; ValueData: """{app}\Faisceau.exe"" ""%1"""; Tasks: fai

[Run]
Filename: "{app}\Faisceau.exe"; Description: "Lancer Faisceau"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
Type: files; Name: "{app}\Faisceau.exe.ancien"
Type: files; Name: "{app}\Faisceau.exe.nouveau"
