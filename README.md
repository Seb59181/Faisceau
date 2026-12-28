# Faisceau

Gravure et découpe laser en français, pour machines GRBL (réglages de départ pour une diode de 24 W).

**[Télécharger le programme d'installation](https://github.com/Seb59181/Faisceau/releases/latest/download/Faisceau-Installation.exe)** (Windows 10 ou 11, 64 bits). Il s'installe pour le compte Windows en cours, sans droits d'administrateur, et se retire depuis « Applications installées ». Le programme n'est pas signé : si Windows affiche « Windows a protégé votre PC », cliquer sur « Informations complémentaires », puis « Exécuter quand même ».

Une [version sans installation](https://github.com/Seb59181/Faisceau/releases/latest/download/Faisceau.zip) existe aussi.

Faisceau s'ouvre dans sa propre fenêtre (composant WebView2, fourni avec Windows 11). `Faisceau.html` peut aussi s'ouvrir directement dans l'un des deux navigateurs.

Les bibliothèques utilisées par le programme sont dans `tiers/`, avec leurs licences.

## Mises à jour

À chaque lancement, `Faisceau.exe` lit `latest.json` dans la dernière version publiée ici. S'il en existe une plus récente, il la télécharge, contrôle son empreinte SHA-256, se remplace et s'ouvre. En cas de problème, l'ancienne version reste en place. Aucune donnée n'est envoyée. Ce comportement se coupe dans **Outils laser › À propos et mises à jour**.

## Stockage

Paramètres (roue dentée) › Sauvegarde : dessins et paramètres sur le PC, dans MEGA, Google Drive, OneDrive, Dropbox ou un autre dossier (clé USB, NAS). Faisceau crée `FAISCEAU/MAQUETTES` (dessins et 10 dernières versions) et `FAISCEAU/PARAMETRES` (réglages, matériaux, historique, polices). L'application du service synchronise le dossier : Faisceau ne se connecte à aucun compte. Sur un autre PC, il suffit de désigner le même dossier.

## Publier une version

1. Changer `APP_VERSION` dans `Faisceau.html`.
2. Décrire la version dans `NOUVEAUTES.md`.
3. Envoyer sur `main` : GitHub fait les essais sous Windows, fabrique le programme et publie la version.

## Sécurité

Un laser peut mettre le feu et blesser les yeux. Porter des lunettes adaptées, aspirer les fumées, garder un extincteur à portée et ne jamais laisser la machine travailler sans surveillance. Ce logiciel est fourni sans garantie.
