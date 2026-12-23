package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// Codes d'erreur. Le même tableau sert à l'affichage, à « luncher erreurs » et au
// README (vérifié par les tests). E01 à E07 viennent aussi d'install.sh et installer.ps1.

type errCode struct {
	Code, Cause, Fix string
	match            string // texte de l'erreur, quand elle n'est pas codée à la source
}

// L'ordre compte : la première ligne qui correspond gagne.
var errCodes = []errCode{
	{"E01", "Mauvais système", "Sous Windows Server, utilisez la commande Windows du README ; sous Linux, install.sh.", ""},
	{"E02", "Processeur non compatible", "Prenez un VPS Intel ou AMD 64 bits (pas ARM).", `processeur 64 bits`},
	{"E03", "Droits administrateur manquants", "Linux : ajoutez sudo devant la commande. Windows : ouvrez PowerShell en administrateur.", `relancez avec sudo`},
	{"E04", "Système non pris en charge", "Réinstallez le VPS avec Debian, Ubuntu ou Windows Server 2022 / 2025.", `apt-get introuvable`},
	{"E05", "systemd absent", "Utilisez un vrai VPS, pas un conteneur Docker.", `systemd est absent`},
	{"E06", "Programme introuvable sur GitHub", "Vérifiez la commande copiée, puis réessayez dans quelques minutes.", ""},
	{"E07", "Fichier téléchargé abîmé", "Relancez la même commande.", `somme de contrôle`},
	{"E10", "Disque plein ou trop petit", "Libérez de la place (df -h) ou prenez un disque plus grand.", `espace disque insuffisant|no space left|not enough space on the disk|disk quota exceeded`},
	{"E12", "Réponse au clavier nécessaire", "Lancez la commande dans PuTTY ou PowerShell, ou ajoutez l'option manquante (luncher aide).", `attendue au clavier`},
	{"E13", "Contrat Minecraft non accepté", "Répondez « o » à la question, ou ajoutez --eula.", `Mojang n'autorise pas|contrat Minecraft non accepté`},
	{"E60", "Compte Hytale à valider", "Tapez luncher hytale-code, ouvrez le lien et validez le code.", `compte Hytale en attente|outil Hytale`},
	{"E61", "Farming Simulator 25 pas prêt", "Il faut l'installeur et la clé GIANTS : suivez les étapes affichées, puis relancez.", `Farming Simulator 25 (introuvable|n'est pas)|clé GIANTS|de GIANTS|clé non enregistrée|installer 8|panneau web|installation non terminée|--installeur`},
	{"E62", "Fichiers Euro Truck manquants", "Exportez server_packages.sii et .dat depuis le jeu et déposez-les dans le dossier indiqué.", `server_packages`},
	{"E40", "Sauvegarde refusée", "Vérifiez le fichier à prendre dans le tableau « Quel fichier prendre » du README.", `sauvegarde de |ce n'est pas le bon dossier|monde Bedrock|déposez |a été renommé|partie n'existe pas|précisez laquelle|aucun fichier dans`},
	{"E41", "Archive illisible", "Refaites l'archive en .rar ou .zip, sans mot de passe, et envoyez tous les morceaux.", `archive (protégée|incomplète|\.zip en plusieurs)|il manque le premier morceau|format non pris en charge|n'est pas terminé|rardecode:|zip: not a valid`},
	{"E42", "Sauvegarde non mise en place", "L'ancienne partie est gardée. Vérifiez l'espace disque, puis recommencez l'importation.", `mise en place de la sauvegarde|sauvegarde de la partie actuelle`},
	{"E15", "Clé ou jeton manquant ou refusé", "Ajoutez --jeton VOTRE_CLE. FiveM : clé gratuite sur https://portal.cfx.re", `il manque : |clé ou jeton invalide`},
	{"E16", "Discord refuse", "Recopiez le lien du webhook ou le jeton du bot, en entier.", `lien Discord|discord\.com/api/webhooks|Discord a refusé|jeton refusé par Discord|jeton de bot|serveur Discord`},
	{"E33", "Version du jeu introuvable", "Mettez « latest » comme version, ou une version qui existe.", `Minecraft .*inconnue|pas de serveur officiel|Fabric n'existe pas|pas renvoyé le numéro de version|version (Hytale )?illisible`},
	{"E30", "Steam n'a pas pu télécharger le jeu", "Souvent passager : un nouvel essai est automatique. Sinon, vérifiez l'espace disque et lisez luncher journal <jeu>.", `SteamCMD n'a pas pu`},
	{"E31", "Téléchargement impossible", "Vérifiez la connexion Internet du VPS, puis réessayez : le site est peut-être en panne.", `dial tcp|no such host|i/o timeout|TLS handshake|connection re(fused|set)|Client\.Timeout|deadline exceeded|unexpected EOF| : réponse [345]\d\d|x509:|téléchargement impossible`},
	{"E34", "Java ou Proton indisponible", "Relancez l'installation du jeu : le composant sera téléchargé de nouveau.", `Java \d+ |archive Java|Proton`},
	{"E63", "Mod refusé ou introuvable", "Vérifiez le nom ou l'ID avec luncher mods <jeu>.", `(?i)\bmods?\b.*(invalide|introuvable|absent|abandonné)|plugin.*(invalide|introuvable|absent)|Oxide :|Fabric :`},
	{"E21", "Composant système non installé", "Linux : sudo apt-get update && sudo dpkg --configure -a, puis relancez. Windows : redémarrez puis relancez.", `apt-get install|dpkg|Visual C\+\+`},
	{"E23", "Service non créé ou non démarré", "Linux : systemctl status luncher-<jeu>. Windows : services.msc. Puis relancez l'installation.", `systemctl |trop de temps à s'arrêter`},
	{"E50", "Le jeu ne se lance pas", "Fichiers incomplets : faites une mise à jour du jeu depuis le menu.", `lancement impossible`},
	{"E51", "Le jeu a été tué par le système", "Presque toujours un manque de RAM : fermez un autre jeu ou prenez un VPS plus grand.", `signal: killed|code 137`},
	{"E52", "Le jeu s'est arrêté tout seul", "Lisez la raison : luncher journal <jeu>. Vérifiez la RAM, les mods et les derniers réglages.", `processus (s'est terminé|a été interrompu)|service s'est arrêté|La partie s'est fermée`},
	{"E53", "Pas encore de journal", "Le service n'a pas démarré : attendez une minute, puis luncher demarrer <jeu>.", `pas encore de journal`},
	{"E64", "Fichier de réglages abîmé", "Corrigez le fichier indiqué, ou supprimez-le : il sera recréé.", `configuration .* illisible|contenu inattendu|supprimez ce fichier|ligne OptionSettings|serverconfig\.xml absent`},
	{"E11", "Commande, jeu ou option inconnus", "Tapez luncher aide pour voir la liste.", `jeu inconnu|commande inconnue|option inconnue|précisez le jeu|syntaxe :|nombre attendu`},
	{"E14", "Réglage refusé", "Corrigez la valeur indiquée (nom, mot de passe, joueurs, port ou RAM), puis relancez.", `caractères|mot de passe|mots de passe|guillemets|joueurs : |port .*(entre|deux fois)|RAM : 512|version invalide|redémarrage quotidien|monde : |partie : `},
	{"E17", "Jeu déjà installé ou pas encore installé", "Ouvrez le menu avec sudo luncher et choisissez le jeu.", `déjà installé|n'est pas installé`},
	{"E20", "Dossiers ou compte de service non créés", "Vérifiez les droits administrateur et l'espace disque, puis relancez.", `création du compte|compte de service absent|permission denied|Access is denied`},
	{"E22", "Port non ouvert", "Ouvrez le port à la main dans le pare-feu du VPS et chez l'hébergeur.", `^port \d+/`},
	{"E99", "Erreur inattendue", "Relancez la commande. Si l'erreur revient, envoyez ce code et le message affiché.", ""},
}

// codedError porte un code choisi à l'endroit de l'erreur.
type codedError struct {
	code string
	err  error
}

func (e *codedError) Error() string { return e.err.Error() }
func (e *codedError) Unwrap() error { return e.err }

// orCode donne un code à une erreur qui n'en a pas de plus précis.
func orCode(err error, code string) error {
	if err == nil || err == errEOF || codeOf(err) != nil {
		return err
	}
	return &codedError{code, err}
}

func findCode(code string) *errCode {
	for i := range errCodes {
		if strings.EqualFold(errCodes[i].Code, code) {
			return &errCodes[i]
		}
	}
	return nil
}

var reCode = regexp.MustCompile(`^\[(E\d\d)\] `)

func codeOf(err error) *errCode {
	var ce *codedError
	if errors.As(err, &ce) {
		return findCode(ce.code)
	}
	if errors.Is(err, syscall.ENOSPC) {
		return findCode("E10")
	}
	s := err.Error()
	if m := reCode.FindStringSubmatch(s); m != nil { // déjà codée, puis relue dans un fichier d'état
		return findCode(m[1])
	}
	for i, c := range errCodes {
		if c.match != "" && regexp.MustCompile(c.match).MatchString(s) {
			return &errCodes[i]
		}
	}
	return nil
}

// codeText : « [E30] message ».
func codeText(err error) string {
	c, s := codeOf(err), err.Error()
	if c == nil || reCode.MatchString(s) {
		return s
	}
	return "[" + c.Code + "] " + s
}

// fixText : « → solution », ou rien.
func fixText(err error) string {
	if c := codeOf(err); c != nil {
		return "→ " + c.Fix
	}
	return ""
}

func problem(mark string, err error) {
	fmt.Println(mark + codeText(err))
	if t := fixText(err); t != "" {
		fmt.Println("    " + col(cWarn, t))
	}
}

// exitCode : E30 termine le programme avec le code 30, utile dans un script.
func exitCode(err error) int {
	if c := codeOf(err); c != nil {
		n, _ := strconv.Atoi(c.Code[1:])
		return n
	}
	return 1
}

func showCodes(args []string) error {
	if len(args) > 0 {
		c := findCode(args[0])
		if c == nil {
			return errors.New("code inconnu : " + args[0] + " ; liste : luncher erreurs")
		}
		fmt.Printf("  %s  %s\n       → %s\n", col(cErr, c.Code), c.Cause, c.Fix)
		return nil
	}
	for n := 1; n < 100; n++ { // dans l'ordre des numéros
		if c := findCode(fmt.Sprintf("E%02d", n)); c != nil {
			fmt.Printf("  %s  %s\n       %s\n", col(cErr, c.Code), c.Cause, col(cDim, "→ "+c.Fix))
		}
	}
	return nil
}
