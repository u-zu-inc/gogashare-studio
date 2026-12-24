// Package i18n provides UI strings in many languages for Html2Exe.
// Language resolution order: explicit SetLang (CLI -lang / GUI selector)
// > HTML2EXE_LANG environment variable > saved setting > Windows UI
// language > English.
package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Lang is one supported UI language.
type Lang struct {
	Code string // BCP-47 style code used in settings and -lang
	Name string // native name shown in the language selector
}

var (
	mu      sync.RWMutex
	current = "en"
)

// Normalize maps a user-supplied language tag to a supported code,
// or returns "" if unsupported. Accepts forms like "en-US", "zh_TW",
// "pt-BR", "JA".
func Normalize(tag string) string {
	t := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
	if t == "" {
		return ""
	}
	primary := strings.SplitN(t, "-", 2)[0]
	switch primary {
	case "zh":
		for _, p := range []string{"hant", "-tw", "-hk", "-mo"} {
			if strings.Contains(t, p) {
				return "zh-Hant"
			}
		}
		return "zh-Hans"
	case "no", "nn":
		primary = "nb"
	case "tl":
		primary = "fil"
	case "iw":
		primary = "he"
	case "in":
		primary = "id"
	case "prs":
		primary = "fa"
	case "pa": // Punjabi in Arabic script: Urdu is the closest we have
		if strings.Contains(t, "arab") {
			primary = "ur"
		}
	}
	for _, l := range Langs {
		if strings.ToLower(l.Code) == t || l.Code == primary {
			return l.Code
		}
	}
	return ""
}

// settingPath is where the GUI language choice is saved:
// %LOCALAPPDATA%\Html2Exe\language.txt on Windows.
func settingPath() string {
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		return filepath.Join(dir, "Html2Exe", "language.txt")
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "Html2Exe", "language.txt")
	}
	return ""
}

// Saved returns the saved language code, or "".
func Saved() string {
	p := settingPath()
	if p == "" {
		return ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return Normalize(string(data))
}

// Save persists a language choice for the next launch.
func Save(code string) error {
	code = Normalize(code)
	p := settingPath()
	if code == "" || p == "" {
		return fmt.Errorf("cannot save language %q", code)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(code+"\n"), 0o644)
}

// Init resolves the startup language: HTML2EXE_LANG > saved setting >
// OS UI language > English. Call once at startup; SetLang overrides.
func Init() string {
	if code := Normalize(os.Getenv("HTML2EXE_LANG")); code != "" {
		return SetLang(code)
	}
	if code := Saved(); code != "" {
		return SetLang(code)
	}
	if code := osUILanguage(); code != "" {
		return SetLang(code)
	}
	return SetLang("en")
}

// SetLang switches the current language. Unsupported codes fall back
// to English. Returns the language actually set.
func SetLang(code string) string {
	normalized := Normalize(code)
	if normalized == "" {
		normalized = "en"
	}
	mu.Lock()
	current = normalized
	mu.Unlock()
	return normalized
}

// Current returns the active language code.
func Current() string {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// T looks up key in the current language (English fallback) and
// formats it with args when given.
func T(key string, args ...any) string {
	return TIn(Current(), key, args...)
}

// TIn looks up key in a specific language (English fallback).
func TIn(code, key string, args ...any) string {
	s, ok := locales[Normalize(code)][key]
	if !ok {
		s, ok = locales["en"][key]
		if !ok {
			return key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// FontFamily returns a Windows UI font that covers the current
// language's script. Segoe UI covers Latin/Cyrillic/Arabic/Devanagari
// via font fallback; CJK and Thai get their dedicated UI fonts.
func FontFamily() string {
	switch Current() {
	case "ja":
		return "Yu Gothic UI"
	case "zh-Hans":
		return "Microsoft YaHei UI"
	case "zh-Hant":
		return "Microsoft JhengHei UI"
	case "ko":
		return "Malgun Gothic"
	case "th":
		return "Leelawadee UI"
	default:
		return "Segoe UI"
	}
}
