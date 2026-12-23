package main

// Jeux 29 à 35 : Garry's Mod, Counter-Strike 2, Left 4 Dead 2, Factorio,
// Arma Reforger, DayZ et SCUM.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var actionGames = []*Game{
	{Num: 29, ID: "gmod", Name: "Garry's Mod", SteamApp: "4020", OwnConsole: true, NoImport: true,
		Ports: []Port{{"game", 27215, "UDP", "Connexion des joueurs", false}},
		Specs: Specs{4, 8, 2, 4, 10, 30}, MaxPlayers: 16, LimitSlots: 128,
		World: "gm_construct", WorldLabel: "Carte (gm_construct, gm_flatgrass)",
		Saves: []string{"garrysmod/cfg", "garrysmod/data", "garrysmod/addons"}, AptPkgs: []string{"lib32z1"},
		Token: "Jeton Steam (jeu 4000), pour apparaître dans la liste publique"},
	{Num: 30, ID: "cs2", Name: "Counter-Strike 2", SteamApp: "730", OwnConsole: true, NoImport: true,
		Ports: []Port{{"game", 27115, "UDP", "Connexion des joueurs", false}},
		Specs: Specs{4, 8, 4, 4, 60, 80}, MaxPlayers: 10, LimitSlots: 64,
		World: "de_dust2", WorldLabel: "Carte (de_dust2, de_mirage, de_inferno...)",
		Saves: []string{"game/csgo/cfg"},
		Token: "Jeton Steam (jeu 730), nécessaire pour les joueurs d'Internet"},
	{Num: 31, ID: "l4d2", Name: "Left 4 Dead 2", SteamApp: "222860", OwnConsole: true, NoImport: true,
		Ports: []Port{{"game", 27315, "UDP", "Connexion des joueurs", false}},
		Specs: Specs{2, 4, 2, 2, 15, 20}, MaxPlayers: 8, LimitSlots: 32,
		World: "c1m1_hotel", WorldLabel: "Carte de départ (c1m1_hotel, c5m1_waterfront...)",
		Saves: []string{"left4dead2/cfg", "left4dead2/addons"}, AptPkgs: []string{"lib32z1"}},
	{Num: 32, ID: "factorio", Name: "Factorio", NoImport: true,
		Ports: []Port{{"game", 34197, "UDP", "Connexion des joueurs", false}},
		Specs: Specs{2, 4, 2, 4, 2, 5}, MaxPlayers: 16, LimitSlots: 200,
		Saves: []string{"donnees", "factorio/mods"}, AptPkgs: []string{"xz-utils"},
		Notes: "Serveur Linux seulement. Chaque joueur doit posséder le jeu."},
	{Num: 33, ID: "reforger", Name: "Arma Reforger", SteamApp: "1874900", OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 2001, "UDP", "Connexion des joueurs", false},
			{"query", 17787, "UDP", "Liste des serveurs", false},
			{"rcon", 19999, "UDP", "Administration RCON", true}},
		Specs: Specs{8, 16, 4, 8, 20, 40}, MaxPlayers: 32, LimitSlots: 128,
		Saves: []string{"donnees"}},
	{Num: 34, ID: "dayz", Name: "DayZ", SteamApp: "223350", SteamLogin: true, OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 2302, "UDP", "Connexion des joueurs", false},
			{"reserve", 2303, "UDP", "Jeu (suite)", false},
			{"reserve2", 2304, "UDP", "Jeu (suite)", false},
			{"reserve3", 2305, "UDP", "Jeu (suite)", false},
			{"query", 27416, "UDP", "Liste des serveurs Steam", false}},
		Follow: map[string]int{"reserve": 1, "reserve2": 2, "reserve3": 3},
		Specs:  Specs{8, 16, 4, 6, 20, 40}, MaxPlayers: 60, LimitSlots: 127,
		Saves: []string{"serverDZ.cfg", "mpmissions", "profils"}, AptPkgs: []string{"libcap2"},
		Notes: "Compte Steam qui possède DayZ obligatoire pour le télécharger."},
	{Num: 35, ID: "scum", Name: "SCUM", SteamApp: "3792580", WindowsBin: true, OwnConsole: true, NoImport: true,
		Ports: []Port{
			{"game", 7042, "UDP", "Jeu", false},
			{"raw", 7043, "UDP", "Jeu (suite)", false},
			{"query", 7044, "UDP", "Connexion des joueurs", false}},
		Follow: map[string]int{"raw": 1, "query": 2},
		Specs:  Specs{12, 24, 4, 8, 30, 60}, MaxPlayers: 32, LimitSlots: 100,
		Saves: []string{"SCUM/Saved/SaveFiles", "SCUM/Saved/Config"},
		Notes: "Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton."},
}

func (g *Game) launchAction(c *GameConfig, s *startSpec) error {
	d, win := g.dir(), runtime.GOOS == "windows"
	port := func(k string) string { return itoa(c.Ports[k]) }
	exe := func(linux, windows string) string {
		if win {
			return filepath.Join(d, filepath.FromSlash(windows))
		}
		return filepath.Join(d, filepath.FromSlash(linux))
	}
	switch g.ID {
	case "gmod", "l4d2":
		folder := map[string]string{"gmod": "garrysmod", "l4d2": "left4dead2"}[g.ID]
		s.Path = exe("srcds_run", "srcds.exe")
		s.Args = []string{"-console", "-game", folder, "-port", port("game"), "-maxplayers", itoa(c.MaxPlayers),
			"+map", c.World, "+exec", "server.cfg"}
		if !win {
			s.Args = append(s.Args, "-norestart") // la relance est faite par Luncher
		}
		if g.ID == "gmod" {
			s.Args = append(s.Args, "+gamemode", "sandbox")
			if c.Token != "" {
				s.Args = append(s.Args, "+sv_setsteamaccount", c.Token)
			}
		}
	case "cs2":
		s.Path = exe("game/bin/linuxsteamrt64/cs2", "game/bin/win64/cs2.exe")
		s.Dir = filepath.Dir(s.Path)
		s.Args = []string{"-dedicated", "-port", port("game"), "-maxplayers", itoa(c.MaxPlayers),
			"+game_type", "0", "+game_mode", "0", "+map", c.World, "+exec", "server.cfg"}
		if c.Token != "" {
			s.Args = append(s.Args, "+sv_setsteamaccount", c.Token)
		}
		if !win {
			s.Env = append(s.Env, "LD_LIBRARY_PATH="+s.Dir)
		}
	case "factorio":
		if win {
			return errors.New("Factorio : le serveur gratuit n'existe que pour Linux")
		}
		s.Path = filepath.Join(d, "factorio", "bin", "x64", "factorio")
		s.Args = []string{"--start-server", g.data("partie.zip"), "--server-settings", g.data("server-settings.json"), "--port", port("game")}
	case "reforger":
		s.Path = exe("ArmaReforgerServer", "ArmaReforgerServer.exe")
		s.Args = []string{"-config", g.data("config.json"), "-profile", g.data("profil"), "-maxFPS", "60", "-logStats", "60000"}
	case "dayz":
		s.Path = exe("DayZServer", "DayZServer_x64.exe")
		s.Args = []string{"-config=serverDZ.cfg", "-port=" + port("game"), "-profiles=profils", "-dologs", "-adminlog", "-freezecheck"}
	case "scum":
		s.Path = filepath.Join(d, "SCUM", "Binaries", "Win64", "SCUMServer.exe")
		s.Args = []string{"-log", "-port=" + port("game"), "-MaxPlayers=" + itoa(c.MaxPlayers)}
	}
	return nil
}

var reDzKey = map[string]*regexp.Regexp{}

// dzSet règle des lignes « clé = valeur; » de serverDZ.cfg.
func dzSet(s string, kv ...string) string {
	for i := 0; i+1 < len(kv); i += 2 {
		re := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(kv[i]) + `[ \t]*=[^;]*;`)
		line := kv[i] + " = " + kv[i+1] + ";"
		if re.MatchString(s) {
			s = re.ReplaceAllLiteralString(s, line)
		} else {
			s = line + "\n" + s
		}
	}
	return s
}

// reforgerConfig crée ou met à jour config.json sans perdre les autres réglages.
func reforgerConfig(text string, c *GameConfig) (string, error) {
	m := map[string]any{}
	if strings.TrimSpace(text) != "" {
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			return "", err
		}
	}
	section := func(parent map[string]any, k string) map[string]any {
		v, ok := parent[k].(map[string]any)
		if !ok {
			v = map[string]any{}
			parent[k] = v
		}
		return v
	}
	def := func(p map[string]any, k string, v any) {
		if _, ok := p[k]; !ok {
			p[k] = v
		}
	}
	def(m, "bindAddress", "0.0.0.0")
	def(m, "publicAddress", "")
	m["bindPort"], m["publicPort"] = c.Ports["game"], c.Ports["game"]
	a2s := section(m, "a2s")
	def(a2s, "address", "0.0.0.0")
	a2s["port"] = c.Ports["query"]
	rcon := section(m, "rcon")
	def(rcon, "address", "0.0.0.0")
	def(rcon, "permission", "monitor")
	rcon["port"], rcon["password"] = c.Ports["rcon"], c.AdminPassword
	game := section(m, "game")
	def(game, "scenarioId", "{ECC61978EDCC2B5A}Missions/23_Campaign.conf")
	def(game, "visible", true)
	def(game, "mods", []any{})
	game["name"], game["password"], game["passwordAdmin"], game["maxPlayers"] = c.Name, c.Password, c.AdminPassword, c.MaxPlayers
	b, err := json.MarshalIndent(m, "", "  ")
	return string(b) + "\n", err
}

func writeActionFiles(g *Game, c *GameConfig) error {
	d := g.dir()
	quote := func(s string) string { return `"` + s + `"` }
	source := func(path string, kv ...string) error {
		return editFile(path, "", func(s string) (string, error) { return cfgSet(s, kv...), nil })
	}
	switch g.ID {
	case "gmod", "l4d2":
		folder := map[string]string{"gmod": "garrysmod", "l4d2": "left4dead2"}[g.ID]
		return source(filepath.Join(d, folder, "cfg", "server.cfg"), "hostname", quote(c.Name), "sv_password", quote(c.Password), "sv_lan", "0")
	case "cs2":
		return source(filepath.Join(d, "game", "csgo", "cfg", "server.cfg"), "hostname", quote(c.Name), "sv_password", quote(c.Password), "sv_lan", "0")
	case "factorio":
		if err := os.MkdirAll(g.data(), 0o750); err != nil {
			return err
		}
		example := filepath.Join(d, "factorio", "data", "server-settings.example.json")
		err := editFile(g.data("server-settings.json"), example, func(s string) (string, error) {
			return jsonSet(s, map[string]any{"name": c.Name, "game_password": c.Password, "max_players": c.MaxPlayers,
				"visibility": map[string]bool{"public": false, "lan": true}})
		})
		if err != nil {
			return err
		}
		return factorioCreate(g)
	case "reforger":
		return editFile(g.data("config.json"), "", func(s string) (string, error) { return reforgerConfig(s, c) })
	case "dayz":
		return editFile(filepath.Join(d, "serverDZ.cfg"), "", func(s string) (string, error) {
			return dzSet(s, "hostname", quote(c.Name), "password", quote(c.Password), "passwordAdmin", quote(c.AdminPassword),
				"maxPlayers", itoa(c.MaxPlayers), "steamQueryPort", itoa(c.Ports["query"])), nil
		})
	case "scum":
		return iniFile(filepath.Join(d, "SCUM", "Saved", "Config", "WindowsServer", "ServerSettings.ini"), "", "General",
			"scum.ServerName", c.Name, "scum.ServerPassword", c.Password, "scum.MaxPlayers", itoa(c.MaxPlayers))
	}
	return nil
}

// --- Factorio -----------------------------------------------------------------

const factorioSite = "https://factorio.com/"

func factorioRelease(ctx context.Context) (string, error) {
	var r struct {
		Stable struct{ Headless string }
	}
	if err := getJSON(ctx, factorioSite+"api/latest-releases", &r); err != nil {
		return "", err
	}
	if !reVer.MatchString(r.Stable.Headless) {
		return "", errors.New("version de Factorio illisible")
	}
	return r.Stable.Headless, nil
}

// factorioSum lit la somme SHA-256 officielle de l'archive.
func factorioSum(ctx context.Context, file string) (string, error) {
	tmp := filepath.Join(baseDir, "tmp", "factorio.sha256")
	if err := download(ctx, factorioSite+"download/sha256sums/", tmp, nil, ""); err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	b, err := os.ReadFile(tmp)
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[1] == file {
			return f[0], nil
		}
	}
	return "", errors.Join(err, errors.New("somme de contrôle de Factorio introuvable"))
}

func installFactorio(ctx context.Context, g *Game, log io.Writer) error {
	if runtime.GOOS == "windows" {
		return errors.New("Factorio : le serveur gratuit n'existe que pour Linux (Debian ou Ubuntu)")
	}
	v, err := factorioRelease(ctx)
	if err != nil {
		return err
	}
	sum, err := factorioSum(ctx, "factorio-headless_linux_"+v+".tar.xz")
	if err != nil {
		return err
	}
	fmt.Fprintln(log, "Téléchargement de Factorio", v)
	tmp := filepath.Join(g.dir(), "factorio.tar.xz")
	defer os.Remove(tmp)
	if err := download(ctx, factorioSite+"get-download/"+v+"/headless/linux64", tmp, sha256.New(), sum); err != nil {
		return err
	}
	// Seuls les fichiers du jeu sont remplacés : parties et mods restent.
	if err := os.RemoveAll(filepath.Join(g.dir(), "factorio", "data")); err != nil {
		return err
	}
	if out, err := exec.CommandContext(ctx, "tar", "-xJf", tmp, "-C", g.dir()).CombinedOutput(); err != nil {
		return fmt.Errorf("extraction de Factorio : %w %s", err, tailText(string(out), 300))
	}
	return writeJSON(versionPath(g), VersionInfo{Version: v})
}

// factorioCreate crée la carte au premier démarrage.
func factorioCreate(g *Game) error {
	bin := filepath.Join(g.dir(), "factorio", "bin", "x64", "factorio")
	if fileExists(g.data("partie.zip")) || !fileExists(bin) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, bin, "--create", g.data("partie.zip")).CombinedOutput(); err != nil {
		return fmt.Errorf("Factorio n'a pas créé la carte : %w : %s", err, tailText(string(out), 300))
	}
	return nil
}
