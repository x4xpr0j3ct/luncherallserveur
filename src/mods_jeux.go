package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// moreMods : jeux dont les mods viennent d'autres sites que ceux de mods.go.
func moreMods(g *Game) bool { return g.Num > 8 || g.ID == "enshrouded" }

// Mods d'Enshrouded et des jeux 9 à 17 : à déposer à la main, sauf l'ordre de chargement de
// Conan Exiles, tenu à jour par conanMods.

func moreModsHelp(g *Game) []string {
	in := func(parts ...string) string { return "   " + filepath.Join(append([]string{g.dir()}, parts...)...) }
	const links = "   Liens : https://github.com/x4xpr0j3ct/luncherallserveur#mods-curseforge"
	l := []string{}
	switch g.ID {
	case "enshrouded":
		l = []string{"1. Arrêtez le serveur et prenez « Kiln server pack » sur", "   https://www.nexusmods.com/enshrouded/mods/301",
			"2. Décompressez-le à côté de enshrouded_server.exe, dans", in(),
			"3. Déposez les mods (.kiln ou dossier) dans", in("kiln", "mods"), "4. Démarrez le serveur",
			"Mods ShroudForge : décompressez ShroudForge au même endroit, puis", "déposez les mods dans", in("mods"),
			"   https://github.com/bonsaibauer/shroudforge/releases/latest"}
	case "conan":
		l = []string{"1. Abonnez-vous au mod (version Enhanced) sur Steam, depuis votre PC",
			"2. Copiez le fichier .pak de steamapps/workshop/content/440900/ID vers", in("ConanSandbox", "Mods"),
			"3. Redémarrez le serveur. Chaque joueur doit avoir les mêmes mods."}
	case "sonsforest":
		l = []string{"1. Arrêtez le serveur et décompressez RedLoader dans", in(),
			"   https://github.com/ToniMacaroni/RedLoader/releases",
			"2. Prenez les mods sur https://sotf-mods.com et déposez-les dans", in("Mods"), "3. Démarrez le serveur"}
		if runtime.GOOS != "windows" {
			l = append(l, "Attention : sous Linux, RedLoader récent peut bloquer le démarrage.")
		}
	case "forest":
		if runtime.GOOS != "windows" {
			return []string{"Les mods de The Forest demandent ModAPI, un programme pour Windows.", "Ils ne sont pas prévus sur ce serveur Linux.", links}
		}
		l = []string{"1. Arrêtez le serveur et prenez ModAPI et les mods sur",
			"   https://modapi.survivetheforest.net/game/TheForestDedicatedServer/",
			"2. Dans ModAPI, choisissez ce dossier puis installez les mods :", in(), "3. Démarrez le serveur"}
	case "icarus":
		l = []string{"1. Réunissez les mods avec Icarus Mod Manager, sur votre PC",
			"   https://github.com/Jimk72/Icarus_Software", "2. Copiez le fichier .pak obtenu dans",
			in("Icarus", "Content", "Paks", "mods"), "3. Redémarrez le serveur. Chaque joueur doit avoir le même fichier."}
	case "7days":
		l = []string{"1. Arrêtez le serveur et prenez le mod (version V3) sur", "   https://7daystodiemods.com",
			"2. Déposez le dossier qui contient ModInfo.xml dans", in("Mods"), "3. Démarrez le serveur"}
	case "fivem":
		l = []string{"1. Prenez la dernière version (Releases) sur la page GitHub", "2. Déposez son dossier dans", "   " + g.data("resources"),
			"3. Ajoutez « ensure nom-du-dossier » à la fin de", "   " + g.data("server.cfg"), "4. Redémarrez le serveur",
			"ESX, QBCore et Qbox demandent aussi une base MySQL ou MariaDB."}
	case "ets2":
		l = []string{"1. Activez les mods du Workshop dans votre profil, sur votre PC", "2. Refaites export_server_packages et déposez les deux fichiers dans",
			"   " + ets2Drop(), "3. Redémarrez le serveur"}
	case "nightingale":
		l = []string{"Mods non pris en charge par le studio. Suivez leur page sur", "   https://www.nexusmods.com/games/nightingale/mods"}
	case "windrose":
		l = []string{"1. Arrêtez le serveur et prenez le mod sur", "   https://www.nexusmods.com/games/windrose",
			"2. Déposez les fichiers .pak, .ucas et .utoc dans", in("R5", "Content", "Paks", "~mods"), "3. Démarrez le serveur"}
	}
	return append(l, links)
}

// conanMods met modlist.txt en accord avec les fichiers .pak présents, sans changer
// l'ordre choisi par l'utilisateur. Retour : la liste existe.
func conanMods(g *Game) (bool, error) {
	dir := filepath.Join(g.dir(), "ConanSandbox", "Mods")
	list := filepath.Join(dir, "modlist.txt")
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	var paks []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".pak") {
			paks = append(paks, e.Name())
		}
	}
	b, err := os.ReadFile(list)
	if os.IsNotExist(err) && len(paks) == 0 {
		return false, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		name := strings.TrimPrefix(strings.TrimSpace(l), "*")
		if i := slices.Index(paks, name); i >= 0 {
			out, paks = append(out, "*"+name), slices.Delete(paks, i, i+1)
		} else if strings.ContainsAny(name, `/\`) { // chemin choisi à la main
			out = append(out, "*"+name)
		}
	}
	for _, p := range paks {
		out = append(out, "*"+p)
	}
	text := ""
	if len(out) > 0 {
		text = strings.Join(out, "\n") + "\n"
	}
	if text == string(b) {
		return true, nil
	}
	return true, writeFile(list, []byte(text))
}

// modOverrides : réglage demandé par Proton pour charger les chargeurs de mods
// d'Enshrouded (Kiln, ShroudForge, Shared XP) déposés à côté du serveur.
func modOverrides(dir string) string {
	entries, _ := os.ReadDir(dir)
	var on []string
	for _, e := range entries {
		n := strings.ToLower(e.Name())
		if slices.Contains([]string{"dinput8.dll", "dbghelp.dll", "powrprof.dll", "winmm.dll"}, n) {
			on = append(on, strings.TrimSuffix(n, ".dll"))
		}
	}
	if len(on) == 0 {
		return ""
	}
	slices.Sort(on)
	return "WINEDLLOVERRIDES=" + strings.Join(on, ",") + "=n,b"
}
