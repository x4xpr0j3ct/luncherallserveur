package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func zipBytes(t *testing.T, files map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, v := range files {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(v))
	}
	_ = z.Close()
	return b.String()
}

// tryImport dépose des fichiers puis installe la partie n° pick (la plus récente si 0).
func tryImport(t *testing.T, id string, files map[string]string) (*Game, *GameConfig, []saveFound, error) {
	t.Helper()
	g := findGame(id)
	c := defaultConfig(g)
	c.EULA = true
	if g.TokenNeeded {
		c.Token = "cle"
	}
	drop := importDir(g)
	_ = os.RemoveAll(drop)
	for n, v := range files {
		if err := writeFile(filepath.Join(drop, filepath.FromSlash(n)), []byte(v)); err != nil {
			t.Fatal(err)
		}
	}
	work := importWork(g)
	tree, err := gather(drop, work)
	if err != nil {
		return g, c, nil, err
	}
	l, err := findSaves(g, c, tree)
	if err != nil {
		return g, c, nil, err
	}
	return g, c, l, l[0].apply(g, c, work)
}

func hasFilesIn(t *testing.T, root string, want map[string]string) {
	t.Helper()
	for p, v := range want {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil || string(b) != v {
			t.Errorf("%s : %q %v, attendu %q", p, b, err, v)
		}
	}
}

func hasNot(t *testing.T, root string, l ...string) {
	t.Helper()
	for _, p := range l {
		if fileExists(filepath.Join(root, filepath.FromSlash(p))) {
			t.Errorf("%s ne devrait pas exister", p)
		}
	}
}

const wid = "EC10598E83A14ED04D9C44CBFBF3F4B1"

func TestImportWindrose(t *testing.T) {
	useTemp(t)
	latest := zipBytes(t, map[string]string{"WorldDescription.json": `{"WorldDescription":{"IslandId":"` + wid + `","WorldName":"Tortuga"}}`})
	zipName := wid + "_0.10.0_Latest.zip"
	other := "AC10598E83A14ED04D9C44CBFBF3F4B1"
	worlds := "R5/Saved/SaveProfiles/Default/RocksDB_v2_Backups/Worlds/"
	for _, prefix := range []string{"SaveProfiles/7656/RocksDB_v2_Backups/Worlds/" + wid + "/", "RocksDB_v2_Backups/0.10.0/Worlds/" + wid + "/", wid + "/", ""} {
		g, c, l, err := tryImport(t, "windrose", map[string]string{prefix + zipName: latest})
		if err != nil {
			t.Fatal(prefix, err)
		}
		if !strings.Contains(l[0].Label, "Tortuga") {
			t.Error(l[0].Label)
		}
		hasFilesIn(t, g.dir(), map[string]string{worlds + wid + "/" + zipName: latest}) // jamais décompressé
		desc := read(t, filepath.Join(g.dir(), "R5", "ServerDescription.json"))
		if !strings.Contains(desc, `"WorldIslandId": "`+wid+`"`) || !strings.Contains(desc, `"MaxPlayerCount": 4`) {
			t.Error(desc)
		}
		if err := writeGameFiles(g, c); err != nil || !strings.Contains(read(t, filepath.Join(g.dir(), "R5", "ServerDescription.json")), wid) {
			t.Error("monde oublié au démarrage suivant", err)
		}
	}
	for name, f := range map[string]map[string]string{
		"RocksDB_v2 seul": {"RocksDB_v2/0.10.0/Worlds/" + wid + "/CURRENT": "x"},
		"dossier renommé": {other + "/" + zipName: latest},
		"rien":            {"photo.png": "x"},
	} {
		if _, _, _, err := tryImport(t, "windrose", f); err == nil {
			t.Error("accepté :", name)
		}
	}
}

func TestImportGames(t *testing.T) {
	pal := "2E85FD38BAA792EB1D4C09386F3A3CDA"
	sys := "LinuxServer"
	if runtime.GOOS == "windows" {
		sys = "WindowsServer"
	}
	for _, tc := range []struct {
		id        string
		old, drop map[string]string
		want      map[string]string
		gone      []string
		check     func(*Game, *GameConfig) bool
	}{
		{"ark", map[string]string{"ShooterGame/Saved/SavedArks/Aberration_WP/vieux.arktribe": "v"},
			map[string]string{"Aberration_WP/Aberration_WP.ark": "m", "Aberration_WP/Aberration_WP_01.02.2026_10.00.00.ark": "s", "Aberration_WP/1.arktribe": "t"},
			map[string]string{"ShooterGame/Saved/SavedArks/Aberration_WP/Aberration_WP.ark": "m", "ShooterGame/Saved/SavedArks/Aberration_WP/1.arktribe": "t"},
			[]string{"ShooterGame/Saved/SavedArks/Aberration_WP/vieux.arktribe", "ShooterGame/Saved/SavedArks/Aberration_WP/Aberration_WP_01.02.2026_10.00.00.ark"},
			func(_ *Game, c *GameConfig) bool { return c.World == "Aberration_WP" }},
		{"minecraft", map[string]string{"world/region/vieux.mca": "v"},
			map[string]string{"Mon Île!/level.dat": "n", "Mon Île!/region/a.mca": "a", "Mon Île!/datapacks/p.zip": "pack", "Mon Île!_nether/level.dat": "x", "Mon Île!_nether/DIM-1/region/b.mca": "b"},
			map[string]string{"world/level.dat": "n", "world/region/a.mca": "a", "world/datapacks/p.zip": "pack", "world/DIM-1/region/b.mca": "b"}, []string{"world/region/vieux.mca"}, nil},
		{"palworld", nil,
			map[string]string{"123/" + pal + "/Level.sav": "l", "123/" + pal + "/WorldOption.sav": "o", "123/" + pal + "/Players/1.sav": "p", "123/" + pal + "/backup/world/x/Level.sav": "b"},
			map[string]string{"Pal/Saved/SaveGames/0/" + pal + "/Level.sav": "l", "Pal/Saved/SaveGames/0/" + pal + "/Players/1.sav": "p"},
			[]string{"Pal/Saved/SaveGames/0/" + pal + "/WorldOption.sav", "Pal/Saved/SaveGames/0/" + pal + "/backup"},
			func(g *Game, _ *GameConfig) bool {
				return strings.Contains(read(t, filepath.Join(g.dir(), "Pal", "Saved", "Config", sys, "GameUserSettings.ini")), "DedicatedServerName="+pal)
			}},
		{"rust", map[string]string{"server/luncher/proceduralmap.3500.1.247.sav": "v", "server/luncher/player.states.247.db": "v"},
			map[string]string{"vieux/proceduralmap.4500.702380609.247.sav": "s", "vieux/proceduralmap.4500.702380609.247.map": "m", "vieux/player.states.247.db": "p", "vieux/cfg/users.cfg": "u", "vieux/cfg/server.cfg": "non"},
			map[string]string{"server/luncher/proceduralmap.4500.702380609.247.sav": "s", "server/luncher/player.states.247.db": "p", "server/luncher/cfg/users.cfg": "u"},
			[]string{"server/luncher/proceduralmap.3500.1.247.sav", "server/luncher/cfg/server.cfg"},
			func(_ *Game, c *GameConfig) bool { return c.WorldSize == 4500 && c.Seed == 702380609 }},
		{"valheim", map[string]string{"sauvegardes/worlds_local/Midgard/_main.9.db2": "v"},
			map[string]string{"worlds_local/Midgard.db": "d", "worlds_local/Midgard.fwl": "f", "worlds_local/Midgard_backup_20260909-134827.db": "b"},
			map[string]string{"sauvegardes/worlds_local/Midgard.db": "d", "sauvegardes/worlds_local/Midgard.fwl": "f"}, []string{"sauvegardes/worlds_local/Midgard"},
			func(_ *Game, c *GameConfig) bool { return c.World == "Midgard" }},
		{"valheim", nil, map[string]string{"L'été/_main.1.db2": "d", "L'été/a.chunk": "c", "L'été_backup_auto-20260912/_main.1.db2": "b"},
			map[string]string{"sauvegardes/worlds_local/L'été/_main.1.db2": "d", "sauvegardes/worlds_local/L'été/a.chunk": "c"}, nil,
			func(_ *Game, c *GameConfig) bool { return c.World == "L'été" }},
		{"enshrouded", map[string]string{"savegame/world0.ksd": "v", "savegame/backup/world0.ksd.backup-0": "v"},
			map[string]string{"default/world1.ksd": "deux", "default/characters": "c"}, map[string]string{"savegame/world0.ksd": "deux"}, []string{"savegame/backup", "savegame/characters"}, nil},
		{"enshrouded", map[string]string{"savegame/world0.ksd": "v"},
			map[string]string{"3bd85c7d": "ancien", "3bd85c7d-4": "récent", "3bd85c7d-index": `{"latest":4}`, "characters": "c"},
			map[string]string{"savegame/3ad85aea": "récent", "savegame/3ad85aea-4": "récent", "savegame/3ad85aea-index": `{"latest":4}`}, []string{"savegame/world0.ksd"}, nil},
		{"hytale", map[string]string{"Server/universe/vieux": "v"}, map[string]string{"Monde/universe/worlds/default/config.json": "{}", "Monde/universe/players/1.json": "p"},
			map[string]string{"Server/universe/worlds/default/config.json": "{}", "Server/universe/players/1.json": "p"}, []string{"Server/universe/vieux"}, nil},
		{"conan", map[string]string{"ConanSandbox/Saved/game_0.db-wal": "v"}, map[string]string{"Saved/game_0.db": "g", "Saved/game_0_backup_1.db": "b"},
			map[string]string{"ConanSandbox/Saved/game_0.db": "g"}, []string{"ConanSandbox/Saved/game_0.db-wal"}, nil},
		{"sonsforest", nil, map[string]string{"Multiplayer/0123456789/SaveData.zip": "z", "MultiplayerClient/0000000009/SaveData.zip": "c"},
			map[string]string{"donnees/Saves/DedicatedServer/Multiplayer/0000000001/SaveData.zip": "z"}, nil,
			func(g *Game, _ *GameConfig) bool {
				return strings.Contains(read(t, g.data("dedicatedserver.cfg")), `"SaveMode": "Continue"`)
			}},
		{"sonsforest", map[string]string{"donnees/Saves/0000000002/SaveData.zip": "v"}, map[string]string{"GameStateSaveData.json": "z"},
			map[string]string{"donnees/Saves/0000000002/GameStateSaveData.json": "z"}, []string{"donnees/Saves/0000000002/SaveData.zip"},
			func(g *Game, _ *GameConfig) bool {
				return strings.Contains(read(t, g.data("dedicatedserver.cfg")), `"SaveSlot": 2`)
			}},
		{"forest", nil, map[string]string{"Slot3/__RESUME__": "r", "Slot3/info": "i"},
			map[string]string{"sauvegardes/Multiplayer/Slot1/__RESUME__": "r", "sauvegardes/Multiplayer/Slot1/info": "i"}, nil,
			func(g *Game, c *GameConfig) bool {
				_ = writeGameFiles(g, c)
				s := read(t, forestConfig(g))
				return strings.Contains(s, "initType Continue") && strings.Contains(s, "slot 1\n")
			}},
		{"icarus", nil, map[string]string{"Prospects/Mon Monde.json": `{"ProspectInfo":{}}`, "Prospects/Mon Monde.json.bak": "b", "autre.json": "{}"},
			map[string]string{"donnees/Saved/PlayerData/DedicatedServer/Prospects/Mon Monde.json": `{"ProspectInfo":{}}`}, nil,
			func(g *Game, _ *GameConfig) bool {
				s := read(t, g.data("Saved", "Config", "WindowsServer", "ServerSettings.ini"))
				return strings.Contains(s, "LoadProspect=Mon Monde") && strings.Contains(s, "ResumeProspect=True")
			}},
		{"7days", nil, map[string]string{"Saves/Vallée Rouge/Base/main.ttw": "m", "Saves/Vallée Rouge/Base/Region/r.7rg": "r", "GeneratedWorlds/Vallée Rouge/map_info.xml": "x"},
			map[string]string{"donnees/Saves/Vallée Rouge/Base/Region/r.7rg": "r", "donnees/GeneratedWorlds/Vallée Rouge/map_info.xml": "x"}, nil,
			func(g *Game, c *GameConfig) bool {
				_ = writeFile(filepath.Join(g.dir(), "serverconfig.xml"), []byte(`<ServerSettings><property name="GameWorld" value="a"/><property name="GameName" value="My Game"/></ServerSettings>`))
				_ = writeGameFiles(g, c)
				s := read(t, filepath.Join(g.dir(), sevenConfig))
				return strings.Contains(s, `"GameName" value="Base"`) && strings.Contains(s, `"GameWorld" value="Vallée Rouge"`)
			}},
		{"fivem", map[string]string{"donnees/resources/[system]/chat/x": "base"},
			map[string]string{"server-data/resources/[local]/voiture/fxmanifest.lua": "f", "server-data/server.cfg": "ensure voiture\nsv_licenseKey vieille\n"},
			map[string]string{"donnees/resources/[local]/voiture/fxmanifest.lua": "f", "donnees/resources/[system]/chat/x": "base"}, nil,
			func(g *Game, _ *GameConfig) bool {
				s := read(t, g.data("server.cfg"))
				return strings.Contains(s, "ensure voiture") && strings.Contains(s, `sv_licenseKey "cle"`)
			}},
		{"nightingale", map[string]string{"NWX/Saved/Offline/DedicatedServer/Deploy/vieux": "v"}, map[string]string{"Offline/DedicatedServer/Deploy/a": "a"},
			map[string]string{"NWX/Saved/Offline/DedicatedServer/Deploy/a": "a"}, []string{"NWX/Saved/Offline/DedicatedServer/Deploy/vieux"}, nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			useTemp(t)
			g := findGame(tc.id)
			for p, v := range tc.old {
				_ = writeFile(filepath.Join(g.dir(), filepath.FromSlash(p)), []byte(v))
			}
			g, c, _, err := tryImport(t, tc.id, tc.drop)
			if err != nil {
				t.Fatal(err)
			}
			hasFilesIn(t, g.dir(), tc.want)
			hasNot(t, g.dir(), tc.gone...)
			if tc.check != nil && !tc.check(g, c) {
				t.Error("réglages incorrects")
			}
			if s, err := loadConfig(g); err != nil || s.World != c.World {
				t.Error("configuration non enregistrée", err)
			}
		})
	}
}

func TestImportOutsideGameDir(t *testing.T) {
	useTemp(t)
	if _, _, _, err := tryImport(t, "fs25", map[string]string{"savegame7/careerSavegame.xml": "c"}); runtime.GOOS != "windows" {
		if err != nil {
			t.Fatal(err)
		}
		hasFilesIn(t, fsProfile(), map[string]string{"savegame1/careerSavegame.xml": "c"})
	}
	if _, _, _, err := tryImport(t, "ets2", map[string]string{"server_packages.sii": "s", "server_packages.dat": "d", "x": "x"}); err != nil {
		t.Fatal(err)
	}
	hasFilesIn(t, ets2Drop(), map[string]string{"server_packages.sii": "s", "server_packages.dat": "d"})
	hasNot(t, ets2Drop(), "x")
}

func TestImportRefused(t *testing.T) {
	useTemp(t)
	for _, tc := range []struct{ id, want, file string }{
		{"conan", "ancien Conan", "game.db"},
		{"palworld", "Game Pass", "wgs/containers.index"},
		{"valheim", ".fwl", "Midgard.db"},
		{"valheim", "dossier du monde", "_main.1.db2"},
		{"7days", "GeneratedWorlds", "Saves/Carte/Base/main.ttw"},
		{"7days", "tout le dossier", "Base/main.ttw"},
		{"nightingale", "ne se copie pas", "Offline/x"},
		{"ets2", "server_packages.dat", "server_packages.sii"},
		{"minecraft", "Bedrock", "m/db/CURRENT"},
		{"ark", "ARK", "TheIsland.ark"},
		{"enshrouded", "pas terminé", "world0.ksd.filepart"},
		{"enshrouded", ".rar ou en .zip", "monde.7z"},
	} {
		files := map[string]string{tc.file: "x"}
		if tc.id == "minecraft" {
			files["m/level.dat"] = "x"
		}
		if _, _, _, err := tryImport(t, tc.id, files); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %s : %v", tc.id, tc.file, err)
		}
	}
	for _, g := range games {
		if len(saveHelp[g.ID]) == 0 {
			t.Error(g.ID, "sans explication")
		}
	}
}

// Une archive RAR 5 créée par WinRAR/rar : un dossier « Ma partie » et deux fichiers.
const rarSample = "UmFyIRoHAQAzkrXlCgEFBgAFAQGAgAAN4pCLKAICggAGggCkgwKgU+xqxPLH9oAAARJNYSBwYXJ0aWUvw6kuY2h1bmtiCmEcN5IrAgKCAAaCAKSDAqBT7GoHoerdgAABFU1hIHBhcnRpZS9fbWFpbi4xLmRiMmEKqCKMVSECAwsAAQDtgwGAAAEJTWEgcGFydGllCgMTkpMqa6oeuB4dd1ZRAwUEAA=="

func TestImportArchives(t *testing.T) {
	useTemp(t)
	rar, err := base64.StdEncoding.DecodeString(rarSample)
	if err != nil {
		t.Fatal(err)
	}
	inZip := zipBytes(t, map[string]string{"sauvegarde.rar": string(rar)})
	for name, data := range map[string]string{"envoi.rar": string(rar), "envoi.zip": inZip} {
		g, c, l, err := tryImport(t, "valheim", map[string]string{name: data})
		if err != nil {
			t.Fatal(name, err)
		}
		hasFilesIn(t, g.dir(), map[string]string{"sauvegardes/worlds_local/Ma partie/_main.1.db2": "a\n", "sauvegardes/worlds_local/Ma partie/é.chunk": "b\n"})
		if c.World != "Ma partie" || time.Since(l[0].Time) < time.Second {
			t.Error(c.World, l[0].Time)
		}
	}
	// une archive qui ne contient que des fichiers donne son nom au monde
	flat := zipBytes(t, map[string]string{"_main.1.db2": "a"})
	if _, c, _, err := tryImport(t, "valheim", map[string]string{"Asgard.zip": flat}); err != nil || c.World != "Asgard" {
		t.Error(c.World, err)
	}
	// chemin qui sort du dossier
	if _, _, _, err := tryImport(t, "valheim", map[string]string{"x.zip": zipBytes(t, map[string]string{"../../mal": "x"})}); err == nil {
		t.Error("chemin dangereux accepté")
	}
	if _, _, _, err := tryImport(t, "valheim", map[string]string{"x.rar": string(rar[:len(rar)/2])}); err == nil {
		t.Error("archive coupée acceptée")
	}
}

// Un échec en cours de route remet l'ancienne partie en place.
func TestImportRollback(t *testing.T) {
	useTemp(t)
	g := findGame("enshrouded")
	c := defaultConfig(g)
	src := filepath.Join(t.TempDir(), "n")
	_ = os.WriteFile(src, []byte("nouveau"), 0o600)
	dst := filepath.Join(g.dir(), "savegame")
	_ = writeFile(filepath.Join(dst, "world0.ksd"), []byte("ancien"))
	name := c.Name
	s := saveFound{Remove: []string{dst}, Copy: []copyOp{{src, filepath.Join(dst, "world0.ksd")}},
		Set: func(c *GameConfig) error { c.Name = "x"; return os.ErrInvalid }}
	if err := s.apply(g, c, importWork(g)); err == nil {
		t.Fatal("erreur attendue")
	}
	if hasFilesIn(t, dst, map[string]string{"world0.ksd": "ancien"}); c.Name != name {
		t.Error("réglages non rétablis")
	}
}
