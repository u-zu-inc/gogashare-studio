package main

import (
	"os"
	"regexp"
	"testing"
)

func TestStringsComplete(t *testing.T) {
	if len(langs) != 70 || len(tables) != 70 {
		t.Fatal("70 languages expected")
	}
	for _, l := range langs {
		for k := range tables["en"] {
			if tables[l.Code][k] == "" {
				t.Errorf("%s: %s missing", l.Code, k)
			}
		}
	}
	for in, want := range map[string]string{"ja-JP": "ja", "zh-TW": "zh-Hant", "zh-Hant-HK": "zh-Hant", "zh-CN": "zh-Hans", "pt-BR": "pt", "sv-SE": "sv", "nn-NO": "nb", "sr-Latn-RS": "sr", "fil-PH": "fil", "cy-GB": "", "": ""} {
		if got := normLang(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

// Studio and Html2Exe must offer the same languages in the same order.
func TestLangsMatchHtml2Exe(t *testing.T) {
	src, err := os.ReadFile("../html2exe/app/i18n/locales.go")
	if err != nil {
		t.Skip(err)
	}
	m := regexp.MustCompile(`(?m)^\t\{"([\w-]+)", "(.*?)"\},`).FindAllStringSubmatch(string(src), -1)
	if len(m) != len(langs) {
		t.Fatalf("Html2Exe has %d languages, Studio %d", len(m), len(langs))
	}
	for i, l := range langs {
		if l.Code != m[i][1] || l.Name != m[i][2] {
			t.Errorf("%d: %v, Html2Exe has %v", i, l, m[i][1:])
		}
	}
}
