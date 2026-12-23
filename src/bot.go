package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Bot Discord : des commandes /start, /stop, /install... sur le serveur Discord
// de l'utilisateur. Le bot est un service à part, administrateur, qui lance ce
// même programme en ligne de commande.

// botUnit réutilise les fonctions de service des jeux.
var botUnit = &Game{ID: "discord", Name: "Bot Discord"}

// BotConfig vit hors des dossiers des jeux : un jeu piraté ne doit pas pouvoir
// lire le jeton ni changer le serveur Discord autorisé.
type BotConfig struct {
	Token string `json:"jeton"`
	Guild string `json:"serveur_discord"`
	Label string `json:"nom"`
}

func botPath() string { return filepath.Join(baseDir, "bot-discord.json") }

func loadBot() (c BotConfig, err error) {
	b, err := os.ReadFile(botPath())
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	return
}

func saveBot(c BotConfig) error {
	b, _ := json.MarshalIndent(c, "", "  ")
	_ = os.Remove(botPath())
	if err := os.WriteFile(botPath(), nil, 0o600); err != nil {
		return err
	}
	if err := adminOnly(botPath()); err != nil {
		return err
	}
	return os.WriteFile(botPath(), b, 0o600)
}

func botSession(token string) (*discordgo.Session, error) {
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	s.Client.Transport = httpClient.Transport
	s.StateEnabled = false
	s.Identify.Intents = discordgo.IntentsNone // les commandes / n'en demandent aucun
	return s, nil
}

// --- Commandes proposées dans Discord ---------------------------------------

type botCommand struct {
	name, desc string
	game       bool // demande un jeu
	private    bool // réponse visible seulement par l'auteur
	opts       []*discordgo.ApplicationCommandOption
	args       func(g *Game, o botOpts) ([]string, error) // ligne de commande à lancer
}

type botOpts map[string]string

func opt(t discordgo.ApplicationCommandOptionType, name, desc string) *discordgo.ApplicationCommandOption {
	return &discordgo.ApplicationCommandOption{Type: t, Name: name, Description: desc}
}

func required(o *discordgo.ApplicationCommandOption, choices ...string) *discordgo.ApplicationCommandOption {
	o.Required = true
	for _, c := range choices {
		o.Choices = append(o.Choices, &discordgo.ApplicationCommandOptionChoice{Name: c, Value: c})
	}
	return o
}

const (
	optText = discordgo.ApplicationCommandOptionString
	optInt  = discordgo.ApplicationCommandOptionInteger
	optBool = discordgo.ApplicationCommandOptionBoolean
	optFile = discordgo.ApplicationCommandOptionAttachment
)

// saveParts : Discord limite la taille d'un fichier, d'où les archives en morceaux.
const saveParts = 10

func saveOpts() []*discordgo.ApplicationCommandOption {
	l := []*discordgo.ApplicationCommandOption{
		opt(optFile, "sauvegarde", "Votre partie en .rar ou .zip"),
		opt(optText, "lien", "Ou un lien direct https vers l'archive, si elle est trop lourde pour Discord"),
		opt(optInt, "partie", "Numéro de la partie, si l'archive en contient plusieurs")}
	for i := 2; i <= saveParts; i++ {
		l = append(l, opt(optFile, "morceau"+itoa(i), "Archive coupée par WinRAR : le fichier .part"+itoa(i)+".rar"))
	}
	return l
}

func simple(cmd string) func(*Game, botOpts) ([]string, error) {
	return func(g *Game, _ botOpts) ([]string, error) { return []string{cmd, g.ID}, nil }
}

var botCommands = []botCommand{
	{name: "status", desc: "État de tous les serveurs"},
	{name: "start", desc: "Démarre un serveur", game: true, args: simple("demarrer")},
	{name: "stop", desc: "Arrête un serveur proprement", game: true, args: simple("arreter")},
	{name: "restart", desc: "Redémarre un serveur", game: true, args: simple("redemarrer")},
	{name: "update", desc: "Met à jour un serveur maintenant", game: true, args: func(g *Game, _ botOpts) ([]string, error) {
		if g.ID == "fs25" {
			return nil, errors.New("Farming Simulator se met à jour depuis le VPS : sudo luncher maj fs25")
		}
		return []string{"maj", g.ID}, nil
	}},
	{name: "backup", desc: "Sauvegarde le monde maintenant (redémarre le serveur)", game: true, args: simple("sauvegarder")},
	{name: "install", desc: "Installe un jeu", game: true, private: true, args: installArgs, opts: append(saveOpts(),
		opt(optText, "nom", "Nom du serveur"),
		opt(optInt, "joueurs", "Nombre de joueurs"),
		opt(optText, "cle", "Clé FiveM (obligatoire), ou jeton Steam pour The Forest et Euro Truck"),
		opt(optBool, "contrat", "Minecraft : j'accepte le contrat https://aka.ms/MinecraftEULA"))},
	{name: "import", desc: "Installe votre partie sur un serveur (l'ancienne est sauvegardée)", game: true, opts: saveOpts(),
		args: func(g *Game, o botOpts) ([]string, error) {
			src := o["fichier"]
			if src == "" {
				src = importDir(g) // déposée avec WinSCP
				if !hasFiles(src) {
					return nil, errors.New("joignez votre archive .rar ou .zip dans « sauvegarde ». Trop lourde pour Discord ? Déposez-la avec WinSCP dans " + src + " puis relancez /import")
				}
			}
			return append([]string{"importer", g.ID, src, "--oui"}, pick(o)...), nil
		}},
	{name: "info", desc: "Adresse et mots de passe (visible seulement par vous)", game: true, private: true, args: simple("infos")},
	{name: "logs", desc: "Dernières lignes du journal (visible seulement par vous)", game: true, private: true},
	{name: "command", desc: "Envoie une commande au jeu", game: true, args: func(g *Game, o botOpts) ([]string, error) {
		if !g.hasConsole() {
			return nil, errors.New("ce jeu n'accepte pas de commandes à distance")
		}
		return []string{"commande", g.ID, strings.Join(strings.Fields(o["texte"]), " ")}, nil
	}, opts: []*discordgo.ApplicationCommandOption{required(opt(optText, "texte", "La commande"))}},
	{name: "mods", desc: "Liste, ajoute ou retire des mods", game: true, args: func(g *Game, o botOpts) ([]string, error) {
		return append([]string{"mods", g.ID}, strings.Fields(o["action"]+" "+o["mods"])...), nil
	}, opts: []*discordgo.ApplicationCommandOption{
		func() *discordgo.ApplicationCommandOption {
			a := required(opt(optText, "action", "Vide = afficher la liste"), "chercher", "ajouter", "retirer", "maj", "activer", "desactiver")
			a.Required = false
			return a
		}(),
		opt(optText, "mods", "ID ou noms des mods, séparés par des espaces ; ou le mot à chercher")}},
	{name: "ports", desc: "Ouvre ou ferme les ports d'un jeu", game: true, args: func(g *Game, o botOpts) ([]string, error) {
		return []string{o["action"] + "-ports", g.ID}, nil
	}, opts: []*discordgo.ApplicationCommandOption{required(opt(optText, "action", "Ouvrir ou fermer"), "ouvrir", "fermer")}},
	{name: "hytale-code", desc: "Lien et code pour connecter le serveur Hytale", private: true, args: func(*Game, botOpts) ([]string, error) { return []string{"hytale-code"}, nil }},
	{name: "uninstall", desc: "Supprime un serveur (une sauvegarde du monde est gardée)", game: true, args: func(g *Game, o botOpts) ([]string, error) {
		if o["confirmer"] != g.ID {
			return nil, fmt.Errorf("pour confirmer, écrivez %s dans « confirmer »", g.ID)
		}
		return []string{"desinstaller", g.ID}, nil
	}, opts: []*discordgo.ApplicationCommandOption{required(opt(optText, "confirmer", "Écrivez le nom court du jeu, ex. : valheim"))}},
}

func pick(o botOpts) []string {
	if o["partie"] == "" {
		return nil
	}
	return []string{"--partie", o["partie"]}
}

func installArgs(g *Game, o botOpts) ([]string, error) {
	fresh := installedVersion(g) == "" && !serviceActive(g)
	switch {
	case !fresh && o["fichier"] != "":
		return nil, errors.New("ce jeu est déjà installé : envoyez votre partie avec /import")
	case g.ID == "fs25":
		return nil, errors.New("Farming Simulator demande votre clé GIANTS : installez-le une fois depuis le VPS (sudo luncher), les autres commandes marcheront ensuite ici")
	case g.SteamLogin && fresh:
		return nil, errors.New(g.Name + " demande votre compte Steam : installez-le une fois depuis le VPS (sudo luncher)")
	case g.ID == "minecraft" && fresh && o["contrat"] != "true":
		return nil, errors.New("mettez « contrat » sur True pour accepter le contrat de Mojang : https://aka.ms/MinecraftEULA")
	case g.TokenNeeded && fresh && o["cle"] == "":
		return nil, errors.New("remplissez « cle » : " + g.Token)
	}
	a := []string{"installer", g.ID, "--sans-sauvegarde"}
	if o["fichier"] != "" {
		a = append([]string{"installer", g.ID, "--fichier", o["fichier"]}, pick(o)...)
	}
	if g.ID == "minecraft" && o["contrat"] == "true" {
		a = append(a, "--eula")
	}
	for _, k := range [][2]string{{"nom", "--nom"}, {"joueurs", "--joueurs"}, {"cle", "--jeton"}} {
		if o[k[0]] != "" {
			a = append(a, k[1], o[k[0]])
		}
	}
	return a, nil
}

// slashCommands : seuls les administrateurs du serveur Discord les voient, sauf
// si l'un d'eux les ouvre à un rôle dans Paramètres du serveur > Intégrations.
func slashCommands() (l []*discordgo.ApplicationCommand) {
	admin := int64(discordgo.PermissionAdministrator)
	for _, c := range botCommands {
		var must, may []*discordgo.ApplicationCommandOption
		if c.game {
			o := required(opt(optText, "jeu", "Le jeu : tapez son début et choisissez dans la liste"))
			o.Autocomplete = true // Discord limite une liste fixe à 25 choix
			must = append(must, o)
		}
		for _, o := range c.opts { // Discord veut les options obligatoires en premier
			if o.Required {
				must = append(must, o)
			} else {
				may = append(may, o)
			}
		}
		l = append(l, &discordgo.ApplicationCommand{Name: c.name, Description: c.desc, Options: append(must, may...), DefaultMemberPermissions: &admin})
	}
	return
}

// --- Fonctionnement ---------------------------------------------------------

type bot struct {
	c    BotConfig
	ctx  context.Context
	mu   sync.Mutex
	busy map[string]bool
	exe  string
}

// runBot garde le bot connecté jusqu'à l'arrêt du service.
func runBot(ctx context.Context) error {
	c, err := loadBot()
	if err != nil {
		return err
	}
	b := &bot{c: c, ctx: ctx, busy: map[string]bool{}, exe: binPath()}
	_ = os.RemoveAll(botDrops())
	for wait := 15 * time.Second; ; wait = min(2*wait, 15*time.Minute) { // ne pas harceler Discord, par exemple si le jeton est refusé
		s, err := b.connect()
		if err == nil {
			fmt.Println("Bot connecté à Discord.")
			<-ctx.Done()
			return s.Close()
		}
		fmt.Println("Connexion à Discord :", err)
		if sleep(ctx, wait); ctx.Err() != nil {
			return nil
		}
	}
}

func (b *bot) connect() (*discordgo.Session, error) {
	s, err := botSession(b.c.Token)
	if err != nil {
		return nil, err
	}
	if err := register(s, b.c.Guild); err != nil {
		return nil, err
	}
	s.AddHandler(b.handle)
	return s, s.Open()
}

func register(s *discordgo.Session, guild string) error {
	me, err := s.User("@me")
	if err != nil {
		return botError(err)
	}
	_, err = s.ApplicationCommandBulkOverwrite(me.ID, guild, slashCommands())
	return botError(err)
}

func botError(err error) error {
	var re *discordgo.RESTError
	if errors.As(err, &re) && re.Response != nil {
		switch re.Response.StatusCode {
		case 401:
			return errors.New("jeton refusé par Discord : créez-en un nouveau (Bot > Reset Token)")
		case 403:
			return errors.New("le bot n'a pas accès à ce serveur Discord : invitez-le de nouveau avec le lien")
		}
	}
	return err
}

// gameChoices : les jeux qui correspondent au texte tapé, les installés d'abord.
func gameChoices(typed string) (l []*discordgo.ApplicationCommandOptionChoice) {
	typed = strings.ToLower(strings.TrimSpace(typed))
	for _, installed := range []bool{true, false} {
		for _, g := range games {
			if len(l) < 25 && serviceInstalled(g) == installed && (strings.Contains(strings.ToLower(g.Name), typed) || strings.HasPrefix(g.ID, typed)) {
				l = append(l, &discordgo.ApplicationCommandOptionChoice{Name: g.Name, Value: g.ID})
			}
		}
	}
	return
}

func (b *bot) handle(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommandAutocomplete && i.GuildID == b.c.Guild {
		for _, o := range i.ApplicationCommandData().Options {
			if o.Focused {
				_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionApplicationCommandAutocompleteResult,
					Data: &discordgo.InteractionResponseData{Choices: gameChoices(fmt.Sprint(o.Value))}})
			}
		}
		return
	}
	if i.Type != discordgo.InteractionApplicationCommand || i.GuildID != b.c.Guild || i.Member == nil || i.Member.User == nil {
		return
	}
	d := i.ApplicationCommandData()
	var c *botCommand
	for n := range botCommands {
		if botCommands[n].name == d.Name {
			c = &botCommands[n]
		}
	}
	if c == nil {
		return
	}
	r := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{}}
	if c.private {
		r.Data.Flags = discordgo.MessageFlagsEphemeral
	}
	if err := s.InteractionRespond(i.Interaction, r); err != nil {
		fmt.Println("Discord :", err)
		return
	}
	o := botOpts{}
	for _, v := range d.Options {
		o[v.Name] = fmt.Sprint(v.Value)
		if f, isNum := v.Value.(float64); isNum {
			o[v.Name] = itoa(int(f))
		}
	}
	var files []*discordgo.MessageAttachment
	if d.Resolved != nil {
		for _, v := range d.Options {
			if f := d.Resolved.Attachments[o[v.Name]]; f != nil && v.Type == optFile {
				files = append(files, f)
			}
		}
	}
	g := findGame(o["jeu"])
	title := "/" + c.name
	if g != nil {
		title = g.Name + " · " + title
	}
	fmt.Printf("%s : %s (%s)\n", time.Now().Format("2006-01-02 15:04:05"), title, i.Member.User.Username)
	began := time.Now()
	last := ""
	show := func(color int, text string) error { // le jeton de réponse de Discord vaut 15 minutes
		if text == last {
			return nil
		}
		last = text
		e, files := botEmbed(color, title, text)
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{e}, Files: files})
		return err
	}
	text, err := b.do(c, g, o, files, func(t string) {
		if time.Since(began) < 14*time.Minute {
			_ = show(blue, t)
		}
	})
	color := green
	if err != nil {
		color = red
		if err != errShown {
			text = strings.TrimSpace(text + "\n✖ " + codeText(err) + "\n" + fixText(err))
		}
	}
	if err := show(color, text); err != nil || time.Since(began) > time.Minute || c.name == "install" {
		if c.name == "info" || c.name == "logs" { // jamais de mot de passe dans le salon
			return
		}
		e, files := botEmbed(color, title, text)
		if _, err := s.ChannelMessageSendComplex(i.ChannelID, &discordgo.MessageSend{Content: "<@" + i.Member.User.ID + ">", Files: files,
			Embeds: []*discordgo.MessageEmbed{e}, AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{i.Member.User.ID}}}); err != nil {
			fmt.Println("Discord :", err)
		}
	}
}

func botEmbed(color int, title, text string) (*discordgo.MessageEmbed, []*discordgo.File) {
	e := &discordgo.MessageEmbed{Title: title, Description: text, Color: color, Footer: &discordgo.MessageEmbedFooter{Text: hostName()}}
	if len([]rune(text)) <= 3900 { // limite de Discord : 4096
		return e, nil
	}
	e.Description = "Réponse complète dans le fichier joint."
	return e, []*discordgo.File{{Name: "reponse.txt", ContentType: "text/plain; charset=utf-8", Reader: strings.NewReader(text)}}
}

// do exécute une commande et rend le texte à afficher.
func (b *bot) do(c *botCommand, g *Game, o botOpts, files []*discordgo.MessageAttachment, progress func(string)) (string, error) {
	if c.game && g == nil {
		return "", errors.New("jeu inconnu")
	}
	if c.name == "status" {
		var l []string
		for _, g := range games {
			if serviceInstalled(g) {
				s := g.Name + " : " + reANSI.ReplaceAllString(statusLabel(g), "")
				if st := loadState(g); st.Error != "" {
					s += " (dernier incident : " + st.Error + ")"
				}
				l = append(l, s)
			}
		}
		if len(l) == 0 {
			return "Aucun jeu installé. Commencez par /install", nil
		}
		return strings.Join(l, "\n"), nil
	}
	if c.name == "logs" {
		t, err := os.ReadFile(logPath(g))
		if err != nil {
			return "", errors.New("pas encore de journal")
		}
		return "```\n" + strings.ReplaceAll(tailText(string(t), 3500), "```", "'''") + "\n```", nil
	}
	if c.name != "info" {
		key := "hytale"
		if g != nil {
			key = g.ID
		}
		b.mu.Lock()
		busy := b.busy[key]
		b.busy[key] = true
		b.mu.Unlock()
		if busy {
			return "", errors.New("une commande est déjà en cours pour ce jeu, attendez sa fin")
		}
		defer func() { b.mu.Lock(); delete(b.busy, key); b.mu.Unlock() }()
	}
	if len(files) > 0 || o["lien"] != "" {
		progress("Téléchargement de la sauvegarde sur le VPS...")
		dir, err := fetchSave(b.ctx, files, o["lien"])
		defer os.RemoveAll(dir)
		if err != nil {
			return "", err
		}
		o["fichier"] = dir
	}
	args, err := c.args(g, o)
	if err != nil {
		return "", err
	}
	in := ""
	switch c.name {
	case "uninstall":
		in = g.ID + "\n" // déjà confirmé dans Discord
	case "hytale-code":
		in = "o\n"
	}
	return b.run(args, in, c.name == "install", progress)
}

var errShown = errors.New("erreur déjà dans le texte")

// run lance ce programme et suit sa sortie.
func (b *bot) run(args []string, in string, install bool, progress func(string)) (string, error) {
	ctx, cancel := context.WithTimeout(b.ctx, 3*time.Hour)
	defer cancel()
	cmd := exec.CommandContext(ctx, b.exe, args...)
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "LUNCHER_BASE="+baseDir)
	if os.Getenv("HOME") == "" {
		cmd.Env = append(cmd.Env, "HOME=/root")
	}
	if in != "" {
		cmd.Stdin = strings.NewReader(in)
	}
	out := &syncBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t := time.NewTicker(4 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			if s := botText(out.String(), install, false); s != "" {
				progress(s)
			}
		case err := <-done:
			s := botText(out.String(), install, err != nil)
			switch {
			case err != nil && s == "":
				return "", err
			case err != nil && !strings.Contains(s, "✖"):
				return s, errors.New("la commande a échoué")
			case err != nil:
				return s, errShown
			case s == "":
				s = "✔ Fait"
			}
			if install {
				s += "\nAdresse et mots de passe : /info"
			}
			return s, nil
		}
	}
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// botText nettoie la sortie. Pour une installation, seules restent les étapes :
// ni le journal du jeu, ni les mots de passe.
func botText(s string, install, failed bool) string {
	var l []string
	lines := strings.Split(reANSI.ReplaceAllString(s, ""), "\n")
	last := len(lines) // où commence l'erreur finale, parfois sur plusieurs lignes
	for i, line := range lines {
		if failed && strings.HasPrefix(line, "  ✖ ") {
			last = i
		}
	}
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || (install && i < last && !regexp.MustCompile(`^[✔✖!▶→] `).MatchString(t)) || strings.HasPrefix(t, "Il reste à démarrer") {
			continue
		}
		l = append(l, t)
	}
	return strings.ReplaceAll(strings.Join(l, "\n"), "Suivez l'avancement dans le journal.", "Suivez l'avancement avec /status.")
}

func tailText(s string, n int) string {
	r := []rune(reANSI.ReplaceAllString(strings.TrimSpace(s), ""))
	if len(r) > n {
		r = r[len(r)-n:]
		if i := strings.Index(string(r), "\n"); i >= 0 {
			return string(r)[i+1:]
		}
	}
	return string(r)
}

// --- Sauvegarde envoyée par Discord -----------------------------------------

func botDrops() string { return filepath.Join(baseDir, "importer", ".discord") }

// fetchSave télécharge les fichiers dans un dossier neuf, réservé à l'administrateur.
func fetchSave(ctx context.Context, files []*discordgo.MessageAttachment, link string) (string, error) {
	if err := os.MkdirAll(botDrops(), 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(botDrops(), "envoi-")
	if err != nil {
		return "", err
	}
	for _, f := range files {
		if err := fetchFile(ctx, dir, f.URL, f.Filename); err != nil {
			return dir, err
		}
	}
	if link != "" {
		return dir, fetchFile(ctx, dir, link, "")
	}
	return dir, nil
}

// fetchFile télécharge un fichier ; sans nom, c'est un lien donné par l'utilisateur.
func fetchFile(ctx context.Context, dir, link, name string) error {
	if !strings.HasPrefix(link, "https://") {
		return errors.New("le lien doit commencer par https://")
	}
	given := name != ""
	tmp := filepath.Join(dir, ".envoi")
	r, err := httpGet(ctx, link)
	if err != nil {
		return errors.New("téléchargement impossible : " + strings.ReplaceAll(err.Error(), link, "lien"))
	}
	defer r.Body.Close()
	if name == "" {
		name = r.Request.URL.Path // après redirection
	}
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r.Body)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return fmt.Errorf("téléchargement impossible : %w", err)
	}
	head := make([]byte, 512)
	if f, err := os.Open(tmp); err == nil {
		n, _ := io.ReadFull(f, head)
		head = head[:n]
		f.Close()
	}
	if !given && regexp.MustCompile(`(?i)^\s*<(!doctype )?html`).Match(head) {
		return errors.New("ce lien ouvre une page web, pas le fichier : il faut un lien de téléchargement direct")
	}
	dst := filepath.Join(dir, dropName(name, head))
	if fileExists(dst) {
		return errors.New(filepath.Base(dst) + " a été envoyé deux fois")
	}
	return os.Rename(tmp, dst)
}

// dropName rend un nom de fichier sûr, avec l'extension qui correspond au contenu.
func dropName(name string, head []byte) string {
	name = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, path.Base(strings.ReplaceAll(name, `\`, "/")))
	if strings.Trim(name, ". /") == "" {
		name = "sauvegarde"
	}
	low := strings.ToLower(name)
	if bytes.HasPrefix(head, []byte("Rar!")) && !strings.HasSuffix(low, ".rar") {
		name += ".rar"
	} else if bytes.HasPrefix(head, []byte("PK\x03\x04")) && !strings.HasSuffix(low, ".zip") {
		name += ".zip"
	}
	return name
}

// --- Réglage du bot ---------------------------------------------------------

func botState() string {
	switch {
	case !serviceInstalled(botUnit):
		return "non configuré"
	case serviceActive(botUnit):
		return "actif"
	}
	return "arrêté"
}

func botMenu() {
	header("Bot Discord")
	c, _ := loadBot()
	if c.Token != "" {
		fmt.Printf("   État : %s · serveur Discord : %s\n\n", botState(), c.Label)
		fmt.Println(col(cDim, "   Entrée = retour, - = supprimer le bot, ou collez un nouveau jeton"))
	} else {
		fmt.Println("   Commandez vos serveurs depuis Discord : /start, /stop, /restart, /update, /install, /import...")
		fmt.Println()
		fmt.Println("   1. Ouvrez " + col(cOK, "https://discord.com/developers/applications"))
		fmt.Println("   2. New Application, donnez un nom, puis Create")
		fmt.Println("   3. Menu Bot, à gauche > Reset Token > Copy")
		fmt.Println("   4. Collez le jeton ici (dans PuTTY : clic droit). Gardez-le secret.")
		fmt.Println(col(cDim, "   Entrée = annuler"))
	}
	fmt.Println()
	v := ask("Jeton du bot :")
	if v == "" {
		return
	}
	var err error
	if v == "-" {
		if err = removeBot(); err == nil {
			ok("Bot supprimé de cette machine.")
		}
	} else {
		err = setupBot(v)
	}
	if err != nil {
		bad(err)
	}
	pause()
}

func setupBot(token string) error {
	if !regexp.MustCompile(`^[\w.-]{50,100}$`).MatchString(token) {
		return errors.New("ce n'est pas un jeton de bot : utilisez Bot > Reset Token > Copy")
	}
	s, err := botSession(token)
	if err != nil {
		return err
	}
	me, err := s.User("@me")
	if err != nil {
		return botError(err)
	}
	ok("Bot reconnu : %s", me.Username)
	fmt.Println("\n   5. Ouvrez ce lien pour inviter le bot sur votre serveur Discord :")
	// voir les salons, écrire, intégrer des liens, joindre des fichiers
	fmt.Println("      " + col(cOK, "https://discord.com/oauth2/authorize?client_id="+me.ID+"&scope=bot+applications.commands&permissions=52224"))
	fmt.Println()
	var guild *discordgo.UserGuild
	for guild == nil {
		if ask("Entrée quand le bot est sur votre serveur, 0 pour annuler :") == "0" {
			return nil
		}
		l, err := s.UserGuilds(100, "", "", false)
		if err != nil {
			return botError(err)
		}
		switch len(l) {
		case 0:
			bad(errors.New("le bot n'est encore sur aucun serveur Discord"))
		case 1:
			guild = l[0]
		default:
			for i, g := range l {
				fmt.Printf("   %s %s\n", col(cNum, pad("["+itoa(i+1)+"]", 5)), g.Name)
			}
			n := 0
			if _, err := fmt.Sscan(ask("Lequel peut commander cette machine ?"), &n); err == nil && n >= 1 && n <= len(l) {
				guild = l[n-1]
			}
		}
	}
	if err := register(s, guild.ID); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if err := setupHost(self); err != nil {
		return err
	}
	if err := saveBot(BotConfig{Token: token, Guild: guild.ID, Label: guild.Name}); err != nil {
		return err
	}
	if err := serviceInstall(botUnit); err != nil {
		return err
	}
	if err := restartBot(); err != nil {
		return err
	}
	ok("Bot actif sur « %s ». Tapez / dans un salon pour voir les commandes.", guild.Name)
	fmt.Println("   Seuls les administrateurs de ce serveur Discord peuvent les utiliser.")
	return nil
}

func restartBot() error {
	if serviceActive(botUnit) {
		if err := serviceStop(botUnit); err != nil {
			return err
		}
	}
	return serviceStart(botUnit)
}

func removeBot() error {
	if c, err := loadBot(); err == nil { // retirer les commandes de Discord, si possible
		if s, err := botSession(c.Token); err == nil {
			if me, err := s.User("@me"); err == nil {
				_, _ = s.ApplicationCommandBulkOverwrite(me.ID, c.Guild, []*discordgo.ApplicationCommand{})
			}
		}
	}
	if serviceInstalled(botUnit) {
		if err := serviceRemove(botUnit); err != nil {
			return err
		}
	}
	if err := os.Remove(botPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
