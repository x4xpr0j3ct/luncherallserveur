package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func has(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("il manque %q dans :\n%s", w, text)
		}
	}
}

// Chaque jeu est écrit deux fois : un réglage ajouté à la main doit survivre.
func TestNewGameFiles(t *testing.T) {
	useTemp(t)
	sys := "LinuxServer"
	if runtime.GOOS == "windows" {
		sys = "WindowsServer"
	}
	write := func(id string, c *GameConfig) {
		t.Helper()
		if err := writeGameFiles(findGame(id), c); err != nil {
			t.Fatal(id, err)
		}
	}
	conf := func(id string) (*Game, *GameConfig) {
		g := findGame(id)
		c := defaultConfig(g)
		c.Name, c.AdminPassword = "Chez Zoé & co", "motdepasse"
		if g.hasPassword() {
			c.Password = "secret"
		}
		return g, c
	}

	g, c := conf("conan")
	write("conan", c)
	dir := filepath.Join(g.dir(), "ConanSandbox", "Saved", "Config", sys)
	has(t, read(t, filepath.Join(dir, "ServerSettings.ini")), "[ServerSettings]\nAdminPassword=motdepasse")
	has(t, read(t, filepath.Join(dir, "Game.ini")), "[RconPlugin]", "RconPort=25575", "RconEnabled=1", "MaxPlayers=20")

	g, c = conf("sonsforest")
	write("sonsforest", c)
	p := g.data("dedicatedserver.cfg")
	_ = os.WriteFile(p, []byte(strings.Replace(read(t, p), `"Normal"`, `"Hard"`, 1)), 0o600)
	c.Password = "autre"
	write("sonsforest", c)
	var sf map[string]any
	if err := json.Unmarshal([]byte(read(t, p)), &sf); err != nil {
		t.Fatal(err)
	}
	if sf["GameMode"] != "Hard" || sf["Password"] != "autre" || sf["GamePort"] != 8766.0 || sf["ServerName"] != c.Name {
		t.Errorf("sonsforest : %v", sf)
	}
	if !fileExists(g.data("ownerswhitelist.txt")) {
		t.Error("ownerswhitelist.txt absent")
	}

	g, c = conf("forest")
	c.Token = "ABC123"
	write("forest", c)
	has(t, read(t, forestConfig(g)), "\ninitType New\n", "\nserverPasswordAdmin motdepasse\n", "\nserverSteamAccount ABC123\n", "\nserverGamePort 27045\n", "\nserverName Chez Zoé & co\n")
	_ = writeFile(filepath.Join(g.dir(), "sauvegardes", "a", "Slot1", "info"), []byte("x"))
	write("forest", c)
	if s := read(t, forestConfig(g)); !strings.Contains(s, "\ninitType Continue\n") || strings.Count(s, "initType") != 1 {
		t.Error("The Forest doit reprendre la partie enregistrée")
	}

	g, c = conf("icarus")
	write("icarus", c)
	has(t, read(t, g.data("Saved", "Config", "WindowsServer", "ServerSettings.ini")), "[/Script/Icarus.DedicatedServerSettings]", "JoinPassword=secret", "MaxPlayers=8")

	g, c = conf("7days")
	if writeGameFiles(g, c) == nil {
		t.Error("7days : modèle absent non signalé")
	}
	_ = writeFile(filepath.Join(g.dir(), "serverconfig.xml"), []byte(`<?xml version="1.0"?>
<ServerSettings>
	<property name="ServerName"				value="My Game Host"/>	<!-- nom -->
	<property name="ServerPassword"		value=""/>
	<property name="ServerPort"	value="26900"/>
	<property name="ServerMaxPlayerCount" value="8"/>
	<property name="GameWorld" value="Navezgane"/>
	<property name="WorldGenSeed" value="asdf"/>
	<property name="TelnetEnabled" value="false"/>
	<property name="TelnetPort" value="8081"/>
	<property name="TelnetPassword" value="x"/>
	<!-- <property name="UserDataFolder" value="absolute path" /> -->
	<property name="SandboxCode" value="garde"/>
</ServerSettings>
`))
	write("7days", c)
	write("7days", c)
	s := read(t, filepath.Join(g.dir(), sevenConfig))
	has(t, s, `value="Chez Zoé &amp; co"/>`, `name="TelnetPassword" value=""`, `name="TelnetEnabled" value="true"`,
		`<!-- <property name="UserDataFolder" value="absolute path" /> -->`, "\n\t<property name=\"UserDataFolder\" value=\""+g.data()+`"/>`, `value="garde"`)
	if strings.Count(s, "UserDataFolder") != 2 {
		t.Error("UserDataFolder ajouté deux fois")
	}

	g, c = conf("fivem")
	c.Token = "cfxk_abc"
	write("fivem", c)
	p = g.data("server.cfg")
	_ = os.WriteFile(p, []byte(read(t, p)+"ensure ma-ressource\n"), 0o600)
	write("fivem", c)
	has(t, read(t, p), "endpoint_add_udp \"0.0.0.0:30120\"\n", "sv_licenseKey \"cfxk_abc\"\n", "ensure ma-ressource\n", "sv_hostname \"Chez Zoé & co\"\n")

	_, c = conf("ets2")
	if err := writeGameFiles(findGame("ets2"), c); err == nil {
		t.Error("ets2 : fichiers de la carte absents non signalés")
	}
	for _, f := range ets2Files {
		_ = writeFile(filepath.Join(ets2Drop(), f), []byte(f))
	}
	write("ets2", c)
	_ = writeFile(filepath.Join(ets2Drop(), ets2Files[0]), []byte("nouveau"))
	write("ets2", c)
	if read(t, filepath.Join(ets2Home(), ets2Files[0])) != "nouveau" {
		t.Error("ets2 : nouvelle carte non copiée")
	}
	has(t, read(t, filepath.Join(ets2Home(), "server_config.sii")), ` lobby_name: "Chez Zoé & co"`, " connection_dedicated_port: 27055\n", ` password: "secret"`)

	g, c = conf("nightingale")
	_ = writeFile(filepath.Join(g.dir(), "NWX", "Config", "ExampleServerSettings.ini"), []byte("[/Script/NWX.NWXServerSettings]\nPassword=\nStartingDifficulty=easy\n"))
	write("nightingale", c)
	has(t, read(t, filepath.Join(g.dir(), "NWX", "Config", "ServerSettings.ini")), "StartingDifficulty=easy", "Password=secret", "AdminPassword=motdepasse")

	g, c = conf("windrose")
	write("windrose", c)
	p = filepath.Join(g.dir(), "R5", "ServerDescription.json")
	first := read(t, p)
	_ = os.WriteFile(p, []byte(strings.Replace(first, `"PersistentServerId": ""`, `"PersistentServerId": "42"`, 1)), 0o600)
	c.Password = ""
	write("windrose", c)
	var w map[string]any
	_ = json.Unmarshal([]byte(read(t, p)), &w)
	in := w["ServerDescription_Persistent"].(map[string]any)
	if in["PersistentServerId"] != "42" || in["IsPasswordProtected"] != false || in["DirectConnectionServerPort"] != 7807.0 || !strings.Contains(first, in["InviteCode"].(string)) || len(in["InviteCode"].(string)) < 6 {
		t.Errorf("windrose : %v", in)
	}
}

func TestLinkedPortsAndTokens(t *testing.T) {
	for id, key := range map[string]string{"valheim": "crossplay", "fs25": "gametcp", "conan": "ping", "7days": "game2", "ets2": "querytcp", "windrose": "gametcp"} {
		g := findGame(id)
		c := defaultConfig(g)
		c.Ports["game"] = 20000
		if err := c.validate(g); err != nil || c.Ports[key] != 20000+g.Follow[key] {
			t.Errorf("%s : %v %v", id, c.Ports, err)
		}
	}
	g := findGame("fivem")
	c := defaultConfig(g)
	if c.validate(g) == nil {
		t.Error("fivem accepté sans clé")
	}
	c.Token = "a b"
	if c.validate(g) == nil {
		t.Error("clé avec espace acceptée")
	}
}

func TestTelnet(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = io.WriteString(c, "Bienvenue\r\n")
		line, _ := bufio.NewReader(c).ReadString('\n')
		got <- line
		_, _ = io.WriteString(c, "fait\r\n")
	}()
	g := findGame("7days")
	c := defaultConfig(g)
	c.Ports["telnet"] = l.Addr().(*net.TCPAddr).Port
	if out, err := adminCommand(g, c, "shutdown"); err != nil || !strings.Contains(out, "fait") || <-got != "shutdown\n" {
		t.Errorf("%q %v", out, err)
	}
}

func TestFiveMResources(t *testing.T) {
	useTemp(t)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range []string{"x-master/README.md", "x-master/resources/[system]/chat/fxmanifest.lua"} {
		w, _ := z.Create(n)
		_, _ = w.Write([]byte("x"))
	}
	_ = z.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(b.Bytes()) }))
	defer srv.Close()
	old := httpClient
	httpClient = srv.Client()
	defer func() { httpClient = old }()
	g := findGame("fivem")
	if err := fivemResources(context.Background(), g, srv.URL, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !fileExists(g.data("resources", "[system]", "chat", "fxmanifest.lua")) || fileExists(g.data("resources", "README.md")) {
		t.Error("ressources mal rangées")
	}
}

func TestSpecsFitTerminal(t *testing.T) {
	for _, g := range games {
		if n := 53 + len(portsText(g)); n > 80 || len([]rune(g.Name)) > 22 {
			t.Errorf("%s : ligne de %d colonnes", g.ID, n)
		}
	}
	if s := portsText(findGame("7days")); s != "UDP 26900-26902, TCP 26900" {
		t.Error(s)
	}
}

func TestConanModList(t *testing.T) {
	useTemp(t)
	g := findGame("conan")
	c := defaultConfig(g)
	dir := filepath.Join(g.dir(), "ConanSandbox", "Mods")
	list := filepath.Join(dir, "modlist.txt")
	write := func() {
		t.Helper()
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if fileExists(list) {
		t.Error("modlist.txt créé sans mod")
	}
	for _, f := range []string{"B.pak", "A.pak", "lisezmoi.txt"} {
		_ = writeFile(filepath.Join(dir, f), []byte("x"))
	}
	write()
	if s := read(t, list); s != "*A.pak\n*B.pak\n" {
		t.Errorf("%q", s)
	}
	_ = os.WriteFile(list, []byte("*B.pak\r\n*Parti.pak\r\n*A.pak\r\n"), 0o600)
	_ = writeFile(filepath.Join(dir, "C.pak"), []byte("x"))
	write()
	if s := read(t, list); s != "*B.pak\n*A.pak\n*C.pak\n" { // ordre gardé
		t.Errorf("%q", s)
	}
	for _, f := range []string{"A.pak", "B.pak", "C.pak"} {
		_ = os.Remove(filepath.Join(dir, f))
	}
	write()
	if s := read(t, list); s != "" {
		t.Errorf("%q", s)
	}
}

func TestNewModLists(t *testing.T) {
	for _, g := range append([]*Game{findGame("enshrouded")}, games[8:17]...) {
		seen := map[string]bool{}
		l := modList(g)
		if len(l) == 0 || len(moreModsHelp(g)) < 3 {
			t.Error(g.ID, "sans liste ou sans mode d'emploi")
		}
		for _, m := range l {
			if m.Name == "" || m.Desc == "" || seen[m.Name] {
				t.Errorf("%s : ligne invalide %+v", g.ID, m)
			}
			if n := len([]rune(m.Name)); m.ID == 0 && n > 30 {
				t.Errorf("%s : nom trop long %s", g.ID, m.Name)
			}
			seen[m.Name] = true
		}
	}
}

func TestEnshroudedOverrides(t *testing.T) {
	d := t.TempDir()
	if s := modOverrides(d); s != "" {
		t.Error(s)
	}
	for _, f := range []string{"POWRPROF.dll", "dinput8.dll", "autre.dll"} {
		_ = os.WriteFile(filepath.Join(d, f), nil, 0o600)
	}
	if s := modOverrides(d); s != "WINEDLLOVERRIDES=dinput8,powrprof=n,b" {
		t.Error(s)
	}
}
