package main

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"syscall"
)

//go:embed web/strings.json
var stringsJSON []byte

type langName struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// The same languages, in the same order, as Html2Exe (html2exe-cli languages).
var langs = []langName{
	{"ja", "日本語"},
	{"en", "English"},
	{"zh-Hans", "简体中文"},
	{"zh-Hant", "繁體中文"},
	{"ko", "한국어"},
	{"es", "Español"},
	{"pt", "Português"},
	{"fr", "Français"},
	{"de", "Deutsch"},
	{"ru", "Русский"},
	{"id", "Bahasa Indonesia"},
	{"vi", "Tiếng Việt"},
	{"th", "ไทย"},
	{"tr", "Türkçe"},
	{"ar", "العربية"},
	{"hi", "हिन्दी"},
	{"af", "Afrikaans"},
	{"sq", "Shqip"},
	{"am", "አማርኛ"},
	{"hy", "Հայերեն"},
	{"az", "Azərbaycanca"},
	{"eu", "Euskara"},
	{"be", "Беларуская"},
	{"bn", "বাংলা"},
	{"bg", "Български"},
	{"my", "မြန်မာ"},
	{"ca", "Català"},
	{"hr", "Hrvatski"},
	{"cs", "Čeština"},
	{"da", "Dansk"},
	{"nl", "Nederlands"},
	{"et", "Eesti"},
	{"fil", "Filipino"},
	{"fi", "Suomi"},
	{"gl", "Galego"},
	{"ka", "ქართული"},
	{"el", "Ελληνικά"},
	{"gu", "ગુજરાતી"},
	{"he", "עברית"},
	{"hu", "Magyar"},
	{"is", "Íslenska"},
	{"it", "Italiano"},
	{"kn", "ಕನ್ನಡ"},
	{"kk", "Қазақша"},
	{"km", "ខ្មែរ"},
	{"lo", "ລາວ"},
	{"lv", "Latviešu"},
	{"lt", "Lietuvių"},
	{"mk", "Македонски"},
	{"ms", "Bahasa Melayu"},
	{"ml", "മലയാളം"},
	{"mr", "मराठी"},
	{"mn", "Монгол"},
	{"ne", "नेपाली"},
	{"nb", "Norsk bokmål"},
	{"fa", "فارسی"},
	{"pl", "Polski"},
	{"pa", "ਪੰਜਾਬੀ"},
	{"ro", "Română"},
	{"sr", "Српски"},
	{"si", "සිංහල"},
	{"sk", "Slovenčina"},
	{"sl", "Slovenščina"},
	{"sw", "Kiswahili"},
	{"sv", "Svenska"},
	{"ta", "தமிழ்"},
	{"te", "తెలుగు"},
	{"uk", "Українська"},
	{"ur", "اردو"},
	{"uz", "Oʻzbekcha"},
}

var tables = func() map[string]map[string]string {
	m := map[string]map[string]string{}
	if err := json.Unmarshal(stringsJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

func normLang(tag string) string {
	t := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
	base := strings.SplitN(t, "-", 2)[0]
	switch base {
	case "zh":
		for _, p := range []string{"hant", "-tw", "-hk", "-mo"} {
			if strings.Contains(t, p) {
				return "zh-Hant"
			}
		}
		return "zh-Hans"
	case "no", "nn":
		base = "nb"
	case "tl":
		base = "fil"
	case "prs":
		base = "fa"
	case "pa": // Punjabi in Arabic script: Urdu is the closest we have
		if strings.Contains(t, "arab") {
			base = "ur"
		}
	}
	for _, l := range langs {
		if l.Code == base {
			return base
		}
	}
	return ""
}

var langTag = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z]{2,4})?$`)

// cleanLang is normLang for Studio's languages and keeps any other well-formed
// tag, which only Html2Exe may know.
func cleanLang(tag string) string {
	if l := normLang(tag); l != "" {
		return l
	}
	if langTag.MatchString(tag) {
		return tag
	}
	return ""
}

// systemLang is the Windows display language, or English.
func systemLang() string {
	k := syscall.NewLazyDLL("kernel32.dll")
	id, _, _ := k.NewProc("GetUserDefaultUILanguage").Call()
	buf := make([]uint16, 85)
	if n, _, _ := k.NewProc("LCIDToLocaleName").Call(id&0xffff, ptr(&buf[0]), 85, 0); n > 0 {
		if l := normLang(syscall.UTF16ToString(buf)); l != "" {
			return l
		}
	}
	return "en"
}

func tr(lang, key string) string {
	if s := tables[lang][key]; s != "" {
		return s
	}
	return tables["en"][key]
}
