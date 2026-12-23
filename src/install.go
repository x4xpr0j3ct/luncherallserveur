package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	protonVersion = "GE-Proton10-17" // version éprouvée avec ARK: Survival Ascended
	protonSHA512  = "d21bd48479ab35213a7bf5b7eb87d0f156da16891cdc6bed3665e268811304c20cc9834ff901b9d4e31abc6d10bf6b8066276d32f7c487607270a3a9f975ae2c"
	hytaleJava    = 25
)

// VersionInfo : version installée des jeux hors Steam.
type VersionInfo struct {
	Version string `json:"version"`
	Java    int    `json:"java"`
}

func versionPath(g *Game) string { return filepath.Join(g.dir(), ".luncher-version.json") }

func readVersion(g *Game) VersionInfo {
	var v VersionInfo
	if b, err := os.ReadFile(versionPath(g)); err == nil {
		_ = json.Unmarshal(b, &v)
	}
	return v
}

func installedVersion(g *Game) string {
	if g.ID == "fs25" {
		return fsVersion(g)
	}
	if g.SteamApp == "" {
		return readVersion(g).Version
	}
	b, err := os.ReadFile(filepath.Join(g.dir(), "steamapps", "appmanifest_"+g.SteamApp+".acf"))
	if err != nil {
		return ""
	}
	if g.ID == "rust" {
		return withOxide(g, manifestBuild(string(b)))
	}
	return manifestBuild(string(b))
}

// manifestBuild renvoie le build d'un manifeste Steam, ou "" si l'installation est incomplète.
func manifestBuild(s string) string {
	flags := regexp.MustCompile(`"StateFlags"\s+"(\d+)"`).FindStringSubmatch(s)
	build := regexp.MustCompile(`"buildid"\s+"(\d+)"`).FindStringSubmatch(s)
	if flags == nil || build == nil || flags[1] != "4" || build[1] == "0" {
		return ""
	}
	return build[1]
}

// publicBuild extrait branches.public.buildid de la sortie « app_info_print ».
func publicBuild(s string) string {
	i := strings.Index(s, `"branches"`)
	if i < 0 {
		return ""
	}
	m := regexp.MustCompile(`^"branches"\s*\{\s*"public"\s*\{[^}]*?"buildid"\s+"(\d+)"`).FindStringSubmatch(s[i:])
	if m == nil {
		return ""
	}
	return m[1]
}

// publicTime renvoie la date de sortie de ce build.
func publicTime(s string) time.Time {
	if i := strings.Index(s, `"branches"`); i >= 0 {
		if m := regexp.MustCompile(`^"branches"\s*\{\s*"public"\s*\{[^}]*?"timeupdated"\s+"(\d+)"`).FindStringSubmatch(s[i:]); m != nil {
			n, _ := strconv.ParseInt(m[1], 10, 64)
			return time.Unix(n, 0)
		}
	}
	return time.Time{}
}

// latestVersion interroge l'éditeur pour connaître la dernière version publiée.
func latestVersion(ctx context.Context, g *Game, c *GameConfig, log io.Writer) (string, error) {
	switch {
	case g.SteamApp != "":
		if err := ensureSteamCMD(ctx, log); err != nil {
			return "", err
		}
		ctx, stop := context.WithTimeout(ctx, 2*time.Minute) // SteamCMD est peut-être occupé par un autre jeu
		defer stop()
		for range 2 {
			cctx, cancel := context.WithTimeout(ctx, time.Minute)
			var out []byte
			_ = withLock(cctx, "steamcmd", func() error {
				out, _ = steamCMD(cctx, "+login", "anonymous", "+app_info_update", "1", "+app_info_print", g.SteamApp, "+quit").CombinedOutput()
				return nil
			})
			cancel()
			if b := publicBuild(string(out)); b != "" {
				if g.ID == "rust" && c != nil && c.Oxide {
					v, at, err := oxideRelease(ctx)
					if err != nil {
						return "", err
					}
					return oxideTarget(installedVersion(g), b, v, publicTime(string(out)), at, time.Now()), nil
				}
				return b, nil
			}
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
		}
		return "", errors.New("SteamCMD n'a pas renvoyé le numéro de version")
	case g.ID == "factorio":
		return factorioRelease(ctx)
	case g.ID == "terraria":
		v, _, err := terrariaRelease(ctx)
		return v, err
	case g.ID == "vintage":
		v, _, err := vintageRelease(ctx)
		return v, err
	case g.ID == "fs25":
		return "", errors.New("GIANTS ne publie pas le numéro de version ; " + fsNoUpdate)
	case g.ID == "fivem":
		v, _, err := fivemRelease(ctx)
		return v, err
	case g.ID == "minecraft":
		v, _, err := minecraftVersion(ctx, c)
		if err == nil && c.Fabric {
			v += fabricMark
		}
		return v, err
	default:
		out, err := hytaleDownloader(ctx, log, 15*time.Minute, "-print-version", "-skip-update-check")
		if err != nil {
			return "", err
		}
		if v := hytaleVersion(out); v != "" {
			return v, nil
		}
		return "", errors.New("version Hytale illisible")
	}
}

func hytaleVersion(out string) string {
	if m := regexp.MustCompile(`\d{4}\.\d{2}\.\d{2}-[A-Za-z0-9]+`).FindAllString(out, -1); len(m) > 0 {
		return m[len(m)-1]
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if reVer.MatchString(last) && strings.ContainsAny(last, "0123456789") {
		return last
	}
	return ""
}

// installGame installe ou met à jour les fichiers du jeu (serveur arrêté).
func installGame(ctx context.Context, g *Game, c *GameConfig, log io.Writer) error {
	if err := os.MkdirAll(g.dir(), 0o750); err != nil {
		return err
	}
	switch {
	case g.SteamApp != "":
		if err := ensureSteamCMD(ctx, log); err != nil {
			return err
		}
		if g.ID == "rust" {
			return installRust(ctx, g, c, log)
		}
		login := "anonymous"
		if g.SteamLogin {
			if c == nil || c.SteamUser == "" {
				return errors.New(g.Name + " : compte Steam non connecté, lancez « luncher installer " + g.ID + " »")
			}
			login = c.SteamUser
		}
		if err := steamInstall(ctx, g, log, login); err != nil {
			return err
		}
		if g.WindowsBin && runtime.GOOS == "linux" {
			return ensureProton(ctx, log)
		}
		return nil
	case g.ID == "fs25":
		return errors.New("jeu à installer avec votre clé : lancez « luncher installer 8 »")
	case g.ID == "fivem":
		return installFiveM(ctx, g, log)
	case g.ID == "factorio":
		return installFactorio(ctx, g, log)
	case g.ID == "terraria":
		return installTerraria(ctx, g, log)
	case g.ID == "vintage":
		return installVintage(ctx, g, log)
	case g.ID == "minecraft":
		return installMinecraft(ctx, g, c, log)
	default:
		return installHytale(ctx, g, log)
	}
}

// ensureRuntime réinstalle Proton ou Java s'ils ont disparu.
func ensureRuntime(ctx context.Context, g *Game, log io.Writer) error {
	if g.WindowsBin && runtime.GOOS == "linux" {
		return ensureProton(ctx, log)
	}
	if g.usesJava() {
		return ensureJava(ctx, readVersion(g).Java, log)
	}
	if major := dotnetMajor(filepath.Join(g.dir(), "serveur")); g.ID == "vintage" && major != "" {
		return ensureDotnet(ctx, major, log)
	}
	return nil
}

// --- SteamCMD ---------------------------------------------------------------

func steamDir() string { return filepath.Join(baseDir, "steamcmd") }

func ensureSteamCMD(ctx context.Context, log io.Writer) error {
	const base = "https://steamcdn-a.akamaihd.net/client/installer/"
	bin, archive := "steamcmd.sh", "steamcmd_linux.tar.gz"
	if runtime.GOOS == "windows" {
		bin, archive = "steamcmd.exe", "steamcmd.zip"
	}
	if _, err := os.Stat(filepath.Join(steamDir(), bin)); err == nil {
		return nil
	}
	// Plusieurs services partagent SteamCMD : un seul l'installe à la fois.
	return withLock(ctx, "steamcmd", func() error {
		if _, err := os.Stat(filepath.Join(steamDir(), bin)); err == nil {
			return nil
		}
		fmt.Fprintln(log, "Téléchargement de SteamCMD...")
		tmp := filepath.Join(baseDir, "tmp", archive)
		if err := download(ctx, base+archive, tmp, nil, ""); err != nil {
			return err
		}
		defer os.Remove(tmp)
		if strings.HasSuffix(archive, ".zip") {
			return unzip(tmp, steamDir(), nil)
		}
		return untarGz(tmp, steamDir())
	})
}

func steamCMD(ctx context.Context, args ...string) *exec.Cmd {
	bin := "steamcmd.sh"
	if runtime.GOOS == "windows" {
		bin = "steamcmd.exe"
	}
	cmd := exec.CommandContext(ctx, filepath.Join(steamDir(), bin), args...)
	cmd.Dir = steamDir()
	prepareChild(cmd)
	return cmd
}

func steamInstall(ctx context.Context, g *Game, log io.Writer, login ...string) error {
	user := "anonymous"
	if len(login) > 0 {
		user = login[0]
	}
	args := []string{}
	if g.WindowsBin && runtime.GOOS != "windows" {
		args = append(args, "+@sSteamCmdForcePlatformType", "windows")
	}
	if user != "anonymous" {
		args = append(args, "+@NoPromptForPassword", "1") // sans terminal : échouer plutôt qu'attendre
	}
	args = append(args, "+force_install_dir", g.dir(), "+login", user)
	if g.ID == "l4d2" && runtime.GOOS == "linux" {
		// Steam refuse le téléchargement Linux direct : on passe d'abord par la version Windows.
		args = append([]string{"+@sSteamCmdForcePlatformType", "windows"}, args...)
		args = append(args, "+app_update", g.SteamApp, "+@sSteamCmdForcePlatformType", "linux")
	}
	args = append(args, "+app_update", g.SteamApp, "validate", "+quit")
	return withLock(ctx, "steamcmd", func() error {
		var err error
		for try := 1; try <= 4; try++ { // SteamCMD échoue souvent une fois après sa propre mise à jour
			cmd := steamCMD(ctx, args...)
			cmd.Stdout, cmd.Stderr = log, log
			err = cmd.Run()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == nil && installedVersion(g) != "" {
				linkSteamClient(log)
				return nil
			}
			fmt.Fprintf(log, "SteamCMD : essai %d/4 non abouti (%v)\n", try, err)
			sleep(ctx, 5*time.Second)
		}
		if gb := freeDiskGB(baseDir); gb >= 0 && gb < 2 {
			return errors.New("espace disque insuffisant pour terminer le téléchargement")
		}
		return fmt.Errorf("SteamCMD n'a pas pu installer le jeu (dernier résultat : %v)", err)
	})
}

// linkSteamClient copie steamclient.so là où les serveurs Linux le cherchent.
func linkSteamClient(log io.Writer) {
	if runtime.GOOS != "linux" {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	for dir, src := range map[string]string{"sdk64": "linux64", "sdk32": "linux32"} {
		b, err := os.ReadFile(filepath.Join(steamDir(), src, "steamclient.so"))
		if err == nil {
			dst := filepath.Join(home, ".steam", dir)
			if err = os.MkdirAll(dst, 0o755); err == nil {
				err = os.WriteFile(filepath.Join(dst, "steamclient.so"), b, 0o755)
			}
		}
		if err != nil {
			fmt.Fprintln(log, "Avertissement steamclient.so :", err)
		}
	}
}

// --- Proton (jeux Windows sous Linux) ---------------------------------------

func protonDir() string { return filepath.Join(baseDir, "proton", protonVersion) }

func ensureProton(ctx context.Context, log io.Writer) error {
	if fileExists(filepath.Join(protonDir(), "proton")) {
		return nil
	}
	return withLock(ctx, "proton", func() error {
		if _, err := os.Stat(filepath.Join(protonDir(), "proton")); err == nil {
			return nil
		}
		fmt.Fprintln(log, "Téléchargement de", protonVersion, "(environ 500 Mo)...")
		tmp := filepath.Join(baseDir, "tmp", protonVersion+".tar.gz")
		url := "https://github.com/GloriousEggroll/proton-ge-custom/releases/download/" + protonVersion + "/" + protonVersion + ".tar.gz"
		if err := download(ctx, url, tmp, sha512.New(), protonSHA512); err != nil {
			return err
		}
		defer os.Remove(tmp)
		part := filepath.Join(baseDir, "proton", ".extraction")
		os.RemoveAll(part)
		if err := os.MkdirAll(part, 0o750); err != nil {
			return err
		}
		// tar gère les liens symboliques et physiques de Proton
		if out, err := exec.CommandContext(ctx, "tar", "-xzf", tmp, "-C", part).CombinedOutput(); err != nil {
			return fmt.Errorf("extraction de Proton : %w %s", err, out)
		}
		if err := os.Rename(filepath.Join(part, protonVersion), protonDir()); err != nil {
			return err
		}
		return os.RemoveAll(part)
	})
}

func protonPrefix(g *Game) string { return filepath.Join(baseDir, "proton", "prefix-"+g.ID) }

func wrapProton(g *Game, s startSpec) (startSpec, error) {
	proton := filepath.Join(protonDir(), "proton")
	if _, err := os.Stat(proton); err != nil {
		return s, errors.New("Proton n'est pas installé")
	}
	client := filepath.Join(baseDir, "proton", "steam")
	run := filepath.Join(baseDir, "proton", "run")
	for _, d := range []string{protonPrefix(g), client, run} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return s, err
		}
	}
	if g.ID == "ark" { // fichier livré par erreur, fait planter le serveur sous Proton
		os.Remove(filepath.Join(s.Dir, "steamclient64.dll"))
	}
	s.Args = append([]string{"run", s.Path}, s.Args...)
	s.Path = proton
	s.Env = append(s.Env, "STEAM_COMPAT_DATA_PATH="+protonPrefix(g), "STEAM_COMPAT_CLIENT_INSTALL_PATH="+client,
		"XDG_RUNTIME_DIR="+run, "WINEDEBUG=-all")
	return s, nil
}

// --- Java -------------------------------------------------------------------

func javaDir(major int) string { return filepath.Join(baseDir, "java", itoa(major)) }

func javaBinary(major int) (string, error) {
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	p := filepath.Join(javaDir(major), "bin", name)
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("Java %d n'est pas installé", major)
	}
	return p, nil
}

func ensureJava(ctx context.Context, major int, log io.Writer) error {
	if _, err := javaBinary(major); err == nil {
		return nil
	}
	return withLock(ctx, "java", func() error {
		if _, err := javaBinary(major); err == nil {
			return nil
		}
		fmt.Fprintf(log, "Téléchargement de Java %d (Eclipse Temurin)...\n", major)
		var rel []struct {
			Binary struct {
				Package struct{ Name, Link, Checksum string }
			}
		}
		for _, kind := range []string{"jre", "jdk"} {
			u := fmt.Sprintf("https://api.adoptium.net/v3/assets/latest/%d/hotspot?architecture=x64&image_type=%s&os=%s&vendor=eclipse", major, kind, runtime.GOOS)
			if err := getJSON(ctx, u, &rel); err == nil && len(rel) > 0 {
				break
			} else if kind == "jdk" {
				return fmt.Errorf("Java %d introuvable chez Adoptium (%v)", major, err)
			}
		}
		pkg := rel[0].Binary.Package
		if pkg.Checksum == "" {
			return errors.New("somme de contrôle Java absente")
		}
		tmp := filepath.Join(baseDir, "tmp", filepath.Base(pkg.Name))
		if err := download(ctx, pkg.Link, tmp, sha256.New(), pkg.Checksum); err != nil {
			return err
		}
		defer os.Remove(tmp)
		part := filepath.Join(baseDir, "java", ".extraction")
		os.RemoveAll(part)
		var err error
		if strings.HasSuffix(tmp, ".zip") {
			err = unzip(tmp, part, nil)
		} else {
			err = untarGz(tmp, part)
		}
		if err != nil {
			return err
		}
		entries, err := os.ReadDir(part)
		if err != nil || len(entries) != 1 {
			return errors.New("archive Java inattendue")
		}
		os.RemoveAll(javaDir(major))
		if err := os.Rename(filepath.Join(part, entries[0].Name()), javaDir(major)); err != nil {
			return err
		}
		return os.RemoveAll(part)
	})
}

// --- Minecraft --------------------------------------------------------------

func minecraftVersion(ctx context.Context, c *GameConfig) (id, url string, err error) {
	var m struct {
		Latest   struct{ Release string }
		Versions []struct{ ID, URL string }
	}
	if err = getJSON(ctx, "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json", &m); err != nil {
		return
	}
	id = c.Version
	if id == "" || id == "latest" {
		id = m.Latest.Release
	}
	for _, v := range m.Versions {
		if v.ID == id {
			return id, v.URL, nil
		}
	}
	return "", "", fmt.Errorf("version Minecraft %q inconnue", id)
}

func installMinecraft(ctx context.Context, g *Game, c *GameConfig, log io.Writer) error {
	id, url, err := minecraftVersion(ctx, c)
	if err != nil {
		return err
	}
	var v struct {
		JavaVersion struct{ MajorVersion int }
		Downloads   struct{ Server struct{ URL, SHA1 string } }
	}
	if err := getJSON(ctx, url, &v); err != nil {
		return err
	}
	if v.Downloads.Server.URL == "" {
		return fmt.Errorf("Minecraft %s n'a pas de serveur officiel", id)
	}
	if v.JavaVersion.MajorVersion == 0 {
		v.JavaVersion.MajorVersion = 8
	}
	if err := ensureJava(ctx, v.JavaVersion.MajorVersion, log); err != nil {
		return err
	}
	fmt.Fprintln(log, "Téléchargement de Minecraft", id)
	if err := download(ctx, v.Downloads.Server.URL, filepath.Join(g.dir(), "server.jar"), sha1.New(), v.Downloads.Server.SHA1); err != nil {
		return err
	}
	if c.Fabric {
		if err := installFabric(ctx, g, id, log); err != nil {
			return err
		}
		id += fabricMark
	}
	return writeJSON(versionPath(g), VersionInfo{id, v.JavaVersion.MajorVersion})
}

// Fabric charge les mods Minecraft. La marque fait partie du numéro de version
// installé : activer ou couper Fabric déclenche donc la réinstallation du serveur.
const fabricMark = " Fabric"

func isFabric(version string) bool { return strings.HasSuffix(version, fabricMark) }

func installFabric(ctx context.Context, g *Game, id string, log io.Writer) error {
	const meta = "https://meta.fabricmc.net/v2/versions/"
	var loaders []struct {
		Loader struct {
			Version string
			Stable  bool
		}
	}
	var installers []struct {
		Version string
		Stable  bool
	}
	if err := getJSON(ctx, meta+"loader/"+id, &loaders); err != nil {
		return fmt.Errorf("Fabric : %w", err)
	}
	if err := getJSON(ctx, meta+"installer", &installers); err != nil {
		return fmt.Errorf("Fabric : %w", err)
	}
	if len(loaders) == 0 || len(installers) == 0 {
		return fmt.Errorf("Fabric n'existe pas encore pour Minecraft %s", id)
	}
	loader, installer := loaders[0].Loader.Version, installers[0].Version
	for _, l := range loaders { // la plus récente en premier
		if l.Loader.Stable {
			loader = l.Loader.Version
			break
		}
	}
	for _, i := range installers {
		if i.Stable {
			installer = i.Version
			break
		}
	}
	fmt.Fprintln(log, "Téléchargement de Fabric", loader)
	if err := os.MkdirAll(filepath.Join(g.dir(), "mods"), 0o750); err != nil {
		return err
	}
	return download(ctx, meta+"loader/"+id+"/"+loader+"/"+installer+"/server/jar", filepath.Join(g.dir(), "fabric.jar"), nil, "")
}

// pinMinecraft fixe la version : les mods ne marchent que pour la leur.
func pinMinecraft(ctx context.Context, g *Game, c *GameConfig) error {
	if c.Version != "" && c.Version != "latest" {
		return nil
	}
	if v := strings.TrimSuffix(installedVersion(g), fabricMark); v != "" {
		c.Version = v
		return nil
	}
	v, _, err := minecraftVersion(ctx, c)
	if err == nil {
		c.Version = v
	}
	return err
}

// --- Hytale -----------------------------------------------------------------

func hytaleDownloader(ctx context.Context, log io.Writer, timeout time.Duration, args ...string) (string, error) {
	dir := filepath.Join(baseDir, "hytale")
	name := "hytale-downloader-" + runtime.GOOS + "-amd64"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(dir, name)
	if _, err := os.Stat(bin); err != nil {
		fmt.Fprintln(log, "Téléchargement de l'outil officiel Hytale...")
		tmp := filepath.Join(baseDir, "tmp", "hytale-downloader.zip")
		if err := download(ctx, "https://downloader.hytale.com/hytale-downloader.zip", tmp, nil, ""); err != nil {
			return "", err
		}
		defer os.Remove(tmp)
		if err := unzip(tmp, dir, nil); err != nil {
			return "", err
		}
		if err := os.Chmod(bin, 0o755); err != nil {
			return "", err
		}
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, args...)
	cmd.Dir = dir
	prepareChild(cmd)
	var out strings.Builder
	w := io.MultiWriter(&out, log) // même objet pour les deux flux : écritures sérialisées par exec
	cmd.Stdout, cmd.Stderr = w, w
	err := cmd.Run()
	if cctx.Err() == context.DeadlineExceeded {
		return "", errors.New("connexion au compte Hytale en attente : ouvrez le journal et validez le lien affiché")
	}
	if err != nil {
		return "", fmt.Errorf("outil Hytale : %w", err)
	}
	return out.String(), nil
}

func installHytale(ctx context.Context, g *Game, log io.Writer) error {
	if err := ensureJava(ctx, hytaleJava, log); err != nil {
		return err
	}
	out, err := hytaleDownloader(ctx, log, 15*time.Minute, "-print-version", "-skip-update-check")
	if err != nil {
		return err
	}
	ver := hytaleVersion(out)
	if ver == "" {
		return errors.New("version Hytale illisible")
	}
	tmp := filepath.Join(baseDir, "tmp", "hytale-server.zip")
	os.Remove(tmp)
	defer os.Remove(tmp)
	if _, err := hytaleDownloader(ctx, log, 2*time.Hour, "-download-path", tmp, "-skip-update-check"); err != nil {
		return err
	}
	if err := unzip(tmp, g.dir(), func(name string) (string, bool) { return hytaleTarget(g.dir(), name) }); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(g.dir(), "Server", "HytaleServer.jar")); err != nil {
		return errors.New("archive Hytale inattendue : HytaleServer.jar absent")
	}
	return writeJSON(versionPath(g), VersionInfo{ver, hytaleJava})
}

// hytaleTarget protège les données du serveur lors d'une mise à jour.
func hytaleTarget(root, name string) (string, bool) {
	name = strings.TrimPrefix(name, "game/")
	parts := strings.Split(name, "/")
	if len(parts) > 1 && parts[0] == "Server" {
		switch parts[1] {
		case "universe", "config.json", "permissions.json", "whitelist.json", "bans.json", "mods", "logs", "backups":
			if _, err := os.Stat(filepath.Join(root, "Server", parts[1])); err == nil {
				return "", false
			}
		}
	}
	return name, true
}

// --- Outils -----------------------------------------------------------------

var httpClient = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 20 * time.Second,
	ResponseHeaderTimeout: 60 * time.Second, ForceAttemptHTTP2: true}}

func httpGet(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "game-server-installer")
	r, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("%s : réponse %s", url, r.Status)
	}
	return r, nil
}

func getJSON(ctx context.Context, url string, v any) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	r, err := httpGet(ctx, url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// download télécharge vers dst (remplacement atomique) et vérifie la somme si fournie.
func download(ctx context.Context, url, dst string, h hash.Hash, want string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	var err error
	for try := range 3 {
		if try > 0 {
			sleep(ctx, 5*time.Second)
		}
		if err = downloadOnce(ctx, url, dst, h, want); err == nil || ctx.Err() != nil {
			return err
		}
	}
	return err
}

func downloadOnce(ctx context.Context, url, dst string, h hash.Hash, want string) error {
	r, err := httpGet(ctx, url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	part := dst + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	defer os.Remove(part)
	var w io.Writer = f
	if h != nil {
		h.Reset()
		w = io.MultiWriter(f, h)
	}
	count := &progressCounter{name: filepath.Base(dst), total: r.ContentLength}
	_, err = io.Copy(io.MultiWriter(w, count), r.Body)
	reportProgress(count.name, count.done, count.total, true)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if h != nil && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return fmt.Errorf("somme de contrôle incorrecte pour %s", filepath.Base(dst))
	}
	return os.Rename(part, dst)
}

func safeJoin(root, name string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return "", fmt.Errorf("chemin dangereux dans l'archive : %q", name)
	}
	return filepath.Join(root, filepath.FromSlash(name)), nil
}

func unzip(src, dst string, target func(string) (string, bool)) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, e := range z.File {
		name := strings.ReplaceAll(e.Name, `\`, "/")
		if target != nil {
			var ok bool
			if name, ok = target(name); !ok {
				continue
			}
		}
		if strings.Trim(name, "/") == "" {
			continue
		}
		p, err := safeJoin(dst, name)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(p, 0o750); err != nil {
				return err
			}
			continue
		}
		if !e.Mode().IsRegular() {
			continue
		}
		r, err := e.Open()
		if err != nil {
			return err
		}
		err = extractFile(p, r, e.Mode().Perm()|0o640)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractFile(p string, r io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func untarGz(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	t := tar.NewReader(gz)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if filepath.Clean(h.Name) == "." {
			continue
		}
		p, err := safeJoin(dst, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(p, 0o750)
		case tar.TypeReg:
			err = extractFile(p, t, os.FileMode(h.Mode).Perm()|0o640)
		case tar.TypeSymlink:
			if !filepath.IsLocal(filepath.Join(filepath.Dir(h.Name), h.Linkname)) || filepath.IsAbs(h.Linkname) {
				return fmt.Errorf("lien dangereux dans l'archive : %q", h.Name)
			}
			if err = os.MkdirAll(filepath.Dir(p), 0o750); err == nil {
				err = os.Symlink(h.Linkname, p)
			}
		}
		if err != nil {
			return err
		}
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
