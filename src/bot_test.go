package main

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Les limites de Discord : dépassées, il refuserait toutes les commandes.
func TestSlashCommandLimits(t *testing.T) {
	l := slashCommands()
	if len(l) != len(botCommands) || len(l) > 100 {
		t.Fatal(len(l))
	}
	for _, c := range l {
		if n := len([]rune(c.Description)); n < 1 || n > 100 {
			t.Errorf("%s : description de %d caractères", c.Name, n)
		}
		if *c.DefaultMemberPermissions != 8 || len(c.Options) > 25 {
			t.Error(c.Name, "droits ou options")
		}
		optional := false
		for _, o := range c.Options {
			if n := len([]rune(o.Description)); n < 1 || n > 100 {
				t.Errorf("%s %s : description de %d caractères", c.Name, o.Name, n)
			}
			if o.Name != strings.ToLower(o.Name) || len(o.Choices) > 25 || (o.Required && optional) {
				t.Error(c.Name, o.Name)
			}
			optional = optional || !o.Required
		}
	}
}

func TestBotText(t *testing.T) {
	out := "\n▶ 1/6 Vérification\n  ✖ RAM : 2 Go\n  ! attention\n[LOG] secret=abc\n  ✔ EN LIGNE\n\n   Mot de passe          hunter2\n"
	if s := botText(out, true, false); strings.Contains(s, "hunter2") || strings.Contains(s, "secret") || !strings.Contains(s, "EN LIGNE") {
		t.Error(s)
	}
	if s := botText("▶ 1/6 A\njournal\n  ✖ raté\n    détail\n", true, true); s != "▶ 1/6 A\n✖ raté\ndétail" {
		t.Error(s)
	}
}

func TestDropName(t *testing.T) {
	for _, c := range [][3]string{{"../../etc/passwd", "x", "passwd"}, {`..\..\a.rar`, "Rar!", "a.rar"}, {"/", "PK\x03\x04", "sauvegarde.zip"},
		{"..", "Rar!", "sauvegarde.rar"}, {"/s/abc", "Rar!", "abc.rar"}, {"monde.zip", "PK\x03\x04", "monde.zip"}} {
		if s := dropName(c[0], []byte(c[1])); s != c[2] {
			t.Errorf("%q : %q", c[0], s)
		}
	}
}

type viaServer struct{ u *url.URL }

func (v viaServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = v.u.Scheme, v.u.Host
	return http.DefaultTransport.RoundTrip(r)
}

// Faux Discord complet : enregistrement, connexion, commande avec archive, réponse.
func TestBotEndToEnd(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	useTemp(t)
	replies := make(chan string, 50)
	events := make(chan string)
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		body := func() string {
			if m, pr, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err == nil && strings.HasPrefix(m, "multipart/") {
				part, _ := multipart.NewReader(r.Body, pr["boundary"]).NextPart()
				b, _ := io.ReadAll(part)
				return string(b)
			}
			b, _ := io.ReadAll(r.Body)
			return string(b)
		}
		switch {
		case p == "/ws/":
			c, err := up.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer c.Close()
			_ = c.WriteMessage(1, []byte(`{"op":10,"d":{"heartbeat_interval":40000}}`))
			_, id, _ := c.ReadMessage()
			if !strings.Contains(string(id), "Bot jeton") {
				t.Error("identification", string(id))
			}
			_ = c.WriteMessage(1, []byte(`{"op":0,"s":1,"t":"READY","d":{"session_id":"s","user":{"id":"42"},"guilds":[]}}`))
			go func() {
				for {
					if _, _, err := c.ReadMessage(); err != nil {
						return
					}
				}
			}()
			for e := range events {
				_ = c.WriteMessage(1, []byte(`{"op":0,"s":2,"t":"INTERACTION_CREATE","d":`+e+`}`))
			}
		case strings.HasSuffix(p, "/gateway"):
			_, _ = io.WriteString(w, `{"url":"ws`+strings.TrimPrefix(srv.URL, "http")+`/ws"}`)
		case strings.HasSuffix(p, "/users/@me"):
			_, _ = io.WriteString(w, `{"id":"42","username":"luncher"}`)
		case strings.HasSuffix(p, "/applications/42/guilds/7/commands"):
			var l []map[string]any
			if err := json.Unmarshal([]byte(body()), &l); err != nil || len(l) != len(botCommands) {
				t.Error("commandes", err, len(l))
			}
			_, _ = io.WriteString(w, `[]`)
		case p == "/fichier/Monde.rar":
			_, _ = io.WriteString(w, "Rar!contenu")
		default:
			replies <- r.Method + " " + p + " " + body()
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	old := httpClient
	httpClient = &http.Client{Transport: viaServer{u}}
	defer func() { httpClient = old }()

	exe := filepath.Join(t.TempDir(), "faux")
	_ = os.WriteFile(exe, []byte("#!/bin/sh\necho \"  ✔ args=$*\"\nfor f in \"$3\"/*; do echo \"fichier=$(basename $f)\"; done\n[ \"$1\" != arreter ] || { echo '  ✖ impossible'; exit 1; }\n"), 0o755)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := &bot{c: BotConfig{Token: "jeton", Guild: "7"}, ctx: ctx, busy: map[string]bool{}, exe: exe}
	s, err := b.connect()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	defer close(events)
	send := func(guild, name, opts, resolved string) {
		events <- `{"id":"1","application_id":"42","type":2,"token":"tok","channel_id":"5","guild_id":"` + guild + `","member":{"user":{"id":"9","username":"moi"},"permissions":"8"},
			"data":{"id":"3","name":"` + name + `","type":1,"options":[` + opts + `]` + resolved + `}}`
	}
	until := func(want string) string {
		t.Helper()
		all := ""
		for end := time.After(5 * time.Second); ; {
			select {
			case r := <-replies:
				all += r + "\n"
				if strings.Contains(r, want) {
					return all
				}
			case <-end:
				t.Fatalf("il manque %q dans\n%s", want, all)
			}
		}
	}
	game := func(id string) string { return `{"name":"jeu","type":3,"value":"` + id + `"}` }

	send("8", "stop", game("valheim"), "") // autre serveur Discord : ignoré
	send("7", "start", game("valheim"), "")
	if r := until("args=demarrer valheim"); strings.Contains(r, "arreter") {
		t.Error("serveur Discord non autorisé accepté")
	}
	send("7", "stop", game("valheim"), "")
	until("✖ impossible")
	send("7", "import", game("valheim")+`,{"name":"sauvegarde","type":11,"value":"77"},{"name":"partie","type":4,"value":2}`,
		`,"resolved":{"attachments":{"77":{"id":"77","filename":"Monde.rar","url":"https://cdn.discordapp.com/fichier/Monde.rar"}}}`)
	if r := until("--partie 2"); !strings.Contains(r, "fichier=Monde.rar") || !strings.Contains(r, "--oui") {
		t.Error(r)
	}
	send("7", "import", game("valheim")+`,{"name":"sauvegarde","type":11,"value":"1"},{"name":"morceau2","type":11,"value":"2"}`,
		`,"resolved":{"attachments":{"1":{"id":"1","filename":"M.part1.rar","url":"https://cdn.discordapp.com/fichier/Monde.rar"},"2":{"id":"2","filename":"M.part2.rar","url":"https://cdn.discordapp.com/fichier/Monde.rar"}}}`)
	if r := until("fichier=M.part2.rar"); !strings.Contains(r, "fichier=M.part1.rar") {
		t.Error(r)
	}
	time.Sleep(50 * time.Millisecond)
	if l, _ := filepath.Glob(filepath.Join(botDrops(), "*")); len(l) != 0 {
		t.Error("archive non effacée", l)
	}
	send("7", "install", game("minecraft"), "")
	until("MinecraftEULA")
	send("7", "info", game("valheim"), "")
	if r := until("args=infos valheim"); !strings.Contains(r, `"flags":64`) {
		t.Error("les mots de passe doivent rester privés", r)
	}
}

func TestInstallArgs(t *testing.T) {
	useTemp(t)
	a, err := installArgs(findGame("minecraft"), botOpts{"contrat": "true", "nom": "Chez moi", "joueurs": "8", "fichier": "/x", "partie": "3"})
	if s := strings.Join(a, "|"); err != nil || s != "installer|minecraft|--fichier|/x|--partie|3|--eula|--nom|Chez moi|--joueurs|8" {
		t.Error(s, err)
	}
	if o, err := parseInstall(a[2:]); err != nil || !o.Save || o.File != "/x" || o.Partie != 3 || !o.EULA || o.Players != 8 {
		t.Error(o, err)
	}
	for _, id := range []string{"fivem", "fs25"} {
		if _, err := installArgs(findGame(id), botOpts{}); err == nil {
			t.Error(id, "accepté")
		}
	}
}
