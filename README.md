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

## Installation sous Linux (Debian / Ubuntu)

### 1. Se connecter au VPS

Depuis votre PC (Terminal ou PowerShell) :

```bash
ssh root@ADRESSE_IP_DU_VPS
```

### 2. Lancer la commande

Remplacez `3` par le numéro du jeu voulu, puis appuyez sur Entrée :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 3
```

Pour Minecraft, il faut accepter le [contrat de Mojang](https://aka.ms/MinecraftEULA) en ajoutant `--eula` :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 2 --eula
```

Avec un nom, un mot de passe et Discord :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash -s -- 3 --nom "Mon serveur" --mdp "MotDePasse" --discord "LIEN_DU_WEBHOOK"
```

Pour ouvrir le menu et choisir vous-même :

```bash
curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash
```

### 3. Ce que fait la commande

1. Vérifie la RAM, le processeur et le disque.
2. Crée un compte `luncher` sans droits administrateur pour faire tourner les jeux.
3. Installe les composants nécessaires au jeu (bibliothèques, SteamCMD, Java ou Proton).
4. Ouvre les bons ports, en UDP ou en TCP selon le jeu.
5. Crée le service qui relance le serveur tout seul.
6. Télécharge le jeu, le démarre, puis affiche l'adresse et les mots de passe.

Comptez de 5 à 40 minutes selon le jeu et la connexion. Ensuite, ouvrez le menu à tout moment :

```bash
sudo luncher
```

### Si le dépôt GitHub est privé

Les commandes ci-dessus répondent « 404 » tant que le dépôt est privé. Deux solutions :

- **Le rendre public** : GitHub > Settings > General > Danger Zone > Change repository visibility.
- **Utiliser un jeton** : GitHub > Settings > Developer settings > Fine-grained tokens, limité à ce dépôt, droit « Contents : Read-only ». Puis :

```bash
export LUNCHER_TOKEN="votre_jeton"
curl -fsSL -H "Authorization: Bearer $LUNCHER_TOKEN" https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo --preserve-env=LUNCHER_TOKEN bash -s -- 3
```

## Installation sous Windows Server 2022 / 2025

1. Téléchargez le projet (bouton **Code > Download ZIP**) et décompressez-le.
2. Double-cliquez sur `installer-windows.bat`, ou directement sur `dist\LuncherServeur.exe`.
3. Acceptez la demande de droits administrateur.
4. Tapez le numéro du jeu, puis `1` pour l'installation automatique.

**En une seule commande**, dans PowerShell ouvert en administrateur (remplacez `3` par le numéro du jeu, ajoutez `--eula` pour Minecraft) :

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1))) 3
```

Cette commande demande un dépôt public. S'il est privé, utilisez le fichier ZIP.

Le programme n'est pas signé : si SmartScreen s'affiche, cliquez sur **Informations complémentaires > Exécuter quand même**.

Vous pouvez vous déconnecter du Bureau à distance ou fermer la fenêtre : les serveurs continuent de tourner. Tout est installé dans `C:\LuncherServeur`.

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
