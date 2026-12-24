package i18n

import "testing"

func TestLangFromLANGID(t *testing.T) {
	cases := map[uint16]string{
		0x0411: "ja", 0x0409: "en", 0x0804: "zh-Hans", 0x0404: "zh-Hant",
		0x0C04: "zh-Hant", 0x0412: "ko", 0x0C0A: "es", 0x0416: "pt",
		0x040C: "fr", 0x0407: "de", 0x0419: "ru", 0x0421: "id",
		0x042A: "vi", 0x041E: "th", 0x041F: "tr", 0x0401: "ar",
		0x0439: "hi", 0x041D: "sv", 0x0414: "nb", 0x0814: "nb",
		0x040D: "he", 0x0429: "fa", 0x048C: "fa", 0x0420: "ur",
		0x0846: "ur", 0x0446: "pa", 0x0464: "fil", 0x0C1A: "sr",
		0x042C: "az", 0x0443: "uz", 0x045E: "am", 0x0441: "sw",
		0x0452: "", // Welsh: unsupported
	}
	for id, want := range cases {
		if got := LangFromLANGID(id); got != want {
			t.Errorf("LangFromLANGID(%#04x) = %q, want %q", id, got, want)
		}
	}
}
