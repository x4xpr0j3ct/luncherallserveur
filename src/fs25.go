package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Farming Simulator 25. Le serveur est livré avec le jeu payant : l'acheteur
// dépose l'installeur GIANTS, le programme l'installe, l'acheteur saisit sa clé
// une fois dans le jeu, puis tout est automatique. dedicatedServer.exe n'ouvre
// qu'un panneau web : la partie est lancée en remplissant son formulaire.

const (
	fsGame     = "FarmingSimulator2025.exe"
	fsServer   = "dedicatedServer.exe"
	fsWebUser  = "admin"
	fsPortal   = "https://eshop.giants-software.com/downloads.php"
	fsNoUpdate = "mises à jour : commande « luncher maj fs25 »"
)

func fsInstallers() string { return filepath.Join(baseDir, "installeurs", "fs25") }

// fsProfile : licence, parties, mods et DLC, dans les Documents du compte qui fait tourner le serveur.
func fsProfile() string {
	docs := filepath.Join(protonPrefix(findGame("fs25")), "pfx", "drive_c", "users", "steamuser", "Documents")
	if runtime.GOOS == "windows" {
		docs = filepath.Join(os.Getenv("SystemRoot"), "ServiceProfiles", "LocalService", "Documents")
	}
	return filepath.Join(docs, "My Games", "FarmingSimulator2025")
}

func fsVersion(g *Game) string {
	if !fileExists(filepath.Join(g.dir(), fsServer)) {
		return ""
	}
	b, _ := os.ReadFile(filepath.Join(g.dir(), "VERSION"))
	if v := strings.TrimSpace(decodeText(b)); reVer.MatchString(v) {
		return v
	}
	return "installée"
}

func fsLicensed() bool {
	l, _ := filepath.Glob(filepath.Join(fsProfile(), "*.dat"))
	return len(l) > 0
}

// --- Fichiers de configuration ----------------------------------------------

const fsServerXML = `<?xml version="1.0" encoding="utf-8" standalone="no" ?>
<server>
    <webserver port="7999">
        <initial_admin>
            <username>admin</username>
            <passphrase></passphrase>
        </initial_admin>
    </webserver>
    <game description="Farming Simulator 25" name="FarmingSimulator2025" exe="FarmingSimulator2025Game.exe">
        <logos>
            <login>template/loginLogo.jpg</login>
            <bottom>template/bottomLogo.jpg</bottom>
        </logos>
    </game>
</server>
`

const fsConfigXML = `<?xml version="1.0" encoding="utf-8" standalone="no" ?>
<gameserver>
    <settings>
        <savegame_index>1</savegame_index>
        <language>fr</language>
        <auto_save_interval>180.000000</auto_save_interval>
        <stats_interval>360.000000</stats_interval>
        <crossplay_allowed>true</crossplay_allowed>
        <initialMoney>500000</initialMoney>
        <initialLoan>0</initialLoan>
        <economicDifficulty>2</economicDifficulty>
        <pause_game_if_empty>2</pause_game_if_empty>
        <mapFilename>default</mapFilename>
    </settings>
</gameserver>
`

// xmlSet remplace le contenu de <tag>, ou l'ajoute à la fin du bloc parent.
func xmlSet(s, parent, tag, value string) string {
	node := "<" + tag + ">" + html.EscapeString(value) + "</" + tag + ">"
	re := regexp.MustCompile(`(?s)<` + tag + `>.*?</` + tag + `>|<` + tag + `\s*/>`)
	if loc := re.FindStringIndex(s); loc != nil {
		return s[:loc[0]] + node + s[loc[1]:]
	}
	if i := strings.Index(s, "</"+parent+">"); i >= 0 {
		return s[:i] + "    " + node + "\n    " + s[i:]
	}
	return s
}

func fsWriteFiles(g *Game, c *GameConfig) error {
	err := editFile(filepath.Join(g.dir(), "dedicatedServer.xml"), "", func(s string) (string, error) {
		if strings.TrimSpace(s) == "" {
			s = fsServerXML
		}
		s = regexp.MustCompile(`<webserver port="\d*"`).ReplaceAllString(s, `<webserver port="`+itoa(c.Ports["web"])+`"`)
		if strings.Contains(s, "<initial_admin>") {
			s = xmlSet(s, "initial_admin", "username", fsWebUser)
			s = xmlSet(s, "initial_admin", "passphrase", c.WebPassword)
		}
		return s, nil
	})
	if err != nil {
		return err
	}
	return editFile(filepath.Join(fsProfile(), "dedicated_server", "dedicatedServerConfig.xml"), "", func(s string) (string, error) {
		if strings.TrimSpace(s) == "" {
			s = fsConfigXML
		}
		set := [][2]string{{"game_name", c.Name}, {"admin_password", c.AdminPassword}, {"game_password", c.Password},
			{"max_player", itoa(c.MaxPlayers)}, {"port", itoa(c.Ports["game"])}}
		if saves, _ := filepath.Glob(filepath.Join(fsProfile(), "savegame[0-9]*", "careerSavegame.xml")); len(saves) == 0 {
			set = append(set, [2]string{"mapID", c.World}) // la carte d'une partie commencée ne change plus
		}
		for _, kv := range set {
			s = xmlSet(s, "settings", kv[0], kv[1])
		}
		return s, nil
	})
}

// --- Panneau web officiel ---------------------------------------------------

type fsPanel struct{ base, cookie string }

var fsHTTP = &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (p *fsPanel) request(method string, form url.Values) (string, *http.Response, error) {
	target := p.base + "/index.html?lang=en"
	req, err := http.NewRequest(method, target, strings.NewReader(form.Encode()))
	if err != nil {
		return "", nil, err
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Referer", target)
	req.Header.Set("Origin", p.base)
	if p.cookie != "" {
		req.Header.Set("Cookie", p.cookie)
	}
	r, err := fsHTTP.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err == nil && r.StatusCode >= 400 {
		err = fmt.Errorf("le panneau web répond %s", r.Status)
	}
	return string(b), r, err
}

// fsLogin : le panneau n'écoute que sur une des adresses de la machine.
func fsLogin(c *GameConfig) (*fsPanel, error) {
	err := errors.New("le panneau web ne répond pas encore")
	for _, ip := range append([]string{"127.0.0.1"}, localIPs()...) {
		addr := net.JoinHostPort(ip, itoa(c.Ports["web"]))
		conn, e := net.DialTimeout("tcp", addr, 2*time.Second)
		if e != nil {
			continue
		}
		conn.Close()
		p := &fsPanel{base: "http://" + addr}
		_, r, e := p.request("POST", url.Values{"username": {fsWebUser}, "password": {c.WebPassword}, "login": {"Login"}})
		if e != nil {
			err = e
			continue
		}
		for _, k := range r.Cookies() {
			if strings.EqualFold(k.Name, "SessionID") {
				p.cookie = k.Name + "=" + k.Value
				return p, nil
			}
		}
		err = errors.New("le panneau web refuse la connexion : son mot de passe a peut-être été changé")
	}
	return nil, err
}

var (
	reInput  = regexp.MustCompile(`(?is)<input\b[^>]*>`)
	reSelect = regexp.MustCompile(`(?is)(<select\b[^>]*>)(.*?)</select>`)
	reOption = regexp.MustCompile(`(?is)<option\b[^>]*>`)
	reAttr   = regexp.MustCompile(`(?is)\s([a-z_-]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'))?`)
)

func tagAttrs(tag string) map[string]string {
	m := map[string]string{}
	for _, a := range reAttr.FindAllStringSubmatch(tag, -1) {
		m[strings.ToLower(a[1])] = html.UnescapeString(a[2] + a[3])
	}
	return m
}

// fsForm lit les valeurs affichées dans le formulaire de démarrage.
func fsForm(page string) (url.Values, error) {
	v := url.Values{}
	for _, t := range reInput.FindAllString(page, -1) {
		a := tagAttrs(t)
		if strings.EqualFold(a["type"], "checkbox") {
			if _, on := a["checked"]; on {
				v.Set(a["name"], "on")
			}
			continue
		}
		v.Set(a["name"], a["value"])
	}
	for _, m := range reSelect.FindAllStringSubmatch(page, -1) {
		name := tagAttrs(m[1])["name"]
		for i, o := range reOption.FindAllString(m[2], -1) {
			a := tagAttrs(o)
			if _, sel := a["selected"]; sel || i == 0 {
				v.Set(name, a["value"])
			}
		}
	}
	out := url.Values{}
	for _, k := range []string{"game_name", "admin_password", "game_password", "savegame", "server_port", "max_player",
		"mp_language", "auto_save_interval", "stats_interval", "pause_game_if_empty"} {
		if !v.Has(k) {
			return nil, fmt.Errorf("formulaire du panneau web inattendu (champ %s absent)", k)
		}
		out.Set(k, v.Get(k))
	}
	out.Set("crossplay_allowed", "off")
	if v.Get("crossplay_allowed") == "on" {
		out.Set("crossplay_allowed", "on")
	}
	return out, nil
}

// fsStart démarre la partie. false : elle est déjà lancée.
func fsStart(c *GameConfig) (bool, error) {
	p, err := fsLogin(c)
	if err != nil {
		return false, err
	}
	page, _, err := p.request("GET", nil)
	if err != nil {
		return false, err
	}
	if strings.Contains(page, `name="stop_server"`) {
		return false, nil
	}
	form, err := fsForm(page)
	if err != nil {
		return false, err
	}
	for k, v := range map[string]string{"game_name": c.Name, "admin_password": c.AdminPassword, "game_password": c.Password,
		"server_port": itoa(c.Ports["game"]), "max_player": itoa(c.MaxPlayers), "start_server": "Start"} {
		form.Set(k, v)
	}
	_, _, err = p.request("POST", form)
	return err == nil, err
}

// fsStop arrête la partie avant de fermer le panneau.
func fsStop(c *GameConfig) error {
	p, err := fsLogin(c)
	if err != nil {
		return err
	}
	if _, _, err = p.request("POST", url.Values{"stop_server": {"Stop"}}); err != nil {
		return err
	}
	for range 30 {
		if !portListening("UDP", c.Ports["game"]) {
			return nil
		}
		time.Sleep(time.Second)
	}
	return errors.New("la partie est encore ouverte après 30 secondes")
}

// --- Installation et clé (assisté) ------------------------------------------

func fsInstallHelp() error {
	return fmt.Errorf(`installeur de Farming Simulator 25 introuvable.
    1. Achetez la version PC « GIANTS » (pas Steam). Pour jouer et héberger, il faut deux licences.
    2. Relancez avec votre clé : luncher installer 8 --cle VOTRE_CLE
       ou téléchargez le jeu vous-même : %s
    3. Mettez le fichier .exe, .zip ou .img dans : %s
       ou donnez son lien : luncher installer 8 --installeur "LIEN"
       (extensions DLC en .exe : sous-dossier « dlc »)
    4. Relancez : luncher installer 8`, fsPortal, fsInstallers())
}

// fsFindInstaller cherche le programme d'installation, puis une archive à ouvrir.
func fsFindInstaller(dir string) (exe, archive string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		n, p := strings.ToLower(e.Name()), filepath.Join(dir, e.Name())
		switch {
		case e.IsDir():
		case n == strings.ToLower(fsGame), n == "setup.exe":
			return p, ""
		case strings.HasSuffix(n, ".exe") && strings.HasPrefix(n, "farmingsimulator"):
			exe = p
		case strings.HasSuffix(n, ".zip"), strings.HasSuffix(n, ".img"), strings.HasSuffix(n, ".iso"):
			archive = p
		}
	}
	return
}

func fsDownload(ctx context.Context, link string) error {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" {
		return errors.New("--installeur : un lien https est attendu")
	}
	name := path.Base(u.Path)
	switch strings.ToLower(path.Ext(name)) {
	case ".exe", ".zip", ".img", ".iso":
	default:
		return errors.New("--installeur : le lien doit mener à un fichier .exe, .zip ou .img")
	}
	fmt.Println("  Téléchargement de", name, "(très gros fichier, patientez)...")
	return download(ctx, link, filepath.Join(fsInstallers(), filepath.Base(name)), nil, "")
}

// fsPrepare installe le jeu puis ouvre la fenêtre où l'acheteur saisit sa clé.
// Sous Linux, elle s'exécute avec le compte de service (voir fsSetup).
func fsPrepare(link string) error {
	g, ctx, key := findGame("fs25"), context.Background(), takeFSKey()
	installed := fsVersion(g) != ""
	if !installed {
		if link != "" {
			if err := fsDownload(ctx, link); err != nil {
				return err
			}
		}
		if exe, archive := fsFindInstaller(fsInstallers()); exe == "" && archive == "" {
			if key == "" {
				return fsInstallHelp()
			}
			fmt.Println("  Connexion au portail de GIANTS avec votre clé...")
			if err := fsPortalDownload(ctx, fsPortal, key, fsInstallers(), os.Stdout); err != nil {
				bad(err)
				fmt.Println("\n  Vous pouvez aussi déposer le fichier vous-même :")
				return fsInstallHelp()
			}
			ok("Jeu téléchargé")
		}
	}
	run, closeScreen, err := fsScreen(ctx, g)
	if err != nil {
		return err
	}
	defer closeScreen()
	if !installed {
		if err := os.MkdirAll(g.dir(), 0o750); err != nil {
			return err
		}
		exe, archive := fsFindInstaller(fsInstallers())
		if exe == "" {
			fmt.Println("  Ouverture de", filepath.Base(archive), "...")
			dir, done, err := fsOpenArchive(ctx, archive)
			if err != nil {
				return err
			}
			defer done()
			if exe, _ = fsFindInstaller(dir); exe == "" {
				return fmt.Errorf("pas d'installeur dans %s", archive)
			}
		}
		fmt.Println("  Installation du jeu (10 à 40 minutes)...")
		if err := run(exe, "/SILENT", "/NOCANCEL", "/NOICONS", "/SP-", "/NORESTART", "/DIR="+winPath(g.dir())); err != nil {
			warn("l'installeur a signalé : %v", err)
		}
		if fsVersion(g) == "" {
			return fmt.Errorf("installation non terminée : %s est absent de %s", fsServer, g.dir())
		}
		ok("Jeu installé")
	}
	dlc, _ := filepath.Glob(filepath.Join(fsInstallers(), "dlc", "*.exe"))
	for _, p := range dlc {
		// FarmingSimulator25_highlandsFishingPack_1_1_0_0_ESD.exe → highlandsFishingPack
		if parts := strings.Split(filepath.Base(p), "_"); len(parts) > 1 && fileExists(filepath.Join(fsProfile(), "pdlc", parts[1]+".dlc")) {
			continue
		}
		fmt.Println("  Extension", filepath.Base(p), ": suivez la fenêtre qui s'ouvre.")
		if err := run(p); err != nil {
			warn("%v", err)
		}
	}
	fmt.Println(col(cTitle, "\n  ┌─ CLÉ FARMING SIMULATOR 25"))
	fmt.Println(col(cTitle, "  │ ") + "1. Le jeu s'ouvre : saisissez votre clé GIANTS dans sa fenêtre.")
	if key != "" {
		fmt.Println(col(cTitle, "  │ ") + "   Rappel de votre clé : " + col(cNum, key))
	}
	fmt.Println(col(cTitle, "  │ ") + "2. S'il propose une mise à jour, acceptez et attendez la fin.")
	fmt.Println(col(cTitle, "  │ ") + "3. S'il parle de la carte graphique, répondez Non : sans importance ici.")
	fmt.Println(col(cTitle, "  └─ ") + "4. Fermez le jeu, puis revenez ici.\n")
	go func() { _ = run(filepath.Join(g.dir(), fsGame)) }()
	ask("Appuyez sur Entrée quand la clé est acceptée et le jeu fermé :")
	closeScreen()
	if err := fsImportProfile(); err != nil {
		return err
	}
	if !fsLicensed() {
		return errors.New("clé non enregistrée par le jeu : relancez « luncher installer 8 » et saisissez-la")
	}
	ok("Clé enregistrée, version %s", fsVersion(g))
	return nil
}

// fsRenew rouvre le jeu : c'est lui qui se met à jour et qui change de clé.
func fsRenew() error {
	g := findGame("fs25")
	if err := needInstalled(g); err != nil {
		return err
	}
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	active := serviceActive(g)
	if active {
		fmt.Println("  Arrêt du serveur...")
		if err := serviceStop(g); err != nil {
			return err
		}
	}
	if fsVersion(g) != "" { // une mise à jour ne se fait jamais sans sauvegarde
		err = backup(g, c)
	}
	if err == nil {
		err = fsSetup("")
	}
	if active {
		if e := serviceStart(g); err == nil {
			err = e
		}
	}
	return err
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		return extractFile(filepath.Join(dst, rel), in, 0o640)
	})
}

// killOnClose : arrêt garanti d'un programme d'arrière-plan.
func killOnClose(cmd *exec.Cmd) { _ = cmd.Process.Kill(); _ = cmd.Wait() }

// fsSaved : parties, réglages et licence, sans les mods, DLC et journaux.
func fsSaved(rel string) bool {
	top, _, nested := strings.Cut(rel, "/")
	if !nested {
		return strings.HasSuffix(rel, ".dat")
	}
	return strings.HasPrefix(top, "savegame") || (top == "dedicated_server" && strings.HasSuffix(rel, ".xml"))
}
