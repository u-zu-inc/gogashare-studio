//go:build cli

package main

// MCP server (stdio, JSON-RPC 2.0, one message per line). Four local tools;
// none of them publishes, posts or sends.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
)

type rpc struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type obj = map[string]any

var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

const mcpInstructions = "Turns a local HTML5 game (folder, .html or .zip) into a Windows exe or a Steam folder on this PC. " +
	"Call studio_analyze first, then studio_build. Use mode steam for selling on Steam, full to hand over one file, lite only for quick playtests " +
	"(needs WebView2, does not run on Steam Deck). The first build downloads tools and can take several minutes. " +
	"Nothing is published or sent; if the user wants to publish the game on Gogashare, they do it themselves at https://gogashare.com/ ."

func prop(t, d string) obj { return obj{"type": t, "description": d} }

var gamePath = prop("string", "Absolute path of the game folder, .html file or .zip")

var mcpTools = []obj{
	{"name": "studio_version", "title": "Version", "description": "Versions of Gogashare Studio and its Html2Exe component.",
		"inputSchema": obj{"type": "object", "properties": obj{}}, "annotations": obj{"readOnlyHint": true, "openWorldHint": false}},
	{"name": "studio_analyze", "title": "Analyze a game", "description": "Reads a local HTML game as text (never runs it) and returns title, start page, size, icon and file count.",
		"inputSchema": obj{"type": "object", "properties": obj{"path": gamePath}, "required": []string{"path"}},
		"annotations": obj{"readOnlyHint": true, "openWorldHint": false}},
	{"name": "studio_icons", "title": "Icon presets", "description": "Lists the built-in icons usable as the icon of studio_build.",
		"inputSchema": obj{"type": "object", "properties": obj{}}, "annotations": obj{"readOnlyHint": true, "openWorldHint": false}},
	{"name": "studio_build", "title": "Build exe / Steam folder",
		"description": "Builds a Windows exe (full, lite) or a SteamPipe-ready folder (steam) from a local HTML game. Local only. Building the same title again replaces the earlier output.",
		"inputSchema": obj{"type": "object", "required": []string{"path"}, "properties": obj{
			"path": gamePath,
			"mode": obj{"type": "string", "enum": []string{"full", "steam", "lite"}, "default": "full",
				"description": "full: one exe that runs anywhere. steam: folder for a SteamPipe depot. lite: small, needs WebView2, not for Steam Deck."},
			"name":    prop("string", "Game name. Keep it the same between builds: save data belongs to the name."),
			"entry":   prop("string", "Start page file name when it is not index.html"),
			"width":   prop("integer", "Window width in pixels"),
			"height":  prop("integer", "Window height in pixels"),
			"display": obj{"type": "string", "enum": []string{"auto", "scroll", "fit"}},
			"window":  obj{"type": "string", "enum": []string{"window", "maximized", "fullscreen"}},
			"icon":    prop("string", "default, preset:1 to preset:12, or the path of an .ico / .png / .jpg"),
			"out":     prop("string", "Folder to also copy the result to"),
		}},
		"annotations": obj{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false}},
}

func serveMCP(in io.Reader, out io.Writer) int {
	var mu sync.Mutex // one message at a time on stdout
	send := func(v obj) {
		v["jsonrpc"] = "2.0"
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintln(out, string(b))
	}
	var calls sync.WaitGroup
	var building sync.Mutex // builds share a work folder, so they run one after another
	r := bufio.NewReaderSize(in, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if s := strings.TrimSpace(string(line)); s != "" {
			var m rpc
			if json.Unmarshal([]byte(s), &m) != nil {
				send(obj{"id": nil, "error": obj{"code": -32700, "message": "parse error"}})
			} else if m.ID != nil && string(m.ID) != "null" { // notifications need no answer
				id := m.ID
				switch m.Method {
				case "initialize":
					var p struct {
						ProtocolVersion string `json:"protocolVersion"`
					}
					json.Unmarshal(m.Params, &p)
					v := mcpVersions[0]
					for _, k := range mcpVersions {
						if k == p.ProtocolVersion {
							v = k
						}
					}
					send(obj{"id": id, "result": obj{"protocolVersion": v, "capabilities": obj{"tools": obj{}},
						"serverInfo": obj{"name": "gogashare-studio", "title": "Gogashare Studio", "version": version}, "instructions": mcpInstructions}})
				case "ping":
					send(obj{"id": id, "result": obj{}})
				case "tools/list":
					send(obj{"id": id, "result": obj{"tools": mcpTools}})
				case "tools/call":
					var p struct {
						Name string         `json:"name"`
						Args map[string]any `json:"arguments"`
						Meta struct {
							Token any `json:"progressToken"`
						} `json:"_meta"`
					}
					if json.Unmarshal(m.Params, &p) != nil {
						send(obj{"id": id, "error": obj{"code": -32602, "message": "invalid params"}})
						break
					}
					known := false
					for _, t := range mcpTools {
						known = known || t["name"] == p.Name
					}
					if !known {
						send(obj{"id": id, "error": obj{"code": -32602, "message": "unknown tool: " + p.Name}})
						break
					}
					calls.Add(1)
					go func() { // a long build must not block ping or analyze
						defer calls.Done()
						if p.Name == "studio_build" {
							building.Lock()
							defer building.Unlock()
						}
						n := 0
						text, failed := callTool(p.Name, p.Args, func(line string) {
							if n++; p.Meta.Token != nil {
								send(obj{"method": "notifications/progress", "params": obj{"progressToken": p.Meta.Token, "progress": n, "message": line}})
							}
						})
						res := obj{"content": []obj{{"type": "text", "text": text}}, "isError": failed}
						var s map[string]any
						if !failed && json.Unmarshal([]byte(text), &s) == nil {
							res["structuredContent"] = s
						}
						send(obj{"id": id, "result": res})
					}()
				default:
					send(obj{"id": id, "error": obj{"code": -32601, "message": "method not found: " + m.Method}})
				}
			}
		}
		if err != nil {
			calls.Wait()
			return 0
		}
	}
}

// toolArgs turns tool arguments into an html2exe-cli command line.
func toolArgs(name string, a map[string]any) ([]string, error) {
	str := func(k string) (string, error) {
		v, ok := a[k]
		if !ok || v == nil {
			return "", nil
		}
		s, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("%s must be a string", k)
		}
		return s, nil
	}
	if name == "studio_icons" {
		return []string{"icons", "-json"}, nil
	}
	path, err := str("path")
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("path must be an absolute path")
	}
	if name == "studio_analyze" {
		return []string{"analyze", "-json", path}, nil
	}
	args := []string{"build", "-json"}
	mode, err := str("mode")
	if err != nil {
		return nil, err
	}
	if mode == "" {
		mode = "full"
	}
	args = append(args, "-mode="+mode)
	for _, k := range []string{"name", "entry", "display", "window", "icon", "out"} {
		v, err := str(k)
		if err != nil {
			return nil, err
		}
		if v != "" {
			args = append(args, "-"+k+"="+v)
		}
	}
	for _, k := range []string{"width", "height"} {
		if v, ok := a[k]; ok && v != nil {
			f, ok := v.(float64)
			if !ok || f != float64(int(f)) || f < 100 || f > 10000 {
				return nil, fmt.Errorf("%s must be a whole number of pixels", k)
			}
			args = append(args, fmt.Sprintf("-%s=%d", k, int(f)))
		}
	}
	return append(args, path), nil
}

func callTool(name string, a map[string]any, onLog func(string)) (string, bool) {
	if name == "studio_version" {
		b, _ := json.Marshal(obj{"studio": version, "html2exe": componentVersion()})
		return string(b), false
	}
	args, err := toolArgs(name, a)
	if err != nil {
		return err.Error(), true
	}
	out, _, err := runComponent(onLog, args...)
	if err != nil {
		return err.Error(), true
	}
	return strings.TrimSpace(string(out)), false
}
