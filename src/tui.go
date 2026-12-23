package main

// Menu animé : grand logo en dégradé qui défile, flèches pour se déplacer,
// numéros et lettres toujours acceptés. Sans vrai terminal (installation
// automatique, NO_COLOR, LUNCHER_SIMPLE) ou avec une fenêtre trop petite,
// les menus restent en texte simple.

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	keyNone = iota
	keyUp
	keyDown
	keyPageUp
	keyPageDown
	keyHome
	keyEnd
	keyEnter
	keyBack
	keyChar
)

type keyPress struct {
	code int
	r    rune
}

type menuItem struct {
	key    string // numéro ou lettre à taper
	label  string
	status string // déjà coloré
}

type menuSpec struct {
	title string            // « SERVEURS », nom du jeu...
	hint  string            // « Sélectionnez un jeu »
	info  []string          // lignes affichées au-dessus de la liste (déjà colorées)
	items func() []menuItem // rappelée de temps en temps : les états changent
	back  string            // clé rendue par Échap ou Q
	quit  string            // libellé de Q dans l'aide : « Quitter » ou « Retour »
}

var logoGlyphs = map[rune][6]string{
	'L': {"██╗     ", "██║     ", "██║     ", "██║     ", "███████╗", "╚══════╝"},
	'U': {"██╗   ██╗", "██║   ██║", "██║   ██║", "██║   ██║", "╚██████╔╝", " ╚═════╝ "},
	'N': {"███╗   ██╗", "████╗  ██║", "██╔██╗ ██║", "██║╚██╗██║", "██║ ╚████║", "╚═╝  ╚═══╝"},
	'C': {" ██████╗", "██╔════╝", "██║     ", "██║     ", "╚██████╗", " ╚═════╝"},
	'H': {"██╗  ██╗", "██║  ██║", "███████║", "██╔══██║", "██║  ██║", "╚═╝  ╚═╝"},
	'E': {"███████╗", "██╔════╝", "█████╗  ", "██╔══╝  ", "███████╗", "╚══════╝"},
	'R': {"██████╗ ", "██╔══██╗", "██████╔╝", "██╔══██╗", "██║  ██║", "╚═╝  ╚═╝"},
	'S': {"███████╗", "██╔════╝", "███████╗", "╚════██║", "███████║", "╚══════╝"},
	'V': {"██╗   ██╗", "██║   ██║", "██║   ██║", "╚██╗ ██╔╝", " ╚████╔╝ ", "  ╚═══╝  "},
}

func bigWord(word string) []string {
	rows := make([]string, 6)
	for _, r := range word {
		for i, part := range logoGlyphs[r] {
			rows[i] += part
		}
	}
	return rows
}

// logoLines choisit la taille du logo selon la fenêtre : une ligne, deux lignes, ou petit.
func logoLines(cols, rows int) []string {
	a, b := bigWord("LUNCHER"), bigWord("SERVEUR")
	switch {
	case cols >= 120 && rows >= 18:
		for i := range a {
			a[i] += " " + b[i]
		}
		return a
	case cols >= 62 && rows >= 23:
		return append(a, b...)
	}
	return []string{"▌ L U N C H E R   S E R V E U R"}
}

// Dégradé bleu → violet → rose, en 256 couleurs (lisibles partout, même dans screen).
var waveColors = []int{33, 39, 33, 69, 63, 99, 135, 171, 207, 206, 205, 206, 207, 171, 135, 99, 63, 69}

func gradient(line string, phase int) string {
	var b strings.Builder
	last, x := -1, 0
	for _, r := range line {
		c := waveColors[(x/5+phase)%len(waveColors)]
		if r != ' ' && c != last {
			fmt.Fprintf(&b, "\x1b[38;5;%dm", c)
			last = c
		}
		b.WriteRune(r)
		x++
	}
	b.WriteString(cBase)
	return b.String()
}

// fit coupe un texte sans couleur à la largeur donnée.
func fit(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:max(0, n-1)]) + "…"
}

func wrap(s string, n int) (out []string) {
	line := ""
	for _, w := range strings.Fields(s) {
		switch {
		case line == "":
			line = w
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(w) <= n:
			line += " " + w
		default:
			out, line = append(out, line), w
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return
}

func platformBadge() string {
	name := "LINUX"
	if runtime.GOOS == "windows" {
		name = "WINDOWS"
	}
	return "\x1b[38;5;245mSERVER CONTROL  /  v" + strings.TrimSuffix(version, ".0") + "   \x1b[38;5;45m● \x1b[1m" + name + cBase
}

type menuState struct {
	sel, top int
	typed    string // chiffres en cours de frappe
}

// render dessine tout l'écran ; rend aussi le nombre de lignes du logo.
func (st *menuState) render(m *menuSpec, items []menuItem, cols, rows, phase int) (lines []string, logo int) {
	for _, l := range logoLines(cols, rows) {
		lines = append(lines, " "+gradient(l, phase))
	}
	logo = len(lines)
	lines = append(lines, "  "+platformBadge(), col(cDim, " "+strings.Repeat("─", min(cols-2, 70))))
	head := "  " + col(cTitle, fit(m.title, cols-12))
	if rest := cols - 7 - utf8.RuneCountInString(m.title); rest > 10 {
		head += col(cDim, "  /  ") + col(cTitle, fit(m.hint, rest))
	}
	lines = append(lines, head)
	// Les informations ne doivent jamais chasser la liste hors de l'écran.
	room := rows - len(lines) - 2
	info := m.info
	if keep := max(0, room-6); len(info) > keep {
		info = info[:keep]
	}
	lines = append(lines, info...)
	visible := max(1, min(len(items), room-len(info)))
	st.sel = max(0, min(st.sel, len(items)-1))
	st.top = max(0, min(st.top, len(items)-visible))
	if st.sel < st.top {
		st.top = st.sel
	} else if st.sel >= st.top+visible {
		st.top = st.sel - visible + 1
	}
	width := 0
	for _, it := range items {
		if it.status != "" { // les longs libellés sans état n'écartent pas la colonne
			width = max(width, utf8.RuneCountInString(it.label))
		}
	}
	for i := st.top; i < st.top+visible; i++ {
		it := items[i]
		mark, style := "   ", "\x1b[38;5;249m"
		if i == st.sel {
			mark, style = " \x1b[1;38;5;205m❯ ", "\x1b[1;38;5;205m"
		}
		num := fmt.Sprintf("%3s  ", it.key)
		avail := cols - 10
		text := fit(it.label, avail)
		if it.status != "" && width+28 <= cols {
			text = pad(text, width+2) + it.status
		}
		scroll := ""
		if (i == st.top && st.top > 0) || (i == st.top+visible-1 && i < len(items)-1) {
			scroll = col(cDim, "  ⋮")
		}
		lines = append(lines, mark+style+num+text+cBase+scroll)
	}
	help := "↑ ↓ Naviguer    Entrée Choisir    N° Aller    Q " + m.quit
	if st.typed != "" {
		help = "Numéro : " + st.typed + "    Entrée pour valider"
	}
	lines = append(lines, "", col(cDim, "  "+fit(help+"    "+copyright, cols-3)))
	return lines, logo
}

// press applique une touche ; rend la clé choisie, ou "" pour rester dans le menu.
func (st *menuState) press(m *menuSpec, items []menuItem, k keyPress) string {
	n := len(items)
	if k.code != keyChar && k.code != keyEnter {
		st.typed = ""
	}
	switch k.code {
	case keyUp:
		st.sel = (st.sel + n - 1) % n
	case keyDown:
		st.sel = (st.sel + 1) % n
	case keyPageUp:
		st.sel = max(0, st.sel-8)
	case keyPageDown:
		st.sel = min(n-1, st.sel+8)
	case keyHome:
		st.sel = 0
	case keyEnd:
		st.sel = n - 1
	case keyBack:
		return m.back
	case keyEnter:
		st.typed = ""
		return items[st.sel].key
	case keyChar:
		if k.r >= '0' && k.r <= '9' {
			// Le numéro déplace la flèche ; Entrée valide (1 puis 2 = 12).
			for _, try := range []string{st.typed + string(k.r), string(k.r)} {
				for i, it := range items {
					if it.key == try {
						st.sel, st.typed = i, try
						return ""
					}
				}
			}
			return ""
		}
		st.typed = ""
		c := strings.ToLower(string(k.r))
		if c == "q" {
			return m.back
		}
		for _, it := range items {
			if strings.ToLower(it.key) == c {
				return it.key
			}
		}
	}
	return ""
}

func fancyMenus() bool {
	return useColor && os.Getenv("LUNCHER_SIMPLE") == "" && hasKeyboard()
}

// pickMenu affiche le menu animé. false : à afficher en texte simple.
func pickMenu(m *menuSpec, st *menuState) (string, bool) {
	if !fancyMenus() {
		return "", false
	}
	cols, rows, ok := termSize()
	if !ok || cols < 40 || rows < 14 {
		return "", false
	}
	restore, err := rawMode()
	if err != nil {
		return "", false
	}
	defer restore()
	fmt.Print(cBase + "\x1b[?25l\x1b[2J\x1b[3J")
	defer fmt.Print("\x1b[?25h")

	items, phase, logo := m.items(), 0, 0
	read := time.Now()
	draw := func() {
		var lines []string
		lines, logo = st.render(m, items, cols, rows, phase)
		fmt.Print("\x1b[H" + strings.Join(lines, "\x1b[K\r\n") + "\x1b[K\x1b[J")
	}
	draw()
	for {
		k, err := readKey(110 * time.Millisecond)
		if err != nil {
			panic(errEOF) // terminal fermé : rattrapé dans main
		}
		if k.code != keyNone {
			if choice := st.press(m, items, k); choice != "" {
				fmt.Print("\x1b[2J\x1b[3J\x1b[H")
				return choice, true
			}
			draw()
			continue
		}
		phase++
		c, r, ok := termSize()
		switch {
		case ok && (c != cols || r != rows):
			cols, rows = c, r
			fmt.Print("\x1b[2J")
			draw()
		case time.Since(read) > 5*time.Second:
			items, read = m.items(), time.Now()
			draw()
		default: // seul le logo bouge : peu de données, même par SSH
			var b strings.Builder
			for i, l := range logoLines(cols, rows)[:logo] {
				fmt.Fprintf(&b, "\x1b[%d;1H %s", i+1, gradient(l, phase))
			}
			fmt.Print(b.String())
		}
	}
}
