//go:build windows && !cli

package main

// The native bridge. Each page inside the program may call only the names in
// its own list below. Pages of gogashare.com and games never get it: their
// views have web messages switched off and no script is added to them.

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed web/rail.html
var railHTML string

//go:embed web/panel.html
var panelHTML string

//go:embed assets/gogashare-studio-logo-128.png
var logoPNG []byte

var allowed = map[string][]string{
	"rail":  {"switch", "back"},
	"local": {"switch", "retry", "setLang", "setStart", "openOutput", "signinBrowser", "signinCode", "signin", "openSite"},
	"h2e":   {"h2eReady", "h2eAnalyze", "h2ePickFolder", "h2ePickFile", "h2ePickIcon", "h2eSetLanguage", "h2eFixTranslation", "h2eBuild", "h2eOpenFolder", "h2eRun"},
}

const bridgeJS = `(()=>{if(window!==top)return;let n=0;const w={};
window.__done=(i,ok,v)=>{const p=w[i];delete w[i];if(p)p[ok?0:1](v)};
for(const f of NAMES)window[f]=(...a)=>new Promise((y,x)=>{w[++n]=[y,x];chrome.webview.postMessage(JSON.stringify({id:n,name:f,arg:a.length?String(a[0]):""}))});})()`

func (a *app) bridge(v *view) {
	names := allowed[v.name]
	v.c.Init(strings.Replace(bridgeJS, "NAMES", js(names), 1))
	v.lockLocal()
	v.c.MessageCallback = func(raw string) {
		var m struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
			Arg  string `json:"arg"`
		}
		if json.Unmarshal([]byte(raw), &m) != nil {
			return
		}
		for _, n := range names {
			if n == m.Name {
				// after this event: dialogs must not run inside a WebView2 callback
				a.later(func() {
					a.handle(m.Name, m.Arg, func(val any) {
						a.later(func() { v.c.Eval("window.__done&&__done(" + js(m.ID) + ",true," + js(val) + ")") })
					})
				})
				return
			}
		}
		a.later(func() { v.c.Eval("window.__done&&__done(" + js(m.ID) + ",false,'not allowed')") })
	}
}

// outputDir is where finished games are: beside the program, or in the user's
// data folder when the program's own folder cannot be written to.
func outputDir() string {
	if d := gamesDir(); d != "" {
		os.MkdirAll(d, 0o755)
		return d
	}
	exe, _ := os.Executable()
	here := filepath.Dir(exe)
	for _, d := range []string{filepath.Join(here, "dist-exe"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Html2Exe", "dist-exe")} {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			return d
		}
	}
	return here // nothing made yet
}

func (a *app) handle(name, arg string, reply func(any)) {
	switch name {
	case "switch":
		for _, t := range []string{"home", "html2exe", "inbox", "settings"} {
			if t == arg {
				a.switchTab(t)
			}
		}
	case "back":
		for _, v := range []*view{a.home, a.inbox} {
			if v != nil && v.visible && comBool(v.core, cwCanGoBack) {
				comCall(v.core, cwGoBack)
			}
		}
	case "retry":
		for _, v := range []*view{a.home, a.inbox} {
			if v != nil && v.failed {
				v.c.Navigate(v.target)
			}
		}
	case "setLang":
		a.setLang(arg, true)
	case "setStart":
		if arg == "home" || arg == "html2exe" {
			a.set.Start = arg
			a.saveSettings()
		}
	case "openOutput":
		openFolder(outputDir())
	case "signin":
		a.panel = "signin"
		a.refresh()
	case "signinBrowser":
		openExternal(settingsURL)
	case "signinCode":
		a.panel = "settings"
		a.home.c.Navigate(linkURL)
		a.tab = "home"
		a.refresh()
	case "openSite":
		openExternal(homeURL)

	case "h2eReady":
		a.h2eReady = true
		for _, ev := range a.h2eQueue {
			a.emit(ev)
		}
		a.h2eQueue = nil
	case "h2eAnalyze":
		lang := a.set.Lang
		a.lastPath = arg
		go func() {
			out, _, err := runComponent(nil, "-lang", lang, "analyze", "-ui", "--", arg)
			if err != nil {
				reply(map[string]string{"problem": err.Error()})
				return
			}
			reply(json.RawMessage(out))
		}()
		return
	case "h2ePickFolder":
		reply(pickFolder(a.hwnd))
		return
	case "h2ePickFile":
		reply(pickFile(a.hwnd, "HTML / ZIP|*.html;*.htm;*.zip"))
		return
	case "h2ePickIcon":
		if p := pickFile(a.hwnd, "ICO / PNG / JPG|*.ico;*.png;*.jpg;*.jpeg"); p != "" {
			reply(map[string]string{"path": p, "img": imageURI(p)})
			return
		}
	case "h2eSetLanguage":
		go func() { // the component saves the choice and returns the page's new texts
			out, _, err := runComponent(nil, "ui-language", arg)
			if err != nil {
				a.later(func() { a.emit(map[string]any{"type": "notice", "message": err.Error()}) })
				reply(nil)
				return
			}
			reply(json.RawMessage(out))
			a.later(func() { a.setLang(arg, false) })
		}()
		return
	case "h2eFixTranslation":
		openExternal(translateURL + a.set.Lang)
	case "h2eBuild":
		a.build(arg)
	case "h2eOpenFolder":
		if a.lastDest != "" {
			dir := a.lastDest
			if strings.HasSuffix(strings.ToLower(dir), ".exe") {
				dir = filepath.Dir(dir)
			}
			openFolder(dir)
		}
	case "h2eRun":
		if a.lastRun != "" {
			cmd := exec.Command(a.lastRun)
			if storeFamily != "" { // started by Explorer, the game keeps its saves in the usual place
				cmd = exec.Command("explorer.exe", a.lastRun)
			}
			cmd.Dir = filepath.Dir(a.lastRun)
			if err := cmd.Start(); err != nil {
				a.emit(map[string]any{"type": "notice", "message": err.Error()})
			} else {
				go cmd.Wait()
			}
		}
	}
	reply(nil)
}

// setLang changes the language of the whole window. Html2Exe speaks more
// languages than Studio's own few words; those then stay English.
// The pages change their texts in place: loading them again would lose what was
// typed and leaves another browser process behind each time.
func (a *app) setLang(l string, tellH2E bool) {
	if l = cleanLang(l); l == "" || l == a.set.Lang {
		return
	}
	a.set.Lang = l
	a.saveSettings()
	text := js(texts(l, map[string]any{"chosen": l}))
	a.rail.c.Eval("window.setText&&setText(" + text + ")")
	a.local.c.Eval("window.setText&&setText(" + text + ")")
	if !tellH2E || componentPath() == "" {
		return
	}
	go func() { // the component saves the choice and returns the page's new texts
		out, _, err := runComponent(nil, "ui-language", l)
		a.later(func() {
			if a.h2e == nil || a.set.Lang != l { // not open, or changed again meanwhile
				return
			}
			if err != nil {
				a.emit(map[string]any{"type": "notice", "message": err.Error()})
				return
			}
			a.emit(map[string]any{"type": "language", "state": json.RawMessage(out)})
		})
	}()
}

// openHtml2Exe creates the Html2Exe page the first time it is needed.
func (a *app) openHtml2Exe() {
	if a.h2e != nil {
		return
	}
	if componentPath() == "" {
		a.panel = "nopart"
		return
	}
	v := a.newView("h2e", "local")
	if v == nil {
		return
	}
	a.h2e = v
	a.bridge(v)
	a.layout()
	a.acceptDrops(v)
	a.loadHtml2Exe()
	if a.initial != "" {
		a.emit(map[string]any{"type": "drop", "path": a.initial})
		a.initial = ""
	}
}

func (a *app) loadHtml2Exe() {
	a.h2eReady = false
	lang := a.set.Lang
	go func() {
		page, _, err := runComponent(nil, "-lang", lang, "ui-page")
		a.later(func() {
			if err != nil {
				a.h2e.setHTML("<body style='background:#0b1226;color:#fecdd3;font:16px sans-serif;padding:40px'>" + htmlText(err.Error()))
				return
			}
			a.h2e.setHTML(string(page))
		})
	}()
}

func htmlText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func (a *app) emit(ev map[string]any) {
	if !a.h2eReady {
		a.h2eQueue = append(a.h2eQueue, ev)
		return
	}
	a.h2e.c.Eval("window.h2eEvent&&h2eEvent(" + js(ev) + ")")
}

func (a *app) build(opts string) {
	if a.building {
		return
	}
	a.building = true
	go func() {
		out, _, err := runComponent(func(line string) {
			a.later(func() { a.emit(map[string]any{"type": "log", "text": line}) })
		}, "-lang", a.set.Lang, "build", "-ui="+opts)
		var r struct {
			Dest string `json:"dest"`
			Exe  string `json:"exe"`
		}
		if err == nil {
			err = json.Unmarshal(out, &r)
		}
		a.later(func() {
			a.building = false
			if err != nil {
				a.emit(map[string]any{"type": "error", "message": err.Error()})
				return
			}
			a.lastDest, a.lastRun = r.Dest, r.Exe
			a.emit(map[string]any{"type": "done", "dest": r.Dest})
			user32.NewProc("FlashWindow").Call(a.hwnd, 1)
		})
	}()
}

func railPage(lang string) string {
	return page(railHTML, lang, map[string]any{"tab": theApp.tab})
}

func panelPage(a *app) string {
	return page(panelHTML, a.set.Lang, map[string]any{"start": a.set.Start, "panel": a.panel, "langs": langs, "chosen": a.set.Lang,
		"studio": version, "html2exe": partVer, "webview": loaderVersion()})
}

// page fills the two placeholders of a bundled page.
func page(html, lang string, state map[string]any) string {
	html = strings.Replace(html, "/*STATE*/null", js(texts(lang, state)), 1)
	return strings.ReplaceAll(html, "%LOGO%", dataURI("image/png", logoPNG))
}

// texts is what a bundled page needs to speak lang, plus extra values.
func texts(lang string, extra map[string]any) map[string]any {
	if tables[lang] == nil {
		lang = "en"
	}
	m := map[string]any{"t": tables[lang], "lang": lang}
	for k, v := range extra {
		m[k] = v
	}
	return m
}
