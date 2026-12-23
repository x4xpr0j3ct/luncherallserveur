package main

// Jeux 18 à 28 : Project Zomboid, V Rising, Soulmask, Satisfactory, Don't Starve
// Together, ARK: Survival Evolved, Abiotic Factor, Core Keeper, Unturned,
// Terraria et Vintage Story.

import (
	"context"
	"crypto/md5"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

var survivalGames = []*Game{
	{Num: 18, ID: "zomboid", Name: "Project Zomboid", SteamApp: "380870", NoImport: true,
		Ports: []Port{
			{"game", 16261, "UDP", "Connexion des joueurs", false},
			{"direct", 16262, "UDP", "Connexion directe", false}},
		Follow: map[string]int{"direct": 1},
		Specs:  Specs{4, 8, 2, 4, 10, 20}, MaxPlayers: 16, LimitSlots: 100,
		Saves: []string{"donnees/Saves", "donnees/Server", "donnees/db"}},
	{Num: 19, ID: "vrising", Name: "V Rising", SteamApp: "1829350", WindowsBin: true, Display: true, OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 9876, "UDP", "Connexion des joueurs", false},
			{"query", 9877, "UDP", "Requêtes Steam", false}},
		Specs: Specs{8, 16, 4, 6, 10, 20}, MaxPlayers: 20, LimitSlots: 128,
		Saves: []string{"donnees/Saves", "donnees/Settings"}, AptPkgs: []string{"xvfb", "xauth"},
		Notes: "Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton."},
	{Num: 20, ID: "soulmask", Name: "Soulmask", SteamApp: "3017300", WinApp: "3017310", OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 8777, "UDP", "Connexion des joueurs", false},
			{"query", 27065, "UDP", "Requêtes Steam", false},
			{"echo", 18888, "TCP", "Console d'administration", true}},
		Specs: Specs{16, 24, 4, 6, 30, 50}, MaxPlayers: 20, LimitSlots: 70,
		Saves: []string{"WS/Saved"}},
	{Num: 21, ID: "satisfactory", Name: "Satisfactory", SteamApp: "1690800", OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 7817, "UDP", "Connexion des joueurs", false},
			{"gametcp", 7817, "TCP", "Gestion du serveur depuis le jeu", false},
			{"reliable", 8888, "TCP", "Échanges avec les joueurs", false}},
		Follow: map[string]int{"gametcp": 0},
		Specs:  Specs{8, 16, 4, 6, 20, 40}, MaxPlayers: 4, LimitSlots: 16,
		Saves: []string{"donnees", "FactoryGame/Saved"},
		Notes: "Dans le jeu : Gestionnaire de serveurs, ajoutez l'adresse et le port, puis créez la partie et le mot de passe."},
	{Num: 22, ID: "dst", Name: "Don't Starve Together", SteamApp: "343050", NoImport: true,
		Ports: []Port{
			{"game", 10999, "UDP", "Connexion des joueurs", false},
			{"master", 27019, "UDP", "Liste des serveurs Steam", false},
			{"auth", 8769, "UDP", "Vérification Steam", false}},
		Specs: Specs{2, 4, 2, 2, 5, 10}, MaxPlayers: 6, LimitSlots: 64,
		Saves: []string{"donnees/Cluster_1"}, AptPkgs: []string{"libcurl3-gnutls"},
		Token: "Jeton Klei (sur https://accounts.klei.com, Jeux > Don't Starve Together > Serveurs)", TokenNeeded: true,
		Notes: "Monde de surface seulement (pas les grottes)."},
	{Num: 23, ID: "arkse", Name: "ARK: Survival Evolved", SteamApp: "376030", OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 7779, "UDP", "Connexion des joueurs", false},
			{"raw", 7780, "UDP", "Connexion des joueurs (suite)", false},
			{"query", 27017, "UDP", "Requêtes Steam", false},
			{"rcon", 27022, "TCP", "Administration RCON", true}},
		Follow: map[string]int{"raw": 1},
		Specs:  Specs{8, 16, 4, 6, 60, 120}, MaxPlayers: 20, LimitSlots: 127,
		World: "TheIsland", WorldLabel: "Carte (TheIsland, TheCenter, Ragnarok, Valguero_P...)",
		Saves: []string{"ShooterGame/Saved/SavedArks", "ShooterGame/Saved/Config"}},
	{Num: 24, ID: "abiotic", Name: "Abiotic Factor", SteamApp: "2857200", WindowsBin: true, OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 7837, "UDP", "Connexion des joueurs", false},
			{"query", 27075, "UDP", "Requêtes Steam", false}},
		Specs: Specs{8, 16, 4, 6, 10, 20}, MaxPlayers: 6, LimitSlots: 24,
		World: "Cascade", WorldLabel: "Nom de la partie",
		Saves: []string{"AbioticFactor/Saved"},
		Notes: "Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton."},
	{Num: 25, ID: "corekeeper", Name: "Core Keeper", SteamApp: "1963720", Display: true, NoImport: true,
		Ports: []Port{{"game", 27085, "UDP", "Connexion directe", false}},
		Specs: Specs{4, 8, 2, 4, 5, 10}, MaxPlayers: 8, LimitSlots: 100,
		Saves: []string{"donnees"}, AptPkgs: []string{"xvfb", "xauth", "libxi6"},
		Notes: "Pour rejoindre : le code de partie, dans « Infos de connexion »."},
	{Num: 26, ID: "unturned", Name: "Unturned", SteamApp: "1110390", OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 27095, "UDP", "Requêtes Steam", false},
			{"jeu", 27096, "UDP", "Connexion des joueurs", false}},
		Follow: map[string]int{"jeu": 1},
		Specs:  Specs{4, 8, 2, 4, 10, 20}, MaxPlayers: 24, LimitSlots: 200,
		World: "PEI", WorldLabel: "Carte (PEI, Washington, Yukon, Russia, Germany)",
		Saves: []string{"Servers/luncher"},
		Token: "Jeton Steam (jeu 304930), pour apparaître dans la liste publique"},
	{Num: 27, ID: "terraria", Name: "Terraria", NoImport: true,
		Ports: []Port{{"game", 7777, "TCP", "Connexion des joueurs", false}},
		Specs: Specs{2, 4, 1, 2, 2, 5}, MaxPlayers: 8, LimitSlots: 255,
		World: "Monde", WorldLabel: "Nom du monde",
		Saves: []string{"donnees", "serverconfig.txt"}},
	{Num: 28, ID: "vintage", Name: "Vintage Story", NoImport: true,
		Ports: []Port{
			{"game", 42420, "TCP", "Connexion des joueurs", false},
			{"udp", 42420, "UDP", "Connexion des joueurs (positions)", false}},
		Follow: map[string]int{"udp": 0},
		Specs:  Specs{4, 8, 2, 4, 5, 15}, MaxPlayers: 16, LimitSlots: 200,
		Saves: []string{"donnees"}, AptPkgs: []string{"libicu-dev"},
		Notes: "Chaque joueur doit posséder le jeu (compte Vintage Story)."},
}

func init() {
	games = append(append(games, survivalGames...), actionGames...)
	if runtime.GOOS == "windows" {
		for _, g := range games {
			if g.WinApp != "" {
				g.SteamApp = g.WinApp
			}
		}
	}
}

// Pas d'import automatique pour ces jeux : on indique où copier les fichiers.
func init() {
	for _, g := range append(survivalGames, actionGames...) {
		saveHelp[g.ID] = []string{"copiez vos fichiers avec WinSCP, serveur arrêté, dans le dossier servers/" + g.ID}
	}
}

func isSurvival(g *Game) bool { return g.Num >= survivalGames[0].Num }

// launchSurvival prépare la commande de ces jeux ; Proton et écran virtuel viennent ensuite.
func (g *Game) launchSurvival(c *GameConfig, s *startSpec) error {
	d, win := g.dir(), runtime.GOOS == "windows"
	port := func(k string) string { return itoa(c.Ports[k]) }
	exe := func(linux, windows string) string {
		if win {
			return filepath.Join(d, filepath.FromSlash(windows))
		}
		return filepath.Join(d, filepath.FromSlash(linux))
	}
	s.Dir = d
	switch g.ID {
	case "zomboid":
		s.Path = exe("start-server.sh", "luncher-server.bat")
		s.Args = []string{"-cachedir=" + g.data(), "-servername", "luncher", "-adminusername", "admin",
			"-adminpassword", c.AdminPassword, "-port", port("game"), "-udpport", port("direct")}
	case "vrising":
		s.Path = filepath.Join(d, "VRisingServer.exe")
		s.Args = []string{"-persistentDataPath", gamePath(g.data()), "-serverName", c.Name, "-saveName", "luncher",
			"-gamePort", port("game"), "-queryPort", port("query"), "-maxUsers", itoa(c.MaxPlayers), "-logFile", gamePath(g.data("serveur.log"))}
		if c.Password != "" {
			s.Args = append(s.Args, "-password", c.Password)
		}
	case "soulmask":
		s.Path = exe("WS/Binaries/Linux/WSServer-Linux-Shipping", "WS/Binaries/Win64/WSServer-Win64-Shipping.exe")
		s.Args = []string{"WS", "Level01_Main", "-server", "-MultiHome=0.0.0.0", "-Port=" + port("game"), "-QueryPort=" + port("query"),
			"-EchoPort=" + port("echo"), "-SteamServerName=" + c.Name, "-PSW=" + c.Password, "-adminpsw=" + c.AdminPassword,
			"-MaxPlayers=" + itoa(c.MaxPlayers), "-log", "-UTF8Output", "-forcepassthrough"}
		if !win {
			s.Env = append(s.Env, "LD_LIBRARY_PATH="+d+":"+filepath.Join(d, "linux64"))
		}
	case "satisfactory":
		s.Path = exe("Engine/Binaries/Linux/FactoryServer-Linux-Shipping", "FactoryServer.exe")
		s.Args = []string{"-Port=" + port("game"), "-ReliablePort=" + port("reliable"), "-log", "-unattended"}
		if !win {
			s.Args = append([]string{"FactoryGame"}, s.Args...)
			s.Env = append(s.Env, "HOME="+g.data()) // les parties restent dans le dossier du jeu, donc sauvegardées
		}
	case "dst":
		s.Path = firstExisting(exe("bin64/dontstarve_dedicated_server_nullrenderer_x64", "bin64/dontstarve_dedicated_server_nullrenderer_x64.exe"),
			exe("bin/dontstarve_dedicated_server_nullrenderer", "bin/dontstarve_dedicated_server_nullrenderer.exe"))
		s.Dir = filepath.Dir(s.Path)
		s.Args = []string{"-console", "-persistent_storage_root", d, "-conf_dir", "donnees", "-cluster", "Cluster_1", "-shard", "Master"}
	case "arkse":
		s.Path = exe("ShooterGame/Binaries/Linux/ShooterGameServer", "ShooterGame/Binaries/Win64/ShooterGameServer.exe")
		s.Dir = filepath.Dir(s.Path)
		url := c.World + "?listen?SessionName=" + c.Name + "?Port=" + port("game") + "?QueryPort=" + port("query") +
			"?MaxPlayers=" + itoa(c.MaxPlayers) + "?RCONEnabled=True?RCONPort=" + port("rcon") + "?ServerAdminPassword=" + c.AdminPassword
		if c.Password != "" {
			url += "?ServerPassword=" + c.Password
		}
		s.Args = []string{url, "-server", "-log"}
	case "abiotic":
		s.Path = filepath.Join(d, "AbioticFactor", "Binaries", "Win64", "AbioticFactorServer-Win64-Shipping.exe")
		s.Args = []string{"-log", "-newconsole", "-useperfthreads", "-NoAsyncLoadingThread", "-MaxServerPlayers=" + itoa(c.MaxPlayers),
			"-PORT=" + port("game"), "-QueryPort=" + port("query"), "-SteamServerName=" + c.Name, "-WorldSaveName=" + c.World}
		if c.Password != "" {
			s.Args = append(s.Args, "-ServerPassword="+c.Password)
		}
	case "corekeeper":
		s.Path = exe("CoreKeeperServer", "CoreKeeperServer.exe")
		s.Args = []string{"-batchmode", "-logfile", "-", "-datapath", g.data(), "-world", "0", "-worldname", c.Name,
			"-maxplayers", itoa(c.MaxPlayers), "-port", port("game")}
	case "unturned":
		s.Path = exe("Unturned_Headless.x86_64", "Unturned.exe")
		s.Args = []string{"-nographics", "-batchmode", "+InternetServer/luncher"}
		if !win {
			s.Env = append(s.Env, "TERM=xterm", "LD_LIBRARY_PATH="+filepath.Join(d, "Unturned_Headless_Data", "Plugins", "x86_64"))
		}
	case "terraria":
		s.Path = exe("serveur/TerrariaServer.bin.x86_64", "serveur/TerrariaServer.exe")
		s.Dir = filepath.Dir(s.Path)
		s.Args = []string{"-config", filepath.Join(d, "serverconfig.txt")}
	case "vintage":
		major := dotnetMajor(filepath.Join(d, "serveur"))
		if major == "" {
			return errors.New("version de .NET introuvable : relancez la mise à jour du jeu")
		}
		s.Path = dotnetBinary(major)
		s.Dir = filepath.Join(d, "serveur")
		s.Args = []string{filepath.Join(s.Dir, "VintagestoryServer.dll"), "--dataPath", g.data(), "--port", port("game"), "--maxclients", itoa(c.MaxPlayers)}
		s.Env = append(s.Env, "DOTNET_ROOT="+filepath.Dir(s.Path), "DOTNET_CLI_TELEMETRY_OPTOUT=1")
	default:
		return g.launchAction(c, s)
	}
	return nil
}

// zomboidBat : le lanceur officiel de Windows finit par PAUSE et ne transmet pas
// forcément les réglages ; on en fait une copie corrigée.
func zomboidBat(s string) string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if strings.EqualFold(strings.TrimSpace(l), "pause") {
			continue
		}
		if strings.Contains(l, "zombie.network.GameServer") {
			l = strings.TrimRight(reBatArgs.ReplaceAllString(l, ""), " ") + " %*"
		}
		out = append(out, l)
	}
	return strings.Join(out, "\r\n")
}

var reBatArgs = regexp.MustCompile(`\s*%([1-9]|\*)`)

// keySet règle des lignes « clé=valeur » sans toucher au reste du fichier.
func keySet(s string, kv ...string) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
	if s == "" {
		lines = nil
	}
	for i := 0; i+1 < len(kv); i += 2 {
		line := kv[i] + "=" + kv[i+1]
		at := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, kv[i]+"=") })
		if at >= 0 {
			lines[at] = line
		} else {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// writeSurvivalFiles reporte les réglages dans les fichiers de ces jeux.
func writeSurvivalFiles(g *Game, c *GameConfig) error {
	d := g.dir()
	port := func(k string) string { return itoa(c.Ports[k]) }
	if g.Num <= survivalGames[len(survivalGames)-1].Num {
		if err := os.MkdirAll(g.data(), 0o750); err != nil {
			return err
		}
	}
	switch g.ID {
	case "zomboid":
		if b, err := os.ReadFile(filepath.Join(d, "StartServer64.bat")); err == nil && runtime.GOOS == "windows" {
			if err := writeFile(filepath.Join(d, "luncher-server.bat"), []byte(zomboidBat(string(b)))); err != nil {
				return err
			}
		}
		return editFile(g.data("Server", "luncher.ini"), "", func(s string) (string, error) {
			return keySet(s, "DefaultPort", port("game"), "UDPPort", port("direct"), "Password", c.Password,
				"MaxPlayers", itoa(c.MaxPlayers), "PublicName", c.Name), nil
		})
	case "dst":
		cluster := g.data("Cluster_1")
		return errors.Join(
			writeFile(filepath.Join(cluster, "cluster_token.txt"), []byte(c.Token+"\n")),
			iniFile(filepath.Join(cluster, "cluster.ini"), "", "NETWORK", "cluster_name", c.Name, "cluster_password", c.Password),
			iniFile(filepath.Join(cluster, "cluster.ini"), "", "GAMEPLAY", "max_players", itoa(c.MaxPlayers)),
			iniFile(filepath.Join(cluster, "Master", "server.ini"), "", "NETWORK", "server_port", port("game")),
			iniFile(filepath.Join(cluster, "Master", "server.ini"), "", "STEAM", "master_server_port", port("master"), "authentication_port", port("auth")))
	case "unturned":
		return editFile(filepath.Join(d, "Servers", "luncher", "Server", "Commands.dat"), "", func(s string) (string, error) {
			kv := []string{"Name", c.Name, "Port", port("game"), "MaxPlayers", itoa(c.MaxPlayers), "Map", c.World}
			if c.Password != "" {
				kv = append(kv, "Password", c.Password)
			}
			if c.Token != "" {
				kv = append(kv, "Login", c.Token)
			}
			return cfgSet(s, kv...), nil
		})
	case "terraria":
		worlds := g.data("mondes")
		if err := os.MkdirAll(worlds, 0o750); err != nil {
			return err
		}
		return editFile(filepath.Join(d, "serverconfig.txt"), "", func(s string) (string, error) {
			return keySet(s, "port", port("game"), "maxplayers", itoa(c.MaxPlayers), "password", c.Password, "motd", c.Name,
				"worldname", c.World, "worldpath", worlds, "world", filepath.Join(worlds, c.World+".wld"), "autocreate", "2", "upnp", "0"), nil
		})
	case "vintage":
		if !fileExists(g.data("serverconfig.json")) {
			if err := vintageGenConfig(g); err != nil {
				return err
			}
		}
		return editFile(g.data("serverconfig.json"), "", func(s string) (string, error) {
			return jsonSet(s, map[string]any{"ServerName": c.Name, "Password": c.Password, "Port": c.Ports["game"], "MaxClients": c.MaxPlayers, "Upnp": false})
		})
	}
	return writeActionFiles(g, c)
}

// survivalStop : commande d'arrêt tapée dans la console (le monde est sauvegardé).
var survivalStop = map[string]string{"zomboid": "quit", "dst": "c_shutdown(true)", "unturned": "shutdown", "terraria": "exit", "vintage": "/stop", "factorio": "/quit"}

var survivalSay = map[string]string{"zomboid": `servermsg "%s"`, "dst": `c_announce("%s")`, "unturned": "say %s", "terraria": "say %s", "vintage": "/announce %s", "factorio": "%s"}

// --- Terraria -----------------------------------------------------------------

const terrariaSite = "https://terraria.org/api/"

// terrariaRelease : nom de la dernière archive officielle et son numéro.
func terrariaRelease(ctx context.Context) (version, url string, err error) {
	var names []string
	if err := getJSON(ctx, terrariaSite+"get/dedicated-servers-names", &names); err != nil {
		return "", "", err
	}
	for _, n := range names {
		v := strings.TrimSuffix(strings.TrimPrefix(n, "terraria-server-"), ".zip")
		if v != n && reVer.MatchString(v) {
			return v, terrariaSite + "download/pc-dedicated-server/" + n, nil
		}
	}
	return "", "", errors.New("version de Terraria illisible")
}

func installTerraria(ctx context.Context, g *Game, log io.Writer) error {
	v, url, err := terrariaRelease(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(log, "Téléchargement de Terraria", v)
	tmp := filepath.Join(g.dir(), "terraria.zip")
	defer os.Remove(tmp)
	if err := download(ctx, url, tmp, nil, ""); err != nil {
		return err
	}
	system := v + "/Linux/"
	if runtime.GOOS == "windows" {
		system = v + "/Windows/"
	}
	bin := filepath.Join(g.dir(), "serveur")
	if err := unzip(tmp, bin, func(name string) (string, bool) { return strings.CutPrefix(name, system) }); err != nil {
		return err
	}
	for _, exe := range []string{"TerrariaServer", "TerrariaServer.bin.x86_64"} {
		_ = os.Chmod(filepath.Join(bin, exe), 0o755)
	}
	return writeJSON(versionPath(g), VersionInfo{Version: v})
}

// --- Vintage Story ------------------------------------------------------------

type vintageFile struct {
	Filename, MD5 string
	Urls          struct{ CDN string }
}

// vintageRelease : la version stable la plus récente pour ce système.
func vintageRelease(ctx context.Context) (string, vintageFile, error) {
	var all map[string]map[string]struct {
		vintageFile
		Latest int `json:"latest"`
	}
	if err := getJSON(ctx, "https://api.vintagestory.at/stable.json", &all); err != nil {
		return "", vintageFile{}, err
	}
	kind := "linuxserver"
	if runtime.GOOS == "windows" {
		kind = "windowsserver"
	}
	for v, files := range all {
		if f, ok := files[kind]; ok && f.Latest == 1 && reVer.MatchString(v) {
			return v, f.vintageFile, nil
		}
	}
	return "", vintageFile{}, errors.New("version de Vintage Story introuvable")
}

func installVintage(ctx context.Context, g *Game, log io.Writer) error {
	v, f, err := vintageRelease(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintln(log, "Téléchargement de Vintage Story", v)
	tmp := filepath.Join(g.dir(), path.Base(f.Filename))
	defer os.Remove(tmp)
	if err := download(ctx, f.Urls.CDN, tmp, md5.New(), f.MD5); err != nil {
		return err
	}
	bin := filepath.Join(g.dir(), "serveur")
	if err := os.RemoveAll(bin); err != nil {
		return err
	}
	if strings.HasSuffix(tmp, ".zip") {
		err = unzip(tmp, bin, nil)
	} else {
		err = untarGz(tmp, bin)
	}
	if err != nil {
		return err
	}
	major := dotnetMajor(bin)
	if major == "" {
		return errors.New("version de .NET demandée par Vintage Story illisible")
	}
	if err := ensureDotnet(ctx, major, log); err != nil {
		return err
	}
	return writeJSON(versionPath(g), VersionInfo{Version: v})
}

// vintageGenConfig fait créer au serveur son fichier de réglages (rôles compris),
// pour que le mot de passe soit en place dès le premier démarrage.
func vintageGenConfig(g *Game) error {
	bin := filepath.Join(g.dir(), "serveur")
	major := dotnetMajor(bin)
	if major == "" || !fileExists(dotnetBinary(major)) {
		return nil // serveur pas encore installé
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, dotnetBinary(major), filepath.Join(bin, "VintagestoryServer.dll"), "--dataPath", g.data(), "--genconfig")
	cmd.Dir = bin
	cmd.Env = append(os.Environ(), "DOTNET_ROOT="+filepath.Dir(cmd.Path), "DOTNET_CLI_TELEMETRY_OPTOUT=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("Vintage Story n'a pas créé ses réglages : %w : %s", err, tailText(string(out), 300))
	}
	return nil
}

// --- .NET (Vintage Story) -----------------------------------------------------

// dotnetMajor lit la version de .NET que le serveur demande.
func dotnetMajor(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "VintagestoryServer.runtimeconfig.json"))
	if err != nil {
		return ""
	}
	var c struct {
		RuntimeOptions struct {
			Framework  struct{ Version string }
			Frameworks []struct{ Version string }
		}
	}
	if json.Unmarshal(b, &c) != nil {
		return ""
	}
	v := c.RuntimeOptions.Framework.Version
	if v == "" && len(c.RuntimeOptions.Frameworks) > 0 {
		v = c.RuntimeOptions.Frameworks[0].Version
	}
	major, _, _ := strings.Cut(v, ".")
	if !reVer.MatchString(major) {
		return ""
	}
	return major
}

func dotnetBinary(major string) string {
	exe := "dotnet"
	if runtime.GOOS == "windows" {
		exe = "dotnet.exe"
	}
	return filepath.Join(baseDir, "dotnet", major, exe)
}

// ensureDotnet installe le moteur .NET officiel de Microsoft, vérifié par somme SHA-512.
func ensureDotnet(ctx context.Context, major string, log io.Writer) error {
	if fileExists(dotnetBinary(major)) {
		return nil
	}
	var meta struct {
		Latest   string `json:"latest-runtime"`
		Releases []struct {
			Runtime struct {
				Version string
				Files   []struct{ Name, RID, URL, Hash string }
			}
		}
	}
	if err := getJSON(ctx, "https://builds.dotnet.microsoft.com/dotnet/release-metadata/"+major+".0/releases.json", &meta); err != nil {
		return err
	}
	rid, ext := "linux-x64", ".tar.gz"
	if runtime.GOOS == "windows" {
		rid, ext = "win-x64", ".zip"
	}
	for _, r := range meta.Releases {
		if r.Runtime.Version != meta.Latest {
			continue
		}
		for _, f := range r.Runtime.Files {
			if f.RID != rid || !strings.HasPrefix(f.Name, "dotnet-runtime-") || !strings.HasSuffix(f.Name, ext) {
				continue
			}
			fmt.Fprintln(log, "Téléchargement de .NET", r.Runtime.Version)
			tmp := filepath.Join(baseDir, "dotnet", f.Name)
			defer os.Remove(tmp)
			if err := download(ctx, f.URL, tmp, sha512.New(), f.Hash); err != nil {
				return err
			}
			dir := filepath.Dir(dotnetBinary(major))
			if ext == ".zip" {
				return unzip(tmp, dir, nil)
			}
			return untarGz(tmp, dir)
		}
	}
	return fmt.Errorf("moteur .NET %s introuvable chez Microsoft", major)
}
