package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"html2exeapp/i18n"

	"github.com/josephspurrier/goversioninfo"
)

//go:embed assets
var assets embed.FS

// version はリリースビルド時に -ldflags -X main.version=... で注入される
var version = "dev"

var presetNames []string

// LogHook が設定されていればそちらへ、無ければ標準出力へログを出す
var LogHook func(string)

func logLine(s string) {
	if LogHook != nil {
		LogHook(s)
		return
	}
	fmt.Println(s)
}

// 今のPCの作業領域 (画面-タスクバー) に合わせた最適な既定サイズ
func optimalSize() (int, int) {
	user32 := syscall.NewLazyDLL("user32.dll")
	type rect struct{ Left, Top, Right, Bottom int32 }
	var r rect
	// SPI_GETWORKAREA = 0x0030
	if ret, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0); ret != 0 {
		w := int(float64(r.Right-r.Left) * 0.94)
		h := int(float64(r.Bottom-r.Top) * 0.92)
		if w >= 800 && h >= 600 {
			return w - w%2, h - h%2
		}
	}
	getMetrics := user32.NewProc("GetSystemMetrics")
	sw, _, _ := getMetrics.Call(0) // SM_CXSCREEN
	sh, _, _ := getMetrics.Call(1) // SM_CYSCREEN
	if sw > 0 && sh > 0 {
		return int(sw) * 94 / 100, int(sh) * 88 / 100
	}
	return 1280, 720
}

func loadPresetNames() []string {
	if presetNames != nil {
		return presetNames
	}
	if data, err := assets.ReadFile("assets/icons/names.json"); err == nil {
		json.Unmarshal(data, &presetNames)
	}
	return presetNames
}

func presetFile(idx int, ext string) string {
	dir := filepath.Join(runtimeDir(), "icons")
	os.MkdirAll(dir, 0o755)
	name := fmt.Sprintf("p%02d.%s", idx, ext)
	dest := filepath.Join(dir, name)
	if _, err := os.Stat(dest); err != nil {
		data, err := assets.ReadFile("assets/icons/" + name)
		if err == nil {
			os.WriteFile(dest, data, 0o644)
		}
	}
	return dest
}

var (
	reTitle    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reCanvas   = regexp.MustCompile(`(?is)<canvas[^>]*?width\s*=\s*["']?(\d{2,5})["']?[^>]*?height\s*=\s*["']?(\d{2,5})`)
	reCanvasR  = regexp.MustCompile(`(?is)<canvas[^>]*?height\s*=\s*["']?(\d{2,5})["']?[^>]*?width\s*=\s*["']?(\d{2,5})`)
	reJSSize   = regexp.MustCompile(`(?i)(?:width|gameWidth|WIDTH)\s*[:=]\s*(\d{3,5})\D{0,60}?(?:height|gameHeight|HEIGHT)\s*[:=]\s*(\d{3,5})`)
	reIconLink = regexp.MustCompile(`(?is)<link[^>]*rel\s*=\s*["'][^"']*icon[^"']*["'][^>]*href\s*=\s*["']([^"']+)["']`)
)

func findEntryHTML(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		return filepath.Join(dir, "index.html")
	}
	best, bestDepth := "", 1<<30
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(info.Name()), ".html") {
			rel, _ := filepath.Rel(dir, p)
			depth := strings.Count(rel, string(filepath.Separator))
			if depth < bestDepth {
				best, bestDepth = p, depth
			}
		}
		return nil
	})
	return best
}

type Recommendation struct {
	Entry     string   `json:"entry,omitempty"`
	Title     string   `json:"title,omitempty"`
	Width     int      `json:"width,omitempty"`
	Height    int      `json:"height,omitempty"`
	FixedSize bool     `json:"fixedSize"`
	Flexible  bool     `json:"flexible"`
	Oversize  bool     `json:"oversize"`
	Portrait  bool     `json:"portrait"`
	IconPath  string   `json:"iconPath,omitempty"`
	Log       []string `json:"log"`
	Files     int      `json:"files,omitempty"`
	Bytes     int64    `json:"bytes,omitempty"`
	problem   string   // why this input cannot be built ("" = fine)
}

// HTML を読み、タイトル・大きさ・ファビコンから推奨設定を返す (GUI/CLI 共通)
func AnalyzeGame(p string) *Recommendation {
	rec := &Recommendation{}
	info, err := os.Stat(p)
	if err != nil {
		rec.problem = i18n.T("analyzeNotFound")
		rec.Log = append(rec.Log, rec.problem)
		return rec
	}
	low := strings.ToLower(p)
	if !info.IsDir() && strings.HasSuffix(low, ".zip") {
		analyzeZip(rec, p)
		return rec
	}
	if !info.IsDir() && !strings.HasSuffix(low, ".html") && !strings.HasSuffix(low, ".htm") {
		rec.problem = i18n.T("unsupportedInput")
		rec.Log = append(rec.Log, rec.problem)
		return rec
	}
	if info.IsDir() {
		filepath.Walk(p, func(_ string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				rec.Files++
				rec.Bytes += fi.Size()
			}
			return nil
		})
	} else {
		rec.Files, rec.Bytes = 1, info.Size()
	}
	dir, entryFile := p, ""
	if info.IsDir() {
		entryFile = findEntryHTML(p)
	} else {
		dir, entryFile = filepath.Dir(p), p
	}
	if entryFile == "" {
		rec.problem = i18n.T("analyzeNoHTML")
		rec.Log = append(rec.Log, rec.problem)
		return rec
	}
	data, err := os.ReadFile(entryFile)
	if err != nil {
		rec.problem = err.Error()
		return rec
	}
	html := analyzeHTML(rec, filepath.Base(entryFile), data)
	if m := reIconLink.FindStringSubmatch(html); m != nil {
		cand := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(m[1], "/")))
		if _, err := os.Stat(cand); err == nil {
			rec.IconPath = cand
		}
	}
	if rec.IconPath == "" {
		for _, cand := range []string{"favicon.ico", "favicon.png", "apple-touch-icon.png", "icon.png", "icon.ico"} {
			if _, err := os.Stat(filepath.Join(dir, cand)); err == nil {
				rec.IconPath = filepath.Join(dir, cand)
				break
			}
		}
	}
	// only formats the icon step can really use (an .svg favicon cannot be one)
	switch strings.ToLower(filepath.Ext(rec.IconPath)) {
	case ".ico", ".png", ".jpg", ".jpeg", "":
	default:
		rec.IconPath = ""
	}
	if rec.IconPath != "" {
		rec.Log = append(rec.Log, i18n.T("recIcon"))
	}
	return rec
}

// analyzeZip looks at the start page inside a .zip without unpacking it.
func analyzeZip(rec *Recommendation, p string) {
	r, err := zip.OpenReader(p)
	if err != nil {
		rec.problem = err.Error()
		rec.Log = append(rec.Log, rec.problem)
		return
	}
	defer r.Close()
	var entry *zip.File
	better := func(a, b *zip.File) bool { // index.html first, then the shallowest page (same order as the build)
		ai, bi := strings.EqualFold(filepath.Base(a.Name), "index.html"), strings.EqualFold(filepath.Base(b.Name), "index.html")
		if ai != bi {
			return ai
		}
		return strings.Count(a.Name, "/") < strings.Count(b.Name, "/")
	}
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rec.Files++
		rec.Bytes += int64(f.UncompressedSize64)
		low := strings.ToLower(f.Name)
		if (strings.HasSuffix(low, ".html") || strings.HasSuffix(low, ".htm")) && (entry == nil || better(f, entry)) {
			entry = f
		}
	}
	if entry == nil {
		rec.problem = i18n.T("analyzeNoHTML")
		rec.Log = append(rec.Log, rec.problem)
		return
	}
	rc, err := entry.Open()
	if err != nil {
		rec.problem = err.Error()
		return
	}
	defer rc.Close()
	data, _ := io.ReadAll(io.LimitReader(rc, 2<<20))
	analyzeHTML(rec, filepath.Base(entry.Name), data)
}

// analyzeHTML fills title, entry and size from the start page's text.
func analyzeHTML(rec *Recommendation, base string, data []byte) string {
	if len(data) > 2<<20 {
		data = data[:2<<20]
	}
	html := string(data)
	rec.Log = append(rec.Log, i18n.T("analyzeRead", base))
	if base != "index.html" {
		rec.Entry = base
	}
	if m := reTitle.FindStringSubmatch(html); m != nil {
		if t := strings.Join(strings.Fields(stdhtml.UnescapeString(m[1])), " "); t != "" {
			rec.Title = t
			rec.Log = append(rec.Log, i18n.T("recTitle", t))
		}
	}
	gw, gh := 0, 0
	if m := reCanvas.FindStringSubmatch(html); m != nil {
		gw, _ = strconv.Atoi(m[1])
		gh, _ = strconv.Atoi(m[2])
	} else if m := reCanvasR.FindStringSubmatch(html); m != nil {
		gh, _ = strconv.Atoi(m[1])
		gw, _ = strconv.Atoi(m[2])
	} else if m := reJSSize.FindStringSubmatch(html); m != nil {
		gw, _ = strconv.Atoi(m[1])
		gh, _ = strconv.Atoi(m[2])
	}
	defW, defH := optimalSize()
	if gw >= 200 && gh >= 200 {
		rec.FixedSize = true
		w, h := gw, gh
		if w > defW {
			w = defW
		}
		if h > defH {
			h = defH
		}
		rec.Width, rec.Height = w, h
		rec.Log = append(rec.Log, i18n.T("recSize", gw, gh))
		if gw > defW || gh > defH {
			rec.Oversize = true
			rec.Log = append(rec.Log, i18n.T("recOversize"))
		}
		if gh > gw {
			rec.Portrait = true
			rec.Log = append(rec.Log, i18n.T("analyzePortrait"))
		}
	} else if strings.Contains(html, "100vw") || strings.Contains(html, "100vh") || strings.Contains(html, "innerWidth") {
		rec.Flexible = true
		rec.Width, rec.Height = defW, defH
		rec.Log = append(rec.Log, i18n.T("recFlexible"))
	} else {
		rec.Log = append(rec.Log, i18n.T("analyzeNoFixed"))
	}
	return html
}

func appDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// baseDir is where _runtime and dist-exe live: next to the exe (portable), or
// %LOCALAPPDATA%\Html2Exe when that folder cannot be written (Program Files,
// a read-only share). HTML2EXE_HOME overrides both; HTML2EXE_OUT moves only dist-exe.
var baseDirOnce sync.Once
var baseDirPath string

func baseDir() string {
	baseDirOnce.Do(func() {
		if d := os.Getenv("HTML2EXE_HOME"); d != "" {
			baseDirPath = d
			return
		}
		baseDirPath = appDir()
		probe := filepath.Join(baseDirPath, ".html2exe-write-test")
		if f, err := os.Create(probe); err == nil {
			f.Close()
			os.Remove(probe)
			return
		}
		if l := os.Getenv("LOCALAPPDATA"); l != "" {
			baseDirPath = filepath.Join(l, "Html2Exe")
		}
	})
	return baseDirPath
}
func runtimeDir() string { return filepath.Join(baseDir(), "_runtime") }

func sanitize(name string) string {
	r := strings.NewReplacer("\\", "_", "/", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_")
	s := strings.Map(func(c rune) rune {
		if c < 32 {
			return -1
		}
		return c
	}, r.Replace(name))
	s = strings.TrimRight(strings.TrimSpace(s), ". ")
	if rs := []rune(s); len(rs) > 80 {
		s = strings.TrimRight(string(rs[:80]), ". ")
	}
	base := strings.ToUpper(strings.SplitN(s, ".", 2)[0])
	if s == "" {
		return "game"
	}
	if len(base) >= 3 && strings.Contains(" CON PRN AUX NUL COM1 COM2 COM3 COM4 COM5 COM6 COM7 COM8 COM9 LPT1 LPT2 LPT3 LPT4 LPT5 LPT6 LPT7 LPT8 LPT9 ", " "+base+" ") {
		return "_" + s
	}
	return s
}

// download fetches a build tool and refuses it unless it is exactly the
// file published by its maker (SHA-256 pinned here). Tries three times: a
// first build should not fail because of one dropped connection.
func download(url, sha, dest string) error {
	logLine(i18n.T("downloading", url))
	var err error
	for try := 0; try < 3; try++ {
		if try > 0 {
			logLine(i18n.T("errorPrefix", err.Error()))
			time.Sleep(time.Duration(try) * 3 * time.Second)
		}
		if err = downloadOnce(url, sha, dest); err == nil {
			return nil
		}
		os.Remove(dest)
	}
	return err
}

func downloadOnce(url, sha, dest string) error {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSHandshakeTimeout = 30 * time.Second
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr}).Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d (%s)", resp.StatusCode, url)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	sum := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, sum), resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if got := hex.EncodeToString(sum.Sum(nil)); err == nil && got != sha {
		err = fmt.Errorf("SHA-256 mismatch: %s (%s)", url, got)
	}
	return err
}

func unzip(zipPath, dest string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, file := range r.File {
		name := filepath.Clean(file.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		path := filepath.Join(dest, name)
		if file.FileInfo().IsDir() {
			os.MkdirAll(path, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(path), 0o755)
		rc, err := file.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(path)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func copyDir(src, dest string) error {
	return filepath.Walk(src, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

// ゲーム一式を gameDir に集め、開始ページ (ファイル名) を返す
func prepareGame(src, gameDir, entryName string) (string, error) {
	os.MkdirAll(gameDir, 0o755)
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	switch {
	case info.IsDir():
		if err := copyDir(src, gameDir); err != nil {
			return "", err
		}
	case strings.HasSuffix(strings.ToLower(src), ".zip"):
		if err := unzip(src, gameDir); err != nil {
			return "", err
		}
	case strings.HasSuffix(strings.ToLower(src), ".html") || strings.HasSuffix(strings.ToLower(src), ".htm"):
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(gameDir, "index.html"), data, 0o644); err != nil {
			return "", err
		}
		return "index.html", nil
	default:
		return "", fmt.Errorf("%s", i18n.T("unsupportedInput"))
	}
	// 開始ページを探す: 指定 > index.html > 一番浅い .html
	var htmls []string
	filepath.Walk(gameDir, func(path string, info fs.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			low := strings.ToLower(info.Name())
			if strings.HasSuffix(low, ".html") || strings.HasSuffix(low, ".htm") {
				htmls = append(htmls, path)
			}
		}
		return nil
	})
	if len(htmls) == 0 {
		return "", fmt.Errorf("%s", i18n.T("noEntry"))
	}
	var chosen string
	for _, h := range htmls {
		if entryName != "" && strings.EqualFold(filepath.Base(h), entryName) {
			chosen = h
			break
		}
		if entryName == "" && strings.EqualFold(filepath.Base(h), "index.html") {
			chosen = h
			break
		}
	}
	if chosen == "" {
		sort.Slice(htmls, func(i, j int) bool { return len(htmls[i]) < len(htmls[j]) })
		chosen = htmls[0]
		logLine(i18n.T("entryLog", filepath.Base(chosen)))
	}
	// 開始ページのあるフォルダをルートにし直す
	root := filepath.Dir(chosen)
	if root != gameDir {
		tmp := gameDir + "_root"
		os.RemoveAll(tmp)
		if err := copyDir(root, tmp); err != nil {
			return "", err
		}
		os.RemoveAll(gameDir)
		if err := os.Rename(tmp, gameDir); err != nil {
			return "", err
		}
	}
	return filepath.Base(chosen), nil
}

func writeConfig(work, title string, width, height int, entry, dispMode, winMode string) error {
	cfg, err := json.Marshal(map[string]any{"title": title, "width": width, "height": height, "entry": entry, "displayMode": dispMode, "windowMode": winMode})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(work, "config.json"), cfg, 0o644)
}

func runCmd(dir string, env []string, name string, args ...string) error {
	logLine("> " + name + " " + strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW: 黒い画面を出さない
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	stdout, _ := cmd.StdoutPipe()
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		logLine(sc.Text())
	}
	return cmd.Wait()
}

// The tools are pinned: every PC builds with the same versions, whatever else
// is installed. The version is part of the folder name, so an update of
// Html2Exe fetches the new ones by itself.
const (
	goVersion   = "1.27.5"
	goSHA       = "d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847"
	nodeVersion = "24.24.0"
	nodeSHA     = "97cde0e6f2bfc44422cdb37ea507ca06f257b8bd70852ee532d44684e46561fc"
)

// fetchTool downloads and unpacks one tool into _runtime/<dir>. inner is the
// top folder inside the zip.
func fetchTool(url, sha, inner, dir string) error {
	rt := runtimeDir()
	os.MkdirAll(rt, 0o755)
	zipPath, tmp := filepath.Join(rt, dir+".zip"), filepath.Join(rt, dir+".tmp")
	if err := download(url, sha, zipPath); err != nil {
		return err
	}
	defer os.Remove(zipPath)
	defer os.RemoveAll(tmp)
	os.RemoveAll(tmp)
	if err := unzip(zipPath, tmp); err != nil {
		return err
	}
	dest := filepath.Join(rt, dir)
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	return os.Rename(filepath.Join(tmp, inner), dest)
}

func ensureGo() (string, error) {
	dir := "go" + goVersion
	local := filepath.Join(runtimeDir(), dir, "bin", "go.exe")
	if _, err := os.Stat(local); err == nil {
		return local, nil
	}
	logLine(i18n.T("setupGo"))
	return local, fetchTool("https://go.dev/dl/go"+goVersion+".windows-amd64.zip", goSHA, "go", dir)
}

// goEnv keeps the build away from Go settings and caches of this PC.
func goEnv() []string {
	rt := runtimeDir()
	return []string{
		"GOPATH=" + filepath.Join(rt, "gopath"),
		"GOMODCACHE=" + filepath.Join(rt, "gopath", "pkg", "mod"),
		"GOCACHE=" + filepath.Join(rt, "gocache"),
		"GOROOT=", "GOENV=off", "GOFLAGS=", "GOTOOLCHAIN=local", "GOWORK=off",
		"CGO_ENABLED=0", "GOOS=windows", "GOARCH=amd64",
	}
}

// goBuild compiles the program in work. -trimpath matters: without it the
// finished game would contain folder names of this PC, such as the user name.
func goBuild(goExe, work, out string) error {
	return runCmd(work, goEnv(), goExe, "build", "-trimpath", "-buildvcs=false", "-ldflags", "-H windowsgui -s -w", "-o", out, ".")
}

func npmCLI(nodeDir string) string {
	return filepath.Join(nodeDir, "node_modules", "npm", "bin", "npm-cli.js")
}

// workDir is a fresh build folder. The name is a hash of the title, so any
// title gives a short plain path (no spaces, "&", or path-length trouble).
func workDir(kind, title string) (string, error) {
	sum := sha256.Sum256([]byte(title))
	d := filepath.Join(runtimeDir(), kind, hex.EncodeToString(sum[:6]))
	if err := os.RemoveAll(d); err != nil {
		return "", err
	}
	return d, os.MkdirAll(d, 0o755)
}

func ensureNode() (string, error) {
	inner := "node-v" + nodeVersion + "-win-x64"
	dir := filepath.Join(runtimeDir(), inner)
	if _, err := os.Stat(npmCLI(dir)); err == nil {
		return dir, nil
	}
	logLine(i18n.T("setupNode"))
	return dir, fetchTool("https://nodejs.org/dist/v"+nodeVersion+"/"+inner+".zip", nodeSHA, inner, inner)
}

func outDir() string {
	d := os.Getenv("HTML2EXE_OUT")
	if d == "" {
		d = filepath.Join(baseDir(), "dist-exe")
	}
	os.MkdirAll(d, 0o755)
	return d
}

func jsonStr(s string) string { b, _ := json.Marshal(s); return string(b) }

func gameTitle(src, name string) string {
	if name != "" {
		return name
	}
	base := filepath.Base(src)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// ---------- アイコン ----------

func resolveIconICO(iconPath string) ([]byte, error) {
	if iconPath == "" {
		return assets.ReadFile("assets/default.ico")
	}
	ext := strings.ToLower(filepath.Ext(iconPath))
	switch ext {
	case ".ico":
		return os.ReadFile(iconPath)
	case ".png":
		data, err := os.ReadFile(iconPath)
		if err != nil {
			return nil, err
		}
		return wrapPNGtoICO(data)
	case ".jpg", ".jpeg":
		f, err := os.Open(iconPath)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
		return wrapPNGtoICO(buf.Bytes())
	}
	return nil, fmt.Errorf("%s", i18n.T("iconUnsupported"))
}

func wrapPNGtoICO(pngData []byte) ([]byte, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return nil, err
	}
	wb, hb := byte(0), byte(0)
	if cfg.Width < 256 {
		wb = byte(cfg.Width)
	}
	if cfg.Height < 256 {
		hb = byte(cfg.Height)
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	buf.WriteByte(wb)
	buf.WriteByte(hb)
	buf.WriteByte(0)
	buf.WriteByte(0)
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(32))
	binary.Write(&buf, binary.LittleEndian, uint32(len(pngData)))
	binary.Write(&buf, binary.LittleEndian, uint32(22))
	buf.Write(pngData)
	return buf.Bytes(), nil
}

func writeIconFile(dir, iconPath string) (string, error) {
	data, err := resolveIconICO(iconPath)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(dir, "icon.ico")
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// icon.ico + resource.syso を生成 (go build が自動で取り込む)
func writeIconResource(dir, iconPath, product string) error {
	icoPath, err := writeIconFile(dir, iconPath)
	if err != nil {
		return err
	}
	vi := &goversioninfo.VersionInfo{}
	vi.IconPath = icoPath
	vi.Build()
	return vi.WriteSyso(filepath.Join(dir, "resource.syso"), "amd64")
}

// 完全版のスタブ: アイコン指定時はそのアイコンでスタブをビルドし直す
func stubBytes(iconPath, title string) ([]byte, error) {
	if iconPath == "" {
		return assets.ReadFile("assets/stub.exe")
	}
	goExe, err := ensureGo()
	if err != nil {
		return nil, err
	}
	work := filepath.Join(runtimeDir(), "work-stub")
	os.RemoveAll(work)
	os.MkdirAll(work, 0o755)
	for _, pair := range [][2]string{{"main.go", "main.go"}, {"i18n.go", "i18n.go"}, {"gomod.txt", "go.mod"}} {
		data, err := assets.ReadFile("assets/stub-src/" + pair[0])
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(work, pair[1]), data, 0o644); err != nil {
			return nil, err
		}
	}
	if err := writeIconResource(work, iconPath, title); err != nil {
		return nil, err
	}
	logLine(i18n.T("stubBuilding"))
	if err := goBuild(goExe, work, "stub.exe"); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(work, "stub.exe"))
}

// ---------- 軽量版 (WebView2 / Go) ----------

func buildLite(src, name string, width, height int, entry, dispMode, winMode, iconPath string) (string, error) {
	goExe, err := ensureGo()
	if err != nil {
		return "", err
	}
	title := gameTitle(src, name)
	safe := sanitize(title)
	work, err := workDir("work-lite", title)
	if err != nil {
		return "", err
	}
	for _, pair := range [][2]string{{"main.go", "main.go"}, {"i18n.go", "i18n.go"}, {"gomod.txt", "go.mod"}, {"gosum.txt", "go.sum"}, {"../third-party-licenses.txt", "licenses.txt"}} {
		data, err := assets.ReadFile(path.Join("assets/template-go", pair[0]))
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(work, pair[1]), data, 0o644); err != nil {
			return "", err
		}
	}
	entryFile, err := prepareGame(src, filepath.Join(work, "game"), entry)
	if err != nil {
		return "", err
	}
	if err := writeConfig(work, title, width, height, entryFile, dispMode, winMode); err != nil {
		return "", err
	}
	if err := writeIconResource(work, iconPath, title); err != nil {
		logLine(i18n.T("iconSkip", err.Error()))
	}
	logLine(i18n.T("buildingLite"))
	if err := goBuild(goExe, work, "player.exe"); err != nil {
		return "", fmt.Errorf("%s", i18n.T("goBuildFail", err.Error()))
	}
	dest := filepath.Join(outDir(), safe+".exe")
	data, err := os.ReadFile(filepath.Join(work, "player.exe"))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, data, 0o755); err != nil {
		return "", err
	}
	fi, _ := os.Stat(dest)
	logLine(i18n.T("sizeMB", float64(fi.Size())/1024/1024))
	return dest, nil
}

// ---------- 完全版 (Electron + SFXスタブ) ----------

// buildElectron runs the shared Electron build and returns the
// win-unpacked folder plus the sanitized game name. Full wraps it
// into a single exe; Steam ships the folder as-is.
func buildElectron(src, name string, width, height int, entry, dispMode, winMode, iconPath string) (unpacked, safe, title string, err error) {
	nodeDir, err := ensureNode()
	if err != nil {
		return "", "", "", err
	}
	title = gameTitle(src, name)
	safe = sanitize(title)
	work, err := workDir("work-full", title)
	if err != nil {
		return "", "", "", err
	}
	mainJS, err := assets.ReadFile("assets/template-full/main.js")
	if err != nil {
		return "", "", "", err
	}
	if err := os.WriteFile(filepath.Join(work, "main.js"), mainJS, 0o644); err != nil {
		return "", "", "", err
	}
	entryFile, err := prepareGame(src, filepath.Join(work, "game"), entry)
	if err != nil {
		return "", "", "", err
	}
	if err := writeConfig(work, title, width, height, entryFile, dispMode, winMode); err != nil {
		return "", "", "", err
	}
	_, icoErr := writeIconFile(work, iconPath)
	if icoErr != nil {
		logLine(i18n.T("iconSkip", icoErr.Error()))
	}
	pkg := fmt.Sprintf(`{
  "name": "html-game", "version": "1.0.0", "description": %s, "main": "main.js",
  "scripts": {"dist": "electron-builder --win dir --x64"},
  "devDependencies": {"electron": "45.8.2", "electron-builder": "26.18.0"},
  "build": {"appId": "jp.html2exe.game", "productName": %s,
    "files": ["main.js", "config.json", "game/**/*"],
    "win": {"target": "dir", "signAndEditExecutable": false},
    "electronFuses": {"runAsNode": false, "enableNodeOptionsEnvironmentVariable": false, "enableNodeCliInspectArguments": false},
    "directories": {"output": "release"}}
}`, jsonStr(title), jsonStr(safe))
	if icoErr == nil {
		pkg = strings.Replace(pkg, `"files": ["main.js", "config.json", "game/**/*"]`, `"files": ["main.js", "config.json", "game/**/*", "icon.ico"]`, 1)
		pkg = strings.Replace(pkg, `"win": {"target": "dir", "signAndEditExecutable": false}`, `"win": {"target": "dir", "signAndEditExecutable": false, "icon": "icon.ico"}`, 1)
	}
	if err := os.WriteFile(filepath.Join(work, "package.json"), []byte(pkg), 0o644); err != nil {
		return "", "", "", err
	}
	// Every npm package is pinned with its checksum, and none may run a script.
	lock, err := assets.ReadFile("assets/template-full/package-lock.json")
	if err != nil {
		return "", "", "", err
	}
	if err := os.WriteFile(filepath.Join(work, "package-lock.json"), lock, 0o644); err != nil {
		return "", "", "", err
	}
	// node.exe is started directly, never through cmd.exe: a title such as
	// "Rock & Roll" or a folder with spaces would break the command line.
	node := filepath.Join(nodeDir, "node.exe")
	env := []string{"CSC_IDENTITY_AUTO_DISCOVERY=false", "PATH=" + nodeDir + ";" + os.Getenv("PATH")}
	logLine(i18n.T("partsDownloading"))
	if err := runCmd(work, env, node, npmCLI(nodeDir), "ci", "--ignore-scripts", "--no-audit", "--no-fund"); err != nil {
		return "", "", "", fmt.Errorf("%s", i18n.T("npmFail", err.Error()))
	}
	logLine(i18n.T("buildingFull"))
	builder := filepath.Join(work, "node_modules", "electron-builder", "cli.js")
	if err := runCmd(work, env, node, builder, "--win", "dir", "--x64"); err != nil {
		return "", "", "", fmt.Errorf("%s", i18n.T("builderFail", err.Error()))
	}
	unpacked = filepath.Join(work, "release", "win-unpacked")
	// 本体 exe を game.exe に統一する
	entries, _ := os.ReadDir(unpacked)
	for _, e := range entries {
		if strings.HasSuffix(strings.ToLower(e.Name()), ".exe") {
			os.Rename(filepath.Join(unpacked, e.Name()), filepath.Join(unpacked, "game.exe"))
			break
		}
	}
	if _, err := os.Stat(filepath.Join(unpacked, "game.exe")); err != nil {
		return "", "", "", fmt.Errorf("%s", i18n.T("mainExeMissing"))
	}
	return unpacked, safe, title, nil
}

// buildFull: Electron folder zipped behind the self-extracting stub
// = one exe file that runs anywhere.
func buildFull(src, name string, width, height int, entry, dispMode, winMode, iconPath string) (string, error) {
	unpacked, safe, title, err := buildElectron(src, name, width, height, entry, dispMode, winMode, iconPath)
	if err != nil {
		return "", err
	}
	work := filepath.Dir(filepath.Dir(unpacked))
	// zip 化してスタブに結合 = 単体 exe
	var buf strings.Builder
	_ = buf
	lic, err := assets.ReadFile("assets/third-party-licenses.txt")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(unpacked, "LICENSES.launcher.txt"), lic, 0o644); err != nil {
		return "", err
	}
	zipPath := filepath.Join(work, "app.zip")
	if err := zipDir(unpacked, zipPath); err != nil {
		return "", err
	}
	stub, err := stubBytes(iconPath, title)
	if err != nil {
		return "", err
	}
	zipData, err := os.ReadFile(zipPath)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(outDir(), safe+"_full.exe")
	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := out.Write(stub); err != nil {
		return "", err
	}
	if _, err := out.Write(zipData); err != nil {
		return "", err
	}
	fi, _ := os.Stat(dest)
	logLine(i18n.T("sizeMB", float64(fi.Size())/1024/1024))
	return dest, nil
}

// buildSteam: the Electron folder as-is, ready to upload as a
// SteamPipe depot. No self-extraction, nothing written to
// %LOCALAPPDATA% at launch. The launch exe keeps the game name
// (<safe>.exe) so Steam's launch option and Task Manager show the
// game, not a generic "game.exe".
func buildSteam(src, name string, width, height int, entry, dispMode, winMode, iconPath string) (string, error) {
	unpacked, safe, _, err := buildElectron(src, name, width, height, entry, dispMode, winMode, iconPath)
	if err != nil {
		return "", err
	}
	logLine(i18n.T("buildingSteam"))
	dest := filepath.Join(outDir(), safe+"_steam")
	if err := os.RemoveAll(dest); err != nil {
		return "", err
	}
	if err := copyDir(unpacked, dest); err != nil {
		return "", err
	}
	// buildElectron renamed the main exe to game.exe for the stub;
	// for Steam, name it after the game.
	if err := os.Rename(filepath.Join(dest, "game.exe"), filepath.Join(dest, safe+".exe")); err != nil {
		return "", err
	}
	logLine(i18n.T("sizeMB", float64(dirSize(dest))/1024/1024))
	return dest, nil
}

// steamExePath returns the launch exe inside a Steam output folder.
func steamExePath(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	best, bestSize := "", int64(-1)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".exe") {
			continue
		}
		if fi, err := e.Info(); err == nil && fi.Size() > bestSize {
			best, bestSize = filepath.Join(dir, e.Name()), fi.Size()
		}
	}
	return best
}

func dirSize(root string) int64 {
	var total int64
	filepath.Walk(root, func(_ string, info fs.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func zipDir(root, zipPath string) error {
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	defer zw.Close()
	return filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		w, err := zw.CreateHeader(&zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate})
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
}

// localizedPresetNames returns the 12 preset icon names in the
// current UI language (names.json keeps the Japanese originals,
// which the CLI still accepts as preset keys).
func localizedPresetNames() []string {
	names := make([]string, 12)
	for i := range names {
		names[i] = i18n.T(fmt.Sprintf("preset%d", i+1))
	}
	return names
}
