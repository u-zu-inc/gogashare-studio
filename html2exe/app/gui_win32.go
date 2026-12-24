//go:build !cli

package main

// Native Win32 helpers for the WebView2 GUI: file/folder dialogs,
// Explorer drag & drop and message boxes.
// Implemented directly on user32/shell32/comdlg32 so the GUI needs
// no widget toolkit dependency (lxn/walk was removed).

import (
	"reflect"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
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

func messageBox(title, text string) {
	user32.NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16(title))), 0x40|rtlFlags(text)) // MB_ICONINFORMATION
}

// openURL opens a web address in the default browser.
func openURL(u string) {
	syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,
		uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16(u))), 0, 0, 1) // SW_SHOWNORMAL
}

// setFormIcon applies the embedded exe icon (resource ID 2; 1 is the manifest) to the
// running window and taskbar button.
func setFormIcon(hwnd uintptr) {
	hMod, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	hIcon, _, _ := user32.NewProc("LoadImageW").Call(hMod, 2, 1, 0, 0, 0x8040) // IMAGE_ICON, LR_SHARED | LR_DEFAULTSIZE
	if hIcon == 0 {
		return
	}
	send := user32.NewProc("SendMessageW")
	send.Call(hwnd, 0x0080, 0, hIcon) // WM_SETICON, ICON_SMALL
	send.Call(hwnd, 0x0080, 1, hIcon) // WM_SETICON, ICON_BIG
	setClass := user32.NewProc("SetClassLongPtrW")
	gclpHIcon, gclpHIconSm := int64(-14), int64(-34)
	setClass.Call(hwnd, uintptr(gclpHIcon), hIcon)
	setClass.Call(hwnd, uintptr(gclpHIconSm), hIcon)
}

// ---------- dialogs ----------

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        unsafe.Pointer
	dwReserved        uint32
	flagsEx           uint32
}

// pickFile shows the native open-file dialog. filter uses the
// "Label|*.ext|Label|*.*" form (same strings as before).
func pickFile(owner uintptr, title, filter string) string {
	buf := make([]uint16, 4096)
	filterW, _ := syscall.UTF16FromString(strings.ReplaceAll(filter, "|", "\x00") + "\x00")
	ofn := openFileName{
		lStructSize:  uint32(unsafe.Sizeof(openFileName{})),
		hwndOwner:    owner,
		lpstrFilter:  &filterW[0],
		nFilterIndex: 1,
		lpstrFile:    &buf[0],
		nMaxFile:     uint32(len(buf)),
		lpstrTitle:   utf16(title),
		// OFN_EXPLORER | OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_NOCHANGEDIR
		flags: 0x00080000 | 0x00001000 | 0x00000800 | 0x00000008,
	}
	r, _, _ := comdlg32.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

// pickFolder shows the native folder picker (SHBrowseForFolder).
func pickFolder(owner uintptr, title string) string {
	ole32.NewProc("CoInitializeEx").Call(0, 0x2) // COINIT_APARTMENTTHREADED
	display := make([]uint16, 260)
	bi := browseInfo{
		hwndOwner:      owner,
		pszDisplayName: &display[0],
		lpszTitle:      utf16(title),
		// BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE | BIF_EDITBOX
		ulFlags: 0x00000001 | 0x00000040 | 0x00000010,
	}
	pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer ole32.NewProc("CoTaskMemFree").Call(pidl)
	buf := make([]uint16, 4096)
	r, _, _ := shell32.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// ---------- Explorer drag & drop ----------
//
// A page never sees the path of a dropped file, and the WebView2 window that
// receives the drop belongs to another process, so window messages
// (WM_DROPFILES) do not reach this program. Instead the page hands the dropped
// file objects back to WebView2 (postMessageWithAdditionalObjects) and
// WebView2 gives their paths to this program only.

const dropJS = `addEventListener("drop",e=>{const f=e.dataTransfer&&e.dataTransfer.files;
if(window===top&&f&&f.length)chrome.webview.postMessageWithAdditionalObjects("drop",[f[0]])},true)`

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var (
	iidMessageArgs2 = guid{0x06fc7ab7, 0xc90c, 0x4297, [8]byte{0x93, 0x89, 0x33, 0xca, 0x01, 0xcf, 0x6d, 0x5e}}
	iidWebViewFile  = guid{0xf2c19559, 0x6bc1, 0x4583, [8]byte{0xa7, 0x57, 0x90, 0x02, 0x1b, 0xe9, 0xaf, 0xec}}
)

// addr gives Windows the address of a Go value. The value must neither move nor be
// freed during the call. Storing the pointer puts the value on the heap, where
// Go never moves it, and keeps it alive while the next 255 are handed out.
func addr[T any](p *T) uintptr {
	handedOut[handedNext.Add(1)%256].Store(&heldPointer{unsafe.Pointer(p)})
	return uintptr(unsafe.Pointer(p))
}

type heldPointer struct{ p unsafe.Pointer }

var (
	handedOut  [256]atomic.Pointer[heldPointer]
	handedNext atomic.Uint32
)

// comCall calls method number i of a COM object.
func comCall(obj uintptr, i int, a ...uintptr) uintptr {
	vt := *(**[128]uintptr)(*(*unsafe.Pointer)(unsafe.Pointer(&obj)))
	r, _, _ := syscall.SyscallN(vt[i], append([]uintptr{obj}, a...)...)
	return r
}

// dropSink is a WebMessageReceived event handler. It lives as long as the
// program, because Windows keeps its address.
var dropSink struct{ vt *[4]uintptr }

// acceptDrops calls handler with the path of a file or folder dropped on the
// page. Call it before the page is loaded.
func acceptDrops(w webview2.WebView, handler func(path string)) {
	// go-webview2 keeps the browser object private; the version is pinned.
	f := reflect.ValueOf(w).Elem().FieldByName("browser")
	if !f.IsValid() {
		return
	}
	c, ok := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().Interface().(*edge.Chromium)
	if !ok || c.GetController() == nil {
		return
	}
	var core uintptr
	comCall(addr(c.GetController()), 25, addr(&core)) // get_CoreWebView2
	if core == 0 {
		return
	}
	nop := syscall.NewCallback(func(uintptr) uintptr { return 1 })
	dropSink.vt = &[4]uintptr{
		syscall.NewCallback(func(_, _, out uintptr) uintptr { return 0x80004002 }), // E_NOINTERFACE
		nop, nop,
		syscall.NewCallback(func(_, _, args uintptr) uintptr {
			if p := droppedPath(args); p != "" {
				handler(p)
			}
			return 0
		}),
	}
	w.Init(dropJS)
	var token int64
	comCall(core, 34, addr(&dropSink), addr(&token)) // add_WebMessageReceived
}

func droppedPath(args uintptr) (path string) {
	var args2, list, item, file uintptr
	if comCall(args, 0, addr(&iidMessageArgs2), addr(&args2)); args2 == 0 {
		return ""
	}
	defer comCall(args2, 2)
	if comCall(args2, 6, addr(&list)); list == 0 { // get_AdditionalObjects
		return ""
	}
	defer comCall(list, 2)
	var n uint32
	if comCall(list, 3, addr(&n)); n == 0 {
		return ""
	}
	if comCall(list, 4, 0, addr(&item)); item == 0 {
		return ""
	}
	defer comCall(item, 2)
	if comCall(item, 0, addr(&iidWebViewFile), addr(&file)); file == 0 {
		return ""
	}
	defer comCall(file, 2)
	var s *uint16
	if comCall(file, 3, addr(&s)); s == nil { // get_Path
		return ""
	}
	defer ole32.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(s)))
	return windows.UTF16PtrToString(s)
}
