//go:build windows && !cli

package main

// One WebView2 view inside the Studio window. go-webview2 covers creation and
// messages; the few events it does not offer (navigation starting, new window,
// full screen, process failed) are added here with plain COM calls.

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2/pkg/edge"
)

type view struct {
	name    string
	hwnd    uintptr
	c       *edge.Chromium
	core    uintptr // ICoreWebView2
	visible bool
	failed  bool   // the last page could not be reached
	target  string // what to load again after a failure
	pages   int    // pages of our own that are about to load
}

// comCall calls method number i of a COM object.
func comCall(obj uintptr, i int, a ...uintptr) uintptr {
	vt := *(**[128]uintptr)(ptrTo(obj))
	r, _, _ := syscall.SyscallN(vt[i], append([]uintptr{obj}, a...)...)
	return r
}

// ptrTo turns an address received from Windows into a pointer.
func ptrTo(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

func comString(obj uintptr, i int) string {
	var p *uint16
	comCall(obj, i, ptr(&p))
	if p == nil {
		return ""
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

func comBool(obj uintptr, i int) bool {
	var v int32
	comCall(obj, i, ptr(&v))
	return v != 0
}

// comHandler is a COM event handler: one vtable shared by all, the Go
// function found by address.
type comHandler struct{ vt *[4]uintptr }

var handlers = map[uintptr]func(args uintptr){}
var keep []*comHandler // Windows holds these addresses; Go must not free them
var handlerVT = &[4]uintptr{
	syscall.NewCallback(func(_, _, out uintptr) uintptr {
		if out != 0 {
			*(*uintptr)(ptrTo(out)) = 0
		}
		return 0x80004002 // E_NOINTERFACE
	}),
	syscall.NewCallback(func(uintptr) uintptr { return 1 }),
	syscall.NewCallback(func(uintptr) uintptr { return 1 }),
	syscall.NewCallback(func(this, _, args uintptr) uintptr {
		if f := handlers[this]; f != nil {
			f(args)
		}
		return 0
	}),
}

func (v *view) on(add int, f func(args uintptr)) {
	h := &comHandler{handlerVT}
	keep = append(keep, h)
	handlers[ptr(h)] = f
	var token int64
	comCall(v.core, add, ptr(h), ptr(&token))
}

// method numbers of ICoreWebView2
const (
	cwGoBack              = 40
	cwAddNavStarting      = 7
	cwAddNavCompleted     = 15
	cwAddProcessFailed    = 25
	cwCanGoBack           = 38
	cwAddNewWindow        = 44
	cwAddMessage          = 34
	cwAddFullScreen       = 52
	cwFullScreen          = 54
	controllerCoreWebView = 25
)

func dataDir(kind string) string {
	d := filepath.Join(os.Getenv("LOCALAPPDATA"), "GogashareStudio", "WebView2", kind)
	os.MkdirAll(d, 0o755)
	return d
}

// newView creates a view. profile "site" keeps the Gogashare sign-in;
// "local" is a separate browser profile for Studio's own pages.
func (a *app) newView(name, profile string) *view {
	v := &view{name: name}
	h, _, _ := procCreateWindowExW.Call(0, ptr(utf16(childClass)), 0, wsChild|wsClipChildren, 0, 0, 10, 10, a.hwnd, 0, a.inst, 0)
	v.hwnd = h
	v.c = edge.NewChromium()
	v.c.DataPath = dataDir(profile)
	if !v.c.Embed(h) || v.c.GetController() == nil {
		return nil
	}
	comCall(ptr(v.c.GetController()), controllerCoreWebView, ptr(&v.core))
	if c2 := v.c.GetController().GetICoreWebView2Controller2(); c2 != nil {
		c2.PutDefaultBackgroundColor(edge.COREWEBVIEW2_COLOR{A: 255, R: 0x0b, G: 0x12, B: 0x26}) // no white flash
	}
	if s, _ := v.c.GetSettings(); s != nil {
		s.PutAreDevToolsEnabled(false)
		s.PutAreHostObjectsAllowed(false)
		s.PutIsStatusBarEnabled(false)
		if profile == "site" {
			s.PutIsWebMessageEnabled(false) // site pages and games have no way to talk to the program
			if s2 := queryInterface(ptr(s), &iidSettings2); s2 != 0 {
				comCall(s2, 22, ptr(utf16(comString(s2, 21)+" GogashareStudio/"+version)))
				comCall(s2, 2)
			}
		} else {
			s.PutAreDefaultContextMenusEnabled(false)
			s.PutIsZoomControlEnabled(false)
			s.PutAreBrowserAcceleratorKeysEnabled(false)
		}
	}
	v.on(cwAddProcessFailed, func(args uintptr) {
		var kind int32
		comCall(args, 3, ptr(&kind))
		if kind == 1 { // the page's process ended: show the page again
			a.later(func() { a.reload(v) })
		}
	})
	return v
}

// lockLocal keeps a page of Studio itself from ever becoming another page.
func (v *view) lockLocal() {
	v.on(cwAddNavStarting, func(args uintptr) {
		if v.pages > 0 {
			v.pages--
			return
		}
		comCall(args, 8, 1) // Cancel
	})
	v.on(cwAddNewWindow, func(args uintptr) { comCall(args, 6, 1) })
}

func (v *view) setHTML(html string) {
	v.pages++
	v.c.NavigateToString(html)
}

func (v *view) show(on bool) {
	if v == nil || v.visible == on {
		return
	}
	v.visible = on
	cmd := uintptr(swHide)
	if on {
		cmd = swShow
	}
	procShowWindow.Call(v.hwnd, cmd)
	if on {
		v.c.Show()
		v.c.Resize()
		v.c.Focus()
	} else {
		v.c.Hide()
	}
}

// guardSite applies the rules of nav.go to a gogashare.com view.
func (a *app) guardSite(v *view) {
	v.on(cwAddNavStarting, func(args uintptr) {
		u := comString(args, 3)
		act := classifyURL(u)
		if act == navAllow {
			return
		}
		comCall(args, 8, 1) // Cancel
		a.later(func() { a.leave(v, act, u) })
	})
	v.on(cwAddNewWindow, func(args uintptr) {
		u, byUser := comString(args, 3), comBool(args, 8)
		comCall(args, 6, 1) // Handled: never a second browser window
		a.later(func() {
			switch act := classifyURL(u); {
			case act == navAllow:
				v.c.Navigate(u)
			case byUser:
				a.leave(v, act, u)
			}
		})
	})
	v.on(cwAddNavCompleted, func(args uintptr) {
		var status int32
		ok := comBool(args, 3)
		comCall(args, 4, ptr(&status))
		if ok || status == 0 || status == 14 { // a normal page, an HTTP error page, or cancelled by us
			if ok && v.failed {
				v.failed = false
				a.later(a.refresh)
			}
			return
		}
		v.failed = true
		a.later(a.refresh)
	})
	v.on(cwAddFullScreen, func(uintptr) {
		full := comBool(v.core, cwFullScreen)
		a.later(func() { a.setFullScreen(full, v) })
	})
}

func (a *app) leave(v *view, act navAction, u string) {
	switch act {
	case navExternal:
		openExternal(u)
	case navSignIn:
		a.panel = "signin"
		a.switchTab("settings")
	case navHome:
		v.c.Navigate(currentAddress(u, comString(v.core, 4)))
	}
}

func (a *app) reload(v *view) {
	switch v {
	case a.home, a.inbox:
		v.c.Navigate(v.target)
	case a.rail:
		v.setHTML(railPage(a.set.Lang))
	case a.local:
		v.setHTML(panelPage(a))
	case a.h2e:
		a.loadHtml2Exe()
		if a.lastPath != "" && !a.building {
			a.emit(map[string]any{"type": "drop", "path": a.lastPath}) // keep the chosen game
		}
	}
}
