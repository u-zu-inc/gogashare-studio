//go:build !cli

package main

// Html2Exe GUI: a game-tool style window (stage + one big build
// button) rendered with WebView2 and embedded HTML/CSS/JS (ui.html).
// The page only ever shows our own UI; the user's game HTML is
// analysed as text and never executed in this window, so the Go
// bindings below are not exposed to untrusted code.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"html2exeapp/i18n"

	"github.com/jchv/go-webview2"
)

type guiApp struct {
	w        webview2.WebView
	mu       sync.Mutex
	ready    bool
	queued   []map[string]any
	lastDest string // finished exe file, or Steam folder
	lastRun  string // executable to launch (inside lastDest for Steam)
	building bool
}

func main() {
	i18n.Init()
	app := &guiApp{}
	LogHook = func(s string) {
		fmt.Println(s)
		app.emit(map[string]any{"type": "log", "text": s})
	}

	defW, defH := optimalSize()
	initialPath := ""
	if len(os.Args) > 1 {
		if _, err := os.Stat(os.Args[1]); err == nil {
			initialPath = os.Args[1] // dropped onto the exe icon
		}
	}

	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "Html2Exe", "webview2")
	_ = os.MkdirAll(dataPath, 0o755)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug: false, AutoFocus: true, DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title: i18n.T("windowTitle"), Width: 860, Height: 860, Center: true,
		},
	})
	if w == nil {
		// No WebView2 runtime: explain instead of showing a blank window.
		messageBox("Html2Exe", i18n.T("uiNoWebView2"))
		return
	}
	app.w = w
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	setFormIcon(hwnd)
	w.SetSize(760, 680, webview2.HintMin)

	acceptDrops(w, func(path string) {
		app.emit(map[string]any{"type": "drop", "path": path})
	})

	app.bind(hwnd)
	w.SetHtml(pageHTML(defW, defH, initialPath))
	logLine(i18n.T("defaultSize", defW, defH))
	logLine(i18n.T("dropHint"))
	w.Run()
}

// emit sends an event to the page, queueing until it signals ready.
func (a *guiApp) emit(ev map[string]any) {
	a.mu.Lock()
	if !a.ready || a.w == nil {
		a.queued = append(a.queued, ev)
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	a.dispatchEvent(ev)
}

func (a *guiApp) dispatchEvent(ev map[string]any) {
	raw, _ := json.Marshal(ev)
	a.w.Dispatch(func() {
		a.w.Eval("window.h2eEvent && window.h2eEvent(" + string(raw) + ")")
	})
}

func (a *guiApp) bind(hwnd uintptr) {
	w := a.w
	_ = w.Bind("h2eReady", func() {
		a.mu.Lock()
		a.ready = true
		queued := a.queued
		a.queued = nil
		a.mu.Unlock()
		for _, ev := range queued {
			a.dispatchEvent(ev)
		}
	})
	_ = w.Bind("h2eAnalyze", func(path string) analyzeResult {
		res := analyzeForPage(path)
		for _, l := range res.Log {
			logLine(l)
		}
		return res
	})
	_ = w.Bind("h2ePickFolder", func() string {
		return pickFolder(hwnd, i18n.T("dlgFolder"))
	})
	_ = w.Bind("h2ePickFile", func() string {
		return pickFile(hwnd, i18n.T("dlgFile"), i18n.T("filterGame"))
	})
	_ = w.Bind("h2ePickIcon", func() map[string]string {
		p := pickFile(hwnd, i18n.T("dlgIcon"), i18n.T("filterIcon"))
		if p == "" {
			return nil
		}
		return map[string]string{"path": p, "img": fileDataURI(p)}
	})
	_ = w.Bind("h2eSetLanguage", func(code string) map[string]any {
		st := languageState(code)
		w.SetTitle(i18n.T("windowTitle"))
		return st
	})
	_ = w.Bind("h2eFixTranslation", func() { openURL(fixTranslationURL()) })
	_ = w.Bind("h2eBuild", func(raw string) {
		var opts buildOptions
		if err := json.Unmarshal([]byte(raw), &opts); err != nil {
			a.emit(map[string]any{"type": "error", "message": err.Error()})
			return
		}
		a.startBuild(opts)
	})
	_ = w.Bind("h2eOpenFolder", func() {
		if a.lastDest == "" {
			return
		}
		dir := a.lastDest
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			dir = filepath.Dir(dir)
		}
		_ = exec.Command("explorer.exe", dir).Start()
	})
	_ = w.Bind("h2eRun", func() {
		if a.lastRun == "" {
			return
		}
		cmd := exec.Command(a.lastRun)
		cmd.Dir = filepath.Dir(a.lastRun)
		if err := cmd.Start(); err != nil {
			a.emit(map[string]any{"type": "notice", "message": i18n.T("runFail", err.Error())})
			return
		}
		logLine(i18n.T("ranLog", a.lastRun))
	})
}

func (a *guiApp) startBuild(opts buildOptions) {
	a.mu.Lock()
	if a.building {
		a.mu.Unlock()
		return
	}
	a.building = true
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			a.building = false
			a.mu.Unlock()
		}()
		dest, run, err := runBuild(opts)
		if err != nil {
			logLine(i18n.T("errorPrefix", err.Error()))
			a.emit(map[string]any{"type": "error", "message": err.Error()})
			return
		}
		logLine(i18n.T("doneLog", dest))
		a.mu.Lock()
		a.lastDest, a.lastRun = dest, run
		a.mu.Unlock()
		a.emit(map[string]any{"type": "done", "dest": dest})
		// Show the result in Explorer, like the previous GUI did.
		dir := dest
		if fi, serr := os.Stat(dir); serr != nil || !fi.IsDir() {
			dir = filepath.Dir(dir)
		}
		_ = exec.Command("explorer.exe", dir).Start()
	}()
}
