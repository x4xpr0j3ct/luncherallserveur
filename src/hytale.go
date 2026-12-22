package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Connexion au compte Hytale. Deux validations sont demandées : une pour
// télécharger le serveur, une pour que le serveur accepte les joueurs. Le lien
// et le code affichés par les outils officiels sont mémorisés ici pour la
// commande « luncher hytale-code ».

// HytaleCode est la dernière demande de connexion affichée.
type HytaleCode struct {
	URL  string    `json:"lien"`
	Code string    `json:"code"`
	Kind string    `json:"etape"`
	Date time.Time `json:"date"`
}

const hytaleCodeLife = 15 * time.Minute // « expires in 900 seconds »

func hytaleCodePath() string { return filepath.Join(baseDir, "state", "hytale-code.json") }

func pendingHytaleCode() (c HytaleCode, ok bool) {
	b, err := os.ReadFile(hytaleCodePath())
	if err != nil || json.Unmarshal(b, &c) != nil {
		return c, false
	}
	return c, c.URL != "" && time.Since(c.Date) < hytaleCodeLife
}

var (
	reAuthURL  = regexp.MustCompile(`https://[a-z0-9.-]*hytale\.com/\S*[?&](?:user_)?code=([A-Za-z0-9-]+)`)
	reAuthDone = regexp.MustCompile(`(?i)authentication successful|^downloading latest`)
	reNoToken  = regexp.MustCompile(`(?i)no server tokens? configured|token source: not authenticated`)
	rePersist  = regexp.MustCompile(`(?i)authentication successful|to persist credentials`)
	reANSI     = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")
)

// authTee recopie la sortie vers w et repère les demandes de connexion.
type authTee struct {
	w     io.Writer
	kind  string
	found func(HytaleCode)
	mu    sync.Mutex
	line  strings.Builder
}

func (t *authTee) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range string(p) {
		if c != '\n' && c != '\r' {
			if t.line.Len() < 8192 {
				t.line.WriteRune(c)
			}
			continue
		}
		t.scan(reANSI.ReplaceAllString(t.line.String(), ""))
		t.line.Reset()
	}
	return t.w.Write(p)
}

func (t *authTee) scan(l string) {
	if m := reAuthURL.FindStringSubmatch(l); m != nil {
		old, ok := pendingHytaleCode()
		c := HytaleCode{URL: m[0], Code: m[1], Kind: t.kind, Date: time.Now()}
		if writeJSON(hytaleCodePath(), c) == nil && t.found != nil && !(ok && old.Code == c.Code) {
			t.found(c)
		}
	} else if reAuthDone.MatchString(strings.TrimSpace(l)) {
		os.Remove(hytaleCodePath())
	}
}
