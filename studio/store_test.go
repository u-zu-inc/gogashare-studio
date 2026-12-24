package main

import (
	"strings"
	"testing"
)

func TestStorePaths(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\u\AppData\Local`)
	t.Setenv("APPDATA", `C:\u\AppData\Roaming`)
	t.Setenv("USERPROFILE", `C:\u`)
	if storeFamily != "" || componentEnv() != nil || appData("Local") != `C:\u\AppData\Local` || appData("Roaming") != `C:\u\AppData\Roaming` {
		t.Fatal("changed outside the Store version", storeFamily, appData("Local"), appData("Roaming"))
	}
	defer func() { storeFamily = "" }()
	storeFamily = "X.Studio_abc"
	env := strings.Join(componentEnv(), "\n") + "\n"
	for _, want := range []string{`LOCALAPPDATA=C:\u\AppData\Local\Packages\X.Studio_abc\LocalCache\Local`, `APPDATA=C:\u\AppData\Local\Packages\X.Studio_abc\LocalCache\Roaming`, `HTML2EXE_OUT=C:\u\Html2Exe`} {
		if !strings.Contains(env, "\n"+want+"\n") {
			t.Error("missing", want)
		}
	}
}
