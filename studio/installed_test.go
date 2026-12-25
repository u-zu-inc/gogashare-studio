package main

import (
	"strings"
	"testing"
)

func TestInstalledPaths(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\u\AppData\Local`)
	t.Setenv("USERPROFILE", `C:\u`)
	t.Setenv("HTML2EXE_OUT", "")
	t.Setenv("HTML2EXE_HOME", "")
	if installed || componentEnv() != nil {
		t.Fatal("the portable version must not change anything")
	}
	defer func() { installed = false }()
	installed = true
	env := strings.Join(componentEnv(), "\n") + "\n"
	for _, want := range []string{`HTML2EXE_OUT=C:\u\Html2Exe`, `HTML2EXE_HOME=C:\u\AppData\Local\GogashareStudio\Tools`} {
		if !strings.Contains(env, "\n"+want+"\n") {
			t.Error("missing", want)
		}
	}
	t.Setenv("HTML2EXE_OUT", `D:\games`)
	if strings.Contains(strings.Join(componentEnv(), "\n"), `HTML2EXE_OUT=C:\u`) {
		t.Error("the user's own HTML2EXE_OUT must win")
	}
}
