//go:build !uninstaller

package main

import _ "embed"

// payload.zip holds the files of the Studio zip and uninstall.exe.
// tools/build_release.py makes it just before this program is built.
//
//go:embed payload.zip
var payload []byte
