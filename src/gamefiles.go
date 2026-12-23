package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"
)

// writeGameFiles reporte les réglages du menu dans les fichiers du jeu, sans
// toucher aux autres options que l'utilisateur aurait modifiées à la main.
func writeGameFiles(g *Game, c *GameConfig) error {
	d := g.dir()
	if isSurvival(g) {
		return writeSurvivalFiles(g, c)
	}
	switch g.ID {
	case "ark":
		if err := arkApplyPending(); err != nil {
			return err
		}
		p := filepath.Join(d, "ShooterGame", "Saved", "Config", "WindowsServer", "GameUserSettings.ini")
		return editFile(p, "", func(s string) (string, error) {
			s = iniSet(s, "SessionSettings", "SessionName", c.Name)
			s = iniSet(s, "ServerSettings", "ServerPassword", c.Password)
			s = iniSet(s, "ServerSettings", "ServerAdminPassword", c.AdminPassword)
			s = iniSet(s, "ServerSettings", "RCONEnabled", "True")
			return iniSet(s, "ServerSettings", "RCONPort", itoa(c.Ports["rcon"])), nil
		})
	case "minecraft":
		if !c.EULA {
			return fmt.Errorf("contrat Minecraft non accepté : relancez l'installation et acceptez-le (option --eula)")
		}
		if err := writeFile(filepath.Join(d, "eula.txt"), []byte("eula=true\n")); err != nil {
			return err
		}
		return editFile(filepath.Join(d, "server.properties"), "", func(s string) (string, error) {
			for _, kv := range [][2]string{{"server-port", itoa(c.Ports["game"])}, {"motd", propEscape(c.Name)},
				{"max-players", itoa(c.MaxPlayers)}, {"level-name", propEscape(c.World)}} {
				s = propSet(s, kv[0], kv[1])
			}
			return s, nil
		})
	case "palworld":
		sys := "LinuxServer"
		if runtime.GOOS == "windows" {
			sys = "WindowsServer"
		}
		p := filepath.Join(d, "Pal", "Saved", "Config", sys, "PalWorldSettings.ini")
		return editFile(p, filepath.Join(d, "DefaultPalWorldSettings.ini"), func(s string) (string, error) {
			q := func(v string) string { return `"` + v + `"` }
			return palSet(s, [][2]string{{"ServerName", q(c.Name)}, {"ServerPassword", q(c.Password)},
				{"AdminPassword", q(c.AdminPassword)}, {"ServerPlayerMaxNum", itoa(c.MaxPlayers)},
				{"PublicPort", itoa(c.Ports["game"])}, {"RESTAPIEnabled", "True"}, {"RESTAPIPort", itoa(c.Ports["rest"])}})
		})
	case "enshrouded":
		return editFile(filepath.Join(d, "enshrouded_server.json"), "", func(s string) (string, error) {
			return enshroudedSet(s, c)
		})
	case "fs25":
		return fsWriteFiles(g, c)
	case "hytale":
		p := filepath.Join(d, "Server", "config.json")
		if _, err := os.Stat(p); err != nil {
			return nil // créé par le serveur au premier lancement, voir supervisor.go
		}
		return editFile(p, "", func(s string) (string, error) {
			return jsonSet(s, map[string]any{"ServerName": c.Name, "Password": c.Password, "MaxPlayers": c.MaxPlayers})
		})
	}
	return writeMoreFiles(g, c)
}

func editFile(path, template string, edit func(string) (string, error)) error {
	b, err := os.ReadFile(path)
	if (err != nil || len(bytes.TrimSpace(b)) == 0) && template != "" {
		b, _ = os.ReadFile(template)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := decodeText(b)
	crlf := strings.Contains(text, "\r\n")
	out, err := edit(strings.ReplaceAll(text, "\r\n", "\n"))
	if err != nil {
		return fmt.Errorf("%s : %w", path, err)
	}
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	nb := []byte(out)
	if strings.HasSuffix(path, ".ini") && !isASCII(out) {
		nb = encodeUTF16(out) // Unreal attend de l'UTF-16 dès qu'il y a des accents
	}
	if bytes.Equal(nb, b) {
		return nil
	}
	return writeFile(path, nb)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func decodeText(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		u := make([]uint16, (len(b)-2)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[2+2*i:])
		}
		return string(utf16.Decode(u))
	}
	return string(bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF")))
}

func encodeUTF16(s string) []byte {
	out := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

// iniSet remplace ou ajoute clé=valeur dans une section INI.
func iniSet(text, section, key, value string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	in, insert := false, -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = strings.EqualFold(t, "["+section+"]")
			if in {
				insert = i + 1
			}
			continue
		}
		k, _, ok := strings.Cut(t, "=")
		if in && ok && strings.EqualFold(strings.TrimSpace(k), key) {
			lines[i] = key + "=" + value
			return strings.Join(lines, "\n") + "\n"
		}
	}
	if insert < 0 {
		lines = append(lines, "["+section+"]")
		insert = len(lines)
	}
	lines = append(lines[:insert], append([]string{key + "=" + value}, lines[insert:]...)...)
	return strings.Join(lines, "\n") + "\n"
}

func propSet(text, key, value string) string {
	var lines []string
	if t := strings.TrimRight(text, "\n"); t != "" {
		lines = strings.Split(t, "\n")
	}
	for i, l := range lines {
		if k, _, ok := strings.Cut(l, "="); ok && strings.TrimSpace(k) == key {
			lines[i] = key + "=" + value
			return strings.Join(lines, "\n") + "\n"
		}
	}
	return strings.Join(append(lines, key+"="+value), "\n") + "\n"
}

func propEscape(s string) string {
	var b strings.Builder
	for _, u := range utf16.Encode([]rune(s)) {
		if u < 0x80 {
			b.WriteByte(byte(u))
		} else {
			fmt.Fprintf(&b, "\\u%04X", u)
		}
	}
	return b.String()
}

// palSet modifie la ligne unique OptionSettings=(A=1,B="x",C=(D,E)) de Palworld.
func palSet(text string, kvs [][2]string) (string, error) {
	const head, marker = "[/Script/Pal.PalGameWorldSettings]", "OptionSettings=("
	i := strings.Index(text, marker)
	if i < 0 {
		text = head + "\n" + marker + ")\n"
		i = strings.Index(text, marker)
	}
	start := i + len(marker)
	depth, quoted, end, last := 0, false, -1, start
	var items []string
	for j := start; j < len(text) && end < 0; j++ {
		switch ch := text[j]; {
		case ch == '"':
			quoted = !quoted
		case quoted:
		case ch == '(':
			depth++
		case ch == ')' && depth > 0:
			depth--
		case ch == ')' || (ch == ',' && depth == 0):
			if it := strings.TrimSpace(text[last:j]); it != "" {
				items = append(items, it)
			}
			last = j + 1
			if ch == ')' {
				end = j
			}
		}
	}
	if end < 0 {
		return "", fmt.Errorf("ligne OptionSettings mal formée, corrigez ou supprimez ce fichier")
	}
next:
	for _, kv := range kvs {
		for n, it := range items {
			if k, _, _ := strings.Cut(it, "="); strings.TrimSpace(k) == kv[0] {
				items[n] = kv[0] + "=" + kv[1]
				continue next
			}
		}
		items = append(items, kv[0]+"="+kv[1])
	}
	return text[:start] + strings.Join(items, ",") + text[end:], nil
}

func jsonSet(text string, kv map[string]any) (string, error) {
	m := map[string]any{}
	if strings.TrimSpace(text) != "" {
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber() // les grands nombres du jeu ne doivent pas être arrondis
		if err := dec.Decode(&m); err != nil {
			return "", err
		}
	}
	for k, v := range kv {
		m[k] = v
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(m)
	return b.String(), err
}

func enshroudedSet(text string, c *GameConfig) (string, error) {
	var cur struct {
		UserGroups []map[string]any `json:"userGroups"`
	}
	fresh := strings.TrimSpace(text) == ""
	if !fresh {
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber()
		if err := dec.Decode(&cur); err != nil {
			return "", err
		}
	}
	group := func(name, pass string, admin bool) {
		for _, g := range cur.UserGroups {
			if g["name"] == name {
				g["password"] = pass
				return
			}
		}
		cur.UserGroups = append(cur.UserGroups, map[string]any{"name": name, "password": pass, "canKickBan": admin,
			"canAccessInventories": true, "canEditWorld": true, "canEditBase": true, "canExtendBase": true, "reservedSlots": 0})
	}
	group("Admin", c.AdminPassword, true)
	group("Joueurs", c.Password, false)
	kv := map[string]any{"name": c.Name, "queryPort": c.Ports["game"], "slotCount": c.MaxPlayers, "userGroups": cur.UserGroups}
	if fresh {
		kv["ip"], kv["saveDirectory"], kv["logDirectory"] = "0.0.0.0", "./savegame", "./logs"
	}
	return jsonSet(text, kv)
}
