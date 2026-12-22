package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestOxideTarget(t *testing.T) {
	now := time.Now()
	h := func(n int) time.Time { return now.Add(-time.Duration(n) * time.Hour) }
	for _, c := range []struct {
		installed        string
		steamAt, oxideAt time.Time
		want             string
	}{
		{"10 Oxide 2.0.1", h(2), h(1), "11 Oxide 2.0.2"},   // Oxide est prêt
		{"10 Oxide 2.0.1", h(2), h(90), "10 Oxide 2.0.2"},  // Rust vient de sortir : attendre Oxide
		{"10 Oxide 2.0.1", h(30), h(90), "11 Oxide 2.0.2"}, // plus de 24 heures : ne plus attendre
		{"", h(2), h(90), "11 Oxide 2.0.2"},
	} {
		if got := oxideTarget(c.installed, "11", "2.0.2", c.steamAt, c.oxideAt, now); got != c.want {
			t.Errorf("%+v : %s", c, got)
		}
	}
	s := `"branches" { "public" { "buildid" "77" "timeupdated" "1797936343" } "beta" { "buildid" "78" } }`
	if publicBuild(s) != "77" || publicTime(s).Unix() != 1797936343 {
		t.Error(publicBuild(s), publicTime(s))
	}
}

func TestRustPlugins(t *testing.T) {
	useTemp(t)
	g := findGame("rust")
	seen := map[string]bool{}
	for _, m := range modList(g) {
		n, _, _ := strings.Cut(m.Name, "|")
		if !rePlugin.MatchString(n) || m.Cat == "" || m.Desc == "" || seen[n] {
			t.Errorf("ligne invalide : %+v", m)
		}
		seen[n] = true
	}
	if len(seen) < 30 {
		t.Error(len(seen))
	}
	if l := requiredPlugins("// Requires: PathFinding, A\nusing X;\n"); !slices.Equal(l, []string{"PathFinding", "A"}) {
		t.Error(l)
	}
	if err := writeFile(pluginPath(g, "Perso"), []byte("x")); err != nil {
		t.Fatal(err)
	}
	if removePlugin(g, "../Perso") == nil {
		t.Error("nom dangereux accepté")
	}
	if err := removePlugin(g, "perso"); err != nil || len(installedPlugins(g)) != 0 {
		t.Error(err)
	}
}

// Vrais Oxide et plugins, faux SteamCMD : Rust pèse plus de 10 Go.
func TestLiveRust(t *testing.T) {
	ctx, log := live(t, 2*time.Minute)
	if runtime.GOOS == "windows" {
		t.Skip("faux SteamCMD en shell")
	}
	g := findGame("rust")
	c := defaultConfig(g)
	c.Oxide = true
	dll := filepath.Join(g.dir(), "RustDedicated_Data", "Managed", "Assembly-CSharp.dll")
	script := "#!/bin/sh\nmkdir -p '" + filepath.Dir(dll) + "' '" + g.dir() + "/steamapps'\necho officiel > '" + dll +
		"'\nprintf '\"StateFlags\" \"4\"\\n\"buildid\" \"77\"' > '" + g.dir() + "/steamapps/appmanifest_258550.acf'\n"
	if err := writeFile(filepath.Join(steamDir(), "steamcmd.sh"), []byte(script)); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(filepath.Join(steamDir(), "steamcmd.sh"), 0o755)
	if err := installGame(ctx, g, c, log); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(dll)
	if err != nil || st.Size() < 1e6 || !strings.HasPrefix(installedVersion(g), "77 Oxide 2.") {
		t.Fatal(err, installedVersion(g))
	}
	if err := addPlugin(ctx, g, "humannpc", log); err != nil {
		t.Fatal(err)
	}
	if l := installedPlugins(g); !slices.Equal(l, []string{"HumanNPC", "PathFinding"}) {
		t.Error(l)
	}
	// une ancienne version posée par le programme est remplacée, un fichier modifié à la main ne l'est pas
	_ = writeFile(pluginPath(g, "HumanNPC"), []byte("ancienne version"))
	_ = writeFile(pluginPath(g, "PathFinding"), []byte("modifié à la main"))
	sums := pluginSums(g)
	sums["HumanNPC"] = fileSum(pluginPath(g, "HumanNPC"))
	_ = savePluginSums(g, sums)
	updatePlugins(ctx, g, log)
	if len(fileSum(pluginPath(g, "HumanNPC"))) == 0 || fileSum(pluginPath(g, "HumanNPC")) == sums["HumanNPC"] {
		t.Error("HumanNPC pas mis à jour")
	}
	if b, _ := os.ReadFile(pluginPath(g, "PathFinding")); string(b) != "modifié à la main" {
		t.Error("plugin modifié à la main écrasé")
	}
	c.Oxide = false
	if err := installGame(ctx, g, c, log); err != nil || installedVersion(g) != "77" {
		t.Fatal(err, installedVersion(g))
	}
	if b, _ := os.ReadFile(dll); string(b) != "officiel\n" {
		t.Error("fichiers officiels non rétablis")
	}
}

func TestLiveRustList(t *testing.T) {
	ctx, _ := live(t, 5*time.Minute)
	for _, m := range modList(findGame("rust")) {
		n, _, _ := strings.Cut(m.Name, "|")
		if p, err := findPlugin(ctx, n); err != nil || p.Name != n {
			t.Error(n, p.Name, err)
		}
	}
}
