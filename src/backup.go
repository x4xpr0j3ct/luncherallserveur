package main

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func backupDir(g *Game) string { return filepath.Join(baseDir, "backups", g.ID) }

func listBackups(g *Game) []string {
	l, _ := filepath.Glob(filepath.Join(backupDir(g), "*.zip"))
	sort.Strings(l) // noms horodatés : ordre chronologique
	return l
}

func newestBackup(g *Game) time.Time {
	if l := listBackups(g); len(l) > 0 {
		if st, err := os.Stat(l[len(l)-1]); err == nil {
			return st.ModTime()
		}
	}
	return time.Time{}
}

// backup archive les mondes et réglages (serveur arrêté), puis supprime les plus anciennes.
func backup(g *Game, c *GameConfig) error {
	if err := os.MkdirAll(backupDir(g), 0o750); err != nil {
		return err
	}
	dst := filepath.Join(backupDir(g), time.Now().Format("2006-01-02_15h04m05")+".zip")
	f, err := os.OpenFile(dst+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	z := zip.NewWriter(f)
	count := 0
	for _, s := range g.Saves {
		if s == "@world" {
			s = c.World
		}
		base := g.dir()
		if s == "@profil" { // Farming Simulator range ses parties hors du dossier du jeu
			base, s = fsProfile(), "."
		}
		root := filepath.Join(base, filepath.FromSlash(s))
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) && p == root {
				return nil // pas encore de monde
			}
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			if strings.Contains(filepath.ToSlash(rel), "/Saved/Logs/") {
				return nil
			}
			if g.ID == "fs25" && !fsSaved(filepath.ToSlash(rel)) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			h, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			h.Name, h.Method = filepath.ToSlash(rel), zip.Deflate
			w, err := z.CreateHeader(h)
			if err != nil {
				return err
			}
			in, err := os.Open(p)
			if err != nil {
				return err
			}
			defer in.Close()
			_, err = io.Copy(w, in)
			count++
			return err
		})
		if err != nil {
			break
		}
	}
	if e := z.Close(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil || count == 0 {
		os.Remove(dst + ".part")
		return err
	}
	if err := os.Rename(dst+".part", dst); err != nil {
		return err
	}
	l := listBackups(g)
	for len(l) > c.BackupKeep {
		if err := os.Remove(l[0]); err != nil {
			return err
		}
		l = l[1:]
	}
	return nil
}
