// Luncher Serveur : installe, surveille et met à jour des serveurs de jeux
// sous Windows Server et Debian/Ubuntu.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

var version = "1.4.0"

const copyright = "© 2026 by thekewaze"

// dataDirs : dossiers modifiables par le compte de service.
var dataDirs = []string{"servers", "config", "state", "control", "logs", "backups", "steamcmd", "java", "proton", "hytale", "tmp", "home", "installeurs"}

func binPath() string { return filepath.Join(baseDir, "bin", exeName) }

func hostName() string {
	h, _ := os.Hostname()
	return h
}

const usage = `Luncher Serveur %s  ·  ` + copyright + `

  luncher                              ouvre le menu
  luncher installer <n° ou nom>        installe tout automatiquement
      --eula                           accepte le contrat Minecraft (obligatoire pour Minecraft)
      --discord LIEN                   active les messages Discord
      --nom, --mdp, --joueurs, --port, --ram (Mo), --carte
      --version, --fabric (Minecraft ; --fabric permet les mods), --oxide (Rust), --redemarrage HH:MM
      --jeton CLE                      clé FiveM (obligatoire), jeton Steam (The Forest, Euro Truck)
      --cle CLE                        clé GIANTS : télécharge Farming Simulator 25
      --installeur LIEN                télécharge l'installeur de Farming Simulator 25
      --sauvegarde                     importe votre partie, déposée avec WinSCP (.rar, .zip ou dossier)
      --fichier CHEMIN                 importe la partie qui se trouve à cet endroit
      --sans-sauvegarde                ne pose pas la question de la sauvegarde
      --questions                      demande chaque réglage
      --force                          continue même si le disque est trop petit

  luncher statut                       état de tous les serveurs
  luncher demarrer|arreter|redemarrer|maj|sauvegarder <jeu>
  luncher importer <jeu> [chemin]      installe une partie déposée avec WinSCP (.rar, .zip ou dossier)
  luncher ouvrir-ports|fermer-ports <jeu>
  luncher journal <jeu>                journal en direct
  luncher infos <jeu>                  adresse et mots de passe
  luncher commande <jeu> <texte>       envoie une commande au jeu
  luncher discord LIEN                 configure Discord (vide = désactive)
  luncher bot                          commandes /start, /stop, /install... depuis Discord
  luncher hytale-code [--nouveau]      affiche le lien et le code de connexion Hytale
  luncher maj fs25                     Farming Simulator : mise à jour ou nouvelle clé
  luncher ark-mode pvp|pve|horaires [début fin]
  luncher ark-reglage OPTION VALEUR    ex. : ark-reglage TamingSpeedMultiplier 5
  luncher ark-ini utilisateur|jeu      ouvre GameUserSettings.ini ou Game.ini
  luncher mods <jeu>                   liste des mods (tous sauf fs25)
  luncher mods <jeu> chercher MOT      cherche dans tous les mods connus
  luncher mods ark ajouter|retirer ID [ID...]
  luncher mods minecraft activer|desactiver   Fabric, nécessaire aux mods
  luncher mods rust ajouter|retirer NOM [NOM...]   plugins uMod ; « maj » les met à jour
  luncher mods valheim ajouter|retirer NOM [NOM...]   mods Thunderstore ; « maj » les met à jour
  luncher mods valheim activer|desactiver     BepInEx, nécessaire aux mods
  luncher mods rust activer|desactiver        Oxide, nécessaire aux plugins
  luncher desinstaller <jeu>
  luncher erreurs [code]               codes d'erreur et solutions, ex. : luncher erreurs E30

  Jeux : 1 ark, 2 minecraft, 3 palworld, 4 rust, 5 valheim, 6 enshrouded, 7 hytale, 8 fs25,
  9 conan, 10 sonsforest, 11 forest, 12 icarus, 13 7days, 14 fivem, 15 ets2, 16 nightingale, 17 windrose,
  18 zomboid, 19 vrising, 20 soulmask, 21 satisfactory, 22 dst, 23 arkse, 24 abiotic,
  25 corekeeper, 26 unturned, 27 terraria, 28 vintage,
  29 gmod, 30 cs2, 31 l4d2, 32 factorio, 33 reforger, 34 dayz, 35 scum
`

func main() {
	prepareConsole()
	args := os.Args[1:]
	code := 0
	func() {
		defer func() {
			if r := recover(); r == errEOF {
				fmt.Println()
				if len(args) > 0 {
					err := errors.New("une réponse était attendue au clavier")
					bad(err)
					code = exitCode(err)
				}
			} else if r != nil {
				panic(r)
			}
		}()
		if err := dispatch(args); err != nil {
			bad(err)
			code = exitCode(err)
		}
	}()
	if useColor && !(len(args) > 0 && args[0] == "superviser") {
		if closesWithProgram() && (runtime.GOOS == "windows" || len(args) > 0) { // sinon la fenêtre Windows se fermerait avant la lecture
			fmt.Print("\n  Entrée pour fermer")
			_, _ = stdin.ReadString('\n')
		}
		fmt.Print("\x1b[0m")
	}
	os.Exit(code)
}

func dispatch(args []string) error {
	cmd := ""
	if len(args) > 0 {
		cmd = strings.ToLower(args[0])
		args = args[1:]
	}
	switch cmd {
	case "aide", "help", "--help", "-h":
		fmt.Printf(usage, version)
		return nil
	case "version", "--version":
		fmt.Println(version)
		return nil
	case "erreurs", "erreur", "codes":
		return showCodes(args)
	case "configurations":
		specsTable()
		return nil
	}
	if cmd == "steam-connexion" && len(args) == 1 && (runtime.GOOS == "windows" || !isAdmin()) { // lancé par steamConnect
		return steamLogin(args[0])
	}
	if cmd == "fs25-preparer" && len(args) == 1 && (runtime.GOOS == "windows" || !isAdmin()) { // lancé par fsSetup
		return fsPrepare(args[0])
	}
	if cmd == "interrompre" && len(args) == 1 { // lancé par interrupt, sous Windows
		pid, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			return err
		}
		return ctrlC(uint32(pid))
	}
	if cmd != "superviser" && !isAdmin() {
		if runtime.GOOS == "windows" {
			fmt.Println("  Demande des droits administrateur...")
		}
		return elevate(os.Args[1:])
	}
	if cmd == "" {
		useScreen("menu", nil)
		mainMenu()
		return nil
	}
	if cmd == "statut" {
		for _, g := range games {
			fmt.Printf("  %s %s %s %s\n", itoa(g.Num), pad(g.Name, 25), pad(statusLabel(g), 14), loadState(g).Installed)
		}
		return nil
	}
	if cmd == "preparer" { // appelé par install.sh et installer.ps1
		self, err := os.Executable()
		if err != nil {
			return err
		}
		installScreen()
		if err := setupHost(self); err != nil {
			return orCode(err, "E20")
		}
		if serviceActive(botUnit) { // pour qu'il utilise la nouvelle version
			return restartBot()
		}
		return nil
	}
	if cmd == "discord" {
		url := ""
		if len(args) > 0 {
			url = args[0]
		}
		if err := setDiscord(url); err != nil {
			return err
		}
		ok("Discord mis à jour.")
		return nil
	}
	if cmd == "hytale-code" {
		return hytaleCode(slices.Contains(args, "--nouveau"))
	}
	if cmd == "bot" {
		if len(args) == 1 {
			return setupBot(args[0])
		}
		botMenu()
		return nil
	}
	if cmd == "superviser" && len(args) == 1 && args[0] == botUnit.ID {
		return superviseMain(botUnit)
	}
	if strings.HasPrefix(cmd, "ark-") {
		return arkCommand(cmd, args)
	}
	if len(args) == 0 {
		return fmt.Errorf("précisez le jeu (numéro ou nom) ; aide : luncher aide")
	}
	g := findGame(args[0])
	if g == nil {
		return fmt.Errorf("jeu inconnu : %s (choisissez de 1 à %d)", args[0], len(games))
	}
	args = args[1:]
	switch cmd {
	case "superviser":
		return superviseMain(g)
	case "ouvrir-ports-demarrage": // appelé par systemd avant chaque démarrage
		c, err := loadConfig(g)
		if err != nil {
			return err
		}
		if !c.PortsOpen {
			return nil
		}
		return applyPorts(g, c, false)
	case "installer", "install":
		o, err := parseInstall(args)
		if err != nil {
			return err
		}
		useScreen(g.ID, os.Args[1:])
		return install(g, o)
	case "demarrer", "start":
		return doStart(g)
	case "arreter", "stop":
		return doStop(g)
	case "redemarrer", "restart":
		return doControl(g, "restart")
	case "maj", "update":
		return doControl(g, "update")
	case "sauvegarder", "backup":
		return doControl(g, "backup")
	case "importer", "import":
		o := installOpts{}
		for ; len(args) > 0 && o.Partie >= 0; args = args[1:] {
			switch {
			case args[0] == "--oui":
				o.Yes = true
			case args[0] == "--partie" && len(args) > 1:
				if n, err := strconv.Atoi(args[1]); err == nil && n > 0 {
					o.Partie, args = n, args[1:]
					continue
				}
				o.Partie = -1
			case o.File == "" && !strings.HasPrefix(args[0], "--"):
				o.File = args[0]
			default:
				o.Partie = -1
			}
		}
		if o.Partie < 0 {
			return errors.New("syntaxe : luncher importer <jeu> [chemin] [--partie N] [--oui] (chemin entre guillemets s'il contient des espaces)")
		}
		return importSave(g, o)
	case "ouvrir-ports":
		return setPorts(g, true, false)
	case "fermer-ports":
		return setPorts(g, false, false)
	case "journal", "logs":
		return followLog(g, false)
	case "infos":
		return showInfo(g)
	case "commande":
		if !serviceActive(g) {
			return errors.New("le serveur est arrêté")
		}
		return sendControl(g, "cmd", strings.Join(args, " "))
	case "mods":
		return modsCommand(g, args)
	case "desinstaller":
		return uninstall(g)
	}
	return fmt.Errorf("commande inconnue : %s ; aide : luncher aide", cmd)
}

func arkCommand(cmd string, args []string) error {
	g := findGame("ark")
	if err := needInstalled(g); err != nil {
		return err
	}
	var err error
	switch {
	case cmd == "ark-mode" && len(args) == 1 && args[0] != "horaires":
		err = arkMode(args[0], "", "")
	case cmd == "ark-mode" && len(args) == 3:
		err = arkMode(args[0], args[1], args[2])
	case cmd == "ark-reglage" && len(args) == 2:
		err = arkSet([][2]string{{args[0], args[1]}})
	case cmd == "ark-ini" && len(args) == 1 && args[0] == "utilisateur":
		err = arkEdit("gus")
	case cmd == "ark-ini" && len(args) == 1 && args[0] == "jeu":
		err = arkEdit("game")
	default:
		return errors.New("syntaxe : ark-mode pvp|pve|horaires 20:00 08:00 · ark-reglage OPTION VALEUR · ark-ini utilisateur|jeu")
	}
	if err == nil {
		ok("Enregistré. Pour appliquer : luncher redemarrer ark")
	}
	return err
}

type installOpts struct {
	Ask, EULA, Force, Fabric, Oxide            bool
	Save, NoSave, Yes                          bool
	File                                       string // sauvegarde à importer
	Partie                                     int    // laquelle, si File en contient plusieurs
	Name, Password, Discord, World, Ver, Daily string
	Installer, Token, Key                      string
	Players, Port, RAM                         int
	hasPassword                                bool
}

func parseInstall(args []string) (o installOpts, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--eula":
			o.EULA = true
			continue
		case "--oxide":
			o.Oxide = true
			continue
		case "--fabric":
			o.Fabric = true
			continue
		case "--sauvegarde":
			o.Save = true
			continue
		case "--sans-sauvegarde":
			o.NoSave = true
			continue
		case "--force":
			o.Force = true
			continue
		case "--questions":
			o.Ask = true
			continue
		}
		if i+1 >= len(args) {
			return o, fmt.Errorf("option inconnue ou valeur manquante : %s", a)
		}
		i++
		v := args[i]
		num := func(p *int) {
			if *p, err = strconv.Atoi(v); err != nil {
				err = fmt.Errorf("%s : nombre attendu", a)
			}
		}
		switch a {
		case "--nom":
			o.Name = v
		case "--mdp":
			o.Password, o.hasPassword = v, true
		case "--discord":
			o.Discord = v
		case "--carte":
			o.World = v
		case "--version":
			o.Ver = v
		case "--jeton":
			o.Token = v
		case "--fichier":
			o.File, o.Save = v, true
		case "--partie":
			num(&o.Partie)
		case "--cle":
			o.Key = v
		case "--installeur":
			o.Installer = v
		case "--redemarrage":
			o.Daily = v
		case "--joueurs":
			num(&o.Players)
		case "--port":
			num(&o.Port)
		case "--ram":
			num(&o.RAM)
		default:
			return o, fmt.Errorf("option inconnue : %s", a)
		}
		if err != nil {
			return
		}
	}
	return
}

// install fait tout : vérifications, compte, dépendances, ports, service, téléchargement.
func install(g *Game, o installOpts) error { return orCode(installSteps(g, o), "E99") }

func installSteps(g *Game, o installOpts) error {
	if runtime.GOARCH != "amd64" {
		return errors.New("un processeur 64 bits Intel/AMD est nécessaire")
	}
	step("1/6 Vérification de la machine pour %s", g.Name)
	if !checkSpecs(g) && !o.Force && installedVersion(g) == "" {
		return errors.New("espace disque insuffisant (option --force pour continuer quand même)")
	}
	if g.ID == "factorio" && runtime.GOOS == "windows" {
		return errors.New("Factorio : le serveur gratuit n'existe que pour Linux (Debian ou Ubuntu)")
	}
	if g.ID == "fs25" {
		if err := fsAskKey(&o); err != nil {
			return orCode(err, "E61")
		}
	}
	c, err := loadConfig(g)
	if os.IsNotExist(err) {
		c, err = defaultConfig(g), nil
	}
	if err != nil {
		return err
	}
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	setInt := func(dst *int, v int) {
		if v != 0 {
			*dst = v
		}
	}
	set(&c.Name, o.Name)
	set(&c.World, o.World)
	set(&c.Token, o.Token)
	set(&c.DailyRestart, o.Daily)
	if o.hasPassword {
		c.Password = o.Password
	}
	if g.ID == "minecraft" {
		set(&c.Version, o.Ver)
	}
	setInt(&c.MaxPlayers, o.Players)
	setInt(&c.RAMMB, o.RAM)
	if o.Port != 0 {
		c.Ports["game"] = o.Port
	}
	if o.Ask {
		askSettings(g, c)
	}
	if g.ID == "minecraft" && !c.EULA {
		if !o.EULA {
			fmt.Println("  Contrat Minecraft : https://aka.ms/MinecraftEULA")
			if !hasKeyboard() || !confirm("Acceptez-vous ce contrat ?") {
				return errors.New("sans cet accord, Mojang n'autorise pas l'installation")
			}
		}
		c.EULA = true
	}
	c.Oxide = c.Oxide || (g.ID == "rust" && o.Oxide)
	if g.ID == "minecraft" && (o.Fabric || c.Fabric) {
		c.Fabric = true
		if err := pinMinecraft(context.Background(), g, c); err != nil {
			return err
		}
	}
	if g.TokenNeeded && c.Token == "" && hasKeyboard() {
		c.Token = ask(g.Token + " :")
	}
	if err := c.validate(g); err != nil {
		return err
	}
	if g.ID == "forest" && c.Token == "" {
		warn("Sans jeton Steam, la progression des joueurs n'est pas gardée. Créez-en un (jeu 242760) sur")
		fmt.Println("    https://steamcommunity.com/dev/managegameservers puis ajoutez-le dans « Modifier les réglages ».")
	}
	if o.Discord != "" {
		if err := checkWebhook(o.Discord); err != nil {
			return err
		}
	}

	step("2/6 Préparation des dossiers et du compte de service")
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if err := setupHost(self); err != nil {
		return orCode(err, "E20")
	}
	if err := saveConfig(g, c); err != nil {
		return orCode(err, "E20")
	}
	ok("%s", baseDir)
	if g.SteamLogin && installedVersion(g) == "" {
		if err := steamConnect(g, c); err != nil {
			return err
		}
		if err := saveConfig(g, c); err != nil {
			return orCode(err, "E20")
		}
	}
	if o.Discord != "" {
		if err := setDiscord(o.Discord); err != nil {
			warn("%v", err)
		} else {
			ok("Discord relié")
		}
	}
	var save *saveFound
	work := importWork(g)
	defer os.RemoveAll(work)
	placeSave := func() error {
		if save == nil {
			return nil
		}
		if err := prepareImport(g, os.Stdout); err != nil {
			return err
		}
		if err := save.apply(g, c, work); err != nil {
			return orCode(fmt.Errorf("mise en place de la sauvegarde : %w", err), "E42")
		}
		ok("Sauvegarde mise en place : elle sera chargée au premier démarrage")
		if o.File == "" {
			forgetDrop(g)
		}
		return nil
	}
	if fresh := installedVersion(g) == "" && !serviceActive(g); fresh && !g.NoImport && (o.Save || (!o.NoSave && hasKeyboard())) {
		if o.Save || confirm("Avez-vous déjà une partie à mettre sur ce serveur ? Entrée = non") {
			if save, err = chooseSave(g, c, o, work); err != nil {
				return err
			}
		}
		if g.ID != "fs25" { // Farming Simulator : son dossier n'existe qu'après l'installation du jeu
			if err := placeSave(); err != nil {
				return err
			}
		}
	} else if !fresh && o.Save {
		return errors.New("serveur déjà installé : utilisez « luncher importer " + g.ID + " »")
	}
	if g.ID == "ets2" {
		if err := ets2Ready(); err != nil {
			return err
		}
	}
	step("3/6 Composants nécessaires")
	if err := installDeps(g, os.Stdout); err != nil {
		return orCode(err, "E21")
	}
	ok("Composants installés")
	step("4/6 Ouverture des ports")
	if err := applyPorts(g, c, true); err != nil {
		problem(col(cWarn, "  ! "), orCode(err, "E22"))
	}
	if g.ID == "fs25" && (installedVersion(g) == "" || !fsLicensed()) {
		step("Farming Simulator 25 : installation du jeu et clé")
		if err := fsSetup(o.Installer); err != nil {
			return orCode(err, "E61")
		}
	}
	if g.ID == "fs25" {
		if err := placeSave(); err != nil {
			return err
		}
	}
	step("5/6 Service automatique")
	if err := serviceInstall(g); err != nil {
		return orCode(err, "E23")
	}
	running := serviceActive(g)
	if err := serviceStart(g); err != nil {
		return orCode(err, "E23")
	}
	ok("Relance après plantage, mise à jour ou redémarrage de la machine : activée")
	if running {
		ok("Déjà en service : redémarrez-le pour appliquer les nouveaux réglages.")
		return showInfo(g)
	}
	step("6/6 Téléchargement et premier démarrage (de 5 à 40 minutes selon le jeu)")
	if err := followLog(g, true); err != nil {
		problem(col(cWarn, "  ! "), err)
		fmt.Println("  Suivre la suite : luncher journal", g.ID)
	} else {
		ok("%s est EN LIGNE", g.Name)
		if g.ID == "hytale" {
			fmt.Println("  Dernière étape : validez la connexion du serveur avec « luncher hytale-code ».")
		}
	}
	return showInfo(g)
}

// installSelf copie le programme dans son dossier définitif.
func installSelf(self string) error {
	dst := binPath()
	a, err := os.Stat(self)
	if err != nil {
		return err
	}
	if b, err := os.Stat(dst); err == nil {
		if os.SameFile(a, b) {
			return nil
		}
		// les services utilisent peut-être l'ancienne version : on l'écarte sans l'écraser
		_ = os.Remove(dst + ".ancien")
		if err := os.Rename(dst, dst+".ancien"); err != nil {
			return err
		}
	}
	in, err := os.Open(self)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if e := out.Close(); err == nil {
		err = e
	}
	return err
}
