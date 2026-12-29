# Nouveautés

## 3.18

- Nouvel écran : les menus sont de nouveau en haut (Fichier, Modifier, Générateurs, Image, Outils laser, Équipement), avec la position, la taille et l'alignement juste en dessous.
- Outils à gauche et réglages à droite dans deux panneaux flottants. Une flèche les replie, une autre les rouvre.
- Les trois modes sont remplacés par trois onglets : Calques, Objet, Laser. Le contrôle avant départ, la durée, Pause et Arrêt sont dans Laser.
- Les outils restent affichés pendant une simulation.
- Carte de ville : chaque plaque est posée au milieu de la zone utile, dans son propre onglet.
- Les générateurs ne posent plus les pièces sur le cadre du plateau quand elles tiennent à l'intérieur.

## 3.17

- Un seul tableau des matériaux : l'ancienne bibliothèque y est ajoutée toute seule, l'onglet Matériaux disparaît. Tout est dans Outils laser.
- Coche verte « Parfait » : le réglage est daté et verrouillé. Elle se retire dès qu'une valeur change.
- Cadenas sur chaque ligne : ni modification ni suppression tant qu'il est fermé. L'import d'une sauvegarde ne touche pas aux lignes verrouillées.
- Dans le calque, sous le matériau : vert si le réglage est validé dans ce mode, orange s'il a changé depuis (avec un bouton pour remettre les valeurs validées), gris s'il n'est pas encore validé.
- Choisir un matériau ne change jamais le mode du calque.
- Après une gravure, un bouton « Parfait » dans le mode Graver, sans fenêtre à fermer.
- Noms de matériaux affichés en entier, filtre « Validés seulement », historique des réglages validés.
- Test matériau : clique la plus belle case pour enregistrer ses valeurs.
- Après une découpe, Faisceau propose de retirer la plaque du stock et de garder la chute.
- « Mes motifs » est dans le menu Générateurs.

## 3.16

- Nouvel écran : le plateau occupe toute la fenêtre, les outils et les réglages sont posés dessus.
- Trois modes : Dessiner, Régler, Graver. Chacun ne montre que ce qui sert.
- Une petite barre suit la pièce choisie : dupliquer, centrer, miroir, répéter, supprimer.
- Graver : contrôle avant départ (graveur, planche, réglages) et durée estimée. Temps restant, Pause et Arrêter restent visibles dans tous les modes.
- Un seul menu pour toutes les autres fonctions, avec la recherche à côté.
- Calques en cartes, avec des noms clairs (« Trait bleu », « Découpe noire ») au lieu de C01. Seules les couleurs utilisées sont affichées.
- L'orange est réservé au laser. Un bouton masque tous les panneaux.
- L'ancienne disposition reste disponible dans Paramètres › Affichage.

## 3.15.3

- Faisceau s'ouvre directement sur le plateau, sans écran de démarrage.
- Carte de ville : grande carte à glisser et à zoomer, trois styles tout prêts (Relief, Résine, Simple), l'essentiel à droite, le reste derrière « Tous les réglages ».
- Carte de ville : la mer est reconnue d'après le trait de côte, îles comprises. Les grands plans d'eau en plusieurs morceaux sont bien refermés. La bordure est respectée aussi en forme rectangle.
- Toutes les fenêtres s'adaptent à l'écran pour éviter la barre de défilement.

## 3.15.2

- Fichiers LightBurn : les textes placés dans un groupe arrivent à leur vraie place.
- Vitesse trop haute : ramenée au maximum de la machine, dans les calques, les sous-calques, le tableau des matériaux et les fichiers ouverts. Le maximum est lu à la connexion et peut être baissé dans Laser › Équipement.

## 3.15.1

- Une planche réglée avant la 3.15 se recentre aussi quand on valide sa taille. Une planche placée à la main garde sa position.

## 3.15

- Planche centrée par défaut, position X et Y affichée. Cadenas pour la glisser à la souris avec ses pièces. Surface libre et plus grand rectangle libre.
- Nid d'abeille : cadre métallique pris en compte, calage aux quatre coins, « Montrer la planche » avec le point laser, équerre de calage à découper avec ses cales.
- Ergots de maintien : placés loin des traits, déplaçables, signalés en rouge si le laser passe dessus. « Répartir » les évite.
- Panneaux de gauche et de droite repliables (F4). Étapes et étiquettes sous le plateau.
- Panneau Laser en trois vues : Travail, Déplacer, Équipement. Pause, Reprendre et Arrêt toujours visibles. État de la machine en français.
- Paramètres du logiciel (roue dentée) séparés de l'équipement.
- Texte : aperçu en direct sur le plateau, épaisseur des lettres en mm, polices .ttf et .otf.
- Boîtes : dimensions extérieures ou intérieures au choix, les deux sont affichées.
- Stockage au choix : PC, MEGA, Google Drive, OneDrive, Dropbox ou autre dossier, avec FAISCEAU › MAQUETTES et PARAMETRES. Reprise complète sur un autre PC.
- Un seul onglet peut être fermé. L'aperçu se ferme dès qu'on choisit un outil.

## 3.14

- Courbes à poignées : nouvel outil Courbe, et « Rendre courbe » pour convertir un tracé ou un texte. L'outil Nœuds ajoute, retire et règle les poignées.
- Tourner, redimensionner ou aligner par points, avec la valeur tapée au clavier (RO, EC, AL).
- Déformer : grille de 9 points, arc, bombé, pincé, perspective.
- Départ et sens du trait au choix, contour par contour.
- Copie le long d'un tracé, contour élastique, groupement automatique des pièces avec leur contenu.
- Clic droit : plaquer une pièce contre sa voisine ou le bord de la planche, coller sur place.
- Lignes d'alignement pendant le dessin.
- Encoches adaptées à l'épaisseur réelle de la planche, avec aperçu ; les dimensions extérieures ne changent pas.
- Centre d'un objet rond à partir de trois points de son bord.
- Contours de texte plus lisses, sans escaliers sur les grandes lettres.

## 3.13

- Dessin précis au clavier : longueur, angle, largeur, hauteur et rayon se tapent pendant le tracé. Coordonnées absolues, relatives et polaires.
- Ligne de commande : L, REC, CE, A, DC, AJ, PR, RA, CHA, COT… avec la liste des commandes pendant la frappe. Entrée seule refait la dernière.
- Accroches : extrémité, milieu, centre, quadrant, intersection, perpendiculaire, tangente, coins de la planche. Ortho (F8), Grille (F9), Accroche (F3), valeurs au curseur (F12).
- Nouveaux outils : cercle par le centre, 2 ou 3 points, arc, prolonger, chanfrein, raccord de deux traits, décaler, déplacer et copier par points.
- Cotes jamais gravées, qui suivent les pièces.
- Sélection de droite à gauche : prend tout ce que le cadre touche.
- Les anciennes touches directes (R, E, T…) passent par la ligne de commande : lettre puis Entrée.

## 3.12

- Nouvelle mise en page : barre d'actions en haut, position et taille au-dessus du plateau, outils groupés à gauche, laser toujours visible.
- Calques : vitesse, puissance et passes dans la liste, interrupteurs impression, affichage et air assist, ordre par glisser, couleur au choix. Les valeurs sont ramenées aux limites de la machine.
- Nouveaux outils : ciseaux, ponts posés d'un clic, angle arrondi, miroir selon une ligne, même largeur ou hauteur, pièces collées côte à côte, zoom sur la sélection.
- Ouverture des fichiers .lbrn2 et .lbrn : dessin, calques et réglages, avec un résumé de ce qui est repris.
- Google Drive au choix : un interrupteur pour les dessins, un autre pour les paramètres et le tableau des matériaux. Aperçus et 10 dernières versions de chaque dessin.

## 3.11

- Faisceau a sa propre fenêtre, sans Edge ni Chrome. Les projets et réglages sont transférés au premier lancement.
- Version affichée en haut à gauche : un clic vérifie et installe la mise à jour.
- Le graveur déjà connu se reconnecte tout seul, au démarrage et quand on rebranche le câble.
- La dernière session est rouverte, sans dessin d'exemple. À la fermeture, Faisceau propose d'enregistrer dans Faisceau › Projets.
- Planche toujours affichée, taille demandée à chaque nouveau projet, dépassement surligné, bouton « Répartir sur la planche ».
- Clic droit sur le plateau : dissocier, associer, couper, changer de calque, pivoter… et nouveaux raccourcis.
- Fenêtre de temps déplaçable et réductible, avec barre de progression.
- Pas de la grille réglable, avec accrochage.
- Cadrage plus clair ; point laser visible à 5 % par défaut, éteint après 2 secondes à l'arrêt.
- Simulation : vraies courbes, trace qui s'efface seule, bandeau qui ne chevauche plus les étapes.

## 3.10

- Découpe : un trait commun à deux contours (à 0,1 mm près) n'est plus coupé deux fois. Le nombre de passes réglé reste respecté. Sans effet sur les calques avec ponts, pointillés ou points.
- Pendant un travail, le dessin est en pointillé et chaque trait devient plein après le passage de la tête.

## 3.9

- Mode simulation : un laser virtuel pour essayer le cadrage et la gravure sans machine, avec la trace à l'écran, les trajets à vide en rouge et une vitesse de × 1 à × 100.

## 3.8.3

- Trajets : quand un seul objet contient plusieurs copies (import DXF ou SVG), chaque copie est finie avant de passer à la suivante. Les contours de découpe servent de repères : une pièce commencée est terminée.

## 3.8.2

- Mises à jour : Faisceau vérifie à chaque ouverture, même s'il tournait déjà en arrière-plan, réessaie si Internet tarde, puis installe et redémarre tout seul. Jamais pendant une gravure.

## 3.8.1

- Correction : « Disposer sur le plateau » et « Personnalisation en série » ne fonctionnaient plus dans la 3.8.
- Bilan après travail : un réglage jugé « Parfait » n'est plus redemandé tant qu'il ne change pas.
- Trajets : les dessins proches sont aussi regroupés quand un cadre tracé les entoure.
- Aperçu et contrôle plus rapides sur les remplissages par contours.

## 3.8
- Cadrer : bouton en haut, planche affichée, marges, centrage, tour en boucle et coins.
- Trajets : chaque dessin est fini avant de passer au voisin, beaucoup moins de déplacements à vide.
- Chrono pendant la gravure : temps passé, temps restant, heure de fin.
- Sonnerie de fin plus nette, avec rappel répété en option.

## 3.7
- Nouvelle apparence : barre d'icônes, panneaux flottants, bleu pétrole plus doux.
- Bouton jour / nuit en haut à droite.
- Démarrer toujours visible ; il devient Arrêter pendant la gravure.

## 3.6.3
- Guide : chapitre complet « Home Assistant et air assist » (jeton, prise, calques, dépannage).

## 3.6.2
- Air assist : Faisceau commande directement la prise dans Home Assistant, sans automatisation, et vérifie qu'elle est allumée avant de lancer le laser.

## 3.6.1
- Air assist par calque sur une prise Home Assistant (Zigbee, Wi-Fi…) : Outils laser › Air assist sur une prise.

## 3.6
- Plaques identiques : décompte à la fin de chaque plaque, reprise sur validation.
- Réglages et tableau des matériaux sur Google Drive : chargés à l'ouverture, enregistrés après chaque changement.
- Bilan après travail : corrige le calque et le tableau des matériaux.
- Lanternes, vitraux en couleurs, mandalas en couches, maquettes de maison, croquis et signatures.
- Fiche produit à imprimer et partage d'un projet en un seul fichier.

## 3.5
- Accueil « Que veux-tu faire ? », mode simple et étapes guidées jusqu'à Démarrer.
- Recherche de fonctions (Ctrl+K), favoris et menus personnalisés.
- Assistant de premier branchement, rapport de diagnostic, sauvegarde automatique sur le disque.
- 24 projets prêts à graver, engrenages, plaques en braille, espacement des lettres.
- Nouvelle fenêtre Faisceau, à essayer dans Outils laser › Fenêtre et liaison USB.

## 3.4
- Programme d'installation : menu Démarrer, icône du Bureau, désinstallation depuis Windows.
- Nouvelles versions installables sans fermer Faisceau : Outils laser › À propos et mises à jour.
- Icône de Faisceau, ouverture des sauvegardes .fai par double-clic.

## 3.3.1
- Correction : la fenêtre pouvait s'ouvrir sur « 127.0.0.1 a refusé de se connecter » quand Edge était resté actif en arrière-plan.

## 3.3
- Faisceau.exe se met à jour tout seul au lancement.
- Si une nouvelle version ne démarre pas, la précédente est remise en place automatiquement.
- Réglage dans Outils laser › À propos et mises à jour.

## 3.2
- Réglage photo automatique, placement et surveillance par caméra, alertes sonores.
- Marqueterie, pochoirs, tampons, objets 3D en tranches ou en croisillons.
- Dossier de réception DXF / STL, notice de montage, aperçu réaliste.
