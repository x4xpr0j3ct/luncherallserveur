package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCatalogue(t *testing.T) {
	for id, min := range map[string]int{"ark": 4500, "minecraft": 30000, "rust": 1400, "valheim": 6000, "conan": 5000, "sonsforest": 200, "forest": 100, "ets2": 10000, "palworld": 50, "hytale": 50, "windrose": 5} {
		l := catalogue()[id]
		if len(l) < min {
			t.Errorf("%s : %d mods seulement", id, len(l))
		}
		seen := map[string]bool{}
		for _, m := range l {
			if seen[m.ID] || m.ID == "" || m.Name == "" || !strings.HasPrefix(m.URL, "https://") {
				t.Fatalf("%s : ligne incorrecte ou en double : %+v", id, m)
			}
			seen[m.ID] = true
			// Ces identifiants sont recopiés tels quels dans « ajouter ».
			if (id == "ark" && !regexp.MustCompile(`^\d+$`).MatchString(m.ID)) || (id == "valheim" && !reThunder.MatchString(m.ID)) {
				t.Fatalf("%s : identifiant %q", id, m.ID)
			}
		}
		if _, err := os.Stat("../docs/mods/" + id + ".md"); err != nil {
			t.Error(err)
		}
	}
	ark := findGame("ark")
	if l := searchMods(ark, []string{"SPYGLASS", "super"}); len(l) == 0 || l[0].ID != "929420" {
		t.Error(l)
	}
	if l := searchMods(ark, []string{"929420"}); len(l) != 1 {
		t.Error(l)
	}
	if printSearch(ark, nil) == nil || printSearch(findGame("fs25"), []string{"x"}) == nil || searchAsked(ark, "929420") {
		t.Error("recherche acceptée à tort")
	}
	// Chaque mod ARK conseillé doit être dans le catalogue.
	for _, m := range modList(ark) {
		if len(searchMods(ark, []string{itoa(m.ID)})) == 0 {
			t.Error("absent :", m.ID, m.Name)
		}
	}
}
