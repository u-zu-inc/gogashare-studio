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

// gamesDir is where finished games go in the installed and the Store version;
// "" means beside the program, as in the zip.
func gamesDir() string {
	if installed || storeFamily != "" {
		return filepath.Join(os.Getenv("USERPROFILE"), "Html2Exe")
	}
	return ""
}

// componentEnv is what html2exe-cli.exe is started with; nil means unchanged.
// A variable the user has set wins.
func componentEnv() []string {
	if gamesDir() == "" {
		return nil
	}
	env := os.Environ()
	if storeFamily != "" { // the last value of a name counts
		env = append(env, "LOCALAPPDATA="+appData("Local"), "APPDATA="+appData("Roaming"))
	}
	for _, v := range [][2]string{
		{"HTML2EXE_OUT", gamesDir()},
		{"HTML2EXE_HOME", filepath.Join(appData("Local"), "GogashareStudio", "Tools")},
	} {
		if os.Getenv(v[0]) == "" {
			env = append(env, v[0]+"="+v[1])
		}
	}
	return env
}
