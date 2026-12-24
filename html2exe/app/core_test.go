package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	for in, want := range map[string]string{"Rock & Roll": "Rock & Roll", "a/b:c": "a_b_c", "end. ": "end", "": "game", "con": "_con", "NUL.x": "_NUL.x", "co": "co", "...": "game"} {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAnalyzeInputs(t *testing.T) {
	d := t.TempDir()
	if AnalyzeGame(filepath.Join(d, "nope")).problem == "" || AnalyzeGame(d).problem == "" {
		t.Fatal("missing input and a folder without HTML must be reported")
	}
	page := []byte("<title>Rock &amp;\n Roll</title><canvas width=640 height=480></canvas>")
	os.WriteFile(filepath.Join(d, "index.html"), page, 0o644)
	z := filepath.Join(d, "g.zip")
	f, _ := os.Create(z)
	w := zip.NewWriter(f)
	for _, n := range []string{"a/deep/other.html", "a/index.html"} {
		e, _ := w.Create(n)
		e.Write(page)
	}
	w.Close()
	f.Close()
	for _, p := range []string{d, z, filepath.Join(d, "index.html")} {
		r := AnalyzeGame(p)
		if r.problem != "" || r.Title != "Rock & Roll" || r.Width != 640 || r.Height != 480 || r.Entry != "" {
			t.Errorf("%s: %+v", p, r)
		}
	}
	os.WriteFile(filepath.Join(d, "x.txt"), nil, 0o644)
	if AnalyzeGame(filepath.Join(d, "x.txt")).problem == "" {
		t.Error("a .txt is not a game")
	}
}

func TestConfigIsJSON(t *testing.T) {
	d := t.TempDir()
	title := "quote \" back\\slash \u0007 \U000e0001 星"
	if err := writeConfig(d, title, 1, 2, "i.html", "auto", "window"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "config.json"))
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil || m["title"] != title {
		t.Fatalf("%v %v", err, m)
	}
}

// Without its state the page shows no text at all.
func TestPageHasState(t *testing.T) {
	p := pageHTML(1280, 720, "")
	i, j := strings.Index(p, "window.__H2E__ = {"), strings.Index(p, "const S = window.__H2E__")
	if i < 0 || j < i {
		t.Fatal("the state is not in front of the page's script")
	}
	if strings.Contains(uiHTML, "\r") {
		t.Fatal("ui.html has Windows line ends: check .gitattributes")
	}
}
