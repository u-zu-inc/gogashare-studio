package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	program  = "GogashareStudio.exe"
	fileList = "installed-files.txt" // what the uninstaller may delete
)

var errRunning = errors.New("running")

// inUse reports whether one of our programs in dir is running: Windows does
// not let anyone write to the file of a running program.
func inUse(dir string) bool {
	for _, n := range []string{program, "gogashare-studio-cli.exe", "html2exe-cli.exe"} {
		f, err := os.OpenFile(filepath.Join(dir, n), os.O_RDWR, 0)
		if err == nil {
			f.Close()
		} else if !errors.Is(err, fs.ErrNotExist) {
			return true
		}
	}
	return false
}

// install puts the files of the zip into dir. Everything is written beside the
// old files first, so a full disk or a broken file leaves the old version whole.
func install(data []byte, dir string) error {
	if inUse(dir) {
		return errRunning
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".new")
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	var names []string
	for _, f := range z.File {
		if !filepath.IsLocal(filepath.FromSlash(f.Name)) {
			return fmt.Errorf("bad name %q", f.Name)
		}
		if err := unpack(f, filepath.Join(tmp, filepath.FromSlash(f.Name))); err != nil {
			return err
		}
		names = append(names, f.Name)
	}
	old := readList(dir)
	// The list first: a file that is there must always be known to the uninstaller.
	if err := os.WriteFile(filepath.Join(dir, fileList), []byte(strings.Join(union(names, old), "\n")+"\n"), 0o644); err != nil {
		return err
	}
	for _, n := range names {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(tmp, filepath.FromSlash(n)), p); err != nil {
			return err
		}
	}
	for _, n := range old { // files that this version no longer has
		if !contains(names, n) {
			removeFile(dir, n)
		}
	}
	return os.WriteFile(filepath.Join(dir, fileList), []byte(strings.Join(names, "\n")+"\n"), 0o644)
}

func unpack(f *zip.File, to string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	w, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r) // checks the CRC at the end
	if e := w.Close(); err == nil {
		err = e
	}
	return err
}

// remove deletes the listed files and the folders that are empty afterwards.
// Anything else in the folder was not put there by the installer and stays.
func remove(dir string) error {
	if inUse(dir) {
		return errRunning
	}
	var first error
	for _, n := range append(readList(dir), fileList) {
		if err := removeFile(dir, n); err != nil && first == nil {
			first = err
		}
	}
	os.Remove(dir) // only when nothing else is in it
	return first
}

// removeFile deletes one file and the folders in dir that it leaves empty.
func removeFile(dir, n string) error {
	p := filepath.Join(dir, filepath.FromSlash(n))
	err := os.Remove(p)
	for d := filepath.Dir(p); len(d) > len(dir) && os.Remove(d) == nil; d = filepath.Dir(d) {
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// removeTree deletes a folder. os.RemoveAll gives up at once when Windows
// redirects AppData, as it does for programs started from a Store app, so what
// it leaves is deleted name by name. Links are deleted, not followed.
func removeTree(dir string) {
	if os.RemoveAll(dir) != nil {
		removeByName(dir)
	}
}

func removeByName(dir string) {
	var all []string
	filepath.WalkDir(dir, func(p string, _ fs.DirEntry, _ error) error {
		all = append(all, p)
		return nil
	})
	for i := len(all) - 1; i >= 0; i-- {
		if os.Remove(all[i]) != nil {
			os.Chmod(all[i], 0o700) // folders of the Go module cache are read-only
			os.Remove(all[i])
		}
	}
}

func readList(dir string) []string {
	b, _ := os.ReadFile(filepath.Join(dir, fileList))
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && filepath.IsLocal(filepath.FromSlash(l)) {
			out = append(out, l)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func union(a, b []string) []string {
	out := append([]string{}, a...)
	for _, x := range b {
		if !contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}
