package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var baseDir = defaultBase()

func defaultBase() string {
	if v := os.Getenv("LUNCHER_BASE"); v != "" {
		return v
	}
	return osBase
}

// GameConfig : réglages d'un serveur, modifiables depuis le menu.
type GameConfig struct {
	Name          string         `json:"nom"`
	Password      string         `json:"mot_de_passe"`
	AdminPassword string         `json:"mot_de_passe_admin"`
	WebPassword   string         `json:"mot_de_passe_web,omitempty"`
	MaxPlayers    int            `json:"joueurs_max"`
	World         string         `json:"monde"`
	SaveName      string         `json:"partie,omitempty"` // 7 Days to Die : dossier de la partie
	Seed          int            `json:"graine,omitempty"`
	WorldSize     int            `json:"taille_monde,omitempty"`
	Ports         map[string]int `json:"ports"`
	PortsOpen     bool           `json:"ports_ouverts"`
	RemoteAdmin   bool           `json:"admin_a_distance"`
	RAMMB         int            `json:"ram_mo,omitempty"`
	Public        bool           `json:"public"`
	Crossplay     bool           `json:"crossplay"`
	Version       string         `json:"version,omitempty"`
	Fabric        bool           `json:"fabric,omitempty"`       // Minecraft : charge les mods
	Oxide         bool           `json:"oxide,omitempty"`        // Rust : charge les plugins
	BepInEx       bool           `json:"bepinex,omitempty"`      // Valheim : charge les mods
	ThunderMods   []string       `json:"mods_valheim,omitempty"` // Auteur-Nom
	SteamUser     string         `json:"compte_steam,omitempty"` // DayZ : nom seul, jamais le mot de passe
	Token         string         `json:"jeton,omitempty"`        // clé FiveM, jeton Steam
	EULA          bool           `json:"eula_acceptee,omitempty"`
	AutoUpdate    bool           `json:"mise_a_jour_auto"`
	CheckMinutes  int            `json:"verification_minutes"`
	DailyRestart  string         `json:"redemarrage_quotidien"` // "HH:MM" ou vide
	BackupKeep    int            `json:"sauvegardes_conservees"`
	ExtraArgs     string         `json:"arguments_supplementaires"`
	Mods          []int          `json:"mods,omitempty"` // ID CurseForge (ARK)
}

// Global : réglages communs à tous les jeux.
type Global struct {
	Discord string `json:"discord_webhook"`
}

func configPath(g *Game) string { return filepath.Join(baseDir, "config", g.ID+".json") }

func defaultConfig(g *Game) *GameConfig {
	c := &GameConfig{Name: "Serveur " + strings.Fields(strings.TrimSuffix(g.Name, ": Survival Ascended"))[0],
		Password: randomPassword(10), AdminPassword: randomPassword(20), MaxPlayers: g.MaxPlayers, World: g.World,
		Ports: map[string]int{}, PortsOpen: true, Public: true, AutoUpdate: true, CheckMinutes: 30, BackupKeep: 7}
	for _, p := range g.Ports {
		c.Ports[p.Key] = p.Default
	}
	if g.Num > 8 {
		c.Name, _, _ = strings.Cut("Serveur "+g.Name, " (")
	}
	switch g.ID {
	case "minecraft":
		c.Version, c.Password = "latest", ""
	case "7days":
		c.Seed = randomInt(2147483000) + 1
	case "fivem":
		c.Password = ""
	case "rust":
		c.Seed, c.WorldSize, c.Password = randomInt(2147483000)+1, 3500, ""
	}
	if g.ID == "fs25" {
		c.WebPassword = randomPassword(16)
	}
	if g.usesJava() {
		total := totalRAMMB()
		c.RAMMB = max(1024, min(total/2, g.Specs.RAMRec*1024*3/4))
	}
	return c
}

func loadConfig(g *Game) (*GameConfig, error) {
	b, err := os.ReadFile(configPath(g))
	if err != nil {
		return nil, err
	}
	c := defaultConfig(g)
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("configuration %s illisible : %w", configPath(g), err)
	}
	return c, c.validate(g)
}

func saveConfig(g *Game, c *GameConfig) error {
	if err := c.validate(g); err != nil {
		return err
	}
	return writeJSON(configPath(g), c)
}

var (
	reWorld = regexp.MustCompile(`^[\p{L}\p{N} '_-]{1,64}$`)
	reTime  = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	reToken = regexp.MustCompile(`^[A-Za-z0-9_-]{0,200}$`)
	reKlei  = regexp.MustCompile(`^[A-Za-z0-9_^=+/-]{1,300}$`) // jetons de Don't Starve Together
	reVer   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)
)

// validate refuse les valeurs qui casseraient un fichier de configuration.
func (c *GameConfig) validate(g *Game) error {
	for label, v := range map[string]string{"nom": c.Name, "mot de passe": c.Password, "mot de passe admin": c.AdminPassword, "mot de passe web": c.WebPassword} {
		if strings.ContainsAny(v, "\"\\\r\n\x00") {
			return fmt.Errorf("%s : les guillemets, antislashs et retours à la ligne sont interdits", label)
		}
	}
	if c.Name == "" || len(c.Name) > 80 {
		return errors.New("nom : 1 à 80 caractères")
	}
	if g.ID == "zomboid" && strings.ContainsAny(c.Name+c.Password+c.AdminPassword, "&|<>^%") {
		return errors.New("Project Zomboid n'accepte pas & | < > ^ % dans le nom et les mots de passe")
	}
	if g.ID == "reforger" && strings.ContainsRune(c.AdminPassword, ' ') {
		return errors.New("Arma Reforger : pas d'espace dans le mot de passe admin")
	}
	if g.ID == "arkse" && strings.Contains(c.Name, "?") {
		return errors.New("ARK n'accepte pas « ? » dans le nom")
	}
	if (g.ID == "ark" || g.ID == "arkse") && strings.Contains(c.Password+c.AdminPassword, "?") {
		return errors.New("ARK n'accepte pas « ? » dans les mots de passe")
	}
	if g.ID == "rust" && !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(c.AdminPassword) {
		return errors.New("Rust : mot de passe admin en lettres et chiffres uniquement")
	}
	if g.hasAdmin() && len(c.AdminPassword) < 8 {
		return errors.New("mot de passe admin : 8 caractères minimum")
	}
	if c.SaveName != "" && !reWorld.MatchString(c.SaveName) {
		return errors.New("partie : lettres, chiffres, espaces, - et _ seulement")
	}
	if g.World != "" && !reWorld.MatchString(c.World) {
		return errors.New("monde : lettres, chiffres, espaces, tirets uniquement")
	}
	if c.MaxPlayers < 1 || c.MaxPlayers > g.LimitSlots {
		return fmt.Errorf("joueurs : entre 1 et %d", g.LimitSlots)
	}
	if g.ID == "valheim" {
		if len(c.Password) < 5 || strings.Contains(strings.ToLower(c.Name), strings.ToLower(c.Password)) {
			return errors.New("Valheim : mot de passe de 5 caractères minimum, absent du nom du serveur")
		}
	}
	for _, m := range c.ThunderMods {
		if !reThunder.MatchString(m) {
			return fmt.Errorf("nom de mod invalide : %s", m)
		}
	}
	if g.ID == "enshrouded" && c.Password == c.AdminPassword {
		return errors.New("Enshrouded : les deux mots de passe doivent être différents")
	}
	if g.ID == "fs25" {
		if len([]rune(c.Name)) > 30 {
			return errors.New("Farming Simulator : nom de 30 caractères maximum")
		}
		if c.WebPassword == "" {
			return errors.New("mot de passe du panneau web absent")
		}
	}
	if (g.ID == "ets2" || g.ID == "icarus") && len([]rune(c.Name)) > 60 {
		return errors.New("nom de 60 caractères maximum pour ce jeu")
	}
	if !reToken.MatchString(c.Token) && !(g.ID == "dst" && reKlei.MatchString(c.Token)) {
		return errors.New("clé ou jeton invalide")
	}
	if g.TokenNeeded && c.Token == "" {
		return errors.New("il manque : " + g.Token)
	}
	for k, n := range g.Follow {
		c.Ports[k] = c.Ports["game"] + n
	}
	seen := map[string]bool{}
	for _, p := range g.Ports {
		n := c.Ports[p.Key]
		if n < 1024 || n > 65535 {
			return fmt.Errorf("port %s : entre 1024 et 65535", p.Key)
		}
		k := fmt.Sprint(n, p.Proto)
		if seen[k] {
			return fmt.Errorf("port %d utilisé deux fois", n)
		}
		seen[k] = true
	}
	if g.usesJava() && c.RAMMB < 512 {
		return errors.New("RAM : 512 Mo minimum")
	}
	if c.Version != "" && !reVer.MatchString(c.Version) {
		return errors.New("version invalide")
	}
	if c.DailyRestart != "" && !reTime.MatchString(c.DailyRestart) {
		return errors.New("redémarrage quotidien : format HH:MM (ou vide)")
	}
	if c.CheckMinutes < 5 {
		c.CheckMinutes = 5
	}
	if c.BackupKeep < 1 {
		c.BackupKeep = 1
	}
	return nil
}

func globalPath() string { return filepath.Join(baseDir, "config", "general.json") }

func loadGlobal() Global {
	var g Global
	if b, err := os.ReadFile(globalPath()); err == nil {
		_ = json.Unmarshal(b, &g)
	}
	return g
}

func checkWebhook(s string) error {
	u, err := url.Parse(s)
	if err != nil {
		return errors.New("lien Discord invalide")
	}
	switch u.Hostname() {
	case "discord.com", "discordapp.com", "ptb.discord.com", "canary.discord.com":
		if u.Scheme == "https" && strings.HasPrefix(u.Path, "/api/webhooks/") {
			return nil
		}
	case "127.0.0.1": // tests locaux
		return nil
	}
	return errors.New("le lien doit commencer par https://discord.com/api/webhooks/")
}

// State : état publié par le superviseur, lu par le menu.
type State struct {
	Phase     string    `json:"phase"`
	Since     time.Time `json:"depuis"`
	Installed string    `json:"version_installee"`
	Latest    string    `json:"derniere_version"`
	Checked   time.Time `json:"derniere_verification"`
	Crashes   int       `json:"plantages"`
	Error     string    `json:"erreur"`
}

func statePath(g *Game) string { return filepath.Join(baseDir, "state", g.ID+".json") }

func loadState(g *Game) State {
	var s State
	if b, err := os.ReadFile(statePath(g)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(b, '\n'))
}

// writeFile écrit de façon atomique ; un fichier créé par root est rendu au compte de service.
func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // droits 0600
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = giveToService(tmp)
	}
	for i := 0; err == nil && i < 5; i++ { // Windows refuse si un lecteur a le fichier ouvert
		if err = os.Rename(tmp, path); err == nil {
			return nil
		}
		if i < 4 {
			err = nil
			time.Sleep(50 * time.Millisecond)
		}
	}
	os.Remove(tmp)
	return err
}

func randomInt(n int64) int {
	v, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

func randomPassword(n int) string {
	const abc = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = abc[randomInt(int64(len(abc)))]
	}
	return string(b)
}

func randomHex(n int) string {
	const digits = "0123456789abcdef"
	b := make([]byte, n)
	for i := range b {
		b[i] = digits[randomInt(16)]
	}
	return string(b)
}
