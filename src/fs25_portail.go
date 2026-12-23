package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// Téléchargement de Farming Simulator 25 sur le portail officiel, avec la clé de
// l'acheteur. GIANTS compte les téléchargements de chaque clé : le fichier n'est
// demandé qu'une fois, et seulement si la page ne laisse aucun doute sur le bon.

const (
	fsKeyEnv = "LUNCHER_FS25_CLE" // la clé ne passe jamais dans les arguments d'un programme
	// Le portail choisit le fichier Windows d'après ce nom.
	fsAgent = "LuncherServeur/1.0 (Windows NT 10.0; Win64; x64)"
)

var (
	reFSKey = regexp.MustCompile(`^[A-Z0-9]{4,6}(-[A-Z0-9]{4,6}){3,4}$`)
	// Jeu de base seulement : une extension ajoute son nom (FarmingSimulator25_highlandsFishingPack_...).
	reFSFile = regexp.MustCompile(`(?i)\bfarming\s?simulator\s?(20)?25([_\-. ]*(v?\d+|esd|win(dows)?|x64|pc))*\.(zip|img|iso|exe)\b`)
	reFSName = regexp.MustCompile(`(?i)^\s*farming simulator (20)?25\s*(\W?\s*(standard|base)( edition| game)?)?\s*$`)
)

func cleanFSKey(s string) (string, error) {
	s = strings.ToUpper(strings.Join(strings.Fields(s), ""))
	if !reFSKey.MatchString(s) {
		return "", errors.New("clé GIANTS mal écrite : elle ressemble à XXXXX-XXXXX-XXXXX-XXXXX")
	}
	return s, nil
}

// fsAskKey demande la clé au début de l'installation, pour ne plus rien demander ensuite.
func fsAskKey(o *installOpts) error {
	if o.Key == "" && o.Installer == "" && hasKeyboard() && installedVersion(findGame("fs25")) == "" {
		if exe, archive := fsFindInstaller(fsInstallers()); exe == "" && archive == "" {
			fmt.Println("\n  Avec votre clé GIANTS, le jeu est téléchargé directement sur ce serveur.")
			o.Key = ask("Clé GIANTS (Entrée pour déposer le fichier vous-même) :")
		}
	}
	if o.Key == "" {
		return nil
	}
	key, err := cleanFSKey(o.Key)
	if err != nil {
		return err
	}
	return os.Setenv(fsKeyEnv, key)
}

// takeFSKey lit la clé et l'efface : les programmes lancés ensuite ne la voient pas.
func takeFSKey() string {
	key := os.Getenv(fsKeyEnv)
	os.Unsetenv(fsKeyEnv)
	return key
}

// --- Lecture de la page -------------------------------------------------------

func nodeAttr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(nodeAttr(n, "class")), class)
}

func findNodes(n *html.Node, match func(*html.Node) bool) (l []*html.Node) {
	for d := range n.Descendants() {
		if d.Type == html.ElementNode && match(d) {
			l = append(l, d)
		}
	}
	return
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data + " ")
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func parentNode(n *html.Node, match func(*html.Node) bool) *html.Node {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && match(p) {
			return p
		}
	}
	return nil
}

type fsFile struct {
	action string
	fields url.Values
	name   string
}

// fsPortalFile trouve dans la page le fichier Windows du jeu de base. Sans certitude : erreur.
func fsPortalFile(doc *html.Node) (*fsFile, error) {
	var files []fsFile
	var seen []string
	for _, form := range findNodes(doc, func(n *html.Node) bool { return n.Data == "form" }) {
		fields := url.Values{}
		for _, in := range findNodes(form, func(n *html.Node) bool { return n.Data == "input" && nodeAttr(n, "type") == "hidden" }) {
			fields.Set(nodeAttr(in, "name"), nodeAttr(in, "value"))
		}
		with := func(k, v, name string) {
			f := fsFile{nodeAttr(form, "action"), url.Values{}, name}
			for x, y := range fields {
				f.fields[x] = y
			}
			if k != "" {
				f.fields.Set(k, v)
			}
			if f.fields.Get("downloadId") != "" {
				files = append(files, f)
			}
		}
		// Une ligne de tableau par fichier, avec son nom.
		buttons := findNodes(doc, func(n *html.Node) bool {
			return n.Data == "button" && nodeAttr(n, "value") != "" && nodeAttr(n, "name") != "" &&
				(parentNode(n, func(p *html.Node) bool { return p == form }) != nil || (nodeAttr(n, "form") != "" && nodeAttr(n, "form") == nodeAttr(form, "id")))
		})
		for _, b := range buttons {
			if row := parentNode(b, func(p *html.Node) bool { return p.Data == "tr" }); row != nil {
				if m := reFSFile.FindString(nodeText(row)); m != "" && !fsOther(nodeText(row)) {
					with(nodeAttr(b, "name"), nodeAttr(b, "value"), m)
				}
			}
		}
		if row := parentNode(form, func(p *html.Node) bool { return p.Data == "tr" }); row != nil {
			if m := reFSFile.FindString(nodeText(row)); m != "" && !fsOther(nodeText(row)) {
				with("", "", m)
			}
		}
		// Bouton principal : le site indique lui-même le fichier conseillé pour Windows.
		card := parentNode(form, func(p *html.Node) bool { return hasClass(p, "product-card") })
		var best map[string]*struct {
			ID      any    `json:"id"`
			Caption string `json:"caption"`
		}
		if card != nil && json.Unmarshal([]byte(nodeAttr(form, "data-default-downloads")), &best) == nil {
			title := findNodes(card, func(n *html.Node) bool { return hasClass(n, "product-card-title") })
			if row := parentNode(form, func(p *html.Node) bool { return hasClass(p, "product-card-row") || hasClass(p, "product-card-subrow") }); row != nil {
				if l := findNodes(row, func(n *html.Node) bool { return hasClass(n, "product-card-title") }); len(l) > 0 {
					title = l
				}
			}
			if len(title) > 0 {
				name := nodeText(title[0])
				seen = append(seen, name)
				if w := best["windows"]; w != nil && w.ID != nil && reFSName.MatchString(name) {
					with("downloadId", fmt.Sprint(w.ID), name)
				}
			}
		}
	}
	rank := func(f fsFile) int { // .zip : rien à monter ; sinon le choix du site
		switch strings.ToLower(path.Ext(f.name)) {
		case ".zip":
			return 0
		case ".img", ".iso":
			return 1
		case ".exe":
			return 3
		}
		return 2
	}
	if len(files) == 0 {
		if len(seen) > 0 {
			return nil, errors.New("Farming Simulator 25 introuvable avec cette clé ; elle donne : " + strings.Join(seen, ", "))
		}
		return nil, errors.New("Farming Simulator 25 introuvable sur la page de GIANTS (elle a peut-être changé)")
	}
	slices.SortStableFunc(files, func(a, b fsFile) int { return rank(a) - rank(b) })
	return &files[0], nil
}

// fsOther écarte macOS, Steam et les extensions.
func fsOther(s string) bool {
	return regexp.MustCompile(`(?i)\b(mac|macos|osx|steam|patch|update|dlc|expansion)\b|\.dmg`).MatchString(strings.ReplaceAll(s, "_", " "))
}

// --- Téléchargement -----------------------------------------------------------

func fsPortalDownload(ctx context.Context, portal, key, dir string, out io.Writer) error {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 10 {
			return errors.New("trop de redirections")
		}
		if via[0].URL.Scheme == "https" && r.URL.Scheme != "https" {
			return errors.New("redirection non sécurisée refusée")
		}
		return nil
	}}
	send := func(method, link string, form url.Values, from int64) (*http.Response, error) {
		var body io.Reader
		if form != nil {
			body = strings.NewReader(form.Encode())
		}
		r, err := http.NewRequestWithContext(ctx, method, link, body)
		if err != nil {
			return nil, err
		}
		r.Header.Set("User-Agent", fsAgent)
		if form != nil {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if from > 0 {
			r.Header.Set("Range", fmt.Sprintf("bytes=%d-", from))
		}
		resp, err := client.Do(r)
		if err != nil { // sans l'adresse : elle peut contenir un lien personnel
			var u *url.Error
			if errors.As(err, &u) {
				err = u.Err
			}
			return nil, fmt.Errorf("téléchargement impossible chez GIANTS : %w", err)
		}
		if resp.StatusCode >= 400 {
			resp.Body.Close()
			return nil, fmt.Errorf("site de GIANTS : réponse %s", resp.Status)
		}
		return resp, nil
	}
	page := func(resp *http.Response, err error) (*html.Node, *url.URL, error) {
		if err != nil {
			return nil, nil, err
		}
		defer resp.Body.Close()
		doc, err := html.Parse(io.LimitReader(resp.Body, 5<<20))
		return doc, resp.Request.URL, err
	}

	if _, _, err := page(send("GET", portal, nil, 0)); err != nil { // ouvre la session
		return err
	}
	doc, base, err := page(send("POST", portal, url.Values{"activationKey": {key}}, 0))
	if err != nil {
		return err
	}
	if len(findNodes(doc, func(n *html.Node) bool { return n.Data == "input" && nodeAttr(n, "name") == "activationKey" })) > 0 {
		why := ""
		for _, m := range findNodes(doc, func(n *html.Node) bool { return hasClass(n, "messagebox") }) {
			why = " (" + cut(nodeText(m), 200) + ")"
		}
		return errors.New("clé GIANTS refusée par leur site" + why + ". Une clé Steam ne marche pas")
	}
	f, err := fsPortalFile(doc)
	if err != nil {
		return err
	}
	action, err := base.Parse(f.action)
	if err != nil || action.Host != base.Host {
		return errors.New("page de GIANTS inattendue")
	}
	fmt.Fprintln(out, "  Trouvé avec votre clé :", f.name)
	resp, err := send("POST", action.String(), f.fields, 0)
	if err != nil {
		return err
	}
	defer func() { resp.Body.Close() }()

	name := path.Base(resp.Request.URL.Path)
	if _, p, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); err == nil && p["filename"] != "" {
		name = path.Base(strings.ReplaceAll(p["filename"], `\`, "/"))
	}
	if !slices.Contains([]string{".zip", ".img", ".iso", ".exe"}, strings.ToLower(path.Ext(name))) || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return errors.New("le site de GIANTS n'a pas donné le fichier (limite de téléchargements de la clé atteinte ?)")
	}
	size, final := resp.ContentLength, resp.Request
	if free := freeDiskGB(baseDir); size > 0 && free >= 0 && int64(free) < size>>30+1 {
		return fmt.Errorf("espace disque insuffisant : le fichier fait %d Go", size>>30+1)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	part := filepath.Join(dir, name+".part") // « .part » : jamais pris pour un installeur complet
	w, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	defer func() { w.Close(); os.Remove(part) }()
	fmt.Fprintf(out, "  Téléchargement de %s (%d Go), patientez...\n", name, size>>30)
	p := &fsProgress{out: out, size: size}
	for try := 0; ; try++ {
		_, err = io.Copy(io.MultiWriter(w, p), resp.Body)
		if err == nil && (size < 0 || p.done == size) {
			break
		}
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		var full *os.PathError // disque plein : inutile d'insister
		if ctx.Err() != nil || errors.As(err, &full) || try == 20 || final.Method != "GET" {
			return fmt.Errorf("téléchargement interrompu : %w", err)
		}
		// Reprise au même endroit, sans redemander un téléchargement au portail.
		fmt.Fprintln(out, "  Coupure, reprise dans quelques secondes...")
		sleep(ctx, fsRetry)
		next, e := send("GET", final.URL.String(), nil, p.done)
		if e != nil {
			continue
		}
		if next.StatusCode != http.StatusPartialContent {
			next.Body.Close()
			return errors.New("téléchargement interrompu, et le site ne permet pas la reprise")
		}
		resp.Body.Close()
		resp = next
	}
	if err := w.Close(); err != nil {
		return err
	}
	return os.Rename(part, filepath.Join(dir, name))
}

var fsRetry = 10 * time.Second

type fsProgress struct {
	out        io.Writer
	size, done int64
	shown      int64
}

func (p *fsProgress) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if animated() {
		reportProgress("Farming Simulator 25", p.done, p.size, p.done == p.size)
	} else if p.size > 0 {
		if pc := p.done * 100 / p.size; pc >= p.shown+5 {
			p.shown = pc
			fmt.Fprintf(p.out, "  %3d %%  (%.1f Go)\n", pc, float64(p.done)/(1<<30))
		}
	}
	return len(b), nil
}
