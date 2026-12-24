//go:build windows && !cli

package main

// Gogashare Studio: a window with a rail on the left and one page at a time.
//
//	home      gogashare.com
//	html2exe  the Html2Exe page, supplied by the bundled html2exe-cli.exe
//	inbox     My page on gogashare.com (feedback received)
//	settings  Studio's own settings, sign-in help and the offline notice
//
// The native bridge (bridge_windows.go) exists only in the pages that ship
// inside this program. See docs/SECURITY.md.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2/webviewloader"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procCreateWindowExW = user32.NewProc("CreateWindowExW")
	procDefWindowProcW  = user32.NewProc("DefWindowProcW")
	procShowWindow      = user32.NewProc("ShowWindow")
	procMoveWindow      = user32.NewProc("MoveWindow")
	procSetWindowPos    = user32.NewProc("SetWindowPos")
	procGetClientRect   = user32.NewProc("GetClientRect")
	procPostMessageW    = user32.NewProc("PostMessageW")
	procMessageBoxW     = user32.NewProc("MessageBoxW")
	procCoTaskMemFree   = ole32.NewProc("CoTaskMemFree")
)

const (
	windowClass    = "GogashareStudioWindow"
	childClass     = "GogashareStudioView"
	wsOverlapped   = 0x00CF0000
	wsChild        = 0x40000000
	wsClipChildren = 0x02000000
	swHide         = 0
	swShow         = 5
	swMaximize     = 3
	wmLater        = 0x8001
	railWidth      = 92 // at 96 dpi
	minWidth       = 960
	minHeight      = 640
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }

// windowPlacement is the Win32 WINDOWPLACEMENT.
type windowPlacement struct {
	Length, Flags, ShowCmd uint32
	Min, Max               point
	Normal                 rect
}

type settings struct {
	Lang  string           `json:"lang"`
	Start string           `json:"start"` // home | html2exe
	Place *windowPlacement `json:"window,omitempty"`
}

type app struct {
	hwnd, inst                    uintptr
	rail, home, inbox, h2e, local *view
	tab, panel                    string // panel: settings | signin | offline
	set                           settings
	full                          bool
	before                        windowPlacement
	initial                       string // path given at start
	h2eReady                      bool
	h2eQueue                      []map[string]any
	building                      bool
	lastDest, lastRun, lastPath   string
	mu                            sync.Mutex
	queue                         []func()
}

var theApp *app

func utf16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	if err != nil {
		return new(uint16)
	}
	return p
}

// later runs f on the window's thread after the current event has finished.
// Safe from any goroutine; WebView2 may only be used on that thread.
func (a *app) later(f func()) {
	a.mu.Lock()
	a.queue = append(a.queue, f)
	a.mu.Unlock()
	procPostMessageW.Call(a.hwnd, wmLater, 0, 0)
}

func (a *app) runQueue() {
	for {
		a.mu.Lock()
		if len(a.queue) == 0 {
			a.mu.Unlock()
			return
		}
		f := a.queue[0]
		a.queue = a.queue[1:]
		a.mu.Unlock()
		f()
	}
}

func settingsPath() string {
	return filepath.Join(os.Getenv("APPDATA"), "GogashareStudio", "settings.json")
}

func loadSettings() settings {
	var s settings
	if b, err := os.ReadFile(settingsPath()); err == nil {
		json.Unmarshal(b, &s)
	}
	if s.Lang = cleanLang(s.Lang); s.Lang == "" {
		s.Lang = systemLang()
	}
	if s.Start != "html2exe" {
		s.Start = "home"
	}
	return s
}

func (a *app) saveSettings() {
	b, _ := json.MarshalIndent(a.set, "", " ")
	os.MkdirAll(filepath.Dir(settingsPath()), 0o755)
	os.WriteFile(settingsPath(), b, 0o644)
}

func (a *app) dpi() int32 {
	if d, _, _ := user32.NewProc("GetDpiForWindow").Call(a.hwnd); d != 0 {
		return int32(d)
	}
	return 96
}

func (a *app) scale(n int32) int32 { return n * a.dpi() / 96 }

func (a *app) layout() {
	var r rect
	procGetClientRect.Call(a.hwnd, ptr(&r))
	rw := a.scale(railWidth)
	if a.full {
		rw = 0
	}
	if a.rail != nil {
		procMoveWindow.Call(a.rail.hwnd, 0, 0, uintptr(rw), uintptr(r.B), 1)
		a.rail.c.Resize()
	}
	for _, v := range []*view{a.home, a.inbox, a.h2e, a.local} {
		if v != nil {
			procMoveWindow.Call(v.hwnd, uintptr(rw), 0, uintptr(max(r.R-rw, 0)), uintptr(r.B), 1)
			v.c.Resize()
		}
	}
}

func (a *app) setFullScreen(on bool, v *view) {
	if on == a.full || (on && !v.visible) {
		return
	}
	getStyle, setStyle := user32.NewProc("GetWindowLongPtrW"), user32.NewProc("SetWindowLongPtrW")
	gwlStyle := ^uintptr(15) // -16
	style, _, _ := getStyle.Call(a.hwnd, gwlStyle)
	if on {
		a.before.Length = uint32(unsafe.Sizeof(a.before))
		user32.NewProc("GetWindowPlacement").Call(a.hwnd, ptr(&a.before))
		mon, _, _ := user32.NewProc("MonitorFromWindow").Call(a.hwnd, 2)
		mi := struct {
			Size          uint32
			Monitor, Work rect
			Flags         uint32
		}{Size: 40}
		user32.NewProc("GetMonitorInfoW").Call(mon, ptr(&mi))
		a.full = true
		setStyle.Call(a.hwnd, gwlStyle, style&^wsOverlapped)
		m := mi.Monitor
		procSetWindowPos.Call(a.hwnd, 0, uintptr(m.L), uintptr(m.T), uintptr(m.R-m.L), uintptr(m.B-m.T), 0x0024)
	} else {
		a.full = false
		setStyle.Call(a.hwnd, gwlStyle, style|wsOverlapped)
		user32.NewProc("SetWindowPlacement").Call(a.hwnd, ptr(&a.before))
		procSetWindowPos.Call(a.hwnd, 0, 0, 0, 0, 0, 0x0027)
	}
	a.layout()
}

// refresh shows the view that belongs to the current tab.
func (a *app) refresh() {
	var cur *view
	switch a.tab {
	case "home":
		cur = a.home
	case "inbox":
		cur = a.inbox
	case "html2exe":
		cur = a.h2e
	case "settings":
		cur = a.local
	}
	if cur == nil || cur.failed {
		if cur != nil {
			a.panel = "offline"
		}
		cur = a.local
	}
	if cur == a.local {
		a.local.c.Eval("window.showPanel&&showPanel(" + js(a.panel) + ")")
	}
	for _, v := range []*view{a.home, a.inbox, a.h2e, a.local} {
		if v != nil && v != cur {
			v.show(false)
		}
	}
	cur.show(true)
	a.rail.c.Eval("window.setActive&&setActive(" + js(a.tab) + ")")
}

func (a *app) switchTab(tab string) {
	again := tab == a.tab
	a.tab = tab
	switch tab {
	case "home":
		if again && !a.home.failed {
			a.home.c.Navigate(a.home.target) // home again: back to the first page
		}
	case "inbox":
		if a.inbox == nil {
			if a.inbox = a.siteView("inbox", inboxURL); a.inbox != nil {
				a.layout()
			}
		} else if again && !a.inbox.failed {
			a.inbox.c.Navigate(a.inbox.target)
		}
	case "html2exe":
		a.openHtml2Exe()
	case "settings":
		if a.panel != "signin" || again {
			a.panel = "settings"
		}
	}
	a.refresh()
}

func (a *app) siteView(name, url string) *view {
	v := a.newView(name, "site")
	if v == nil {
		return nil
	}
	v.target = url
	a.guardSite(v)
	v.c.Navigate(url)
	return v
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

func openExternal(u string) {
	if classifyURL(u) != navExternal && classifyURL(u) != navAllow {
		return
	}
	shell32.NewProc("ShellExecuteW").Call(0, ptr(utf16("open")), ptr(utf16(u)), 0, 0, swShow)
}

func openFolder(dir string) {
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
		shell32.NewProc("ShellExecuteW").Call(0, ptr(utf16("explore")), ptr(utf16(dir)), 0, 0, swShow)
	}
}

// rtlFlags makes a message box read right to left for Arabic, Hebrew, Persian and Urdu.
func rtlFlags(text string) uintptr {
	for _, r := range text {
		if r >= 0x0590 && r <= 0x08FF {
			return 0x180000 // MB_RIGHT | MB_RTLREADING
		}
	}
	return 0
}

func messageBox(owner uintptr, text string, flags uintptr) uintptr {
	r, _, _ := procMessageBoxW.Call(owner, ptr(utf16(text)), ptr(utf16("Gogashare Studio")), flags|rtlFlags(text))
	return r
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	a := theApp
	if a != nil && hwnd == a.hwnd {
		switch msg {
		case wmLater:
			a.runQueue()
			return 0
		case 0x0005: // WM_SIZE
			if wp != 1 {
				a.layout()
			}
			return 0
		case 0x0003: // WM_MOVE
			for _, v := range []*view{a.rail, a.home, a.inbox, a.h2e, a.local} {
				if v != nil {
					v.c.NotifyParentWindowPositionChanged()
				}
			}
		case 0x0007: // WM_SETFOCUS
			for _, v := range []*view{a.home, a.inbox, a.h2e, a.local} {
				if v != nil && v.visible {
					v.c.Focus()
				}
			}
			return 0
		case 0x0024: // WM_GETMINMAXINFO
			if !a.full {
				m := (*[5]point)(ptrTo(lp))
				m[3] = point{a.scale(minWidth), a.scale(minHeight)}
			}
			return 0
		case 0x02E0: // WM_DPICHANGED
			r := (*rect)(ptrTo(lp))
			procSetWindowPos.Call(hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0014)
			return 0
		case 0x0010: // WM_CLOSE
			if a.building && messageBox(hwnd, tr(a.set.Lang, "closing"), 0x0124) != 6 { // yes/no, "no" preselected
				return 0
			}
			p := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
			user32.NewProc("GetWindowPlacement").Call(hwnd, ptr(&p))
			if a.full {
				p = a.before
			}
			a.set.Place = &p
			a.saveSettings()
			user32.NewProc("DestroyWindow").Call(hwnd)
			return 0
		case 0x0002: // WM_DESTROY
			user32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

type wndClass struct {
	Size, Style           uint32
	WndProc               uintptr
	ClsExtra, WndExtra    int32
	Inst, Icon, Cur, Back uintptr
	Menu, Name            *uint16
	IconSm                uintptr
}

func (a *app) createWindow() {
	a.inst, _, _ = kernel32.NewProc("GetModuleHandleW").Call(0)
	load := user32.NewProc("LoadImageW")
	big, _, _ := load.Call(a.inst, 2, 1, 0, 0, 0x8040) // 2: icon, 1: manifest
	small, _, _ := load.Call(a.inst, 2, 1, 16, 16, 0x8000)
	cur, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	back, _, _ := gdi32.NewProc("CreateSolidBrush").Call(0x26120b)
	cb := syscall.NewCallback(wndProc)
	for _, name := range []string{windowClass, childClass} {
		wc := wndClass{WndProc: cb, Inst: a.inst, Icon: big, IconSm: small, Cur: cur, Back: back, Name: utf16(name)}
		wc.Size = uint32(unsafe.Sizeof(wc))
		user32.NewProc("RegisterClassExW").Call(ptr(&wc))
	}
	const useDefault = 0x80000000
	a.hwnd, _, _ = procCreateWindowExW.Call(0, ptr(utf16(windowClass)), ptr(utf16("Gogashare Studio")),
		wsOverlapped|wsClipChildren, useDefault, useDefault, 1280, 820, 0, 0, a.inst, 0)
	dark := int32(1)
	dwmapi.NewProc("DwmSetWindowAttribute").Call(a.hwnd, 20, ptr(&dark), 4)
	show := uintptr(swShow)
	if p := a.set.Place; p != nil {
		if on, _, _ := user32.NewProc("MonitorFromRect").Call(ptr(&p.Normal), 0); on != 0 { // that screen may be gone
			p.Length, p.Flags = uint32(unsafe.Sizeof(*p)), 0
			if p.ShowCmd == swMaximize {
				show = swMaximize
			}
			p.ShowCmd = swHide
			user32.NewProc("SetWindowPlacement").Call(a.hwnd, ptr(p))
		}
	} else {
		w, h := a.scale(1280), a.scale(820)
		var wa rect
		user32.NewProc("SystemParametersInfoW").Call(0x30, 0, ptr(&wa), 0)
		w, h = min(w, wa.R-wa.L), min(h, wa.B-wa.T)
		procSetWindowPos.Call(a.hwnd, 0, uintptr(wa.L+(wa.R-wa.L-w)/2), uintptr(wa.T+(wa.B-wa.T-h)/2), uintptr(w), uintptr(h), 0x0014)
	}
	procShowWindow.Call(a.hwnd, show)
	user32.NewProc("UpdateWindow").Call(a.hwnd)
}

func main() {
	ole32.NewProc("OleInitialize").Call(0)
	a := &app{set: loadSettings(), panel: "settings"}
	if len(os.Args) > 1 {
		if p, err := filepath.Abs(os.Args[1]); err == nil {
			if _, err := os.Stat(p); err == nil {
				a.initial = p
			}
		}
	}
	if v, _ := webviewloader.GetInstalledVersion(); v == "" {
		if messageBox(0, tr(a.set.Lang, "noWV"), 0x41) == 1 {
			openExternal("https://developer.microsoft.com/microsoft-edge/webview2/")
		}
		return
	}
	theApp = a
	a.createWindow()
	a.rail = a.newView("rail", "local")
	a.local = a.newView("local", "local")
	if a.rail == nil || a.local == nil {
		messageBox(a.hwnd, tr(a.set.Lang, "noWV"), 0x10)
		return
	}
	a.bridge(a.rail)
	a.bridge(a.local)
	a.rail.setHTML(railPage(a.set.Lang))
	a.local.setHTML(panelPage(a))
	a.rail.show(true)
	go func() {
		v := componentVersion()
		a.later(func() {
			partVer = v
			a.local.c.Eval("window.setPart&&setPart(" + js(v) + ")")
		})
	}()
	a.home = a.siteView("home", homeURL)
	a.layout()
	if a.initial != "" || a.set.Start == "html2exe" {
		a.switchTab("html2exe")
	} else {
		a.switchTab("home")
	}
	var m struct {
		Hwnd   uintptr
		Msg    uint32
		WP, LP uintptr
		Time   uint32
		Pt     point
		_      uint32
	}
	get, tl, dp := user32.NewProc("GetMessageW"), user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	for {
		if r, _, _ := get.Call(ptr(&m), 0, 0, 0); int32(r) <= 0 {
			return
		}
		tl.Call(ptr(&m))
		dp.Call(ptr(&m))
	}
}
