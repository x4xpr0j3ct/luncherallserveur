package main

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMenuKeysAndSize(t *testing.T) {
	var items []menuItem
	for i := 1; i <= 17; i++ {
		items = append(items, menuItem{key: itoa(i), label: "Jeu " + itoa(i), status: "non installé"})
	}
	items = append(items, menuItem{key: "D", label: strings.Repeat("très long ", 20)})
	m := &menuSpec{title: "SERVEURS", hint: "Sélectionnez un jeu", back: "Q", quit: "Quitter", info: []string{"  machine"}}
	st := &menuState{}
	press := func(code int, r rune) string { return st.press(m, items, keyPress{code, r}) }
	press(keyChar, '1')
	press(keyChar, '2')
	if got := press(keyEnter, 0); got != "12" {
		t.Error("1 puis 2 :", got)
	}
	press(keyDown, 0)
	if got := press(keyEnter, 0); got != "13" {
		t.Error("flèche :", got)
	}
	press(keyHome, 0)
	press(keyUp, 0)
	if press(keyEnter, 0) != "D" || press(keyChar, 'd') != "D" || press(keyChar, 'q') != "Q" || press(keyBack, 0) != "Q" {
		t.Error("lettres")
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;?]*[a-zA-Z]")
	for _, size := range [][2]int{{80, 24}, {120, 30}, {200, 50}, {62, 23}, {40, 14}} {
		for sel := range items {
			st.sel = sel
			lines, _ := st.render(m, items, size[0], size[1], sel)
			if len(lines) > size[1] {
				t.Fatalf("%v : %d lignes", size, len(lines))
			}
			shown := false
			for _, l := range lines {
				plain := ansi.ReplaceAllString(l, "")
				if utf8.RuneCountInString(plain) >= size[0] {
					t.Fatalf("%v : ligne trop large : %q", size, plain)
				}
				shown = shown || strings.Contains(plain, "❯")
			}
			if !shown {
				t.Fatalf("%v : sélection invisible (%d)", size, sel)
			}
		}
	}
}
