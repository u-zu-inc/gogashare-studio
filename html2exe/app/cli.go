//go:build cli

// html2exe CLI - AIエージェントやスクリプトから使うためのコマンドライン版。
// 使い方:
//
//	html2exe-cli build <入力フォルダ|.html|.zip> [オプション]
//	html2exe-cli analyze <入力> [-json]
//	html2exe-cli icons
//
// オプション (build):
//
//	-name string      ゲーム名 (省略時: HTMLの<title> / フォルダ名)
//	-entry string     開始ページ (省略時: 自動検出)
//	-width / -height  ウィンドウサイズ (省略時: HTML分析かPC既定値)
//	-mode             lite (WebView2, 既定) | full (Electron単体exe) | steam (SteamPipe用フォルダ)
//	-display          auto (既定) | scroll | fit
//	-window           window (既定) | maximized | fullscreen
//	-icon             default | preset:<番号|名前> | アイコンファイルのパス
//	-out string       完成exeのコピー先フォルダ
//	-no-analyze       HTML分析による自動設定をしない
//	-json             結果をJSONで標準出力に出す
//
// 終了コード: 0=成功, 1=失敗, 2=使い方エラー
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"html2exeapp/i18n"
)

func cliFail(jsonOut bool, msg string) int {
	if jsonOut {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
		fmt.Println(string(b))
	} else {
		fmt.Fprintln(os.Stderr, "error:", msg)
	}
	return 1
}

// a wrong command line: same message form, exit code 2
func cliUsage(jsonOut bool, msg string) int {
	cliFail(jsonOut, msg)
	return 2
}

// parseInterleaved accepts the input before, between or after the options
// ("build -mode full game" and "build game -mode full" mean the same).
func parseInterleaved(fs *flag.FlagSet, args []string) (string, error) {
	input := ""
	for {
		if err := fs.Parse(args); err != nil {
			return "", err
		}
		if fs.NArg() == 0 {
			return input, nil
		}
		if input != "" {
			return "", fmt.Errorf("unexpected argument: %s", fs.Arg(0))
		}
		input = fs.Arg(0)
		args = fs.Args()[1:]
	}
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == "-"+name || a == "--"+name {
			return true
		}
	}
	return false
}

func resolveIconFlag(v string) (string, error) {
	if v == "" || v == "default" {
		return "", nil
	}
	if strings.HasPrefix(v, "preset:") {
		key := strings.TrimPrefix(v, "preset:")
		names := loadPresetNames()
		if n, err := strconv.Atoi(key); err == nil && n >= 1 && n <= len(names) {
			return presetFile(n, "ico"), nil
		}
		for i, nm := range names {
			if nm == key || localizedPresetNames()[i] == key {
				return presetFile(i+1, "ico"), nil
			}
		}
		return "", fmt.Errorf("%s", i18n.T("presetNotFound", key))
	}
	if _, err := os.Stat(v); err != nil {
		return "", fmt.Errorf("%s", i18n.T("iconFileNotFound", v))
	}
	return v, nil
}

func main() {
	// -lang can appear anywhere; extract it before anything else so
	// help and error messages use the requested language.
	args := os.Args[1:]
	langFlag := ""
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-lang" && i+1 < len(args) {
			langFlag = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(a, "-lang=") {
			langFlag = strings.TrimPrefix(a, "-lang=")
			continue
		}
		filtered = append(filtered, a)
	}
	args = filtered
	i18n.Init()
	if langFlag != "" {
		i18n.SetLang(langFlag)
	}
	cmd := "build"
	if len(args) > 0 {
		switch args[0] {
		case "build", "analyze", "icons", "languages", "version", "help", "ui-page", "ui-language":
			cmd = args[0]
			args = args[1:]
		}
	}
	switch cmd {
	case "version":
		if hasFlag(args, "json") {
			b, _ := json.Marshal(map[string]any{"ok": true, "name": "html2exe-cli", "version": version, "languages": len(i18n.Langs)})
			fmt.Println(string(b))
			return
		}
		fmt.Println("html2exe-cli " + version)
		return
	case "ui-language": // "ui-language <code>": save the choice, return the page's new texts (Gogashare Studio)
		if len(args) != 1 || i18n.Normalize(args[0]) == "" {
			os.Exit(cliUsage(true, "ui-language <code>"))
		}
		b, _ := json.Marshal(languageState(args[0]))
		fmt.Println(string(b))
		return
	case "ui-page": // the Html2Exe screen, for Gogashare Studio
		w, h := optimalSize()
		fmt.Print(pageHTML(w, h, ""))
		return
	case "help":
		printHelp()
		return
	case "languages":
		if hasFlag(args, "json") {
			list := []map[string]string{}
			for _, l := range i18n.Langs {
				list = append(list, map[string]string{"code": l.Code, "name": l.Name})
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "languages": list})
			fmt.Println(string(b))
			return
		}
		for _, l := range i18n.Langs {
			fmt.Printf("%-8s %s\n", l.Code, l.Name)
		}
		return
	case "icons":
		if hasFlag(args, "json") {
			list := []map[string]any{{"key": "default", "name": i18n.T("iconStandard")}}
			for i, nm := range localizedPresetNames() {
				list = append(list, map[string]any{"key": fmt.Sprintf("preset:%d", i+1), "name": nm})
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "icons": list})
			fmt.Println(string(b))
			return
		}
		for i, nm := range localizedPresetNames() {
			fmt.Printf("preset:%d  %s\n", i+1, nm)
		}
		fmt.Println("default  " + i18n.T("iconStandard"))
		return
	case "analyze":
		fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		jsonFlag := fs.Bool("json", false, "")
		uiFlag := fs.Bool("ui", false, "")
		input, err := parseInterleaved(fs, args)
		jsonOut := *jsonFlag || *uiFlag || hasFlag(args, "json")
		if err != nil || input == "" {
			os.Exit(cliUsage(jsonOut, i18n.T("usageAnalyze")))
		}
		if *uiFlag {
			b, _ := json.Marshal(analyzeForPage(input))
			fmt.Println(string(b))
			return
		}
		rec := AnalyzeGame(input)
		if rec.problem != "" {
			os.Exit(cliFail(jsonOut, rec.problem))
		}
		if jsonOut {
			b, _ := json.Marshal(map[string]any{"ok": true, "recommendation": rec})
			fmt.Println(string(b))
		} else {
			for _, l := range rec.Log {
				fmt.Println(l)
			}
			if rec.Width > 0 {
				fmt.Printf("size: %dx%d\n", rec.Width, rec.Height)
			}
		}
		return
	}

	// build
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	name := fs.String("name", "", i18n.T("gameNameOpt"))
	entry := fs.String("entry", "", i18n.T("entryOpt"))
	width := fs.Int("width", 0, i18n.T("width"))
	height := fs.Int("height", 0, i18n.T("height"))
	mode := fs.String("mode", "lite", i18n.T("flagMode"))
	display := fs.String("display", "", i18n.T("flagDisplay"))
	windowMode := fs.String("window", "", i18n.T("flagWindow"))
	icon := fs.String("icon", "", i18n.T("flagIcon"))
	out := fs.String("out", "", i18n.T("flagOut"))
	noAnalyze := fs.Bool("no-analyze", false, i18n.T("flagNoAnalyze"))
	jsonOut := fs.Bool("json", false, i18n.T("flagJSON"))
	quiet := fs.Bool("quiet", false, i18n.T("flagQuiet"))
	uiOpts := fs.String("ui", "", "")
	fs.SetOutput(io.Discard)
	input, err := parseInterleaved(fs, args)
	if err != nil || (input == "" && *uiOpts == "") {
		os.Exit(cliUsage(*jsonOut || hasFlag(args, "json"), i18n.T("usageBuild")))
	}
	if *quiet {
		LogHook = func(string) {}
	} else if *jsonOut || *uiOpts != "" {
		LogHook = func(s string) { fmt.Fprintln(os.Stderr, s) } // stdout carries the JSON result only
	}
	if *uiOpts != "" { // the options object of the page, from Gogashare Studio
		var opts buildOptions
		if err := json.Unmarshal([]byte(*uiOpts), &opts); err != nil {
			os.Exit(cliUsage(true, err.Error()))
		}
		dest, run, err := runBuild(opts)
		if err != nil {
			os.Exit(cliFail(true, err.Error()))
		}
		b, _ := json.Marshal(map[string]any{"ok": true, "dest": dest, "exe": run, "mode": opts.Mode})
		fmt.Println(string(b))
		return
	}
	if _, err := os.Stat(input); err != nil {
		os.Exit(cliFail(*jsonOut, i18n.T("inputNotFound", input)))
	}
	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })

	// 既定値 → HTML分析 → 明示フラグ の順で上書き
	defW, defH := optimalSize()
	w, h := defW, defH
	disp, win := "auto", "window"
	title, ent := *name, *entry
	iconPath := ""
	var rec *Recommendation
	if !*noAnalyze {
		rec = AnalyzeGame(input)
		if rec.problem != "" {
			os.Exit(cliFail(*jsonOut, rec.problem))
		}
		if rec.Title != "" && !visited["name"] {
			title = rec.Title
		}
		if rec.Entry != "" && !visited["entry"] {
			ent = rec.Entry
		}
		if rec.FixedSize || rec.Flexible {
			if !visited["width"] {
				w = rec.Width
			}
			if !visited["height"] {
				h = rec.Height
			}
		}
		if rec.Oversize && !visited["display"] {
			disp = "fit"
		}
		if rec.Flexible && !visited["window"] {
			win = "maximized"
		}
		if rec.IconPath != "" && !visited["icon"] {
			iconPath = rec.IconPath
		}
	}
	if visited["width"] {
		w = *width
	}
	if visited["height"] {
		h = *height
	}
	if visited["display"] {
		disp = *display
	}
	if visited["window"] {
		win = *windowMode
	}
	if visited["icon"] {
		p, err := resolveIconFlag(*icon)
		if err != nil {
			os.Exit(cliFail(*jsonOut, err.Error()))
		}
		iconPath = p
	}
	if disp != "auto" && disp != "scroll" && disp != "fit" {
		os.Exit(cliUsage(*jsonOut, i18n.T("displayInvalid")))
	}
	if win != "window" && win != "maximized" && win != "fullscreen" {
		os.Exit(cliUsage(*jsonOut, i18n.T("windowInvalid")))
	}
	if *mode != "lite" && *mode != "full" && *mode != "steam" {
		os.Exit(cliUsage(*jsonOut, i18n.T("modeInvalid")))
	}

	var dest string
	switch *mode {
	case "steam":
		dest, err = buildSteam(input, title, w, h, ent, disp, win, iconPath)
	case "full":
		dest, err = buildFull(input, title, w, h, ent, disp, win, iconPath)
	default:
		dest, err = buildLite(input, title, w, h, ent, disp, win, iconPath)
	}
	if err != nil {
		os.Exit(cliFail(*jsonOut, err.Error()))
	}
	if *out != "" {
		target := filepath.Join(*out, filepath.Base(dest))
		cerr := os.MkdirAll(*out, 0o755)
		if fi, serr := os.Stat(dest); cerr == nil && serr == nil && fi.IsDir() {
			// replace our own earlier output only; never clear a folder we did not make
			if _, e := os.Stat(target); e == nil {
				if _, e := os.Stat(filepath.Join(target, "resources", "app.asar")); e != nil {
					cerr = fmt.Errorf("%s already exists and is not an Html2Exe Steam folder", target)
				} else {
					cerr = os.RemoveAll(target)
				}
			}
			if cerr == nil {
				cerr = copyDir(dest, target)
			}
		} else if cerr == nil {
			var data []byte
			if data, cerr = os.ReadFile(dest); cerr == nil {
				cerr = os.WriteFile(target, data, 0o755)
			}
		}
		if cerr != nil {
			os.Exit(cliFail(*jsonOut, "-out: "+cerr.Error()+" ("+dest+")"))
		}
		dest = target
	}
	// lite/full: dest is the exe file. steam: dest is the output
	// folder; "exe" points at the launch exe inside it and "bytes"
	// is the folder's total size.
	exePath, size := dest, int64(0)
	if fi, serr := os.Stat(dest); serr == nil && fi.IsDir() {
		exePath = steamExePath(dest)
		size = dirSize(dest)
	} else if fi != nil {
		size = fi.Size()
	}
	if *jsonOut {
		res := map[string]any{
			"ok": true, "exe": exePath, "bytes": size, "mode": *mode,
			"title": gameTitle(input, title), "width": w, "height": h,
			"display": disp, "window": win,
		}
		if *mode == "steam" {
			res["folder"] = dest
		}
		if rec != nil {
			res["recommendations"] = rec.Log
		}
		b, _ := json.Marshal(res)
		fmt.Println(string(b))
	} else if !*quiet {
		fmt.Println(i18n.T("doneLog", dest))
	}
}

func printHelp() {
	fmt.Println(i18n.T("usageMain"))
	fmt.Println()
	fmt.Println("  -lang string   " + i18n.T("flagLang"))
	fmt.Println("  -name string   " + i18n.T("gameNameOpt"))
	fmt.Println("  -entry string  " + i18n.T("entryOpt"))
	fmt.Println("  -width int     " + i18n.T("width"))
	fmt.Println("  -height int    " + i18n.T("height"))
	fmt.Println("  -mode string   " + i18n.T("flagMode"))
	fmt.Println("  -display string " + i18n.T("flagDisplay"))
	fmt.Println("  -window string " + i18n.T("flagWindow"))
	fmt.Println("  -icon string   " + i18n.T("flagIcon"))
	fmt.Println("  -out string    " + i18n.T("flagOut"))
	fmt.Println("  -no-analyze    " + i18n.T("flagNoAnalyze"))
	fmt.Println("  -json          " + i18n.T("flagJSON"))
	fmt.Println("  -quiet         " + i18n.T("flagQuiet"))
	fmt.Println()
	langs := make([]string, len(i18n.Langs))
	for i, l := range i18n.Langs {
		langs[i] = l.Code
	}
	fmt.Println("languages: " + strings.Join(langs, ", "))
}
