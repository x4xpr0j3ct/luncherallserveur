package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// De vrais messages du programme et du système.
func TestCodeOf(t *testing.T) {
	useTemp(t)
	for want, l := range map[string][]string{
		"E07": {"installation : somme de contrôle incorrecte pour server.jar"},
		"E10": {"installation : write /opt/luncher/servers/x: no space left on device", "espace disque insuffisant (option --force pour continuer quand même)"},
		"E13": {"sans cet accord, Mojang n'autorise pas l'installation"},
		"E14": {"nom : 1 à 80 caractères", "port 80 : entre 1024 et 65535", "joueurs : entre 1 et 8", "RAM : 512 Mo minimum"},
		"E15": {"il manque : Clé FiveM"},
		"E17": {"Valheim n'est pas installé"},
		"E21": {"apt-get install : exit status 100\nE: Unable to locate package x"},
		"E23": {"systemctl start luncher-ark : exit status 1 Job failed"},
		"E30": {"installation : SteamCMD n'a pas pu installer le jeu (dernier résultat : exit status 8)"},
		"E31": {`installation : Get "https://api.papermc.io": dial tcp: lookup x: no such host`, "https://x.fr/a : réponse 503 Service Unavailable"},
		"E33": {`installation : version Minecraft "9.9" inconnue`},
		"E34": {"Java 25 introuvable chez Adoptium (x)", "Proton n'est pas installé"},
		"E40": {"aucune sauvegarde de Windrose reconnue dans ces fichiers. Il faut :\n    x"},
		"E41": {"x.rar : archive protégée par un mot de passe", "x.rar : rardecode: RAR signature not found"},
		"E51": {"Le processus a été interrompu (signal: killed)"},
		"E52": {"Le processus s'est terminé (code 1)", "le service s'est arrêté"},
		"E60": {"connexion au compte Hytale en attente : ouvrez le journal et validez le lien affiché"},
		"E61": {fsInstallHelp().Error(), "Farming Simulator 25 n'est pas encore prêt : suivez l'indication ci-dessus"},
		"E62": {ets2Ready().Error()},
		"E64": {"configuration /x.json illisible : unexpected end of JSON input"},
	} {
		for _, s := range l {
			if c := codeOf(errors.New(s)); c == nil || c.Code != want {
				t.Errorf("%q : %v, attendu %s", s, c, want)
			}
		}
	}
	for _, s := range []string{"annulé", "choix inconnu"} {
		if c := codeOf(errors.New(s)); c != nil {
			t.Error(s, c.Code)
		}
	}
	e := orCode(fmt.Errorf("a : %w", syscall.ENOSPC), "E99")
	if codeText(e) != "[E10] a : no space left on device" || exitCode(e) != 10 || codeText(errors.New(codeText(e))) != codeText(e) {
		t.Error(codeText(e))
	}
	if e := orCode(errors.New("bizarre"), "E20"); codeText(e) != "[E20] bizarre" || !strings.HasPrefix(fixText(e), "→ ") || orCode(nil, "E20") != nil {
		t.Error(codeText(e))
	}
}

// Le README et les scripts ne doivent citer que des codes du tableau, et le README tous.
func TestCodesDocumented(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range errCodes {
		if seen[c.Code] {
			t.Error("code en double", c.Code)
		}
		seen[c.Code] = true
	}
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Skip("README absent")
	}
	for _, c := range errCodes {
		if !strings.Contains(string(readme), "| **"+c.Code+"** | "+c.Cause+" | ") {
			t.Error("absent du README :", c.Code, c.Cause)
		}
	}
	for _, f := range []string{"../install.sh", "../installer.ps1", "../installer-windows.bat", "../README.md"} {
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`\bE\d\d\b`).FindAllString(string(b), -1) {
			if !seen[m] {
				t.Error(f, "cite un code inconnu :", m)
			}
		}
	}
}
