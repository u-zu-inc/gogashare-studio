package main

// Where files go when Studio was put on the PC by its installer (studio/setup).
// The zip stays portable: everything is next to the program. An installed
// program lives in a folder people do not look into, so it names two places:
//
//   - finished games: %USERPROFILE%\Html2Exe, which the uninstaller leaves alone
//   - downloaded build tools: %LOCALAPPDATA%\GogashareStudio\Tools, which it removes

import (
	"os"
	"path/filepath"
)

// installed tells the two apart: only the installer puts uninstall.exe there.
var installed = func() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(filepath.Dir(exe), "uninstall.exe"))
	return err == nil
}()

func installedGames() string { return filepath.Join(os.Getenv("USERPROFILE"), "Html2Exe") }

// componentEnv is what html2exe-cli.exe is started with; nil means unchanged.
// A variable the user has set wins.
func componentEnv() []string {
	if !installed {
		return nil
	}
	env := os.Environ()
	for _, v := range [][2]string{
		{"HTML2EXE_OUT", installedGames()},
		{"HTML2EXE_HOME", filepath.Join(os.Getenv("LOCALAPPDATA"), "GogashareStudio", "Tools")},
	} {
		if os.Getenv(v[0]) == "" {
			env = append(env, v[0]+"="+v[1])
		}
	}
	return env
}
