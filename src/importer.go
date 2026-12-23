package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/nwaples/rardecode/v2"
)

// Importer une sauvegarde : l'utilisateur dépose un dossier ou une archive avec
// WinSCP, le programme reconnaît la partie (parties.go) et la met à sa place.

func importDir(g *Game) string { return filepath.Join(baseDir, "importer", g.ID) }

// makeImportDir crée le dossier de dépôt, ouvert au compte utilisé dans WinSCP.
func makeImportDir(g *Game) error {
	d := importDir(g)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	return giveToCaller(d)
}

// --- Archives ---------------------------------------------------------------

var (
	reLaterPart = regexp.MustCompile(`(?i)\.part0*([2-9]|[1-9]\d+)\.rar$`)
	// archives qui font partie des sauvegardes : ne jamais les ouvrir
	reGameZip = regexp.MustCompile(`(?i)(^SaveData|_Latest|^[0-9A-F]{32}_.*)\.zip$`)
)

func isArchive(name string) bool {
	n := strings.ToLower(name)
	return (strings.HasSuffix(n, ".zip") && !reGameZip.MatchString(name)) || (strings.HasSuffix(n, ".rar") && !reLaterPart.MatchString(n))
}

// unpack décompresse une archive .zip ou .rar en gardant les dates.
func unpack(src, dst string) error {
	put := func(name string, mode fs.FileMode, date time.Time, r func() (io.ReadCloser, error)) error {
		name = strings.TrimLeft(strings.ReplaceAll(name, `\`, "/"), "/")
		if !mode.IsRegular() || name == "" {
			return nil
		}
		p, err := safeJoin(dst, name)
		if err != nil {
			return err
		}
		in, err := r()
		if err != nil {
			return err
		}
		defer in.Close()
		if err := extractFile(p, in, 0o640); err != nil {
			return err
		}
		if !date.IsZero() {
			_ = os.Chtimes(p, date, date)
		}
		return nil
	}
	if strings.HasSuffix(strings.ToLower(src), ".zip") {
		z, err := zip.OpenReader(src)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, e := range z.File {
			if e.Flags&1 != 0 {
				return errors.New("archive protégée par un mot de passe")
			}
			if strings.HasSuffix(strings.ReplaceAll(e.Name, `\`, "/"), "/") {
				continue
			}
			if err := put(e.Name, e.Mode(), e.Modified, e.Open); err != nil {
				return err
			}
		}
		return nil
	}
	r, err := rardecode.OpenReader(src)
	if err != nil {
		return rarError(err)
	}
	defer r.Close()
	for {
		h, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return rarError(err)
		}
		if h.IsDir {
			continue
		}
		if err := put(h.Name, h.Mode(), h.ModificationTime, func() (io.ReadCloser, error) { return io.NopCloser(r), nil }); err != nil {
			return rarError(err)
		}
	}
}

// skipPart : la suite d'une archive est lue avec son premier morceau, qui doit être là.
func skipPart(p string) error {
	stem := reLaterPart.ReplaceAllString(filepath.Base(p), "")
	l, _ := os.ReadDir(filepath.Dir(p))
	for _, d := range l {
		if ok, _ := regexp.MatchString(`(?i)^`+regexp.QuoteMeta(stem)+`\.part0*1\.rar$`, d.Name()); ok {
			return nil
		}
	}
	return errors.New("il manque le premier morceau : " + stem + ".part1.rar")
}

func rarError(err error) error {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, io.ErrUnexpectedEOF) {
		return errors.New("archive incomplète : il manque un morceau, ou le transfert s'est arrêté")
	}
	if errors.Is(err, rardecode.ErrArchiveEncrypted) || errors.Is(err, rardecode.ErrArchivedFileEncrypted) || errors.Is(err, rardecode.ErrBadPassword) {
		return errors.New("archive protégée par un mot de passe")
	}
	return err
}

// gather réunit dans une seule vue les fichiers déposés et le contenu des archives.
func gather(src, work string) (t saveTree, err error) {
	st, err := os.Stat(src)
	if err != nil {
		return t, err
	}
	base := src
	if !st.IsDir() {
		base = filepath.Dir(src)
	}
	n := 0
	var walk func(root, base string, depth int) error
	walk = func(root, base string, depth int) error {
		files := 0
		_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				files++
			}
			return nil
		})
		return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			name := strings.ToLower(d.Name())
			// un .zip rangé dans une partie lui appartient (datapacks, mods) : seul celui déposé à la racine est ouvert
			outer := files == 1 || (depth == 0 && filepath.Dir(p) == base && !fileExists(filepath.Join(base, "level.dat")))
			other := strings.HasSuffix(name, ".7z") || strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz")
			switch {
			case strings.HasSuffix(name, ".filepart"):
				return fmt.Errorf("le transfert de %s n'est pas terminé", strings.TrimSuffix(d.Name(), ".filepart"))
			case regexp.MustCompile(`\.z\d\d$`).MatchString(name):
				return errors.New("archive .zip en plusieurs morceaux non prise en charge : découpez-la en .rar")
			case reLaterPart.MatchString(name):
				return skipPart(p)
			case other && outer:
				return fmt.Errorf("%s : format non pris en charge, refaites l'archive en .rar ou en .zip", d.Name())
			case isArchive(d.Name()) && depth < 2 && (outer || strings.HasSuffix(name, ".rar")):
				n++
				// le nom de l'archive remplace celui du dossier, si elle ne contient que des fichiers
				stem := regexp.MustCompile(`(?i)(\.part0*1)?\.(rar|zip)$`).ReplaceAllString(d.Name(), "")
				out := filepath.Join(work, itoa(n))
				fmt.Printf("  Décompression de %s...\n", d.Name())
				if err := unpack(p, filepath.Join(out, stem)); err != nil {
					return fmt.Errorf("%s : %w", d.Name(), err)
				}
				return walk(out, out, depth+1)
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			t = append(t, saveFile{Path: p, Rel: filepath.ToSlash(rel), Time: info.ModTime()})
			return nil
		})
	}
	if err = walk(src, base, 0); err != nil {
		if os.IsNotExist(err) {
			err = nil
		}
		return t, err
	}
	return t, nil
}

// --- Mise en place ----------------------------------------------------------

type copyOp struct{ Src, Dst string } // fichier par fichier

// saveFound est une partie reconnue, avec tout ce qu'il faut pour l'installer.
type saveFound struct {
	Label  string
	Time   time.Time
	Copy   []copyOp
	Remove []string // anciens fichiers ou dossiers du serveur, à écarter d'abord
	Set    func(*GameConfig) error
	Notes  []string
}

// apply remplace la partie du serveur (arrêté). En cas d'échec, tout est remis en place.
func (s *saveFound) apply(g *Game, c *GameConfig, work string) (err error) {
	stage, old := filepath.Join(work, "pret"), filepath.Join(work, "avant")
	if err := errors.Join(os.RemoveAll(stage), os.RemoveAll(old), os.MkdirAll(stage, 0o750), os.MkdirAll(old, 0o750)); err != nil {
		return err
	}
	for i, op := range s.Copy { // copie d'abord : un disque plein ne casse rien
		if err := copyFile(op.Src, filepath.Join(stage, itoa(i))); err != nil {
			return err
		}
	}
	before := *c
	type move struct{ from, to string }
	var done []move
	var added []string
	defer func() {
		if err == nil {
			return
		}
		*c = before
		for _, p := range added {
			_ = os.Remove(p)
		}
		for i := len(done) - 1; i >= 0; i-- {
			_ = os.RemoveAll(done[i].from) // ne contient plus que ce qui vient d'être copié
			if e := os.Rename(done[i].to, done[i].from); e != nil {
				err = fmt.Errorf("%w ; ancien fichier gardé dans %s (%v)", err, done[i].to, e)
			}
		}
	}()
	aside := func(p string) error {
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			return nil
		}
		to := filepath.Join(old, itoa(len(done)))
		if err := os.Rename(p, to); err != nil {
			return err
		}
		done = append(done, move{p, to})
		return nil
	}
	for _, p := range s.Remove {
		if err := aside(p); err != nil {
			return err
		}
	}
	for i, op := range s.Copy {
		if err := os.MkdirAll(filepath.Dir(op.Dst), 0o750); err != nil {
			return err
		}
		if err := aside(op.Dst); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(stage, itoa(i)), op.Dst); err != nil {
			return err
		}
		added = append(added, op.Dst)
		if err := giveUp(op.Dst); err != nil {
			return err
		}
	}
	if s.Set != nil {
		if err := s.Set(c); err != nil {
			return err
		}
	}
	return saveConfig(g, c)
}

// giveUp donne au compte de service un fichier et les dossiers créés au-dessus.
func giveUp(p string) error {
	for strings.HasPrefix(p, baseDir+string(filepath.Separator)) {
		if err := giveToService(p); err != nil {
			return err
		}
		p = filepath.Dir(p)
		if p == filepath.Join(baseDir, "servers") || p == filepath.Join(baseDir, "proton") {
			return nil
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	if err := extractFile(dst, in, 0o640); err != nil {
		return err
	}
	return os.Chtimes(dst, st.ModTime(), st.ModTime())
}

// --- Dialogue ---------------------------------------------------------------

func importHelp(g *Game) {
	who, h := callerName(), saveHelp[g.ID]
	fmt.Println()
	fmt.Println("  " + col(cTitle, "1. Sur votre PC, prenez :"))
	for _, l := range h {
		fmt.Println("     " + l)
	}
	fmt.Println("     Un dossier, ou une archive .rar ou .zip : elle sera décompressée ici.")
	if who != "" {
		fmt.Println("  " + col(cTitle, "2. Ouvrez WinSCP") + ", avec la même adresse et le même mot de passe que PuTTY :")
		fmt.Printf("     protocole SFTP, port 22, utilisateur %s\n", who)
	} else {
		fmt.Println("  " + col(cTitle, "2. Copiez-la sur cette machine") + " (Bureau à distance ou WinSCP)")
	}
	fmt.Println("  " + col(cTitle, "3. Déposez votre sauvegarde exactement dans ce dossier :"))
	fmt.Println("\n     " + col(cOK, importDir(g)) + "\n")
}

// chooseSave montre où déposer la sauvegarde, puis attend et vérifie. Résultat nil : abandon.
func chooseSave(g *Game, c *GameConfig, o installOpts, work string) (*saveFound, error) {
	src := o.File
	wait := src == ""
	if wait {
		src = importDir(g)
		if err := makeImportDir(g); err != nil {
			return nil, err
		}
		importHelp(g)
	}
	for {
		if wait && ask("Entrée quand le transfert est fini, 0 pour continuer sans sauvegarde :") == "0" {
			return nil, nil
		}
		if err := os.RemoveAll(work); err != nil {
			return nil, err
		}
		t, err := gather(src, work)
		if err == nil && len(t) == 0 {
			err = fmt.Errorf("aucun fichier dans %s", src)
		}
		var l []saveFound
		if err == nil {
			l, err = findSaves(g, c, t)
		}
		if err != nil {
			if !wait {
				return nil, err
			}
			bad(err)
			continue
		}
		sort.SliceStable(l, func(i, j int) bool { return l[i].Time.After(l[j].Time) })
		n := 0
		if len(l) > 1 {
			fmt.Println("  Plusieurs parties trouvées, la plus récente en premier :")
			for i, s := range l {
				fmt.Printf("   %s %s · %s\n", col(cNum, pad("["+itoa(i+1)+"]", 5)), s.Label, s.Time.Local().Format("02/01/2006 15:04"))
			}
			n = o.Partie
			switch {
			case n == 0 && (o.Yes || !hasKeyboard()):
				return nil, errors.New("précisez laquelle : partie 1, 2...")
			case n == 0:
				_, _ = fmt.Sscan(askDefault("Laquelle ?", "1"), &n)
			}
			if n < 1 || n > len(l) {
				if !wait {
					return nil, errors.New("cette partie n'existe pas")
				}
				bad(errors.New("choix inconnu"))
				continue
			}
			n--
		}
		ok("Sauvegarde reconnue : %s · %s", l[n].Label, l[n].Time.Local().Format("02/01/2006 15:04"))
		for _, s := range l[n].Notes {
			fmt.Println(col(cDim, "    "+s))
		}
		return &l[n], nil
	}
}

func importWork(g *Game) string { return filepath.Join(baseDir, "tmp", "import-"+g.ID) }

// importSave remplace la partie d'un serveur déjà installé.
func importSave(g *Game, o installOpts) error {
	if g.NoImport {
		return fmt.Errorf("pas d'import automatique pour %s : copiez vos fichiers avec WinSCP, serveur arrêté, dans %s", g.Name, g.dir())
	}
	if err := needInstalled(g); err != nil {
		return err
	}
	c, err := loadConfig(g)
	if err != nil {
		return err
	}
	if serviceActive(g) && installedVersion(g) == "" {
		return errors.New("le jeu est en cours d'installation, réessayez dans un instant")
	}
	work := importWork(g)
	defer func() {
		if !hasFiles(filepath.Join(work, "avant")) || err == nil {
			_ = os.RemoveAll(work)
		}
	}()
	var s *saveFound
	if s, err = chooseSave(g, c, o, work); err != nil || s == nil {
		return err
	}
	if !o.Yes && !confirm("Remplacer la partie du serveur ? L'actuelle sera d'abord sauvegardée.") {
		return nil
	}
	running := serviceActive(g)
	if running {
		fmt.Println("  Arrêt propre en cours (jusqu'à 2 minutes)...")
		if err = serviceStop(g); err != nil {
			return err
		}
		if c, err = loadConfig(g); err != nil {
			return err
		}
	}
	if err = backup(g, c); err == nil {
		if l := listBackups(g); len(l) > 0 {
			err = giveToService(l[len(l)-1])
		}
	}
	if err != nil {
		err = fmt.Errorf("sauvegarde de la partie actuelle : %w ; rien n'a été changé", err)
	} else {
		err = s.apply(g, c, work)
	}
	if running { // même après un échec : l'ancienne partie est en place
		err = errors.Join(err, serviceStart(g))
	}
	if err != nil {
		return err
	}
	ok("Sauvegarde installée. L'ancienne partie est dans %s", backupDir(g))
	if !running {
		fmt.Println("  Il reste à démarrer le serveur : luncher demarrer", g.ID)
	}
	if o.File == "" {
		forgetDrop(g)
	}
	return nil
}

// forgetDrop propose de vider le dossier de dépôt, pour ne pas réimporter une vieille partie.
func forgetDrop(g *Game) {
	if confirm("Supprimer du serveur la copie déposée avec WinSCP ?") {
		if err := os.RemoveAll(importDir(g)); err != nil {
			warn("%v", err)
		}
	}
}

// worldName lit le nom d'un monde Windrose dans son archive.
func worldName(p string) string {
	z, err := zip.OpenReader(p)
	if err != nil {
		return ""
	}
	defer z.Close()
	for _, e := range z.File {
		if path.Base(strings.ReplaceAll(e.Name, `\`, "/")) != "WorldDescription.json" {
			continue
		}
		r, err := e.Open()
		if err != nil {
			return ""
		}
		defer r.Close()
		var d struct {
			World struct {
				Name string `json:"WorldName"`
			} `json:"WorldDescription"`
		}
		_ = json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&d)
		return strings.Map(func(r rune) rune {
			if r < ' ' || r == 0x7f {
				return -1
			}
			return r
		}, d.World.Name)
	}
	return ""
}
