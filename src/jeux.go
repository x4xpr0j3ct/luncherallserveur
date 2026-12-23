package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Conan Exiles, Sons of the Forest, The Forest, Icarus, 7 Days to Die, FiveM,
// Euro Truck Simulator 2, Nightingale et Windrose.

func (g *Game) hasPassword() bool {
	return !slices.Contains([]string{"minecraft", "rust", "fivem", "satisfactory", "corekeeper"}, g.ID)
}
func (g *Game) hasAdmin() bool {
	return !slices.Contains([]string{"minecraft", "hytale", "sonsforest", "7days", "fivem", "ets2", "windrose",
		"vrising", "satisfactory", "dst", "abiotic", "corekeeper", "unturned", "terraria", "vintage",
		"gmod", "cs2", "l4d2", "factorio", "scum"}, g.ID)
}
func (g *Game) hasConsole() bool {
	return slices.Contains([]string{"ark", "minecraft", "palworld", "rust", "hytale", "conan", "7days", "fivem",
		"arkse", "zomboid", "dst", "unturned", "terraria", "vintage", "factorio"}, g.ID)
}

func (g *Game) data(parts ...string) string {
	return filepath.Join(append([]string{g.dir(), "donnees"}, parts...)...)
}

// gamePath : chemin compris par un serveur Windows, même sous Proton.
func gamePath(p string) string { return strings.ReplaceAll(winPath(p), `\`, "/") }

func ets2Home() string { return findGame("ets2").data("Euro Truck Simulator 2") }

// launchMore prépare la commande de ces jeux ; wrapProton est appliqué ensuite.
func (g *Game) launchMore(c *GameConfig, s *startSpec) {
	d, win := g.dir(), runtime.GOOS == "windows"
	port := func(k string) string { return itoa(c.Ports[k]) }
	s.Dir = d
	switch g.ID {
	case "conan":
		s.Path = filepath.Join(d, "ConanSandbox", "Binaries", "Linux", "ConanSandboxServer-Linux-Shipping")
		if win {
			b := filepath.Join(d, "ConanSandbox", "Binaries", "Win64")
			s.Path = firstExisting(filepath.Join(b, "ConanSandboxServer-Win64-Shipping.exe"), filepath.Join(b, "ConanSandboxServer.exe"))
		}
		s.Args = []string{"ConanSandbox", "-Port=" + port("game"), "-QueryPort=" + port("query"), "-MaxPlayers=" + itoa(c.MaxPlayers), "-log"}
	case "sonsforest":
		s.Path = filepath.Join(d, "SonsOfTheForestDS.exe")
		s.Args = []string{"-userdatapath", gamePath(g.data())}
		if !win && fileExists(filepath.Join(d, "version.dll")) { // RedLoader, chargeur de mods
			s.Env = append(s.Env, "WINEDLLOVERRIDES=version=n,b")
		}
	case "forest":
		s.Path = filepath.Join(d, "TheForestDedicatedServer.exe")
		s.Args = []string{"-batchmode", "-nographics", "-dedicated", "-nosteamclient",
			"-savefolderpath", gamePath(filepath.Join(d, "sauvegardes")) + "/", "-configfilepath", gamePath(forestConfig(g))}
	case "icarus":
		s.Path = filepath.Join(d, "Icarus", "Binaries", "Win64", "IcarusServer-Win64-Shipping.exe")
		s.Args = []string{"-Log", "-SteamServerName=" + strings.ReplaceAll(c.Name, " ", "_"), // un espace couperait le nom
			"-PORT=" + port("game"), "-QueryPort=" + port("query"), "-UserDir=" + gamePath(g.data())}
		if !win {
			s.Env = append(s.Env, "LC_ALL=C.UTF-8")
		}
	case "7days":
		s.Path = filepath.Join(d, "7DaysToDieServer.x86_64")
		if win {
			s.Path = filepath.Join(d, "7DaysToDieServer.exe")
		} else {
			s.Env = append(s.Env, "LD_LIBRARY_PATH="+d)
		}
		s.Env = append(s.Env, "SteamAppId=251570", "SteamGameId=251570")
		s.Args = []string{"-logfile", "-", "-quit", "-batchmode", "-nographics", "-configfile=" + sevenConfig, "-dedicated"}
	case "fivem":
		s.Dir = g.data()
		bin := filepath.Join(d, "serveur")
		s.Path = filepath.Join(bin, "FXServer.exe")
		if !win { // comme run.sh, livré avec le serveur
			root := filepath.Join(bin, "alpine")
			cfx := filepath.Join(root, "opt", "cfx-server")
			s.Path = filepath.Join(cfx, "ld-musl-x86_64.so.1")
			s.Args = []string{"--library-path", root + "/usr/lib/v8/:" + root + "/lib/:" + root + "/usr/lib/", "--",
				filepath.Join(cfx, "FXServer"), "+set", "citizen_dir", cfx + "/citizen/"}
		}
		s.Args = append(s.Args, "+exec", "server.cfg")
	case "ets2":
		if win {
			s.Path = filepath.Join(d, "bin", "win_x64", "eurotrucks2_server.exe")
			s.Args = []string{"-homedir", g.data()}
		} else {
			s.Path = filepath.Join(d, "bin", "linux_x64", "eurotrucks2_server")
			s.Env = append(s.Env, "XDG_DATA_HOME="+g.data(), "LD_LIBRARY_PATH="+filepath.Join(d, "linux64"))
		}
		s.Args = append(s.Args, "-nosingle")
	case "nightingale":
		s.Path = filepath.Join(d, "NWX", "Binaries", "Linux", "NWXServer-Linux-Shipping")
		if win {
			s.Path = firstExisting(filepath.Join(d, "NWX", "Binaries", "Win64", "NWXServer-Win64-Shipping.exe"), filepath.Join(d, "NWXServer.exe"))
		}
		s.Args = []string{"-port=" + port("game"), "-ini:Game:[/Script/Engine.GameSession]:MaxPlayers=" + itoa(c.MaxPlayers), "-log"}
	case "windrose":
		s.Path = filepath.Join(d, "R5", "Binaries", "Win64", "WindroseServer-Win64-Shipping.exe")
		s.Args = []string{"-log"}
		if !win {
			s.Env = append(s.Env, "PROTON_DISABLE_XALIA=1")
		}
	}
}

// writeMoreFiles reporte les réglages dans les fichiers de ces jeux.
func writeMoreFiles(g *Game, c *GameConfig) error {
	d := g.dir()
	port := func(k string) string { return itoa(c.Ports[k]) }
	switch g.ID {
	case "conan":
		sys := "LinuxServer"
		if runtime.GOOS == "windows" {
			sys = "WindowsServer"
		}
		dir := filepath.Join(d, "ConanSandbox", "Saved", "Config", sys)
		mods, err := conanMods(g)
		if err != nil {
			return err
		}
		if mods {
			if err := iniFile(filepath.Join(dir, "ServerSettings.ini"), "", "ServerSettings", "ServerModList", "modlist.txt"); err != nil {
				return err
			}
		}
		return errors.Join(
			iniFile(filepath.Join(dir, "Engine.ini"), "", "OnlineSubsystem", "ServerName", c.Name, "ServerPassword", c.Password),
			iniFile(filepath.Join(dir, "ServerSettings.ini"), "", "ServerSettings", "AdminPassword", c.AdminPassword),
			iniFile(filepath.Join(dir, "Game.ini"), "", "/Script/Engine.GameSession", "MaxPlayers", itoa(c.MaxPlayers)),
			iniFile(filepath.Join(dir, "Game.ini"), "", "RconPlugin", "RconEnabled", "1", "RconPassword", c.AdminPassword, "RconPort", port("rcon")))
	case "sonsforest":
		if p := g.data("ownerswhitelist.txt"); !fileExists(p) { // sans lui, le premier démarrage échoue
			if err := writeFile(p, []byte("# Un SteamID d'administrateur par ligne\n")); err != nil {
				return err
			}
		}
		return editFile(g.data("dedicatedserver.cfg"), "", func(s string) (string, error) {
			kv := map[string]any{"ServerName": c.Name, "Password": c.Password, "MaxPlayers": c.MaxPlayers,
				"GamePort": c.Ports["game"], "QueryPort": c.Ports["query"], "BlobSyncPort": c.Ports["blob"]}
			if strings.TrimSpace(s) == "" {
				for k, v := range map[string]any{"IpAddress": "0.0.0.0", "LanOnly": false, "SaveSlot": 1, "SaveMode": "Continue",
					"GameMode": "Normal", "SaveInterval": 600, "IdleDayCycleSpeed": 0.0, "IdleTargetFramerate": 5, "ActiveTargetFramerate": 60,
					"LogFilesEnabled": false, "TimestampLogFilenames": true, "TimestampLogEntries": true,
					// le test refuse de démarrer chez les hébergeurs dont le serveur ne peut pas joindre sa propre IP publique
					"SkipNetworkAccessibilityTest": true,
					"GameSettings":                 map[string]any{}, "CustomGameModeSettings": map[string]any{}} {
					kv[k] = v
				}
			}
			return jsonSet(s, kv)
		})
	case "forest":
		if err := os.MkdirAll(filepath.Join(d, "sauvegardes"), 0o750); err != nil {
			return err
		}
		start := "New" // recommence un monde : seulement quand il n'y a aucune sauvegarde
		if hasFiles(filepath.Join(d, "sauvegardes")) {
			start = "Continue"
		}
		return editFile(forestConfig(g), "", func(s string) (string, error) {
			if strings.TrimSpace(s) == "" {
				s = forestDefaults
			}
			return cfgSet(s, "serverIP", "0.0.0.0", "serverSteamPort", port("steam"), "serverGamePort", port("game"),
				"serverQueryPort", port("query"), "serverName", c.Name, "serverPlayers", itoa(c.MaxPlayers), "serverPassword", c.Password,
				"serverPasswordAdmin", c.AdminPassword, "serverSteamAccount", c.Token, "initType", start), nil
		})
	case "icarus":
		return iniFile(g.data("Saved", "Config", "WindowsServer", "ServerSettings.ini"), "", "/Script/Icarus.DedicatedServerSettings",
			"JoinPassword", c.Password, "MaxPlayers", itoa(c.MaxPlayers), "AdminPassword", c.AdminPassword)
	case "7days":
		src := filepath.Join(d, "serverconfig.xml")
		if !fileExists(src) && !fileExists(filepath.Join(d, sevenConfig)) {
			return errors.New("serverconfig.xml absent : relancez la mise à jour du jeu")
		}
		return editFile(filepath.Join(d, sevenConfig), src, func(s string) (string, error) {
			for _, kv := range [][2]string{{"ServerName", c.Name}, {"ServerPassword", c.Password}, {"ServerPort", port("game")},
				{"ServerMaxPlayerCount", itoa(c.MaxPlayers)}, {"GameWorld", c.World}, {"WorldGenSeed", itoa(c.Seed)},
				{"TelnetEnabled", "true"}, {"TelnetPort", port("telnet")}, {"TelnetPassword", ""}} { // sans mot de passe : local seulement
				s, _ = propXML(s, kv[0], kv[1])
			}
			if c.SaveName != "" { // partie importée
				s, _ = propXML(s, "GameName", c.SaveName)
			}
			data, found := propXML(s, "UserDataFolder", g.data())
			if !found {
				line := `<property name="UserDataFolder" value="` + html.EscapeString(g.data()) + `"/>`
				if data = strings.Replace(s, "<ServerSettings>", "<ServerSettings>\n\t"+line, 1); data == s {
					return "", errors.New("contenu inattendu")
				}
			}
			return data, nil
		})
	case "fivem":
		return editFile(g.data("server.cfg"), "", func(s string) (string, error) {
			if strings.TrimSpace(s) == "" {
				s = fivemDefaults
			}
			q := func(v string) string { return `"` + v + `"` }
			return cfgSet(s, "endpoint_add_tcp", q("0.0.0.0:"+port("game")), "endpoint_add_udp", q("0.0.0.0:"+port("game")),
				"sv_hostname", q(c.Name), "sv_maxclients", itoa(c.MaxPlayers), "sv_licenseKey", q(c.Token)), nil
		})
	case "ets2":
		if err := ets2Packages(); err != nil {
			return err
		}
		return editFile(filepath.Join(ets2Home(), "server_config.sii"), "", func(s string) (string, error) {
			if strings.TrimSpace(s) == "" {
				s = ets2Defaults
			}
			return siiSet(s, "lobby_name", `"`+c.Name+`"`, "password", `"`+c.Password+`"`, "max_players", itoa(c.MaxPlayers),
				"connection_dedicated_port", port("game"), "query_dedicated_port", port("query"), "server_logon_token", `"`+c.Token+`"`)
		})
	case "nightingale":
		dir := filepath.Join(d, "NWX", "Config")
		return iniFile(filepath.Join(dir, "ServerSettings.ini"), filepath.Join(dir, "ExampleServerSettings.ini"), "/Script/NWX.NWXServerSettings",
			"Password", c.Password, "AdminPassword", c.AdminPassword)
	case "windrose":
		return editFile(filepath.Join(d, "R5", "ServerDescription.json"), "", func(s string) (string, error) { return windroseSet(s, c) })
	}
	return nil
}

func iniFile(path, template, section string, kv ...string) error {
	return editFile(path, template, func(s string) (string, error) {
		for i := 0; i < len(kv); i += 2 {
			s = iniSet(s, section, kv[i], kv[i+1])
		}
		return s, nil
	})
}

// cfgSet règle des lignes « clé valeur » (The Forest, FiveM).
func cfgSet(text string, kv ...string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
next:
	for i := 0; i < len(kv); i += 2 {
		l := strings.TrimRight(kv[i]+" "+kv[i+1], " ")
		for n := range lines {
			if f := strings.Fields(lines[n]); len(f) > 0 && f[0] == kv[i] {
				lines[n] = l
				continue next
			}
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n") + "\n"
}

// siiSet règle des lignes « clé: valeur » (Euro Truck Simulator 2).
func siiSet(text string, kv ...string) (string, error) {
	for i := 0; i < len(kv); i += 2 {
		re := regexp.MustCompile(`(?m)^([ \t]*` + kv[i] + `[ \t]*:).*$`)
		if !re.MatchString(text) {
			return "", fmt.Errorf("ligne %s absente : supprimez ce fichier pour le recréer", kv[i])
		}
		text = re.ReplaceAllStringFunc(text, func(l string) string { return l[:strings.Index(l, ":")+1] + " " + kv[i+1] })
	}
	return text, nil
}

// propXML change une propriété existante de 7 Days to Die, sans toucher aux commentaires.
func propXML(text, name, value string) (string, bool) {
	re := regexp.MustCompile(`(<property\s+name="` + name + `"\s+value=")[^"]*"`)
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		if strings.LastIndex(text[:m[0]], "<!--") <= strings.LastIndex(text[:m[0]], "-->") {
			return text[:m[3]] + html.EscapeString(value) + text[m[1]-1:], true
		}
	}
	return text, false
}

func windroseSet(text string, c *GameConfig) (string, error) {
	const key = "ServerDescription_Persistent"
	doc := map[string]any{"Version": 1, "DeploymentId": ""}
	in := map[string]any{"PersistentServerId": "", "InviteCode": randomPassword(8), "WorldIslandId": "", "UserSelectedRegion": "",
		"P2pProxyAddress": "0.0.0.0", "DirectConnectionServerAddress": "", "DirectConnectionProxyAddress": "0.0.0.0", "AutoLoadLatestBackupIfHasBroken": true}
	if strings.TrimSpace(text) != "" {
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber()
		doc = map[string]any{}
		if err := dec.Decode(&doc); err != nil {
			return "", err
		}
		old, valid := doc[key].(map[string]any)
		if !valid {
			return "", errors.New("contenu inattendu")
		}
		in = old
	}
	in["ServerName"], in["Password"], in["IsPasswordProtected"] = c.Name, c.Password, c.Password != ""
	in["MaxPlayerCount"], in["UseDirectConnection"], in["DirectConnectionServerPort"] = c.MaxPlayers, true, c.Ports["game"]
	doc[key] = in
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(doc)
	return b.String(), err
}

func hasFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// --- Euro Truck Simulator 2 : carte exportée depuis le jeu ------------------

var ets2Files = []string{"server_packages.sii", "server_packages.dat"}

func ets2Drop() string { return filepath.Join(baseDir, "installeurs", "ets2") }

// ets2Packages copie les fichiers déposés par l'utilisateur, à chaque démarrage.
func ets2Packages() error {
	for _, f := range ets2Files {
		src, dst := filepath.Join(ets2Drop(), f), filepath.Join(ets2Home(), f)
		b, err := os.ReadFile(src)
		if os.IsNotExist(err) && fileExists(dst) {
			continue
		}
		if os.IsNotExist(err) {
			return fmt.Errorf("fichier %s absent : exportez-le depuis votre jeu et déposez-le dans %s", f, ets2Drop())
		}
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, b) {
			continue
		}
		if err := writeFile(dst, b); err != nil {
			return err
		}
	}
	return nil
}

// ets2Ready vérifie, avant l'installation, que les fichiers de la carte sont là.
func ets2Ready() error {
	if err := os.MkdirAll(ets2Drop(), 0o755); err != nil {
		return err
	}
	err := giveToService(ets2Drop())
	for _, f := range ets2Files {
		p := filepath.Join(ets2Drop(), f)
		switch {
		case fileExists(p):
			err = errors.Join(err, giveToService(p))
		case !fileExists(filepath.Join(ets2Home(), f)):
			return fmt.Errorf(`il manque %s

    1. Sur votre PC, ouvrez Documents\Euro Truck Simulator 2\config.cfg
       et mettez : uset g_console "1"
    2. Lancez le jeu, chargez votre partie, appuyez sur la touche ² (ou ~)
    3. Tapez : export_server_packages
    4. Copiez server_packages.sii et server_packages.dat, créés dans
       Documents\Euro Truck Simulator 2, vers le dossier du serveur :
       %s
    5. Relancez : luncher installer 15`, f, ets2Drop())
		}
	}
	return err
}

// --- FiveM ------------------------------------------------------------------

const fivemData = "https://github.com/citizenfx/cfx-server-data/archive/refs/heads/master.zip"

func fivemRelease(ctx context.Context) (version, url string, err error) {
	sys := "linux"
	if runtime.GOOS == "windows" {
		sys = "win32"
	}
	var r struct {
		Recommended string `json:"recommended"`
		URL         string `json:"recommended_download"`
	}
	if err = getJSON(ctx, "https://changelogs-live.fivem.net/api/changelog/versions/"+sys+"/server", &r); err != nil {
		return
	}
	if !reVer.MatchString(r.Recommended) || !strings.HasPrefix(r.URL, "https://") {
		return "", "", errors.New("FiveM : réponse inattendue")
	}
	return r.Recommended, r.URL, nil
}

func installFiveM(ctx context.Context, g *Game, log io.Writer) error {
	version, url, err := fivemRelease(ctx)
	if err != nil {
		return err
	}
	if err := fivemResources(ctx, g, fivemData, log); err != nil {
		return err
	}
	fmt.Fprintln(log, "Téléchargement de FiveM", version)
	name := "fivem.zip"
	if runtime.GOOS != "windows" {
		name = "fivem.tar.xz"
	}
	tmp, part, bin := filepath.Join(baseDir, "tmp", name), filepath.Join(g.dir(), ".extraction"), filepath.Join(g.dir(), "serveur")
	if err := download(ctx, url, tmp, nil, ""); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err := os.RemoveAll(part); err != nil {
		return err
	}
	if err := os.MkdirAll(part, 0o750); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		err = unzip(tmp, part, nil)
	} else if out, e := exec.CommandContext(ctx, "tar", "-xJf", tmp, "-C", part).CombinedOutput(); e != nil {
		err = fmt.Errorf("extraction de FiveM : %w %s", e, tailLines(string(out), 3))
	}
	if err != nil {
		return err
	}
	if err := os.RemoveAll(bin); err != nil {
		return err
	}
	if err := os.Rename(part, bin); err != nil {
		return err
	}
	return writeJSON(versionPath(g), VersionInfo{Version: version})
}

// fivemResources pose les ressources de base une seule fois : le dossier est ensuite à l'utilisateur.
func fivemResources(ctx context.Context, g *Game, url string, log io.Writer) error {
	if fileExists(g.data("resources")) {
		return nil
	}
	fmt.Fprintln(log, "Téléchargement des ressources de base FiveM")
	tmp, part := filepath.Join(baseDir, "tmp", "fivem-ressources.zip"), g.data(".extraction")
	if err := download(ctx, url, tmp, nil, ""); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err := os.RemoveAll(part); err != nil {
		return err
	}
	if err := unzip(tmp, part, func(n string) (string, bool) {
		_, n, _ = strings.Cut(n, "/")
		return strings.CutPrefix(n, "resources/")
	}); err != nil {
		return err
	}
	return os.Rename(part, g.data("resources"))
}

// --- 7 Days to Die ----------------------------------------------------------

// telnet envoie une commande à la console locale du jeu et lit la réponse.
func telnet(addr, line string) (string, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	read := func(d time.Duration) string {
		_ = conn.SetReadDeadline(time.Now().Add(d))
		b, _ := io.ReadAll(io.LimitReader(conn, 64<<10))
		return string(b)
	}
	read(time.Second) // message d'accueil
	if _, err := io.WriteString(conn, line+"\n"); err != nil {
		return "", err
	}
	return read(2 * time.Second), nil
}

// --- Fichiers de départ -----------------------------------------------------

const sevenConfig = "serveur.xml" // copie de serverconfig.xml, que les mises à jour écrasent

func forestConfig(g *Game) string { return filepath.Join(g.dir(), "config", "config.cfg") }

const forestDefaults = `// Réglages de The Forest. Nom, ports et mots de passe : passez par le menu du programme.
enableVAC on
serverAutoSaveInterval 15
// Peaceful, Normal ou Hard
difficulty Normal
slot 1
showLogs off
serverContact email@gmail.com
veganMode off
vegetarianMode off
resetHolesMode off
treeRegrowMode off
allowBuildingDestruction on
allowEnemiesCreativeMode off
allowCheats off
targetFpsIdle 5
targetFpsActive 60
`

const fivemDefaults = `# Réglages de FiveM. Nom, port, joueurs et clé : passez par le menu du programme.
endpoint_add_tcp
endpoint_add_udp
ensure mapmanager
ensure chat
ensure spawnmanager
ensure sessionmanager
ensure basic-gamemode
ensure hardcap
ensure rconlog
# Ajoutez vos ressources ici : ensure nom-de-la-ressource

sv_scriptHookAllowed 0
# Administrateur : remplacez 1 par votre identifiant fivem et retirez le #
add_ace group.admin command allow
add_ace group.admin command.quit deny
#add_principal identifier.fivem:1 group.admin
set onesync on
sv_hostname
sv_maxclients
sv_licenseKey
`

const ets2Defaults = `SiiNunit
{
server_config : _nameless.54e.4440 {
 lobby_name: ""
 description: ""
 welcome_message: ""
 password: ""
 max_players: 8
 max_vehicles_total: 100
 max_ai_vehicles_player: 50
 max_ai_vehicles_player_spawn: 50
 connection_virtual_port: 100
 query_virtual_port: 101
 connection_dedicated_port: 27015
 query_dedicated_port: 27016
 server_logon_token: ""
 player_damage: true
 traffic: true
 hide_in_company: false
 hide_colliding: true
 force_speed_limiter: false
 mods_optioning: false
 timezones: 0
 service_no_collision: false
 in_menu_ghosting: false
 name_tags: true
 friends_only: false
 show_server: true
 moderator_list: 0
}

}
`
