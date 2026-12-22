package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

func winPath(p string) string { return `Z:` + strings.ReplaceAll(p, "/", `\`) }

// fsSetup relance le programme sous le compte de service : le jeu et son
// installeur ne tournent jamais avec les droits root.
func fsSetup(link string) error {
	uid, gid, found := serviceIDs()
	if !found {
		return errors.New("compte de service absent")
	}
	for _, d := range []string{filepath.Dir(fsInstallers()), fsInstallers(), filepath.Join(fsInstallers(), "dlc")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return err
		}
		if err := os.Lchown(d, uid, gid); err != nil {
			return err
		}
		files, _ := os.ReadDir(d) // déposés par root : les rendre lisibles
		for _, f := range files {
			if f.Type().IsRegular() {
				_ = os.Lchown(filepath.Join(d, f.Name()), uid, gid)
			}
		}
	}
	cmd := exec.Command(binPath(), "fs25-preparer", link)
	cmd.Dir = baseDir
	cmd.Env = append(os.Environ(), "HOME="+filepath.Join(baseDir, "home"), inScreen+"=")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}}
	if err := cmd.Run(); err != nil {
		return errors.New("Farming Simulator 25 n'est pas encore prêt : suivez l'indication ci-dessus")
	}
	return nil
}

// fsScreen crée un écran virtuel, visible seulement à travers un tunnel SSH.
func fsScreen(ctx context.Context, g *Game) (run func(string, ...string) error, done func(), err error) {
	if err := ensureProton(ctx, os.Stdout); err != nil {
		return nil, nil, err
	}
	runtime.LockOSThread() // Pdeathsig suit le fil d'exécution qui a créé le processus
	bg := func(c *exec.Cmd) error {
		c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		return c.Start()
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	xvfb := exec.Command("Xvfb", "-displayfd", "3", "-screen", "0", "1280x800x24", "-nolisten", "tcp")
	xvfb.ExtraFiles = []*os.File{w}
	err = bg(xvfb)
	w.Close()
	if err != nil {
		return nil, nil, fmt.Errorf("écran virtuel : %w", err)
	}
	var num int
	if _, err := fmt.Fscan(r, &num); err != nil {
		killOnClose(xvfb)
		return nil, nil, fmt.Errorf("écran virtuel : %w", err)
	}
	display := fmt.Sprintf(":%d", num)

	port := 5900
	for ; port < 5920; port++ {
		if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			l.Close()
			break
		}
	}
	pass := randomPassword(8) // VNC ne lit que 8 caractères
	file := filepath.Join(baseDir, "tmp", "fs25-ecran")
	if err := os.WriteFile(file, []byte(pass+"\n"), 0o600); err != nil {
		killOnClose(xvfb)
		return nil, nil, err
	}
	vnc := exec.Command("x11vnc", "-display", display, "-localhost", "-rfbport", itoa(port), "-passwdfile", file, "-forever", "-shared", "-quiet")
	if err := bg(vnc); err != nil {
		killOnClose(xvfb)
		os.Remove(file)
		return nil, nil, fmt.Errorf("x11vnc : %w", err)
	}
	var once sync.Once
	done = func() {
		once.Do(func() {
			k := exec.Command(filepath.Join(protonDir(), "files", "bin", "wineserver"), "-k")
			k.Env = append(os.Environ(), "WINEPREFIX="+filepath.Join(protonPrefix(g), "pfx"))
			_ = k.Run()
			time.Sleep(time.Second)
			killOnClose(vnc)
			killOnClose(xvfb)
			os.Remove(file)
		})
	}
	user, ip := os.Getenv("SUDO_USER"), "IP_DU_VPS"
	if user == "" {
		user = "root"
	}
	if l := localIPs(); len(l) > 0 {
		ip = l[0]
	}
	fmt.Println(col(cTitle, "\n  ┌─ VOIR L'ÉCRAN DU SERVEUR DEPUIS VOTRE PC"))
	fmt.Println(col(cTitle, "  │ ") + "1. Ouvrez un 2e terminal sur votre PC et laissez cette commande tourner :")
	fmt.Println(col(cTitle, "  │    ") + col(cOK, fmt.Sprintf("ssh -L %d:127.0.0.1:%d %s@%s", port, port, user, ip)))
	fmt.Println(col(cTitle, "  │ ") + "2. Ouvrez un logiciel VNC (RealVNC Viewer, TigerVNC...) sur :")
	fmt.Println(col(cTitle, "  │    ") + col(cOK, fmt.Sprintf("localhost:%d", port)))
	fmt.Println(col(cTitle, "  └─ ") + "3. Mot de passe de l'écran : " + col(cNum, pass) + "\n")

	run = func(exe string, args ...string) error {
		s, err := wrapProton(g, startSpec{Path: exe, Args: args})
		if err != nil {
			return err
		}
		c := exec.Command(s.Path, s.Args...)
		c.Dir = filepath.Dir(exe)
		c.Env = append(append(os.Environ(), s.Env...), "DISPLAY="+display)
		if f, err := os.OpenFile(filepath.Join(baseDir, "logs", "fs25-installation.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640); err == nil {
			defer f.Close()
			c.Stdout, c.Stderr = f, f
		}
		return c.Run()
	}
	return run, done, nil
}

func fsOpenArchive(ctx context.Context, p string) (string, func(), error) {
	dir := filepath.Join(baseDir, "tmp", "fs25-installeur")
	done := func() { os.RemoveAll(dir) }
	done()
	out, err := exec.CommandContext(ctx, "7z", "x", "-y", "-bso0", "-bsp0", "-o"+dir, p).CombinedOutput()
	if err != nil {
		done()
		return "", nil, fmt.Errorf("ouverture de %s : %w %s", p, err, tailLines(string(out), 5))
	}
	return dir, done, nil
}

func fsImportProfile() error { return nil } // le jeu écrit déjà dans le bon dossier
