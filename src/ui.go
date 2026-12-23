package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Interface : texte clair sur fond noir.
const (
	cBase  = "\x1b[0m\x1b[48;5;16m\x1b[38;5;252m"
	cTitle = "\x1b[1;38;5;45m"
	cNum   = "\x1b[1;38;5;220m"
	cOK    = "\x1b[38;5;83m"
	cWarn  = "\x1b[38;5;214m"
	cErr   = "\x1b[38;5;203m"
	cDim   = "\x1b[38;5;245m"
)

var (
	stdin    = bufio.NewReader(os.Stdin)
	useColor = os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)
	errEOF   = errors.New("fin de saisie")
)

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func col(c, s string) string {
	if !useColor {
		return s
	}
	return c + s + cBase
}

func clear() {
	if useColor {
		fmt.Print(cBase + "\x1b[2J\x1b[3J\x1b[H")
	}
}

func ok(f string, a ...any)   { fmt.Println(col(cOK, "  ✔ ") + fmt.Sprintf(f, a...)) }
func warn(f string, a ...any) { fmt.Println(col(cWarn, "  ! ") + fmt.Sprintf(f, a...)) }
func bad(err error)           { problem(col(cErr, "  ✖ "), err) }
func step(f string, a ...any) { fmt.Println("\n" + col(cTitle, "▶ ") + fmt.Sprintf(f, a...)) }

func pad(s string, n int) string {
	if l := utf8.RuneCountInString(s); l < n {
		return s + strings.Repeat(" ", n-l)
	}
	return s
}

func ask(prompt string) string {
	fmt.Print("  " + prompt + " ")
	l, err := stdin.ReadString('\n')
	if err != nil && l == "" {
		panic(errEOF) // terminal fermé : rattrapé dans main
	}
	return strings.TrimSpace(l)
}

func askDefault(label, def string) string {
	show := def
	if show == "" {
		show = "vide"
	}
	if v := ask(label + col(cDim, " ["+show+"]") + " :"); v != "" {
		if v == "-" {
			return ""
		}
		return v
	}
	return def
}

func confirm(q string) bool {
	switch strings.ToLower(ask(q + " (o/n) :")) {
	case "o", "oui", "y", "yes":
		return true
	}
	return false
}

func yesno(b bool) string {
	if b {
		return "oui"
	}
	return "non"
}

func pause() { ask("\n  Entrée pour continuer") }

func header(sub string) {
	clear()
	fmt.Println()
	if useColor {
		fmt.Println("  " + gradient("▌ L U N C H E R   S E R V E U R", 0) + "   " + platformBadge())
	} else {
		fmt.Println("  LUNCHER SERVEUR")
	}
	fmt.Println(col(cDim, "  "+strings.Repeat("─", 72)))
	fmt.Println("  " + col(cTitle, sub) + col(cDim, "   "+copyright))
	fmt.Println(col(cDim, "  "+machineLine()))
	fmt.Println()
}

func machineLine() string {
	return fmt.Sprintf("%s · %d cœurs · %d Go de RAM · %d Go libres", osName(), runtime.NumCPU(), (totalRAMMB()+512)/1024, freeDiskGB(baseDir))
}

var phaseLabels = map[string][2]string{
	"installation": {cWarn, "installation..."}, "mise_a_jour": {cWarn, "mise à jour..."}, "sauvegarde": {cWarn, "sauvegarde..."},
	"demarrage": {cWarn, "démarrage..."}, "en_ligne": {cOK, "EN LIGNE"}, "arret": {cWarn, "arrêt..."},
	"redemarrage": {cWarn, "redémarrage..."}, "erreur": {cErr, "erreur, nouvel essai"}, "arrete": {cDim, "arrêté"},
}

func statusLabel(g *Game) string {
	if !serviceInstalled(g) {
		return col(cDim, "non installé")
	}
	if !serviceActive(g) {
		return col(cDim, "arrêté")
	}
	if l, ok := phaseLabels[loadState(g).Phase]; ok {
		return col(l[0], l[1])
	}
	return col(cWarn, "lancement...")
}

func mainMenu() {
	st := &menuState{}
	for {
		hook := "non configuré"
		if loadGlobal().Discord != "" {
			hook = "actif"
		}
		extra := []menuItem{
			{key: "D", label: "Messages Discord (" + hook + ")"},
			{key: "B", label: "Bot Discord : /start, /stop, /install... (" + botState() + ")"},
			{key: "C", label: "Configurations et ports conseillés"},
			{key: "Q", label: "Quitter (les serveurs continuent de tourner)"},
		}
		m := &menuSpec{title: "SERVEURS", hint: "Sélectionnez un jeu", back: "Q", quit: "Quitter",
			info: []string{col(cDim, "  "+machineLine())},
			items: func() (l []menuItem) {
				for _, g := range games {
					l = append(l, menuItem{itoa(g.Num), g.Name, statusLabel(g)})
				}
				return append(l, extra...)
			}}
		c, fancy := pickMenu(m, st)
		if !fancy {
			header("Serveurs de jeux")
			for _, g := range games {
				fmt.Printf("  %s  %s %s\n", col(cNum, fmt.Sprintf("%4s", "["+itoa(g.Num)+"]")), pad(g.Name, 28), statusLabel(g))
			}
			fmt.Println()
			for _, it := range extra {
				fmt.Printf("   %s  %s\n", col(cNum, "["+it.key+"]"), it.label)
			}
			fmt.Println()
			c = ask("Votre choix :")
		}
		switch c = strings.ToLower(c); c {
		case "q":
			return
		case "d":
			discordMenu()
		case "b":
			botMenu()
		case "c":
			header("Configurations et ports")
			specsTable()
			pause()
		default:
			if g := findGame(c); g != nil {
				gameMenu(g)
			}
		}
	}
}

// portsText résume les ports à ouvrir ; trois ports de suite s'écrivent 1-3.
func portsText(g *Game) string {
	list := func(proto string) string {
		var n []int
		for _, p := range g.Ports {
			if p.Proto == proto && !p.Admin {
				n = append(n, p.Default)
			}
		}
		var out []string
		for i := 0; i < len(n); i++ {
			if i+2 < len(n) && n[i+1] == n[i]+1 && n[i+2] == n[i]+2 {
				out = append(out, itoa(n[i])+"-"+itoa(n[i+2]))
				i += 2
			} else {
				out = append(out, itoa(n[i]))
			}
		}
		return strings.Join(out, " ")
	}
	udp, tcp := list("UDP"), list("TCP")
	switch {
	case udp == tcp:
		return "UDP+TCP " + udp
	case tcp == "":
		return "UDP " + udp
	case udp == "":
		return "TCP " + tcp
	}
	return "UDP " + udp + ", TCP " + tcp
}

func specsTable() { // 80 colonnes au plus, la largeur d'un terminal standard
	fmt.Println(col(cDim, "  (minimum / conseillé)"))
	fmt.Println(col(cTitle, "  "+pad("Jeu", 23)+pad("RAM (Go)", 10)+pad("Cœurs", 8)+pad("SSD (Go)", 10)+"Ports à ouvrir"))
	for _, g := range games {
		s := g.Specs
		pair := func(a, b, w int) string { return pad(fmt.Sprintf("%d / %d", a, b), w) }
		fmt.Println("  " + pad(g.Name, 23) + pair(s.RAMMin, s.RAMRec, 10) + pair(s.CPUMin, s.CPURec, 8) +
			pair(s.DiskMin, s.DiskRec, 10) + portsText(g))
	}
	fmt.Println(col(cDim, "\n  Plusieurs jeux sur la même machine : additionnez la RAM."))
}

// checkSpecs compare la machine aux besoins ; false si le disque est trop petit.
func checkSpecs(g *Game) bool {
	ram, cpu, disk, s := (totalRAMMB()+512)/1024, runtime.NumCPU(), freeDiskGB(baseDir), g.Specs
	report := func(label string, have, low, rec int, unit string) {
		t := fmt.Sprintf("%s : %d%s (minimum %d, conseillé %d)", label, have, unit, low, rec)
		switch {
		case have < low:
			fmt.Println(col(cErr, "  ✖ ") + t)
		case have < rec:
			warn("%s", t)
		default:
			ok("%s", t)
		}
	}
	report("RAM", ram, s.RAMMin, s.RAMRec, " Go")
	report("Processeur", cpu, s.CPUMin, s.CPURec, " cœurs")
	report("Espace libre", disk, s.DiskMin, s.DiskRec, " Go")
	if ram < s.RAMMin {
		warn("RAM insuffisante : le jeu risque de planter ou de ne pas démarrer.")
	}
	return disk >= s.DiskMin
}

func gameMenu(g *Game) {
	cursor := &menuState{}
	for {
		installed := serviceInstalled(g)
		info := []string{"  État : " + statusLabel(g)}
		cols, _, sized := termSize()
		if !sized {
			cols = 80
		}
		add := func(style, text string) {
			for _, l := range wrap(text, cols-4) {
				info = append(info, "  "+col(style, l))
			}
		}
		if st := loadState(g); installed && st.Installed != "" {
			v := "à jour"
			if g.ID == "fs25" {
				v = "mise à jour manuelle : choix 4"
			}
			if st.Latest != "" && st.Latest != st.Installed {
				v = "mise à jour disponible : " + st.Latest
			}
			add(cBase, fmt.Sprintf("Version : %s (%s)", st.Installed, v))
			if st.Error != "" {
				add(cErr, "Dernier incident : "+st.Error)
				if t := fixText(errors.New(st.Error)); t != "" {
					add(cWarn, t)
				}
			}
		}
		if g.Notes != "" {
			add(cDim, g.Notes)
		}
		type item struct {
			label string
			f     func() error
		}
		items := []item{
			{"Installer automatiquement", func() error { return install(g, installOpts{}) }},
			{"Installer en choisissant mes réglages", func() error { return install(g, installOpts{Ask: true}) }}}
		if installed {
			items = []item{
				{"Démarrer", func() error { return doStart(g) }},
				{"Arrêter", func() error { return doStop(g) }},
				{"Redémarrer", func() error { return doControl(g, "restart") }},
				{"Mettre à jour maintenant", func() error { return doControl(g, "update") }},
				{"Sauvegarder maintenant (redémarre le serveur)", func() error { return doControl(g, "backup") }},
				{"Ouvrir les ports du jeu", func() error { return setPorts(g, true, true) }},
				{"Fermer les ports du jeu", func() error { return setPorts(g, false, false) }},
				{"Modifier les réglages", func() error { return editConfig(g) }},
				{"Infos de connexion et mots de passe", func() error { return showInfo(g) }},
				{"Voir le journal en direct", func() error { return followLog(g, false) }},
				{"Envoyer une commande au jeu", func() error { return console(g) }},
				{"Importer une partie (dossier, .rar ou .zip déposé avec WinSCP)", func() error { return importSave(g, installOpts{}) }},
				{"Désinstaller", func() error { return uninstall(g) }}}
			if g.NoImport {
				items = slices.DeleteFunc(items, func(it item) bool { return strings.HasPrefix(it.label, "Importer une partie") })
			}
			if g.ID == "ark" {
				items = append(items, item{"Réglages ARK : PvE/PvP, dinos, GameUserSettings.ini, Game.ini", func() error { arkMenu(); return nil }})
			}
			if g.ID == "fs25" {
				items[3].label = "Mettre à jour le jeu ou changer la clé"
			}
			if g.ID == "hytale" {
				items = append(items, item{"Récupérer le code de connexion Hytale", func() error { return hytaleCode(false) }})
			}
			if len(modList(g)) > 0 {
				items = append(items, item{modsLabel(g), func() error { return modsMenu(g) }})
			}
		}
		spec := &menuSpec{title: strings.ToUpper(g.Name), hint: "Choisissez une action", info: info, back: "0", quit: "Retour",
			items: func() (l []menuItem) {
				for i, it := range items {
					l = append(l, menuItem{key: itoa(i + 1), label: it.label})
				}
				return append(l, menuItem{key: "0", label: "Retour"})
			}}
		choice, fancy := pickMenu(spec, cursor)
		if !fancy {
			header(g.Name)
			fmt.Println(strings.Join(info, "\n") + "\n")
			for i, it := range items {
				fmt.Printf("   %s %s\n", col(cNum, pad("["+itoa(i+1)+"]", 5)), it.label)
			}
			fmt.Printf("   %s Retour\n\n", col(cNum, "[0]  "))
			choice = ask("Votre choix :")
		}
		n, err := strconv.Atoi(choice)
		if err != nil || n > len(items) || n < 0 {
			continue
		}
		if n == 0 {
			return
		}
		fmt.Println("\n  " + col(cNum, "▶ "+items[n-1].label) + col(cDim, "  "+copyright) + "\n")
		if err := items[n-1].f(); err != nil {
			bad(err)
		}
		if strings.HasPrefix(items[n-1].label, "Réglages ARK") {
			continue
		}
		pause()
	}
}

// --- Actions ----------------------------------------------------------------

func needInstalled(g *Game) error {
	if !serviceInstalled(g) {
		return fmt.Errorf("%s n'est pas installé", g.Name)
	}
	return nil
}

func doStart(g *Game) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	if err := serviceSetBoot(g, true); err != nil {
		return err
	}
	if err := serviceStart(g); err != nil {
		return err
	}
	ok("%s démarre, et se relancera avec la machine.", g.Name)
	return nil
}

func doStop(g *Game) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	fmt.Println("  Arrêt propre en cours (jusqu'à 2 minutes)...")
	if err := serviceStop(g); err != nil {
		return err
	}
	if err := serviceSetBoot(g, false); err != nil {
		return err
	}
	ok("%s est arrêté, et le restera même après un redémarrage de la machine.", g.Name)
	return nil
}

func doControl(g *Game, action string) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	if g.ID == "fs25" && action == "update" { // seul le jeu lui-même sait se mettre à jour
		return fsRenew()
	}
	if !serviceActive(g) {
		if action == "restart" {
			return doStart(g)
		}
		return errors.New("démarrez d'abord le serveur")
	}
	if p := loadState(g).Phase; p != "en_ligne" && p != "demarrage" {
		// le superviseur ne lit les demandes que jeu lancé ; en erreur, on relance le service
		if p != "erreur" && p != "redemarrage" {
			return errors.New("une opération est déjà en cours, réessayez dans un instant")
		}
		if err := serviceStop(g); err != nil {
			return err
		}
		return doStart(g)
	}
	if err := sendControl(g, action, ""); err != nil {
		return err
	}
	ok("Demande transmise. Suivez l'avancement dans le journal.")
	return nil
}

func setPorts(g *Game, open, askAdmin bool) error {
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	c.PortsOpen = open
	if !open {
		c.RemoteAdmin = false
	} else if askAdmin {
		c.RemoteAdmin = hasAdminPort(g) && confirm("Ouvrir aussi le port d'administration ? Déconseillé, inutile pour jouer")
	}
	if c.RemoteAdmin {
		warn("Administration accessible depuis Internet : gardez un mot de passe admin long.")
	}
	if err := saveConfig(g, c); err != nil {
		return err
	}
	return applyPorts(g, c, true)
}

func hasAdminPort(g *Game) bool {
	for _, p := range g.Ports {
		if p.Admin {
			return true
		}
	}
	return false
}

func applyPorts(g *Game, c *GameConfig, verbose bool) error {
	for _, p := range g.Ports {
		open := c.PortsOpen && (!p.Admin || c.RemoteAdmin)
		if err := firewallSet(g, p, c.Ports[p.Key], open); err != nil {
			return fmt.Errorf("port %d/%s : %w", c.Ports[p.Key], p.Proto, err)
		}
		if verbose {
			state := "fermé"
			if open {
				state = "ouvert"
			}
			ok("%s %s %s", pad(fmt.Sprintf("%d/%s", c.Ports[p.Key], p.Proto), 11), pad(state, 7), p.Usage)
		}
	}
	if verbose {
		fmt.Println(col(cDim, "  ("+firewallNote()+")"))
		fmt.Println(col(cDim, "  Pensez au pare-feu de votre hébergeur ou à votre box : ouvrez-y les mêmes ports."))
	}
	return nil
}

func askSettings(g *Game, c *GameConfig) {
	fmt.Println(col(cDim, "  Entrée = garder la valeur, - = vider"))
	num := func(label string, v *int) {
		if n, err := strconv.Atoi(askDefault(label, itoa(*v))); err == nil {
			*v = n
		} else {
			warn("nombre invalide, valeur conservée")
		}
	}
	boolean := func(label string, v *bool) {
		switch strings.ToLower(askDefault(label, yesno(*v))) {
		case "o", "oui":
			*v = true
		case "n", "non":
			*v = false
		}
	}
	c.Name = askDefault("Nom du serveur", c.Name)
	if g.hasPassword() {
		c.Password = askDefault("Mot de passe des joueurs", c.Password)
	}
	if g.hasAdmin() {
		c.AdminPassword = askDefault("Mot de passe administrateur", c.AdminPassword)
	}
	num("Joueurs maximum", &c.MaxPlayers)
	if g.WorldLabel != "" {
		c.World = askDefault(g.WorldLabel, c.World)
	}
	if g.Token != "" {
		c.Token = askDefault(g.Token, c.Token)
	}
	if g.ID == "7days" {
		num("Graine de la carte aléatoire", &c.Seed)
	}
	if g.ID == "rust" {
		num("Graine de la carte", &c.Seed)
		num("Taille de la carte (1000 à 6000)", &c.WorldSize)
	}
	if g.usesJava() {
		num("RAM pour le jeu (Mo)", &c.RAMMB)
	}
	if g.ID == "minecraft" {
		c.Version = askDefault("Version (latest = toujours la dernière)", c.Version)
	}
	if g.ID == "palworld" || g.ID == "valheim" {
		boolean("Visible dans la liste publique", &c.Public)
	}
	if g.ID == "valheim" {
		boolean("Crossplay Xbox / Game Pass", &c.Crossplay)
	}
	for _, p := range g.Ports {
		if _, auto := g.Follow[p.Key]; auto {
			continue
		}
		n := c.Ports[p.Key]
		num(fmt.Sprintf("Port %s - %s", p.Proto, p.Usage), &n)
		c.Ports[p.Key] = n
	}
	if g.ID != "fs25" {
		boolean("Mise à jour automatique", &c.AutoUpdate)
	}
	c.DailyRestart = askDefault("Redémarrage + sauvegarde chaque jour à (HH:MM)", c.DailyRestart)
	c.ExtraArgs = askDefault("Arguments de lancement supplémentaires", c.ExtraArgs)
}

func editConfig(g *Game) error {
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	old := map[string]int{}
	for k, v := range c.Ports {
		old[k] = v
	}
	askSettings(g, c)
	if err := c.validate(g); err != nil {
		return err
	}
	for _, p := range g.Ports { // refermer les anciens ports avant d'ouvrir les nouveaux
		if old[p.Key] != c.Ports[p.Key] {
			if err := firewallSet(g, p, old[p.Key], false); err != nil {
				warn("ancien port %d non refermé : %v", old[p.Key], err)
			}
		}
	}
	if err := saveConfig(g, c); err != nil {
		return err
	}
	if err := applyPorts(g, c, false); err != nil {
		warn("%v", err)
	}
	ok("Réglages enregistrés.")
	if serviceActive(g) && confirm("Redémarrer le serveur pour les appliquer ?") {
		return doControl(g, "restart")
	}
	return nil
}

func showInfo(g *Game) error {
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	fmt.Println()
	row := func(k, v string) { fmt.Println("   " + pad(k, 22) + col(cOK, v)) }
	row("Nom", c.Name)
	for _, ip := range localIPs() {
		row("Adresse", net.JoinHostPort(ip, itoa(c.Ports["game"])))
	}
	if g.hasPassword() {
		row("Mot de passe", c.Password)
	}
	if g.hasAdmin() {
		row("Mot de passe admin", c.AdminPassword)
	}
	if g.ID == "fs25" {
		row("Panneau web", "http://"+net.JoinHostPort(append(localIPs(), "127.0.0.1")[0], itoa(c.Ports["web"]))+"  (depuis le serveur)")
		row("Compte du panneau", fsWebUser+" / "+c.WebPassword)
		row("Dossier des mods", filepath.Join(fsProfile(), "mods"))
	}
	switch g.ID {
	case "corekeeper":
		if b, err := os.ReadFile(g.data("GameID.txt")); err == nil {
			row("Code de partie", strings.TrimSpace(string(b)))
		} else {
			row("Code de partie", "affiché après le premier démarrage")
		}
	case "satisfactory":
		row("Mot de passe", "à créer dans le jeu (Gestionnaire de serveurs)")
	case "windrose":
		var doc map[string]map[string]any
		if b, err := os.ReadFile(filepath.Join(g.dir(), "R5", "ServerDescription.json")); err == nil {
			_ = json.Unmarshal(b, &doc) // les autres champs ne sont pas des objets
		}
		if code, _ := doc["ServerDescription_Persistent"]["InviteCode"].(string); code != "" {
			row("Code d'invitation", code)
		}
	case "sonsforest":
		row("Administrateurs", g.data("ownerswhitelist.txt"))
	case "fivem":
		row("Ressources", g.data("resources"))
		row("Réglages FiveM", g.data("server.cfg"))
	case "ets2":
		row("Réglages du convoi", filepath.Join(ets2Home(), "server_config.sii"))
		row("Fichiers de la carte", ets2Drop())
	}
	row("Fichiers du serveur", g.dir())
	row("Réglages", configPath(g))
	row("Sauvegardes", backupDir(g))
	row("Journal", logPath(g))
	fmt.Println(col(cDim, "   Si l'adresse est privée (10.x, 192.168.x), donnez à vos amis l'IP publique du VPS."))
	return nil
}

func localIPs() (out []string) {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsGlobalUnicast() {
			out = append(out, n.IP.String())
		}
	}
	return
}

func tailLines(s string, n int) string {
	l := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return strings.Join(l[max(0, len(l)-n):], "\n")
}

// followLog affiche le journal en direct. untilOnline : s'arrête quand le jeu est en ligne.
func followLog(g *Game, untilOnline bool) error {
	f, err := os.Open(logPath(g))
	for i := 0; err != nil && i < 30 && untilOnline; i++ {
		time.Sleep(time.Second)
		f, err = os.Open(logPath(g))
	}
	if err != nil {
		return errors.New("pas encore de journal")
	}
	defer func() { f.Close() }()
	if st, err := f.Stat(); err == nil && st.Size() > 6000 && !untilOnline {
		_, _ = f.Seek(-6000, io.SeekEnd)
	}
	fmt.Println(col(cDim, "  Ctrl+C pour revenir (le serveur continue de tourner)\n"))
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	begun, lastCode := time.Now(), ""
	buf := make([]byte, 32<<10)
	var out io.Writer = os.Stdout
	var view *logView
	if untilOnline && animated() {
		view = &logView{w: os.Stdout}
		out = view
	}
	for {
		for {
			n, _ := f.Read(buf)
			if n == 0 {
				break
			}
			_, _ = out.Write(buf[:n])
		}
		if cur, err := os.Stat(logPath(g)); err == nil { // journal archivé : rouvrir le nouveau
			if st, err := f.Stat(); err == nil && !os.SameFile(cur, st) {
				if nf, err := os.Open(logPath(g)); err == nil {
					f.Close()
					f = nf
				}
			}
		}
		if untilOnline {
			if g.ID == "hytale" {
				if c, ok := pendingHytaleCode(); ok && c.Code != lastCode {
					lastCode = c.Code
					if view != nil {
						view.p.erase(os.Stdout)
					}
					printHytaleCode(c)
				}
			}
			st := loadState(g)
			if st.Since.After(begun) || st.Phase == "en_ligne" {
				switch st.Phase {
				case "en_ligne":
					return nil
				case "erreur":
					return errors.New(st.Error + " (nouvel essai automatique en arrière-plan)")
				}
			}
			if !serviceActive(g) && time.Since(begun) > 15*time.Second {
				return errors.New("le service s'est arrêté")
			}
		}
		wait := 400 * time.Millisecond
		if view != nil {
			view.tick(phaseLabels[loadState(g).Phase][1])
			wait = 120 * time.Millisecond
		}
		select {
		case <-sig:
			fmt.Println()
			if untilOnline {
				return errors.New("suivi interrompu : l'installation continue en arrière-plan")
			}
			return nil
		case <-time.After(wait):
		}
	}
}

func console(g *Game) error {
	if !g.hasConsole() {
		return errors.New("ce jeu n'accepte pas de commandes à distance")
	}
	if !serviceActive(g) {
		return errors.New("le serveur est arrêté")
	}
	if g.ID == "palworld" {
		fmt.Println("  Palworld : le texte est affiché à tous les joueurs.")
	}
	line := ask("Commande :")
	if line == "" {
		return nil
	}
	if err := sendControl(g, "cmd", line); err != nil {
		return err
	}
	ok("Envoyée. La réponse s'affiche dans le journal.")
	return nil
}

func uninstall(g *Game) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	warn("Le serveur %s sera supprimé. Une sauvegarde du monde est faite avant.", g.Name)
	if ask("Tapez "+g.ID+" pour confirmer :") != g.ID {
		return errors.New("annulé")
	}
	if err := serviceStop(g); err != nil {
		return err
	}
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	if installedVersion(g) != "" {
		if err := backup(g, c); err != nil {
			return fmt.Errorf("sauvegarde impossible, rien n'a été supprimé : %w", err)
		}
	}
	c.PortsOpen, c.RemoteAdmin = false, false
	if err := applyPorts(g, c, false); err != nil {
		warn("%v", err)
	}
	if err := serviceRemove(g); err != nil {
		return err
	}
	old := []string{g.dir(), configPath(g), statePath(g), filepath.Join(baseDir, "proton", "prefix-"+g.ID)}
	if g.ID == "fs25" {
		old = append(old, fsProfile())
	}
	for _, p := range old {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	ok("%s supprimé. Sauvegardes conservées dans %s", g.Name, backupDir(g))
	return nil
}

func discordMenu() {
	header("Messages Discord")
	fmt.Println("   Dans Discord : Paramètres du salon > Intégrations > Webhooks > Nouveau webhook")
	fmt.Println("   puis « Copier l'URL du webhook » et collez-la ici.")
	fmt.Println(col(cDim, "   Entrée = annuler, - = désactiver"))
	fmt.Println()
	v := ask("Lien du webhook :")
	if v == "" {
		return
	}
	if v == "-" {
		v = ""
	}
	if err := setDiscord(v); err != nil {
		bad(err)
	} else if v == "" {
		ok("Messages désactivés.")
	} else {
		ok("Message d'essai envoyé.")
	}
	pause()
}

func setDiscord(url string) error {
	if url != "" {
		if err := checkWebhook(url); err != nil {
			return err
		}
		if err := discordSend(url, green, "✅ Luncher Serveur est relié à ce salon", "Vous recevrez ici les démarrages, arrêts, plantages et mises à jour."); err != nil {
			return fmt.Errorf("Discord a refusé le message : %w", err)
		}
	}
	return writeJSON(globalPath(), Global{Discord: url})
}

// --- Hytale -----------------------------------------------------------------

func printHytaleCode(c HytaleCode) {
	fmt.Println()
	fmt.Println(col(cTitle, "  ┌─ CONNEXION HYTALE : "+c.Kind))
	fmt.Println(col(cTitle, "  │ ") + "1. Ouvrez ce lien sur votre PC ou téléphone :")
	fmt.Println(col(cTitle, "  │    ") + col(cOK, c.URL))
	fmt.Println(col(cTitle, "  │ ") + "2. Connectez-vous avec le compte Hytale qui possède le jeu")
	fmt.Println(col(cTitle, "  │ ") + "3. Vérifiez le code et validez : " + col(cNum, c.Code))
	left := (hytaleCodeLife - time.Since(c.Date)).Round(time.Minute)
	fmt.Println(col(cTitle, "  └─ ") + col(cDim, fmt.Sprintf("encore valable environ %s", strings.TrimSuffix(left.String(), "0s"))))
	fmt.Println()
}

// hytaleCode affiche le code en attente, ou en demande un nouveau au serveur.
func hytaleCode(renew bool) error {
	g := findGame("hytale")
	if err := needInstalled(g); err != nil {
		return err
	}
	if !renew {
		if c, ok := pendingHytaleCode(); ok {
			printHytaleCode(c)
			return nil
		}
	}
	if !serviceActive(g) {
		return errors.New("démarrez d'abord le serveur Hytale")
	}
	switch p := loadState(g).Phase; p {
	case "en_ligne", "demarrage":
		if !renew && !confirm("Aucun code en attente : le serveur est sans doute déjà connecté. Demander un nouveau code ?") {
			return nil
		}
		os.Remove(hytaleCodePath())
		if err := sendControl(g, "cmd", "/auth login device"); err != nil {
			return err
		}
	case "erreur", "redemarrage": // le téléchargement attend une validation expirée : on le relance
		if err := serviceStop(g); err != nil {
			return err
		}
		if err := serviceStart(g); err != nil {
			return err
		}
	}
	fmt.Println("  Attente du code (60 secondes maximum)...")
	for range 60 {
		time.Sleep(time.Second)
		if c, ok := pendingHytaleCode(); ok {
			printHytaleCode(c)
			return nil
		}
	}
	return errors.New("aucun code reçu : consultez le journal (luncher journal hytale)")
}

// --- ARK --------------------------------------------------------------------

func arkMenu() {
	opts, cats := arkOptions()
	for {
		header("Réglages ARK")
		if arkHasPending() {
			fmt.Println(col(cWarn, "   Modifications enregistrées, pas encore appliquées : choisissez [A]") + "\n")
		}
		fmt.Printf("   %s Choisir le mode : PvP, PvE, ou PvE à certaines heures\n", col(cNum, "[M]  "))
		for i, c := range cats {
			fmt.Printf("   %s %s\n", col(cNum, pad("["+itoa(i+1)+"]", 5)), c)
		}
		fmt.Printf("\n   %s Ouvrir GameUserSettings.ini en entier\n", col(cNum, "[U]  "))
		fmt.Printf("   %s Ouvrir Game.ini en entier\n", col(cNum, "[G]  "))
		fmt.Printf("   %s Appliquer maintenant (redémarre le serveur)\n", col(cNum, "[A]  "))
		fmt.Printf("   %s Retour\n\n", col(cNum, "[0]  "))
		var err error
		switch c := strings.ToLower(ask("Votre choix :")); c {
		case "0":
			return
		case "m":
			err = arkModeMenu()
		case "u":
			err = arkEditMenu("gus")
		case "g":
			err = arkEditMenu("game")
		case "a":
			err = doControl(findGame("ark"), "restart")
		default:
			if n, e := strconv.Atoi(c); e == nil && n >= 1 && n <= len(cats) {
				arkCategory(opts, cats[n-1])
			}
			continue
		}
		if err != nil {
			bad(err)
		}
		pause()
	}
}

func arkEditMenu(kind string) error {
	if err := arkEdit(kind); err != nil {
		return err
	}
	ok("%s enregistré. Choisissez [A] pour l'appliquer.", arkFiles[kind])
	return nil
}

func arkModeMenu() error {
	fmt.Println("\n   1 = PvP tout le temps   2 = PvE tout le temps   3 = PvP avec PvE à certaines heures")
	var err error
	switch ask("Mode :") {
	case "1":
		err = arkMode("pvp", "", "")
	case "2":
		err = arkMode("pve", "", "")
	case "3":
		fmt.Println(col(cDim, "   Heure de la machine actuellement : "+time.Now().Format("15:04 MST")))
		err = arkMode("horaires", ask("Début du PvE (HH:MM) :"), ask("Fin du PvE (HH:MM) :"))
	default:
		return errors.New("annulé")
	}
	if err == nil {
		ok("Mode enregistré. Choisissez [A] pour l'appliquer.")
	}
	return err
}

func arkCategory(all []ArkOption, cat string) {
	var opts []ArkOption
	for _, o := range all {
		if o.Cat == cat {
			opts = append(opts, o)
		}
	}
	msg := ""
	for {
		header("ARK · " + cat)
		texts := map[string]string{}
		for k := range arkFiles {
			t, err := arkRead(k)
			if err != nil {
				bad(err)
				pause()
				return
			}
			texts[k] = t
		}
		for i, o := range opts {
			v, set := iniGet(texts[o.File], o.Section, o.Key)
			show := col(cOK, o.show(v))
			if !set {
				d := o.show(o.Default)
				if d == "" {
					d = "valeur du jeu"
				}
				show = col(cDim, d+" (défaut)")
			}
			label := o.Label
			if label == "" {
				label = o.Key
			}
			fmt.Printf("   %s %s : %s\n", col(cNum, pad("["+itoa(i+1)+"]", 5)), label, show)
			if o.Label != "" {
				fmt.Println(col(cDim, "         "+o.Key+" · "+arkFiles[o.File]))
			}
		}
		if msg != "" {
			fmt.Println("\n  " + msg)
			msg = ""
		}
		fmt.Println(col(cDim, "\n   Tapez le numéro à modifier, 0 pour revenir"))
		n, err := strconv.Atoi(ask("Votre choix :"))
		if err != nil || n < 0 || n > len(opts) {
			continue
		}
		if n == 0 {
			return
		}
		o := opts[n-1]
		hint := map[string]string{"bool": "oui/non", "nombre": "nombre", "heure": "HH:MM", "texte": "texte"}[o.Type]
		v := ask(fmt.Sprintf("%s (%s, - = défaut) :", o.Key, hint))
		if v == "" {
			continue
		}
		if v == "-" {
			v = ""
		}
		if err := arkSet([][2]string{{o.Key, v}}); err != nil {
			msg = col(cErr, "✖ "+err.Error())
		} else {
			msg = col(cOK, "✔ Enregistré.") + " Pensez à [A] Appliquer dans le menu précédent."
		}
	}
}
