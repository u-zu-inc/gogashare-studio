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
	"strings"
	"syscall"
	"unsafe"
)

func messageBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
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

	if _, err := os.Stat(marker); os.IsNotExist(err) {
		if err := extract(self, base); err != nil {
			messageBox(title, playerT("stubExtractFail", err.Error()))
			return
		}
		_ = os.WriteFile(marker, []byte("ok"), 0o644)
	}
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

func extract(self, dest string) error {
	r, err := zip.OpenReader(self) // 末尾 zip を持つ SFX 形式をそのまま読める
	if err != nil {
		return err
	}
	defer r.Close()
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	for _, f := range r.File {
		name := filepath.Clean(f.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		} // zip slip 対策
		path := filepath.Join(dest, name)
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(path, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(path)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
