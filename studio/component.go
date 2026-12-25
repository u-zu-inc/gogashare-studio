package main

// The Html2Exe component. Studio never converts anything itself: the window,
// the CLI and MCP all start the same bundled html2exe-cli.exe, so a game built
// here is the same as one built with Html2Exe alone, and each part can be
// replaced by itself.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var version = "dev" // -ldflags "-X main.version=1.2.3"

var errNoComponent = errors.New("html2exe-cli.exe not found next to this program; keep all files of the zip in one folder")

// ptr gives Windows the address of a Go value. The value must neither move nor be
// freed during the call. Storing the pointer puts the value on the heap, where
// Go never moves it, and keeps it alive while the next 255 are handed out.
func ptr[T any](p *T) uintptr {
	handedOut[handedNext.Add(1)%256].Store(&heldPointer{unsafe.Pointer(p)})
	return uintptr(unsafe.Pointer(p))
}

type heldPointer struct{ p unsafe.Pointer }

var (
	handedOut  [256]atomic.Pointer[heldPointer]
	handedNext atomic.Uint32
)

// componentPath looks only beside this program. PATH is not searched: an
// unrelated file with the same name must never be started.
func componentPath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	p := filepath.Join(filepath.Dir(exe), "html2exe-cli.exe")
	if fi, err := os.Stat(p); err != nil || fi.IsDir() {
		return ""
	}
	return p
}

// runComponent runs html2exe-cli and returns its standard output. onLog gets
// each progress line (standard error). A failed run returns the component's
// own message when it gave one as JSON.
func runComponent(onLog func(string), args ...string) ([]byte, int, error) {
	bin := componentPath()
	if bin == "" {
		return nil, 3, errNoComponent
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = componentEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var out bytes.Buffer
	cmd.Stdout = &out
	pipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, 1, err
	}
	if err := cmd.Start(); err != nil {
		return nil, 1, err
	}
	killWithUs(cmd.Process.Pid)
	last := ""
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		if last = strings.TrimSpace(sc.Text()); last != "" && onLog != nil {
			onLog(last)
		}
	}
	if err := cmd.Wait(); err != nil {
		var r struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(bytes.TrimSpace(out.Bytes()), &r) == nil && r.Error != "" {
			err = errors.New(r.Error)
		} else if last != "" {
			err = fmt.Errorf("%v: %s", err, last)
		}
		return out.Bytes(), max(cmd.ProcessState.ExitCode(), 1), err
	}
	return out.Bytes(), 0, nil
}

// A build starts npm and node underneath. They join a job that ends with this
// program, so closing Studio (or an agent killing the CLI) leaves nothing running.
var job struct {
	sync.Once
	h uintptr
}

func killWithUs(pid int) {
	k := syscall.NewLazyDLL("kernel32.dll")
	job.Do(func() {
		job.h, _, _ = k.NewProc("CreateJobObjectW").Call(0, 0)
		var info [144]byte                             // JOBOBJECT_EXTENDED_LIMIT_INFORMATION (x64)
		*(*uint32)(unsafe.Pointer(&info[16])) = 0x2000 // LimitFlags = KILL_ON_JOB_CLOSE
		k.NewProc("SetInformationJobObject").Call(job.h, 9, ptr(&info[0]), uintptr(len(info)))
	})
	p, _, _ := k.NewProc("OpenProcess").Call(0x0101, 0, uintptr(pid)) // SET_QUOTA | TERMINATE
	if p != 0 {
		k.NewProc("AssignProcessToJobObject").Call(job.h, p)
		syscall.CloseHandle(syscall.Handle(p))
	}
}

// componentVersion is "" when the component is missing or does not start.
func componentVersion() string {
	out, _, err := runComponent(nil, "version", "-json")
	var v struct {
		Version string `json:"version"`
	}
	if err != nil || json.Unmarshal(out, &v) != nil {
		return ""
	}
	return v.Version
}
