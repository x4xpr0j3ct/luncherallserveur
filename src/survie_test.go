package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSurvivalFiles(t *testing.T) {
	useTemp(t)
	for _, tc := range []struct{ id, file, want, manual string }{
		{"zomboid", "donnees/Server/luncher.ini", "DefaultPort=16261", "PVP=false"},
		{"dst", "donnees/Cluster_1/cluster.ini", "max_players=6", "; perso"},
		{"unturned", "Servers/luncher/Server/Commands.dat", "Port 27095", "Mode Easy"},
		{"terraria", "serverconfig.txt", "port=7777", "difficulty=1"},
	} {
		g := findGame(tc.id)
		c := defaultConfig(g)
		c.Token = "pds-g^KU_abc^xyz="
		if tc.id != "dst" {
			c.Token = ""
		}
		if err := c.validate(g); err != nil {
			t.Fatal(tc.id, err)
		}
		file := filepath.Join(g.dir(), filepath.FromSlash(tc.file))
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(tc.id, err)
		}
		_ = os.WriteFile(file, []byte(read(t, file)+tc.manual+"\n"), 0o600)
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(tc.id, err)
		}
		if s := read(t, file); !strings.Contains(s, tc.want) || !strings.Contains(s, tc.manual) {
			t.Errorf("%s : %q", tc.id, s)
		}
	}
}

func TestSurvivalLaunch(t *testing.T) {
	useTemp(t)
	for _, g := range survivalGames {
		s := startSpec{}
		if g.ID == "vintage" {
			_ = writeFile(filepath.Join(g.dir(), "serveur", "VintagestoryServer.runtimeconfig.json"),
				[]byte(`{"runtimeOptions":{"framework":{"version":"10.0.0"}}}`))
		}
		c := defaultConfig(g)
		if err := g.launchSurvival(c, &s); err != nil || s.Path == "" || s.Dir == "" {
			t.Error(g.ID, err, s)
		}
		if g.hasConsole() != (survivalStop[g.ID] != "" || g.ID == "arkse") {
			t.Error(g.ID, "console")
		}
	}
}

func TestZomboidBat(t *testing.T) {
	got := zomboidBat("@echo off\r\njava.exe -cp x zombie.network.GameServer -statistic 0 %1 %2\r\nPAUSE\r\n")
	if got != "@echo off\r\njava.exe -cp x zombie.network.GameServer -statistic 0 %*\r\n" {
		t.Errorf("%q", got)
	}
}

func TestGameChoices(t *testing.T) {
	if len(gameChoices("")) != 25 {
		t.Error(len(gameChoices("")))
	}
	if l := gameChoices("terra"); len(l) != 1 || l[0].Value != "terraria" {
		t.Error(l)
	}
}
