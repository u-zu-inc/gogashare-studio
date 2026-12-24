//go:build !windows

package i18n

import "os"

// osUILanguage falls back to the POSIX locale environment variables
// on non-Windows platforms (used by tests and development builds).
func osUILanguage() string {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(env); v != "" {
			// e.g. ja_JP.UTF-8 -> ja-JP
			v = trimLocaleSuffix(v)
			if code := Normalize(v); code != "" {
				return code
			}
		}
	}
	return ""
}

func trimLocaleSuffix(v string) string {
	for i, r := range v {
		if r == '.' || r == '@' {
			return v[:i]
		}
	}
	return v
}
