// SFX stub (完全版ランチャー)
// 自分自身 (exe) の末尾に付けられた zip (Electron アプリ一式) を読み、
// %LOCALAPPDATA%\Html2ExeFull\<タイトル>\<版ハッシュ>\ に展開してから本体を起動する。
// - NSIS を使わないので自己解凍インストーラ型の誤検知・展開失敗を避ける
// - TEMP ではなく LOCALAPPDATA に展開するので、制限のあるPCでも動きやすい
// - 2回目以降は展開済みチェックで即起動。exe を差し替えれば版ハッシュが変わり自動で再展開
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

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
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10|rtlFlags(text))
}

func main() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	title := strings.TrimSuffix(filepath.Base(self), filepath.Ext(self))

	data, err := os.ReadFile(self)
	if err != nil {
		messageBox(title, playerT("stubReadFail"))
		return
	}
	sum := sha256.Sum256(data)
	version := hex.EncodeToString(sum[:])[:12]

	base := filepath.Join(os.Getenv("LOCALAPPDATA"), "Html2ExeFull", title, version)
	marker := filepath.Join(base, ".ready")
	targetExe := filepath.Join(base, "game.exe")

	// The first start unpacks for a while. If the player double-clicks again
	// meanwhile, the second copy waits here instead of writing the same files.
	unlock := lock("Html2ExeUnpack_" + version)
	if _, err := os.Stat(marker); os.IsNotExist(err) {
		err := withProgress(strings.TrimSuffix(title, "_full"), func(step func(done, total int64)) error {
			return extract(self, base, step)
		})
		if err != nil {
			messageBox(title, playerT("stubExtractFail", err.Error()))
			return
		}
		_ = os.WriteFile(marker, []byte("ok"), 0o644)
	}
	unlock()
	if _, err := os.Stat(targetExe); err != nil {
		messageBox(title, playerT("stubMissing"))
		return
	}
	cmd := exec.Command(targetExe, os.Args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	cmd.Dir = base
	if err := cmd.Start(); err != nil {
		messageBox(title, playerT("stubLaunchFail", err.Error()))
		return
	}
	_ = cmd.Wait()
}

// lock takes a system-wide named mutex and returns its release function.
// Windows also releases it when the process ends for any reason.
func lock(name string) func() {
	runtime.LockOSThread() // a mutex belongs to a thread
	k := syscall.NewLazyDLL("kernel32.dll")
	n, _ := syscall.UTF16PtrFromString(name)
	h, _, _ := k.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(n)))
	k.NewProc("WaitForSingleObject").Call(h, 0xFFFFFFFF)
	return func() {
		k.NewProc("ReleaseMutex").Call(h)
		syscall.CloseHandle(syscall.Handle(h))
		runtime.UnlockOSThread()
	}
}

// withProgress runs work while a small window shows the game's name and a bar.
// The window has no words, so it needs no translation.
func withProgress(title string, work func(step func(done, total int64)) error) error {
	user32 := syscall.NewLazyDLL("user32.dll")
	syscall.NewLazyDLL("comctl32.dll").NewProc("InitCommonControls").Call()
	user32.NewProc("SetProcessDPIAware").Call()
	sw, _, _ := user32.NewProc("GetSystemMetrics").Call(0)
	sh, _, _ := user32.NewProc("GetSystemMetrics").Call(1)
	w, h := sw/4, sw/40
	// the bar itself is the window: caption, no close button, no taskbar tricks
	const style = 0x10C00000 // WS_VISIBLE | WS_CAPTION
	class, _ := syscall.UTF16PtrFromString("msctls_progress32")
	name, _ := syscall.UTF16PtrFromString(title)
	bar, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)), style,
		(sw-w)/2, (sh-h)/2, w, h+sh/36, 0, 0, 0, 0)
	post := user32.NewProc("PostMessageW")
	result := make(chan error, 1)
	go func() {
		last := int64(-1)
		result <- work(func(done, total int64) {
			if pct := done * 100 / max(total, 1); pct != last {
				last = pct
				post.Call(bar, 0x0402, uintptr(pct), 0) // PBM_SETPOS
			}
		})
	}()
	var m [64]byte
	for {
		for {
			r, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0, 1)
			if r == 0 {
				break
			}
			user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m[0])))
		}
		select {
		case err := <-result:
			user32.NewProc("DestroyWindow").Call(bar)
			return err
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func extract(self, dest string, step func(done, total int64)) error {
	r, err := zip.OpenReader(self) // 末尾 zip を持つ SFX 形式をそのまま読める
	if err != nil {
		return err
	}
	defer r.Close()
	var total int64
	for _, f := range r.File {
		total += int64(f.UncompressedSize64)
	}
	var mu sync.Mutex
	var done int64
	var firstErr error
	files := make(chan *zip.File)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range files {
				err := extractFile(f, dest, func(n int) {
					mu.Lock()
					done += int64(n)
					step(done, total)
					mu.Unlock()
				})
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
			}
		}()
	}
	for _, f := range r.File {
		files <- f
	}
	close(files)
	wg.Wait()
	return firstErr
}

type counter func(int)

func (c counter) Write(p []byte) (int, error) { c(len(p)); return len(p), nil }

func extractFile(f *zip.File, dest string, wrote func(int)) error {
	name := filepath.Clean(f.Name)
	if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
		return nil // zip slip 対策
	}
	path := filepath.Join(dest, name)
	if f.FileInfo().IsDir() {
		return os.MkdirAll(path, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.CopyBuffer(struct{ io.Writer }{io.MultiWriter(out, counter(wrote))}, rc, make([]byte, 1<<20))
	if e := out.Close(); err == nil {
		err = e
	}
	return err
}
