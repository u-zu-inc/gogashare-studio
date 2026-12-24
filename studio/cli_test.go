//go:build cli

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestToolArgs(t *testing.T) {
	a, err := toolArgs("studio_build", map[string]any{"path": `C:\g a`, "mode": "steam", "name": "-x & y", "width": 640.0})
	if err != nil || strings.Join(a, "|") != `build|-json|-mode=steam|-name=-x & y|-width=640|C:\g a` {
		t.Fatal(a, err)
	}
	for _, bad := range []map[string]any{{}, {"path": "rel"}, {"path": 3.0}, {"path": `C:\g`, "width": "9"}, {"path": `C:\g`, "height": 1.5}} {
		if _, err := toolArgs("studio_build", bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestMCP(t *testing.T) {
	in := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
not json
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":"p","method":"ping"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"studio_publish"}}
{"jsonrpc":"2.0","id":4,"method":"nope"}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"studio_analyze","arguments":{"path":"rel"}}}`
	var out bytes.Buffer
	serveMCP(strings.NewReader(in), &out)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 7 {
		t.Fatalf("%d answers:\n%s", len(lines), out.String())
	}
	for _, l := range lines {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) != nil || m["jsonrpc"] != "2.0" {
			t.Error("bad line", l)
		}
	}
	if !strings.Contains(lines[0], `"protocolVersion":"2024-11-05"`) || !strings.Contains(out.String(), "unknown tool") || !strings.Contains(out.String(), "absolute path") {
		t.Error(out.String())
	}
}
