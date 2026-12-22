package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
