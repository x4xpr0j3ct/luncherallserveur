package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	osBase         = `C:\LuncherServeur`
	exeName        = "LuncherServeur.exe"
	serviceAccount = `NT AUTHORITY\LocalService` // compte limité : un jeu piraté n'a pas les droits admin
)

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procAllocConsole  = kernel32.NewProc("AllocConsole")
	procAttachConsole = kernel32.NewProc("AttachConsole")
	procCtrlHandler   = kernel32.NewProc("SetConsoleCtrlHandler")
	procCtrlEvent     = kernel32.NewProc("GenerateConsoleCtrlEvent")
	procMemStatus     = kernel32.NewProc("GlobalMemoryStatusEx")
	procTick          = kernel32.NewProc("GetTickCount64")
	procSetTitle      = kernel32.NewProc("SetConsoleTitleW")
	procSetOutCP      = kernel32.NewProc("SetConsoleOutputCP")
	procSetInCP       = kernel32.NewProc("SetConsoleCP")
	procConsoleProcs  = kernel32.NewProc("GetConsoleProcessList")
)

func isAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// elevate relance le programme avec la fenêtre « Oui / Non » de Windows.
func elevate(args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = syscall.EscapeArg(a)
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(self)
	params, err := windows.UTF16PtrFromString(strings.Join(quoted, " "))
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, params, nil, windows.SW_SHOWNORMAL)
}

// prepareConsole active l'UTF-8 et les couleurs dans la fenêtre noire.
func prepareConsole() {
	_, _, _ = procSetOutCP.Call(65001)
	_, _, _ = procSetInCP.Call(65001)
	t, _ := windows.UTF16PtrFromString("Luncher Serveur")
	_, _, _ = procSetTitle.Call(uintptr(unsafe.Pointer(t)))
	h := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) == nil {
		_ = windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	}
}

// ownWindow : vrai si la fenêtre se fermera avec le programme (double-clic).
func ownWindow() bool {
	var pids [4]uint32
	n, _, _ := procConsoleProcs.Call(uintptr(unsafe.Pointer(&pids[0])), 4)
	return n == 1
}

// Sous Windows, fermer le Bureau à distance ne ferme pas les programmes.
func useScreen(string, []string) {}
func installScreen()             {}
func closesWithProgram() bool    { return ownWindow() && isAdmin() }

func giveToService(string) error { return nil } // droits hérités du dossier, voir setupHost

// hasKeyboard est faux pour une installation automatique.
func hasKeyboard() bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode) == nil
}

// adminOnly réserve un fichier aux administrateurs et à Windows.
func adminOnly(p string) error {
	return run("icacls", p, "/inheritance:r", "/grant:r", "*S-1-5-18:F", "*S-1-5-32-544:F")
}

func callerName() string        { return "" }
func giveToCaller(string) error { return nil }

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s : %w %s", filepath.Base(name), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// setupHost crée les dossiers : lecture seule pour le compte de service sur le
// programme, modification uniquement sur les données.
func setupHost(self string) error {
	if err := os.MkdirAll(filepath.Join(baseDir, "bin"), 0o755); err != nil {
		return err
	}
	const system, admins, local = "*S-1-5-18", "*S-1-5-32-544", "*S-1-5-19"
	if err := run("icacls", baseDir, "/inheritance:r", "/grant:r", system+":(OI)(CI)F", admins+":(OI)(CI)F", local+":(OI)(CI)RX"); err != nil {
		return err
	}
	for _, d := range dataDirs {
		p := filepath.Join(baseDir, d)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
		if err := run("icacls", p, "/grant:r", local+":(OI)(CI)M"); err != nil {
			return err
		}
	}
	return installSelf(self)
}

// installDeps installe les composants Microsoft requis par les jeux Steam.
func installDeps(g *Game, w io.Writer) error {
	if g.ID == "terraria" {
		return installXNA(w)
	}
	if g.SteamApp == "" && g.ID != "fivem" {
		return nil
	}
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "luncher-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`, registry.QUERY_VALUE)
	installed := uint64(0)
	if err == nil {
		installed, _, _ = k.GetIntegerValue("Installed")
		k.Close()
	}
	if installed != 1 {
		fmt.Fprintln(w, "  Visual C++ 2015-2022...")
		p := filepath.Join(tmp, "vc_redist.x64.exe")
		if err := download(ctx, "https://aka.ms/vs/17/release/vc_redist.x64.exe", p, nil, ""); err != nil {
			return err
		}
		err := exec.Command(p, "/install", "/quiet", "/norestart").Run()
		var ee *exec.ExitError
		if errors.As(err, &ee) && (ee.ExitCode() == 3010 || ee.ExitCode() == 1638) {
			err = nil // redémarrage conseillé, ou version plus récente déjà présente
		}
		if err != nil {
			return fmt.Errorf("Visual C++ : %w", err)
		}
	}
	if g.ID == "ark" || g.ID == "palworld" || g.ID == "scum" || g.ID == "dayz" {
		if !fileExists(filepath.Join(os.Getenv("SystemRoot"), "System32", "XAudio2_7.dll")) {
			fmt.Fprintln(w, "  DirectX...")
			if err := installDirectX(ctx, tmp); err != nil {
				fmt.Fprintln(w, "  DirectX non installé (souvent sans conséquence) :", err)
			}
		}
	}
	if g.ID == "ark" { // sans ces certificats Amazon, le serveur peut rester invisible dans la liste
		for _, c := range [][3]string{
			{"Root", "https://www.amazontrust.com/repository/AmazonRootCA1.cer", "AmazonRootCA1.cer"},
			{"CA", "http://crl.r2m02.amazontrust.com/r2m02.cer", "r2m02.cer"}} {
			p := filepath.Join(tmp, c[2])
			err := download(ctx, c[1], p, nil, "")
			if err == nil {
				err = run("certutil", "-addstore", "-f", c[0], p)
			}
			if err != nil {
				fmt.Fprintln(w, "  Certificat", c[2], "non installé :", err)
			}
		}
	}
	return nil
}

// installXNA : le serveur Terraria pour Windows exige Microsoft XNA 4.0.
func installXNA(w io.Writer) error {
	if m, _ := filepath.Glob(filepath.Join(os.Getenv("SystemRoot"), "Microsoft.NET", "assembly", "GAC_32", "Microsoft.Xna.Framework.Game")); len(m) > 0 {
		return nil
	}
	tmp, err := os.MkdirTemp("", "luncher-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	fmt.Fprintln(w, "  Microsoft XNA 4.0...")
	p := filepath.Join(tmp, "xnafx40_redist.msi")
	if err := download(context.Background(), "https://download.microsoft.com/download/a/c/2/ac2c903b-e6e8-42c2-9fd7-bebac362a930/xnafx40_redist.msi", p, nil, ""); err != nil {
		return err
	}
	if err := run("msiexec", "/i", p, "/quiet", "/norestart"); err != nil {
		return fmt.Errorf("XNA 4.0 : %w", err)
	}
	return nil
}

func installDirectX(ctx context.Context, tmp string) error {
	p, dir := filepath.Join(tmp, "directx.exe"), filepath.Join(tmp, "dx")
	if err := download(ctx, "https://download.microsoft.com/download/8/4/A/84A35BF1-DAFE-4AE8-82AF-AD2AE20B6B14/directx_Jun2010_redist.exe", p, nil, ""); err != nil {
		return err
	}
	if err := run(p, "/Q", "/T:"+dir); err != nil {
		return err
	}
	return run(filepath.Join(dir, "DXSETUP.exe"), "/silent")
}

// --- Service Windows --------------------------------------------------------

func withService(g *Game, f func(*mgr.Service) error) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(g.serviceName())
	if err != nil {
		return err
	}
	defer s.Close()
	return f(s)
}

func serviceInstall(g *Game) error {
	if !serviceInstalled(g) {
		m, err := mgr.Connect()
		if err != nil {
			return err
		}
		defer m.Disconnect()
		account, desc := serviceAccount, "Surveille, met à jour et relance le serveur "+g.Name+"."
		if g == botUnit { // compte système : il installe des jeux et commande les services
			account, desc = "", "Commandes des serveurs de jeux depuis Discord."
		}
		s, err := m.CreateService(g.serviceName(), binPath(), mgr.Config{
			DisplayName: "Luncher Serveur - " + g.Name, StartType: mgr.StartAutomatic,
			ServiceStartName: account, Description: desc,
		}, "superviser", g.ID)
		if err != nil {
			return err
		}
		s.Close()
	}
	return withService(g, func(s *mgr.Service) error {
		c, err := s.Config()
		if err != nil {
			return err
		}
		c.StartType = mgr.StartAutomatic
		if err := s.UpdateConfig(c); err != nil {
			return err
		}
		ra := []mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 10 * time.Second},
			{Type: mgr.ServiceRestart, Delay: 30 * time.Second}, {Type: mgr.ServiceRestart, Delay: time.Minute}}
		if err := s.SetRecoveryActions(ra, 86400); err != nil {
			return err
		}
		if err := s.SetRecoveryActionsOnNonCrashFailures(true); err != nil {
			return err
		}
		// 3 minutes pour sauvegarder les mondes quand Windows s'éteint (10 s par défaut)
		timeout := uint32(180000)
		return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_PRESHUTDOWN_INFO, (*byte)(unsafe.Pointer(&timeout)))
	})
}

func serviceStart(g *Game) error {
	return withService(g, func(s *mgr.Service) error {
		err := s.Start()
		if errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return nil
		}
		return err
	})
}

func serviceStop(g *Game) error {
	return withService(g, func(s *mgr.Service) error {
		_, err := s.Control(svc.Stop)
		if err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) && !errors.Is(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) {
			return err
		}
		for end := time.Now().Add(3 * time.Minute); time.Now().Before(end); time.Sleep(time.Second) {
			if st, err := s.Query(); err != nil || st.State == svc.Stopped {
				return err
			}
		}
		return errors.New("le service met trop de temps à s'arrêter")
	})
}

func serviceSetBoot(g *Game, on bool) error {
	return withService(g, func(s *mgr.Service) error {
		c, err := s.Config()
		if err != nil {
			return err
		}
		c.StartType = mgr.StartManual
		if on {
			c.StartType = mgr.StartAutomatic
		}
		return s.UpdateConfig(c)
	})
}

func serviceRemove(g *Game) error {
	if !serviceInstalled(g) {
		return nil
	}
	if err := serviceStop(g); err != nil {
		return err
	}
	return withService(g, func(s *mgr.Service) error { return s.Delete() })
}

func serviceInstalled(g *Game) bool {
	return withService(g, func(*mgr.Service) error { return nil }) == nil
}

func serviceActive(g *Game) bool {
	active := false
	_ = withService(g, func(s *mgr.Service) error {
		st, err := s.Query()
		active = err == nil && st.State != svc.Stopped
		return err
	})
	return active
}

type winService struct{ g *Game }

func (w winService) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptPreShutdown
	st <- svc.Status{State: svc.StartPending}
	if w.g != botUnit {
		consoleForGames()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	host := false
	done := make(chan error, 1)
	go func() {
		if w.g == botUnit {
			done <- runBot(ctx)
			return
		}
		done <- (&Supervisor{g: w.g, hostStopping: func() bool { return host }}).Run(ctx)
	}()
	st <- svc.Status{State: svc.Running, Accepts: accepts}
	var beat <-chan time.Time
	check := uint32(0)
	for {
		select {
		case err := <-done:
			if err != nil {
				return true, 1
			}
			return false, 0
		case <-beat: // rassure Windows pendant la sauvegarde
			check++
			st <- svc.Status{State: svc.StopPending, CheckPoint: check, WaitHint: 20000}
		case r := <-req:
			switch r.Cmd {
			case svc.Interrogate:
				st <- r.CurrentStatus
			case svc.Stop, svc.PreShutdown, svc.Shutdown:
				if beat == nil {
					host = r.Cmd != svc.Stop
					t := time.NewTicker(5 * time.Second)
					defer t.Stop()
					beat = t.C
					st <- svc.Status{State: svc.StopPending, WaitHint: 20000}
					cancel()
				}
			}
		}
	}
}

func superviseMain(g *Game) error {
	if ok, err := svc.IsWindowsService(); err != nil {
		return err
	} else if ok {
		return svc.Run(g.serviceName(), winService{g})
	}
	consoleForGames()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { // essai manuel : Entrée pour arrêter
		_, _ = os.Stdin.Read(make([]byte, 1))
		cancel()
	}()
	return (&Supervisor{g: g}).Run(ctx)
}

// --- Processus --------------------------------------------------------------

func prepareChild(cmd *exec.Cmd) {
	_, _, _ = procCtrlHandler.Call(0, 0) // le jeu doit recevoir Ctrl+C
	if cmd.Cancel != nil {
		cmd.WaitDelay = 5 * time.Second
	}
}

// adoptChild place le jeu dans un « job » : ses sous-processus meurent avec lui.
func adoptChild(cmd *exec.Cmd) func() {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return func() {}
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, _ = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	if h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid)); err == nil {
		_ = windows.AssignProcessToJobObject(job, h)
		_ = windows.CloseHandle(h)
	}
	return func() { _ = windows.CloseHandle(job) }
}

func interrupt(g *Game, cmd *exec.Cmd) error { // toute la console ; voir consoleForGames
	if g.OwnConsole { // ces serveurs ouvrent parfois leur propre console : un autre processus s'y attache
		if self, err := os.Executable(); err == nil {
			c := exec.Command(self, "interrompre", itoa(cmd.Process.Pid))
			c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
			if c.Run() == nil {
				return nil
			}
		}
	}
	if r, _, err := procCtrlEvent.Call(windows.CTRL_C_EVENT, 0); r == 0 {
		return err
	}
	return nil
}

// ctrlC envoie Ctrl+C à la console d'un autre programme (commande « interrompre »).
func ctrlC(pid uint32) error {
	if r, _, err := procAttachConsole.Call(uintptr(pid)); r == 0 {
		return err
	}
	_, _, _ = procCtrlHandler.Call(0, 1) // ne pas s'arrêter soi-même
	r, _, err := procCtrlEvent.Call(windows.CTRL_C_EVENT, 0)
	if r == 0 {
		return err
	}
	return nil
}

// consoleForGames crée une console cachée partagée avec le jeu : c'est le seul
// moyen de lui envoyer Ctrl+C. Le superviseur reçoit aussi ce Ctrl+C et l'ignore.
func consoleForGames() {
	_, _, _ = procAllocConsole.Call()
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)
}

func killTree(_ *Game, cmd *exec.Cmd) {
	_ = exec.Command("taskkill", "/T", "/F", "/PID", itoa(cmd.Process.Pid)).Run()
}

// --- Machine ----------------------------------------------------------------

func bootID() string {
	ms, _, _ := procTick.Call()
	return strconv.FormatInt(time.Now().Add(-time.Duration(ms)*time.Millisecond).Unix(), 10)
}

func sameBoot(a, b string) bool { // l'heure de démarrage calculée varie de quelques secondes
	x, _ := strconv.ParseInt(a, 10, 64)
	y, _ := strconv.ParseInt(b, 10, 64)
	return x-y < 60 && y-x < 60
}

func totalRAMMB() int {
	var m struct {
		Length, Load                                                    uint32
		Total, Avail, TotalPage, AvailPage, TotalVirt, AvailVirt, Extra uint64
	}
	m.Length = uint32(unsafe.Sizeof(m))
	_, _, _ = procMemStatus.Call(uintptr(unsafe.Pointer(&m)))
	return int(m.Total >> 20)
}

func freeDiskGB(path string) int {
	p, err := windows.UTF16PtrFromString(filepath.VolumeName(path) + `\`)
	if err != nil {
		return -1
	}
	var free uint64
	if windows.GetDiskFreeSpaceEx(p, &free, nil, nil) != nil {
		return -1
	}
	return int(free >> 30)
}

func osName() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "Windows"
	}
	defer k.Close()
	s, _, _ := k.GetStringValue("ProductName")
	return s
}

func portListening(proto string, port int) bool {
	out, err := exec.Command("netstat", "-an", "-p", proto).Output()
	if err != nil {
		return false
	}
	re := regexp.MustCompile(`(?m)^\s*` + proto + `\s+\S+:` + itoa(port) + `\s+(\*:\*|0\.0\.0\.0:0)`)
	return re.Match(out)
}

// --- Pare-feu ---------------------------------------------------------------

func firewallSet(g *Game, p Port, port int, open bool) error {
	name := fmt.Sprintf("Luncher %s %s %s", g.ID, p.Key, p.Proto)
	_ = run("netsh", "advfirewall", "firewall", "delete", "rule", "name="+name) // absent la première fois
	if !open {
		return nil
	}
	return run("netsh", "advfirewall", "firewall", "add", "rule", "name="+name, "dir=in", "action=allow",
		"protocol="+p.Proto, "localport="+itoa(port), "profile=any")
}

func firewallNote() string { return "pare-feu Windows" }
