package main

import "testing"

func TestClassifyURL(t *testing.T) {
	for in, want := range map[string]navAction{
		"https://gogashare.com/": navAllow, "https://gogashare.com/ja/news/x/?a=1#b": navAllow, "https://www.gogashare.com/": navAllow,
		"https://GOGASHARE.com/": navAllow, "http://gogashare.com/": navHome, "https://gogashare.u-zu.co.jp/carryover.html#auto=1": navHome,
		"https://gogashare.com.evil.example/": navExternal, "https://evilgogashare.com/": navExternal, "https://gogashare.com@evil.example/": navBlock,
		"https://gogashare.com:8443/": navExternal, "https://accounts.google.com/o/oauth2/v2/auth?x": navSignIn, "https://github.com/login/oauth/authorize": navSignIn,
		"https://github.com/u-zu-inc": navExternal, "mailto:a@example.com": navExternal,
		"file:///C:/Windows/system32/calc.exe": navBlock, "javascript:alert(1)": navBlock, "ms-settings:": navBlock, "about:blank": navBlock,
		"data:text/html,x": navBlock, "https://": navBlock, "%zz": navBlock, "": navBlock, `\\server\share`: navBlock,
	} {
		if got := classifyURL(in); got != want {
			t.Errorf("%q = %d, want %d", in, got, want)
		}
	}
}

func TestCurrentAddress(t *testing.T) {
	link := "https://gogashare.com/link.html"
	for _, c := range [][3]string{
		{"http://gogashare.com/ja/?a=1#b", homeURL, "https://gogashare.com/ja/?a=1#b"},
		{"https://gogashare.u-zu.co.jp/news/x/", homeURL, "https://gogashare.com/news/x/"},
		{"https://gogashare.u-zu.co.jp/carryover.html#auto=1", link, link},
		{"https://gogashare.u-zu.co.jp/carryover.html#auto=1", "about:blank", homeURL},
	} {
		if got := currentAddress(c[0], c[1]); got != c[2] || classifyURL(got) != navAllow {
			t.Errorf("%v = %q", c, got)
		}
	}
}
