package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Catalogue complet des mods (docs/mods) : jeu, identifiant, nom, description et
// lien, du plus populaire au moins populaire. mods.tsv reste la sélection en français.

//go:embed catalogue.tsv.gz
var catalogueGz []byte

type catMod struct{ ID, Name, Desc, URL string }

var catalogue = sync.OnceValue(func() map[string][]catMod {
	m := map[string][]catMod{}
	z, err := gzip.NewReader(bytes.NewReader(catalogueGz))
	if err != nil {
		return m
	}
	for s := bufio.NewScanner(z); s.Scan(); {
		if f := strings.Split(s.Text(), "\t"); len(f) == 5 {
			m[f[0]] = append(m[f[0]], catMod{f[1], f[2], f[3], f[4]})
		}
	}
	return m
})

// searchMods garde les mods qui contiennent tous les mots ; ceux qui les ont dans le nom d'abord.
func searchMods(g *Game, words []string) (found []catMod) {
	var other []catMod
	has := func(s string) bool {
		s = strings.ToLower(s)
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(s, strings.ToLower(w)) })
	}
	for _, m := range catalogue()[g.ID] {
		if has(m.ID + " " + m.Name) {
			found = append(found, m)
		} else if has(m.ID + " " + m.Name + " " + m.Desc) {
			other = append(other, m)
		}
	}
	return append(found, other...)
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func printSearch(g *Game, words []string) error {
	if len(catalogue()[g.ID]) == 0 {
		return fmt.Errorf("pas de catalogue pour %s ; la sélection : luncher mods %s", g.Name, g.ID)
	}
	if strings.TrimSpace(strings.Join(words, "")) == "" {
		return fmt.Errorf("syntaxe : luncher mods %s chercher MOT", g.ID)
	}
	l, limit := searchMods(g, words), 30
	if !hasKeyboard() { // Discord limite la longueur des messages
		limit = 12
	}
	fmt.Printf("\n   %s : %d mod(s) sur %d\n\n", strings.Join(words, " "), len(l), len(catalogue()[g.ID]))
	for i, m := range l {
		if i == limit {
			fmt.Println(col(cDim, fmt.Sprintf("   … et %d autres : ajoutez un mot pour préciser.", len(l)-limit)))
			break
		}
		// Ces jeux s'installent avec l'identifiant ; pour les autres, il faut la page du mod.
		if slices.Contains([]string{"ark", "rust", "valheim"}, g.ID) {
			fmt.Printf("   %s %s\n", col(cNum, pad(m.ID, 8)), cut(m.Name, 60))
			if m.Desc != "" {
				fmt.Println(col(cDim, "            "+cut(m.Desc, 66)))
			}
		} else {
			fmt.Printf("   %s\n%s\n", col(cNum, cut(m.Name, 72)), col(cDim, "      "+m.URL))
		}
	}
	fmt.Println()
	return nil
}

func searchHint(g *Game) {
	if n := len(catalogue()[g.ID]); n > 0 {
		fmt.Println(col(cDim, fmt.Sprintf("   Chercher parmi les %d mods du catalogue : tapez ? et un mot, ex. : ? map", n)))
	}
}

// searchAsked traite « ? mot » ; faux si ce n'est pas une recherche.
func searchAsked(g *Game, answer string) bool {
	q, yes := strings.CutPrefix(strings.TrimSpace(answer), "?")
	if !yes {
		return false
	}
	if err := printSearch(g, strings.Fields(q)); err != nil {
		bad(err)
	}
	pause()
	return true
}
