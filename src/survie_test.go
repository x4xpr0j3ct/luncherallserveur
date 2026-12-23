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

func TestActionFiles(t *testing.T) {
	useTemp(t)
	for _, tc := range []struct{ id, file, want, manual string }{
		{"gmod", "garrysmod/cfg/server.cfg", `sv_password "secret12"`, "sv_cheats 0"},
		{"cs2", "game/csgo/cfg/server.cfg", `hostname "Essai"`, "mp_autoteambalance 1"},
		{"reforger", "donnees/config.json", `"bindPort": 2001`, `serverMaxViewDistance`},
		{"dayz", "serverDZ.cfg", `password = "secret12";`, "disable3rdPerson = 1;"},
		{"scum", "SCUM/Saved/Config/WindowsServer/ServerSettings.ini", "scum.ServerPassword=secret12", "scum.Autre=1"},
	} {
		g := findGame(tc.id)
		c := defaultConfig(g)
		c.Name, c.Password = "Essai", "secret12"
		if err := c.validate(g); err != nil {
			t.Fatal(tc.id, err)
		}
		file := filepath.Join(g.dir(), filepath.FromSlash(tc.file))
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(tc.id, err)
		}
		s := read(t, file)
		if tc.id == "reforger" {
			s = strings.Replace(s, `"game": {`, `"game": { "gameProperties": {"serverMaxViewDistance": 1000},`, 1)
		} else {
			s += tc.manual + "\n"
		}
		_ = os.WriteFile(file, []byte(s), 0o600)
		if err := writeGameFiles(g, c); err != nil {
			t.Fatal(tc.id, err)
		}
		if s := read(t, file); !strings.Contains(s, tc.want) || !strings.Contains(s, tc.manual) {
			t.Errorf("%s : %q", tc.id, s)
		}
	}
	for _, g := range actionGames {
		s := startSpec{}
		c := defaultConfig(g)
		if err := g.launchSurvival(c, &s); err != nil || s.Path == "" {
			t.Error(g.ID, err)
		}
	}
}
