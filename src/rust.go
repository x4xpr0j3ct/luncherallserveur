package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Mods Rust : des plugins .cs publiés sur uMod, chargés par Oxide. Le numéro de
// version installé contient celui d'Oxide : une nouveauté de Rust ou d'Oxide
// déclenche donc la même mise à jour.

const oxideMark = " Oxide "

var rePlugin = regexp.MustCompile(`^[A-Za-z0-9_]{1,60}$`)

func isOxide(version string) bool         { return strings.Contains(version, oxideMark) }
func oxideFile(g *Game) string            { return filepath.Join(g.dir(), ".luncher-oxide") }
func pluginDir(g *Game) string            { return filepath.Join(g.dir(), "oxide", "plugins") }
func pluginPath(g *Game, n string) string { return filepath.Join(pluginDir(g), n+".cs") }

// withOxide complète le build Steam installé avec la version d'Oxide.
func withOxide(g *Game, build string) string {
	if b, err := os.ReadFile(oxideFile(g)); err == nil && build != "" {
		return build + oxideMark + strings.TrimSpace(string(b))
	}
	return build
}

func oxideRelease(ctx context.Context) (version string, at time.Time, err error) {
	var r struct {
		Version string    `json:"latest_release_version"`
		At      time.Time `json:"latest_release_at_atom"`
	}
	if err = getJSON(ctx, "https://umod.org/games/rust.json", &r); err != nil {
		return "", at, fmt.Errorf("Oxide : %w", err)
	}
	if !regexp.MustCompile(`^\d+(\.\d+)+$`).MatchString(r.Version) {
		return "", at, errors.New("Oxide : version illisible")
	}
	return r.Version, r.At, nil
}

// oxideTarget : Oxide sort souvent quelques heures après Rust. Pendant 24 heures au
// plus, on garde le Rust installé plutôt que de casser les plugins.
func oxideTarget(installed, build, oxide string, steamAt, oxideAt, now time.Time) string {
	old, _, _ := strings.Cut(installed, oxideMark)
	if old != "" && old != build && steamAt.After(oxideAt) && now.Sub(steamAt) < 24*time.Hour {
		build = old
	}
	return build + oxideMark + oxide
}

// installRust télécharge Oxide avant de toucher au jeu, puis le pose par-dessus.
func installRust(ctx context.Context, g *Game, c *GameConfig, log io.Writer) error {
	tmp, version := filepath.Join(baseDir, "tmp", "oxide.zip"), ""
	if c.Oxide {
		v, _, err := oxideRelease(ctx)
		if err != nil {
			return err
		}
		name := "Oxide.Rust-linux.zip"
		if runtime.GOOS == "windows" {
			name = "Oxide.Rust.zip"
		}
		fmt.Fprintln(log, "Téléchargement d'Oxide", v)
		if err := download(ctx, "https://github.com/OxideMod/Oxide.Rust/releases/download/"+v+"/"+name, tmp, nil, ""); err != nil {
			return fmt.Errorf("Oxide : %w", err)
		}
		defer os.Remove(tmp)
		version = v
	}
	if err := os.Remove(oxideFile(g)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := steamInstall(ctx, g, log); err != nil { // remet aussi les fichiers officiels
		return err
	}
	if version == "" {
		return nil
	}
	if err := unzip(tmp, g.dir(), nil); err != nil {
		return fmt.Errorf("Oxide : %w", err)
	}
	if err := writeFile(oxideFile(g), []byte(version+"\n")); err != nil {
		return err
	}
	updatePlugins(ctx, g, log)
	return nil
}

// --- Plugins -----------------------------------------------------------------

type plugin struct {
	Name     string `json:"name"`
	URL      string `json:"download_url"`
	Version  string `json:"latest_release_version"`
	Checksum string `json:"latest_release_version_checksum"`
}

// patientJSON patiente quand le site répond « trop de demandes ».
func patientJSON(ctx context.Context, url string, v any) (err error) {
	for try := range 5 {
		if try > 0 {
			sleep(ctx, 15*time.Second)
		}
		if err = getJSON(ctx, url, v); err == nil || ctx.Err() != nil || !strings.Contains(err.Error(), " 429 ") {
			return err
		}
	}
	return err
}

var reCamel = regexp.MustCompile(`([a-z0-9])([A-Z])|([A-Z])([A-Z][a-z])`)

// findPlugin cherche d'abord par titre (« AntiOfflineRaid » : « Anti Offline Raid »).
func findPlugin(ctx context.Context, name string) (plugin, error) {
	if !rePlugin.MatchString(name) {
		return plugin{}, fmt.Errorf("nom de plugin invalide : %s", name)
	}
	p, err := searchPlugin(ctx, name, reCamel.ReplaceAllString(name, "$1$3 $2$4"))
	if errors.Is(err, errNoPlugin) {
		p, err = searchPlugin(ctx, name, name)
	}
	if errors.Is(err, errNoPlugin) {
		err = fmt.Errorf("plugin %q introuvable sur https://umod.org", name)
	}
	return p, err
}

var errNoPlugin = errors.New("plugin introuvable")

func searchPlugin(ctx context.Context, name, query string) (p plugin, err error) {
	for page := 1; page <= 5; page++ {
		var r struct {
			Data []plugin
			Last int `json:"last_page"`
		}
		q := url.Values{"query": {query}, "page": {itoa(page)}, "sort": {"title"}, "sortdir": {"asc"}, "categories[0]": {"rust"}}
		if err = patientJSON(ctx, "https://umod.org/plugins/search.json?"+q.Encode(), &r); err != nil {
			return
		}
		for _, x := range r.Data {
			if strings.EqualFold(x.Name, name) {
				if !rePlugin.MatchString(x.Name) || !strings.HasPrefix(x.URL, "https://umod.org/plugins/") || len(x.Checksum) != 40 {
					return p, fmt.Errorf("%s : réponse uMod inattendue", name)
				}
				return x, nil
			}
		}
		if page >= r.Last {
			break
		}
	}
	return p, errNoPlugin
}

// pluginSums retient l'empreinte des fichiers posés par le programme : un plugin
// modifié à la main n'est jamais remplacé.
func pluginSums(g *Game) map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(g.dir(), ".luncher-plugins.json")); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func savePluginSums(g *Game, m map[string]string) error {
	return writeJSON(filepath.Join(g.dir(), ".luncher-plugins.json"), m)
}

func fileSum(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha1.Sum(b))
}

var reRequires = regexp.MustCompile(`(?m)^\s*//\s*Requires\s*:\s*(.+?)\s*$`)

func requiredPlugins(src string) (l []string) {
	for _, m := range reRequires.FindAllStringSubmatch(src, -1) {
		for _, n := range strings.Split(m[1], ",") {
			l = append(l, strings.TrimSpace(n))
		}
	}
	return
}

// addPlugin télécharge un plugin et ceux dont il a besoin.
func addPlugin(ctx context.Context, g *Game, name string, log io.Writer) error {
	p, err := findPlugin(ctx, name)
	if err != nil {
		return err
	}
	tmp := filepath.Join(baseDir, "tmp", "plugin-"+p.Name+".cs")
	if err := download(ctx, p.URL, tmp, sha1.New(), p.Checksum); err != nil {
		return fmt.Errorf("%s : %w", p.Name, err)
	}
	defer os.Remove(tmp)
	b, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(pluginDir(g), 0o750); err != nil {
		return err
	}
	if err := giveToService(pluginDir(g)); err != nil { // et « oxide », son parent
		return err
	}
	sums := pluginSums(g)
	sums[p.Name] = p.Checksum
	if err := writeFile(pluginPath(g, p.Name), b); err != nil {
		return err
	}
	if err := savePluginSums(g, sums); err != nil {
		return err
	}
	fmt.Fprintf(log, "  Plugin %s %s installé\n", p.Name, p.Version)
	for _, n := range requiredPlugins(string(b)) {
		if rePlugin.MatchString(n) && !fileExists(pluginPath(g, n)) {
			if err := addPlugin(ctx, g, n, log); err != nil {
				return fmt.Errorf("%s a besoin de %s : %w", p.Name, n, err)
			}
		}
	}
	return nil
}

// removePlugin garde les réglages et les données du plugin.
func removePlugin(g *Game, name string) error {
	if !rePlugin.MatchString(name) {
		return fmt.Errorf("nom de plugin invalide : %s", name)
	}
	for _, n := range installedPlugins(g) {
		if strings.EqualFold(n, name) {
			if err := os.Remove(pluginPath(g, n)); err != nil {
				return err
			}
			sums := pluginSums(g)
			delete(sums, n)
			return savePluginSums(g, sums)
		}
	}
	return fmt.Errorf("plugin %s absent", name)
}

func installedPlugins(g *Game) (l []string) {
	files, _ := filepath.Glob(filepath.Join(pluginDir(g), "*.cs"))
	for _, f := range files {
		l = append(l, strings.TrimSuffix(filepath.Base(f), ".cs"))
	}
	return
}

// updatePlugins met à jour les plugins posés par le programme ; un échec n'arrête rien.
func updatePlugins(ctx context.Context, g *Game, log io.Writer) {
	sums := pluginSums(g)
	for _, n := range installedPlugins(g) {
		if sums[n] == "" || fileSum(pluginPath(g, n)) != sums[n] {
			continue
		}
		p, err := findPlugin(ctx, n)
		if err == nil && p.Checksum != sums[n] {
			err = addPlugin(ctx, g, n, log)
		}
		if err != nil {
			fmt.Fprintf(log, "  Plugin %s non vérifié : %v\n", n, err)
		}
	}
}

func rustModsHelp() []string {
	return []string{
		"Un plugin ajouté est chargé tout seul, sans redémarrage.",
		"Droit à donner aux joueurs (menu 11, ou « luncher commande rust ... ») :",
		"  oxide.grant group default DROIT       pour tous les joueurs",
		"  oxide.grant user STEAMID DROIT        pour une seule personne",
	}
}

func printPlugins(g *Game) {
	have, cat := installedPlugins(g), ""
	for _, m := range modList(g) {
		if m.Cat != cat {
			cat = m.Cat
			fmt.Println(col(cTitle, "\n   "+cat))
		}
		name, perm, _ := strings.Cut(m.Name, "|")
		mark := "   "
		if i := slices.Index(have, name); i >= 0 {
			mark, have = col(cOK, " ✔ "), slices.Delete(have, i, i+1)
		}
		fmt.Printf("  %s%s %s%s\n", mark, col(cNum, pad(name, 23)), pad(m.Desc, 44), col(cDim, perm))
	}
	if len(have) > 0 {
		fmt.Println(col(cTitle, "\n   Autres plugins installés"))
		for _, n := range have {
			fmt.Printf("  %s%s\n", col(cOK, " ✔ "), col(cNum, n))
		}
	}
	fmt.Println()
}

// changePlugins ajoute ou retire des plugins par leur nom ; sans sens imposé, il
// inverse chaque choix. Oxide est activé au premier ajout.
func changePlugins(g *Game, how string, names []string) error {
	if err := needInstalled(g); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	for _, n := range names {
		has := slices.ContainsFunc(installedPlugins(g), func(x string) bool { return strings.EqualFold(x, n) })
		if how == "retirer" || (how == "" && has) {
			if err := removePlugin(g, n); err != nil {
				return err
			}
			ok("Plugin %s retiré (ses réglages sont gardés)", n)
			continue
		}
		if err := addPlugin(ctx, g, n, os.Stdout); err != nil {
			return err
		}
	}
	if how == "retirer" {
		return nil
	}
	c, err := loadConfig(g)
	if err != nil || c.Oxide || len(installedPlugins(g)) == 0 {
		return err
	}
	return setLoader(g, true)
}
