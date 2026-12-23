package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestProgress(t *testing.T) {
	l, d, n, ok := parseProgress(" Update state (0x61) downloading, progress: 42.15 (1234567 / 2937000)")
	if !ok || l != "Téléchargement du jeu" || d != 1234567 || n != 2937000 {
		t.Error("SteamCMD :", l, d, n, ok)
	}
	var out bytes.Buffer
	logProgress(&out)("server.jar", 5<<20, 50<<20, false)
	if l, d, n, ok = parseProgress(out.String()); !ok || l != "Téléchargement de server.jar" || d != 5<<20 || n != 50<<20 {
		t.Error("journal :", out.String())
	}
	if sizeText(3.17*(1<<20)) != "3,2 Mo" || durationText(125) != "2 min 05" {
		t.Error(sizeText(3.17*(1<<20)), durationText(125))
	}
	p, now := &panel{}, time.Now()
	p.set("x", 0, 100<<20, now)
	p.set("x", 10<<20, 100<<20, now.Add(2*time.Second))
	if p.speed != 5<<20 || p.peak != 5<<20 {
		t.Error("vitesse :", p.speed)
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, total := range []int64{100 << 20, 0} {
		p.total = total
		for _, cols := range []int{60, 80, 200} {
			for range 100 {
				p.phase++
				now = now.Add(time.Second)
				for _, line := range p.lines(cols, now) {
					if utf8.RuneCountInString(ansi.ReplaceAllString(line, "")) >= cols {
						t.Fatalf("trop large pour %d : %q", cols, line)
					}
				}
			}
		}
	}
	v := &logView{w: &out}
	out.Reset()
	_, _ = v.Write([]byte("Bonjour\nProgression a : 1 / 2 oct"))
	_, _ = v.Write([]byte("ets\n"))
	if !strings.Contains(out.String(), "Bonjour") || strings.Contains(out.String(), "Progression") || v.p.label != "a" {
		t.Errorf("%q %q", out.String(), v.p.label)
	}
}
