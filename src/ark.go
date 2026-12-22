package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Réglages avancés d'ARK (GameUserSettings.ini et Game.ini).
//
// ARK réécrit GameUserSettings.ini quand il s'arrête : une modification faite
// pendant qu'il tourne serait perdue. Le menu prépare donc une copie, que le
// superviseur met en place entre l'arrêt et le démarrage du serveur.

//go:embed ark_options.tsv
var arkTSV string

// ArkOption : une ligne de ark_options.tsv.
type ArkOption struct{ Cat, File, Section, Key, Type, Default, Label string }

func arkOptions() (opts []ArkOption, cats []string) {
	for _, l := range strings.Split(strings.TrimSpace(arkTSV), "\n") {
		f := strings.Split(strings.TrimRight(l, "\r"), "\t")
		for len(f) < 7 {
			f = append(f, "")
		}
		o := ArkOption{f[0], f[1], f[2], f[3], f[4], f[5], f[6]}
		if len(cats) == 0 || cats[len(cats)-1] != o.Cat {
			cats = append(cats, o.Cat)
		}
		opts = append(opts, o)
	}
	return
}

func findArkOption(key string) *ArkOption {
	opts, _ := arkOptions()
	for i := range opts {
		if strings.EqualFold(opts[i].Key, key) {
			return &opts[i]
		}
	}
	return nil
}

var arkFiles = map[string]string{"gus": "GameUserSettings.ini", "game": "Game.ini"}

func arkLive(kind string) string {
	return filepath.Join(findGame("ark").dir(), "ShooterGame", "Saved", "Config", "WindowsServer", arkFiles[kind])
}

func arkPending(kind string) string { return filepath.Join(baseDir, "config", "ark", arkFiles[kind]) }

func arkHasPending() bool { return fileExists(arkPending("gus")) || fileExists(arkPending("game")) }

// arkRead rend le texte à jour : modification en attente, sinon fichier du serveur.
func arkRead(kind string) (string, error) {
	b, err := os.ReadFile(arkPending(kind))
	if os.IsNotExist(err) {
		b, err = os.ReadFile(arkLive(kind))
	}
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return strings.ReplaceAll(decodeText(b), "\r\n", "\n"), nil
}

func arkStage(kind, text string) error {
	b := []byte(text)
	if !isASCII(text) {
		b = encodeUTF16(text)
	}
	return writeFile(arkPending(kind), b)
}

// arkApplyPending est appelé par le superviseur, serveur arrêté.
func arkApplyPending() error {
	for kind := range arkFiles {
		b, err := os.ReadFile(arkPending(kind))
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			err = writeFile(arkLive(kind), b)
		}
		if err == nil {
			err = os.Remove(arkPending(kind))
		}
		if err != nil {
			return fmt.Errorf("%s : %w", arkFiles[kind], err)
		}
	}
	return nil
}

func iniGet(text, section, key string) (string, bool) {
	in := false
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = strings.EqualFold(t, "["+section+"]")
			continue
		}
		if k, v, ok := strings.Cut(t, "="); in && ok && strings.EqualFold(strings.TrimSpace(k), key) {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// iniUnset retire une clé : le jeu reprend alors sa valeur par défaut.
func iniUnset(text, section, key string) string {
	in := false
	var out []string
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = strings.EqualFold(t, "["+section+"]")
		} else if k, _, ok := strings.Cut(t, "="); in && ok && strings.EqualFold(strings.TrimSpace(k), key) {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// parse convertit la saisie (« oui », « 20:00 », « 2,5 ») au format d'ARK.
func (o ArkOption) parse(in string) (string, error) {
	in = strings.TrimSpace(in)
	if strings.ContainsAny(in, "\r\n\x00") {
		return "", errors.New("une seule ligne est autorisée")
	}
	switch o.Type {
	case "bool":
		switch strings.ToLower(in) {
		case "o", "oui", "1", "true", "on", "vrai":
			return "True", nil
		case "n", "non", "0", "false", "off", "faux":
			return "False", nil
		}
		return "", errors.New("répondez oui ou non")
	case "nombre":
		in = strings.Replace(in, ",", ".", 1)
		if _, err := strconv.ParseFloat(in, 64); err != nil || strings.ContainsAny(in, "xXnNiIpP_") {
			return "", errors.New("un nombre est attendu, par exemple 2 ou 1.5")
		}
	case "heure":
		if !reTime.MatchString(in) {
			return "", errors.New("format attendu : HH:MM, par exemple 20:00")
		}
		h, _ := strconv.Atoi(in[:2])
		m, _ := strconv.Atoi(in[3:])
		return itoa(h*3600 + m*60), nil
	}
	return in, nil
}

func (o ArkOption) show(v string) string {
	switch o.Type {
	case "bool":
		if strings.EqualFold(v, "true") {
			return "oui"
		} else if strings.EqualFold(v, "false") {
			return "non"
		}
	case "heure":
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return fmt.Sprintf("%02d:%02d", int(f)/3600%24, int(f)/60%60)
		}
	}
	return v
}

// arkSet prépare des modifications ; une valeur vide remet l'option par défaut.
func arkSet(kv [][2]string) error {
	texts := map[string]string{}
	for _, p := range kv {
		o := findArkOption(p[0])
		if o == nil {
			return fmt.Errorf("option ARK inconnue : %s", p[0])
		}
		if _, ok := texts[o.File]; !ok {
			t, err := arkRead(o.File)
			if err != nil {
				return err
			}
			texts[o.File] = t
		}
		if p[1] == "" {
			texts[o.File] = iniUnset(texts[o.File], o.Section, o.Key)
			continue
		}
		v, err := o.parse(p[1])
		if err != nil {
			return fmt.Errorf("%s : %w", o.Key, err)
		}
		texts[o.File] = iniSet(texts[o.File], o.Section, o.Key, v)
	}
	for kind, t := range texts {
		if err := arkStage(kind, t); err != nil {
			return err
		}
	}
	return nil
}

func arkMode(mode, from, to string) error {
	switch mode {
	case "pvp":
		return arkSet([][2]string{{"serverPVE", "non"}, {"bAutoPvETimer", "non"}})
	case "pve":
		return arkSet([][2]string{{"serverPVE", "oui"}, {"bAutoPvETimer", "non"}})
	case "horaires":
		return arkSet([][2]string{{"serverPVE", "non"}, {"bAutoPvETimer", "oui"}, {"bAutoPvEUseSystemTime", "oui"},
			{"AutoPvEStartTimeSeconds", from}, {"AutoPvEStopTimeSeconds", to}})
	}
	return errors.New("mode attendu : pvp, pve ou horaires")
}

// arkEdit ouvre une copie du fichier dans un éditeur de texte.
func arkEdit(kind string) error {
	text, err := arkRead(kind)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "luncher-ini-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, arkFiles[kind])
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		return err
	}
	editor := "notepad.exe"
	if runtime.GOOS != "windows" {
		editor = ""
		for _, e := range []string{"nano", "vim", "vi"} {
			if f, err := exec.LookPath(e); err == nil {
				editor = f
				break
			}
		}
		if editor == "" {
			return errors.New("aucun éditeur trouvé : installez nano (sudo apt install nano)")
		}
	}
	cmd := exec.Command(editor, p)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	out := strings.ReplaceAll(decodeText(b), "\r\n", "\n")
	if out == text {
		return errors.New("fichier inchangé")
	}
	return arkStage(kind, out)
}
