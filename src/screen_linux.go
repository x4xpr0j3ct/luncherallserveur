package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Les serveurs sont des services : fermer PuTTY ne les arrête pas. Le menu et
// l'installation, eux, tournent dans « screen » pour survivre à une coupure ;
// « sudo luncher » retrouve la session là où elle en était.

const inScreen = "LUNCHER_SCREEN"

func isTTY(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	return err == nil
}

func screenSessions() []string {
	out, _ := exec.Command("screen", "-ls").Output() // code non nul même quand tout va bien
	return parseScreens(string(out))
}

// parseScreens rend les sessions du programme, les installations en premier.
func parseScreens(s string) (l []string) {
	for _, m := range regexp.MustCompile(`(?m)^\s+(\d+\.luncher-(\w+))\s.*\((?:Attached|Detached|Multi.*)\)`).FindAllStringSubmatch(s, -1) {
		if m[2] == "menu" {
			l = append(l, m[1])
		} else {
			l = append([]string{m[1]}, l...)
		}
	}
	return
}

// useScreen remplace le programme par sa version dans screen. Sans terminal ou
// sans screen, il continue normalement.
func useScreen(name string, args []string) {
	if os.Getenv(inScreen) != "" || os.Getenv("STY") != "" || os.Getenv("TMUX") != "" || !isTTY(os.Stdin) || !isTTY(os.Stdout) {
		return
	}
	bin, err := exec.LookPath("screen")
	if err != nil {
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	argv := append([]string{"screen", "-U", "-T", "screen-256color", "-S", "luncher-" + name, self}, args...)
	for _, s := range screenSessions() {
		if name == "menu" || regexp.MustCompile(`^\d+\.luncher-`+name+`$`).MatchString(s) {
			ok("Session retrouvée : %s", s)
			time.Sleep(time.Second)
			argv = []string{"screen", "-U", "-d", "-r", s}
			break
		}
	}
	// avec « curl | bash », l'entrée est /dev/tty, que screen refuse : on lui donne le vrai terminal
	_ = unix.Dup2(int(os.Stdout.Fd()), int(os.Stdin.Fd()))
	err = syscall.Exec(bin, argv, append(os.Environ(), inScreen+"=1"))
	fmt.Fprintln(os.Stderr, "  screen :", err)
}

// closesWithProgram : la session screen disparaîtrait avant la lecture du résultat.
func closesWithProgram() bool { return os.Getenv(inScreen) != "" }

func installScreen() {
	if _, err := exec.LookPath("screen"); err == nil {
		return
	}
	for _, args := range [][]string{{"update", "-qq"}, {"install", "-y", "-qq", "--no-install-recommends", "screen"}} {
		cmd := exec.Command("apt-get", append([]string{"-o", "DPkg::Lock::Timeout=300"}, args...)...)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive", "NEEDRESTART_MODE=a")
		_ = cmd.Run()
	}
	if _, err := exec.LookPath("screen"); err != nil {
		warn("screen non installé : gardez PuTTY ouvert pendant les installations")
	}
}
