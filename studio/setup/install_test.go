package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func zipOf(t *testing.T, files map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, c := range files {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(c))
	}
	z.Close()
	return b.Bytes()
}

func read(p string) string { b, _ := os.ReadFile(p); return string(b) }

func TestInstallUpdateRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "あ b & c", "GogashareStudio")
	os.MkdirAll(dir, 0o755)
	if err := install(zipOf(t, map[string]string{program: "1", "docs/OLD.md": "old", "README.md": "1"}), dir); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(dir, "dist-exe", "my game.exe")
	os.MkdirAll(filepath.Dir(own), 0o755)
	os.WriteFile(own, []byte("game"), 0o644)
	if err := install(zipOf(t, map[string]string{program: "2", "README.md": "2"}), dir); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(dir, program)) != "2" || read(filepath.Join(dir, "docs/OLD.md")) != "" {
		t.Error("the update left old files")
	}
	if err := install([]byte("broken"), dir); err == nil || read(filepath.Join(dir, program)) != "2" {
		t.Error("a broken payload must change nothing")
	}
	if err := install(zipOf(t, map[string]string{"../evil": "x"}), dir); err == nil || read(filepath.Join(dir, "../evil")) != "" {
		t.Error("a name outside the folder was accepted")
	}
	if err := remove(dir); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(dir, program)) != "" || read(own) != "game" {
		t.Error("remove must take the program and leave the user's game")
	}
	os.RemoveAll(filepath.Join(dir, "dist-exe"))
	os.WriteFile(filepath.Join(dir, fileList), []byte("../../keep\n"), 0o644)
	keep := filepath.Join(dir, "../../keep")
	os.WriteFile(keep, []byte("k"), 0o644)
	if remove(dir); read(keep) != "k" {
		t.Error("a list entry outside the folder was deleted")
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("the empty folder stayed")
	}
}

func TestRemoveByName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Tools")
	os.MkdirAll(filepath.Join(dir, "a", "b"), 0o755)
	os.WriteFile(filepath.Join(dir, "a", "b", "f"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "g"), nil, 0o444)
	os.Chmod(filepath.Join(dir, "a", "b"), 0o555)
	if removeByName(dir); !os.IsNotExist(func() error { _, err := os.Stat(dir); return err }()) {
		t.Error("something stayed")
	}
}

func TestTexts(t *testing.T) {
	for lang, x := range texts {
		for i, s := range []string{x.install, x.remove, x.running, x.failed} {
			if s == "" {
				t.Error(lang, i, "is empty")
			}
		}
	}
	for in, want := range map[string]string{"ja-JP": "ja", "zh-TW": "zh-Hant", "zh-Hant-HK": "zh-Hant", "zh-CN": "zh-Hans", "pt-BR": "pt", "xx": "en"} {
		if textFor([]string{in}) != texts[want] {
			t.Error(in, "is not", want)
		}
	}
}
