package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestValheimMods(t *testing.T) {
	useTemp(t)
	g := findGame("valheim")
	seen := map[string]bool{}
	for _, m := range modList(g) {
		if !reThunder.MatchString(m.Name) || m.Desc == "" || seen[m.Name] {
			t.Errorf("ligne invalide : %+v", m)
		}
		seen[m.Name] = true
	}
	if len(seen) < 30 || fullModName(g, "epicloot") != "RandyKnapp-EpicLoot" || fullModName(g, "A-B") != "A-B" {
		t.Error(len(seen), fullModName(g, "epicloot"))
	}
	c := defaultConfig(g)
	c.ThunderMods = []string{"A-../../x"}
	if c.validate(g) == nil {
		t.Error("nom dangereux accepté")
	}
	_ = writeFile(filepath.Join(g.dir(), "BepInEx", "config", "garde.cfg"), []byte("x"))
	f := thunderTarget(g, "A-B")
	for in, want := range map[string]string{"B.dll": "BepInEx/plugins/A-B/B.dll", "plugins/x/B.dll": "BepInEx/plugins/A-B/x/B.dll",
		"BepInEx/patchers/P.dll": "BepInEx/patchers/A-B/P.dll", "config/garde.cfg": "", "config/n.cfg": "BepInEx/config/n.cfg", "plugins/": ""} {
		got, ok := f(in)
		if !ok {
			got = ""
		}
		if got != want {
			t.Errorf("%s : %s, attendu %s", in, got, want)
		}
	}
}

func TestLiveValheim(t *testing.T) {
	ctx, log := live(t, 2*time.Minute)
	g := findGame("valheim")
	c := defaultConfig(g)
	c.BepInEx = true
	c.ThunderMods = []string{"ArgusMagnus-ServersideQoL_AutoStore", "RandyKnapp-EpicLoot"}
	if err := syncValheim(ctx, g, c, log); err != nil {
		t.Fatal(err)
	}
	state := thunderState(g)
	for _, n := range []string{bepinex, "ArgusMagnus-ServersideQoL", "ValheimModding-Jotunn", "RandyKnapp-EpicLoot"} {
		if state[n] == "" {
			t.Error("absent :", n, state)
		}
	}
	var dlls []string
	_ = filepath.WalkDir(filepath.Join(g.dir(), "BepInEx"), func(p string, d os.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".dll") && !strings.Contains(p, "core") {
			dlls = append(dlls, p[len(g.dir())+1:])
		}
		return nil
	})
	t.Log(state, strings.Join(dlls, "\n"))
	_ = writeFile(filepath.Join(g.dir(), "valheim_server.x86_64"), nil)
	_ = writeFile(filepath.Join(g.dir(), "valheim_server.exe"), nil)
	s, err := g.launch(c)
	if err != nil || !slices.Contains(s.Env, "DOORSTOP_ENABLED=1") || !fileExists(filepath.Join(g.dir(), "BepInEx", "core", "BepInEx.Preloader.dll")) {
		t.Error(s.Env, err)
	}
	c.ThunderMods = c.ThunderMods[:1]
	start := time.Now()
	if err := syncValheim(ctx, g, c, log); err != nil {
		t.Fatal(err)
	}
	state = thunderState(g)
	if state["RandyKnapp-EpicLoot"] != "" || state["ValheimModding-Jotunn"] != "" || state["ArgusMagnus-ServersideQoL"] == "" ||
		fileExists(bepinexDir(g, "plugins", "RandyKnapp-EpicLoot")) || time.Since(start) > time.Second {
		t.Error(state, time.Since(start))
	}
	c.BepInEx = false
	if err := syncValheim(ctx, g, c, log); err != nil {
		t.Error(err)
	}
	if s, _ := g.launch(c); slices.Contains(s.Env, "DOORSTOP_ENABLED=1") {
		t.Error("BepInEx toujours actif")
	}
}

func TestLiveValheimList(t *testing.T) {
	ctx, _ := live(t, 2*time.Minute)
	for _, m := range modList(findGame("valheim")) {
		if x, err := findThunder(ctx, m.Name); err != nil || x.Name != m.Name {
			t.Error(m.Name, x.Name, err)
		}
	}
}
