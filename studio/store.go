package main

// Where files go in the Microsoft Store version. An installed package cannot
// write to its own folder, and Windows may quietly move what it writes to
// AppData, so that Explorer and other programs do not find it. Studio therefore
// names both places itself:
//
//   - its own data and the downloaded build tools: the package's data folder,
//     which Windows removes together with the app
//   - finished games: %USERPROFILE%\Html2Exe, which stays
//
// Outside the Store version nothing here has an effect.

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// storeFamily is the package's name, "" when not installed as a package.
var storeFamily = func() string {
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentPackageFamilyName")
	var buf [128]uint16
	n := uint32(len(buf))
	if p.Find() != nil {
		return ""
	}
	if r, _, _ := p.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}()

// appData is %LOCALAPPDATA% ("Local") or %APPDATA% ("Roaming"), or the
// package's own copy of it.
func appData(kind string) string {
	if storeFamily != "" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", storeFamily, "LocalCache", kind)
	}
	if kind == "Roaming" {
		return os.Getenv("APPDATA")
	}
	return os.Getenv("LOCALAPPDATA")
}
