//go:build cli

package main

// gogashare-studio-cli: Studio for scripts and AI agents.
//
//	gogashare-studio-cli version [-json]
//	gogashare-studio-cli analyze <game> [-json]
//	gogashare-studio-cli build <game> [-mode full|steam|lite] [Html2Exe options] [-json]
//	gogashare-studio-cli icons [-json]
//	gogashare-studio-cli mcp
//
// Exit codes: 0 ok, 1 failed, 2 wrong command line, 3 Html2Exe component missing.
// Everything here stays on this PC. Nothing publishes, posts or sends; such
// actions need a person's approval and are deliberately not offered.

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const usage = `Gogashare Studio CLI

  gogashare-studio-cli version [-json]
  gogashare-studio-cli analyze <folder|.html|.zip> [-json]
  gogashare-studio-cli build <folder|.html|.zip> [-mode full|steam|lite] [-json]
        [-name T] [-entry page.html] [-width N] [-height N] [-out folder]
        [-display auto|scroll|fit] [-window window|maximized|fullscreen]
        [-icon default|preset:1-12|file] [-lang code] [-quiet] [-no-analyze]
  gogashare-studio-cli icons [-json]
  gogashare-studio-cli mcp        MCP server on stdin/stdout

Exit codes: 0 ok, 1 failed, 2 wrong command line, 3 Html2Exe component missing.
Nothing here publishes or sends anything.`

func main() { os.Exit(run(os.Args[1:])) }

func has(args []string, f string) bool {
	for _, a := range args {
		if a == "-"+f || a == "--"+f || strings.HasPrefix(a, "-"+f+"=") || strings.HasPrefix(a, "--"+f+"=") {
			return true
		}
	}
	return false
}

func fail(jsonOut bool, code int, msg string) int {
	if jsonOut {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
		fmt.Println(string(b))
	} else {
		fmt.Fprintln(os.Stderr, "error:", msg)
	}
	return code
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	cmd, jsonOut := args[0], has(args, "json")
	switch cmd {
	case "help", "-h", "-help", "--help":
		fmt.Println(usage)
		return 0
	case "version":
		h := componentVersion()
		if jsonOut {
			b, _ := json.Marshal(map[string]any{"ok": true, "name": "Gogashare Studio", "version": version, "html2exe": h})
			fmt.Println(string(b))
		} else {
			fmt.Printf("Gogashare Studio %s (Html2Exe %s)\n", version, orDash(h))
		}
		return 0
	case "analyze", "build", "icons":
		pass := append([]string{}, args...)
		if cmd == "build" && !has(args, "mode") {
			pass = append(pass, "-mode", "full") // same default as the window
		}
		quiet := has(args, "quiet")
		out, code, err := runComponent(func(s string) {
			if !quiet {
				fmt.Fprintln(os.Stderr, s)
			}
		}, pass...)
		if err != nil {
			if code == 3 || jsonOut || len(out) == 0 {
				return fail(jsonOut, code, err.Error())
			}
			return code
		}
		os.Stdout.Write(out)
		return 0
	case "mcp":
		return serveMCP(os.Stdin, os.Stdout)
	}
	return fail(jsonOut, 2, "unknown command: "+cmd)
}

func orDash(s string) string {
	if s == "" {
		return "missing"
	}
	return s
}
