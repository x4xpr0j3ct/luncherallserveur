package main

// Panneau animé des installations : barre en dégradé, taille, vitesse, temps
// restant et courbe du débit. Sans vrai terminal, tout reste en texte simple.

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	graphRows   = 4
	progressMin = 4 << 20 // en dessous, un téléchargement est trop court pour s'afficher
)

var (
	// Lignes écrites par le service (les nôtres) et par SteamCMD.
	reOwnProgress   = regexp.MustCompile(`Progression (.+) : (\d+) / (-?\d+) octets`)
	reSteamProgress = regexp.MustCompile(`Update state \(0x[0-9a-fA-F]+\) ([\w ]+), progress: [\d.]+ \((\d+) / (\d+)\)`)

	graphColors = []int{27, 33, 63, 99, 135, 171, 207, 205, 204, 203}

	// reportProgress : panneau dans le terminal, ou journal dans le service.
	reportProgress = terminalProgress
)

var steamSteps = map[string]string{
	"downloading": "Téléchargement du jeu", "verifying update": "Vérification du jeu", "verifying install": "Vérification du jeu",
	"preallocating": "Préparation du disque", "committing": "Mise en place des fichiers", "reconfiguring": "Préparation du jeu",
}

func parseProgress(line string) (label string, done, total int64, ok bool) {
	m := reOwnProgress.FindStringSubmatch(line)
	if m == nil {
		if m = reSteamProgress.FindStringSubmatch(line); m == nil {
			return
		}
		if l := steamSteps[strings.TrimSpace(m[1])]; l != "" {
			m[1] = l
		}
	}
	done, _ = strconv.ParseInt(m[2], 10, 64)
	total, _ = strconv.ParseInt(m[3], 10, 64)
	return m[1], done, total, true
}

func sizeText(n float64) string {
	unit := "Ko"
	n /= 1 << 10
	for _, u := range []string{"Mo", "Go"} {
		if n < 1000 {
			break
		}
		n, unit = n/1024, u
	}
	return strings.Replace(fmt.Sprintf("%.*f %s", map[bool]int{true: 0, false: 1}[n >= 100], n, unit), ".", ",", 1)
}

func durationText(s float64) string {
	switch n := int(s + 0.5); {
	case n < 60:
		return itoa(n) + " s"
	case n < 3600:
		return fmt.Sprintf("%d min %02d", n/60, n%60)
	default:
		return fmt.Sprintf("%d h %02d", n/3600, n/60%60)
	}
}

type panel struct {
	label               string
	done, total         int64
	speed, peak         float64
	history             []float64
	baseDone, firstDone int64
	first               time.Time
	baseTime, seen, hit time.Time // hit : dernier relevé du débit
	phase, drawn        int
}

func (p *panel) set(label string, done, total int64, now time.Time) {
	if label != p.label || done < p.baseDone {
		p.label, p.speed, p.baseDone, p.baseTime = label, 0, done, now
		p.first, p.firstDone = now, done
	}
	if d := now.Sub(p.baseTime).Seconds(); d >= 1 {
		p.speed = float64(done-p.baseDone) / d
		p.peak = max(p.peak, p.speed)
		p.baseDone, p.baseTime = done, now
	}
	// Fini en moins d'une seconde : afficher la moyenne plutôt que zéro.
	if d := now.Sub(p.first).Seconds(); p.speed == 0 && done >= total && total > 0 && d > 0.05 {
		p.speed = float64(done-p.firstDone) / d
		p.peak = max(p.peak, p.speed)
	}
	p.done, p.total, p.seen = done, total, now
}

// wait : étape sans mesure possible (démarrage du serveur...).
func (p *panel) wait(label string) {
	if p.label != label {
		p.label, p.done, p.total, p.speed = label, 0, 0, 0
	}
}

func (p *panel) lines(cols int, now time.Time) []string {
	if now.Sub(p.hit) >= 500*time.Millisecond {
		p.hit = now
		v := p.speed
		if now.Sub(p.seen) > 10*time.Second {
			v, p.speed = 0, 0
		}
		p.history = append(p.history, v)
		if len(p.history) > 200 {
			p.history = p.history[1:]
		}
	}
	bar := max(10, min(40, cols-48))
	known := p.total > 0
	head := "  " + pad("Progression", bar+7) + fmt.Sprintf("%10s  %11s  %9s", "Taille", "Vitesse", "Restant")
	var line, pc, size, speed, left string
	if known {
		ratio := min(1, float64(p.done)/float64(p.total))
		n := int(ratio * float64(bar))
		line = gradient(strings.Repeat("━", n), p.phase) + col(cDim, strings.Repeat("─", bar-n))
		pc, size = fmt.Sprintf("%3.0f %%", ratio*100), sizeText(float64(p.total))
		if p.speed > 0 {
			speed, left = sizeText(p.speed)+"/s", durationText(float64(p.total-p.done)/p.speed)
		}
	} else { // un segment qui va et vient : ça travaille
		n := bar / 4
		at := p.phase % (2 * (bar - n))
		if at > bar-n {
			at = 2*(bar-n) - at
		}
		line = col(cDim, strings.Repeat("─", at)) + gradient(strings.Repeat("━", n), p.phase) + col(cDim, strings.Repeat("─", bar-n-at))
		if p.done > 0 {
			size = sizeText(float64(p.done))
		}
	}
	out := []string{
		"  " + col(cTitle, fit("▶ "+p.label, cols-4)),
		col(cDim, head),
		"  " + line + fmt.Sprintf("  %5s%10s  %11s  %9s", pc, size, speed, left),
		"",
		"  " + col(cTitle, "Débit") + col(cDim, "   actuel ") + sizeText(p.speed) + "/s" + col(cDim, "   pic ") + "\x1b[38;5;203m" + sizeText(p.peak) + "/s" + cBase,
	}
	return append(out, p.graph(max(20, min(90, cols-6)))...)
}

// graph trace le débit : un point par relevé, le plus récent à droite.
func (p *panel) graph(width int) []string {
	level := make([]int, width)
	for x := range level {
		level[x] = -1
		if i := len(p.history) - width + x; i >= 0 {
			level[x] = 0
			if p.peak > 0 {
				level[x] = int(p.history[i]/p.peak*(graphRows-1) + 0.5)
			}
		}
	}
	var out []string
	for y := graphRows - 1; y >= 0; y-- {
		var b strings.Builder
		b.WriteString("  ")
		for x, v := range level {
			color := graphColors[x*len(graphColors)/width]
			switch {
			case v == y && y > 0:
				fmt.Fprintf(&b, "\x1b[1;38;5;%dm•\x1b[22m", color)
			case v > y && (x+y)%2 == 0:
				fmt.Fprintf(&b, "\x1b[2;38;5;%dm·\x1b[22m", color)
			case y == 0:
				fmt.Fprintf(&b, "\x1b[38;5;%dm·", color)
			default:
				b.WriteByte(' ')
			}
		}
		out = append(out, b.String()+cBase)
	}
	return out
}

// erase efface le panneau, pour écrire du texte à sa place.
func (p *panel) erase(w io.Writer) {
	if p.drawn > 0 {
		fmt.Fprintf(w, "\x1b[%dA\r\x1b[J", p.drawn)
		p.drawn = 0
	}
}

func (p *panel) draw(w io.Writer) {
	cols, rows, ok := termSize()
	if !ok || cols < 60 || rows < 14 {
		p.erase(w)
		return
	}
	p.phase++
	lines := p.lines(cols, time.Now())
	up := ""
	if p.drawn > 0 {
		up = fmt.Sprintf("\x1b[%dA\r", p.drawn)
	}
	fmt.Fprint(w, up+strings.Join(lines, "\x1b[K\r\n")+"\x1b[K\r\n\x1b[J")
	p.drawn = len(lines)
}

func animated() bool {
	cols, rows, ok := termSize()
	return ok && cols >= 60 && rows >= 14 && fancyMenus()
}

// --- Téléchargements faits par le programme lui-même --------------------------

var (
	ownPanel *panel
	ownDrawn time.Time
)

func terminalProgress(name string, done, total int64, end bool) {
	if !animated() || (ownPanel == nil && (end || max(done, total) < progressMin)) {
		return
	}
	if ownPanel == nil {
		ownPanel = &panel{}
	}
	now := time.Now()
	ownPanel.set("Téléchargement de "+name, done, total, now)
	if end || now.Sub(ownDrawn) >= 120*time.Millisecond {
		ownDrawn = now
		ownPanel.draw(os.Stdout)
	}
	if end {
		ownPanel = nil
	}
}

// logProgress : dans le service, une ligne du journal toutes les 2 secondes,
// que l'écran d'installation transforme en barre.
func logProgress(w io.Writer) func(string, int64, int64, bool) {
	var last time.Time
	return func(name string, done, total int64, end bool) {
		if max(done, total) >= progressMin && (end || time.Since(last) >= 2*time.Second) {
			last = time.Now()
			fmt.Fprintf(w, "Progression Téléchargement de %s : %d / %d octets\n", name, done, total)
		}
	}
}

type progressCounter struct {
	name        string
	done, total int64
}

func (c *progressCounter) Write(b []byte) (int, error) {
	c.done += int64(len(b))
	reportProgress(c.name, c.done, c.total, false)
	return len(b), nil
}

// --- Suivi du journal pendant une installation --------------------------------

type logView struct {
	w       io.Writer
	p       panel
	partial []byte
}

// Write : la progression anime le panneau, le reste du journal défile au-dessus.
func (v *logView) Write(b []byte) (int, error) {
	v.partial = append(v.partial, b...)
	var text strings.Builder
	for {
		i := bytes.IndexAny(v.partial, "\r\n")
		if i < 0 {
			break
		}
		line := string(v.partial[:i])
		v.partial = v.partial[i+1:]
		if label, done, total, ok := parseProgress(line); ok {
			v.p.set(label, done, total, time.Now())
		} else if line != "" {
			text.WriteString(line + "\x1b[K\r\n")
		}
	}
	if text.Len() > 0 {
		v.p.erase(v.w)
		fmt.Fprint(v.w, text.String())
	}
	return len(b), nil
}

// tick fait avancer l'animation, même quand le journal se tait.
func (v *logView) tick(phase string) {
	if time.Since(v.p.seen) > 6*time.Second {
		if phase == "" {
			phase = "Installation en cours..."
		}
		v.p.wait(phase)
	}
	v.p.draw(v.w)
}
