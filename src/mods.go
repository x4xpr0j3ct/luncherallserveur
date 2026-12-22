package main

import (
	_ "embed"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Mods CurseForge. ARK télécharge lui-même les mods à partir de leur numéro.
// Pour Hytale, CurseForge exige un compte : la liste donne les numéros et le
// dossier où déposer les fichiers.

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

func hytaleModsDir(g *Game) string { return filepath.Join(g.dir(), "Server", "mods") }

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
		return nil
	}
	if g.ID != "ark" {
		return fmt.Errorf("mods à télécharger sur CurseForge, puis à déposer dans %s", hytaleModsDir(g))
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
			fmt.Println("   1. Cherchez le nom du mod sur https://www.curseforge.com/hytale")
			fmt.Println("   2. Déposez le fichier téléchargé dans " + hytaleModsDir(g))
			fmt.Println("   3. Redémarrez le serveur")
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
