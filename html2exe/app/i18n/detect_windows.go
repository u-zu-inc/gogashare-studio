//go:build windows

package i18n

import (
	"syscall"
	"unsafe"
)

// osUILanguage returns the Windows display language as a supported
// code, or "" if unsupported.
func osUILanguage() string {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	id, _, _ := proc.Call()
	return LangFromLANGID(uint16(id))
}

// LangFromLANGID maps a Windows LANGID (GetUserDefaultUILanguage)
// to a supported code, or "" if unsupported.
func LangFromLANGID(id uint16) string {
	buf := make([]uint16, 85) // LOCALE_NAME_MAX_LENGTH
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("LCIDToLocaleName")
	if n, _, _ := proc.Call(uintptr(id), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0); n == 0 {
		return ""
	}
	return Normalize(syscall.UTF16ToString(buf))
}
