package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	osBase      = "/opt/luncher"
	serviceUser = "luncher"
	exeName     = "luncher"
)

func isAdmin() bool { return os.Geteuid() == 0 }

func elevate(args []string) error {
	return errors.New("relancez avec sudo : sudo luncher " + strings.Join(args, " "))
}

func prepareConsole() {}
func ownWindow() bool { return false }

func serviceIDs() (uid, gid int, ok bool) {
	u, err := user.Lookup(serviceUser)
	if err != nil {
		return 0, 0, false
	}
	uid, _ = strconv.Atoi(u.Uid)
	gid, _ = strconv.Atoi(u.Gid)
	return uid, gid, true
}

func giveToService(p string) error {
	if !isAdmin() {
		return nil
	}
	uid, gid, ok := serviceIDs()
	if !ok {
		return nil
	}
	// le dossier parent vient peut-être d'être créé par root
	if d := filepath.Dir(p); strings.HasPrefix(d, baseDir+"/") {
		_ = os.Lchown(d, uid, gid)
	}
	return os.Lchown(p, uid, gid)
}

// hasKeyboard est faux pour une installation automatique (entrée vide ou /dev/null).
func hasKeyboard() bool { return isTTY(os.Stdin) }

// adminOnly réserve un fichier à root.
func adminOnly(p string) error { return os.Chmod(p, 0o600) }

// callerName : compte utilisé pour se connecter, donc celui de WinSCP.
func callerName() string {
	if u := os.Getenv("SUDO_USER"); u != "" {
		return u
	}
	return "root"
}

// giveToCaller laisse ce compte écrire dans le dossier de dépôt sans être root.
func giveToCaller(p string) error {
	u, err := user.Lookup(callerName())
	if err != nil || !isAdmin() {
		return nil
	}
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	return os.Lchown(p, uid, gid)
}

// setupHost crée le compte de service et les dossiers. Le programme reste la
// propriété de root ; seules les données appartiennent au compte de service.
func setupHost(self string) error {
	if _, _, ok := serviceIDs(); !ok {
		out, err := exec.Command("useradd", "--system", "--user-group", "--home-dir", filepath.Join(baseDir, "home"), "--shell", "/usr/sbin/nologin", serviceUser).CombinedOutput()
		if err != nil {
			return fmt.Errorf("création du compte %s : %s", serviceUser, out)
		}
	}
	uid, gid, _ := serviceIDs()
	if err := os.MkdirAll(filepath.Join(baseDir, "bin"), 0o755); err != nil {
		return err
	}
	for _, d := range dataDirs {
		p := filepath.Join(baseDir, d)
		if err := os.MkdirAll(p, 0o750); err != nil {
			return err
		}
		if err := os.Lchown(p, uid, gid); err != nil {
			return err
		}
	}
	if err := installSelf(self); err != nil {
		return err
	}
	link := "/usr/local/bin/luncher"
	if cur, err := os.Readlink(link); err != nil || cur != binPath() {
		_ = os.Remove(link)
		return os.Symlink(binPath(), link)
	}
	return nil
}

func installDeps(g *Game, w io.Writer) error {
	if _, err := exec.LookPath("apt-get"); err != nil {
		return errors.New("seules les distributions Debian et Ubuntu sont prises en charge (apt-get introuvable)")
	}
	pkgs := append([]string{"ca-certificates", "tar"}, g.AptPkgs...)
	if g.SteamApp != "" {
		pkgs = append(pkgs, "lib32gcc-s1", "lib32stdc++6")
	}
	if g.WindowsBin {
		if out, err := exec.Command("dpkg", "--add-architecture", "i386").CombinedOutput(); err != nil {
			return fmt.Errorf("dpkg : %s", out)
		}
		pkgs = append(pkgs, "python3", "libfreetype6", "libc6:i386", "libfreetype6:i386")
	}
	for _, args := range [][]string{{"update", "-qq"}, append([]string{"install", "-y", "-qq", "--no-install-recommends"}, pkgs...)} {
		cmd := exec.Command("apt-get", append([]string{"-o", "DPkg::Lock::Timeout=300"}, args...)...)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive", "NEEDRESTART_MODE=a")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil && args[0] == "install" {
			return fmt.Errorf("apt-get install : %w\n%s", err, tailLines(out.String(), 8))
		} else if err != nil {
			fmt.Fprintln(w, "  apt-get update a signalé un problème, on continue.")
		}
	}
	return nil
}

// --- Service systemd --------------------------------------------------------

func unitPath(g *Game) string { return "/etc/systemd/system/" + g.serviceName() + ".service" }

func unitText(g *Game) string {
	if g == botUnit { // root : il installe des jeux et commande les services
		return fmt.Sprintf(`[Unit]
Description=Luncher Serveur - %s
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=0

[Service]
WorkingDirectory=%s
Environment=HOME=/root
ExecStart=%s superviser %s
Restart=always
RestartSec=30

[Install]
WantedBy=multi-user.target
`, g.Name, baseDir, binPath(), g.ID)
	}
	return fmt.Sprintf(`[Unit]
Description=Luncher Serveur - %[1]s
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=0

[Service]
User=%[2]s
Group=%[2]s
WorkingDirectory=%[3]s
Environment=HOME=%[3]s/home
UMask=0027
ExecStartPre=-+%[4]s ouvrir-ports-demarrage %[5]s
ExecStart=%[4]s superviser %[5]s
Restart=always
RestartSec=10
KillMode=mixed
TimeoutStopSec=180
LimitNOFILE=100000
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=full
ProtectHome=true

[Install]
WantedBy=multi-user.target
`, g.Name, serviceUser, baseDir, binPath(), g.ID)
}

func systemctl(args ...string) error {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s : %w %s", strings.Join(args, " "), err, bytes.TrimSpace(out))
	}
	return nil
}

func serviceInstall(g *Game) error {
	if !fileExists("/run/systemd/system") {
		return errors.New("systemd est absent : utilisez un vrai VPS Debian/Ubuntu (pas un conteneur Docker)")
	}
	if err := os.WriteFile(unitPath(g), []byte(unitText(g)), 0o644); err != nil {
		return err
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", g.serviceName())
}

func serviceStart(g *Game) error { return systemctl("start", g.serviceName()) }
func serviceStop(g *Game) error  { return systemctl("stop", g.serviceName()) }

// serviceSetBoot active ou non le lancement au démarrage de la machine.
func serviceSetBoot(g *Game, on bool) error {
	if on {
		return systemctl("enable", g.serviceName())
	}
	return systemctl("disable", g.serviceName())
}

func serviceRemove(g *Game) error {
	_ = systemctl("disable", "--now", g.serviceName())
	if err := os.Remove(unitPath(g)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return systemctl("daemon-reload")
}

func serviceInstalled(g *Game) bool { return fileExists(unitPath(g)) }

func serviceActive(g *Game) bool {
	return exec.Command("systemctl", "is-active", "--quiet", g.serviceName()).Run() == nil
}

func superviseMain(g *Game) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	if g == botUnit {
		return runBot(ctx)
	}
	s := &Supervisor{g: g, hostStopping: func() bool {
		out, _ := exec.Command("systemctl", "is-system-running").Output()
		return strings.TrimSpace(string(out)) == "stopping"
	}}
	return s.Run(ctx)
}

// --- Processus --------------------------------------------------------------

func prepareChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if cmd.Cancel != nil { // seulement pour CommandContext : arrêter tout le groupe
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		cmd.WaitDelay = 5 * time.Second
	}
}

func adoptChild(*exec.Cmd) func() { return func() {} }

func interrupt(g *Game, cmd *exec.Cmd) error {
	if g.WindowsBin { // Ctrl+C doit viser le programme Windows, pas Proton
		found := false
		for _, pid := range wineProcs(g) {
			found = syscall.Kill(pid, syscall.SIGINT) == nil || found
		}
		if found {
			return nil
		}
	}
	return syscall.Kill(cmd.Process.Pid, syscall.SIGINT)
}

// wineProcs trouve les processus du jeu lancés par Wine (chemin avec antislashs).
func wineProcs(g *Game) []int {
	exe := map[string]string{"ark": `\ArkAscendedServer.exe`, "enshrouded": `\enshrouded_server.exe`, "fs25": `\dedicatedServer.exe`,
		"sonsforest": `\SonsOfTheForestDS.exe`, "forest": `\TheForestDedicatedServer.exe`,
		"icarus": `\IcarusServer-Win64-Shipping.exe`, "windrose": `\WindroseServer-Win64-Shipping.exe`}[g.ID]
	if exe == "" {
		return nil
	}
	var out []int
	dirs, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, f := range dirs {
		b, err := os.ReadFile(f)
		argv0, _, _ := strings.Cut(string(b), "\x00")
		if err == nil && strings.HasSuffix(strings.ToLower(argv0), strings.ToLower(exe)) {
			if pid, err := strconv.Atoi(filepath.Base(filepath.Dir(f))); err == nil {
				out = append(out, pid)
			}
		}
	}
	return out
}

func ctrlC(uint32) error { return errors.New("réservé à Windows") }

func killTree(g *Game, cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if g.WindowsBin {
		c := exec.Command(filepath.Join(protonDir(), "files", "bin", "wineserver"), "-k")
		c.Env = append(os.Environ(), "WINEPREFIX="+filepath.Join(protonPrefix(g), "pfx"))
		_ = c.Run()
	}
}

// --- Machine ----------------------------------------------------------------

func bootID() string {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(b))
}

func sameBoot(a, b string) bool { return a == b }

func totalRAMMB() int {
	b, _ := os.ReadFile("/proc/meminfo")
	var kb int
	_, _ = fmt.Sscanf(string(b), "MemTotal: %d kB", &kb)
	return kb / 1024
}

func freeDiskGB(path string) int {
	for !fileExists(path) && path != "/" {
		path = filepath.Dir(path)
	}
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return -1
	}
	return int(st.Bavail * uint64(st.Bsize) >> 30)
}

func osName() string {
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return "Linux"
}

func portListening(proto string, port int) bool {
	p := strings.ToLower(proto)
	for _, f := range []string{"/proc/net/" + p, "/proc/net/" + p + "6"} {
		b, _ := os.ReadFile(f)
		for _, l := range strings.Split(string(b), "\n") {
			fields := strings.Fields(l)
			if len(fields) < 4 || (p == "tcp" && fields[3] != "0A") {
				continue
			}
			if _, hex, ok := strings.Cut(fields[1], ":"); ok {
				if n, err := strconv.ParseInt(hex, 16, 32); err == nil && int(n) == port {
					return true
				}
			}
		}
	}
	return false
}

// --- Pare-feu ---------------------------------------------------------------

func firewallKind() string {
	if out, err := exec.Command("ufw", "status").Output(); err == nil && strings.Contains(string(out), "Status: active") {
		return "ufw"
	}
	if exec.Command("firewall-cmd", "--state").Run() == nil {
		return "firewalld"
	}
	if out, err := exec.Command("iptables", "-S", "INPUT").Output(); err == nil {
		if s := string(out); strings.Contains(s, "-P INPUT DROP") || strings.Contains(s, "-j REJECT") || strings.Contains(s, "-j DROP") {
			return "iptables"
		}
	}
	return ""
}

func firewallSet(g *Game, p Port, port int, open bool) error {
	proto := strings.ToLower(p.Proto)
	spec := fmt.Sprintf("%d/%s", port, proto)
	run := func(name string, args ...string) error {
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s : %s", name, bytes.TrimSpace(out))
		}
		return nil
	}
	switch firewallKind() {
	case "ufw":
		if open {
			return run("ufw", "allow", spec, "comment", "Luncher "+g.ID)
		}
		return run("ufw", "delete", "allow", spec)
	case "firewalld":
		op := "--remove-port="
		if open {
			op = "--add-port="
		}
		if err := run("firewall-cmd", "--permanent", op+spec); err != nil {
			return err
		}
		return run("firewall-cmd", op+spec)
	case "iptables": // non persistant : réappliqué à chaque démarrage du service
		for _, bin := range []string{"iptables", "ip6tables"} {
			rule := []string{"INPUT", "-p", proto, "--dport", itoa(port), "-j", "ACCEPT"}
			exists := exec.Command(bin, append([]string{"-C"}, rule...)...).Run() == nil
			var err error
			if open && !exists {
				err = run(bin, append([]string{"-I"}, rule...)...)
			} else if !open && exists {
				err = run(bin, append([]string{"-D"}, rule...)...)
			}
			if err != nil && bin == "iptables" {
				return err
			}
		}
	}
	return nil
}

// nftBlocks reconnaît un pare-feu nftables écrit à la main, qu'iptables ne montre pas.
var reNftDrop = regexp.MustCompile(`hook input[^\n}]*policy drop`)

func nftBlocks() bool {
	out, err := exec.Command("nft", "list", "ruleset").Output()
	return err == nil && reNftDrop.Match(out)
}

func firewallNote() string {
	switch k := firewallKind(); k {
	case "":
		if nftBlocks() {
			return "ATTENTION : pare-feu nftables personnalisé détecté, les ports ne sont PAS ouverts automatiquement. Ajoutez-les vous-même à vos règles nftables"
		}
		return "aucun pare-feu actif sur cette machine : les ports sont déjà accessibles"
	default:
		return "pare-feu " + k
	}
}
