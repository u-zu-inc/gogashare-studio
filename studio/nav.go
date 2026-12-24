package main

import (
	"net/url"
	"strings"
)

// Where a page that wants to open goes. The site views only ever show
// gogashare.com; everything else leaves the app or is refused.
type navAction int

const (
	navBlock    navAction = iota
	navAllow              // show it in the app
	navExternal           // open it in the default browser
	navSignIn             // Google / GitHub sign-in: explain the browser + code way
	navHome               // the site's old address: go to the present one
)

const homeURL = "https://gogashare.com/"
const inboxURL = "https://gogashare.com/dashboard.html"
const settingsURL = "https://gogashare.com/dashboard.html#settings"
const linkURL = "https://gogashare.com/link.html"

// translateURL + a language code: where people check the texts of the apps. It opens in the browser.
const translateURL = "https://gogashare.com/translate.html?lang="

func classifyURL(raw string) navAction {
	u, err := url.Parse(raw)
	if err != nil {
		return navBlock
	}
	host := strings.ToLower(u.Hostname())
	switch u.Scheme {
	case "https", "http":
		if u.User != nil || host == "" {
			return navBlock
		}
		if u.Port() == "" && (host == "gogashare.com" || strings.HasSuffix(host, ".gogashare.com")) {
			if u.Scheme == "http" {
				return navHome // never plain http inside the app
			}
			return navAllow
		}
		if host == "gogashare.u-zu.co.jp" {
			return navHome
		}
		if host == "accounts.google.com" || (host == "github.com" && strings.HasPrefix(u.Path, "/login")) {
			return navSignIn
		}
		return navExternal
	case "mailto":
		return navExternal
	}
	return navBlock
}

// currentAddress turns an address classified as navHome into today's address
// of the same page. The site's one-time check on its old domain (carryover)
// has nothing to carry over in this app, so the page that asked is shown again.
func currentAddress(raw, from string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return homeURL
	}
	if u.Path == "/carryover.html" {
		if classifyURL(from) == navAllow {
			return from
		}
		return homeURL
	}
	u.Scheme, u.Host = "https", "gogashare.com"
	return u.String()
}
