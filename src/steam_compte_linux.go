package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func runSteamLogin(user string) error {
	uid, gid, ok := serviceIDs()
	if !ok || !isAdmin() {
		return steamLogin(user)
	}
	cmd := exec.Command(binPath(), "steam-connexion", user)
	cmd.Dir = baseDir
	cmd.Env = append(os.Environ(), "HOME="+filepath.Join(baseDir, "home"), inScreen+"=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}}
	if err := cmd.Run(); err != nil {
		return errors.New("connexion à Steam non réussie : vérifiez le nom, le mot de passe et le code")
	}
	return nil
}
