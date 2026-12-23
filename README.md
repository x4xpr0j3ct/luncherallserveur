# Luncher Serveur

Installe et gère des serveurs de jeux sous **Windows Server 2022 / 2025** et **Debian / Ubuntu** ([quelle version choisir ?](#quelle-version-de-linux-choisir-)).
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
| 8 | Farming Simulator 25 (payant) | 4 / 12 Go | 3 / 4 | 60 / 120 Go | 10823 UDP et TCP |
| 9 | Conan Exiles | 8 / 16 Go | 4 / 6 | 15 / 30 Go | 7787, 7788, 27025 UDP |
| 10 | Sons of the Forest | 8 / 16 Go | 4 / 6 | 20 / 30 Go | 8766, 27016, 9700 UDP |
| 11 | The Forest | 4 / 8 Go | 2 / 4 | 8 / 15 Go | 27045, 8776, 27046 UDP |
| 12 | Icarus | 8 / 16 Go | 4 / 6 | 20 / 40 Go | 17777, 27035 UDP |
| 13 | 7 Days to Die | 8 / 16 Go | 4 / 6 | 20 / 40 Go | 26900 UDP et TCP, 26901, 26902 UDP |
| 14 | FiveM (GTA V) | 4 / 8 Go | 2 / 4 | 5 / 20 Go | 30120 UDP et TCP |
| 15 | Euro Truck Simulator 2 | 2 / 4 Go | 2 / 2 | 5 / 10 Go | 27055, 27056 UDP et TCP |
| 16 | Nightingale | 8 / 16 Go | 4 / 6 | 20 / 40 Go | 7797 UDP |
| 17 | Windrose | 8 / 16 Go | 2 / 4 | 35 / 50 Go | 7807 UDP et TCP |
| 18 | Project Zomboid | 4 / 8 Go | 2 / 4 | 10 / 20 Go | 16261, 16262 UDP |
| 19 | V Rising | 8 / 16 Go | 4 / 6 | 10 / 20 Go | 9876, 9877 UDP |
| 20 | Soulmask | 16 / 24 Go | 4 / 6 | 30 / 50 Go | 8777, 27065 UDP |
| 21 | Satisfactory | 8 / 16 Go | 4 / 6 | 20 / 40 Go | 7817 UDP et TCP, 8888 TCP |
| 22 | Don't Starve Together | 2 / 4 Go | 2 / 2 | 5 / 10 Go | 10999, 27019, 8769 UDP |
| 23 | ARK: Survival Evolved | 8 / 16 Go | 4 / 6 | 60 / 120 Go | 7779, 7780, 27017 UDP |
| 24 | Abiotic Factor | 8 / 16 Go | 4 / 6 | 10 / 20 Go | 7837, 27075 UDP |
| 25 | Core Keeper | 4 / 8 Go | 2 / 4 | 5 / 10 Go | 27085 UDP |
| 26 | Unturned | 4 / 8 Go | 2 / 4 | 10 / 20 Go | 27095, 27096 UDP |
| 27 | Terraria | 2 / 4 Go | 1 / 2 | 2 / 5 Go | 7777 TCP |
| 28 | Vintage Story | 4 / 8 Go | 2 / 4 | 5 / 15 Go | 42420 TCP et UDP |
| 29 | Garry's Mod | 4 / 8 Go | 2 / 4 | 10 / 30 Go | 27215 UDP |
| 30 | Counter-Strike 2 | 4 / 8 Go | 4 / 4 | 60 / 80 Go | 27115 UDP |
| 31 | Left 4 Dead 2 | 2 / 4 Go | 2 / 2 | 15 / 20 Go | 27315 UDP |
| 32 | Factorio | 2 / 4 Go | 2 / 4 | 2 / 5 Go | 34197 UDP |
| 33 | Arma Reforger | 8 / 16 Go | 4 / 8 | 20 / 40 Go | 2001, 17787 UDP |
| 34 | DayZ | 8 / 16 Go | 4 / 6 | 20 / 40 Go | 2302 à 2305, 27416 UDP |
| 35 | SCUM | 12 / 24 Go | 4 / 8 | 30 / 60 Go | 7042 à 7044 UDP |

Ces chiffres sont des repères de départ : ils varient selon le nombre de joueurs et la taille du monde.
Si vous installez plusieurs jeux sur la même machine, additionnez la RAM.

ARK, Enshrouded, Farming Simulator 25, Sons of the Forest, The Forest, Icarus, Windrose, V Rising, Abiotic Factor et SCUM n'ont pas de serveur Linux officiel. Sous Linux, ils tournent avec Proton, installé automatiquement. Pour ces jeux, Windows Server reste le choix le plus sûr.

<img src="docs/captures/menu.png" alt="Menu principal : un numéro par jeu, puis Discord, configurations et quitter" width="700">

## Le menu

Un grand logo animé, les flèches **↑ ↓** pour vous déplacer, **Entrée** pour choisir. Vous pouvez aussi taper le numéro du jeu puis Entrée, ou la lettre (D, B, C, Q). `Échap` ou `Q` revient en arrière. Pour un menu en texte simple : `sudo LUNCHER_SIMPLE=1 luncher`.

## Suivi de l'installation

Pendant une installation, un panneau animé montre la barre de progression, la taille, la vitesse, le temps restant et la courbe du débit. Le journal continue de défiler au-dessus.

<img src="docs/captures/installation.png" alt="Panneau d'installation : barre de progression, vitesse, temps restant et courbe du débit" width="700">

## Télécharger et installer

Deux adresses au choix : le site **git.lesloupssauvages.com** ou **GitHub**. Le bouton de copie est à droite de chaque commande. Sans numéro, le menu s'ouvre ; ajoutez le numéro du jeu à la fin pour l'installer directement.

### Installer en une commande

**Linux** (Debian / Ubuntu), avec le site :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash
```

**Linux**, avec GitHub :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo env LUNCHER_SOURCE=github bash
```

**Windows Server** (PowerShell administrateur), avec le site :

```powershell
irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1 | iex
```

**Windows Server**, avec GitHub :

```powershell
$env:LUNCHER_SOURCE='github'; irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1 | iex
```

### Télécharger tous les fichiers en .zip

- ⬇️ [ZIP depuis le site](https://git.lesloupssauvages.com/luncherallserveur/archive/main.zip)
- ⬇️ [ZIP depuis GitHub](https://github.com/x4xpr0j3ct/luncherallserveur/archive/refs/heads/main.zip)

### Copier le ZIP sur le serveur

**Linux**, avec le site :

```bash
sudo apt-get update && sudo apt-get install -y curl unzip
curl -fL -o luncher.zip https://git.lesloupssauvages.com/luncherallserveur/archive/main.zip
unzip -o luncher.zip
sudo bash luncherallserveur-main/install.sh
```

**Linux**, avec GitHub :

```bash
sudo apt-get update && sudo apt-get install -y curl unzip
curl -fL -o luncher.zip https://github.com/x4xpr0j3ct/luncherallserveur/archive/refs/heads/main.zip
unzip -o luncher.zip
sudo bash luncherallserveur-main/install.sh
```

**Windows Server**, avec le site :

```powershell
$ProgressPreference='SilentlyContinue'; [Net.ServicePointManager]::SecurityProtocol='Tls12'
Invoke-WebRequest -UseBasicParsing https://git.lesloupssauvages.com/luncherallserveur/archive/main.zip -OutFile "$HOME\luncher.zip"
Expand-Archive -Force "$HOME\luncher.zip" "$HOME"
& "$HOME\luncherallserveur-main\installer-windows.bat"
```

**Windows Server**, avec GitHub :

```powershell
$ProgressPreference='SilentlyContinue'; [Net.ServicePointManager]::SecurityProtocol='Tls12'
Invoke-WebRequest -UseBasicParsing https://github.com/x4xpr0j3ct/luncherallserveur/archive/refs/heads/main.zip -OutFile "$HOME\luncher.zip"
Expand-Archive -Force "$HOME\luncher.zip" "$HOME"
& "$HOME\luncherallserveur-main\installer-windows.bat"
```

Vous préférez WinSCP ? Téléchargez le ZIP sur votre PC, glissez-le sur le serveur, puis tapez les deux dernières lignes.

## Quelle version de Linux choisir ?

Quand vous commandez ou réinstallez le VPS, votre hébergeur vous demande un système et une version. Toutes celles-ci fonctionnent, avec la même commande :

| Système | Conseil |
|---|---|
| **Ubuntu 26.04 LTS** | **Le meilleur choix** : la version longue durée la plus récente |
| Ubuntu 24.04 LTS | Très bon choix aussi |
| Ubuntu 22.04 LTS | Fonctionne, mais ses mises à jour gratuites s'arrêtent au printemps 2027 : évitez pour un VPS neuf |
| Ubuntu 26.10 | Fonctionne, mais n'est suivie que 9 mois : préférez une version LTS |
| **Debian 13** | **Le meilleur choix si vous préférez Debian** |
| Debian 12 | Fonctionne aussi |

- Prenez la version simple, **sans** bureau ni panneau (Plesk, cPanel, Docker…).
- Prenez un processeur Intel ou AMD : pas de VPS **ARM**.
- Réinstaller un VPS **efface tout** : récupérez d'abord vos sauvegardes.
- Pour connaître la version de votre VPS : `cat /etc/os-release`

## Installer un jeu

Vous préférez tout faire depuis Discord ? Installez le [bot Discord](#bot-discord--commander-vos-serveurs-depuis-discord).

Vous avez déjà une partie ? Vous pourrez la [déposer avec WinSCP](#importer-votre-partie-avec-winscp) pendant l'installation.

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
8. [Farming Simulator 25](#8-farming-simulator-25)
9. [Conan Exiles](#9-conan-exiles)
10. [Sons of the Forest](#10-sons-of-the-forest)
11. [The Forest](#11-the-forest)
12. [Icarus](#12-icarus)
13. [7 Days to Die](#13-7-days-to-die)
14. [FiveM (GTA V)](#14-fivem-gta-v)
15. [Euro Truck Simulator 2](#15-euro-truck-simulator-2)
16. [Nightingale](#16-nightingale)
17. [Windrose](#17-windrose)
18. [Project Zomboid](#18-project-zomboid)
19. [V Rising](#19-v-rising)
20. [Soulmask](#20-soulmask)
21. [Satisfactory](#21-satisfactory)
22. [Don't Starve Together](#22-dont-starve-together)
23. [ARK: Survival Evolved](#23-ark-survival-evolved)
24. [Abiotic Factor](#24-abiotic-factor)
25. [Core Keeper](#25-core-keeper)
26. [Unturned](#26-unturned)
27. [Terraria](#27-terraria)
28. [Vintage Story](#28-vintage-story)
29. [Garry's Mod](#29-garrys-mod)
30. [Counter-Strike 2](#30-counter-strike-2)
31. [Left 4 Dead 2](#31-left-4-dead-2)
32. [Factorio](#32-factorio)
33. [Arma Reforger](#33-arma-reforger)
34. [DayZ](#34-dayz)
35. [SCUM](#35-scum)

### 1. ARK: Survival Ascended

**Il faut** : 16 Go de RAM minimum (32 conseillés), 30 Go de disque. **Ports** : 7777 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 1
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 1
```

- Pour choisir la carte, ajoutez par exemple `--carte ScorchedEarth_WP` à la fin de la commande.
- Réglez le PvE, le PvP, les horaires et les dinosaures : `sudo luncher`, puis `1`, puis **Réglages ARK**. Choisissez **[A] Appliquer** à la fin. [Détails plus bas](#ark--gameusersettingsini-et-gameini).
- En jeu : **Rejoindre une partie**, affichez les serveurs non officiels et cherchez le nom du serveur. Il peut mettre 10 à 15 minutes à apparaître.
- Ajoutez des mods par leur numéro : [liste des mods](#mods-curseforge).
- Sous Linux, ARK tourne avec Proton. Windows Server est plus sûr pour ce jeu.

### 2. Minecraft (Java)

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 25565 TCP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 2 --eula
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 2 --eula
```

- `--eula` signifie que vous acceptez le [contrat de Mojang](https://aka.ms/MinecraftEULA). Sans lui, l'installation vous pose la question.
- Pour devenir administrateur : `sudo luncher commande minecraft "op VotrePseudo"`.
- En jeu : **Multijoueur > Ajouter un serveur**, puis entrez l'IP du VPS.
- Le serveur suit la dernière version. Pour la fixer, ajoutez `--version` suivi du numéro.
- Pour mettre des mods, ajoutez `--fabric` : [mods Minecraft](#mods-minecraft).

### 3. Palworld

**Il faut** : 16 Go de RAM minimum (32 conseillés), 15 Go de disque. **Ports** : 8211 UDP et 27015 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 3
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 3
```

- En jeu : **Rejoindre une partie multijoueur**, puis entrez `IP_DU_VPS:8211` en bas de l'écran et le mot de passe.
- Mods : [liste des mods Palworld](#mods-palworld) (Windows Server seulement).

### 4. Rust

**Il faut** : 12 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 28015 UDP, 28017 UDP et 28082 TCP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 4
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 4
```

- Le premier démarrage crée la carte : comptez plusieurs minutes de plus.
- En jeu : appuyez sur F1, puis tapez `client.connect IP_DU_VPS:28015`.
- Pour ajouter des mods : [plugins Rust](#mods-rust).

### 5. Valheim

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 2456, 2457 et 2458 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 5
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 5
```

- Le mot de passe doit faire au moins 5 caractères et ne pas figurer dans le nom du serveur.
- En jeu : **Rejoindre une partie > Ajouter un serveur**, puis entrez `IP_DU_VPS:2456`.
- Pour les joueurs Xbox et Game Pass : `sudo luncher`, puis `5`, puis **Modifier les réglages** et activez le crossplay.
- Pour ajouter des mods : [mods Valheim](#mods-valheim).

### 6. Enshrouded

**Il faut** : 8 Go de RAM minimum (16 conseillés), 30 Go de disque. **Ports** : 15637 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 6
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 6
```

- Il y a deux mots de passe : celui des joueurs et celui de l'administrateur. Pour les voir : `sudo luncher infos enshrouded`.
- En jeu : **Rejoindre**, puis cherchez le nom du serveur.
- Sous Linux, Enshrouded tourne avec Proton. Windows Server est plus sûr pour ce jeu.

### 7. Hytale

**Il faut** : 4 Go de RAM minimum (8 conseillés), 10 Go de disque. **Ports** : 5520 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 7
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 7
```

- Pendant l'installation, un lien et un code s'affichent. Ouvrez le lien, connectez-vous avec le compte Hytale qui possède le jeu et validez.
- Quand le téléchargement est fini, validez une **deuxième fois** pour le serveur : `sudo luncher hytale-code`.
- Si le code a expiré (15 minutes) : `sudo luncher hytale-code --nouveau`.
- En jeu : ajoutez un serveur avec l'adresse `IP_DU_VPS:5520`.

### 8. Farming Simulator 25

**Il faut** : 4 Go de RAM minimum (12 pour 16 joueurs avec les extensions), 60 Go de disque (120 conseillés). **Ports** : 10823 UDP et 10823 TCP.

⚠️ Ce jeu n'a pas de serveur gratuit : il faut **acheter la version PC chez GIANTS**, avec une clé. Pour jouer et héberger en même temps, il faut **deux licences**. La version Steam n'est pas prise en charge.

**1. Lancez l'installation.** Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 8
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 8
```

**2. Collez votre clé GIANTS** quand le programme la demande (dans PuTTY : clic droit). Il télécharge le jeu sur le site officiel, directement sur le serveur, puis l'installe.

- Il faut une clé **GIANTS**. Une clé Steam est refusée.
- GIANTS limite le nombre de téléchargements par clé : le programme n'en demande qu'un, et reprend au même endroit après une coupure.
- La clé n'est ni enregistrée par le programme, ni envoyée ailleurs que chez GIANTS.
- Sans question : ajoutez `--cle VOTRE_CLE` à la fin de la commande (la clé reste alors dans l'historique du terminal).

<details><summary><b>Le téléchargement automatique ne marche pas ? Déposez le fichier vous-même</b></summary>

1. Téléchargez le jeu avec votre clé sur https://eshop.giants-software.com/downloads.php
2. Déposez le fichier (`.exe`, `.zip` ou `.img`) sur le serveur, dans :
   - Linux : `/opt/luncher/installeurs/fs25/` (avec WinSCP, par exemple)
   - Windows : `C:\LuncherServeur\installeurs\fs25\`
3. Relancez la commande d'installation.

Créez le dossier s'il n'existe pas. Vous avez un lien direct vers le fichier ? Ajoutez plutôt `--installeur "LIEN"` à la fin de la commande.

</details>

**Extensions (DLC)** : déposez leurs fichiers `.exe` dans le sous-dossier `dlc` de ce même dossier.

**3. Saisissez votre clé** dans la fenêtre du jeu, fermez le jeu, puis appuyez sur Entrée dans le programme.

- Windows : la fenêtre s'ouvre sur le Bureau.
- Linux : le programme affiche une commande `ssh -L ...` et un mot de passe. Tapez la commande sur votre PC, puis ouvrez un logiciel VNC (RealVNC Viewer, TigerVNC) sur l'adresse indiquée.

Ensuite, tout est automatique : la partie démarre seule, et repart après un plantage ou un redémarrage de la machine.

- **Panneau web officiel** (mods, réglages de la partie) : adresse et mot de passe avec `sudo luncher infos fs25`. Il n'est pas ouvert sur Internet. Sous Windows, ouvrez-le depuis le serveur. Sous Linux, tapez sur votre PC `ssh -L 7999:IP_DU_VPS:7999 root@IP_DU_VPS`, puis ouvrez `http://localhost:7999`.
- **Arrêter la partie** : passez par `sudo luncher`. Si vous l'arrêtez dans le panneau web, le programme la relance.
- **Mises à jour** : c'est le seul jeu où elles ne sont pas automatiques, car le jeu les télécharge lui-même dans sa fenêtre. Lancez `sudo luncher maj fs25`.
- **Mods** : ils viennent du ModHub officiel, pas de CurseForge.
- En jeu : **Multijoueur > Rejoindre une partie**, puis cherchez le nom du serveur.

### 9. Conan Exiles

**Il faut** : 8 Go de RAM minimum (16 conseillés), 15 Go de disque. **Ports** : 7787, 7788, 27025 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 9
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 9
```

- En jeu : **Rejoindre une partie en ligne**, puis cherchez le nom du serveur.
- Devenir administrateur : ouvrez le menu du jeu, **Réglages > Paramètres du serveur**, et saisissez le mot de passe administrateur (`sudo luncher infos conan`).
- PvE, PvP, récolte : arrêtez le serveur, puis modifiez `ServerSettings.ini` dans `ConanSandbox/Saved/Config/`.

### 10. Sons of the Forest

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 8766, 27016, 9700 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 10
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 10
```

- En jeu : **Multijoueur > Rejoindre > Serveurs dédiés**, puis cherchez le nom du serveur. 8 joueurs maximum.
- Administrateurs : écrivez un SteamID par ligne dans `donnees/ownerswhitelist.txt`, puis redémarrez le serveur.
- Difficulté : modifiez `GameMode` (`normal`, `hard`, `hardsurvival`, `peaceful`, `creative`) dans `donnees/dedicatedserver.cfg`. Elle ne change que pour une nouvelle partie.
- Sous Linux, ce jeu tourne avec Proton : Windows Server est plus sûr.

### 11. The Forest

**Il faut** : 4 Go de RAM minimum (8 conseillés), 8 Go de disque. **Ports** : 27045, 8776, 27046 UDP.

**Jeton Steam conseillé** : sans lui, la progression des joueurs n'est pas gardée. Créez-le gratuitement sur https://steamcommunity.com/dev/managegameservers avec le numéro de jeu `242760`, puis ajoutez `--jeton VOTRE_JETON` à la fin de la commande.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 11
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 11
```

- En jeu : **Multijoueur > Rejoindre**, choisissez **Dédié**, puis cherchez le nom du serveur.
- La première partie est créée toute seule. Dès qu'une sauvegarde existe, le serveur la reprend à chaque démarrage.
- Difficulté et autres réglages : `config/config.cfg` dans le dossier du jeu.
- Sous Linux, ce jeu tourne avec Proton : Windows Server est plus sûr.

### 12. Icarus

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 17777, 27035 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 12
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 12
```

- En jeu : ouvrez la liste des serveurs dédiés et cherchez le nom. Les espaces du nom sont remplacés par `_`. 8 joueurs maximum.
- Devenir administrateur : tapez `/AdminLogin MOT_DE_PASSE` dans le chat (`sudo luncher infos icarus`). Vous pouvez alors créer une prospection.
- Sous Linux, ce jeu tourne avec Proton : Windows Server est plus sûr.

### 13. 7 Days to Die

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 26900 UDP et TCP, 26901, 26902 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 13
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 13
```

- En jeu : **Rejoindre une partie**, puis cherchez le nom ou entrez l'adresse IP et le port 26900.
- Carte aléatoire : ajoutez `--carte RWG` à la fin de la commande. Sa création peut prendre plusieurs minutes.
- Devenir administrateur : `sudo luncher commande 7days "admin add Pseudo 0"` quand vous êtes connecté.
- Difficulté, butin, lune de sang : depuis la version 3, créez un **SandboxCode** dans les options de partie du jeu, puis collez-le dans `serveur.xml` (dossier du jeu) et redémarrez. [Explications](https://wiki.7d2d.net/guides/v3-0-serverconfig-sandboxcode.html).

### 14. FiveM (GTA V)

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 30120 UDP et TCP.

**Clé obligatoire** : créez une clé de licence gratuite sur https://portal.cfx.re, puis remplacez `VOTRE_CLE` dans la commande.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 14 --jeton "VOTRE_CLE"
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 14 --jeton "VOTRE_CLE"
```

- En jeu : ouvrez FiveM, appuyez sur `F8` et tapez `connect IP_DU_SERVEUR:30120`.
- Ajouter une ressource : copiez son dossier dans `donnees/resources`, ajoutez `ensure nom-du-dossier` dans `donnees/server.cfg`, puis redémarrez.
- Devenir administrateur : dans `donnees/server.cfg`, retirez le `#` devant `add_principal` et mettez votre identifiant fivem.
- Le serveur utilise les ressources de base officielles. ESX, QBCore et txAdmin ne sont pas installés.
- L'éditeur conseille plutôt Windows que Linux pour ce serveur.

### 15. Euro Truck Simulator 2

**Il faut** : 2 Go de RAM minimum (4 conseillés), 5 Go de disque. **Ports** : 27055, 27056 UDP et TCP.

Le serveur a besoin de deux fichiers créés par votre jeu : ils décrivent votre carte, vos DLC et vos mods.

**1. Exportez-les depuis votre PC** :

- Ouvrez `Documents\Euro Truck Simulator 2\config.cfg` et mettez `uset g_console "1"`.
- Lancez le jeu, chargez votre partie, appuyez sur la touche `²` (ou `~`), puis tapez `export_server_packages`.

**2. Déposez `server_packages.sii` et `server_packages.dat`** (créés dans `Documents\Euro Truck Simulator 2`) sur le serveur, dans :

- Linux : `/opt/luncher/installeurs/ets2/` (avec WinSCP ou FileZilla, par exemple)
- Windows : `C:\LuncherServeur\installeurs\ets2\`

Créez le dossier s'il n'existe pas.

**3. Lancez l'installation.** Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 15
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 15
```

- En jeu : **Convoi**, puis cherchez le nom du serveur, ou collez le numéro « Session search id » affiché par `sudo luncher journal ets2`. 8 joueurs maximum.
- Vous changez de DLC ou de mods : refaites les étapes 1 et 2, puis redémarrez le serveur.
- Jeton Steam facultatif (numéro de jeu `227300`, sur https://steamcommunity.com/dev/managegameservers) : avec `--jeton VOTRE_JETON`, le numéro de recherche ne change plus.

### 16. Nightingale

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 7797 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 16
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 16
```

- En jeu : rejoignez avec l'adresse `IP_DU_SERVEUR:7797`. 6 joueurs maximum.
- Le premier joueur connecté apporte ses royaumes sur le serveur : connectez-vous en premier.
- Difficulté : `StartingDifficulty` dans `NWX/Config/ServerSettings.ini`.

### 17. Windrose

**Il faut** : 8 Go de RAM pour 2 joueurs, 12 pour 4, 16 pour 10 ; 35 Go de disque. **Ports** : 7807 UDP et TCP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 17
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 17
```

- En jeu : rejoignez avec le code d'invitation affiché par `sudo luncher infos windrose`, ou avec l'adresse `IP_DU_SERVEUR:7807`.
- 4 joueurs conseillés, 10 maximum (`--joueurs 10`).
- Sous Linux, ce jeu tourne avec Proton : Windows Server est plus sûr.

Pour les jeux 9 à 17, les dossiers cités se trouvent dans `/opt/luncher/servers/NOM/` (Linux) ou `C:\LuncherServeur\servers\NOM\` (Windows), où `NOM` est le nom court du jeu : `conan`, `sonsforest`, `forest`, `icarus`, `7days`, `fivem`, `ets2`, `nightingale` ou `windrose`. Arrêtez le serveur avant de modifier un fichier.

### 18. Project Zomboid

**Il faut** : 4 Go de RAM minimum (8 conseillés), 10 Go de disque. **Ports** : 16261, 16262 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 18
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 18
```

- En jeu : **Rejoindre**, avec l'adresse `IP_DU_SERVEUR` et le port `16261`.
- Administrateur : compte `admin`, mot de passe affiché par `sudo luncher infos zomboid`.
- Le premier démarrage crée la carte : patientez quelques minutes.

### 19. V Rising

**Il faut** : 8 Go de RAM minimum (16 conseillés), 10 Go de disque. **Ports** : 9876, 9877 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 19
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 19
```

- En jeu : **Play Online**, puis **Direct Connect** vers `IP_DU_SERVEUR:9876`.
- Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton.
- Règles du jeu : `donnees/Settings/ServerGameSettings.json` (à copier depuis `VRisingServer_Data/StreamingAssets/Settings`).

### 20. Soulmask

**Il faut** : 16 Go de RAM minimum (24 conseillés), 30 Go de disque. **Ports** : 8777, 27065 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 20
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 20
```

- En jeu : cherchez le nom du serveur, ou connectez-vous à `IP_DU_SERVEUR:8777`.
- Administrateur : mot de passe affiché par `sudo luncher infos soulmask`.
- La console d'administration (18888 TCP) reste fermée depuis Internet.

### 21. Satisfactory

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 7817 UDP et TCP, 8888 TCP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 21
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 21
```

- En jeu : **Gestionnaire de serveurs**, **Ajouter un serveur**, adresse `IP_DU_SERVEUR`, port `7817`.
- **Réclamez le serveur tout de suite** (nom et mot de passe administrateur) : tant que ce n'est pas fait, la première personne qui le trouve peut le prendre.
- La partie et le mot de passe des joueurs se règlent dans le jeu.

### 22. Don't Starve Together

**Il faut** : 2 Go de RAM, 5 Go de disque, et un **jeton Klei** gratuit. **Ports** : 10999, 27019, 8769 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 22
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 22
```

- Jeton : connectez-vous sur [accounts.klei.com](https://accounts.klei.com), **Jeux**, **Don't Starve Together**, **Serveurs**, puis copiez le jeton demandé à l'installation.
- En jeu : **Parcourir les parties**, cherchez le nom du serveur.
- Monde de surface seulement (pas les grottes).

### 23. ARK: Survival Evolved

**Il faut** : 8 Go de RAM minimum (16 conseillés), 60 Go de disque. **Ports** : 7779, 7780, 27017 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 23
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 23
```

- En jeu : liste des serveurs non officiels, ou favoris Steam avec `IP_DU_SERVEUR:27017`.
- Carte : dans **Modifier les réglages** (TheIsland, TheCenter, Ragnarok, Valguero_P...).
- C'est l'ancien ARK. Pour le nouveau, prenez le numéro 1.

### 24. Abiotic Factor

**Il faut** : 8 Go de RAM minimum (16 conseillés), 10 Go de disque. **Ports** : 7837, 27075 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 24
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 24
```

- En jeu : cherchez le nom du serveur, ou connectez-vous à `IP_DU_SERVEUR:7837`.
- 6 joueurs par défaut.
- Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton.

### 25. Core Keeper

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 27085 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 25
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 25
```

- En jeu : **Rejoindre une partie** avec le **code de partie** affiché par `sudo luncher infos corekeeper`.
- Pas de mot de passe : ne donnez le code qu'à vos amis.

### 26. Unturned

**Il faut** : 4 Go de RAM minimum (8 conseillés), 10 Go de disque. **Ports** : 27095, 27096 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 26
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 26
```

- En jeu : **Play**, **Connect**, adresse `IP_DU_SERVEUR`, port `27095`.
- Liste publique : il faut un jeton Steam ([steamcommunity.com/dev/managegameservers](https://steamcommunity.com/dev/managegameservers), jeu `304930`). Sans jeton, la connexion directe suffit.
- Carte : dans **Modifier les réglages** (PEI, Washington, Yukon, Russia, Germany).

### 27. Terraria

**Il faut** : 2 Go de RAM, 2 Go de disque. **Ports** : 7777 TCP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 27
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 27
```

- En jeu : **Multijoueur**, **Rejoindre via IP**, `IP_DU_SERVEUR`, port `7777`.
- Le monde (taille moyenne) est créé au premier démarrage.
- Sous Windows, le composant Microsoft XNA 4.0 est installé automatiquement.

### 28. Vintage Story

**Il faut** : 4 Go de RAM minimum (8 conseillés), 5 Go de disque. **Ports** : 42420 TCP et UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 28
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 28
```

- En jeu : **Multijoueur**, **Ajouter un serveur**, `IP_DU_SERVEUR:42420`.
- Chaque joueur doit posséder le jeu. Le serveur, lui, se télécharge gratuitement.
- Le moteur .NET nécessaire est installé automatiquement.

### 29. Garry's Mod

**Il faut** : 4 Go de RAM minimum (8 conseillés), 10 Go de disque. **Ports** : 27215 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 29
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 29
```

- En jeu : ouvrez la console et tapez `connect IP_DU_SERVEUR:27215`.
- Liste publique : jeton Steam ([steamcommunity.com/dev/managegameservers](https://steamcommunity.com/dev/managegameservers), jeu `4000`).
- Addons : dossier `garrysmod/addons`. Mode de départ : bac à sable.

### 30. Counter-Strike 2

**Il faut** : 4 Go de RAM minimum (8 conseillés), 60 Go de disque. **Ports** : 27115 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 30
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 30
```

- **Jeton Steam à créer** (jeu `730`) sur [steamcommunity.com/dev/managegameservers](https://steamcommunity.com/dev/managegameservers) : sans lui, les joueurs d'Internet peuvent être refusés.
- En jeu : ouvrez la console et tapez `connect IP_DU_SERVEUR:27115`.
- Carte : dans **Modifier les réglages** (de_dust2, de_mirage, de_inferno...).

### 31. Left 4 Dead 2

**Il faut** : 2 Go de RAM minimum (4 conseillés), 15 Go de disque. **Ports** : 27315 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 31
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 31
```

- En jeu : ouvrez la console et tapez `connect IP_DU_SERVEUR:27315`.
- Carte de départ : `c1m1_hotel` (première campagne).
- Addons : dossier `left4dead2/addons`.

### 32. Factorio

**Il faut** : 2 Go de RAM, 2 Go de disque. **Linux seulement**. **Ports** : 34197 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 32
```

- En jeu : **Multijoueur**, **Se connecter à une adresse**, `IP_DU_SERVEUR:34197`.
- La carte est créée au premier démarrage.
- Chaque joueur doit posséder le jeu. Sous Windows Server, ce jeu n'est pas proposé : le serveur gratuit n'existe que pour Linux.

### 33. Arma Reforger

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque. **Ports** : 2001, 17787 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 33
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 33
```

- En jeu : cherchez le nom du serveur, ou **Connexion directe** vers `IP_DU_SERVEUR:2001`.
- Scénario et mods : fichier `donnees/config.json` (`scenarioId`, `mods`).
- RCON (19999 UDP) reste fermé depuis Internet.

### 34. DayZ

**Il faut** : 8 Go de RAM minimum (16 conseillés), 20 Go de disque, et un **compte Steam qui possède DayZ**. **Ports** : 2302 à 2305, 27416 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 34
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 34
```

- L'installation demande le **nom de compte Steam**, puis SteamCMD demande le mot de passe et le code Steam Guard. Luncher ne les lit pas et ne les garde pas : seul le nom est enregistré.
- Conseil : utilisez un compte réservé au serveur (avec DayZ dessus), pas votre compte de jeu.
- Installation depuis le VPS seulement (pas depuis Discord).
- Si Steam redemande la connexion (mise à jour en échec) : `sudo luncher desinstaller dayz` puis réinstallez.
- En jeu : connexion à `IP_DU_SERVEUR`, port `2302`.

### 35. SCUM

**Il faut** : 12 Go de RAM minimum (24 conseillés), 30 Go de disque. **Ports** : 7042 à 7044 UDP.

Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 35
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 35
```

- En jeu : connectez-vous à `IP_DU_SERVEUR:7044` (le port de jeu **plus 2**).
- Réglages avancés : `SCUM/Saved/Config/WindowsServer/ServerSettings.ini`.
- Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton.

Pour les jeux 18 à 35, l'import automatique d'une partie n'existe pas encore : arrêtez le serveur, puis copiez vos fichiers avec WinSCP dans `/opt/luncher/servers/NOM/` (Linux) ou `C:\LuncherServeur\servers\NOM\` (Windows). La sauvegarde automatique fonctionne normalement. Seuls **Terraria**, **Vintage Story** et **Factorio** ont pu être démarrés en essai (sous Linux) ; les autres, pas encore : signalez tout problème.

### Plusieurs jeux sur la même machine

Lancez la commande de chaque jeu, l'une après l'autre. Les ports par défaut sont tous différents : ils ne se gênent pas. Additionnez la RAM nécessaire.

### Personnaliser l'installation

Ajoutez ces options à la fin de la commande :

| Option | Exemple |
|---|---|
| Nom du serveur | `--nom "Mon serveur"` |
| Mot de passe des joueurs (sauf Minecraft, Rust et FiveM) | `--mdp "MotDePasse"` |
| Nombre de joueurs | `--joueurs 10` |
| Minecraft avec mods | `--fabric --version 26.3` |
| Port principal | `--port 8300` |
| Clé FiveM, jeton Steam (The Forest, Euro Truck) | `--jeton VOTRE_CLE` |
| Messages Discord | `--discord "LIEN_DU_WEBHOOK"` |
| Redémarrage et sauvegarde chaque jour | `--redemarrage 05:00` |
| Mettre votre partie ([avec WinSCP](#importer-votre-partie-avec-winscp)) | `--sauvegarde` |
| Ne pas poser la question de la partie | `--sans-sauvegarde` |
| Répondre à chaque question | `--questions` |

Exemple complet :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 3 --nom "Mon serveur" --mdp "MotDePasse" --joueurs 10 --redemarrage 05:00
```

## Pas à pas : première fois sous Linux

1. Sur votre PC, ouvrez le Terminal ou PowerShell et connectez-vous au VPS :

   ```bash
   ssh root@ADRESSE_IP_DU_VPS
   ```

2. Collez la commande du jeu choisi et appuyez sur Entrée. À la question sur votre partie, appuyez encore sur Entrée si vous partez de zéro.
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

### Fermer PuTTY sans rien arrêter

- **Les serveurs de jeux** sont des services : ils continuent de tourner quand vous fermez PuTTY.
- **Le menu et les installations** s'ouvrent automatiquement dans `screen`. Si PuTTY se ferme en pleine installation, elle continue.

Pour retrouver votre session, reconnectez-vous et tapez :

```bash
sudo luncher
```

Pour quitter sans arrêter ce qui est en cours : `Ctrl+A`, puis `D`. Pour voir les sessions ouvertes : `sudo screen -ls`.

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

Les ports sont ouverts automatiquement avec UFW, firewalld, iptables et le pare-feu Windows. Si vous avez écrit vos propres règles **nftables**, le programme l'indique et c'est à vous d'y ajouter les ports.

Le programme ouvre les ports sur la machine. Beaucoup d'hébergeurs (OVH, AWS, Azure, Oracle, Hetzner...) ont en plus leur propre pare-feu : ouvrez-y les mêmes ports, avec le même protocole. À la maison, redirigez-les sur votre box.

Les ports d'administration (RCON, API) ne sont pas ouverts : ils ne servent pas à jouer.

| Jeu | Port d'administration |
|---|---|
| ARK | 27020 TCP |
| Palworld | 8212 TCP |
| Rust | 28016 TCP |
| Conan Exiles | 25575 TCP |
| 7 Days to Die | 8081 TCP (accessible seulement depuis la machine) |

Si votre VPS n'a aucun pare-feu, ces ports peuvent être visibles d'Internet pour ARK, Palworld et Conan Exiles. Gardez le long mot de passe administrateur créé automatiquement.

## Importer votre partie avec WinSCP

Vous avez déjà un monde sur votre PC ou sur un autre serveur ? Déposez-le, le programme le décompresse, le reconnaît et le met à la bonne place. Un dossier, une archive **.rar** ou une archive **.zip** conviennent (pas de .7z, pas de mot de passe sur l'archive). Une archive `.rar` en plusieurs morceaux marche aussi : déposez tous les morceaux ensemble. Vous pouvez aussi l'envoyer [depuis Discord](#bot-discord--commander-vos-serveurs-depuis-discord).

### Pendant l'installation (VPS OVH ou autre)

1. Lancez la commande d'installation du jeu, avec PuTTY.
2. À la question **Avez-vous déjà une partie à mettre sur ce serveur ?**, tapez `o`. Le programme affiche le dossier exact et vous attend.
3. Sur votre PC, faites un clic droit sur votre sauvegarde ([laquelle ?](#quel-fichier-prendre-pour-chaque-jeu)) puis **Ajouter à l'archive** pour créer un `.rar`. Fermez le jeu avant.
4. Ouvrez [WinSCP](https://winscp.net/eng/download.php) et connectez-vous comme avec PuTTY :

   | Case | À mettre |
   |---|---|
   | Protocole de fichier | SFTP |
   | Nom d'hôte | l'adresse IP du VPS |
   | Numéro de port | 22 |
   | Nom d'utilisateur | celui de PuTTY : `ubuntu`, `debian` ou `root` |
   | Mot de passe | le même que dans PuTTY |

   <img src="docs/captures/winscp-connexion.png" alt="Fenêtre de connexion WinSCP : SFTP, adresse du VPS, port 22, utilisateur et mot de passe" width="560">

   La première fois, WinSCP demande si vous faites confiance au serveur : cliquez sur **Accepter**.

   <img src="docs/captures/winscp-cle.png" alt="Avertissement de première connexion : bouton Accepter" width="400">

5. Cliquez dans la partie droite de WinSCP (le VPS) et appuyez sur **Ctrl + O**. Collez le dossier affiché par le programme, puis **OK** :

   ```
   /opt/luncher/importer/<jeu>
   ```

   <img src="docs/captures/winscp-dossier.png" alt="Fenêtre Ouvrir le répertoire, avec le dossier de dépôt Windrose" width="420">

   Faites glisser votre archive de gauche (votre PC) à droite (le VPS), puis cliquez sur **OK** :

   <img src="docs/captures/winscp-envoyer.png" alt="Fenêtre Envoyer de WinSCP : bouton OK" width="700">

   Votre fichier apparaît à droite : le transfert est fini.

   <img src="docs/captures/winscp-fini.png" alt="Archive arrivée dans le dossier de dépôt du VPS" width="700">

6. Revenez dans PuTTY et appuyez sur **Entrée**. L'installation continue, et le serveur démarre avec votre partie.

<img src="docs/captures/importer.png" alt="Importation d'une archive .rar pendant l'installation : dossier exact, décompression, monde reconnu" width="700">

### Sur un serveur déjà installé

Tapez `sudo luncher`, le numéro du jeu, puis **Importer une partie**. Ou directement :

```bash
sudo luncher importer windrose
```

Le serveur s'arrête, la partie actuelle est gardée dans `/opt/luncher/backups/<jeu>`, puis la vôtre prend sa place et le serveur redémarre. En cas d'erreur, l'ancienne partie est remise.

Le fichier est déjà ailleurs sur le VPS ? Ajoutez son chemin : `sudo luncher importer windrose /home/ubuntu/MaSauvegarde.rar`

Sous Windows Server, le dossier est `C:\LuncherServeur\importer\<jeu>`. Copiez-y l'archive par le Bureau à distance.

### Quel fichier prendre pour chaque jeu

L'import automatique couvre les jeux 1 à 17.

Pour ouvrir un de ces dossiers sur votre PC : touches **Windows + R**, collez le chemin, Entrée.

| Jeu | Où sur votre PC | À prendre | Dossier de dépôt sur le VPS |
|---|---|---|---|
| ARK | `...\steamapps\common\ARK Survival Ascended\ShooterGame\Saved\SavedArksLocal` | Le dossier de la carte, ex. `TheIsland_WP` | `/opt/luncher/importer/ark` |
| Minecraft Java | `%APPDATA%\.minecraft\saves` | Le dossier du monde | `/opt/luncher/importer/minecraft` |
| Palworld | `%LOCALAPPDATA%\Pal\Saved\SaveGames\<numéro Steam>` | Le dossier de 32 lettres et chiffres (avec `Level.sav`) | `/opt/luncher/importer/palworld` |
| Rust | Pas de partie solo | Le dossier `server/<nom>` d'un autre serveur | `/opt/luncher/importer/rust` |
| Valheim | `%USERPROFILE%\AppData\LocalLow\IronGate\Valheim\worlds_local` | Le dossier du monde, ou ses fichiers `.db` et `.fwl` | `/opt/luncher/importer/valheim` |
| Enshrouded | `%USERPROFILE%\Saved Games\keen games\Enshrouded\default` | `world0.ksd` (`world1.ksd` pour le 2e monde). Avant la 1.0 : les fichiers `3ad85aea...` | `/opt/luncher/importer/enshrouded` |
| Hytale | `%APPDATA%\Hytale\UserData\Saves` | Le dossier du monde | `/opt/luncher/importer/hytale` |
| Farming Simulator 25 | `Documents\My Games\FarmingSimulator2025` | Le dossier `savegame1` (ou 2, 3...) | `/opt/luncher/importer/fs25` |
| Conan Exiles | `...\steamapps\common\Conan Exiles\ConanSandbox\Saved` | `game_0.db` | `/opt/luncher/importer/conan` |
| Sons of the Forest | `%USERPROFILE%\AppData\LocalLow\Endnight\SonsOfTheForest\Saves\<numéro>\Multiplayer` | Le dossier à 10 chiffres | `/opt/luncher/importer/sonsforest` |
| The Forest | `%USERPROFILE%\AppData\LocalLow\SKS\TheForest\<numéro>\Multiplayer` | Le dossier `Slot1` (ou 2, 3...) | `/opt/luncher/importer/forest` |
| Icarus | `%LOCALAPPDATA%\Icarus\Saved\PlayerData\<numéro>\Prospects` | `<nom>.json`, sans le renommer | `/opt/luncher/importer/icarus` |
| 7 Days to Die | `%APPDATA%\7DaysToDie` | Le dossier `Saves`, et `GeneratedWorlds` pour une carte aléatoire | `/opt/luncher/importer/7days` |
| FiveM | Votre ancien serveur | Le dossier `resources`, avec `server.cfg` à côté | `/opt/luncher/importer/fivem` |
| Euro Truck Simulator 2 | `Documents\Euro Truck Simulator 2` | `server_packages.sii` et `server_packages.dat` | `/opt/luncher/importer/ets2` |
| Nightingale | Pas de copie possible depuis un PC | Voir ci-dessous | `/opt/luncher/importer/nightingale` |
| **Windrose** | `%LOCALAPPDATA%\R5\Saved\SaveProfiles\<profil>` | Le dossier `RocksDB_v2_Backups` | `/opt/luncher/importer/windrose` |

### Windrose : le bon dossier

1. Ouvrez votre monde une fois avec le jeu à jour, puis quittez **par le menu du jeu**.
2. Prenez `RocksDB_v2_Backups`. **Pas** `RocksDB_v2` : ce n'est qu'une copie de travail, refaite à chaque démarrage.
3. Ne renommez rien et n'ouvrez pas les fichiers `..._Latest.zip` : le serveur les lit tels quels.

Le programme place le monde dans `R5/Saved/SaveProfiles/Default/RocksDB_v2_Backups/Worlds/<numéro du monde>` et inscrit ce numéro dans `ServerDescription.json` (`WorldIslandId`). Sans cela, le serveur créerait un monde vide. Vos personnages restent sur votre PC.

### À savoir avant de transférer

- **Votre personnage ne suit pas toujours.** Sur ARK, Palworld, Sons of the Forest et The Forest, l'hôte d'une partie solo peut recommencer à zéro : rangez vos objets dans des coffres avant de copier.
- **Mêmes mods, même version** : installez sur le serveur les mods utilisés dans votre partie.
- **Conan Exiles** : l'ancien `game.db` n'est pas accepté. Ouvrez-le une fois avec le jeu à jour, il créera `game_0.db`.
- **Palworld** : les sauvegardes Xbox / Game Pass ne marchent pas. `WorldOption.sav` est laissé de côté, car il ferait ignorer les réglages du serveur.
- **Rust** : une sauvegarde faite avant le dernier « wipe » obligatoire est ignorée par le jeu.
- **Nightingale** : installez un serveur neuf et connectez-vous le premier, le jeu propose alors d'apporter vos royaumes. Seul le dossier `DedicatedServer` d'un autre serveur peut être déposé.
- **Euro Truck et FiveM** n'ont pas de partie à proprement parler : on importe la carte et les mods exportés, ou les ressources. La base de données FiveM se transfère à part.

## Redémarrages et mises à jour automatiques

| Situation | Ce qui se passe |
|---|---|
| Le jeu plante | Relance après 10 secondes, puis de plus en plus espacée (5 minutes maximum) |
| Le VPS ou Windows redémarre | Les serveurs se relancent seuls |
| Le VPS s'éteint | Les mondes sont sauvegardés, puis les jeux arrêtés proprement |
| Une mise à jour sort (sauf Farming Simulator) | Vérification toutes les 30 minutes, préavis de 2 minutes, sauvegarde, mise à jour, relance |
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

### Bot Discord : commander vos serveurs depuis Discord

Le bot ajoute des commandes `/` à votre serveur Discord. Vous pouvez installer un jeu, le démarrer, l'arrêter, le mettre à jour, et même envoyer votre archive de sauvegarde, sans ouvrir PuTTY.

**Installation (une seule fois) :**

1. Ouvrez https://discord.com/developers/applications, cliquez sur **New Application**, donnez un nom puis **Create**.
2. Menu **Bot**, à gauche : **Reset Token**, puis **Copy**. Ce jeton est secret : qui l'a contrôle votre bot.
3. Sur le VPS, tapez `sudo luncher`, puis `B`. Collez le jeton (dans PuTTY : clic droit) et appuyez sur Entrée.
4. Le programme affiche un lien : ouvrez-le, choisissez votre serveur Discord, puis **Autoriser**.
5. Revenez dans PuTTY et appuyez sur Entrée. Tapez `/` dans un salon : les commandes sont là.

Si le VPS est neuf, ouvrez d'abord le menu sans rien installer :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash
```

| Commande | Effet |
|---|---|
| `/install` | Installe un jeu, avec votre sauvegarde si vous joignez l'archive |
| `/start`, `/stop`, `/restart` | Démarre, arrête, redémarre |
| `/update` | Met à jour le jeu |
| `/backup` | Sauvegarde le monde |
| `/import` | Remplace la partie par votre archive `.rar` ou `.zip` |
| `/status` | État de tous les serveurs |
| `/info` | Adresse et mots de passe, visibles seulement par vous |
| `/logs` | Fin du journal, visible seulement par vous |
| `/command` | Envoie une commande au jeu (quand le jeu le permet) |
| `/mods` | Liste, cherche, ajoute, retire ou met à jour des mods |
| `/ports` | Ouvre ou ferme les ports |
| `/hytale-code` | Lien et code de connexion Hytale |
| `/uninstall` | Supprime un serveur, en gardant une sauvegarde du monde |

**Envoyer une sauvegarde :** tapez `/import`, choisissez le jeu, puis l'option `sauvegarde` et votre archive. [Quel fichier prendre ?](#quel-fichier-prendre-pour-chaque-jeu)

- **Archive trop lourde ?** Discord limite chaque fichier (environ 10 Mo sans Nitro). Trois solutions :
  1. **Couper l'archive en morceaux** (jusqu'à 10, soit environ 90 Mo). Dans WinRAR, fenêtre **Ajouter à l'archive**, écrivez `9 MB` dans la case de découpage en volumes. Dans Discord, joignez `.part1.rar` dans `sauvegarde`, `.part2.rar` dans `morceau2`, et ainsi de suite.
  2. **Passer par WinSCP** : déposez l'archive [dans le dossier du jeu](#importer-votre-partie-avec-winscp), puis lancez `/import` sans rien joindre. Il n'y a pas de limite de taille.
  3. **Donner un lien** de téléchargement direct dans l'option `lien`.
- **Plusieurs parties dans l'archive ?** Le bot les affiche avec un numéro : relancez en remplissant `partie`.

**Qui peut s'en servir ?** Seulement les administrateurs de votre serveur Discord. Pour autoriser un rôle : **Paramètres du serveur > Intégrations > votre bot**. Attention : ces personnes peuvent arrêter ou supprimer vos serveurs.

**Particularités :** Minecraft demande `contrat` sur True, et FiveM sa clé dans `cle`. Farming Simulator 25 s'installe et se met à jour depuis le VPS, car il demande votre clé GIANTS ; les autres commandes marchent.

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

Pour ajouter des mods : voir [Mods ARK](#mods-ark).

## Mods CurseForge

### Tous les mods, jeu par jeu

Le **[catalogue complet](docs/mods/README.md)** donne le nom, l'identifiant et le lien de tous les mods que nous avons pu relever :

| Jeu | Mods | Source |
|---|---|---|
| [ARK: Survival Ascended](docs/mods/ark.md) | 4648 | CurseForge |
| [Minecraft (Fabric)](docs/mods/minecraft.md) | 34439 | Modrinth |
| [Palworld](docs/mods/palworld.md) | 74 | CurseForge et Thunderstore |
| [Rust](docs/mods/rust.md) | 1520 | uMod |
| [Valheim](docs/mods/valheim.md) | 7045 | Thunderstore |
| [Hytale](docs/mods/hytale.md) | 67 | CurseForge et Thunderstore |
| [Conan Exiles](docs/mods/conan.md) | 6034 | Steam Workshop |
| [Sons of the Forest](docs/mods/sonsforest.md) | 328 | sotf-mods.com et Thunderstore |
| [The Forest](docs/mods/forest.md) | 133 | ModAPI |
| [Euro Truck Simulator 2](docs/mods/ets2.md) | 29961 | Steam Workshop |
| [Windrose](docs/mods/windrose.md) | 7 | Thunderstore |

**Chercher un mod sans quitter PuTTY** : dans l'écran des mods d'un jeu, tapez `?` puis un mot en anglais, par exemple `? map`. Ou en commande :

```bash
sudo luncher mods ark chercher map
sudo luncher mods ark ajouter 1081192
```

<img src="docs/captures/ark-chercher.png" alt="Recherche du mot map dans les mods ARK : ID, nom et description" width="700">

Sur Discord : `/mods`, action **chercher**, puis le mot.

- Pour ARK, CurseForge ne permet pas de copier sa liste entière. Un mod manque ? Son ID, écrit sur sa page, marche aussi.
- Enshrouded, Icarus, 7 Days to Die, Nightingale et FiveM n'ont pas de catalogue ouvert : gardez les listes plus bas et leurs liens.
- Ne mettez pas tout : 2 ou 3 mods à la fois. Trop de mods empêchent le serveur de démarrer.

### Comment ils s'installent

| Jeu | Mods CurseForge |
|---|---|
| ARK | Automatique : donnez le numéro (ID), le serveur télécharge le mod |
| Hytale | À déposer à la main dans le dossier `Server/mods` |
| Palworld | À déposer à la main, **Windows Server seulement** |
| Minecraft | À déposer à la main, après avoir activé Fabric |
| Rust | Pas sur CurseForge : [plugins uMod](#mods-rust), automatiques par leur nom |
| Valheim | Pas sur CurseForge : [mods Thunderstore](#mods-valheim), automatiques par leur nom |
| Conan Exiles, Euro Truck Simulator 2 | Sur le Workshop Steam : [Conan](#mods-conan-exiles), [Euro Truck](#mods-euro-truck-simulator-2) |
| FiveM | Ressources sur GitHub : [liste](#mods-fivem) |
| 7 Days to Die, Icarus, Windrose | À déposer à la main : [7 Days](#mods-7-days-to-die), [Icarus](#mods-icarus), [Windrose](#mods-windrose) |
| Sons of the Forest, The Forest, Nightingale | Peu de mods pour serveur : [Sons](#mods-sons-of-the-forest), [The Forest](#mods-the-forest), [Nightingale](#mods-nightingale) |
| Enshrouded | Avec Kiln ou ShroudForge, à déposer à la main : [liste](#mods-enshrouded) |
| Farming Simulator 25 | Pas gérés par ce programme |

### Mods ARK

Dans le menu : `sudo luncher`, puis `1`, puis **Mods CurseForge**. Tapez les ID voulus, puis `0` pour finir et redémarrer.

<img src="docs/captures/ark-mods.png" alt="Liste des mods ARK avec leur ID, les mods actifs sont cochés" width="700">

Ou en commande :

```bash
sudo luncher mods ark ajouter 929420 928793
sudo luncher redemarrer ark
```

- Tout autre mod fonctionne aussi : son ID (**Project ID**) est écrit sur sa page CurseForge.
- Commencez par 2 ou 3 mods, et un seul pour ranger les dinos.
- Retirer un mod supprime ses objets et ses créatures du monde.

<details><summary><b>Voir les 38 mods ARK et leur ID</b></summary>

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `928793` | [Pelayori's Cryo Storage](https://www.curseforge.com/ark-survival-ascended/mods/cryopods) | Cryopodes, terminal et pistolet cryo |
| `942024` | [Dino Depot](https://www.curseforge.com/ark-survival-ascended/mods/dino-depot) | Range dinos et créatures sans cryopode |
| `933099` | [Super Cryo Storage](https://www.curseforge.com/ark-survival-ascended/mods/super-cryo-storage) | Range et déploie les dinos très vite |
| `935408` | [Der Dino Finder](https://www.curseforge.com/ark-survival-ascended/mods/der-dino-finder) | Bouton sur la mini-carte pour trouver les dinos |
| `929420` | [Super Spyglass Plus](https://www.curseforge.com/ark-survival-ascended/mods/super-spyglass-plus) | Longue-vue : niveau, stats et mutations |
| `928708` | [Custom Dino Levels](https://www.curseforge.com/ark-survival-ascended/mods/custom-dino-levels) | Répartition des niveaux des dinos sauvages |
| `941697` | [Better Breeding](https://www.curseforge.com/ark-survival-ascended/mods/better-breeding) | Les bébés gardent les meilleures stats |
| `928548` | [Shiny! Dinos Ascended](https://www.curseforge.com/ark-survival-ascended/mods/shiny-ascended) | Dinos colorés rares à apprivoiser |
| `928597` | [Automated Ark](https://www.curseforge.com/ark-survival-ascended/mods/automated-ark) | Automatise les tâches répétitives |
| `928501` | [Solo Farm Mod](https://www.curseforge.com/ark-survival-ascended/mods/solo-farm-mod) | Aide à récolter en solo |
| `928621` | [Utilities Plus](https://www.curseforge.com/ark-survival-ascended/mods/utilities-plus) | Outils réutilisables |
| `939228` | [QoL+](https://www.curseforge.com/ark-survival-ascended/mods/qol) | Petites améliorations de confort |
| `940022` | [Pull It!](https://www.curseforge.com/ark-survival-ascended/mods/pull-it) | Prend les ressources des coffres pour fabriquer |
| `929110` | [TG Stacking Mod 10000-90](https://www.curseforge.com/ark-survival-ascended/mods/tg-stacking-mod-10000-90) | Piles de 10 000, poids -90 % |
| `929800` | [TG Stacking Mod 1000-50](https://www.curseforge.com/ark-survival-ascended/mods/tg-stacking-mod-1000-50) | Piles de 1 000, poids -50 % |
| `930494` | [Upgrade Station](https://www.curseforge.com/ark-survival-ascended/mods/upgrade-station) | Améliore armes, armures et selles |
| `929912` | [Ez's Engram Unlocker](https://www.curseforge.com/ark-survival-ascended/mods/ez-engram-unlocker) | Débloque les engrammes |
| `929578` | [AP: Death Recovery](https://www.curseforge.com/ark-survival-ascended/mods/ap-death-recovery) | Structure qui rend vos objets après la mort |
| `929902` | [Death Inventory Keeper](https://www.curseforge.com/ark-survival-ascended/mods/death-inventory-keeper) | Garde vos objets à la mort |
| `950421` | [Items Plus Ascended](https://www.curseforge.com/ark-survival-ascended/mods/items-plus-ascended) | Objets supplémentaires |
| `1222937` | [Map Unlocker](https://www.curseforge.com/ark-survival-ascended/mods/map-unlocker) | Débloque toute la mini-carte |
| `940975` | [Cybers Structures QoL+](https://www.curseforge.com/ark-survival-ascended/mods/cybers-structures) | Structures avec options de confort |
| `950914` | [Awesome Teleporters!](https://www.curseforge.com/ark-survival-ascended/mods/awesometeleporters) | Téléporteurs |
| `931047` | [AutoDoors](https://www.curseforge.com/ark-survival-ascended/mods/autodoors) | Portes automatiques |
| `946694` | [Klinger Additional Rustic Building](https://www.curseforge.com/ark-survival-ascended/mods/klinger-additional-rustic-building) | Construction rustique |
| `940786` | [Wall'n'Floor Decor](https://www.curseforge.com/ark-survival-ascended/mods/wallnfloor-decor) | Décoration murs et sols |
| `939604` | [RR-Homedeco and more!](https://www.curseforge.com/ark-survival-ascended/mods/rr-homedeco-and-more) | Décoration de maison |
| `962813` | [RR-Floating Platforms](https://www.curseforge.com/ark-survival-ascended/mods/rr-floating-platforms) | Plateformes flottantes |
| `941145` | [Greenhouse Glass Fix](https://www.curseforge.com/ark-survival-ascended/mods/greenhouse-glass-fix) | Verre de serre transparent |
| `927131` | [Additions Ascended: Brachiosaurus](https://www.curseforge.com/ark-survival-ascended/mods/additions-ascended-brachiosaurus) | Brachiosaure |
| `912902` | [Additions Ascended: Deinosuchus](https://www.curseforge.com/ark-survival-ascended/mods/additions-ascended-deinosuchus) | Deinosuchus |
| `926259` | [Additions Ascended: Acrocanthosaurus](https://www.curseforge.com/ark-survival-ascended/mods/additions-ascended-acro) | Acrocanthosaure |
| `900062` | [Additions Ascended: Ceratosaurus](https://www.curseforge.com/ark-survival-ascended/mods/aaceratosaurus_test) | Cératosaure |
| `914844` | [Additions Ascended: Deinotherium](https://www.curseforge.com/ark-survival-ascended/mods/additions-ascended-deinotherium) | Deinotherium |
| `930115` | [Gryphons](https://www.curseforge.com/ark-survival-ascended/mods/gryphons) | Griffons |
| `929489` | [Draconic Chronicles](https://www.curseforge.com/ark-survival-ascended/mods/draconic-chronicles) | Dragons et wyvernes |
| `929868` | [Admin Panel](https://www.curseforge.com/ark-survival-ascended/mods/admin-panel) | Panneau d'administration en jeu |
| `950341` | [ASA Notifications](https://www.curseforge.com/ark-survival-ascended/mods/asa-notifications) | Notifications aux joueurs par RCON |

</details>

### Mods Hytale

1. Téléchargez le mod sur sa page CurseForge.
2. Déposez le fichier dans `/opt/luncher/servers/hytale/Server/mods` (Windows : `C:\LuncherServeur\servers\hytale\Server\mods`).
3. Redémarrez : `sudo luncher redemarrer hytale`.

<details><summary><b>Voir les 15 mods Hytale et leur ID</b></summary>

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `1405415` | [Simple Claims](https://www.curseforge.com/hytale/mods/simple-claims) | Protège les terrains des joueurs |
| `1428614` | [LuckPerms](https://www.curseforge.com/hytale/mods/luckperms) | Permissions et groupes |
| `1418291` | [AdminUI](https://www.curseforge.com/hytale/mods/adminui) | Gère le serveur avec des fenêtres |
| `1430352` | [BetterMap](https://www.curseforge.com/hytale/mods/bettermap) | Carte améliorée, grottes comprises |
| `1423494` | [EyeSpy](https://www.curseforge.com/hytale/mods/eyespy) | Infos sur ce que vous regardez |
| `1420179` | [Overstacked](https://www.curseforge.com/hytale/mods/overstacked) | Piles d'objets plus grandes |
| `1420866` | [Simply Trash](https://www.curseforge.com/hytale/mods/simply-trash) | Poubelle à objets |
| `1413287` | [Where this at?](https://www.curseforge.com/hytale/mods/where-this-at) | Cherche et range dans tous les coffres |
| `1428922` | [Vein Mining](https://www.curseforge.com/hytale/mods/veinmining) | Mine un filon entier d'un coup |
| `1431645` | [RPG Leveling And Stats/Skills](https://www.curseforge.com/hytale/mods/rpg-leveling-and-stats) | Expérience, niveaux et compétences |
| `1432519` | [EasyHunger](https://www.curseforge.com/hytale/mods/easyhunger) | Faim et soif |
| `1412197` | [Violet's Furnishings](https://www.curseforge.com/hytale/mods/violets-furnishings) | Meubles |
| `1420553` | [Macaw's Hy Paths](https://www.curseforge.com/hytale/mods/macaws-hy-paths) | Chemins et pavés |
| `1423634` | [MultipleHUD](https://www.curseforge.com/hytale/mods/multiplehud) | Plusieurs affichages à la fois |
| `1417152` | [Spellbook](https://www.curseforge.com/hytale/mods/spellbook) | Fonctions communes |

</details>

### Mods Palworld

⚠️ Les mods côté serveur ne marchent que sur la version **Windows** du serveur : c'est une limite du jeu ([documentation officielle](https://docs.palworldgame.com/settings-and-operation/mod/)). Sous Linux, ils ne se chargent pas.

1. Faites une sauvegarde (menu, choix `5`), puis arrêtez le serveur (choix `2`).
2. Téléchargez le mod sur sa page CurseForge et décompressez-le.
3. Déposez-le selon son type :
   - **Fichiers .pak** : dans `C:\LuncherServeur\servers\palworld\Pal\Content\Paks\~mods` (créez le dossier `~mods`).
   - **Mods UE4SS** : installez d'abord [UE4SS, version Palworld](https://github.com/Okaetsu/RE-UE4SS/releases) dans `C:\LuncherServeur\servers\palworld\Pal\Binaries\Win64`, puis déposez le dossier du mod dans `C:\LuncherServeur\servers\palworld\Pal\Binaries\Win64\ue4ss\Mods`.
4. Démarrez le serveur (choix `1`).

- « Serveur et chaque joueur » : tous les joueurs doivent installer le même mod.
- Ajoutez un mod à la fois. Lisez sa page : certains demandent un réglage en plus.
- Une mise à jour du jeu peut casser un mod. Si le serveur ne démarre plus, retirez le mod. Pour couper tous les mods UE4SS, retirez `dwmapi.dll` du dossier `Win64`.

<details><summary><b>Voir les 17 mods Palworld et leur ID</b></summary>

**UE4SS, serveur seulement**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `1328795` | [Admin Commands](https://www.curseforge.com/palworld/lua-code-mods/admin-commands) | Commandes : objets, Pals, téléportation |
| `1444696` | [Set Home](https://www.curseforge.com/palworld/lua-code-mods/set-home) | Les joueurs enregistrent leur maison (!home) |
| `1444680` | [Starter Kit](https://www.curseforge.com/palworld/lua-code-mods/starter-kit-advanced-kit-system) | Kit de départ pour les nouveaux |
| `1454041` | [RewardsEngine](https://www.curseforge.com/palworld/lua-code-mods/rewardsengine) | Rangs et récompenses d'activité |
| `1068421` | [PalZones](https://www.curseforge.com/palworld/lua-code-mods/palzones) | Zones avec ou sans dégâts (PvP activé) |
| `1354559` | [Technology Block](https://www.curseforge.com/palworld/lua-code-mods/technology-block-server-side) | Bloque des technologies |
| `1605920` | [Better Base Range](https://www.curseforge.com/palworld/lua-code-mods/better-base-range) | Agrandit la zone de la base |
| `1180416` | [Extended Base Range](https://www.curseforge.com/palworld/lua-code-mods/extended-base-range) | Agrandit la zone (un seul des deux) |
| `969219` | [Infinite Weight In Camp](https://www.curseforge.com/palworld/blueprint-code-mods/infinite-weight-in-camp) | Pas de limite de poids dans la base |
| `1058834` | [True Monster Rancher](https://www.curseforge.com/palworld/lua-code-mods/tmr) | Plus d'objets au ranch (avec PalSchema) |

**UE4SS, serveur et chaque joueur**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `1807639` | [Shared Progress](https://www.curseforge.com/palworld/lua-code-mods/shared-progress) | Niveau et technologies partagés en guilde |
| `1610586` | [Multi Pals](https://www.curseforge.com/palworld/lua-code-mods/multi-pals) | Plusieurs Pals sortis en même temps |
| `1637225` | [Universal Base Storage](https://www.curseforge.com/palworld/cpp-code-mods/universal-base-storage) | Matériaux partagés entre les bases |
| `1675178` | [Powered Appliances](https://www.curseforge.com/palworld/lua-code-mods/powered-appliances-server-singleplayer-ue4ss) | Frigos et chauffages électriques |

**Fichiers .pak, serveur seulement**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `1052991` | [Cake Fast Breed Farm](https://www.curseforge.com/palworld/patch-pak-mods/cake-fast-breed-farm) | Œufs plus rapides à la ferme |
| `1001638` | [Wood Breed Farm](https://www.curseforge.com/palworld/patch-pak-mods/wood-breed-farm-egg) | Œufs avec du bois au lieu de gâteaux |

**Fichiers .pak, serveur et chaque joueur**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `1605950` | [Less Restrictive Building](https://www.curseforge.com/palworld/patch-pak-mods/less-restrictive-building-pak) | Construire partout, sans limite |

</details>

### Mods Minecraft

Le serveur officiel ne charge aucun mod. Il faut **Fabric**, que le programme installe pour vous.

**Nouveau serveur avec mods.** Linux :

```bash
curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash -s -- 2 --eula --fabric --version 26.3
```

Windows Server :

```powershell
& ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 2 --eula --fabric --version 26.3
```

**Serveur déjà installé** : menu, `2`, **Mods CurseForge**, puis acceptez d'activer Fabric. Ou en commande : `sudo luncher mods minecraft activer`. Votre monde est gardé.

**Ajouter un mod :**

1. Sur la page du mod, onglet **Files**, prenez le fichier pour **Fabric** et pour la **version de Minecraft de votre serveur**.
2. Déposez le fichier `.jar` dans `/opt/luncher/servers/minecraft/mods` (Windows : `C:\LuncherServeur\servers\minecraft\mods`).
3. Redémarrez : `sudo luncher redemarrer minecraft`.

- Commencez par **Fabric API** : presque tous les mods la demandent.
- « Serveur seulement » : les joueurs n'ont rien à installer. « Serveur et chaque joueur » : chacun installe Fabric et le même mod.
- Avec Fabric, Minecraft ne change plus de version tout seul, car un mod ne marche que pour la sienne. Tous les mods de la liste existent pour la 26.3.
- Ne passez jamais un monde existant à une version plus ancienne : il serait abîmé.
- Ajoutez les mods de monde **avant** de créer le monde.
- Si le serveur ne démarre plus, le journal nomme le mod en cause ou celui qui manque : `sudo luncher journal minecraft`.

<details><summary><b>Voir les 28 mods Minecraft et leur ID</b></summary>

**À installer d'abord**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `306612` | [Fabric API](https://www.curseforge.com/minecraft/mc-mods/fabric-api) | Demandée par presque tous les mods |

**Performances (serveur seulement)**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `360438` | [Lithium](https://www.curseforge.com/minecraft/mc-mods/lithium) | Accélère le serveur |
| `550579` | [ServerCore](https://www.curseforge.com/minecraft/mc-mods/servercore) | Réduit les ralentissements |
| `256717` | [Clumps](https://www.curseforge.com/minecraft/mc-mods/clumps) | Regroupe les billes d'expérience |
| `663477` | [Let Me Despawn](https://www.curseforge.com/minecraft/mc-mods/let-me-despawn) | Retire les monstres en trop |
| `548115` | [Alternate Current](https://www.curseforge.com/minecraft/mc-mods/alternate-current) | Redstone plus rapide |
| `361579` | [spark](https://www.curseforge.com/minecraft/mc-mods/spark) | Trouve la cause des ralentissements |

**Administration (serveur seulement)**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `404578` | [Flan](https://www.curseforge.com/minecraft/mc-mods/flan) | Protège les terrains des joueurs |
| `491137` | [Ledger](https://www.curseforge.com/minecraft/mc-mods/ledger) | Historique : qui a cassé ou pris quoi |
| `475964` | [Essential Commands](https://www.curseforge.com/minecraft/mc-mods/essential-commands) | Commandes /home, /tpa, /warp, /spawn |
| `225608` | [WorldEdit](https://www.curseforge.com/minecraft/mc-mods/worldedit) | Grandes constructions en quelques commandes |
| `634062` | [No Chat Reports](https://www.curseforge.com/minecraft/mc-mods/no-chat-reports) | Messages non signalables à Mojang |

**Confort (serveur seulement)**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `349559` | [FallingTree](https://www.curseforge.com/minecraft/mc-mods/falling-tree) | Coupe un arbre entier d'un coup |
| `325471` | [Inventory Sorting](https://www.curseforge.com/minecraft/mc-mods/inventory-sorting) | Trie les coffres par double-clic |
| `348831` | [Double Doors](https://www.curseforge.com/minecraft/mc-mods/double-doors) | Ouvre les deux portes (avec Collective) |
| `342623` | [Healing Campfire](https://www.curseforge.com/minecraft/mc-mods/healing-campfire) | Le feu de camp soigne (avec Collective) |
| `342584` | [Collective](https://www.curseforge.com/minecraft/mc-mods/collective) | Bibliothèque des deux mods ci-dessus |

**Nouveau monde (serveur seulement)**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `513688` | [Terralith](https://www.curseforge.com/minecraft/mc-mods/terralith) | Nouveaux paysages et grottes |
| `591388` | [Incendium](https://www.curseforge.com/minecraft/mc-mods/incendium) | Nether enrichi |
| `570354` | [Nullscape](https://www.curseforge.com/minecraft/mc-mods/nullscape) | End plus varié |
| `636540` | [Structory](https://www.curseforge.com/minecraft/mc-mods/structory) | Nouvelles structures |
| `936015` | [Lithostitched](https://www.curseforge.com/minecraft/mc-mods/lithostitched) | Bibliothèque de certains mods de monde |

**Serveur et chaque joueur**

| ID CurseForge | Mod | Utilité |
|---|---|---|
| `245755` | [Waystones](https://www.curseforge.com/minecraft/mc-mods/waystones) | Pierres de téléportation (avec Balm) |
| `531761` | [Balm](https://www.curseforge.com/minecraft/mc-mods/balm) | Bibliothèque de Waystones |
| `274259` | [Carry On](https://www.curseforge.com/minecraft/mc-mods/carry-on) | Porte les coffres et les animaux |
| `252848` | [Nature's Compass](https://www.curseforge.com/minecraft/mc-mods/natures-compass) | Boussole pour trouver un biome |
| `248787` | [AppleSkin](https://www.curseforge.com/minecraft/mc-mods/appleskin) | Affiche la valeur de la nourriture |
| `324717` | [Jade](https://www.curseforge.com/minecraft/mc-mods/jade) | Infos sur ce que vous regardez |

</details>

### Mods Rust

Les mods Rust s'appellent des **plugins**. Ils ne sont pas sur CurseForge mais sur [uMod](https://umod.org/games/rust), et n'ont **pas d'ID** : on utilise leur nom. Les joueurs n'ont rien à installer.

Dans le menu : `sudo luncher`, puis `4`, puis **Plugins (uMod)**. Tapez les noms voulus.

Ou en commande :

```bash
sudo luncher mods rust ajouter Vanish NTeleportation Backpacks
```

Le programme fait le reste : il installe Oxide (qui charge les plugins) au premier ajout, redémarre le serveur, puis télécharge et vérifie chaque plugin. Les suivants se chargent sans redémarrage. Tout autre plugin gratuit d'uMod marche aussi, avec le nom de son fichier sans `.cs`.

**Donner les droits.** Beaucoup de plugins ne font rien tant que vous n'avez pas donné le droit de les utiliser, serveur allumé :

```bash
sudo luncher commande rust "oxide.grant group default backpacks.use"
sudo luncher commande rust "oxide.grant user VOTRE_STEAMID vanish.allow"
```

La première ligne vaut pour tous les joueurs, la seconde pour une seule personne. Gardez les droits d'administration pour vous.

- **Réglages d'un plugin** : dans `/opt/luncher/servers/rust/oxide/config` (Windows : `C:\LuncherServeur\servers\rust\oxide\config`).
- **Retirer** : `sudo luncher mods rust retirer Vanish`. **Tout couper** : `sudo luncher mods rust desactiver`.
- **Mises à jour** : Oxide et les plugins se mettent à jour avec le jeu. Quand Rust sort une version, le programme attend celle d'Oxide, 24 heures au plus. Un plugin que vous avez modifié n'est jamais remplacé. Pour vérifier les plugins tout de suite : `sudo luncher mods rust maj`.
- Avec des plugins, le serveur apparaît dans l'onglet **Modded** du jeu.

<details><summary><b>Voir les 36 plugins Rust</b></summary>

**Administration**

| Nom à taper | Utilité | Droit à donner |
|---|---|---|
| [`Vanish`](https://umod.org/plugins/vanish) | Devenir invisible | `vanish.allow` |
| [`AdminRadar`](https://umod.org/plugins/admin-radar) | Voir joueurs et objets à travers les murs | `adminradar.allowed` |
| [`PlayerAdministration`](https://umod.org/plugins/player-administration) | Gérer les joueurs dans une fenêtre | `playeradministration.access.show` |
| [`InventoryViewer`](https://umod.org/plugins/inventory-viewer) | Voir l'inventaire d'un joueur | `inventoryviewer.allowed` |
| [`AdminHammer`](https://umod.org/plugins/admin-hammer) | Marteau : à qui est cette construction | `adminhammer.allow` |
| [`AdminLogger`](https://umod.org/plugins/admin-logger) | Journal des commandes des admins | voir sa page |
| [`NoGiveNotices`](https://umod.org/plugins/no-give-notices) | Cache les messages de don d'objets | voir sa page |
| [`BetterChat`](https://umod.org/plugins/better-chat) | Titres et couleurs dans le chat | voir sa page |

**Confort des joueurs**

| Nom à taper | Utilité | Droit à donner |
|---|---|---|
| [`NTeleportation`](https://umod.org/plugins/nteleportation) | Maisons et téléportation (/home, /tpr) | voir sa page |
| [`Backpacks`](https://umod.org/plugins/backpacks) | Sac à dos en plus | `backpacks.use` |
| [`RemoverTool`](https://umod.org/plugins/remover-tool) | Supprimer ses constructions (/remove) | `removertool.normal` |
| [`BGrade`](https://umod.org/plugins/bgrade) | Améliore les murs dès la pose | `bgrade.all` |
| [`AutoDoors`](https://umod.org/plugins/auto-doors) | Ferme les portes toutes seules | `autodoors.use` |
| [`FurnaceSplitter`](https://umod.org/plugins/furnace-splitter) | Répartit le minerai dans les fours | `furnacesplitter.use` |
| [`SortButton`](https://umod.org/plugins/sort-button) | Bouton pour trier les coffres | `sortbutton.use` |
| [`QuickSort`](https://umod.org/plugins/quick-sort) | Range l'inventaire en un clic | `quicksort.use` |
| [`BuildingWorkbench`](https://umod.org/plugins/building-workbench) | Établi actif dans toute la base | `buildingworkbench.use` |
| [`BlueprintShare`](https://umod.org/plugins/blueprint-share) | Plans partagés avec l'équipe | `blueprintshare.use` |
| [`AutomaticAuthorization`](https://umod.org/plugins/automatic-authorization) | Autorise l'équipe aux armoires et tourelles | `automaticauthorization.use` |
| [`Skins`](https://umod.org/plugins/skins) | Changer l'apparence des objets | `skins.use` |
| [`VehicleLicence`](https://umod.org/plugins/vehicle-license) | Acheter et appeler ses véhicules | `vehiclelicence.use` |

**Fabrication et butin**

| Nom à taper | Utilité | Droit à donner |
|---|---|---|
| [`InstantCraft`](https://umod.org/plugins/instant-craft) | Fabrication immédiate | `instantcraft.use` |
| [`CraftingController`](https://umod.org/plugins/crafting-controller) | Règle la vitesse de fabrication | voir sa page |
| [`BetterLoot`](https://umod.org/plugins/better-loot) | Change le contenu des caisses | voir sa page |
| [`ZLevelsRemastered`](https://umod.org/plugins/zlevels-remastered) | Niveaux de récolte et de fabrication | voir sa page |

**PvE et protection**

| Nom à taper | Utilité | Droit à donner |
|---|---|---|
| [`TruePVE`](https://umod.org/plugins/true-pve) | Règles PvE et PvP | voir sa page |
| [`ZoneManager`](https://umod.org/plugins/zone-manager) | Zones avec leurs propres règles | voir sa page |
| [`AntiOfflineRaid`](https://umod.org/plugins/anti-offline-raid) | Moins de dégâts si le joueur est absent | voir sa page |
| [`WipeProtection`](https://umod.org/plugins/wipe-protection) | Pas de raid juste après un wipe | voir sa page |
| [`NoEscape`](https://umod.org/plugins/no-escape) | Pas de téléportation pendant un raid | voir sa page |

**Événements et boutique**

| Nom à taper | Utilité | Droit à donner |
|---|---|---|
| [`RaidableBases`](https://umod.org/plugins/raidable-bases) | Bases à attaquer avec des PNJ | voir sa page |
| [`DangerousTreasures`](https://umod.org/plugins/dangerous-treasures) | Coffres au trésor gardés | voir sa page |
| [`GuardedCrate`](https://umod.org/plugins/guarded-crate) | Caisses gardées par des scientifiques | voir sa page |
| [`HumanNPC`](https://umod.org/plugins/human-npc) | Personnages non joueurs | voir sa page |
| [`ServerRewards`](https://umod.org/plugins/server-rewards) | Points à gagner et à dépenser | voir sa page |
| [`ImageLibrary`](https://umod.org/plugins/image-library) | Images, utilisé par d'autres plugins | voir sa page |

</details>

### Mods Valheim

Les mods Valheim viennent de [Thunderstore](https://thunderstore.io/c/valheim/). Ils n'ont **pas d'ID** : on utilise leur nom.

Dans le menu : `sudo luncher`, puis `5`, puis **Mods (Thunderstore)**. Tapez les noms voulus.

Ou en commande :

```bash
sudo luncher mods valheim ajouter ServersideQoL ServersideQoL_JustSleep
```

Le programme installe BepInEx (qui charge les mods), les mods et ceux dont ils dépendent, puis redémarre le serveur. Pour un mod qui n'est pas dans la liste, tapez `Auteur-Nom`, comme dans l'adresse de sa page.

**Qui doit installer le mod ?**

- **Serveur seulement** : les joueurs n'ont rien à faire, même sur console.
- **Serveur et chaque joueur** : chaque joueur installe le même mod, dans la même version, avec [r2modman](https://thunderstore.io/package/ebkr/r2modman/). Sinon, il risque de ne pas pouvoir se connecter. Impossible sur console.

À savoir :

- **Avant d'ajouter un mod de contenu**, faites une sauvegarde : `sudo luncher sauvegarder valheim`. Si vous le retirez plus tard, ses objets et ses constructions disparaissent du monde.
- **Réglages** : dans `/opt/luncher/servers/valheim/BepInEx/config` (Windows : `C:\LuncherServeur\servers\valheim\BepInEx\config`). Ils sont créés au premier démarrage avec le mod.
- **Versions** : elles ne changent pas toutes seules, pour rester les mêmes que chez les joueurs. Pour prendre les dernières : `sudo luncher mods valheim maj`.
- **Retirer** : `sudo luncher mods valheim retirer EpicLoot`. **Tout couper** : `sudo luncher mods valheim desactiver`.
- **Après une mise à jour de Valheim**, un mod peut bloquer le serveur. Lancez `maj`, ou `desactiver` en attendant.

<details><summary><b>Voir les 36 mods Valheim</b></summary>

**Serveur seulement : les joueurs n'ont rien à installer**

| Nom | Utilité |
|---|---|
| [`ArgusMagnus-ServersideQoL`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL/) | Base des mods ServersideQoL ci-dessous |
| [`ArgusMagnus-ServersideQoL_AutoStore`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_AutoStore/) | Range les objets dans les coffres proches |
| [`ArgusMagnus-ServersideQoL_AutoProcess`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_AutoProcess/) | Remplit fours et moulins tout seul |
| [`ArgusMagnus-ServersideQoL_ContainerSigns`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_ContainerSigns/) | Panneaux sur les coffres |
| [`ArgusMagnus-ServersideQoL_AutoDoors`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_AutoDoors/) | Ferme les portes toutes seules |
| [`ArgusMagnus-ServersideQoL_AutoMapTables`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_AutoMapTables/) | Cartes mises à jour toutes seules |
| [`ArgusMagnus-ServersideQoL_TameAssist`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_TameAssist/) | Aide pour les animaux apprivoisés |
| [`ArgusMagnus-ServersideQoL_SmartDefense`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_SmartDefense/) | Balistes qui épargnent les joueurs |
| [`ArgusMagnus-ServersideQoL_JustSleep`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_JustSleep/) | Vote pour passer la nuit |
| [`ArgusMagnus-ServersideQoL_PortalProgression`](https://thunderstore.io/c/valheim/p/ArgusMagnus/ServersideQoL_PortalProgression/) | Minerais dans les portails selon les boss |
| [`nwesterhausen-DiscordConnector`](https://thunderstore.io/c/valheim/p/nwesterhausen/DiscordConnector/) | Événements du jeu sur Discord |
| [`DooDesch-ServerPasswordOnce`](https://thunderstore.io/c/valheim/p/DooDesch/ServerPasswordOnce/) | Mot de passe demandé une seule fois |
| [`JereKuusela-Cron_Job`](https://thunderstore.io/c/valheim/p/JereKuusela/Cron_Job/) | Commandes automatiques programmées |
| [`JereKuusela-Expand_World_Prefabs`](https://thunderstore.io/c/valheim/p/JereKuusela/Expand_World_Prefabs/) | Règles d'apparition (avancé) |

**Serveur et administrateur seulement**

| Nom | Utilité |
|---|---|
| [`JereKuusela-Server_devcommands`](https://thunderstore.io/c/valheim/p/JereKuusela/Server_devcommands/) | Commandes pour les administrateurs |
| [`JereKuusela-Upgrade_World`](https://thunderstore.io/c/valheim/p/JereKuusela/Upgrade_World/) | Ajoute du contenu aux zones explorées |

**Serveur et chaque joueur : confort**

| Nom | Utilité |
|---|---|
| [`Advize-PlantEverything`](https://thunderstore.io/c/valheim/p/Advize/PlantEverything/) | Planter baies, champignons, arbres |
| [`shudnal-ExtraSlots`](https://thunderstore.io/c/valheim/p/shudnal/ExtraSlots/) | Emplacements d'inventaire en plus |
| [`Vapok-AdventureBackpacks`](https://thunderstore.io/c/valheim/p/Vapok/AdventureBackpacks/) | Sacs à dos |
| [`MSchmoecker-MultiUserChest`](https://thunderstore.io/c/valheim/p/MSchmoecker/MultiUserChest/) | Coffre ouvert à plusieurs |
| [`SpikeHimself-XPortal`](https://thunderstore.io/c/valheim/p/SpikeHimself/XPortal/) | Choisir la destination des portails |
| [`OdinPlus-TeleportEverything`](https://thunderstore.io/c/valheim/p/OdinPlus/TeleportEverything/) | Téléporter animaux, chariots, bateaux |
| [`MathiasDecrock-PlanBuild`](https://thunderstore.io/c/valheim/p/MathiasDecrock/PlanBuild/) | Plans de construction à copier |
| [`TastyChickenLegs-AutomaticFuel`](https://thunderstore.io/c/valheim/p/TastyChickenLegs/AutomaticFuel/) | Feux et fours alimentés tout seuls |
| [`Searica-AdvancedTerrainModifiers`](https://thunderstore.io/c/valheim/p/Searica/AdvancedTerrainModifiers/) | Terrassement plus précis |
| [`Grantapher-ValheimPlus_Grantapher_Temporary`](https://thunderstore.io/c/valheim/p/Grantapher/ValheimPlus_Grantapher_Temporary/) | Valheim Plus : très nombreux réglages |

**Serveur et chaque joueur : contenu**

| Nom | Utilité |
|---|---|
| [`RandyKnapp-EpicLoot`](https://thunderstore.io/c/valheim/p/RandyKnapp/EpicLoot/) | Objets magiques et enchantements |
| [`Therzie-Warfare`](https://thunderstore.io/c/valheim/p/Therzie/Warfare/) | Nouvelles armes |
| [`Therzie-Armory`](https://thunderstore.io/c/valheim/p/Therzie/Armory/) | Nouvelles armures |
| [`Therzie-Monstrum`](https://thunderstore.io/c/valheim/p/Therzie/Monstrum/) | Nouveaux monstres |
| [`OdinPlus-OdinArchitect`](https://thunderstore.io/c/valheim/p/OdinPlus/OdinArchitect/) | Nouvelles constructions |
| [`Marlthon-OdinShip`](https://thunderstore.io/c/valheim/p/Marlthon/OdinShip/) | Nouveaux bateaux |
| [`Marlthon-SeaAnimals`](https://thunderstore.io/c/valheim/p/Marlthon/SeaAnimals/) | Animaux marins |
| [`RockerKitten-BoneAppetit`](https://thunderstore.io/c/valheim/p/RockerKitten/BoneAppetit/) | Nouveaux plats |
| [`shudnal-Seasons`](https://thunderstore.io/c/valheim/p/shudnal/Seasons/) | Quatre saisons |
| [`warpalicious-More_World_Locations_AIO`](https://thunderstore.io/c/valheim/p/warpalicious/More_World_Locations_AIO/) | Nouveaux lieux et donjons |

</details>

Les noms et les ID ont été vérifiés le 22 décembre 2026.

### Mods Conan Exiles

⚠️ Prenez seulement des mods pour la version **Enhanced** : les anciens (« Legacy ») ne marchent pas. Chaque joueur doit avoir les mêmes mods.

1. Sur votre PC, abonnez-vous au mod sur sa page Steam et laissez Steam le télécharger.
2. Ouvrez `steamapps/workshop/content/440900/ID_DU_MOD` dans votre dossier Steam et copiez le fichier `.pak`.
3. Déposez-le sur le serveur, dans `/opt/luncher/servers/conan/ConanSandbox/Mods` (Linux) ou `C:\LuncherServeur\servers\conan\ConanSandbox\Mods` (Windows). Créez le dossier s'il n'existe pas.
4. Redémarrez le serveur. Le programme remplit `modlist.txt` tout seul ; pour changer l'ordre de chargement, déplacez ses lignes.

<details><summary><b>Voir les 29 mods Conan Exiles</b></summary>

**Administration**

| ID Steam | Mod | Utilité |
|---|---|---|
| `3725018456` | [Pippi](https://steamcommunity.com/sharedfiles/filedetails/?id=3725018456) | Gestion des joueurs, kits, téléportations |
| `3722388367` | [ModControlPanel](https://steamcommunity.com/sharedfiles/filedetails/?id=3722388367) | Panneau de réglages des autres mods |
| `3721090132` | [Tot ! Enhanced Sudo](https://steamcommunity.com/sharedfiles/filedetails/?id=3721090132) | Outils et droits pour les administrateurs |

**Confort**

| ID Steam | Mod | Utilité |
|---|---|---|
| `3720915336` | [Stacksize Plus](https://steamcommunity.com/sharedfiles/filedetails/?id=3720915336) | Piles d'objets plus grandes |
| `3720948133` | [Unlock Plus](https://steamcommunity.com/sharedfiles/filedetails/?id=3720948133) | Plus de recettes et de savoirs débloqués |
| `3719513784` | [Simple Minimap](https://steamcommunity.com/sharedfiles/filedetails/?id=3719513784) | Mini-carte avec repères |
| `3718655125` | [Lore & Loot Highlight](https://steamcommunity.com/sharedfiles/filedetails/?id=3718655125) | Met en valeur les objets à ramasser |
| `3719621216` | [Twin-Bar](https://steamcommunity.com/sharedfiles/filedetails/?id=3719621216) | Deux objets par case de raccourci |
| `3719642461` | [Xevyr's Hearthstone](https://steamcommunity.com/sharedfiles/filedetails/?id=3719642461) | Retour au lit une fois par heure |
| `3718614759` | [Inventory Compactor](https://steamcommunity.com/sharedfiles/filedetails/?id=3718614759) | Range et regroupe l'inventaire |
| `3721568940` | [Full Body Loot](https://steamcommunity.com/sharedfiles/filedetails/?id=3721568940) | Récupère l'équipement des vaincus |

**Compagnons**

| ID Steam | Mod | Utilité |
|---|---|---|
| `3720904511` | [Better Thralls](https://steamcommunity.com/sharedfiles/filedetails/?id=3720904511) | Thralls améliorés |
| `3720276614` | [+5 Followers](https://steamcommunity.com/sharedfiles/filedetails/?id=3720276614) | Cinq compagnons de plus |
| `3718523921` | [Follower Remote](https://steamcommunity.com/sharedfiles/filedetails/?id=3718523921) | Ordres aux compagnons par raccourcis |
| `3720737911` | [Extended Thrall Stats](https://steamcommunity.com/sharedfiles/filedetails/?id=3720737911) | Statistiques détaillées des thralls |
| `3718878457` | [Proximity Party](https://steamcommunity.com/sharedfiles/filedetails/?id=3718878457) | Barres de vie des thralls proches |
| `3720753923` | [Player Ignores Follower Collision](https://steamcommunity.com/sharedfiles/filedetails/?id=3720753923) | Vos thralls ne vous bloquent plus |
| `3721273439` | [Heroic Thralls](https://steamcommunity.com/sharedfiles/filedetails/?id=3721273439) | Huit thralls uniques à trouver |

**Niveaux**

| ID Steam | Mod | Utilité |
|---|---|---|
| `3725469752` | [Level 300 - Enhanced](https://steamcommunity.com/sharedfiles/filedetails/?id=3725469752) | Niveau maximum 300 |
| `3720326124` | [EAA - Enhanced Perks & Level](https://steamcommunity.com/sharedfiles/filedetails/?id=3720326124) | Niveau 300 et bonus (un seul des deux) |

**Construction et objets**

| ID Steam | Mod | Utilité |
|---|---|---|
| `3720921242` | [Fashionist](https://steamcommunity.com/sharedfiles/filedetails/?id=3720921242) | Changer l'apparence des armures |
| `3755091710` | [Less Building Restrictions](https://steamcommunity.com/sharedfiles/filedetails/?id=3755091710) | Moins de limites de pose (+ ModControlPanel) |
| `3720763208` | [Enhanced Builder](https://steamcommunity.com/sharedfiles/filedetails/?id=3720763208) | Trois séries de construction |
| `3721019326` | [Desert Town](https://steamcommunity.com/sharedfiles/filedetails/?id=3721019326) | Construire une ville du désert |
| `3721991191` | [Shani's Spoils](https://steamcommunity.com/sharedfiles/filedetails/?id=3721991191) | Objets décoratifs variés |
| `3718199031` | [Armory and Arsenal](https://steamcommunity.com/sharedfiles/filedetails/?id=3718199031) | Nouvelles armes et armures |
| `3721926604` | [Highmane's Arsenal](https://steamcommunity.com/sharedfiles/filedetails/?id=3721926604) | Plus de 2 000 objets |
| `3718368769` | [Exiles Fishing](https://steamcommunity.com/sharedfiles/filedetails/?id=3718368769) | Pêche |
| `2859352199` | [WR-Critters: Horses & More](https://steamcommunity.com/sharedfiles/filedetails/?id=2859352199) | Chevaux et montures |

</details>

### Mods Sons of the Forest

⚠️ Prévu surtout pour **Windows Server**. Sous Linux, les versions récentes de RedLoader peuvent bloquer le démarrage du serveur.

1. Arrêtez le serveur et faites une sauvegarde.
2. Décompressez [RedLoader](https://github.com/ToniMacaroni/RedLoader/releases) dans `C:\LuncherServeur\servers\sonsforest`, à côté de `SonsOfTheForestDS.exe`.
3. Décompressez le mod dans le sous-dossier `Mods`, puis démarrez le serveur.
4. « Serveur et chaque joueur » : les joueurs installent aussi RedLoader et les mêmes versions.

Pour tout couper, retirez `version.dll` du dossier du serveur.

<details><summary><b>Voir les 19 mods Sons of the Forest</b></summary>

**Serveur seulement**

| Mod | Utilité |
|---|---|
| [Kelvin Fireproof](https://sotf-mods.com/mods/gasbandit/kelvin-fireproof) | Kelvin ne brûle plus |

**Serveur et administrateur**

| Mod | Utilité |
|---|---|
| [DedicatedSuperuser](https://sotf-mods.com/mods/glad0s/dedicatedsuperuser) | Commandes d'administrateur en jeu |

**Serveur ; lisez la page pour les joueurs**

| Mod | Utilité |
|---|---|
| [Multiplayer Anti-Cheat](https://sotf-mods.com/mods/mpac/multiplayer-anti-cheat) | Anti-triche, protection des bases |
| [VailSpawnControl](https://sotf-mods.com/mods/glad0s/vailspawncontrol) | Retire ou remplace des ennemis |
| [TreeRegrowChanger](https://sotf-mods.com/mods/glad0s/treeregrowchanger) | Pourcentage d'arbres qui repoussent |
| [EarlyLegacyMutants](https://sotf-mods.com/mods/ananasloll3/earlylegacymutants) | Anciens mutants dès le début |
| [Helikopter Mod](https://sotf-mods.com/mods/eisbrecher18/helikopter-mod) | Hélicoptère |

**Serveur et chaque joueur**

| Mod | Utilité |
|---|---|
| [LRC Loot Respawn Control](https://sotf-mods.com/mods/glad0s/lootrespawncontrol) | Contrôle la réapparition des objets |
| [Chronos](https://sotf-mods.com/mods/cyace84/chronos) | Durée des jours et des saisons |
| [Freshwater is Drinkable](https://sotf-mods.com/mods/brutechiefton/freshwaterisdrinkable) | Eau courante potable |
| [Knight V on Golf Carts](https://sotf-mods.com/mods/brutechiefton/knight-v-on-golf-cart) | Range les Knight V sur la voiturette |
| [Bring the Printer](https://sotf-mods.com/mods/shokocc/bring-the-printer) | Imprimante 3D à la base |
| [Captives](https://sotf-mods.com/mods/shokocc/captives) | Capturer des cannibales |
| [Joyride](https://sotf-mods.com/mods/shokocc/joyride) | Conduire les engins de l'île |
| [Gone Fishing](https://sotf-mods.com/mods/shokocc/gone-fishing) | Pêche |
| [Garden Beds](https://sotf-mods.com/mods/shokocc/garden-beds) | Potagers |
| [Water Wells](https://sotf-mods.com/mods/shokocc/water-wells) | Puits |
| [Companion Medic](https://sotf-mods.com/mods/gasbandit/companion-medic) | Soigner Kelvin et Virginia |
| [Modern Minimap](https://sotf-mods.com/mods/shokocc/minimap) | Mini-carte |

</details>

### Mods The Forest

⚠️ **Windows Server seulement**, et à réserver aux habitués : ModAPI est un programme à fenêtre qui modifie les fichiers du jeu. Une mise à jour du serveur peut effacer cette modification.

1. Arrêtez le serveur et faites une sauvegarde.
2. Téléchargez ModAPI et les mods sur [la page du serveur dédié](https://modapi.survivetheforest.net/game/TheForestDedicatedServer/).
3. Dans ModAPI, choisissez le dossier `C:\LuncherServeur\servers\forest`, cochez les mods et lancez l'installation.
4. Démarrez le serveur depuis `luncher`.

<details><summary><b>Voir les 9 mods The Forest</b></summary>

**Serveur (ModAPI)**

| Mod | Utilité |
|---|---|
| [DS Command Console](https://modapi.survivetheforest.net/mod/95/ds-command-console) | Console de commandes |
| [DS Players List](https://modapi.survivetheforest.net/mod/92/ds-players-list) | Liste des joueurs, expulser et bannir |
| [DS Ban List](https://modapi.survivetheforest.net/mod/93/ds-ban-list) | Liste des bannis |
| [DS WhiteList](https://modapi.survivetheforest.net/mod/99/ds-whitelist) | Liste des joueurs autorisés |
| [DS Log Viewer](https://modapi.survivetheforest.net/mod/94/ds-log-viewer) | Journal dans la fenêtre du serveur |
| [DS Discord Webhook Info](https://modapi.survivetheforest.net/mod/131/ds-discord-webhook-info) | Arrivées et départs sur Discord |
| [DS Live Web Map](https://modapi.survivetheforest.net/mod/134/ds-live-web-map-extern-webserver) | Carte des joueurs (site web à part) |
| [DS Kill instead of despawn](https://modapi.survivetheforest.net/mod/130/ds-kill-instead-of-despawn) | Les ennemis meurent au lever du jour |
| [Respawning Enemies DS](https://modapi.survivetheforest.net/mod/168/respawning-enemies-ds) | Réapparition des ennemis |

</details>

### Mods Icarus

Le serveur et tous les joueurs doivent avoir le même fichier.

1. Installez [Icarus Mod Manager](https://github.com/Jimk72/Icarus_Software) sur votre PC et ajoutez-y les mods.
2. Le programme les réunit dans un fichier `.pak`, dans le dossier `Icarus\Content\Paks\mods` de votre jeu.
3. Copiez ce fichier sur le serveur, dans `/opt/luncher/servers/icarus/Icarus/Content/Paks/mods` (Linux) ou `C:\LuncherServeur\servers\icarus\Icarus\Content\Paks\mods` (Windows). Le dossier s'écrit en minuscules.
4. Redémarrez le serveur.

Prenez un seul mod de vitesse de fabrication.

<details><summary><b>Voir les 18 mods Icarus</b></summary>

**Fichier .pak : serveur et chaque joueur**

| Mod | Utilité |
|---|---|
| [Turret Variants](https://github.com/AgentKush/Icarus-mods/tree/main/Turret_Variants) | 15 tourelles automatiques |
| [Hardcore Rebalance Pack](https://github.com/AgentKush/Icarus-mods/tree/main/Hardcore_Rebalance_Pack) | Survie bien plus difficile |
| [Performance Optimizer](https://github.com/AgentKush/Icarus-mods/tree/main/Performance_Optimizer) | Monde allégé, moins de créatures |
| [Extended Wire and Pipe Tool](https://github.com/AgentKush/Icarus-mods/tree/main/Extended_Wire_and_Pipe_Tool) | Câbles et tuyaux 10 fois plus longs |
| [Linked Storage](https://github.com/AgentKush/Icarus-mods/tree/main/Linked_Storage) | Range et fabrique depuis les coffres |

**À assembler avec Icarus Mod Manager**

| Mod | Utilité |
|---|---|
| [Stack Size Overhaul](https://github.com/AgentKush/Icarus-mods/tree/main/Stack_Size_Overhaul) | Piles 3 à 5 fois plus grandes |
| [Lightweight Hauling](https://github.com/AgentKush/Icarus-mods/tree/main/Lightweight_Hauling) | Ressources deux fois moins lourdes |
| [No Food Spoilage](https://github.com/AgentKush/Icarus-mods/tree/main/No_Food_Spoilage) | La nourriture ne pourrit plus |
| [Faster Harvest Tools](https://github.com/AgentKush/Icarus-mods/tree/main/Faster_Harvest_Tools) | Récolte doublée |
| [Faster Crafting](https://github.com/AgentKush/Icarus-mods/tree/main/Faster_Crafting) | Fabrication 2 fois plus rapide |
| [Better Mission Rewards](https://github.com/AgentKush/Icarus-mods/tree/main/Better_Mission_Rewards) | Récompenses de mission doublées |
| [Taming & Tames Overhaul](https://github.com/AgentKush/Icarus-mods/tree/main/Taming_Tames_Overhaul) | Apprivoisement 3 fois plus rapide |
| [Fish and Farming Boost](https://github.com/AgentKush/Icarus-mods/tree/main/Fish_Farming_Boost) | Cultures et pêche améliorées |
| [Easier Corpse Runs](https://github.com/AgentKush/Icarus-mods/tree/main/Easier_Corpse_Runs) | Retour au corps plus facile |
| [Passive Ore Extractor Drills](https://github.com/AgentKush/Icarus-mods/tree/main/Passive_Ore_Extractor_Drills) | 23 foreuses automatiques |
| [Hidden Building Pieces](https://github.com/AgentKush/Icarus-mods/tree/main/Hidden_Building_Pieces) | 20 pièces de construction en plus |
| [Workshop Recyclers](https://github.com/AgentKush/Icarus-mods/tree/main/Workshop_Recyclers) | Recycle les objets |
| [Exotic Economy Overhaul](https://github.com/AgentKush/Icarus-mods/tree/main/Exotic_Economy_Overhaul) | Conversion des monnaies et matériaux |

</details>

### Mods 7 Days to Die

Ces mods s'installent **sur le serveur seulement** : les joueurs n'ont rien à faire. Prenez la version V3.

1. Faites une sauvegarde, arrêtez le serveur, puis téléchargez le mod sur sa page et décompressez-le.
2. Déposez son dossier (celui qui contient `ModInfo.xml`) dans `/opt/luncher/servers/7days/Mods` (Linux) ou `C:\LuncherServeur\servers\7days\Mods` (Windows).
3. Démarrez le serveur.

Ne supprimez pas les dossiers `TFP_` déjà présents dans `Mods` : ils viennent du jeu.

<details><summary><b>Voir les 25 mods 7 Days to Die</b></summary>

**Serveur seulement : confort**

| Mod | Utilité |
|---|---|
| [The Mountain Backpack](https://7daystodiemods.com/mods/nika-the-mountain-backpack-128-slots-server-sided-and-eac-friendly) | Sac de 128 cases à fabriquer |
| [AGF - Backpack 120](https://7daystodiemods.com/mods/agf-backpack-120-v35) | Sac de 120 cases (un seul sac) |
| [Chaotic's Big Stacks](https://7daystodiemods.com/mods/chaotics-big-stacks) | Piles de 20 000 |
| [AGF - Simplified Stacks](https://7daystodiemods.com/mods/agf-simplified-stacks-v35) | Piles simplifiées (un seul des deux) |
| [AGF - Larger Storage Option](https://7daystodiemods.com/mods/agf-larger-storage-option-v35) | Coffres plus grands |
| [AGF - Vehicle Storage Plus](https://7daystodiemods.com/mods/agf-vehicle-storage-plus-v35) | Coffre des véhicules plus grand |
| [AGF - Fuel Auto Shut Off](https://7daystodiemods.com/mods/agf-fuel-auto-shut-off-v35) | Coupe le feu quand la fabrication finit |
| [AGF - Smelting Plus](https://7daystodiemods.com/mods/agf-smelting-plus-v35) | Troisième case de forge |
| [AGF - Lockable Stations](https://7daystodiemods.com/mods/agf-lockable-stations-v35) | Verrouiller les établis |
| [AGF - Purple Book](https://7daystodiemods.com/mods/agf-purple-book-v35) | Suivi des livres et magazines |

**Serveur seulement : jeu et construction**

| Mod | Utilité |
|---|---|
| [tehAon's Turret Resupply](https://7daystodiemods.com/mods/tehaons-turret-resupply-turrets-reload-from-your-ammo-boxes) | Tourelles rechargées par les coffres |
| [Craftable Working Dog House](https://7daystodiemods.com/mods/craftable-working-dog-house) | Niche avec un loup de garde |
| [Infinite Mining](https://7daystodiemods.com/mods/infinite-mining) | Blocs à miner sans fin |
| [Mining & Farming Blocks](https://7daystodiemods.com/mods/mining-farming-blocks-by-kaar) | Mines et cultures sans fin |
| [Indoor Farming](https://7daystodiemods.com/mods/jakmeister999s-indoor-farming) | Cultures en intérieur |
| [Craftable Workstation Tools](https://7daystodiemods.com/mods/pandas-craftable-workstation-tools) | Outils de forge et de cuisine |
| [Auto-Repairing Claim Doors](https://7daystodiemods.com/mods/auto-repairing-claim-doors) | Portes réparées dans votre zone |

**Serveur seulement : ennemis et événements**

| Mod | Utilité |
|---|---|
| [Mutant Monsters](https://7daystodiemods.com/mods/mutant-monsters) | Nouveaux monstres |
| [TLL Marauders](https://7daystodiemods.com/mods/tll-marauders-tactical-ai-bandits) | Bandits armés |
| [tehAon's Horde Reservoir](https://7daystodiemods.com/mods/tehaons-horde-reservoir-far-bigger-blood-moon-hordes-server-side) | Lunes de sang bien plus grosses |
| [Biome Hunters](https://7daystodiemods.com/mods/biome-hunters) | Chasseurs dans chaque biome |
| [Chaotic's World Events](https://7daystodiemods.com/mods/chaotics-world-events) | Événements réguliers sur la carte |
| [Chaotic's Cleared POIs](https://7daystodiemods.com/mods/chaotics-cleared-pois) | Marque les lieux nettoyés |
| [TLL Undercity](https://7daystodiemods.com/mods/tll-undercity-tunnels-and-caves) | Tunnels et grottes sous la carte |

**Serveur seulement : protection**

| Mod | Utilité |
|---|---|
| [Mod Removal Guard](https://7daystodiemods.com/mods/mod-removal-guard) | Protège le monde si un mod casse |

</details>

### Mods FiveM

Les joueurs n'ont rien à installer : ils reçoivent les ressources en se connectant.

1. Téléchargez la dernière version (**Releases**) sur la page GitHub et décompressez-la.
2. Déposez son dossier dans `/opt/luncher/servers/fivem/donnees/resources` (Linux) ou `C:\LuncherServeur\servers\fivem\donnees\resources` (Windows).
3. Ajoutez `ensure nom-du-dossier` à la fin de `donnees/server.cfg`. Mettez les bibliothèques avant les autres.
4. Redémarrez le serveur.

⚠️ ESX, QBCore et Qbox demandent aussi une base de données MySQL ou MariaDB, que ce programme n'installe pas. Suivez la documentation de la base choisie. vMenu et EasyAdmin marchent sans elle.

<details><summary><b>Voir les 16 mods FiveM</b></summary>

**Base (à choisir, une seule)**

| Mod | Utilité |
|---|---|
| [esx_core](https://github.com/esx-framework/esx_core) | ESX : serveur RP |
| [qb-core](https://github.com/qbcore-framework/qb-core) | QBCore : serveur RP |
| [qbx_core](https://github.com/Qbox-project/qbx_core) | Qbox : serveur RP, dérivé de QBCore |

**Bibliothèques**

| Mod | Utilité |
|---|---|
| [oxmysql](https://github.com/communityox/oxmysql) | Lien avec la base de données MySQL |
| [ox_lib](https://github.com/communityox/ox_lib) | Demandée par beaucoup de ressources |

**Administration**

| Mod | Utilité |
|---|---|
| [vMenu](https://github.com/TomGrobbe/vMenu) | Menu : véhicules, joueurs, météo |
| [EasyAdmin](https://github.com/Blumlaut/EasyAdmin) | Expulser, bannir, surveiller |

**Jeu**

| Mod | Utilité |
|---|---|
| [pma-voice](https://github.com/AvarianKnight/pma-voice) | Voix de proximité et radio |
| [ox_inventory](https://github.com/communityox/ox_inventory) | Inventaire |
| [ox_target](https://github.com/communityox/ox_target) | Interagir en visant |
| [ox_doorlock](https://github.com/communityox/ox_doorlock) | Portes verrouillées |
| [ox_fuel](https://github.com/communityox/ox_fuel) | Essence |
| [illenium-appearance](https://github.com/iLLeniumStudios/illenium-appearance) | Apparence et vêtements |
| [ps-dispatch](https://github.com/Project-Sloth/ps-dispatch) | Alertes de police |
| [ps-mdt](https://github.com/Project-Sloth/ps-mdt) | Ordinateur de police |
| [bob74_ipl](https://github.com/Bob74/bob74_ipl) | Intérieurs et bâtiments du jeu |

</details>

### Mods Euro Truck Simulator 2

Le serveur ne télécharge pas de mods : il lit la liste exportée par votre jeu.

1. Abonnez-vous aux mods sur Steam et activez-les dans votre profil.
2. Chargez votre partie, puis refaites `export_server_packages` ([étapes 1 et 2](#15-euro-truck-simulator-2)).
3. Redémarrez le serveur.

Prenez des mods du Workshop : le jeu peut alors les proposer aux joueurs qui ne les ont pas. Commencez avec un ou deux mods.

<details><summary><b>Voir les 18 mods Euro Truck Simulator 2</b></summary>

**Conduite**

| ID Steam | Mod | Utilité |
|---|---|---|
| `713338424` | [Realistic Truck Physics](https://steamcommunity.com/sharedfiles/filedetails/?id=713338424) | Physique plus réaliste |
| `645501409` | [Real Tyres Mod](https://steamcommunity.com/sharedfiles/filedetails/?id=645501409) | Pneus réalistes |
| `2432906295` | [Super Engine & Transmission](https://steamcommunity.com/sharedfiles/filedetails/?id=2432906295) | Moteurs et boîtes plus puissants |
| `1254665283` | [No Damage](https://steamcommunity.com/sharedfiles/filedetails/?id=1254665283) | Aucun dégât |

**Trafic, lumière et météo**

| ID Steam | Mod | Utilité |
|---|---|---|
| `1236032431` | [Real Traffic Density](https://steamcommunity.com/sharedfiles/filedetails/?id=1236032431) | Trafic plus réaliste |
| `3103116974` | [Brutal Traffic](https://steamcommunity.com/sharedfiles/filedetails/?id=3103116974) | Autre trafic (un seul des deux) |
| `774384307` | [Realistic Vehicle Lights](https://steamcommunity.com/sharedfiles/filedetails/?id=774384307) | Phares réalistes |
| `1787041596` | [Realistic Rain](https://steamcommunity.com/sharedfiles/filedetails/?id=1787041596) | Pluie réaliste |
| `1061306287` | [Actual Day-/Nighttime](https://steamcommunity.com/sharedfiles/filedetails/?id=1061306287) | Jour et nuit réalistes |
| `699670870` | [Realistic Graphics Mod Lite](https://steamcommunity.com/sharedfiles/filedetails/?id=699670870) | Image plus réaliste |

**Sons et monde**

| ID Steam | Mod | Utilité |
|---|---|---|
| `648591060` | [Sound Fixes Pack](https://steamcommunity.com/sharedfiles/filedetails/?id=648591060) | Meilleurs sons |
| `2933731468` | [Real companies & gas stations](https://steamcommunity.com/sharedfiles/filedetails/?id=2933731468) | Vraies marques |
| `912998906` | [Real Fuel Prices](https://steamcommunity.com/sharedfiles/filedetails/?id=912998906) | Vrais prix du carburant |

**Camions et accessoires**

| ID Steam | Mod | Utilité |
|---|---|---|
| `1915802227` | [Ford Trucks F-MAX](https://steamcommunity.com/sharedfiles/filedetails/?id=1915802227) | Camion Ford F-MAX |
| `3355663140` | [Scania PGR-Series 2004-2018](https://steamcommunity.com/sharedfiles/filedetails/?id=3355663140) | Camions Scania |
| `620915774` | [Devil BDF Tandem Truck Pack](https://steamcommunity.com/sharedfiles/filedetails/?id=620915774) | Camions tandem |
| `645553604` | [SiSL's Mega Pack](https://steamcommunity.com/sharedfiles/filedetails/?id=645553604) | Plus de 400 accessoires de cabine |
| `2624828551` | [Interior Light & Emblems](https://steamcommunity.com/sharedfiles/filedetails/?id=2624828551) | Éclairage de cabine |

</details>

### Mods Nightingale

⚠️ Le studio ne prend pas les mods en charge, et il en existe très peu pour serveur. Téléchargez-les sur [Nexus Mods](https://www.nexusmods.com/games/nightingale/mods) et suivez l'installation indiquée sur leur page. Faites une sauvegarde avant.

<details><summary><b>Voir les 2 mods Nightingale</b></summary>

**Serveur seulement**

| Mod | Utilité |
|---|---|
| [Realm Split](https://www.nexusmods.com/games/nightingale/mods) | Chaque joueur explore un royaume différent |

**Outil**

| Mod | Utilité |
|---|---|
| [UE4SS Patched](https://www.nexusmods.com/games/nightingale/mods) | Demandé par certains mods |

</details>

### Mods Windrose

1. Faites une sauvegarde, puis arrêtez le serveur.
2. Téléchargez le mod sur sa page et décompressez-le.
3. Déposez les fichiers `.pak` (avec les `.ucas` et `.utoc` s'il y en a) dans `/opt/luncher/servers/windrose/R5/Content/Paks/~mods` (Linux) ou `C:\LuncherServeur\servers\windrose\R5\Content\Paks\~mods` (Windows). Créez le dossier `~mods`.
4. Démarrez le serveur. « Serveur et chaque joueur » : les joueurs déposent les mêmes fichiers dans leur jeu.

WindrosePlus s'installe à part, sous Windows : suivez sa page, et refaites son étape de préparation après chaque changement de réglage. Une mise à jour du jeu peut casser un mod.

<details><summary><b>Voir les 11 mods Windrose</b></summary>

**Serveur et chaque joueur**

| Mod | Utilité |
|---|---|
| [Fast Travel Plus](https://www.nexusmods.com/windrose/mods/54) | 20, 30 ou 50 points de voyage rapide |
| [Extended Bonfire Radius](https://www.nexusmods.com/windrose/mods/62) | Zone du feu de camp agrandie |

**Serveur seulement**

| Mod | Utilité |
|---|---|
| [2x 3x 5x 10x All loot](https://www.nexusmods.com/windrose/mods/50) | Multiplie le butin (x3 ou x5 conseillé) |

**Serveur ; lisez la page pour les joueurs**

| Mod | Utilité |
|---|---|
| [More Mineral Resources](https://www.nexusmods.com/windrose/mods/53) | Plus de minerai, qui revient plus vite |
| [More Tree Resources](https://www.nexusmods.com/windrose/mods/59) | Plus de bois |
| [Stack and Resource Multiplier](https://www.nexusmods.com/windrose/mods/536) | Piles et récolte réunies en un seul mod |
| [MoreStacks](https://www.nexusmods.com/windrose/mods/28) | Piles plus grandes |
| [More Backpack Slots](https://www.nexusmods.com/windrose/mods/99) | Sac plus grand (ne plus le retirer) |
| [BetterLantern](https://www.nexusmods.com/windrose/mods/92) | Lanterne : lumière et durée |
| [Living World](https://www.nexusmods.com/windrose/mods/108) | Jour, nuit, vent, vagues et ennemis |

**Serveur seulement, Windows seulement**

| Mod | Utilité |
|---|---|
| [WindrosePlus](https://github.com/HumanGenome/WindrosePlus) | Butin, expérience, carte et panneau web |

</details>

### Mods Enshrouded

Le jeu n'a pas de mods officiels. Presque tous demandent un **chargeur** : **Kiln** ou **ShroudForge**. Commencez par un seul des deux ; Kiln sait aussi lancer des mods ShroudForge.

⚠️ Une mise à jour du jeu peut bloquer les mods. Faites une sauvegarde avant, et essayez les mods un par un.

**Avec Kiln**

1. Arrêtez le serveur : `sudo luncher stop enshrouded`.
2. Prenez le fichier **Kiln server pack** (`kiln-server-….zip`) sur [Nexus](https://www.nexusmods.com/enshrouded/mods/301) ou [GitHub](https://github.com/frostdev-ops/kiln/releases).
3. Décompressez-le à côté de `enshrouded_server.exe`, dans `/opt/luncher/servers/enshrouded` (Linux) ou `C:\LuncherServeur\servers\enshrouded` (Windows).
4. Déposez les mods (`.kiln` ou dossier du mod) dans `kiln/mods`, puis démarrez le serveur.
5. Vérifiez le fichier `kiln/logs/kiln.log`.

**Avec ShroudForge**

1. Arrêtez le serveur et décompressez [ShroudForge](https://github.com/bonsaibauer/shroudforge/releases/latest) à côté de `enshrouded_server.exe`.
2. Déposez le dossier du mod dans `mods`, puis démarrez le serveur.

**Shared XP** marche sans chargeur : déposez `powrprof.dll` et `xpshare.ini` à côté de `enshrouded_server.exe`.

Quand un mod est « aussi chez les joueurs », chaque joueur installe le même chargeur et le même mod. Sous Linux, le programme active tout seul le chargeur dans Proton.

<details><summary><b>Voir les 36 mods Enshrouded</b></summary>

**Serveur seulement**

| N° Nexus | Mod | Utilité |
|---|---|---|
| `419` | [Kilnwarden](https://www.nexusmods.com/enshrouded/mods/419) | Panneau web d'administration (Kiln) |
| `355` | [Kiln Auto Loot](https://www.nexusmods.com/enshrouded/mods/355) | Ramassage automatique du butin (Kiln) |
| `178` | [Shared XP](https://www.nexusmods.com/enshrouded/mods/178) | Expérience partagée entre joueurs connectés |
| `209` | [Live Map](https://www.nexusmods.com/enshrouded/mods/209) | Carte web des joueurs (lisez sa page) |

**Kiln, prévu pour serveur : aussi chez les joueurs**

| N° Nexus | Mod | Utilité |
|---|---|---|
| `129` | [XHL-Vein-Mining](https://www.nexusmods.com/enshrouded/mods/129) | Mine tout le filon d'un coup |
| `128` | [XHL-Planting-Assistant](https://www.nexusmods.com/enshrouded/mods/128) | Plante et récolte tout un champ |
| `222` | [XHL-Remote Chest](https://www.nexusmods.com/enshrouded/mods/222) | Coffres ouverts à distance |
| `175` | [XHL-Free-Climbing](https://www.nexusmods.com/enshrouded/mods/175) | Escalade libre |
| `120` | [XHL-Grappling-Hook-Pull](https://www.nexusmods.com/enshrouded/mods/120) | Grappin deux fois plus long |
| `126` | [XHL-Unlimited-Gifting-Range](https://www.nexusmods.com/enshrouded/mods/126) | Dons entre joueurs à toute distance |
| `166` | [XHL-BD-Manager](https://www.nexusmods.com/enshrouded/mods/166) | Change de compétences en un clic |
| `182` | [XHL-Creative Mode Fix](https://www.nexusmods.com/enshrouded/mods/182) | Mode créatif : langues et recherche réparées |
| `444` | [FriendTp](https://www.nexusmods.com/enshrouded/mods/444) | Téléportation vers un ami |

**Kiln : lisez la page avant**

| N° Nexus | Mod | Utilité |
|---|---|---|
| `125` | [XHL-Unlimited-Flame-Altars](https://www.nexusmods.com/enshrouded/mods/125) | Autels de flamme illimités |
| `353` | [More Flame Altars](https://www.nexusmods.com/enshrouded/mods/353) | 16 autels de flamme dès le début |
| `426` | [No build restrictions](https://www.nexusmods.com/enshrouded/mods/426) | Moins de limites de construction |
| `330` | [Faster Crafting Stations](https://www.nexusmods.com/enshrouded/mods/330) | Fonderie, four et métier plus rapides |
| `369` | [Busy Hands](https://www.nexusmods.com/enshrouded/mods/369) | Remplit les ateliers depuis vos coffres |
| `396` | [Smart Chests](https://www.nexusmods.com/enshrouded/mods/396) | Range chaque objet dans le bon coffre |
| `427` | [Max Chest Capacity](https://www.nexusmods.com/enshrouded/mods/427) | 72 places dans tous les coffres |
| `402` | [Streamlined Logistics](https://www.nexusmods.com/enshrouded/mods/402) | Tout le stockage dans une seule fenêtre |
| `386` | [Furniture Stack](https://www.nexusmods.com/enshrouded/mods/386) | Meubles empilables dans le sac |
| `311` | [Large Watering Can](https://www.nexusmods.com/enshrouded/mods/311) | Arrosoir de 1 000 charges |
| `363` | [Tool Tuner](https://www.nexusmods.com/enshrouded/mods/363) | Règle pioches, haches et râteaux |
| `322` | [Loot Leveler](https://www.nexusmods.com/enshrouded/mods/322) | Butin adapté à votre niveau |
| `323` | [Enemy Leveler](https://www.nexusmods.com/enshrouded/mods/323) | Ennemis adaptés à votre niveau |
| `464` | [Cost Multiplier](https://www.nexusmods.com/enshrouded/mods/464) | Règle le coût des recettes |
| `378` | [Sit Skip Time](https://www.nexusmods.com/enshrouded/mods/378) | Le temps accélère quand on s'assoit |
| `466` | [Time and Weather Manager](https://www.nexusmods.com/enshrouded/mods/466) | Heure et météo réglables |
| `389` | [Enshrouded Guardian](https://www.nexusmods.com/enshrouded/mods/389) | Protège la progression des personnages |

**ShroudForge, prévu pour serveur : aussi chez les joueurs**

| N° Nexus | Mod | Utilité |
|---|---|---|
| `293` | [Forged and Found](https://www.nexusmods.com/enshrouded/mods/293) | Variantes d'armes et d'armures à trouver |
| `308` | [Warriors' Poise](https://www.nexusmods.com/enshrouded/mods/308) | Combat au corps à corps plus stable |
| `431` | [Gear Up](https://www.nexusmods.com/enshrouded/mods/431) | Armes visibles sur le personnage |

**ShroudForge : lisez la page avant**

| N° Nexus | Mod | Utilité |
|---|---|---|
| `185` | [Unified Tweaks](https://www.nexusmods.com/enshrouded/mods/185) | Grand choix de réglages du jeu |
| `287` | [Eternal harvest](https://www.nexusmods.com/enshrouded/mods/287) | Les cultures repoussent après la récolte |
| `399` | [Loot Rarity Leveler](https://www.nexusmods.com/enshrouded/mods/399) | Butin plus rare et de plus haut niveau |

</details>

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
| `sudo luncher bot` | Règle le [bot Discord](#bot-discord--commander-vos-serveurs-depuis-discord) |
| `sudo luncher importer` + jeu | Installe une partie déposée avec WinSCP |
| `sudo luncher erreurs` | Liste des [codes d'erreur](#codes-derreur) et solutions |
| `sudo luncher ouvrir-ports` ou `fermer-ports` + jeu | Gère le pare-feu |
| `sudo luncher journal palworld` | Journal en direct |
| `sudo luncher infos palworld` | Adresse et mots de passe |
| `sudo luncher commande minecraft "op Pseudo"` | Envoie une commande au jeu |
| `sudo luncher mods ark` | Liste des mods (remplacez `ark` par le nom court du jeu) |
| `sudo luncher mods ark chercher map` | Cherche dans tous les mods connus du jeu |
| `sudo luncher mods minecraft activer` ou `desactiver` | Fabric, pour les mods Minecraft |
| `sudo luncher mods rust ajouter` ou `retirer` + nom | Plugins Rust |
| `sudo luncher mods valheim ajouter` ou `retirer` + nom | Mods Valheim |
| `sudo luncher maj fs25` | Farming Simulator : mise à jour ou nouvelle clé |
| `sudo luncher desinstaller palworld` | Supprime le serveur, garde les sauvegardes |
| `sudo luncher aide` | Toutes les options |

## En cas de problème

| Problème | Solution |
|---|---|
| Personne ne peut se connecter | Vérifiez le pare-feu de l'hébergeur et le protocole (UDP ou TCP) |
| Un code `E..` s'affiche | Cherchez-le dans [Codes d'erreur](#codes-derreur) |
| Le jeu redémarre en boucle | Souvent un manque de RAM : comparez avec le tableau du début, puis lisez le journal |
| « Erreur, nouvel essai » | Lisez la raison : `sudo luncher journal` + jeu |
| FiveM redémarre en boucle | Clé de licence refusée ou utilisée ailleurs : créez-en une autre, puis `sudo luncher` > FiveM > **Modifier les réglages** |
| ARK n'apparaît pas dans la liste | Attendez 10 à 15 minutes, puis cherchez le nom exact avec les serveurs non officiels affichés |
| Rust ou Minecraft change de version | Pour Minecraft, fixez la version dans les réglages au lieu de `latest` |

## Codes d'erreur

Quand quelque chose échoue, le programme affiche un code et la solution, dans PuTTY, dans le menu, dans le journal et sur Discord :

```
  ✖ [E10] espace disque insuffisant (option --force pour continuer quand même)
    → Libérez de la place (df -h) ou prenez un disque plus grand.
```

Pour revoir un code : `sudo luncher erreurs E10`. Pour toute la liste : `sudo luncher erreurs`.

| Code | Problème | Solution |
|---|---|---|
| **E01** | Mauvais système | Sous Windows Server, utilisez la commande Windows du README ; sous Linux, install.sh. |
| **E02** | Processeur non compatible | Prenez un VPS Intel ou AMD 64 bits (pas ARM). |
| **E03** | Droits administrateur manquants | Linux : ajoutez sudo devant la commande. Windows : ouvrez PowerShell en administrateur. |
| **E04** | Système non pris en charge | Réinstallez le VPS avec Debian, Ubuntu ou Windows Server 2022 / 2025. |
| **E05** | systemd absent | Utilisez un vrai VPS, pas un conteneur Docker. |
| **E06** | Programme introuvable | Vérifiez la commande copiée, puis réessayez dans quelques minutes. |
| **E07** | Fichier téléchargé abîmé | Relancez la même commande. |
| **E10** | Disque plein ou trop petit | Libérez de la place (df -h) ou prenez un disque plus grand. |
| **E11** | Commande, jeu ou option inconnus | Tapez luncher aide pour voir la liste. |
| **E12** | Réponse au clavier nécessaire | Lancez la commande dans PuTTY ou PowerShell, ou ajoutez l'option manquante (luncher aide). |
| **E13** | Contrat Minecraft non accepté | Répondez « o » à la question, ou ajoutez --eula. |
| **E14** | Réglage refusé | Corrigez la valeur indiquée (nom, mot de passe, joueurs, port ou RAM), puis relancez. |
| **E15** | Clé ou jeton manquant ou refusé | Ajoutez --jeton VOTRE_CLE. FiveM : clé gratuite sur https://portal.cfx.re |
| **E16** | Discord refuse | Recopiez le lien du webhook ou le jeton du bot, en entier. |
| **E17** | Jeu déjà installé ou pas encore installé | Ouvrez le menu avec sudo luncher et choisissez le jeu. |
| **E20** | Dossiers ou compte de service non créés | Vérifiez les droits administrateur et l'espace disque, puis relancez. |
| **E21** | Composant système non installé | Linux : sudo apt-get update && sudo dpkg --configure -a, puis relancez. Windows : redémarrez puis relancez. |
| **E22** | Port non ouvert | Ouvrez le port à la main dans le pare-feu du VPS et chez l'hébergeur. |
| **E23** | Service non créé ou non démarré | Linux : systemctl status luncher-`jeu`. Windows : services.msc. Puis relancez l'installation. |
| **E30** | Steam n'a pas pu télécharger le jeu | Souvent passager : un nouvel essai est automatique. Sinon, vérifiez l'espace disque et lisez luncher journal `jeu`. |
| **E31** | Téléchargement impossible | Vérifiez la connexion Internet du VPS, puis réessayez : le site est peut-être en panne. |
| **E33** | Version du jeu introuvable | Mettez « latest » comme version, ou une version qui existe. |
| **E34** | Java ou Proton indisponible | Relancez l'installation du jeu : le composant sera téléchargé de nouveau. |
| **E40** | Sauvegarde refusée | Vérifiez le fichier à prendre dans le tableau « Quel fichier prendre » du README. |
| **E41** | Archive illisible | Refaites l'archive en .rar ou .zip, sans mot de passe, et envoyez tous les morceaux. |
| **E42** | Sauvegarde non mise en place | L'ancienne partie est gardée. Vérifiez l'espace disque, puis recommencez l'importation. |
| **E50** | Le jeu ne se lance pas | Fichiers incomplets : faites une mise à jour du jeu depuis le menu. |
| **E51** | Le jeu a été tué par le système | Presque toujours un manque de RAM : fermez un autre jeu ou prenez un VPS plus grand. |
| **E52** | Le jeu s'est arrêté tout seul | Lisez la raison : luncher journal `jeu`. Vérifiez la RAM, les mods et les derniers réglages. |
| **E53** | Pas encore de journal | Le service n'a pas démarré : attendez une minute, puis luncher demarrer `jeu`. |
| **E60** | Compte Hytale à valider | Tapez luncher hytale-code, ouvrez le lien et validez le code. |
| **E61** | Farming Simulator 25 pas prêt | Il faut l'installeur et la clé GIANTS : suivez les étapes affichées, puis relancez. |
| **E62** | Fichiers Euro Truck manquants | Exportez server_packages.sii et .dat depuis le jeu et déposez-les dans le dossier indiqué. |
| **E63** | Mod refusé ou introuvable | Vérifiez le nom ou l'ID avec luncher mods `jeu`. |
| **E64** | Fichier de réglages abîmé | Corrigez le fichier indiqué, ou supprimez-le : il sera recréé. |
| **E99** | Erreur inattendue | Relancez la commande. Si l'erreur revient, envoyez ce code et le message affiché. |

Dans un script, le programme se termine avec le même numéro : E30 donne le code de sortie 30.

## Code source

Le programme est écrit en Go, dans `src/`. `./compiler.sh` recrée les fichiers de `dist/`, et `cd src && go test ./...` lance les tests.

---

© 2026 by thekewaze

Les jeux, les mods et leurs noms appartiennent à leurs auteurs. Licences des composants utilisés : [LICENCES.txt](dist/LICENCES.txt).
