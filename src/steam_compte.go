package main

// Jeux que Steam ne donne qu'à leurs propriétaires (DayZ). Le mot de passe est
// demandé par SteamCMD lui-même : Luncher ne le voit pas et ne le garde pas.
// SteamCMD retient la connexion ; seul le nom du compte est enregistré.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var reSteamUser = regexp.MustCompile(`^[A-Za-z0-9_]{2,64}$`)

func steamConnect(g *Game, c *GameConfig) error {
	if !hasKeyboard() {
		if c.SteamUser != "" {
			return nil
		}
		return errors.New(g.Name + " demande votre compte Steam : lancez l'installation vous-même, avec sudo luncher")
	}
	fmt.Println()
	warn("%s se télécharge seulement avec un compte Steam qui possède le jeu.", g.Name)
	fmt.Println("    SteamCMD va demander le mot de passe, puis le code Steam Guard si besoin.")
	fmt.Println("    Luncher ne les lit pas. Conseil : utilisez un compte réservé au serveur.")
	q := "Nom du compte Steam :"
	if c.SteamUser != "" {
		q = "Nom du compte Steam (Entrée = " + c.SteamUser + ") :"
	}
	if u := strings.TrimSpace(ask(q)); u != "" {
		c.SteamUser = u
	}
	if !reSteamUser.MatchString(c.SteamUser) {
		return errors.New("nom de compte Steam invalide (le nom de connexion, pas le pseudo)")
	}
	return runSteamLogin(c.SteamUser)
}

// steamLogin ouvre la session ; lancé sous le compte qui fera les téléchargements.
func steamLogin(user string) error {
	if !reSteamUser.MatchString(user) {
		return errors.New("nom de compte Steam invalide")
	}
	ctx := context.Background()
	if err := ensureSteamCMD(ctx, os.Stdout); err != nil {
		return err
	}
	cmd := steamCMD(ctx, "+login", user, "+quit")
	cmd.SysProcAttr = nil // reste dans le terminal, pour saisir le mot de passe
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("connexion à Steam refusée : %w", err)
	}
	return nil
}
