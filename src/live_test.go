package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Tests sur les vrais sites : LUNCHER_LIVE=1 go test -run Live -v
func live(t *testing.T, d time.Duration) (context.Context, *os.File) {
	if os.Getenv("LUNCHER_LIVE") == "" {
		t.Skip("LUNCHER_LIVE=1 pour activer")
	}
	useTemp(t)
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx, os.Stdout
}

func TestLiveFabric(t *testing.T) {
	ctx, log := live(t, 3*time.Minute)
	g := findGame("minecraft")
	c := defaultConfig(g)
	c.Fabric, c.Version = true, "26.3"
	if err := installGame(ctx, g, c, log); err != nil {
		t.Fatal(err)
	}
	if v := installedVersion(g); v != "26.3 Fabric" {
		t.Error(v)
	}
	if latest, err := latestVersion(ctx, g, c, log); err != nil || latest != installedVersion(g) {
		t.Error(latest, err)
	}
	s, err := g.launch(c)
	if err != nil || !slices.Contains(s.Args, "fabric.jar") {
		t.Error(s, err)
	}
	c.Version = "latest"
	if err := pinMinecraft(ctx, g, c); err != nil || c.Version != "26.3" {
		t.Error(c.Version, err)
	}
}

func TestLiveMinecraft(t *testing.T) {
	ctx, log := live(t, 3*time.Minute)
	g := findGame("minecraft")
	c := defaultConfig(g)
	if err := installGame(ctx, g, c, log); err != nil {
		t.Fatal(err)
	}
	v := readVersion(g)
	java, err := javaBinary(v.Java)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, java, "-jar", filepath.Join(g.dir(), "server.jar"), "--help")
	cmd.Dir = g.dir()
	out, err := cmd.CombinedOutput()
	t.Logf("version %+v, aide : %v\n%s", v, err, tailLines(string(out), 5))
	if latest, err := latestVersion(ctx, g, c, log); err != nil || latest != installedVersion(g) {
		t.Error(latest, err)
	}
}

func TestLiveSteamVersions(t *testing.T) {
	ctx, log := live(t, 8*time.Minute)
	for _, g := range games {
		if g.SteamApp != "" {
			v, err := latestVersion(ctx, g, nil, log)
			t.Logf("%s : build %s", g.Name, v)
			if err != nil {
				t.Errorf("%s : %v", g.ID, err)
			}
		}
	}
}

func TestLiveHytaleCode(t *testing.T) {
	ctx, log := live(t, 40*time.Second)
	_, err := hytaleDownloader(ctx, &authTee{w: log, kind: "test"}, 25*time.Second, "-print-version", "-skip-update-check")
	c, ok := pendingHytaleCode()
	t.Logf("%v / code trouvé : %v (%d caractères)", err, ok, len(c.Code))
	if !ok {
		t.Error("lien de connexion non détecté")
	}
}

// Vrai téléchargement du serveur FiveM ; il doit démarrer jusqu'au contrôle de la clé.
func TestLiveFiveM(t *testing.T) {
	ctx, log := live(t, 2*time.Minute)
	g := findGame("fivem")
	c := defaultConfig(g)
	c.Token = "cfxk_fausse"
	if err := os.MkdirAll(g.data("resources"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := installFiveM(ctx, g, log); err != nil {
		t.Fatal(err)
	}
	if err := writeGameFiles(g, c); err != nil {
		t.Fatal(err)
	}
	s, err := g.launch(c)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.Path, s.Args...)
	cmd.Dir, cmd.Env = s.Dir, append(os.Environ(), s.Env...)
	out, _ := cmd.CombinedOutput()
	if !strings.Contains(string(out), "license key") {
		t.Errorf("%s", out)
	}
	t.Logf("%s : %s", installedVersion(g), out)
}
