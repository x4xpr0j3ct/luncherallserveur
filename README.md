# Luncher Serveur

Installe et gère des serveurs de jeux sous **Windows Server 2022 / 2025** et **Debian / Ubuntu**.
Vous choisissez un numéro, tout le reste est automatique : composants, ports, téléchargement, démarrage, surveillance et mises à jour.

| N° | Jeu | RAM mini / conseillée | Cœurs | Disque SSD | Ports à ouvrir |
|---|---|---|---|---|---|
| 1 | ARK: Survival Ascended | 16 / 32 Go | 4 / 6 | 30 / 60 Go | 7777 UDP |
| 2 | Minecraft (Java) | 4 / 8 Go | 2 / 4 | 5 / 20 Go | 25565 TCP |
| 3 | Palworld | 16 / 32 Go | 4 / 8 | 15 / 40 Go | 8211 UDP, 27015 UDP |
| 4 | Rust | 12 / 16 Go | 4 / 6 | 20 / 40 Go | 28015 UDP, 28017 UDP, 28082 TCP |
| 5 | Valheim | 4 / 8 Go | 2 / 4 | 5 / 15 Go | 2456, 2457, 2458 UDP |
| 6 | Enshrouded | 8 / 16 Go | 4 / 6 | 30 / 40 Go | 15637 UDP |
| 7 | Hytale | 4 / 8 Go | 2 / 4 | 10 / 20 Go | 5520 UDP |

Ces chiffres sont des repères de départ : ils varient selon le nombre de joueurs et la taille du monde.
Si vous installez plusieurs jeux sur la même machine, additionnez la RAM.

ARK et Enshrouded n'ont pas de serveur Linux officiel. Sous Linux, ils tournent avec Proton, installé automatiquement. Pour ces deux jeux, Windows Server reste le choix le plus sûr.

<img src="docs/captures/menu.png" alt="Menu principal : un numéro par jeu, puis Discord, configurations et quitter" width="700">

## Installer un jeu

Choisissez votre jeu, copiez la commande, collez-la et appuyez sur Entrée.

- **Linux** : dans le terminal de votre VPS Debian ou Ubuntu.
- **Windows Server** : dans PowerShell ouvert en administrateur.

1. [ARK: Survival Ascended](#1-ark-survival-ascended)
2. [Minecraft (Java)](#2-minecraft-java)
3. [Palworld](#3-palworld)
4. [Rust](#4-rust)
5. [Valheim](#5-valheim)
6. [Enshrouded](#6-enshrouded)
7. [Hytale](#7-hytale)

### 1. ARK: Survival Ascended

**Il faut** : 16 Go de RAM minimum (32 conseillés), 30 Go de disque. **Ports** : 7777 UDP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 1
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 1
```

- Pour choisir la carte, ajoutez par exemple `--carte ScorchedEarth_WP` à la fin de la commande.
- Réglez le PvE, le PvP, les horaires et les dinosaures : `sudo luncher`, puis `1`, puis **Réglages ARK**. Choisissez **[A] Appliquer** à la fin. [Détails plus bas](#ark--gameusersettingsini-et-gameini).
- En jeu : **Rejoindre une partie**, affichez les serveurs non officiels et cherchez le nom du serveur. Il peut mettre 10 à 15 minutes à apparaître.
- Sous Linux, ARK tourne avec Proton. Windows Server est plus sûr pour ce jeu.

### 2. Minecraft (Java)

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 25565 TCP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 2 --eula
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 2 --eula
```

- `--eula` signifie que vous acceptez le [contrat de Mojang](https://aka.ms/MinecraftEULA). Sans lui, l'installation vous pose la question.
- Pour devenir administrateur : `sudo luncher commande minecraft "op VotrePseudo"`.
- En jeu : **Multijoueur > Ajouter un serveur**, puis entrez l'IP du VPS.
- Le serveur suit la dernière version. Pour la fixer, ajoutez `--version` suivi du numéro.

### 3. Palworld

**Il faut** : 16 Go de RAM minimum (32 conseillés), 15 Go de disque. **Ports** : 8211 UDP et 27015 UDP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 3
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 3
```

- En jeu : **Rejoindre une partie multijoueur**, puis entrez `IP_DU_VPS:8211` en bas de l'écran et le mot de passe.

### 4. Rust

**Il faut** : 12 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 28015 UDP, 28017 UDP et 28082 TCP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 4
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 4
```

- Le premier démarrage crée la carte : comptez plusieurs minutes de plus.
- En jeu : appuyez sur F1, puis tapez `client.connect IP_DU_VPS:28015`.

### 5. Valheim

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 2456, 2457 et 2458 UDP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 5
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 5
```

- Le mot de passe doit faire au moins 5 caractères et ne pas figurer dans le nom du serveur.
- En jeu : **Rejoindre une partie > Ajouter un serveur**, puis entrez `IP_DU_VPS:2456`.
- Pour les joueurs Xbox et Game Pass : `sudo luncher`, puis `5`, puis **Modifier les réglages** et activez le crossplay.

### 6. Enshrouded

**Il faut** : 8 Go de RAM minimum (16 conseillés), 30 Go de disque. **Ports** : 15637 UDP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 6
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 6
```

- Il y a deux mots de passe : celui des joueurs et celui de l'administrateur. Pour les voir : `sudo luncher infos enshrouded`.
- En jeu : **Rejoindre**, puis cherchez le nom du serveur.
- Sous Linux, Enshrouded tourne avec Proton. Windows Server est plus sûr pour ce jeu.

### 7. Hytale

**Il faut** : 4 Go de RAM minimum (8 conseillés), 10 Go de disque. **Ports** : 5520 UDP.

Linux :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 7
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 7
```

- Pendant l'installation, un lien et un code s'affichent. Ouvrez le lien, connectez-vous avec le compte Hytale qui possède le jeu et validez.
- Quand le téléchargement est fini, validez une **deuxième fois** pour le serveur : `sudo luncher hytale-code`.
- Si le code a expiré (15 minutes) : `sudo luncher hytale-code --nouveau`.
- En jeu : ajoutez un serveur avec l'adresse `IP_DU_VPS:5520`.

### Plusieurs jeux sur la même machine

Lancez la commande de chaque jeu, l'une après l'autre. Les ports ne se gênent pas. Additionnez la RAM nécessaire.

### Personnaliser l'installation

Ajoutez ces options à la fin de la commande :

| Option | Exemple |
|---|---|
| Nom du serveur | `--nom "Mon serveur"` |
| Mot de passe des joueurs (sauf Minecraft et Rust) | `--mdp "MotDePasse"` |
| Nombre de joueurs | `--joueurs 10` |
| Port principal | `--port 8300` |
| Messages Discord | `--discord "LIEN_DU_WEBHOOK"` |
| Redémarrage et sauvegarde chaque jour | `--redemarrage 05:00` |
| Répondre à chaque question | `--questions` |

Exemple complet :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 3 --nom "Mon serveur" --mdp "MotDePasse" --joueurs 10 --redemarrage 05:00
```

## Pas à pas : première fois sous Linux

1. Sur votre PC, ouvrez le Terminal ou PowerShell et connectez-vous au VPS :

   ```bash
   ssh root@ADRESSE_IP_DU_VPS
   ```

2. Collez la commande du jeu choisi et appuyez sur Entrée.
3. Attendez de 5 à 40 minutes. L'adresse et les mots de passe s'affichent à la fin.
4. Ouvrez les mêmes ports [chez votre hébergeur](#ouvrir-les-ports-chez-lhébergeur).

La commande vérifie la machine, crée un compte `luncher` sans droits administrateur, installe les composants (SteamCMD, Java ou Proton), ouvre les ports, télécharge le jeu et le démarre. Elle active aussi la relance et les mises à jour automatiques.

Pour ouvrir le menu ensuite :

```bash
sudo luncher
```

Tapez le numéro d'un jeu installé pour le gérer :

<img src="docs/captures/jeu-ark.png" alt="Menu d'un jeu : démarrer, arrêter, mettre à jour, sauvegarder, ports, réglages" width="700">

Tapez `C` pour voir la configuration et les ports de chaque jeu :

<img src="docs/captures/configurations.png" alt="Tableau de la RAM, des cœurs, du disque et des ports de chaque jeu" width="700">

## Pas à pas : première fois sous Windows Server 2022 / 2025

Avec la commande :

1. Clic droit sur le menu Démarrer > **Terminal (administrateur)** ou **PowerShell (administrateur)**.
2. Collez la commande Windows du jeu choisi et appuyez sur Entrée.

Ou sans commande :

1. Téléchargez le projet (bouton **Code > Download ZIP**) et décompressez-le.
2. Double-cliquez sur `installer-windows.bat`, ou sur `dist\LuncherServeur.exe`.
3. Acceptez la demande de droits administrateur.
4. Tapez le numéro du jeu, puis `1` pour l'installation automatique.

Le programme n'est pas signé : si SmartScreen s'affiche, cliquez sur **Informations complémentaires > Exécuter quand même**.

Vous pouvez fermer la fenêtre ou vous déconnecter du Bureau à distance : les serveurs continuent de tourner. Pour rouvrir le menu : `C:\LuncherServeur\bin\LuncherServeur.exe`.

## Ouvrir les ports chez l'hébergeur

Le programme ouvre les ports sur la machine. Beaucoup d'hébergeurs (OVH, AWS, Azure, Oracle, Hetzner...) ont en plus leur propre pare-feu : ouvrez-y les mêmes ports, avec le même protocole. À la maison, redirigez-les sur votre box.

Les ports d'administration (RCON, API) ne sont pas ouverts : ils ne servent pas à jouer.

| Jeu | Port d'administration |
|---|---|
| ARK | 27020 TCP |
| Palworld | 8212 TCP |
| Rust | 28016 TCP |

Si votre VPS n'a aucun pare-feu, ces ports peuvent être visibles d'Internet pour ARK et Palworld. Gardez le long mot de passe administrateur créé automatiquement.

## Redémarrages et mises à jour automatiques

| Situation | Ce qui se passe |
|---|---|
| Le jeu plante | Relance après 10 secondes, puis de plus en plus espacée (5 minutes maximum) |
| Le VPS ou Windows redémarre | Les serveurs se relancent seuls |
| Le VPS s'éteint | Les mondes sont sauvegardés, puis les jeux arrêtés proprement |
| Une mise à jour sort | Vérification toutes les 30 minutes, préavis de 2 minutes, sauvegarde, mise à jour, relance |
| La mise à jour échoue | Le serveur repart avec la version en place, nouvel essai 6 heures plus tard |

Un serveur arrêté depuis le menu reste arrêté, même après un redémarrage de la machine.

Limite à connaître : un jeu bloqué dont le processus tourne encore n'est pas détecté comme un plantage.

**Sauvegardes** : faites avant chaque mise à jour, et au démarrage si la dernière a plus de 24 heures. Les 7 plus récentes sont gardées dans `/opt/luncher/backups` ou `C:\LuncherServeur\backups`. Pour restaurer : arrêtez le serveur, décompressez le fichier `.zip` dans le dossier du jeu, redémarrez.

Pour une sauvegarde quotidienne, indiquez une heure dans **Modifier les réglages > Redémarrage + sauvegarde chaque jour**.

## Messages Discord

1. Dans Discord : **Paramètres du salon > Intégrations > Webhooks > Nouveau webhook > Copier l'URL**.
2. Dans le menu du programme, tapez `D` et collez le lien. Un message d'essai est envoyé.

Vous recevez : serveur en ligne ou arrêté, plantage, redémarrage du jeu, arrêt et redémarrage du VPS, à jour ou non, mise à jour trouvée, installée ou échouée.

Le lien est secret : toute personne qui l'a peut écrire dans votre salon.

## Hytale : valider le serveur avec votre compte

<img src="docs/captures/hytale-code.png" alt="Lien et code de connexion Hytale affichés dans le menu" width="700">

*Le code de cette image est un exemple : utilisez celui qui s'affiche chez vous.*

Hytale demande **deux validations** : une pour télécharger le serveur, une pour qu'il accepte les joueurs. Le lien et le code s'affichent pendant l'installation. Pour les retrouver :

```bash
sudo luncher hytale-code
```

1. Ouvrez le lien affiché, sur votre PC ou votre téléphone.
2. Connectez-vous avec le compte Hytale qui possède le jeu.
3. Vérifiez que le code est identique, puis validez.

Un code dure 15 minutes. S'il a expiré :

```bash
sudo luncher hytale-code --nouveau
```

Sous Windows : menu Hytale > **Récupérer le code de connexion Hytale**. L'autorisation est ensuite enregistrée pour les prochains démarrages. Après la première validation, le serveur redémarre une fois pour appliquer son nom et son mot de passe.

## ARK : GameUserSettings.ini et Game.ini

<img src="docs/captures/ark-reglages.png" alt="Onglet Réglages ARK avec les catégories d'options" width="700">

PvE, PvP et horaires :

<img src="docs/captures/ark-pve-pvp.png" alt="Options PvE et PvP, avec les heures de début et de fin du PvE" width="700">

Vitesse et statistiques des dinosaures :

<img src="docs/captures/ark-dinosaures.png" alt="Options de vitesse et de statistiques des dinosaures" width="700">

*En vert, les valeurs modifiées. Celles de ces images sont des exemples.*

Dans le menu ARK, choisissez **Réglages ARK**. Plus de 300 options sont classées par onglet :

- **[M] Mode** : PvP, PvE, ou PvP avec PvE à certaines heures.
- **Vitesse et statistiques des dinosaures**
- Apprivoisement et élevage, expérience et récolte, joueurs, jour et nuit, structures, transferts.
- **[U]** ouvre `GameUserSettings.ini` en entier, **[G]** ouvre `Game.ini`.
- **[A] Appliquer** redémarre le serveur avec les nouveaux réglages.

ARK réécrit ses fichiers quand il s'arrête. Le programme garde donc vos modifications à part, puis les met en place entre l'arrêt et le redémarrage. Passez par ce menu plutôt que de modifier les fichiers du serveur en marche.

En ligne de commande :

```bash
sudo luncher ark-mode pve
sudo luncher ark-mode horaires 20:00 08:00        # PvE de 20 h à 8 h, PvP le reste du temps
sudo luncher ark-reglage TamingSpeedMultiplier 5
sudo luncher redemarrer ark                       # applique les modifications
```

**Vitesse des dinosaures** : activez `bAllowSpeedLeveling` (et `bAllowFlyerSpeedLeveling` pour les volants), puis réglez `PerLevelStatsMultiplier_DinoTamed[9]`. Des joueurs signalent que l'option des volants ne marche pas toujours.

Pour ajouter des mods : **Modifier les réglages > Arguments supplémentaires**, puis `-mods=123456,789012`.

## Toutes les commandes

Sous Windows, remplacez `sudo luncher` par `C:\LuncherServeur\bin\LuncherServeur.exe`.

| Commande | Effet |
|---|---|
| `sudo luncher` | Ouvre le menu |
| `sudo luncher installer 3` | Installe un jeu |
| `sudo luncher statut` | État de tous les serveurs |
| `sudo luncher demarrer`, `arreter` ou `redemarrer` + jeu | Contrôle le serveur |
| `sudo luncher maj palworld` | Met à jour maintenant |
| `sudo luncher sauvegarder palworld` | Sauvegarde (redémarre le serveur) |
| `sudo luncher ouvrir-ports` ou `fermer-ports` + jeu | Gère le pare-feu |
| `sudo luncher journal palworld` | Journal en direct |
| `sudo luncher infos palworld` | Adresse et mots de passe |
| `sudo luncher commande minecraft "op Pseudo"` | Envoie une commande au jeu |
| `sudo luncher desinstaller palworld` | Supprime le serveur, garde les sauvegardes |
| `sudo luncher aide` | Toutes les options |

## En cas de problème

| Problème | Solution |
|---|---|
| Personne ne peut se connecter | Vérifiez le pare-feu de l'hébergeur et le protocole (UDP ou TCP) |
| Le jeu redémarre en boucle | Souvent un manque de RAM : comparez avec le tableau du début, puis lisez le journal |
| « Erreur, nouvel essai » | Lisez la raison : `sudo luncher journal` + jeu |
| ARK n'apparaît pas dans la liste | Attendez 10 à 15 minutes, puis cherchez le nom exact avec les serveurs non officiels affichés |
| Rust ou Minecraft change de version | Pour Minecraft, fixez la version dans les réglages au lieu de `latest` |

## Code source

Le programme est écrit en Go, dans `src/`. `./compiler.sh` recrée les fichiers de `dist/`, et `cd src && go test ./...` lance les tests.
