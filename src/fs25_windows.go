package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func winPath(p string) string { return p }

func fsSetup(link string) error {
	if err := os.MkdirAll(filepath.Join(fsInstallers(), "dlc"), 0o755); err != nil {
		return err
	}
	return fsPrepare(link)
}

// fsScreen : sous Windows, le jeu s'ouvre simplement sur le Bureau.
func fsScreen(context.Context, *Game) (func(string, ...string) error, func(), error) {
	run := func(exe string, args ...string) error {
		c := exec.Command(exe, args...)
		c.Dir = filepath.Dir(exe)
		return c.Run()
	}
	return run, func() {}, nil
}

// fsOpenArchive décompresse un .zip ou monte une image .img/.iso.
func fsOpenArchive(ctx context.Context, p string) (string, func(), error) {
	if strings.HasSuffix(strings.ToLower(p), ".zip") {
		dir := filepath.Join(baseDir, "tmp", "fs25-installeur")
		done := func() { os.RemoveAll(dir) }
		done()
		if err := unzip(p, dir, nil); err != nil {
			done()
			return "", nil, err
		}
		return dir, done, nil
	}
	ps := func(script string) (string, error) {
		c := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
		c.Env = append(os.Environ(), "FS25_IMAGE="+p) // jamais dans le texte du script
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	drive, err := ps(`$ErrorActionPreference='Stop'; (Mount-DiskImage -ImagePath $env:FS25_IMAGE -StorageType ISO -PassThru | Get-Volume).DriveLetter`)
	if err != nil || len(drive) != 1 {
		return "", nil, fmt.Errorf("ouvrez %s d'un double-clic, copiez son contenu dans %s, puis recommencez (%v)", filepath.Base(p), fsInstallers(), err)
	}
	return drive + `:\`, func() { _, _ = ps(`Dismount-DiskImage -ImagePath $env:FS25_IMAGE`) }, nil
}

// fsImportProfile copie la licence et les extensions vers le compte de service.
func fsImportProfile() error {
	docs, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return err
	}
	src := filepath.Join(docs, "My Games", "FarmingSimulator2025")
	files, _ := filepath.Glob(filepath.Join(src, "*.dat"))
	for _, p := range files {
		if err := copyTree(p, filepath.Join(fsProfile(), filepath.Base(p))); err != nil {
			return errors.Join(errors.New("copie de la licence impossible"), err)
		}
	}
	if fileExists(filepath.Join(src, "pdlc")) {
		return copyTree(filepath.Join(src, "pdlc"), filepath.Join(fsProfile(), "pdlc"))
	}
	return nil
}
