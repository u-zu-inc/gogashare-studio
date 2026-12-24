// HTML Game Player (軽量版) - WebView2 ホスト
// ゲームファイルと設定は exe に埋め込まれている。単体 exe をダブルクリックするだけで遊べる。
// 配信はローカルHTTPサーバー経由 (fetch / ES Modules / WASM / Godot・Unity の COOP・COEP 対応)。
// セーブデータ (localStorage等) は %LOCALAPPDATA%\Html2ExeGames\<タイトル> に保持される。
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2"
)

//go:embed all:game
var gameEmbed embed.FS

//go:embed licenses.txt
var licenses []byte

//go:embed config.json
var configRaw []byte

type config struct {
	Title       string `json:"title"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Entry       string `json:"entry"`
	DisplayMode string `json:"displayMode"`
	WindowMode  string `json:"windowMode"`
}

var mimeTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".htm": "text/html; charset=utf-8",
	".js": "text/javascript", ".mjs": "text/javascript", ".json": "application/json",
	".css": "text/css", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml", ".ico": "image/x-icon",
	".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav",
	".mp4": "video/mp4", ".webm": "video/webm", ".wasm": "application/wasm",
	".data": "application/octet-stream", ".pck": "application/octet-stream",
	".mem": "application/octet-stream", ".bin": "application/octet-stream",
	".ttf": "font/ttf", ".otf": "font/otf", ".woff": "font/woff", ".woff2": "font/woff2",
	".txt": "text/plain; charset=utf-8", ".xml": "text/xml", ".csv": "text/csv",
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
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)
	proc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40|rtlFlags(text))
}

func wrapperHTML(cfg config) string {
	mode := cfg.DisplayMode
	if mode != "scroll" && mode != "fit" {
		mode = "auto"
	}
	js := `
const MODE = "__MODE__";
const f = document.getElementById('f');
let manual = 1;
function measure(){ try{ const d=f.contentDocument; if(!d) return null; const e=d.scrollingElement||d.documentElement; return { w: Math.max(e.scrollWidth, d.body?d.body.scrollWidth:0), h: Math.max(e.scrollHeight, d.body?d.body.scrollHeight:0) }; }catch(err){ return null; } }
function apply(){ const m = measure(); if(!m) return; const vw = innerWidth, vh = innerHeight;
  if(MODE === 'scroll'){ f.style.transform=''; f.style.width='100%'; f.style.height = Math.max(m.h, vh) + 'px'; document.body.style.overflow='auto'; document.body.style.height='auto'; document.documentElement.style.height='auto'; return; }
  const overflow = m.w > vw + 4 || m.h > vh + 4;
  if(MODE === 'auto' && !overflow && manual === 1){ f.style.transform=''; f.style.width='100%'; f.style.height='100%'; document.body.style.overflow='hidden'; return; }
  let s = Math.min(1, vw / Math.max(m.w,1), vh / Math.max(m.h,1)) * manual;
  f.style.width = m.w + 'px'; f.style.height = m.h + 'px';
  f.style.transform = 'scale(' + s + ')'; f.style.transformOrigin = 'top center';
  document.body.style.height = (m.h * s) + 'px'; document.body.style.overflow = 'hidden';
}
f.addEventListener('load', () => { try{ f.contentWindow.focus(); }catch(e){} apply(); setTimeout(apply, 300); setTimeout(apply, 1200); });
addEventListener('resize', apply);
addEventListener('keydown', e => { if(e.ctrlKey && (e.key==='+'||e.key==='=')){ manual *= 1.1; apply(); } if(e.ctrlKey && e.key==='-'){ manual /= 1.1; apply(); } if(e.ctrlKey && e.key==='0'){ manual = 1; apply(); } });
setInterval(apply, 2000);
`
	js = strings.Replace(js, "__MODE__", mode, 1)
	return "<!doctype html><html><head><meta charset=\"utf-8\"><title>" + cfg.Title + "</title>" +
		"<style>html,body{margin:0;padding:0;background:#000;height:100%}iframe{border:0;display:block;margin:0 auto;width:100%;height:100%}</style></head>" +
		"<body><iframe id=\"f\" src=\"/" + cfg.Entry + "?raw=1\" allow=\"autoplay; fullscreen; gamepad\"></iframe><script>" + js + "</" + "script></body></html>"
}

func applyWindowMode(hwnd uintptr, mode string) {
	if hwnd == 0 || (mode != "maximized" && mode != "fullscreen") {
		return
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	showWindow := user32.NewProc("ShowWindow")
	if mode == "maximized" {
		showWindow.Call(hwnd, 3)
		return
	}
	// fullscreen: 枠を外してモニター全体へ
	getMetrics := user32.NewProc("GetSystemMetrics")
	cx, _, _ := getMetrics.Call(0)
	cy, _, _ := getMetrics.Call(1)
	getLong := user32.NewProc("GetWindowLongW")
	setLong := user32.NewProc("SetWindowLongW")
	neg16 := int64(-16)
	gwlStyle := uintptr(neg16) // GWL_STYLE
	style, _, _ := getLong.Call(hwnd, gwlStyle)
	const wsOverlappedWindow = 0x00CF0000
	setLong.Call(hwnd, gwlStyle, style&^wsOverlappedWindow)
	setWindowPos := user32.NewProc("SetWindowPos")
	setWindowPos.Call(hwnd, 0, 0, 0, cx, cy, 0x40|0x20) // SWP_SHOWWINDOW | SWP_FRAMECHANGED
	showWindow.Call(hwnd, 3)
}

// ゲームファイル配信。http.FileServer は使わない:
// FileServer は "/index.html" を "/" へリダイレクトする仕様があり、
// ラッパーの iframe 内で読み込むとラッパー自身へ戻って真っ黒になるため。
func serveGame(gameFS fs.FS, wrapper string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
			w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
			_, _ = w.Write([]byte(wrapper))
			return
		}
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		f, err := gameFS.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if st.IsDir() {
			idx, err := gameFS.Open(path.Join(p, "index.html"))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer idx.Close()
			serveFile(w, idx, "index.html")
			return
		}
		serveFile(w, f, p)
	})
}

func serveFile(w http.ResponseWriter, f fs.File, name string) {
	if ct, ok := mimeTypes[strings.ToLower(path.Ext(name))]; ok {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
	w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.Copy(w, f)
}

func main() {
	// game.exe --licenses shows the licenses of the parts inside this program
	if len(os.Args) == 2 && os.Args[1] == "--licenses" {
		f := filepath.Join(os.TempDir(), "html2exe-licenses.txt")
		if os.WriteFile(f, licenses, 0o644) == nil {
			_ = exec.Command("notepad.exe", f).Start()
		}
		return
	}
	cfg := config{Title: "HTML Game", Width: 1280, Height: 720, Entry: "index.html", DisplayMode: "auto"}
	_ = json.Unmarshal(configRaw, &cfg)
	if cfg.Width < 320 {
		cfg.Width = 1280
	}
	if cfg.Height < 240 {
		cfg.Height = 720
	}

	gameFS, err := fs.Sub(gameEmbed, "game")
	if err != nil {
		messageBox(cfg.Title, playerT("playerLoadFail"))
		return
	}

	if showRunningCopy(cfg.Title) {
		return
	}
	handler := serveGame(gameFS, wrapperHTML(cfg))
	// Stable port: localStorage/IndexedDB are keyed by origin
	// (http://127.0.0.1:<port>), so a random port each launch would
	// orphan save data. Derive the port from the title; fall back to
	// nearby ports only if it is taken.
	listener, err := listenStable(cfg.Title)
	if err != nil {
		messageBox(cfg.Title, playerT("playerServerFail"))
		return
	}
	go func() { _ = http.Serve(listener, handler) }()
	url := fmt.Sprintf("http://127.0.0.1:%d/", listener.Addr().(*net.TCPAddr).Port)

	safeTitle := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, cfg.Title)
	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "Html2ExeGames", safeTitle)
	_ = os.MkdirAll(dataPath, 0o755)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug: false, AutoFocus: true, DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title: cfg.Title, Width: uint(cfg.Width), Height: uint(cfg.Height), Center: true,
		},
	})
	if w == nil {
		messageBox(cfg.Title, playerT("playerWebView2"))
		return
	}
	setWindowIcon(uintptr(w.Window()))
	applyWindowMode(uintptr(w.Window()), cfg.WindowMode)
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
}

// exe に埋め込まれたアイコン(リソースID 1)を、実行中ウィンドウの左上とタスクバーへ適用する
func setWindowIcon(hwnd uintptr) {
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	hMod, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	hIcon, _, _ := user32.NewProc("LoadImageW").Call(hMod, 1, 1, 0, 0, 0x8040) // IMAGE_ICON, LR_SHARED
	if hIcon == 0 {
		return
	}
	send := user32.NewProc("SendMessageW")
	send.Call(hwnd, 0x0080, 0, hIcon) // WM_SETICON, ICON_SMALL
	send.Call(hwnd, 0x0080, 1, hIcon) // WM_SETICON, ICON_BIG
	setClass := user32.NewProc("SetClassLongPtrW")
	gclpHIcon := int64(-14)
	gclpHIconSm := int64(-34)
	setClass.Call(hwnd, uintptr(gclpHIcon), hIcon)
	setClass.Call(hwnd, uintptr(gclpHIconSm), hIcon)
}

// showRunningCopy brings the window of an already running copy to the front.
// Two copies cannot share one save.
func showRunningCopy(title string) bool {
	name, err := syscall.UTF16PtrFromString("Html2ExeGame_" + strings.ReplaceAll(title, "\\", "_"))
	if err != nil {
		return false
	}
	// the handle stays open until the game ends
	_, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if e != syscall.ERROR_ALREADY_EXISTS {
		return false
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	class, _ := syscall.UTF16PtrFromString("webview") // go-webview2's window class
	t, _ := syscall.UTF16PtrFromString(title)
	hwnd, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(t)))
	if hwnd == 0 {
		return false // it is just closing
	}
	if min, _, _ := user32.NewProc("IsIconic").Call(hwnd); min != 0 {
		user32.NewProc("ShowWindow").Call(hwnd, 9)
	}
	user32.NewProc("SetForegroundWindow").Call(hwnd)
	return true
}

// listenStable binds the title-derived port (same on every launch,
// so the localStorage origin - and therefore save data - persists),
// trying nearby ports if it is already in use.
func listenStable(title string) (net.Listener, error) {
	h := uint32(0)
	for _, r := range title {
		h = h*31 + uint32(r)
	}
	first := 21000 + int(h%18000)
	var err error
	// The port can be busy for a moment when the game is reopened right after
	// closing. Wait up to 5 seconds for it before using another one, because
	// another port would look as if the save were gone.
	for i := 0; i < 25; i++ {
		ln, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", first))
		if e == nil {
			return ln, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	for i := 1; i < 20; i++ {
		var ln net.Listener
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", first+i))
		if err == nil {
			return ln, nil
		}
	}
	return net.Listen("tcp", "127.0.0.1:0")
}
