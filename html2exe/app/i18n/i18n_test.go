package i18n

import (
	"regexp"
	"sort"
	"testing"
)

var placeholderRe = regexp.MustCompile(`%[#0\- +]*\d*(?:\.\d+)?[a-zA-Z%]`)

// Keys the later languages may leave to the English fallback.
var englishOK = regexp.MustCompile(`^(flag|usage)|Invalid$|^(npmFail|builderFail|goBuildFail|width|height)$`)

func placeholders(s string) []string {
	var out []string
	for _, m := range placeholderRe.FindAllString(s, -1) {
		if m != "%%" {
			out = append(out, m)
		}
	}
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Every language must define exactly the English key set, with no
// empty values and identical placeholders.
func TestLocalesComplete(t *testing.T) {
	if len(Langs) != 70 || len(locales) != 70 {
		t.Fatalf("expected 70 languages, got %d (%d tables)", len(Langs), len(locales))
	}
	en, ok := locales["en"]
	if !ok || len(en) == 0 {
		t.Fatal("english locale missing")
	}
	for _, lang := range Langs {
		table, ok := locales[lang.Code]
		if !ok {
			t.Errorf("%s: locale table missing", lang.Code)
			continue
		}
		for key, enVal := range en {
			val, ok := table[key]
			if !ok && englishOK.MatchString(key) {
				continue // command-line help stays in English
			}
			if !ok {
				t.Errorf("%s: missing key %s", lang.Code, key)
				continue
			}
			if val == "" {
				t.Errorf("%s: empty value for %s", lang.Code, key)
			}
			if got, want := placeholders(val), placeholders(enVal); !equalStrings(got, want) {
				t.Errorf("%s: key %s placeholders %v, english %v", lang.Code, key, got, want)
			}
		}
		for key := range table {
			if _, ok := en[key]; !ok {
				t.Errorf("%s: extra key %s not in english", lang.Code, key)
			}
		}
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"ja": "ja", "JA": "ja", "en-US": "en", "zh": "zh-Hans",
		"zh-CN": "zh-Hans", "zh_TW": "zh-Hant", "zh-HK": "zh-Hant",
		"pt-BR": "pt", "es-419": "es", "ko-KR": "ko", "ar-EG": "ar",
		"hi-IN": "hi", "zh-Hant-TW": "zh-Hant", "nn-NO": "nb", "no": "nb",
		"sr-Latn-RS": "sr", "fil-PH": "fil", "iw": "he", "fi": "fi", "xx": "", "": "", "  fr  ": "fr",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTFallback(t *testing.T) {
	SetLang("xx")
	if Current() != "en" {
		t.Fatalf("unsupported language should fall back to en, got %s", Current())
	}
	if T("noSuchKey") != "noSuchKey" {
		t.Fatal("missing key should return the key itself")
	}
	SetLang("ja")
	if T("buildBtn") == TIn("en", "buildBtn") {
		t.Fatal("ja buildBtn should differ from en")
	}
}
