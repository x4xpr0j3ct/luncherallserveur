package main

import (
	"bytes"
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
	"strconv"
	"strings"
	"time"
)

// Reconnaissance des sauvegardes de chaque jeu, et leur place sur le serveur.

type saveFile struct {
	Path string // sur le disque
	Rel  string // chemin déposé, avec des /
	Time time.Time
}

func (f saveFile) name() string { return path.Base(f.Rel) }
func (f saveFile) dir() string  { return path.Dir(f.Rel) }

type saveTree []saveFile

// under rend les fichiers d'un dossier ; Rel devient relatif à ce dossier.
func (t saveTree) under(dir string) (l saveTree) {
	for _, f := range t {
		if dir == "." {
			l = append(l, f)
		} else if r, ok := strings.CutPrefix(f.Rel, dir+"/"); ok {
			f.Rel = r
			l = append(l, f)
		}
	}
	return
}

// dirsWith : dossiers contenant directement un fichier dont le nom correspond.
func (t saveTree) dirsWith(re *regexp.Regexp) (l []string) {
	for _, f := range t {
		if re.MatchString(f.name()) && !slices.Contains(l, f.dir()) {
			l = append(l, f.dir())
		}
	}
	return
}

func (t saveTree) has(rel string) bool {
	return slices.ContainsFunc(t, func(f saveFile) bool { return f.Rel == rel })
}

func (t saveTree) hasName(names ...string) bool {
	return slices.ContainsFunc(t, func(f saveFile) bool {
		return slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, f.name()) })
	})
}

// put ajoute à la partie les fichiers de l, dans le dossier dst.
func (s *saveFound) put(l saveTree, dst string, skip func(rel string) bool) {
	for _, f := range l {
		if skip != nil && skip(f.Rel) {
			continue
		}
		s.Copy = append(s.Copy, copyOp{f.Path, filepath.Join(dst, filepath.FromSlash(f.Rel))})
		if f.Time.After(s.Time) {
			s.Time = f.Time
		}
	}
}

func hasPart(p string, part string) bool {
	return slices.ContainsFunc(strings.Split(p, "/"), func(s string) bool { return strings.EqualFold(s, part) })
}

func re(s string) *regexp.Regexp { return regexp.MustCompile(`(?i)^(` + s + `)$`) }

var (
	reArkMap    = regexp.MustCompile(`^(\w+_WP)\.ark$`)
	reArkBackup = regexp.MustCompile(`(?i)(_\d\d\.\d\d\.\d{4}_.*\.ark|\.bak|\.tmp|\.arkrbf)$`)
	reRustSave  = regexp.MustCompile(`^proceduralmap\.(\d+)\.(\d+)\.(\d+)\.sav$`)
	reValDir    = re(`_main\..*\.(db2|fwl2)`)
	reValDB     = regexp.MustCompile(`(?i)^(.+)\.db$`)
	reEnshNew   = regexp.MustCompile(`^world(\d+)\.ksd$`)
	reEnshOld   = regexp.MustCompile(`^([0-9a-f]{8})(-\d|-index|_info)?$`)
	reWindrose  = regexp.MustCompile(`(?i)^([0-9A-F]{32})_.*_Latest\.zip$`)
	reGUID      = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)
	reSevenMap  = regexp.MustCompile(`^(Navezgane|Pregen\w*)$`)
)

const charNote = "Les personnages restent sur le PC de chaque joueur."

// findSaves reconnaît les parties présentes dans les fichiers déposés.
func findSaves(g *Game, c *GameConfig, t saveTree) (l []saveFound, err error) {
	d := g.dir()
	add := func(s saveFound) { l = append(l, s) }
	switch g.ID {
	case "ark":
		for _, f := range t {
			m := reArkMap.FindStringSubmatch(f.name())
			if m == nil {
				continue
			}
			dst := filepath.Join(d, "ShooterGame", "Saved", "SavedArks", m[1])
			s := saveFound{Label: "carte " + m[1], Remove: []string{dst}, Notes: []string{
				"Le personnage de l'hôte d'une partie solo ne suit pas toujours : mettez vos objets dans des coffres."},
				Set: func(c *GameConfig) error { c.World = m[1]; return nil }}
			s.put(t.under(f.dir()), dst, func(r string) bool {
				return reArkBackup.MatchString(r) || (reArkMap.MatchString(path.Base(r)) && r != f.name())
			})
			add(s)
		}
	case "minecraft":
		if slices.ContainsFunc(t.dirsWith(re(`level\.dat`)), func(p string) bool {
			return len(t.under(path.Join(p, "db"))) > 0 && !t.has(path.Join(p, "session.lock"))
		}) {
			return nil, errors.New("c'est un monde Bedrock (console, téléphone) : ce serveur est pour Minecraft Java")
		}
		dst := filepath.Join(d, c.World)
		for _, p := range t.dirsWith(re(`level\.dat`)) {
			if strings.HasSuffix(p, "_nether") || strings.HasSuffix(p, "_the_end") {
				continue
			}
			s := saveFound{Label: "monde " + shown(p), Remove: []string{dst},
				Notes: []string{"La version de Minecraft du serveur doit être la même que la vôtre, ou plus récente.", "Un monde avec des mods a besoin des mêmes mods sur le serveur."}}
			s.put(t.under(p), dst, nil)
			if p != "." { // serveurs Paper et Spigot : Nether et End à côté du monde
				s.put(t.under(p+"_nether/DIM-1"), filepath.Join(dst, "DIM-1"), nil)
				s.put(t.under(p+"_the_end/DIM1"), filepath.Join(dst, "DIM1"), nil)
			}
			add(s)
		}
	case "palworld":
		for _, p := range t.dirsWith(re(`Level\.sav`)) {
			if hasPart(p, "backup") {
				continue
			}
			id := path.Base(p)
			if !reGUID.MatchString(id) {
				id = strings.ToUpper(randomHex(32))
			}
			dst := filepath.Join(d, "Pal", "Saved", "SaveGames", "0", id)
			sys := "LinuxServer"
			if runtime.GOOS == "windows" {
				sys = "WindowsServer"
			}
			s := saveFound{Label: "monde " + shown(p), Remove: []string{dst}, Notes: []string{
				"L'hôte d'une partie solo ou coop recommence un personnage : mettez ses objets dans des coffres avant."},
				Set: func(*GameConfig) error {
					return iniFile(filepath.Join(d, "Pal", "Saved", "Config", sys, "GameUserSettings.ini"), "", "/Script/Pal.PalGameLocalSettings", "DedicatedServerName", id)
				}}
			// WorldOption.sav ferait ignorer les réglages du serveur
			s.put(t.under(p), dst, func(r string) bool { return strings.EqualFold(r, "WorldOption.sav") || hasPart(path.Dir(r), "backup") })
			add(s)
		}
		if len(l) == 0 && t.hasName("containers.index") {
			return nil, errors.New("sauvegarde Xbox / Game Pass : son format ne marche pas sur un serveur")
		}
	case "rust":
		dst := filepath.Join(d, "server", "luncher")
		for _, f := range t {
			m := reRustSave.FindStringSubmatch(f.name())
			if m == nil {
				continue
			}
			size, _ := strconv.Atoi(m[1])
			seed, _ := strconv.Atoi(m[2])
			old, _ := filepath.Glob(filepath.Join(dst, "proceduralmap.*"))
			players, _ := filepath.Glob(filepath.Join(dst, "player.*"))
			s := saveFound{Label: fmt.Sprintf("carte %d, graine %d", size, seed), Remove: append(old, players...),
				Notes: []string{"Rust ignore une sauvegarde faite avant le dernier « wipe » obligatoire (premier jeudi du mois)."},
				Set:   func(c *GameConfig) error { c.World, c.Seed, c.WorldSize = "Procedural Map", seed, size; return nil }}
			stem := strings.TrimSuffix(f.name(), ".sav")
			s.put(t.under(f.dir()), dst, func(r string) bool {
				return !strings.HasPrefix(r, stem+".") && !regexp.MustCompile(`^(player\..*|cfg/(users|bans)\.cfg)$`).MatchString(r)
			})
			add(s)
		}
	case "valheim":
		dst := filepath.Join(d, "sauvegardes", "worlds_local")
		world := func(name string) saveFound {
			s := saveFound{Label: "monde " + name, Notes: []string{charNote}, Set: func(c *GameConfig) error { c.World = name; return nil }}
			for _, e := range []string{"", ".db", ".fwl", ".db.old", ".fwl.old"} {
				s.Remove = append(s.Remove, filepath.Join(dst, name+e))
			}
			return s
		}
		for _, p := range t.dirsWith(reValDir) { // Valheim 1.0 : un dossier par monde
			name := path.Base(p)
			if strings.Contains(name, "_backup_") {
				continue
			}
			if p == "." {
				return nil, errors.New("déposez le dossier du monde lui-même, pas seulement son contenu : le serveur a besoin de son nom")
			}
			if err := checkWorldName(name); err != nil {
				return nil, err
			}
			s := world(name)
			s.put(t.under(p), filepath.Join(dst, name), nil)
			add(s)
		}
		for _, f := range t { // avant la 1.0 : deux fichiers, convertis par le serveur
			m := reValDB.FindStringSubmatch(f.name())
			if m == nil || strings.Contains(m[1], "_backup_") {
				continue
			}
			i := slices.IndexFunc(t, func(o saveFile) bool { return o.dir() == f.dir() && o.name() == m[1]+".fwl" })
			if i < 0 {
				err = fmt.Errorf("il manque %s.fwl : déposez les deux fichiers du monde", m[1])
				continue
			}
			if err := checkWorldName(m[1]); err != nil {
				return nil, err
			}
			s := world(m[1])
			for _, o := range []saveFile{f, t[i]} {
				o.Rel = o.name()
				s.put(saveTree{o}, dst, nil)
			}
			add(s)
		}
		if len(l) == 0 && err != nil {
			return nil, err
		}
	case "enshrouded":
		l = enshroudedSaves(t, filepath.Join(d, "savegame"))
	case "hytale":
		seen := map[string]bool{}
		for _, f := range t {
			parts := strings.Split(f.Rel, "/")
			i := slices.Index(parts, "worlds")
			if i < 1 || parts[i-1] != "universe" || len(parts) < i+3 {
				continue
			}
			p := strings.Join(parts[:i], "/")
			if seen[p] {
				continue
			}
			seen[p] = true
			dst := filepath.Join(d, "Server", "universe")
			s := saveFound{Label: "partie " + shown(path.Dir(p)), Remove: []string{dst}, Notes: []string{"Une partie avec des mods a besoin des mêmes mods sur le serveur."}}
			s.put(t.under(p), dst, nil)
			add(s)
		}
		if len(l) == 0 { // le dossier d'un seul monde
			for _, p := range t.dirsWith(re(`config\.json`)) {
				if len(t.under(path.Join(p, "chunks"))) == 0 {
					continue
				}
				dst := filepath.Join(d, "Server", "universe", "worlds", "default")
				s := saveFound{Label: "monde " + shown(p), Remove: []string{dst}}
				s.put(t.under(p), dst, nil)
				add(s)
			}
		}
	case "fs25":
		for _, p := range t.dirsWith(re(`careerSavegame\.xml`)) {
			dst := filepath.Join(fsProfile(), "savegame1")
			s := saveFound{Label: "ferme " + shown(p), Remove: []string{dst}, Notes: []string{"Le serveur doit avoir les mêmes mods et DLC que votre partie."},
				Set: func(c *GameConfig) error {
					if err := fsWriteFiles(g, c); err != nil {
						return err
					}
					return editFile(filepath.Join(fsProfile(), "dedicated_server", "dedicatedServerConfig.xml"), "", func(s string) (string, error) {
						return xmlSet(s, "settings", "savegame_index", "1"), nil
					})
				}}
			s.put(t.under(p), dst, nil)
			add(s)
		}
	case "conan":
		dst := filepath.Join(d, "ConanSandbox", "Saved")
		for _, f := range t {
			if !strings.EqualFold(f.name(), "game_0.db") {
				continue
			}
			s := saveFound{Label: "monde " + shown(f.Rel), Notes: []string{"Un monde avec des mods a besoin des mêmes mods sur le serveur."}}
			for _, e := range []string{"", "-wal", "-shm", "-journal"} {
				s.Remove = append(s.Remove, filepath.Join(dst, "game_0.db"+e))
				for _, o := range t {
					if o.dir() == f.dir() && strings.EqualFold(o.name(), "game_0.db"+e) {
						o.Rel = "game_0.db" + e
						s.put(saveTree{o}, dst, nil)
					}
				}
			}
			add(s)
		}
		if len(l) == 0 && t.hasName("game.db", "dlc_siptah.db") {
			return nil, errors.New("sauvegarde de l'ancien Conan (game.db) : ouvrez-la une fois avec le jeu à jour, puis déposez le fichier game_0.db créé à côté")
		}
	case "sonsforest":
		slot := 1
		dst := slotDir(g.data("Saves"), re(`SaveData\.zip|GameStateSaveData\.json`), filepath.Join(g.data("Saves"), "DedicatedServer", "Multiplayer", "0000000001"))
		if n, err := strconv.Atoi(filepath.Base(dst)); err == nil {
			slot = n
		}
		for _, p := range t.dirsWith(re(`SaveData\.zip|GameStateSaveData\.json`)) {
			if hasPart(p, "MultiplayerClient") {
				continue
			}
			s := saveFound{Label: "partie " + shown(p), Remove: []string{dst}, Notes: []string{"L'inventaire et la position des joueurs ne suivent pas toujours : mettez les objets dans des coffres."},
				Set: func(c *GameConfig) error {
					if err := writeGameFiles(g, c); err != nil {
						return err
					}
					return editFile(g.data("dedicatedserver.cfg"), "", func(s string) (string, error) {
						return jsonSet(s, map[string]any{"SaveSlot": slot, "SaveMode": "Continue"})
					})
				}}
			s.put(t.under(p), dst, nil)
			add(s)
		}
	case "forest":
		root := filepath.Join(d, "sauvegardes")
		dst := slotDir(root, re(`__RESUME__`), filepath.Join(root, "Multiplayer", "Slot1"))
		for _, p := range t.dirsWith(re(`__RESUME__`)) {
			if hasPart(p, "cs") { // copie d'un simple invité
				continue
			}
			s := saveFound{Label: "partie " + shown(p), Remove: []string{dst}, Notes: []string{"L'hôte recommence un personnage : mettez ses objets dans des coffres avant."},
				Set: func(c *GameConfig) error {
					if err := writeGameFiles(g, c); err != nil {
						return err
					}
					n := strings.TrimPrefix(strings.ToLower(filepath.Base(dst)), "slot")
					return editFile(forestConfig(g), "", func(s string) (string, error) { return cfgSet(s, "slot", n), nil })
				}}
			s.put(t.under(p), dst, nil)
			add(s)
		}
	case "icarus":
		for _, f := range t {
			if !strings.EqualFold(path.Ext(f.name()), ".json") || !contains(f.Path, "ProspectInfo") || hasPart(f.dir(), "AssociatedProspects") {
				continue
			}
			name := strings.TrimSuffix(f.name(), path.Ext(f.name()))
			dst := g.data("Saved", "PlayerData", "DedicatedServer", "Prospects")
			s := saveFound{Label: "prospect " + name, Notes: []string{charNote}, Set: func(c *GameConfig) error {
				if err := writeGameFiles(g, c); err != nil {
					return err
				}
				return iniFile(g.data("Saved", "Config", "WindowsServer", "ServerSettings.ini"), "", "/Script/Icarus.DedicatedServerSettings",
					"LoadProspect", name, "CreateProspect", "", "ResumeProspect", "True")
			}}
			f.Rel = f.name()
			s.put(saveTree{f}, dst, nil)
			add(s)
		}
	case "7days":
		l, err = sevenSaves(g, c, t)
	case "fivem":
		for _, f := range t {
			i := strings.Index("/"+f.Rel, "/resources/")
			if i < 0 {
				continue
			}
			p := path.Join(f.Rel[:i], "resources")
			s := saveFound{Label: "ressources " + shown(p), Notes: []string{"La base de données (ESX, QBCore, Qbox) s'importe à part, dans MySQL ou MariaDB."}}
			s.put(t.under(p), g.data("resources"), nil)
			if j := slices.IndexFunc(t, func(o saveFile) bool { return o.Rel == path.Join(path.Dir(p), "server.cfg") }); j >= 0 {
				o := t[j]
				o.Rel = "server.cfg"
				s.put(saveTree{o}, g.data(), nil)
			} else {
				s.Notes = append(s.Notes, "Ajoutez « ensure nom-de-la-ressource » dans "+g.data("server.cfg"))
			}
			s.Set = func(c *GameConfig) error { return writeGameFiles(g, c) } // nom, port et clé du serveur
			return []saveFound{s}, nil
		}
	case "ets2":
		for _, p := range t.dirsWith(re(`server_packages\.sii`)) {
			if !t.has(path.Join(p, "server_packages.dat")) {
				return nil, errors.New("il manque server_packages.dat : déposez les deux fichiers")
			}
			s := saveFound{Label: "carte et mods exportés", Notes: []string{"Le serveur Euro Truck n'a pas de partie : la progression reste dans le profil de chaque joueur."}}
			s.put(t.under(p), ets2Drop(), func(r string) bool { return !slices.Contains(ets2Files, r) })
			add(s)
		}
	case "nightingale":
		for _, f := range t {
			i := strings.Index("/"+f.Rel, "/DedicatedServer/Deploy/")
			if i < 0 {
				continue
			}
			p := path.Join(f.Rel[:i], "DedicatedServer")
			dst := filepath.Join(d, "NWX", "Saved", "Offline", "DedicatedServer")
			s := saveFound{Label: "royaumes d'un serveur", Remove: []string{dst}}
			s.put(t.under(p), dst, nil)
			return []saveFound{s}, nil
		}
		return nil, errors.New("une sauvegarde de PC ne se copie pas pour Nightingale. Sur un serveur neuf, connectez-vous le premier\n" +
			"    avec votre personnage : le jeu propose alors d'apporter vos royaumes. Ici, déposez seulement le dossier\n" +
			"    DedicatedServer d'un autre serveur Nightingale")
	case "windrose":
		l, err = windroseSaves(g, t)
	}
	if err == nil && len(l) == 0 {
		err = errors.New("aucune sauvegarde de " + g.Name + " reconnue dans ces fichiers. Il faut :\n    " + strings.Join(saveHelp[g.ID], "\n    "))
	}
	return l, err
}

func shown(p string) string {
	if p == "." || p == "" {
		return "déposé"
	}
	return "« " + path.Base(p) + " »"
}

func checkWorldName(n string) error {
	if !reWorld.MatchString(n) {
		return fmt.Errorf("nom de monde refusé : « %s ». Lettres, chiffres, espaces, ', - et _ seulement", n)
	}
	return nil
}

func contains(p, text string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, 64<<10))
	return bytes.Contains(b, []byte(text))
}

// slotDir : emplacement déjà utilisé par le serveur, ou celui par défaut.
func slotDir(root string, mark *regexp.Regexp, def string) string {
	found := def
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && mark.MatchString(d.Name()) && found == def {
			found = filepath.Dir(p)
		}
		return nil
	})
	return found
}

// enshroudedSaves : world0.ksd depuis la 1.0 ; avant, un code, neuf copies et un index.
// Le serveur ne charge que le premier monde : les autres sont renommés.
func enshroudedSaves(t saveTree, dst string) (l []saveFound) {
	const first = "3ad85aea"
	done := map[string]bool{}
	for _, f := range t {
		if m := reEnshNew.FindStringSubmatch(f.name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			s := saveFound{Label: fmt.Sprintf("monde n° %d (%s)", n+1, f.name()), Remove: []string{dst}, Notes: []string{charNote}}
			f.Rel = "world0.ksd"
			s.put(saveTree{f}, dst, nil)
			l = append(l, s)
			continue
		}
		m := reEnshOld.FindStringSubmatch(f.name())
		if m == nil || done[path.Join(f.dir(), m[1])] {
			continue
		}
		done[path.Join(f.dir(), m[1])] = true
		s := saveFound{Label: "monde " + m[1] + " (avant la 1.0)", Remove: []string{dst}, Notes: []string{charNote,
			"Ancien format, converti par le serveur au premier démarrage. En cas de monde vide, ouvrez-le une fois avec le jeu à jour et recommencez."}}
		set := saveTree{}
		latest := ""
		for _, o := range t {
			if n := reEnshOld.FindStringSubmatch(o.name()); n == nil || n[1] != m[1] || o.dir() != f.dir() {
				continue
			}
			if o.name() == m[1]+"-index" {
				b, _ := os.ReadFile(o.Path)
				var v struct {
					Latest int `json:"latest"`
				}
				if json.Unmarshal(b, &v) == nil && v.Latest > 0 {
					latest = m[1] + "-" + itoa(v.Latest)
				}
			}
			set = append(set, o)
		}
		// la copie la plus récente sert aussi de fichier principal, le seul que lit la conversion
		if i := slices.IndexFunc(set, func(o saveFile) bool { return o.name() == latest }); i >= 0 {
			newest := set[i]
			newest.Rel = m[1]
			set = append(slices.DeleteFunc(set, func(o saveFile) bool { return o.name() == m[1] }), newest)
		}
		main := false
		for i := range set {
			main = main || set[i].name() == m[1]
			set[i].Rel = first + strings.TrimPrefix(set[i].name(), m[1])
		}
		if main {
			s.put(set, dst, nil)
			l = append(l, s)
		}
	}
	return
}

// sevenSaves : Saves/<carte>/<partie>, et GeneratedWorlds/<carte> pour une carte aléatoire.
func sevenSaves(g *Game, c *GameConfig, t saveTree) (l []saveFound, err error) {
	for _, p := range t.dirsWith(re(`main\.ttw`)) {
		game, world := path.Base(p), path.Base(path.Dir(p))
		if p == "." || path.Dir(p) == "." || strings.EqualFold(world, "Saves") {
			return nil, errors.New("déposez tout le dossier Saves (et GeneratedWorlds) : le serveur a besoin du nom de la carte et de la partie")
		}
		if err := errors.Join(checkWorldName(game), checkWorldName(world)); err != nil {
			return nil, err
		}
		dst := g.data("Saves", world, game)
		s := saveFound{Label: "partie « " + game + " », carte " + world, Remove: []string{dst},
			Set: func(c *GameConfig) error { c.World, c.SaveName = world, game; return nil }}
		s.put(t.under(p), dst, nil)
		if !reSevenMap.MatchString(world) {
			var maps []string
			for _, m := range t.dirsWith(re(`map_info\.xml`)) {
				if path.Base(m) == world {
					maps = append(maps, m)
				}
			}
			gen := g.data("GeneratedWorlds", world)
			if len(maps) > 0 {
				s.Remove = append(s.Remove, gen)
				s.put(t.under(maps[0]), gen, nil)
			} else if !fileExists(filepath.Join(gen, "map_info.xml")) && !fileExists(filepath.Join(g.dir(), "Data", "Worlds", world, "map_info.xml")) {
				return nil, fmt.Errorf("il manque la carte « %s » : déposez aussi le dossier GeneratedWorlds de %%APPDATA%%\\7DaysToDie", world)
			}
		}
		l = append(l, s)
	}
	return
}

// windroseSaves : seul compte <ID>_..._Latest.zip, dans RocksDB_v2_Backups. À chaque
// démarrage, le jeu refait la base RocksDB_v2 à partir de cette archive : la copier ne sert à rien.
func windroseSaves(g *Game, t saveTree) (l []saveFound, err error) {
	for _, f := range t {
		m := reWindrose.FindStringSubmatch(f.name())
		if m == nil {
			continue
		}
		id := m[1]
		if d := path.Base(f.dir()); reGUID.MatchString(d) && !strings.EqualFold(d, id) {
			return nil, fmt.Errorf("le dossier %s a été renommé : il doit s'appeler %s", d, id)
		}
		dst := filepath.Join(g.dir(), "R5", "Saved", "SaveProfiles", "Default", "RocksDB_v2_Backups", "Worlds", id)
		label := "monde " + id
		if n := worldName(f.Path); n != "" {
			label = "monde « " + n + " » (" + id[:8] + "...)"
		}
		s := saveFound{Label: label, Remove: []string{dst}, Notes: []string{charNote}, Set: func(c *GameConfig) error {
			if err := writeGameFiles(g, c); err != nil {
				return err
			}
			return editFile(filepath.Join(g.dir(), "R5", "ServerDescription.json"), "", func(s string) (string, error) { return windroseWorld(s, id) })
		}}
		// le dossier du monde, ou l'archive seule
		s.put(t.under(f.dir()), dst, func(r string) bool {
			return !strings.HasPrefix(strings.ToUpper(path.Base(r)), strings.ToUpper(id)) && !reGUID.MatchString(path.Base(f.dir()))
		})
		l = append(l, s)
	}
	if len(l) == 0 && slices.ContainsFunc(t, func(f saveFile) bool {
		return hasPart(f.Rel, "RocksDB_v2") || hasPart(f.Rel, "RocksDB") || f.name() == "CURRENT"
	}) {
		return nil, errors.New("ce n'est pas le bon dossier : RocksDB_v2 et RocksDB ne marchent pas.\n" +
			"    Il faut RocksDB_v2_Backups, dont chaque monde contient un fichier finissant par _Latest.zip.\n" +
			"    S'il n'existe pas : lancez le jeu à jour, ouvrez votre monde une fois, puis quittez par le menu")
	}
	return
}

func windroseWorld(text, id string) (string, error) {
	doc := map[string]any{}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return "", err
	}
	in, valid := doc["ServerDescription_Persistent"].(map[string]any)
	if !valid {
		return "", errors.New("contenu inattendu")
	}
	in["WorldIslandId"] = id
	return jsonSet("", doc)
}

// prepareImport : ce qui doit exister avant de poser les fichiers.
func prepareImport(g *Game, log io.Writer) error {
	if g.ID == "fivem" { // sinon les ressources de base ne seraient plus téléchargées
		if err := os.MkdirAll(g.data(), 0o750); err != nil {
			return err
		}
		return errors.Join(fivemResources(context.Background(), g, fivemData, log), giveTree(g.data("resources")), giveUp(g.data()))
	}
	return nil
}

// giveTree donne au compte de service un dossier et son contenu.
func giveTree(root string) error {
	return filepath.WalkDir(root, func(p string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return giveToService(p)
	})
}

// saveHelp : ce qu'il faut prendre sur le PC.
var saveHelp = map[string][]string{ // jeux 18 à 28 : complété par init dans jeux_survie.go
	"ark":       {`le dossier de la carte, par exemple TheIsland_WP, dans :`, `...\steamapps\common\ARK Survival Ascended\ShooterGame\Saved\SavedArksLocal`},
	"minecraft": {`le dossier de votre monde, dans :`, `%APPDATA%\.minecraft\saves`},
	"palworld":  {`le dossier au nom de 32 lettres et chiffres (il contient Level.sav), dans :`, `%LOCALAPPDATA%\Pal\Saved\SaveGames\<votre numéro Steam>`},
	"rust":      {`le dossier server/<nom> d'un autre serveur (Rust n'a pas de partie solo) :`, `proceduralmap.....sav, proceduralmap.....map et player.....db`},
	"valheim": {`le dossier de votre monde (ou les deux fichiers .db et .fwl), dans :`, `C:\Users\<vous>\AppData\LocalLow\IronGate\Valheim\worlds_local`,
		`Monde absent ? Dans Valheim : Gérer les sauvegardes > Déplacer en local`},
	"enshrouded": {`world0.ksd (world1.ksd pour le 2e monde...), dans :`, `C:\Users\<vous>\Saved Games\keen games\Enshrouded\default`,
		`ou, avec Steam Cloud : ...\Steam\userdata\<numéro>\1203620\remote`, `Avant la 1.0 : tous les fichiers 3ad85aea...`},
	"hytale":      {`le dossier de votre monde, dans :`, `%APPDATA%\Hytale\UserData\Saves`},
	"fs25":        {`le dossier savegame1 (ou 2, 3...), dans :`, `Documents\My Games\FarmingSimulator2025`},
	"conan":       {`le fichier game_0.db, dans :`, `...\steamapps\common\Conan Exiles\ConanSandbox\Saved`},
	"sonsforest":  {`le dossier à 10 chiffres de votre partie, dans :`, `C:\Users\<vous>\AppData\LocalLow\Endnight\SonsOfTheForest\Saves\<numéro>\Multiplayer`},
	"forest":      {`le dossier Slot1 (ou 2, 3...) de votre partie, dans :`, `C:\Users\<vous>\AppData\LocalLow\SKS\TheForest\<numéro>\Multiplayer`},
	"icarus":      {`le fichier <nom>.json de votre prospect, sans le renommer, dans :`, `%LOCALAPPDATA%\Icarus\Saved\PlayerData\<numéro>\Prospects`},
	"7days":       {`le dossier Saves, et aussi GeneratedWorlds pour une carte aléatoire, dans :`, `%APPDATA%\7DaysToDie`},
	"fivem":       {`le dossier resources de votre serveur, avec server.cfg à côté`},
	"ets2":        {`server_packages.sii et server_packages.dat, exportés depuis le jeu, dans :`, `Documents\Euro Truck Simulator 2`},
	"nightingale": {`le dossier DedicatedServer d'un autre serveur, dans NWX/Saved/Offline`, `(une partie de PC s'apporte depuis le jeu : connectez-vous le premier)`},
	"windrose": {`le dossier RocksDB_v2_Backups (PAS RocksDB_v2), dans :`, `%LOCALAPPDATA%\R5\Saved\SaveProfiles\<votre profil>`,
		`Quittez d'abord le jeu par son menu. N'ouvrez pas et ne renommez pas les fichiers _Latest.zip.`},
}
