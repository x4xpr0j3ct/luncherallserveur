package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Mods Valheim : paquets Thunderstore chargés par BepInEx. La configuration donne la
// liste voulue ; le superviseur la pose juste avant chaque lancement, serveur arrêté.
// Les versions ne changent que sur demande : les joueurs doivent avoir les mêmes.

const bepinex = "denikson-BepInExPack_Valheim"

var reThunder = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_-]{0,63})-([A-Za-z0-9_]{1,128})$`)

type thunderMod struct {
	Name       string `json:"full_name"`
	Deprecated bool   `json:"is_deprecated"`
	Latest     struct {
		Version string   `json:"version_number"`
		URL     string   `json:"download_url"`
		Deps    []string `json:"dependencies"`
	}
	Communities []struct {
		Community string `json:"community"`
	} `json:"community_listings"`
}

// fullModName accepte le nom court d'un mod de la liste.
func fullModName(g *Game, name string) string {
	for _, m := range modList(g) {
		if _, short, _ := strings.Cut(m.Name, "-"); strings.EqualFold(short, name) || strings.EqualFold(m.Name, name) {
			return m.Name
		}
	}
	return name
}

func findThunder(ctx context.Context, name string) (m thunderMod, err error) {
	p := reThunder.FindStringSubmatch(name)
	if p == nil {
		return m, fmt.Errorf("nom de mod invalide : %s (attendu : Auteur-Nom)", name)
	}
	if err = patientJSON(ctx, "https://thunderstore.io/api/experimental/package/"+p[1]+"/"+p[2]+"/", &m); err != nil {
		if strings.Contains(err.Error(), " 404 ") {
			err = fmt.Errorf("mod %s introuvable sur https://thunderstore.io/c/valheim/", name)
		}
		return
	}
	valheim := false
	for _, c := range m.Communities {
		valheim = valheim || c.Community == "valheim"
	}
	switch {
	case !valheim:
		err = fmt.Errorf("%s n'est pas un mod Valheim", name)
	case m.Deprecated:
		err = fmt.Errorf("%s est abandonné par son auteur", name)
	case !reThunder.MatchString(m.Name) || !strings.HasPrefix(m.Latest.URL, "https://thunderstore.io/package/download/"):
		err = fmt.Errorf("%s : réponse Thunderstore inattendue", name)
	}
	return
}

func thunderFile(g *Game) string { return filepath.Join(g.dir(), ".luncher-mods.json") }

// thunderState : version installée de chaque mod ("" : à reprendre).
func thunderState(g *Game) map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(thunderFile(g)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func bepinexLib(g *Game) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(g.dir(), "winhttp.dll")
	}
	return filepath.Join(g.dir(), "doorstop_libs", "libdoorstop_x64.so")
}

func bepinexDir(g *Game, kind, name string) string {
	return filepath.Join(g.dir(), "BepInEx", kind, name)
}

// thunderTarget range un fichier du paquet comme le font les gestionnaires de mods.
func thunderTarget(g *Game, name string) func(string) (string, bool) {
	return func(f string) (string, bool) {
		if name == bepinex {
			f, ok := strings.CutPrefix(f, "BepInExPack_Valheim/")
			keep := strings.HasPrefix(f, "BepInEx/config/") && fileExists(filepath.Join(g.dir(), filepath.FromSlash(f)))
			return f, ok && !keep && !strings.HasSuffix(f, "/") && !strings.HasSuffix(f, ".sh")
		}
		if strings.HasSuffix(f, "/") {
			return "", false
		}
		f = strings.TrimPrefix(f, "BepInEx/")
		top, rest, sub := strings.Cut(f, "/")
		switch kind := strings.ToLower(top); {
		case sub && kind == "config":
			f = path.Join("BepInEx/config", rest)
			return f, !fileExists(filepath.Join(g.dir(), filepath.FromSlash(f))) // réglages gardés
		case sub && (kind == "plugins" || kind == "patchers"):
			return path.Join("BepInEx", kind, name, rest), true
		}
		return path.Join("BepInEx/plugins", name, f), true
	}
}

// syncValheim met le dossier du serveur en accord avec la configuration (serveur arrêté).
func syncValheim(ctx context.Context, g *Game, c *GameConfig, log io.Writer) error {
	if !c.BepInEx {
		if err := os.Remove(filepath.Join(g.dir(), "winhttp.dll")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err // sous Windows, sa seule présence charge les mods
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	state, wanted := thunderState(g), map[string]bool{}
	var errs []error
	var need func(name string)
	need = func(name string) {
		if wanted[name] {
			return
		}
		wanted[name] = true
		ready := fileExists(bepinexLib(g))
		if name != bepinex {
			ready = fileExists(bepinexDir(g, "plugins", name)) || fileExists(bepinexDir(g, "patchers", name))
		}
		deps := loadDeps(g, name)
		if state[name] == "" || !ready {
			m, err := findThunder(ctx, name)
			if err == nil {
				deps = m.Latest.Deps
				err = installThunder(ctx, g, m, log)
			}
			if err != nil {
				errs = append(errs, err)
			} else {
				state[name] = m.Latest.Version
			}
		}
		for _, d := range deps { // « Auteur-Nom-1.2.3 »
			if i := strings.LastIndex(d, "-"); i > 0 && reThunder.MatchString(d[:i]) {
				need(d[:i])
			}
		}
	}
	need(bepinex)
	for _, n := range c.ThunderMods {
		need(n)
	}
	for n := range state {
		if !wanted[n] && reThunder.MatchString(n) {
			for _, k := range []string{"plugins", "patchers"} {
				if err := os.RemoveAll(bepinexDir(g, k, n)); err != nil {
					errs = append(errs, err)
				}
			}
			fmt.Fprintln(log, "Mod retiré :", n)
			delete(state, n)
		}
	}
	if err := writeJSON(thunderFile(g), state); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// loadDeps relit les dépendances d'un mod déjà installé, sans accès à Internet.
func loadDeps(g *Game, name string) []string {
	var m struct{ Dependencies []string }
	if b, err := os.ReadFile(filepath.Join(bepinexDir(g, "plugins", name), "manifest.json")); err == nil {
		_ = json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &m)
	}
	return m.Dependencies
}

func installThunder(ctx context.Context, g *Game, m thunderMod, log io.Writer) error {
	fmt.Fprintln(log, "Téléchargement du mod", m.Name, m.Latest.Version)
	tmp := filepath.Join(baseDir, "tmp", "mod-"+m.Name+".zip")
	if err := download(ctx, m.Latest.URL, tmp, nil, ""); err != nil {
		return fmt.Errorf("%s : %w", m.Name, err)
	}
	defer os.Remove(tmp)
	if m.Name != bepinex {
		for _, k := range []string{"plugins", "patchers"} {
			if err := os.RemoveAll(bepinexDir(g, k, m.Name)); err != nil {
				return err
			}
		}
	}
	if err := unzip(tmp, g.dir(), thunderTarget(g, m.Name)); err != nil {
		return fmt.Errorf("%s : %w", m.Name, err)
	}
	return nil
}

func valheimModsHelp() []string {
	return []string{
		"« Chaque joueur » : tous doivent installer le même mod, dans la même version,",
		"avec le gestionnaire r2modman. Impossible sur console (Xbox, PS5, Switch).",
		"Les versions restent fixes. Pour les mettre à jour : luncher mods valheim maj",
	}
}

func printThunder(g *Game, c *GameConfig) {
	state, shown, cat := thunderState(g), map[string]bool{bepinex: true}, ""
	line := func(name, desc string) {
		mark := "   "
		if slices.Contains(c.ThunderMods, name) {
			mark = col(cOK, " ✔ ")
			desc += " " + state[name]
		}
		fmt.Printf("  %s%s %s\n", mark, col(cNum, pad(name, 45)), col(cDim, desc))
	}
	for _, m := range modList(g) {
		if m.Cat != cat {
			cat = m.Cat
			fmt.Println(col(cTitle, "\n   "+cat))
		}
		shown[m.Name] = true
		line(m.Name, m.Desc)
	}
	title := false
	for _, n := range c.ThunderMods {
		if !shown[n] {
			if !title {
				title = true
				fmt.Println(col(cTitle, "\n   Ajoutés par vous"))
			}
			line(n, "version")
		}
	}
	fmt.Println()
}

// changeThunder vérifie chaque nom, enregistre la liste et redémarre le serveur.
func changeThunder(g *Game, how string, names []string) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	for _, n := range names {
		n = fullModName(g, n)
		i := slices.IndexFunc(c.ThunderMods, func(x string) bool { return strings.EqualFold(x, n) })
		switch {
		case i >= 0 && how != "ajouter":
			ok("%s sera retiré (ses réglages sont gardés)", c.ThunderMods[i])
			c.ThunderMods = slices.Delete(c.ThunderMods, i, i+1)
		case i < 0 && how == "retirer":
			return fmt.Errorf("mod %s absent", n)
		case i < 0:
			m, err := findThunder(ctx, n)
			if err != nil {
				return err
			}
			if m.Name != bepinex {
				c.ThunderMods = append(c.ThunderMods, m.Name)
			}
			c.BepInEx = true
			ok("%s %s sera installé", m.Name, m.Latest.Version)
		}
	}
	if err := saveConfig(g, c); err != nil {
		return err
	}
	return applyThunder(g)
}

func applyThunder(g *Game) error {
	if serviceActive(g) {
		return doControl(g, "restart")
	}
	ok("Appliqué au prochain démarrage du serveur")
	return nil
}

// renewThunder oublie les versions installées : le superviseur reprend les dernières.
func renewThunder(g *Game) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	state := thunderState(g)
	if len(state) == 0 {
		return errors.New("aucun mod installé")
	}
	for n := range state {
		state[n] = ""
	}
	if err := writeJSON(thunderFile(g), state); err != nil {
		return err
	}
	return applyThunder(g)
}
