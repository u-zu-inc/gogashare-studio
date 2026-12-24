//go:build windows && !cli

package main

// Windows dialogs and Explorer drops.

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2/webviewloader"
)

func loaderVersion() string { v, _ := webviewloader.GetInstalledVersion(); return v }

var partVer string

func dataURI(mime string, b []byte) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
}

func imageURI(p string) string {
	mime := map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".ico": "image/x-icon"}[strings.ToLower(filepath.Ext(p))]
	if fi, err := os.Stat(p); mime == "" || err != nil || fi.Size() > 1<<20 {
		return ""
	}
	b, _ := os.ReadFile(p)
	return dataURI(mime, b)
}

type openFileName struct {
	Size               uint32
	Owner, Inst        uintptr
	Filter, Custom     *uint16
	MaxCustom, Index   uint32
	File               *uint16
	MaxFile            uint32
	Title              *uint16
	MaxTitle           uint32
	Dir, Caption       *uint16
	Flags              uint32
	OffFile, OffExt    uint16
	DefExt             *uint16
	Data, Hook         uintptr
	Template           *uint16
	Reserved           uintptr
	Reserved2, FlagsEx uint32
}

func pickFile(owner uintptr, filter string) string {
	buf := make([]uint16, 4096)
	var f []uint16
	for _, part := range strings.Split(filter, "|") {
		u, _ := syscall.UTF16FromString(part)
		f = append(f, u...)
	}
	f = append(f, 0)
	o := openFileName{Owner: owner, Filter: &f[0], Index: 1, File: &buf[0], MaxFile: uint32(len(buf)), Flags: 0x00081808}
	o.Size = uint32(unsafe.Sizeof(o))
	if r, _, _ := comdlg32.NewProc("GetOpenFileNameW").Call(ptr(&o)); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

// pickFolder shows the normal Explorer-style folder dialog (IFileOpenDialog).
func pickFolder(owner uintptr) string {
	cls := guid{0xDC1C5A9C, 0xE88A, 0x4dde, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iid := guid{0xd57c7288, 0xd4ad, 0x4768, [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	var d uintptr
	ole32.NewProc("CoCreateInstance").Call(ptr(&cls), 0, 1, ptr(&iid), ptr(&d))
	if d == 0 {
		return ""
	}
	defer comCall(d, 2)
	var opt uint32
	comCall(d, 10, ptr(&opt))
	comCall(d, 9, uintptr(opt|0x20|0x40)) // FOS_PICKFOLDERS | FOS_FORCEFILESYSTEM
	if comCall(d, 3, owner) != 0 {
		return ""
	}
	var item uintptr
	comCall(d, 20, ptr(&item))
	if item == 0 {
		return ""
	}
	defer comCall(item, 2)
	var p *uint16
	comCall(item, 5, 0x80058000, ptr(&p)) // SIGDN_FILESYSPATH
	if p == nil {
		return ""
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return syscall.UTF16ToString((*[1 << 15]uint16)(unsafe.Pointer(p))[:])
}

// Files dropped from Explorer. A page cannot see a file's path, so the page
// hands the dropped file objects to WebView2, which gives the path to this
// program only (postMessageWithAdditionalObjects). Used by the Html2Exe page.
const dropJS = `addEventListener("drop",e=>{const f=e.dataTransfer&&e.dataTransfer.files;
if(window===top&&f&&f.length)chrome.webview.postMessageWithAdditionalObjects("drop",[f[0]])},true)`

var (
	iidSettings2    = guid{0xee9a0f68, 0xf46c, 0x4e32, [8]byte{0xac, 0x23, 0xef, 0x8c, 0xac, 0x22, 0x4d, 0x2a}}
	iidMessageArgs2 = guid{0x06fc7ab7, 0xc90c, 0x4297, [8]byte{0x93, 0x89, 0x33, 0xca, 0x01, 0xcf, 0x6d, 0x5e}}
	iidWebViewFile  = guid{0xf2c19559, 0x6bc1, 0x4583, [8]byte{0xa7, 0x57, 0x90, 0x02, 0x1b, 0xe9, 0xaf, 0xec}}
)

func queryInterface(obj uintptr, iid *guid) uintptr {
	var out uintptr
	comCall(obj, 0, ptr(iid), ptr(&out))
	return out
}

func (a *app) acceptDrops(v *view) {
	v.c.Init(dropJS)
	v.on(cwAddMessage, func(args uintptr) {
		args2 := queryInterface(args, &iidMessageArgs2)
		if args2 == 0 {
			return
		}
		defer comCall(args2, 2)
		var list, item uintptr
		comCall(args2, 6, ptr(&list))
		if list == 0 {
			return
		}
		defer comCall(list, 2)
		var n uint32
		if comCall(list, 3, ptr(&n)); n == 0 {
			return
		}
		comCall(list, 4, 0, ptr(&item))
		if item == 0 {
			return
		}
		defer comCall(item, 2)
		if f := queryInterface(item, &iidWebViewFile); f != 0 {
			path := comString(f, 3)
			comCall(f, 2)
			if path != "" && !a.building {
				a.later(func() { a.emit(map[string]any{"type": "drop", "path": path}) })
			}
		}
	})
}
