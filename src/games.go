package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Port décrit un port réseau d'un jeu.
type Port struct {
	Key     string // clé dans la configuration
	Default int
	Proto   string // "UDP" ou "TCP"
	Usage   string
	Admin   bool // port d'administration : jamais ouvert automatiquement
}

// Specs : configuration matérielle conseillée.
type Specs struct{ RAMMin, RAMRec, CPUMin, CPURec, DiskMin, DiskRec int } // Go / cœurs / Go

// Game est une entrée du catalogue.
type Game struct {
	Num        int
	ID         string
	Name       string
	SteamApp   string // vide si le jeu ne vient pas de Steam
	WindowsBin bool   // serveur Windows uniquement (Proton sous Linux)
	Ports      []Port
	Specs      Specs
	MaxPlayers int
	LimitSlots int
	World      string
	WorldLabel string
	Saves      []string // chemins à sauvegarder, relatifs au dossier du serveur
	AptPkgs    []string
	Notes      string
}

var games = []*Game{
	{Num: 1, ID: "ark", Name: "ARK: Survival Ascended", SteamApp: "2430930", WindowsBin: true,
		Ports: []Port{
			{"game", 7777, "UDP", "Connexion des joueurs", false},
			{"rcon", 27020, "TCP", "Administration RCON", true}},
		Specs: Specs{16, 32, 4, 6, 30, 60}, MaxPlayers: 20, LimitSlots: 100,
		World: "TheIsland_WP", WorldLabel: "Carte (TheIsland_WP, ScorchedEarth_WP, TheCenter_WP...)",
		Saves: []string{"ShooterGame/Saved/SavedArks", "ShooterGame/Saved/Config"},
		Notes: "Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton."},
	{Num: 2, ID: "minecraft", Name: "Minecraft (Java)",
		Ports: []Port{{"game", 25565, "TCP", "Connexion des joueurs", false}},
		Specs: Specs{4, 8, 2, 4, 5, 20}, MaxPlayers: 20, LimitSlots: 1000,
		World: "world", WorldLabel: "Nom du monde",
		Saves: []string{"@world", "server.properties", "whitelist.json", "ops.json", "banned-players.json", "banned-ips.json", "mods", "config"},
		Notes: "Vous devez accepter le contrat Mojang : https://aka.ms/MinecraftEULA"},
	{Num: 3, ID: "palworld", Name: "Palworld", SteamApp: "2394010",
		Ports: []Port{
			{"game", 8211, "UDP", "Connexion des joueurs", false},
			{"query", 27015, "UDP", "Requêtes Steam", false},
			{"rest", 8212, "TCP", "API REST d'administration", true}},
		Specs: Specs{16, 32, 4, 8, 15, 40}, MaxPlayers: 32, LimitSlots: 32,
		Saves: []string{"Pal/Saved/SaveGames", "Pal/Saved/Config"}},
	{Num: 4, ID: "rust", Name: "Rust", SteamApp: "258550",
		Ports: []Port{
			{"game", 28015, "UDP", "Connexion des joueurs", false},
			{"query", 28017, "UDP", "Liste des serveurs Steam", false},
			{"app", 28082, "TCP", "Application mobile Rust+", false},
			{"rcon", 28016, "TCP", "Administration WebRCON", true}},
		Specs: Specs{12, 16, 4, 6, 20, 40}, MaxPlayers: 50, LimitSlots: 500,
		World: "Procedural Map", WorldLabel: "Carte",
		Saves: []string{"server/luncher", "oxide"}, AptPkgs: []string{"lib32z1"}},
	{Num: 5, ID: "valheim", Name: "Valheim", SteamApp: "896660",
		Ports: []Port{
			{"game", 2456, "UDP", "Connexion des joueurs", false},
			{"query", 2457, "UDP", "Requêtes Steam", false},
			{"crossplay", 2458, "UDP", "Crossplay", false}},
		Specs: Specs{4, 8, 2, 4, 5, 15}, MaxPlayers: 10, LimitSlots: 10,
		World: "Monde", WorldLabel: "Nom du monde",
		Saves: []string{"sauvegardes", "BepInEx/config"}, AptPkgs: []string{"libatomic1", "libpulse0"},
		Notes: "Les ports 2457 et 2458 suivent toujours le port principal (+1 et +2)."},
	{Num: 6, ID: "enshrouded", Name: "Enshrouded", SteamApp: "2278520", WindowsBin: true,
		Ports: []Port{{"game", 15637, "UDP", "Connexion et requêtes Steam", false}},
		Specs: Specs{8, 16, 4, 6, 30, 40}, MaxPlayers: 16, LimitSlots: 16,
		Saves: []string{"savegame", "enshrouded_server.json"},
		Notes: "Pas de version Linux officielle : sous Linux, le serveur tourne avec Proton."},
	{Num: 7, ID: "hytale", Name: "Hytale",
		Ports: []Port{{"game", 5520, "UDP", "Connexion des joueurs (QUIC)", false}},
		Specs: Specs{4, 8, 2, 4, 10, 20}, MaxPlayers: 20, LimitSlots: 1000,
		Saves: []string{"Server/universe", "Server/config.json", "Server/permissions.json", "Server/whitelist.json", "Server/bans.json", "Server/mods"},
		Notes: "Compte Hytale possédant le jeu requis (lien affiché à l'installation)."},
	{Num: 8, ID: "fs25", Name: "Farming Simulator 25", WindowsBin: true,
		Ports: []Port{
			{"game", 10823, "UDP", "Connexion des joueurs", false},
			{"gametcp", 10823, "TCP", "Connexion des joueurs", false},
			{"web", 7999, "TCP", "Panneau web d'administration", true}},
		Specs: Specs{4, 12, 3, 4, 60, 120}, MaxPlayers: 16, LimitSlots: 16,
		World: "MapUS", WorldLabel: "Carte (MapUS, MapEU, MapAS)",
		Saves: []string{"@profil"}, AptPkgs: []string{"xvfb", "xauth", "x11vnc", "p7zip-full"},
		Notes: "Jeu payant : version PC GIANTS avec clé (Steam non garanti)."},
}

func findGame(s string) *Game {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, g := range games {
		if s == g.ID || s == fmt.Sprint(g.Num) {
			return g
		}
	}
	return nil
}

func (g *Game) dir() string         { return filepath.Join(baseDir, "servers", g.ID) }
func (g *Game) serviceName() string { return "luncher-" + g.ID }
func (g *Game) usesJava() bool      { return g.ID == "minecraft" || g.ID == "hytale" }

// startSpec : tout ce qu'il faut pour lancer le processus du jeu.
type startSpec struct {
	Path string
	Args []string
	Dir  string
	Env  []string
}

func itoa(n int) string { return fmt.Sprint(n) }

// launch prépare la commande de démarrage du jeu.
func (g *Game) launch(c *GameConfig) (startSpec, error) {
	d := g.dir()
	win := runtime.GOOS == "windows"
	port := func(k string) string { return itoa(c.Ports[k]) }
	var s startSpec
	switch g.ID {
	case "ark":
		s.Dir = filepath.Join(d, "ShooterGame", "Binaries", "Win64")
		s.Path = filepath.Join(s.Dir, "ArkAscendedServer.exe")
		s.Args = []string{
			fmt.Sprintf("%s?listen?Port=%s?RCONEnabled=True?RCONPort=%s", c.World, port("game"), port("rcon")),
			"-port=" + port("game"), "-WinLiveMaxPlayers=" + itoa(c.MaxPlayers)}
		s.Args = append(s.Args, modsArg(c)...)
	case "minecraft", "hytale":
		v := readVersion(g)
		java, err := javaBinary(v.Java)
		if err != nil {
			return s, err
		}
		s.Path = java
		xms := min(1024, c.RAMMB)
		s.Args = []string{fmt.Sprintf("-Xms%dM", xms), fmt.Sprintf("-Xmx%dM", c.RAMMB)}
		if g.ID == "minecraft" {
			s.Dir = d
			jar := "server.jar"
			if isFabric(v.Version) {
				jar = "fabric.jar" // avec le serveur officiel déjà téléchargé et vérifié
				s.Args = append(s.Args, "-Dfabric.installer.server.gameJar=server.jar")
			}
			s.Args = append(s.Args, "-jar", jar, "nogui")
		} else {
			s.Dir = filepath.Join(d, "Server")
			s.Args = append(s.Args, "-Dterminal.jline=false", "-Dterminal.ansi=false") // console pilotée par le superviseur
			s.Args = append(s.Args, "-jar", "HytaleServer.jar", "--assets", filepath.Join("..", "Assets.zip"), "--bind", "0.0.0.0:"+port("game"))
		}
	case "palworld":
		s.Dir = d
		s.Path = filepath.Join(d, "Pal", "Binaries", "Linux", "PalServer-Linux-Shipping")
		if win {
			w := filepath.Join(d, "Pal", "Binaries", "Win64")
			s.Path = firstExisting(filepath.Join(w, "PalServer-Win64-Shipping-Cmd.exe"),
				filepath.Join(w, "PalServer-Win64-Shipping.exe"), filepath.Join(d, "PalServer.exe"))
		}
		s.Args = []string{"Pal", "-port=" + port("game"), "-queryport=" + port("query"), "-players=" + itoa(c.MaxPlayers),
			"-useperfthreads", "-NoAsyncLoadingThread", "-UseMultithreadForDS"}
		if c.Public {
			s.Args = append(s.Args, "-publiclobby")
		}
	case "rust":
		s.Dir = d
		s.Path = filepath.Join(d, "RustDedicated")
		if win {
			s.Path += ".exe"
		}
		rconIP := "127.0.0.1" // l'administration reste locale sauf demande explicite
		if c.RemoteAdmin {
			rconIP = "0.0.0.0"
		}
		s.Args = []string{"-batchmode", "-nographics",
			"+server.ip", "0.0.0.0", "+server.port", port("game"), "+server.queryport", port("query"),
			"+app.port", port("app"), "+server.hostname", c.Name, "+server.identity", "luncher",
			"+server.level", c.World, "+server.seed", itoa(c.Seed), "+server.worldsize", itoa(c.WorldSize),
			"+server.maxplayers", itoa(c.MaxPlayers), "+server.saveinterval", "300",
			"+rcon.web", "1", "+rcon.ip", rconIP, "+rcon.port", port("rcon"), "+rcon.password", c.AdminPassword}
		if !win {
			s.Env = append(s.Env, "LD_LIBRARY_PATH="+d+":"+filepath.Join(d, "RustDedicated_Data", "Plugins", "x86_64"))
		}
	case "valheim":
		s.Dir = d
		s.Path = filepath.Join(d, "valheim_server.x86_64")
		if win {
			s.Path = filepath.Join(d, "valheim_server.exe")
		}
		pub := "0"
		if c.Public {
			pub = "1"
		}
		s.Args = []string{"-nographics", "-batchmode", "-name", c.Name, "-port", port("game"), "-world", c.World,
			"-password", c.Password, "-public", pub, "-savedir", filepath.Join(d, "sauvegardes")}
		if c.Crossplay {
			s.Args = append(s.Args, "-crossplay")
		}
		s.Env = append(s.Env, "SteamAppId=892970")
		if !win {
			libs := filepath.Join(d, "linux64")
			if c.BepInEx && fileExists(bepinexLib(g)) { // comme start_server_bepinex.sh
				libs = filepath.Join(d, "doorstop_libs") + ":" + libs
				s.Env = append(s.Env, "DOORSTOP_ENABLED=1", "LD_PRELOAD=libdoorstop_x64.so",
					"DOORSTOP_TARGET_ASSEMBLY="+filepath.Join(d, "BepInEx", "core", "BepInEx.Preloader.dll"))
			}
			s.Env = append(s.Env, "LD_LIBRARY_PATH="+libs)
		}
	case "enshrouded":
		s.Dir = d
		s.Path = filepath.Join(d, "enshrouded_server.exe")
	}
	if g.ID == "fs25" {
		s.Dir, s.Path = d, filepath.Join(d, fsServer)
		if !fsLicensed() {
			return s, errors.New("clé du jeu non activée : lancez « luncher maj fs25 »")
		}
	}
	s.Args = append(s.Args, strings.Fields(c.ExtraArgs)...)
	if _, err := os.Stat(s.Path); err != nil {
		return s, fmt.Errorf("exécutable du jeu introuvable : %s", s.Path)
	}
	if g.WindowsBin && !win {
		s, err := wrapProton(g, s)
		if err == nil && g.ID == "fs25" { // ce serveur a besoin d'un écran, même virtuel
			s.Args = append([]string{"-a", "-s", "-screen 0 1280x800x24", s.Path}, s.Args...)
			s.Path = "/usr/bin/xvfb-run"
		}
		return s, err
	}
	if !win && !g.usesJava() {
		_ = os.Chmod(s.Path, 0o755)
	}
	return s, nil
}

func firstExisting(paths ...string) string {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return paths[len(paths)-1]
}
