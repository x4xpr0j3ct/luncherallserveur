package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Mods CurseForge. ARK télécharge lui-même les mods à partir de leur numéro.
// Pour Hytale et Palworld, les fichiers se téléchargent sur CurseForge : la liste
// donne les numéros et le dossier où les déposer.

//go:embed mods.tsv
var modsTSV string

// Mod : une ligne de la liste (jeu, catégorie, ID, nom, utilité).
type Mod struct {
	Cat        string
	ID         int
	Name, Desc string
}

func modList(g *Game) (l []Mod) {
	for _, line := range strings.Split(modsTSV, "\n") {
		if f := strings.Split(strings.TrimRight(line, "\r"), "\t"); len(f) == 5 && f[0] == g.ID {
			id, _ := strconv.Atoi(f[2])
			l = append(l, Mod{f[1], id, f[3], f[4]})
		}
	}
	return
}

func modsArg(c *GameConfig) []string {
	if len(c.Mods) == 0 || strings.Contains(c.ExtraArgs, "-mods=") {
		return nil
	}
	ids := make([]string, len(c.Mods))
	for i, m := range c.Mods {
		ids[i] = itoa(m)
	}
	return []string{"-mods=" + strings.Join(ids, ",")}
}

// modsHelp explique où déposer les fichiers des mods.
func modsHelp(g *Game) []string {
	if g.ID == "hytale" {
		return []string{
			"1. Cherchez le nom du mod sur https://www.curseforge.com/hytale",
			"2. Déposez le fichier téléchargé dans " + filepath.Join(g.dir(), "Server", "mods"),
			"3. Redémarrez le serveur",
		}
	}
	if g.ID == "minecraft" {
		return []string{
			"1. Prenez sur https://www.curseforge.com/minecraft le fichier du mod",
			"   pour Fabric et pour la même version de Minecraft que le serveur",
			"2. Déposez le fichier .jar dans " + filepath.Join(g.dir(), "mods"),
			"3. Redémarrez le serveur",
		}
	}
	if runtime.GOOS != "windows" {
		return []string{
			"Les mods serveur de Palworld ne marchent que sous Windows Server",
			"(limite officielle du jeu). Ce serveur Linux ne peut pas les charger.",
		}
	}
	w := filepath.Join(g.dir(), "Pal", "Binaries", "Win64")
	return []string{
		"1. Arrêtez le serveur (choix 2) et téléchargez le mod sur",
		"   https://www.curseforge.com/palworld",
		"2. Fichiers .pak : à déposer dans",
		"   " + filepath.Join(g.dir(), "Pal", "Content", "Paks", "~mods"),
		"3. Mods UE4SS : installez d'abord UE4SS (version Palworld) dans",
		"   " + w,
		"   https://github.com/Okaetsu/RE-UE4SS/releases",
		"   puis déposez le dossier du mod dans " + filepath.Join(w, "ue4ss", "Mods"),
		"4. Démarrez le serveur",
	}
}

func printMods(g *Game, c *GameConfig) {
	cat, known := "", map[int]bool{}
	for _, m := range modList(g) {
		known[m.ID] = true
		if m.Cat != cat {
			cat = m.Cat
			fmt.Println(col(cTitle, "\n   "+cat))
		}
		mark := "   "
		if slices.Contains(c.Mods, m.ID) {
			mark = col(cOK, " ✔ ")
		}
		name := m.Name
		if r := []rune(name); len(r) > 28 {
			name = string(r[:27]) + "…"
		}
		fmt.Printf("  %s%s %s%s\n", mark, col(cNum, pad(itoa(m.ID), 8)), pad(name, 29), col(cDim, m.Desc))
	}
	for i, id := range c.Mods {
		if !known[id] {
			if i == 0 || cat != "" {
				cat = ""
				fmt.Println(col(cTitle, "\n   Ajoutés par vous"))
			}
			fmt.Printf("  %s%s\n", col(cOK, " ✔ "), col(cNum, itoa(id)))
		}
	}
	fmt.Println()
}

// changeMods ajoute (ou retire) des numéros ; sans sens imposé, il inverse chaque choix.
func changeMods(g *Game, how string, words []string) error {
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	for _, w := range words {
		id, err := strconv.Atoi(w)
		if err != nil || id < 1 {
			return fmt.Errorf("numéro de mod invalide : %s", w)
		}
		i := slices.Index(c.Mods, id)
		switch {
		case i < 0 && how != "retirer":
			c.Mods = append(c.Mods, id)
		case i >= 0 && how != "ajouter":
			c.Mods = slices.Delete(c.Mods, i, i+1)
		}
	}
	return saveConfig(g, c)
}

func modsCommand(g *Game, args []string) error {
	if len(modList(g)) == 0 {
		return errors.New("pas de liste de mods CurseForge pour ce jeu")
	}
	if len(args) == 0 {
		c, err := loadConfig(g)
		if err != nil { // jeu pas encore installé : la liste reste consultable
			c = defaultConfig(g)
		}
		printMods(g, c)
		if g.ID != "ark" {
			fabricStatus(g, c)
			for _, l := range modsHelp(g) {
				fmt.Println("   " + l)
			}
		}
		return nil
	}
	if g.ID == "minecraft" && len(args) == 1 && (args[0] == "activer" || args[0] == "desactiver") {
		return setFabric(g, args[0] == "activer")
	}
	if g.ID != "ark" {
		return fmt.Errorf("ajout par numéro possible pour ARK seulement ; mode d'emploi : luncher mods %s", g.ID)
	}
	if err := needInstalled(g); err != nil {
		return err
	}
	if (args[0] != "ajouter" && args[0] != "retirer") || len(args) == 1 {
		return errors.New("syntaxe : luncher mods ark ajouter|retirer ID [ID...]")
	}
	if err := changeMods(g, args[0], args[1:]); err != nil {
		return err
	}
	ok("Enregistré. Pour appliquer : luncher redemarrer ark")
	return nil
}

func fabricStatus(g *Game, c *GameConfig) {
	if g.ID != "minecraft" {
		return
	}
	if c.Fabric {
		ok("Fabric activé, Minecraft %s", c.Version)
	} else {
		fmt.Println("   Fabric n'est pas activé : le serveur officiel ne charge aucun mod.")
	}
}

// setFabric active ou coupe Fabric ; le superviseur réinstalle le serveur au démarrage suivant.
func setFabric(g *Game, on bool) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	if on {
		if err := pinMinecraft(context.Background(), g, c); err != nil {
			return err
		}
	}
	c.Fabric = on
	if err := saveConfig(g, c); err != nil {
		return err
	}
	if on {
		ok("Fabric activé. Minecraft reste en version %s : les mods en dépendent.", c.Version)
	} else {
		ok("Fabric coupé, les fichiers des mods sont gardés.")
	}
	if serviceActive(g) {
		return doControl(g, "restart")
	}
	return nil
}

func modsMenu(g *Game) error {
	changed := false
	for {
		header(g.Name + " · Mods CurseForge")
		c, err := loadConfig(g)
		if err != nil {
			return err
		}
		printMods(g, c)
		if g.ID != "ark" {
			fabricStatus(g, c)
			for _, l := range modsHelp(g) {
				fmt.Println("   " + l)
			}
			if g.ID == "minecraft" && !c.Fabric {
				fmt.Println()
				if confirm("Activer Fabric pour pouvoir mettre des mods ?") {
					return setFabric(g, true)
				}
			}
			return nil
		}
		fmt.Println(col(cDim, "   Tapez un ou plusieurs ID pour ajouter ou retirer (même hors liste), 0 pour finir."))
		fmt.Println(col(cDim, "   Retirer un mod supprime ses objets et créatures du monde."))
		words := strings.FieldsFunc(ask("ID :"), func(r rune) bool { return r == ' ' || r == ',' })
		if len(words) == 0 || words[0] == "0" {
			break
		}
		if err := changeMods(g, "", words); err != nil {
			bad(err)
			pause()
			continue
		}
		changed = true
	}
	if changed && serviceActive(g) && confirm("Redémarrer le serveur pour appliquer les mods ?") {
		return doControl(g, "restart")
	}
	return nil
}
