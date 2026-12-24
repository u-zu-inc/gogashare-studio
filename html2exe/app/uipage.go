package main

// The Html2Exe page and the two calls behind it. Used by the standalone GUI
// (gui.go) and, through "html2exe-cli ui-page / analyze -ui / build -ui", by
// Gogashare Studio, so both show the same screen and build the same way.

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"html2exeapp/i18n"
)

//go:embed ui.html
var uiHTML string

// pageHTML injects the initial state (strings, languages, preset
// icon images as data URIs) into the embedded page. No external
// resources are referenced, so the UI works fully offline.
func pageHTML(defW, defH int, initialPath string) string {
	type preset struct {
		Name string `json:"name"`
		Img  string `json:"img"`
	}
	presets := []preset{}
	for i, name := range localizedPresetNames() {
		presets = append(presets, preset{Name: name, Img: assetDataURI(fmt.Sprintf("assets/icons/p%02d.png", i+1))})
	}
	langs := []map[string]string{}
	for _, l := range i18n.Langs {
		langs = append(langs, map[string]string{"code": l.Code, "name": l.Name})
	}
	state := map[string]any{
		"strings": pageStrings(), "lang": i18n.Current(), "langs": langs,
		"presets": presets, "defaultIcon": assetDataURI("assets/default.png"),
		"defWidth": defW, "defHeight": defH, "initialPath": initialPath,
	}
	raw, _ := json.Marshal(state)
	inject := "<script>window.__H2E__ = " + string(raw) + ";</script>"
	return strings.Replace(uiHTML, "<script>", inject+"\n<script>", 1)
}

func pageStrings() map[string]string {
	m := map[string]string{}
	for _, k := range uiStringKeys {
		m[k] = i18n.T(k)
	}
	return m
}

// languageState switches the UI language now, remembers it for the next
// launch and returns everything the open page needs to redraw itself, so no
// restart is needed. A failed save still switches; "notice" says why it will
// not be remembered.
func languageState(code string) map[string]any {
	code = i18n.SetLang(code)
	st := map[string]any{"lang": code, "strings": pageStrings(), "presetNames": localizedPresetNames()}
	if err := i18n.Save(code); err != nil {
		st["notice"] = i18n.T("errorPrefix", err.Error())
	}
	return st
}

// fixTranslationURL is the page where people check the texts of one language.
// The browser opens it only on a click; the app itself sends nothing.
func fixTranslationURL() string {
	return "https://gogashare.com/translate.html?lang=" + i18n.Current()
}

var uiStringKeys = []string{
	"tagline", "uiDropHere", "uiDropSub", "uiChooseFolder", "uiChooseFile",
	"uiModeSteamCard", "uiModeSteamNote", "uiSteamNote",
	"uiModeFullCard", "uiModeFullNote", "uiModeLiteCard", "uiModeLiteNote", "uiLiteWarn",
	"uiIconTitle", "uiIconFile", "iconStandard",
	"uiDetails", "uiDetailsNote", "gameNameOpt", "entryOpt", "sizeGroup",
	"displayGroup", "windowGroup", "gamePath",
	"dispAuto", "dispFit", "dispScroll", "winNormal", "winMax", "winFull",
	"uiBuild", "uiBuildSteam", "uiBuilding", "uiDoneTitle", "uiDoneSteam",
	"uiPlayNow", "openFolder", "uiBuildAnother", "uiLog", "uiErrorTitle",
	"uiEntryChip", "uiSizeChip", "uiChangeGame", "distNote", "uiFixTranslation",
}

func assetDataURI(name string) string {
	data, err := assets.ReadFile(name)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
}

func fileDataURI(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	mime := ""
	switch ext {
	case ".png":
		mime = "image/png"
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	default:
		return "" // .ico etc. cannot be shown in the page
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 2<<20 {
		return ""
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}

type analyzeResult struct {
	*Recommendation
	IconDataURI string `json:"iconDataUri,omitempty"`
	Problem     string `json:"problem,omitempty"`
}

type buildOptions struct {
	Path      string `json:"path"`
	Mode      string `json:"mode"` // steam | full | lite
	Name      string `json:"name"`
	Entry     string `json:"entry"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Display   string `json:"display"`
	Window    string `json:"window"`
	IconKind  string `json:"iconKind"` // default | preset | file
	IconIndex int    `json:"iconIndex"`
	IconPath  string `json:"iconPath"`
}

func analyzeForPage(path string) analyzeResult {
	rec := AnalyzeGame(path)
	res := analyzeResult{Recommendation: rec, Problem: rec.problem}
	if rec.IconPath != "" {
		res.IconDataURI = fileDataURI(rec.IconPath)
	}
	return res
}

// runBuild builds what the page asked for. dest is the finished exe or the
// Steam folder, run the program to start.
func runBuild(opts buildOptions) (dest, run string, err error) {
	src := strings.TrimSpace(opts.Path)
	if src == "" {
		return "", "", fmt.Errorf("%s", i18n.T("chooseGame"))
	}
	width, height := opts.Width, opts.Height
	if width < 320 {
		width = 1280
	}
	if height < 240 {
		height = 720
	}
	disp, win := opts.Display, opts.Window
	if disp != "fit" && disp != "scroll" {
		disp = "auto"
	}
	if win != "maximized" && win != "fullscreen" {
		win = "window"
	}
	iconPath := ""
	switch opts.IconKind {
	case "preset":
		if opts.IconIndex >= 1 && opts.IconIndex <= len(localizedPresetNames()) {
			iconPath = presetFile(opts.IconIndex, "ico")
		}
	case "file":
		iconPath = strings.TrimSpace(opts.IconPath)
	}
	switch opts.Mode {
	case "steam":
		if dest, err = buildSteam(src, opts.Name, width, height, opts.Entry, disp, win, iconPath); err == nil {
			run = steamExePath(dest)
		}
	case "lite":
		dest, err = buildLite(src, opts.Name, width, height, opts.Entry, disp, win, iconPath)
		run = dest
	case "full", "":
		dest, err = buildFull(src, opts.Name, width, height, opts.Entry, disp, win, iconPath)
		run = dest
	default:
		err = fmt.Errorf("%s", i18n.T("modeInvalid"))
	}
	return dest, run, err
}
