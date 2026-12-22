package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func useTemp(t *testing.T) {
	t.Helper()
	old := baseDir
	baseDir = t.TempDir()
	t.Cleanup(func() { baseDir = old })
}

func TestDefaultsAreValid(t *testing.T) {
	ports := map[string]string{}
	for i, g := range games {
		if g.Num != i+1 || findGame(itoa(g.Num)) != g || findGame(g.ID) != g {
			t.Errorf("%s : numérotation", g.ID)
		}
		c := defaultConfig(g)
		if g.TokenNeeded {
			c.Token = "cle"
		}
		if err := c.validate(g); err != nil {
			t.Errorf("%s : %v", g.ID, err)
		}
		for _, p := range g.Ports {
			k := itoa(p.Default) + p.Proto
			if ports[k] != "" {
				t.Errorf("port %s partagé par %s et %s", k, ports[k], g.ID)
			}
			ports[k] = g.ID
		}
	}
}

func TestValidateRejects(t *testing.T) {
	bad := func(id string, f func(*GameConfig)) {
		t.Helper()
		g := findGame(id)
		c := defaultConfig(g)
		f(c)
		if c.validate(g) == nil {
			t.Errorf("%s : réglage dangereux accepté", id)
		}
	}
	bad("palworld", func(c *GameConfig) { c.Name = `a",AdminPassword="x` })
	bad("ark", func(c *GameConfig) { c.Name = "a\nServerPVE=True" })
	bad("ark", func(c *GameConfig) { c.World = "TheIsland_WP?Cheat=1" })
	bad("valheim", func(c *GameConfig) { c.Password = "abc" })
	bad("rust", func(c *GameConfig) { c.Ports["app"] = c.Ports["rcon"] })
	bad("rust", func(c *GameConfig) { c.Ports["game"] = 80 })
	bad("minecraft", func(c *GameConfig) { c.Version = "../../x" })
	bad("minecraft", func(c *GameConfig) { c.DailyRestart = "25:00" })
}

func TestIni(t *testing.T) {
	s := "[Autre]\nXPMultiplier=9\n[ServerSettings]\nxpmultiplier=1\nZ=2\n"
	s = iniSet(s, "ServerSettings", "XPMultiplier", "3")
	s = iniSet(s, "ServerSettings", "New[9]", "4")
	s = iniSet(s, "Fin", "A", "B")
	want := "[Autre]\nXPMultiplier=9\n[ServerSettings]\nNew[9]=4\nXPMultiplier=3\nZ=2\n[Fin]\nA=B\n"
	if s != want {
		t.Errorf("obtenu %q", s)
	}
	if v, ok := iniGet(s, "serversettings", "new[9]"); !ok || v != "4" {
		t.Error("iniGet")
	}
	if got := iniUnset(s, "ServerSettings", "XPMultiplier"); strings.Contains(got, "XPMultiplier=3") || !strings.Contains(got, "XPMultiplier=9") {
		t.Errorf("iniUnset : %q", got)
	}
}

func TestPalSet(t *testing.T) {
	in := "; note\n[/Script/Pal.PalGameWorldSettings]\nOptionSettings=(Difficulty=None,ServerName=\"a, (b)\",Plat=(Steam,Xbox),AdminPassword=\"\")\n"
	out, err := palSet(in, [][2]string{{"ServerName", `"Zoé"`}, {"RESTAPIEnabled", "True"}, {"AdminPassword", `"x"`}})
	want := "; note\n[/Script/Pal.PalGameWorldSettings]\nOptionSettings=(Difficulty=None,ServerName=\"Zoé\",Plat=(Steam,Xbox),AdminPassword=\"x\",RESTAPIEnabled=True)\n"
	if err != nil || out != want {
		t.Errorf("%v %q", err, out)
	}
	if out, err = palSet("", [][2]string{{"A", "1"}}); err != nil || !strings.Contains(out, "OptionSettings=(A=1)") {
		t.Errorf("%v %q", err, out)
	}
	if _, err = palSet("OptionSettings=(A=1", nil); err == nil {
		t.Error("ligne tronquée acceptée")
	}
}

func TestEnshrouded(t *testing.T) {
	c := defaultConfig(findGame("enshrouded"))
	s, err := enshroudedSet("", c)
	if err != nil {
		t.Fatal(err)
	}
	s = strings.Replace(s, `"slotCount": 16`, `"slotCount": 16, "big": 1800000000000`, 1)
	c.Password = "nouveau"
	s, err = enshroudedSet(s, c)
	if err != nil || !strings.Contains(s, "1800000000000") || strings.Count(s, `"Joueurs"`) != 1 || !strings.Contains(s, `"nouveau"`) {
		t.Errorf("%v %s", err, s)
	}
}

func TestVersionParsing(t *testing.T) {
	info := "\"depots\"{ \"1\"{\"manifests\"{\"public\"{\"gid\" \"5\"}}}\n\"branches\"\n{\n\"public\"\n{\n\"buildid\"\t\t\"1234\"\n\"timeupdated\" \"9\"\n}\n\"beta\"{\"buildid\" \"9\"}}"
	if b := publicBuild(info); b != "1234" {
		t.Errorf("build %q", b)
	}
	if publicBuild("rien") != "" {
		t.Error("faux positif")
	}
	if manifestBuild("\"StateFlags\"\t\"4\"\n\"buildid\" \"77\"") != "77" || manifestBuild("\"StateFlags\" \"1026\"\n\"buildid\" \"77\"") != "" {
		t.Error("manifeste")
	}
	if v := hytaleVersion("login ok\n2026.02.18-f3b8fff95\n"); v != "2026.02.18-f3b8fff95" {
		t.Error(v)
	}
	if v := hytaleVersion("Please visit the following URL"); v != "" {
		t.Error(v)
	}
}

func TestHytaleAuthTee(t *testing.T) {
	useTemp(t)
	var log bytes.Buffer
	n := 0
	tee := &authTee{w: &log, kind: "test", found: func(HytaleCode) { n++ }}
	for _, part := range []string{"[x] [AbstractCommand] Visit: https://oauth.accounts.hytale.com/oauth2/device/verify\nEnter co", "de: ABCD-1234\n\x1b[32m[x] Or visit: https://oauth.accounts.hytale.com/oauth2/device/ver", "ify?user_code=ABCD-1234\x1b[0m\r\n"} {
		_, _ = io.WriteString(tee, part)
	}
	c, ok := pendingHytaleCode()
	if !ok || c.Code != "ABCD-1234" || c.URL != "https://oauth.accounts.hytale.com/oauth2/device/verify?user_code=ABCD-1234" || n != 1 {
		t.Fatalf("%+v %v %d", c, ok, n)
	}
	_, _ = io.WriteString(tee, "[2026/01/24 INFO] [ServerAuthManager] Authentication successful! Mode: OAUTH_DEVICE\n")
	if _, ok := pendingHytaleCode(); ok {
		t.Error("code encore en attente")
	}
	if !strings.Contains(log.String(), "Enter code: ABCD-1234") {
		t.Error("journal altéré")
	}
}

func TestArk(t *testing.T) {
	useTemp(t)
	opts, cats := arkOptions()
	seen := map[string]bool{}
	for _, o := range opts {
		if seen[o.Key] || arkFiles[o.File] == "" || o.Section == "" {
			t.Errorf("option %+v", o)
		}
		seen[o.Key] = true
		if o.Default != "" && o.Type != "heure" {
			if _, err := o.parse(o.Default); err != nil {
				t.Errorf("%s : défaut %q : %v", o.Key, o.Default, err)
			}
		}
	}
	if len(cats) < 8 || len(opts) < 250 {
		t.Errorf("%d options, %d catégories", len(opts), len(cats))
	}
	// le serveur a déjà ses fichiers, avec une option personnelle à conserver
	if err := writeFile(arkLive("gus"), []byte("[ServerSettings]\r\nPerso=1\r\nserverPVE=True\r\n")); err != nil {
		t.Fatal(err)
	}
	if err := arkMode("horaires", "20:00", "08:30"); err != nil {
		t.Fatal(err)
	}
	if err := arkSet([][2]string{{"perlevelstatsmultiplier_dinotamed[9]", "2,5"}, {"TamingSpeedMultiplier", "5"}}); err != nil {
		t.Fatal(err)
	}
	if arkSet([][2]string{{"TamingSpeedMultiplier", "vite"}}) == nil || arkSet([][2]string{{"Inconnue", "1"}}) == nil {
		t.Error("valeur invalide acceptée")
	}
	if b, _ := os.ReadFile(arkLive("gus")); strings.Contains(string(b), "TamingSpeed") {
		t.Error("le fichier du serveur ne doit changer qu'à l'arrêt")
	}
	g := findGame("ark")
	c := defaultConfig(g)
	c.Name = "Île d'été"
	if err := writeGameFiles(g, c); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(arkLive("gus"))
	if b[0] != 0xFF || b[1] != 0xFE {
		t.Error("UTF-16 attendu avec des accents")
	}
	gus, _ := arkRead("gus")
	game, _ := arkRead("game")
	for _, w := range []string{"SessionName=Île d'été", "Perso=1", "serverPVE=False", "TamingSpeedMultiplier=5", "RCONEnabled=True"} {
		if !strings.Contains(gus, w) {
			t.Errorf("GameUserSettings.ini sans %q :\n%s", w, gus)
		}
	}
	for _, w := range []string{"bAutoPvETimer=True", "AutoPvEStartTimeSeconds=72000", "AutoPvEStopTimeSeconds=30600", "PerLevelStatsMultiplier_DinoTamed[9]=2.5"} {
		if !strings.Contains(game, w) {
			t.Errorf("Game.ini sans %q :\n%s", w, game)
		}
	}
	if arkHasPending() {
		t.Error("modifications encore en attente")
	}
}

func TestArchiveSafety(t *testing.T) {
	for _, n := range []string{"../x", "/etc/x", "a/../../x"} {
		if _, err := safeJoin("/base", n); err == nil {
			t.Errorf("%q accepté", n)
		}
	}
	root := t.TempDir()
	if _, ok := hytaleTarget(root, "game/Server/config.json"); !ok {
		t.Error("première installation")
	}
	_ = os.MkdirAll(filepath.Join(root, "Server", "universe"), 0o755)
	if _, ok := hytaleTarget(root, "Server/universe/a"); ok {
		t.Error("le monde serait écrasé")
	}
	if n, ok := hytaleTarget(root, "Server/HytaleServer.jar"); !ok || n != "Server/HytaleServer.jar" {
		t.Error("jar")
	}
}

func TestRcon(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				for {
					var h [3]int32
					if binary.Read(c, binary.LittleEndian, &h) != nil {
						return
					}
					b := make([]byte, h[0]-8)
					_, _ = io.ReadFull(c, b)
					body := string(bytes.TrimRight(b, "\x00"))
					id, typ, out := h[1], int32(0), "ok:"+body
					if h[2] == 3 {
						typ, out = 2, ""
						if body != "secret" {
							id = -1
						}
					}
					_ = binary.Write(c, binary.LittleEndian, []int32{int32(len(out) + 10), id, typ})
					_, _ = c.Write([]byte(out + "\x00\x00"))
				}
			}()
		}
	}()
	if out, err := rcon(l.Addr().String(), "secret", "SaveWorld"); err != nil || out != "ok:SaveWorld" {
		t.Error(out, err)
	}
	if _, err := rcon(l.Addr().String(), "faux", "x"); err == nil {
		t.Error("mauvais mot de passe accepté")
	}
}

func TestWebRcon(t *testing.T) {
	s := httptest.NewServer(websocket.Handler(func(ws *websocket.Conn) {
		if ws.Request().URL.Path != "/secret" {
			return
		}
		var m map[string]any
		_ = websocket.JSON.Receive(ws, &m)
		_ = websocket.JSON.Send(ws, map[string]any{"Identifier": 0, "Message": "bruit"})
		_ = websocket.JSON.Send(ws, map[string]any{"Identifier": m["Identifier"], "Message": "vu " + m["Message"].(string)})
	}))
	defer s.Close()
	if out, err := webRcon(s.Listener.Addr().String(), "secret", "server.save"); err != nil || out != "vu server.save" {
		t.Error(out, err)
	}
}

func TestDiscord(t *testing.T) {
	calls := 0
	var body []byte
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ = io.ReadAll(r.Body)
		if calls == 1 {
			w.Header().Set("Retry-After", "0.1")
			w.WriteHeader(429)
			return
		}
		w.WriteHeader(204)
	}))
	defer s.Close()
	if err := discordSend(s.URL, green, "titre", "@everyone"); err != nil || calls != 2 || !strings.Contains(string(body), `"parse":[]`) {
		t.Error(err, calls, string(body))
	}
	for _, u := range []string{"http://discord.com/api/webhooks/1/a", "https://evil.com/api/webhooks/1", "https://discord.com.evil.com/api/webhooks/1"} {
		if checkWebhook(u) == nil {
			t.Error("accepté :", u)
		}
	}
}

// Farming Simulator : fichiers XML, formulaire du panneau web, sauvegarde du profil.
func TestFarming(t *testing.T) {
	useTemp(t)
	g := findGame("fs25")
	c := defaultConfig(g)
	c.Name, c.Password = "Ferme <été> & fils", "a&b c"
	if runtime.GOOS == "windows" {
		t.Setenv("SystemRoot", t.TempDir())
	}
	shipped := "\xEF\xBB\xBF" + strings.Replace(fsServerXML, "<passphrase></passphrase>", "<passphrase>usine</passphrase>", 1)
	_ = writeFile(filepath.Join(g.dir(), "dedicatedServer.xml"), []byte(shipped))
	for range 2 {
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(g.dir(), "dedicatedServer.xml"))
	if !strings.Contains(string(b), "<passphrase>"+c.WebPassword+"</passphrase>") || strings.Contains(string(b), "usine") {
		t.Error(string(b))
	}
	b, _ = os.ReadFile(filepath.Join(fsProfile(), "dedicated_server", "dedicatedServerConfig.xml"))
	for _, w := range []string{"<game_name>Ferme &lt;été&gt; &amp; fils</game_name>", "<mapID>MapUS</mapID>", "<port>10823</port>"} {
		if strings.Count(string(b), w) != 1 {
			t.Errorf("%s absent ou répété :\n%s", w, b)
		}
	}

	pass := c.WebPassword
	var got url.Values
	running := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case r.PostForm.Get("login") != "":
			if r.PostForm.Get("password") == pass {
				http.SetCookie(w, &http.Cookie{Name: "SessionID", Value: "42"})
			}
		case r.Header.Get("Cookie") != "SessionID=42":
			http.Error(w, "non", 403)
		case r.PostForm.Get("start_server") != "":
			got, running = r.PostForm, true
		case running:
			fmt.Fprint(w, `<input type="submit" name="stop_server" value="Stop">`)
		default:
			fmt.Fprint(w, fsPage)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	c.Ports["web"], _ = strconv.Atoi(u.Port())
	if done, err := fsStart(c); !done || err != nil {
		t.Fatal(done, err)
	}
	for k, w := range map[string]string{"game_name": c.Name, "game_password": "a&b c", "savegame": "2", "mp_language": "fr",
		"crossplay_allowed": "on", "auto_save_interval": "180.0", "pause_game_if_empty": "2", "max_player": "16"} {
		if got.Get(k) != w {
			t.Errorf("%s = %q, attendu %q", k, got.Get(k), w)
		}
	}
	if done, err := fsStart(c); done || err != nil {
		t.Error("partie déjà lancée", done, err)
	}
	c.WebPassword = "faux"
	if _, err := fsStart(c); err == nil {
		t.Error("mauvais mot de passe accepté")
	}

	for _, p := range []string{"licence.dat", "savegame1/careerSavegame.xml", "mods/gros.zip", "pdlc/x.dlc", "log.txt"} {
		_ = writeFile(filepath.Join(fsProfile(), filepath.FromSlash(p)), []byte("x"))
	}
	if err := backup(g, c); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := unzip(listBackups(g)[0], dst, nil); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]bool{"licence.dat": true, "savegame1/careerSavegame.xml": true, "mods/gros.zip": false,
		"pdlc/x.dlc": false, "dedicated_server/dedicatedServerConfig.xml": true} {
		if fileExists(filepath.Join(dst, filepath.FromSlash(p))) != want {
			t.Errorf("sauvegarde : %s", p)
		}
	}
}

const fsPage = `<form><input type="text" name="game_name" value="x"><input type="text" name="admin_password" value="y" />
<input type="text" name="game_password" value="z"/><select name="savegame"><option value="1">1</option>
<option value="2" selected="selected">2</option></select><input type="text" name="server_port" value="1">
<select class="a" name = "max_player"><option value="4" selected="selected">4</option></select>
<select name="mp_language"><option value="en">en</option><option value="fr" selected="selected">fr</option></select>
<input type="text" name="auto_save_interval" value="180.0"><input type="text" name="stats_interval" value="360.0">
<input type="checkbox" name="crossplay_allowed" checked="checked"/>
<select name="pause_game_if_empty"><option value="1">non</option><option value="2" selected="selected">oui</option></select>
<input type="submit" name="start_server" value="Start"></form>`

func TestMods(t *testing.T) {
	useTemp(t)
	g := findGame("ark")
	seen := map[int]bool{}
	for _, id := range []string{"ark", "hytale", "palworld", "minecraft"} {
		l := modList(findGame(id))
		if len(l) < 10 {
			t.Error(id, len(l))
		}
		for _, m := range l {
			if m.ID == 0 || m.Name == "" || m.Desc == "" || seen[m.ID] {
				t.Errorf("ligne invalide : %+v", m)
			}
			seen[m.ID] = true
		}
	}
	if err := saveConfig(g, defaultConfig(g)); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		how  string
		ids  []string
		want string
	}{{"ajouter", []string{"929420", "928793", "929420"}, "-mods=929420,928793"}, {"", []string{"929420"}, "-mods=928793"},
		{"retirer", []string{"5"}, "-mods=928793"}, {"retirer", []string{"928793"}, ""}} {
		if err := changeMods(g, step.how, step.ids); err != nil {
			t.Fatal(err)
		}
		c, _ := loadConfig(g)
		if got := strings.Join(modsArg(c), ""); got != step.want {
			t.Errorf("%q, attendu %q", got, step.want)
		}
	}
	if changeMods(g, "ajouter", []string{"1;rm"}) == nil {
		t.Error("ID invalide accepté")
	}
}

func TestBackupRotation(t *testing.T) {
	useTemp(t)
	g := findGame("minecraft")
	c := defaultConfig(g)
	c.BackupKeep = 1
	if err := backup(g, c); err != nil || len(listBackups(g)) != 0 {
		t.Fatal("rien à sauvegarder", err)
	}
	_ = writeFile(filepath.Join(g.dir(), "world", "level.dat"), []byte("monde"))
	_ = writeFile(filepath.Join(backupDir(g), "2020-01-01_00h00m00.zip"), []byte("x"))
	if err := backup(g, c); err != nil {
		t.Fatal(err)
	}
	l := listBackups(g)
	if len(l) != 1 || strings.Contains(l[0], "2020") {
		t.Fatal(l)
	}
	dst := t.TempDir()
	if err := unzip(l[0], dst, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "world", "level.dat")); string(b) != "monde" {
		t.Error("contenu")
	}
}

// TestSupervisor joue un scénario complet avec un faux jeu : plantage, relance,
// commande, redémarrage avec sauvegarde, redémarrage du VPS, arrêt propre.
func TestSupervisor(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("script shell")
	}
	useTemp(t)
	var mu sync.Mutex
	var titles []string
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Embeds []struct{ Title, Description string }
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		mu.Lock()
		titles = append(titles, m.Embeds[0].Title+" | "+m.Embeds[0].Description)
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer hook.Close()
	_ = writeJSON(globalPath(), Global{Discord: hook.URL})
	_ = writeJSON(hostPath(), hostState{Boot: "ancien-demarrage"})

	g := findGame("minecraft")
	c := defaultConfig(g)
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	c.Ports["game"] = l.Addr().(*net.TCPAddr).Port
	l.Close()
	c.EULA, c.AutoUpdate = true, false
	if err := saveConfig(g, c); err != nil {
		t.Fatal(err)
	}
	_ = writeJSON(versionPath(g), VersionInfo{"1.0", 99})
	_ = writeJSON(statePath(g), State{Latest: "1.0", Checked: time.Now()})
	_ = writeFile(filepath.Join(g.dir(), "world", "level.dat"), []byte("x"))
	fake := `#!/bin/bash
n=$(cat runs 2>/dev/null || echo 0); echo $((n+1)) > runs
python3 -c "import socket,time
s=socket.socket(); s.setsockopt(1,2,1); s.bind(('127.0.0.1',` + itoa(c.Ports["game"]) + `)); s.listen(); time.sleep(300)" & P=$!
if [ $n = 0 ]; then sleep 3; kill $P; exit 7; fi
while read l; do echo "recu:$l" >> commandes; [ "$l" = stop ] && { kill $P; exit 0; }; done
`
	java := filepath.Join(javaDir(99), "bin", "java")
	_ = writeFile(java, []byte(fake))
	_ = os.Chmod(java, 0o755)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	s := &Supervisor{g: g, hostStopping: func() bool { return true }}
	go func() { done <- s.Run(ctx) }()
	wait := func(what string, f func() bool) {
		t.Helper()
		for range 400 {
			if f() {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		b, _ := os.ReadFile(logPath(g))
		t.Fatalf("délai dépassé : %s\n%s", what, b)
	}
	runs := func() string {
		b, _ := os.ReadFile(filepath.Join(g.dir(), "runs"))
		return strings.TrimSpace(string(b))
	}
	online := func(n string) func() bool {
		return func() bool { return runs() == n && loadState(g).Phase == "en_ligne" }
	}
	wait("relance après plantage", online("2"))
	_ = sendControl(g, "cmd", "say bonjour")
	wait("commande", func() bool {
		b, _ := os.ReadFile(filepath.Join(g.dir(), "commandes"))
		return strings.Contains(string(b), "recu:say bonjour")
	})
	time.Sleep(1100 * time.Millisecond) // nom de sauvegarde à la seconde
	before := len(listBackups(g))
	_ = sendControl(g, "backup", "")
	wait("redémarrage avec sauvegarde", online("3"))
	if len(listBackups(g)) != before+1 {
		t.Error("sauvegarde absente")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("arrêt bloqué")
	}
	if p := loadState(g).Phase; p != "arrete" {
		t.Error(p)
	}
	if !loadHost().Clean {
		t.Error("arrêt propre de la machine non noté")
	}
	mu.Lock()
	all := strings.Join(titles, "\n")
	mu.Unlock()
	for _, w := range []string{"VPS a redémarré", "inattendu", "s'est arrêté tout seul", "code 7", "est en ligne", "À jour (version 1.0)", "redémarre", "VPS s'arrête", "arrêté"} {
		if !strings.Contains(all, w) {
			t.Errorf("message Discord absent : %s\n%s", w, all)
		}
	}
}
