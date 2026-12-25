// The installer of Gogashare Studio, and with the build tag "uninstaller" the
// uninstall.exe it leaves behind. For one user, without administrator rights:
//
//	GogashareStudio-<version>-Setup.exe        asks, installs, opens Studio
//	GogashareStudio-<version>-Setup.exe /S     the same without a question or a window
//	uninstall.exe [/S]
//
// Exit codes: 0 done, 1 failed, 2 the user said no, 3 Studio is open.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var version = "dev" // -ldflags "-X main.version=1.2.3"

const (
	name   = "Gogashare Studio"
	regKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\GogashareStudio`
)

func folder(id *windows.KNOWNFOLDERID) string {
	p, err := windows.KnownFolderPath(id, windows.KF_FLAG_CREATE)
	if err != nil {
		return ""
	}
	return p
}

func shortcuts() []string {
	return []string{
		filepath.Join(folder(windows.FOLDERID_Programs), name+".lnk"),
		filepath.Join(folder(windows.FOLDERID_Desktop), name+".lnk"),
	}
}

func box(s string, flags uint32) int32 {
	for _, r := range s {
		if r >= 0x0590 && r <= 0x08FF { // Arabic script reads right to left
			flags |= 0x180000
			break
		}
	}
	t, _ := windows.UTF16PtrFromString(s)
	c, _ := windows.UTF16PtrFromString(name + " " + version)
	r, _ := windows.MessageBox(0, t, c, flags|windows.MB_SETFOREGROUND)
	return r
}

func main() {
	runtime.LockOSThread()
	os.Exit(run(len(os.Args) > 1 && strings.EqualFold(os.Args[1], "/S")))
}

func run(quiet bool) int {
	langs, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	t := textFor(langs)
	local := folder(windows.FOLDERID_LocalAppData)
	if local == "" {
		return 1
	}
	dir := filepath.Join(local, "Programs", "GogashareStudio")
	question, work := t.install, func() error { return setUp(dir) }
	if payload == nil {
		question, work = t.remove, func() error { return takeAway(dir, local) }
	}
	if !quiet && box(fmt.Sprintf(question, dir), windows.MB_OKCANCEL|windows.MB_ICONQUESTION) != 1 {
		return 2
	}
	for {
		err := work()
		switch {
		case err == nil:
			if payload != nil && !quiet {
				cmd := exec.Command(filepath.Join(dir, program))
				cmd.Dir = dir
				cmd.Start()
			}
			return 0
		case errors.Is(err, errRunning):
			if quiet {
				return 3
			}
			if box(t.running, windows.MB_RETRYCANCEL|windows.MB_ICONWARNING) != 4 {
				return 3
			}
		default:
			if !quiet {
				box(t.failed+"\n\n"+err.Error(), windows.MB_ICONERROR)
			}
			return 1
		}
	}
}

func setUp(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := install(payload, dir); err != nil {
		return err
	}
	exe := filepath.Join(dir, program)
	k, _, err := registry.CreateKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	un := `"` + filepath.Join(dir, "uninstall.exe") + `"`
	for _, v := range [][2]string{
		{"DisplayName", name}, {"DisplayVersion", version}, {"Publisher", "U-ZU Inc."},
		{"DisplayIcon", exe}, {"InstallLocation", dir}, {"URLInfoAbout", "https://gogashare.com/en/studio/"},
		{"UninstallString", un}, {"QuietUninstallString", un + " /S"},
	} {
		if err := k.SetStringValue(v[0], v[1]); err != nil {
			return err
		}
	}
	size := int64(0)
	for _, n := range readList(dir) {
		if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(n))); err == nil {
			size += fi.Size()
		}
	}
	for n, v := range map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": uint32(size >> 10)} {
		if err := k.SetDWordValue(n, v); err != nil {
			return err
		}
	}
	links := shortcuts()
	if err := shortcut(links[0], exe, dir); err != nil {
		return err
	}
	shortcut(links[1], exe, dir) // no desktop icon is no reason to fail
	return nil
}

func takeAway(dir, local string) error {
	if inUse(dir) {
		return errRunning
	}
	// A running program cannot be deleted, but it can be moved out of the way.
	// Windows clears the temporary folder in time.
	if self, err := os.Executable(); err == nil && strings.EqualFold(filepath.Dir(self), dir) {
		os.Chdir(os.TempDir())
		os.Rename(self, filepath.Join(os.TempDir(), fmt.Sprintf("gogashare-studio-uninstall-%d.exe", os.Getpid())))
	}
	if err := remove(dir); err != nil {
		return err
	}
	// The downloaded build tools. Games (%USERPROFILE%\Html2Exe), settings and the
	// sign-in stay: a Gogashare account without an address or password lives there.
	removeTree(filepath.Join(local, "GogashareStudio", "Tools"))
	for _, l := range shortcuts() {
		os.Remove(l)
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, regKey); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// shortcut writes a .lnk file with the shell's own ShellLink object.
func shortcut(link, target, dir string) error {
	ole := windows.NewLazySystemDLL("ole32.dll")
	ole.NewProc("CoInitializeEx").Call(0, 2)
	clsid := windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidLink := windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidFile := windows.GUID{Data1: 0x0000010B, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	var l, f *object
	if r, _, _ := ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iidLink)), uintptr(unsafe.Pointer(&l))); int32(r) < 0 {
		return syscall.Errno(r)
	}
	defer l.call(2)
	for _, v := range []struct {
		method int
		value  string
	}{{20, target}, {9, dir}, {7, name}} { // SetPath, SetWorkingDirectory, SetDescription
		p, _ := windows.UTF16PtrFromString(v.value)
		if r := l.call(v.method, uintptr(unsafe.Pointer(p))); int32(r) < 0 {
			return syscall.Errno(r)
		}
	}
	if r := l.call(0, uintptr(unsafe.Pointer(&iidFile)), uintptr(unsafe.Pointer(&f))); int32(r) < 0 {
		return syscall.Errno(r)
	}
	defer f.call(2)
	p, _ := windows.UTF16PtrFromString(link)
	if r := f.call(6, uintptr(unsafe.Pointer(p)), 1); int32(r) < 0 { // IPersistFile.Save
		return syscall.Errno(r)
	}
	return nil
}

type object struct{ vtbl *[32]uintptr }

//go:uintptrescapes
func (o *object) call(method int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return r
}
