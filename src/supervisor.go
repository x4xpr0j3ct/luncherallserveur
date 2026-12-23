package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const stopTimeout = 120 * time.Second

// updateWarning : préavis laissé aux joueurs avant une mise à jour automatique.
var updateWarning = 2 * time.Minute

// Supervisor garde un serveur de jeu en vie. Il tourne dans le service système,
// avec un compte sans privilèges.
type Supervisor struct {
	g     *Game
	c     *GameConfig
	log   *rotLog
	st    State
	stdin io.WriteCloser

	hostStopping             func() bool // vrai si c'est la machine qui s'éteint
	lastBackup               time.Time
	triedBuild               string    // évite de boucler sur une mise à jour qui ne s'applique pas...
	triedAt                  time.Time // ...elle est retentée après 6 heures
	dailyNews                string    // jour du dernier message « à jour »
	hytaleAsked, hytaleSaved bool
}

func (s *Supervisor) logf(f string, a ...any) {
	fmt.Fprintf(s.log, "[LUNCHER %s] %s\n", time.Now().Format("02/01 15:04:05"), fmt.Sprintf(f, a...))
}

func (s *Supervisor) phase(p string) {
	s.st.Phase, s.st.Since = p, time.Now()
	s.saveState()
}

func (s *Supervisor) saveState() {
	if err := writeJSON(statePath(s.g), s.st); err != nil {
		s.logf("état non enregistré : %v", err)
	}
}

func (s *Supervisor) notify(color int, title, text string) {
	s.logf("%s %s", title, text)
	if err := discordSend(loadGlobal().Discord, color, title, text); err != nil {
		s.logf("Discord : %v", err)
	}
}

func (s *Supervisor) Run(ctx context.Context) error {
	l, err := openLog(logPath(s.g))
	if err != nil {
		return err
	}
	defer l.Close()
	s.log = l
	reportProgress = logProgress(l) // l'écran d'installation en fait une barre
	s.st = loadState(s.g)
	s.st.Crashes, s.st.Error = 0, ""
	s.clearControl()
	s.lastBackup = newestBackup(s.g)
	s.announceBoot()

	force, crashes, failures := false, 0, 0
	for ctx.Err() == nil {
		if s.c, err = loadConfig(s.g); err != nil {
			s.fail(err)
			sleep(ctx, time.Minute)
			continue
		}
		err := s.prepare(ctx, force)
		force = false
		var started time.Time
		var why string
		if err == nil {
			started = time.Now()
			why, err = s.play(ctx)
		}
		if ctx.Err() != nil {
			break
		}
		if err != nil {
			failures++
			s.fail(err)
			if failures == 1 {
				s.notify(red, "❌ "+s.g.Name+" : problème", s.st.Error+"\n"+fixText(errors.New(s.st.Error))+"\nNouvel essai automatique.")
			}
			sleep(ctx, backoff(failures, 30*time.Second, 15*time.Minute))
			continue
		}
		failures = 0
		switch why {
		case "crash":
			if time.Since(started) > 10*time.Minute {
				crashes = 0
			}
			crashes++
			s.st.Crashes++
			wait := backoff(crashes, 10*time.Second, 5*time.Minute)
			s.phase("redemarrage")
			s.notify(red, "💥 "+s.g.Name+" s'est arrêté tout seul",
				fmt.Sprintf("%s\n%s\nRedémarrage automatique dans %s (arrêt n°%d).", s.st.Error, fixText(errors.New(s.st.Error)), wait, s.st.Crashes))
			sleep(ctx, wait)
		case "update":
			force = true
		}
	}
	s.phase("arrete")
	return nil
}

func backoff(n int, base, limit time.Duration) time.Duration {
	d := base
	for i := 1; i < n && d < limit; i++ {
		d *= 2
	}
	return min(d, limit)
}

func (s *Supervisor) fail(err error) {
	err = orCode(err, "E99")
	s.st.Error = codeText(err)
	s.phase("erreur")
	s.logf("ERREUR : %s\n%s", codeText(err), fixText(err))
}

// announceBoot signale un redémarrage du VPS, une seule fois pour tous les jeux.
func (s *Supervisor) announceBoot() {
	var first, clean bool
	err := withLock(context.Background(), "host", func() error {
		h := loadHost()
		id := bootID()
		if h.Boot != "" && !sameBoot(h.Boot, id) {
			first, clean = true, h.Clean
		}
		if h.Boot == "" || first {
			return writeJSON(hostPath(), hostState{Boot: id})
		}
		return nil
	})
	if err != nil {
		s.logf("suivi des redémarrages : %v", err)
	}
	if first {
		how := "Redémarrage normal."
		if !clean {
			how = "L'arrêt précédent était inattendu (coupure, plantage ou réinitialisation)."
		}
		s.notify(blue, "🔄 Le VPS a redémarré", how+" Les serveurs de jeu se relancent.")
	}
}

func (s *Supervisor) announceShutdown() {
	first := false
	_ = withLock(context.Background(), "host", func() error {
		h := loadHost()
		if first = !h.Clean; first {
			h.Clean = true
			return writeJSON(hostPath(), h)
		}
		return nil
	})
	if first {
		s.notify(orange, "🔌 Le VPS s'arrête ou redémarre", "Les serveurs de jeu sont sauvegardés puis arrêtés proprement.")
	}
}

// prepare installe, met à jour et sauvegarde pendant que le serveur est arrêté.
func (s *Supervisor) prepare(ctx context.Context, force bool) error {
	s.st.Installed = installedVersion(s.g)
	if s.st.Installed == "" {
		s.phase("installation")
		s.notify(blue, "📦 "+s.g.Name+" : installation", "Téléchargement du serveur en cours.")
		if err := installGame(ctx, s.g, s.c, s.outputLog("téléchargement")); err != nil {
			return fmt.Errorf("installation : %w", err)
		}
		s.st.Installed = installedVersion(s.g)
		s.st.Latest, s.st.Checked = s.st.Installed, time.Now()
		s.saveState()
		s.notify(green, "✅ "+s.g.Name+" installé", "Version "+s.st.Installed)
		return nil
	}
	if err := ensureRuntime(ctx, s.g, s.log); err != nil {
		return err
	}
	if (s.g.ID == "minecraft" && isFabric(s.st.Installed) != s.c.Fabric) || (s.g.ID == "rust" && isOxide(s.st.Installed) != s.c.Oxide) {
		force = true // Fabric ou Oxide vient d'être activé ou coupé
		s.check(ctx)
	}
	if s.c.AutoUpdate && !force && time.Since(s.st.Checked) > 10*time.Minute {
		s.check(ctx)
	}
	wanted := force || (s.c.AutoUpdate && s.outdated() && !s.recentlyTried())
	if wanted || time.Since(s.lastBackup) > 24*time.Hour {
		s.phase("sauvegarde")
		if err := backup(s.g, s.c); err != nil {
			s.notify(orange, "⚠️ "+s.g.Name+" : sauvegarde impossible", err.Error())
			if wanted {
				s.notify(orange, "⏸️ "+s.g.Name+" : mise à jour reportée", "Elle ne sera pas faite sans sauvegarde.")
				s.triedBuild, s.triedAt, wanted = s.st.Latest, time.Now(), false
			}
		}
		s.lastBackup = time.Now()
	}
	if !wanted {
		return nil
	}
	s.triedBuild, s.triedAt = s.st.Latest, time.Now()
	old := s.st.Installed
	s.phase("mise_a_jour")
	s.notify(blue, "⬇️ "+s.g.Name+" : mise à jour en cours", fmt.Sprintf("%s → %s", old, s.st.Latest))
	if err := installGame(ctx, s.g, s.c, s.outputLog("téléchargement")); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if s.st.Installed = installedVersion(s.g); s.st.Installed == "" {
			return fmt.Errorf("mise à jour : %w", err) // fichiers incomplets : réinstallation
		}
		// l'éditeur est peut-être indisponible : on rouvre le serveur avec la version en place
		s.notify(orange, "⚠️ "+s.g.Name+" : mise à jour impossible", codeText(err)+"\nLe serveur repart avec la version "+s.st.Installed+". Nouvel essai dans 6 heures.")
		return nil
	}
	s.st.Installed = installedVersion(s.g)
	if s.st.Latest == "" || s.st.Installed != old {
		s.st.Latest = s.st.Installed
	}
	s.saveState()
	s.notify(green, "✅ "+s.g.Name+" est à jour", "Version "+s.st.Installed)
	return nil
}

func (s *Supervisor) recentlyTried() bool {
	return s.st.Latest == s.triedBuild && time.Since(s.triedAt) < 6*time.Hour
}

func (s *Supervisor) outdated() bool { return s.st.Latest != "" && s.st.Latest != s.st.Installed }

func (s *Supervisor) check(ctx context.Context) {
	v, err := latestVersion(ctx, s.g, s.c, s.outputLog("téléchargement"))
	s.st.Checked = time.Now()
	if err != nil {
		if ctx.Err() == nil {
			s.logf("vérification de version impossible : %v", err)
		}
	} else {
		s.st.Latest = v
		s.logf("version installée %s, dernière version %s", s.st.Installed, v)
	}
	s.saveState()
}

func (s *Supervisor) versionText() string {
	if s.outdated() {
		return fmt.Sprintf("⚠️ Pas à jour : %s installée, %s disponible", s.st.Installed, s.st.Latest)
	}
	if s.g.ID == "fs25" {
		return "Version " + s.st.Installed + " (" + fsNoUpdate + ")"
	}
	return "✅ À jour (version " + s.st.Installed + ")"
}

// play lance le jeu et attend un événement. Retour : "crash", "restart", "update" ou "stop".
func (s *Supervisor) play(ctx context.Context) (string, error) {
	if err := writeGameFiles(s.g, s.c); err != nil {
		return "", err
	}
	if s.g.ID == "valheim" {
		if err := syncValheim(ctx, s.g, s.c, s.outputLog("mods")); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			s.notify(orange, "⚠️ "+s.g.Name+" : mods incomplets", err.Error())
		}
	}
	spec, err := s.g.launch(s.c)
	if err != nil {
		return "", err
	}
	firstHytale := s.g.ID == "hytale" && !fileExists(filepath.Join(s.g.dir(), "Server", "config.json"))

	cmd := exec.Command(spec.Path, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = append(os.Environ(), spec.Env...)
	s.hytaleAsked, s.hytaleSaved = false, false
	out := &lineWatcher{w: s.outputLog("démarrage du serveur")}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = 10 * time.Second
	prepareChild(cmd)
	if s.stdin, err = cmd.StdinPipe(); err != nil {
		return "", err
	}
	s.phase("demarrage")
	s.logf("démarrage de %s", s.g.Name)
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("lancement impossible : %w", err)
	}
	release := adoptChild(cmd)
	defer release()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	begun, online := time.Now(), false
	day := begun.Format("2006-01-02")
	restartedToday := begun.Format("15:04") >= s.c.DailyRestart
	var updateAt, hytaleRestart time.Time

	type checked struct {
		latest string
		err    error
	}
	type launched struct {
		done bool
		err  error
	}
	starts := make(chan launched, 1) // Farming Simulator : demande envoyée au panneau web
	starting, startFails, nextStart, lastSeen := false, 0, begun.Add(10*time.Second), begun
	checks := make(chan checked, 1)
	checking := false
	cctx, cancelCheck := context.WithCancel(ctx)
	defer cancelCheck()

	for {
		select {
		case err := <-exited:
			killTree(s.g, cmd)
			code := cmd.ProcessState.ExitCode()
			if s.g.ID == "hytale" && code == 8 { // « /update apply » lancé en jeu
				return "update", nil
			}
			s.st.Error = fmt.Sprintf("Le processus s'est terminé (code %d)", code)
			if err != nil && code < 0 {
				s.st.Error = fmt.Sprintf("Le processus a été interrompu (%v)", err)
			}
			s.st.Error = codeText(errors.New(s.st.Error))
			return "crash", nil

		case <-ctx.Done():
			if s.hostStopping != nil && s.hostStopping() {
				s.announceShutdown()
			}
			s.stop(cmd, exited)
			s.notify(orange, "⏹️ "+s.g.Name+" arrêté", "Le serveur de jeu est arrêté.")
			return "stop", nil

		case r := <-starts:
			starting, nextStart = false, time.Now().Add(30*time.Second)
			switch {
			case r.err != nil:
				s.logf("lancement de la partie : %v", r.err)
				if startFails++; startFails == 6 {
					s.st.Error = r.err.Error()
					s.saveState()
					s.notify(red, "❌ "+s.g.Name+" : la partie ne démarre pas", r.err.Error())
				}
			case r.done:
				s.logf("partie lancée par le panneau web, chargement en cours")
				nextStart = time.Now().Add(5 * time.Minute)
			}

		case r := <-checks:
			checking = false
			s.st.Checked = time.Now()
			if r.err != nil {
				s.logf("vérification de version impossible : %v", r.err)
				s.saveState()
				break
			}
			s.st.Latest = r.latest
			s.saveState()
			switch today := time.Now().Format("2006-01-02"); {
			case s.outdated() && s.c.AutoUpdate && !s.recentlyTried() && updateAt.IsZero():
				updateAt = time.Now().Add(updateWarning)
				s.notify(blue, "🆕 "+s.g.Name+" : mise à jour disponible", fmt.Sprintf("%s → %s. Redémarrage dans %s.", s.st.Installed, s.st.Latest, updateWarning))
				s.broadcast("Mise a jour du serveur : redemarrage dans 2 minutes")
			case s.dailyNews != today:
				s.dailyNews = today
				s.notify(green, "📋 "+s.g.Name, s.versionText())
			}

		case now := <-tick.C:
			if !online && portListening(s.g.Ports[0].Proto, s.c.Ports[s.g.Ports[0].Key]) {
				online = true
				s.phase("en_ligne")
				lastSeen = now
				s.dailyNews = now.Format("2006-01-02")
				s.notify(green, "🟢 "+s.g.Name+" est en ligne", s.versionText())
				if firstHytale {
					hytaleRestart = now.Add(20 * time.Second)
				}
			}
			if s.g.ID == "hytale" {
				s.hytaleLogin(out.take())
			}
			if s.g.ID == "fs25" && !online && !starting && now.After(nextStart) {
				starting = true
				c := *s.c
				go func() {
					done, err := fsStart(&c)
					starts <- launched{done, err}
				}()
			}
			// Le panneau web reste ouvert quand la partie plante : c'est elle qu'on surveille.
			if s.g.ID == "fs25" && online && now.Sub(lastSeen) > 15*time.Second {
				if portListening("UDP", s.c.Ports["game"]) {
					lastSeen = now
				} else if now.Sub(lastSeen) > time.Minute {
					s.st.Error = "La partie s'est fermée"
					s.stop(cmd, exited)
					return "crash", nil
				}
			}
			// Le premier lancement crée config.json : on relance pour appliquer nom et mot de passe.
			if !hytaleRestart.IsZero() && now.After(hytaleRestart) && !s.hytaleWaiting() {
				hytaleRestart = time.Time{}
				if fileExists(filepath.Join(s.g.dir(), "Server", "config.json")) {
					s.logf("application du nom et du mot de passe : redémarrage")
					s.stop(cmd, exited)
					return "restart", nil
				}
			}
			if !checking && now.Sub(s.st.Checked) > time.Duration(s.c.CheckMinutes)*time.Minute {
				checking = true
				c := *s.c
				go func() {
					v, err := latestVersion(cctx, s.g, &c, s.outputLog("téléchargement"))
					checks <- checked{v, err}
				}()
			}
			if d := now.Format("2006-01-02"); d != day {
				day, restartedToday = d, false
			}
			action := s.readControl()
			if action == "" && s.c.DailyRestart != "" && !restartedToday && now.Format("15:04") >= s.c.DailyRestart {
				restartedToday, action = true, "backup"
			}
			if action == "" && !updateAt.IsZero() && now.After(updateAt) {
				action = "update"
			}
			switch action {
			case "restart", "backup", "update":
				label := map[string]string{"restart": "Redémarrage demandé.", "backup": "Redémarrage avec sauvegarde.", "update": "Redémarrage pour mise à jour."}[action]
				s.notify(orange, "🔁 "+s.g.Name+" redémarre", label)
				s.stop(cmd, exited)
				if action == "backup" {
					s.lastBackup = time.Time{}
				}
				if action == "update" {
					s.triedBuild = ""
					return "update", nil
				}
				return "restart", nil
			}
		}
	}
}

// stop demande un arrêt propre (sauvegarde du monde), puis force au bout de 2 minutes.
func (s *Supervisor) stop(cmd *exec.Cmd, exited <-chan error) {
	s.phase("arret")
	s.logf("arrêt propre demandé")
	if !s.askStop() {
		s.sendCtrlC(cmd)
	}
	soft := time.After(stopTimeout / 2)
	hard := time.After(stopTimeout)
	for {
		select {
		case <-exited:
			killTree(s.g, cmd)
			s.logf("serveur arrêté")
			return
		case <-soft:
			s.sendCtrlC(cmd)
		case <-hard:
			s.logf("arrêt forcé")
			killTree(s.g, cmd)
			_ = cmd.Process.Kill()
			<-exited
			return
		}
	}
}

func (s *Supervisor) sendCtrlC(cmd *exec.Cmd) {
	s.logf("envoi de Ctrl+C au jeu")
	if err := interrupt(s.g, cmd); err != nil {
		s.logf("Ctrl+C refusé : %v", err)
	}
}

// askStop utilise la commande d'arrêt propre à chaque jeu.
func (s *Supervisor) askStop() bool {
	var err error
	switch s.g.ID {
	case "minecraft":
		_, err = fmt.Fprintln(s.stdin, "stop")
	case "hytale":
		_, err = fmt.Fprintln(s.stdin, "/stop")
	case "ark", "arkse":
		if _, err = adminCommand(s.g, s.c, "SaveWorld"); err == nil {
			time.Sleep(5 * time.Second)
			_, err = adminCommand(s.g, s.c, "DoExit")
		}
	case "fivem":
		_, err = fmt.Fprintln(s.stdin, "quit")
	case "7days":
		_, err = adminCommand(s.g, s.c, "shutdown")
	case "rust":
		if _, err = adminCommand(s.g, s.c, "server.save"); err == nil {
			_, err = adminCommand(s.g, s.c, "quit")
		}
	case "palworld":
		if err = palREST(s.c, "save", nil); err == nil {
			err = palREST(s.c, "shutdown", map[string]any{"waittime": 5, "message": "Arret du serveur"})
		}
	case "fs25":
		if err = fsStop(s.c); err != nil {
			s.logf("arrêt de la partie : %v", err)
		}
		return false // puis Ctrl+C ferme le panneau web
	case "zomboid", "dst", "unturned", "terraria", "vintage", "factorio":
		_, err = fmt.Fprintln(s.stdin, survivalStop[s.g.ID])
	default:
		return false // Valheim, Enshrouded et les autres s'arrêtent proprement sur Ctrl+C
	}
	if err != nil {
		s.logf("commande d'arrêt : %v", err)
	}
	return err == nil
}

func (s *Supervisor) broadcast(msg string) {
	line := map[string]string{"minecraft": "say " + msg, "ark": "ServerChat " + msg, "rust": "say " + msg, "palworld": msg,
		"conan": "broadcast " + msg, "7days": `say "` + msg + `"`, "arkse": "ServerChat " + msg}[s.g.ID]
	if f := survivalSay[s.g.ID]; f != "" {
		line = fmt.Sprintf(f, msg)
	}
	if line != "" {
		if err := s.command(line); err != nil {
			s.logf("message aux joueurs : %v", err)
		}
	}
}

// command transmet une ligne à la console du jeu.
func (s *Supervisor) command(line string) error {
	switch s.g.ID {
	case "minecraft", "hytale", "fivem", "zomboid", "dst", "unturned", "terraria", "vintage", "factorio":
		_, err := fmt.Fprintln(s.stdin, line)
		return err
	case "ark", "arkse", "rust", "conan", "7days":
		// en arrière-plan : un RCON muet ne doit pas bloquer la surveillance
		c := *s.c
		go func() {
			out, err := adminCommand(s.g, &c, line)
			if err != nil {
				s.logf("console : %v", err)
			} else {
				s.logf("console > %s", strings.TrimSpace(out))
			}
		}()
		return nil
	case "palworld":
		return palREST(s.c, "announce", map[string]any{"message": line})
	}
	return errors.New("ce jeu n'a pas de console à distance")
}

// outputLog : pour Hytale, surveille aussi les demandes de connexion au compte.
func (s *Supervisor) outputLog(kind string) io.Writer {
	if s.g.ID != "hytale" {
		return s.log
	}
	return &authTee{w: s.log, kind: kind, found: func(HytaleCode) {
		go s.notify(orange, "🔑 Hytale : code de connexion à valider ("+kind+")",
			"Récupérez le lien et le code avec la commande : luncher hytale-code\nIls sont valables 15 minutes.")
	}}
}

// hytaleLogin lance la connexion du serveur au compte Hytale quand il la réclame,
// puis enregistre l'autorisation pour les prochains démarrages.
func (s *Supervisor) hytaleLogin(recent string) {
	if reNoToken.MatchString(recent) && !s.hytaleAsked {
		s.hytaleAsked = true
		_ = s.command("/auth login device")
	}
	if rePersist.MatchString(recent) && !s.hytaleSaved {
		s.hytaleSaved = true
		_ = s.command("/auth persistence Encrypted")
	}
}

// hytaleWaiting : une connexion est en cours, ne pas relancer le serveur maintenant.
func (s *Supervisor) hytaleWaiting() bool {
	_, pending := pendingHytaleCode()
	return pending || (s.hytaleAsked && !s.hytaleSaved)
}

// --- Demandes du menu -------------------------------------------------------

func controlDir(g *Game) string { return filepath.Join(baseDir, "control", g.ID) }

func sendControl(g *Game, action, body string) error {
	name := action
	if action == "cmd" {
		name = fmt.Sprintf("cmd-%020d", time.Now().UnixNano())
	}
	return writeFile(filepath.Join(controlDir(g), name), []byte(body))
}

func (s *Supervisor) clearControl() { os.RemoveAll(controlDir(s.g)) }

func (s *Supervisor) readControl() string {
	entries, _ := os.ReadDir(controlDir(s.g))
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	action := ""
	for _, e := range entries {
		p := filepath.Join(controlDir(s.g), e.Name())
		switch n := e.Name(); {
		case strings.HasPrefix(n, "cmd-"):
			b, err := os.ReadFile(p)
			if err == nil {
				err = s.command(strings.TrimSpace(string(b)))
			}
			if err != nil {
				s.logf("console : %v", err)
			}
		case n == "restart" || n == "update" || n == "backup":
			action = n
		default:
			continue
		}
		os.Remove(p)
	}
	return action
}

// --- État de la machine -----------------------------------------------------

type hostState struct {
	Boot  string `json:"demarrage"`
	Clean bool   `json:"arret_propre"`
}

func hostPath() string { return filepath.Join(baseDir, "state", "machine.json") }

func loadHost() (h hostState) {
	if b, err := os.ReadFile(hostPath()); err == nil {
		_ = jsonUnmarshal(b, &h)
	}
	return
}

// withLock sérialise une opération entre les services (dossier verrou, repris s'il est abandonné).
func withLock(ctx context.Context, name string, f func() error) error {
	dir := filepath.Join(baseDir, "state", name+".lock")
	if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		return err
	}
	for {
		err := os.Mkdir(dir, 0o750)
		if err == nil {
			break
		}
		if !os.IsExist(err) && runtime.GOOS != "windows" {
			return err
		}
		if st, e := os.Stat(dir); e == nil && time.Since(st.ModTime()) > 2*time.Minute {
			os.Remove(dir)
			continue
		}
		sleep(ctx, 500*time.Millisecond)
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { // garde le verrou « vivant » pendant les longs téléchargements
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case now := <-t.C:
				_ = os.Chtimes(dir, now, now)
			}
		}
	})
	defer func() { close(done); wg.Wait(); os.Remove(dir) }()
	return f()
}

// --- Journaux ---------------------------------------------------------------

func logPath(g *Game) string { return filepath.Join(baseDir, "logs", g.ID+".log") }

// rotLog : journal limité à 10 Mo, avec 3 anciens fichiers conservés.
type rotLog struct {
	mu   sync.Mutex
	f    *os.File
	path string
	size int64
}

func openLog(path string) (*rotLog, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	l := &rotLog{path: path}
	return l, l.open()
}

func (l *rotLog) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	l.f, l.size = f, 0
	if st, err := f.Stat(); err == nil {
		l.size = st.Size()
	}
	return nil
}

func (l *rotLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.size > 10<<20 {
		l.f.Close()
		for i := 3; i > 1; i-- {
			_ = os.Rename(fmt.Sprintf("%s.%d", l.path, i-1), fmt.Sprintf("%s.%d", l.path, i))
		}
		_ = os.Rename(l.path, l.path+".1")
		if err := l.open(); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return len(p), err
}

func (l *rotLog) Close() error { return l.f.Close() }

// lineWatcher copie la sortie du jeu dans le journal et garde les derniers octets à analyser.
type lineWatcher struct {
	mu  sync.Mutex
	w   io.Writer
	buf bytes.Buffer
}

func (l *lineWatcher) Write(p []byte) (int, error) {
	l.mu.Lock()
	if l.buf.Len() < 256<<10 {
		l.buf.Write(p)
	}
	l.mu.Unlock()
	_, _ = l.w.Write(p) // un disque plein ne doit pas bloquer le jeu
	return len(p), nil
}

// take rend les lignes complètes reçues depuis le dernier appel.
func (l *lineWatcher) take() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buf.Bytes()
	i := bytes.LastIndexByte(b, '\n')
	if i < 0 {
		return ""
	}
	out := string(b[:i])
	rest := append([]byte(nil), b[i+1:]...)
	l.buf.Reset()
	l.buf.Write(rest)
	return out
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
