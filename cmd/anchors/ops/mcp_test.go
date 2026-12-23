// @anchors
//   code: MATSM
//   ref: MCSPM

package ops

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// session sends the lines to a server whose runner records each command line, and answers
// the decoded responses.
func session(t *testing.T, fail bool, lines ...string) ([]map[string]any, [][]string) {
	t.Helper()
	var ran [][]string
	s := &mcpServer{tools: mcpTools(), run: func(argv []string) (string, error) {
		ran = append(ran, argv)
		if fail {
			return "partial", errors.New("exit status 1")
		}
		return `{"ok":true}`, nil
	}}
	var out bytes.Buffer
	if err := s.serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("an answer that is not JSON: %q", l)
		}
		got = append(got, m)
	}
	return got, ran
}

func TestMCP_initialize(t *testing.T) {
	t.Run("MCSPM-B01: initialize answers the server and its instructions", func(t *testing.T) {})
	got, _ := session(t, false,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`, ``,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if len(got) != 2 {
		t.Fatalf("one answer per request, none for the notification: %v", got)
	}
	r := got[0]["result"].(map[string]any)
	if r["protocolVersion"] != "2024-11-05" || r["capabilities"].(map[string]any)["tools"] == nil ||
		r["serverInfo"].(map[string]any)["name"] != "anchors" || !strings.Contains(r["instructions"].(string), "Before grep") {
		t.Errorf("initialize: %v", r)
	}
	got, _ = session(t, false, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if got[0]["result"].(map[string]any)["protocolVersion"] != "2025-06-18" {
		t.Errorf("the default version: %v", got[0])
	}
}

func TestMCP_tools(t *testing.T) {
	t.Run("MCSPM-B02: The tools are listed with their schemas", func(t *testing.T) {})
	got, _ := session(t, false, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := got[0]["result"].(map[string]any)["tools"].([]any)
	want := map[string]string{"where": "code", "refs": "symbol", "unit_show": "target", "check": "", "test_changed": "", "rule_add": "unit", "unit_move": "unit", "unit_rename": "unit", "progress": "action", "close": "message"}
	if len(tools) != len(want) {
		t.Fatalf("tools: %v", tools)
	}
	for _, x := range tools {
		tool := x.(map[string]any)
		schema := tool["inputSchema"].(map[string]any)
		req := schema["required"].([]any)
		w, known := want[tool["name"].(string)]
		if !known || (w == "") != (len(req) == 0) || (w != "" && req[0] != w) || !strings.Contains(tool["description"].(string), "INSTEAD of") {
			t.Errorf("%v", tool)
		}
		if a, ok := schema["properties"].(map[string]any)["action"].(map[string]any); ok && len(a["enum"].([]any)) != 5 {
			t.Errorf("an argument of few values lists them: %v", a)
		}
		if f, ok := schema["properties"].(map[string]any)["files"].(map[string]any); ok && f["items"] == nil {
			t.Errorf("an array names its items: %v", f)
		}
	}
}

func TestMCP_call(t *testing.T) {
	t.Run("MCSPM-B03: A call runs the command and answers its output", func(t *testing.T) {})
	t.Run("MCSPM-E02: A missing argument runs nothing", func(t *testing.T) {})
	got, ran := session(t, false,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"where","arguments":{"code":"LOGIN-B01"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"refs","arguments":{"symbol":"Check","context":1}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"unit_show","arguments":{"target":"src/a.go"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"where","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"check","arguments":{"files":["a.go"," ","b.go"],"gate":"code-conforms"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"check","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"test_changed","arguments":{"files":"a.go"}}}`,
		`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"close","arguments":{"message":"fix: x","dry_run":true}}}`,
		`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"progress","arguments":{"action":"show","id":"CHKOP"}}}`,
		`{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"progress","arguments":{"action":"done","id":"CHKOP-K04"}}}`,
		`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"progress","arguments":{"action":"start"}}}`)
	var lines []string
	for _, a := range ran {
		lines = append(lines, strings.Join(a, " "))
	}
	if strings.Join(lines, "|") != "where LOGIN-B01 --json|refs Check --json --context 1|unit show src/a.go --json|check --changed a.go b.go --gate code-conforms|check --changed|test --changed a.go --json|close -m fix: x --dry-run|progress show CHKOP --json|progress done CHKOP-K04" {
		t.Errorf("the command lines: %v", lines)
	}
	res := got[0]["result"].(map[string]any)
	if res["isError"] != false || res["content"].([]any)[0].(map[string]any)["text"] != `{"ok":true}` {
		t.Errorf("the output as text: %v", res)
	}
	miss := got[3]["result"].(map[string]any)
	if miss["isError"] != true || !strings.Contains(miss["content"].([]any)[0].(map[string]any)["text"].(string), `"code"`) {
		t.Errorf("a missing argument is a tool error: %v", miss)
	}
	if r := got[10]["result"].(map[string]any); r["isError"] != true {
		t.Errorf("start with no id runs nothing: %v", r)
	}
	got, _ = session(t, true, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"where","arguments":{"code":"X"}}}`)
	res = got[0]["result"].(map[string]any)
	if text := res["content"].([]any)[0].(map[string]any)["text"].(string); res["isError"] != true || !strings.Contains(text, "partial") || !strings.Contains(text, "exit status 1") {
		t.Errorf("a failing command is an error with its output: %v", res)
	}
}

func TestMCP_badMessages(t *testing.T) {
	t.Run("MCSPM-E01: Bad messages are answered and the server goes on", func(t *testing.T) {})
	got, _ := session(t, false, `not json`,
		`{"jsonrpc":"2.0","id":1,"method":"nope"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if len(got) != 4 {
		t.Fatalf("each answered: %v", got)
	}
	for i, code := range []float64{-32700, -32601, -32602} {
		if e, ok := got[i]["error"].(map[string]any); !ok || e["code"] != code {
			t.Errorf("answer %d: %v", i, got[i])
		}
	}
	if got[3]["result"] == nil {
		t.Error("the server went on")
	}
}

func TestMCP_list(t *testing.T) {
	t.Run("MCSPM-B04: --list prints the tools", func(t *testing.T) {})
	c := newMCPCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs([]string{"--list"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"where", "refs", "unit_show", "check", "test_changed", "rule_add", "unit_move", "unit_rename", "progress", "close"} {
		if !strings.Contains(out.String(), name+" ") {
			t.Errorf("%s not listed:\n%s", name, out.String())
		}
	}
}
