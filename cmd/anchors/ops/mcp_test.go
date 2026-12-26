// @anchors
//   code: MATSM
//   ref: MCSPM

package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

// every names every group, so a test sees every tool.
var every = []string{"find", "work", "units", "progress", "review"}

// serveLines sends the lines to the server and answers the decoded messages: the responses
// in the order of their ids, then the notifications in the order they came.
func serveLines(t *testing.T, s *mcpServer, in io.Reader) ([]map[string]any, []map[string]any) {
	t.Helper()
	var out bytes.Buffer
	if err := s.serve(in, &out); err != nil {
		t.Fatal(err)
	}
	var resp, notes []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("an answer that is not JSON: %q", l)
		}
		if _, ok := m["id"]; ok {
			resp = append(resp, m)
		} else {
			notes = append(notes, m)
		}
	}
	id := func(m map[string]any) float64 { f, _ := m["id"].(float64); return f }
	sort.SliceStable(resp, func(i, j int) bool { return id(resp[i]) < id(resp[j]) })
	return resp, notes
}

// session sends the lines to a server of every tool whose runner records each command line.
func session(t *testing.T, fail bool, lines ...string) ([]map[string]any, [][]string) {
	t.Helper()
	var ran [][]string
	var mu sync.Mutex
	s := &mcpServer{tools: toolsFor(every), run: func(_ context.Context, argv []string, _ func(string)) (string, error) {
		mu.Lock()
		ran = append(ran, argv)
		mu.Unlock()
		if fail {
			return "partial", errors.New("exit status 1")
		}
		return `{"ok":true}`, nil
	}}
	got, _ := serveLines(t, s, strings.NewReader(strings.Join(lines, "\n")+"\n"))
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
	ins := r["instructions"].(string)
	if r["protocolVersion"] != "2024-11-05" || r["capabilities"].(map[string]any)["tools"] == nil ||
		r["serverInfo"].(map[string]any)["name"] != "anchors" || !strings.Contains(ins, "- where: before grep or Read") {
		t.Errorf("initialize: %v", r)
	}
	for _, tool := range toolsFor(every) {
		if !strings.Contains(ins, "- "+tool.Name+": ") {
			t.Errorf("the instructions say when to call %s:\n%s", tool.Name, ins)
		}
	}
}

func TestMCP_tools(t *testing.T) {
	t.Run("MCSPM-B02: The tools are listed with their schemas", func(t *testing.T) {})
	got, _ := session(t, false, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools := got[0]["result"].(map[string]any)["tools"].([]any)
	want := map[string]string{"where": "code", "query": "", "refs": "symbol", "unit_show": "target", "check": "", "test_changed": "", "close": "message",
		"rule_add": "unit", "unit_move": "unit", "unit_rename": "unit", "progress": "action", "ready": "", "judge_pending": "", "judge": ""}
	if len(tools) != len(want) {
		t.Fatalf("tools: %v", tools)
	}
	for _, x := range tools {
		tool := x.(map[string]any)
		schema := tool["inputSchema"].(map[string]any)
		req := schema["required"].([]any)
		w, known := want[tool["name"].(string)]
		d := tool["description"].(string)
		if !known || (w == "") != (len(req) == 0) || (w != "" && req[0] != w) || len(d) > 130 || strings.Count(d, ". ") > 0 {
			t.Errorf("one sentence, the required arguments: %v", tool)
		}
		if a, ok := schema["properties"].(map[string]any)["action"].(map[string]any); ok && len(a["enum"].([]any)) != 7 {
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
	calls := []string{
		`"where","arguments":{"code":"LOGIN-B01"}`,
		`"refs","arguments":{"symbol":"Check","context":1}`,
		`"unit_show","arguments":{"target":"src/a.go"}`,
		`"where","arguments":{}`,
		`"check","arguments":{"files":["a.go"," ","b.go"],"gate":"code-conforms"}`,
		`"check","arguments":{}`,
		`"test_changed","arguments":{"files":"a.go"}`,
		`"close","arguments":{"message":"fix: x","dry_run":true}`,
		`"progress","arguments":{"action":"show","id":"CHKOP"}`,
		`"progress","arguments":{"action":"done","id":"CHKOP-K04"}`,
		`"progress","arguments":{"action":"done","id":"CHKOP-K05","spent":2.5}`,
		`"progress","arguments":{"action":"tree"}`,
		`"progress","arguments":{"action":"missing"}`,
		`"progress","arguments":{"action":"start"}`,
		`"ready","arguments":{"target":"main","only_blocking":true}`,
		`"judge_pending","arguments":{}`,
		`"judge","arguments":{"target":"src/a.go","gate":"spec-clear","verdict":"fail","reason":"line one\nline \"two\""}`,
		`"judge","arguments":{"target":"src/a.go","gate":"spec-clear"}`,
	}
	var lines []string
	for i, c := range calls {
		lines = append(lines, `{"jsonrpc":"2.0","id":`+fmt.Sprint(i)+`,"method":"tools/call","params":{"name":`+c+`}}`)
	}
	got, ran := session(t, false, lines...)
	var joined []string
	for _, a := range ran {
		joined = append(joined, strings.Join(a, " "))
	}
	sort.Strings(joined)
	want := []string{"where LOGIN-B01 --json", "refs Check --json --context 1", "unit show src/a.go --json",
		"check --changed a.go b.go --gate code-conforms", "check --changed", "test --changed a.go --json", "close -m fix: x --dry-run",
		"progress show CHKOP --json", "progress done CHKOP-K04", "progress done CHKOP-K05 --spent 2.5", "progress --json", "progress missing --json", "ready main --only-blocking", "judge --pending",
		"judge src/a.go --gate spec-clear --verdict fail --reason line one\nline \"two\""}
	sort.Strings(want)
	if strings.Join(joined, "|") != strings.Join(want, "|") {
		t.Errorf("the command lines:\n%q\nwant\n%q", joined, want)
	}
	res := got[0]["result"].(map[string]any)
	if res["isError"] != false || res["content"].([]any)[0].(map[string]any)["text"] != `{"ok":true}` {
		t.Errorf("the output as text: %v", res)
	}
	for _, i := range []int{3, 13, 17} {
		if r := got[i]["result"].(map[string]any); r["isError"] != true {
			t.Errorf("call %d runs nothing and is a tool error: %v", i, r)
		}
	}
	if text := got[3]["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string); !strings.Contains(text, `"code"`) {
		t.Errorf("the missing argument is named: %s", text)
	}
	got, _ = session(t, true, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"where","arguments":{"code":"X"}}}`)
	res = got[0]["result"].(map[string]any)
	if text := res["content"].([]any)[0].(map[string]any)["text"].(string); res["isError"] != true || !strings.Contains(text, "partial") || !strings.Contains(text, "exit status 1") {
		t.Errorf("a failing command is an error with its output: %v", res)
	}
}

func TestMCP_toolsets(t *testing.T) {
	t.Run("MCSPM-B05: The project offers its groups of tools", func(t *testing.T) {})
	names := func(ts []mcpTool) string {
		var out []string
		for _, x := range ts {
			out = append(out, x.Name)
		}
		return strings.Join(out, ",")
	}
	root := t.TempDir()
	var stderr bytes.Buffer
	sets, err := offeredToolsets(root, nil, &stderr)
	if err != nil || names(toolsFor(sets)) != "where,query,refs,unit_show,test_changed,check,close" {
		t.Errorf("no anchors.yaml: the default groups: %v %s", err, names(toolsFor(sets)))
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 2\nmcp:\n  toolsets: [find, review]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sets, _ = offeredToolsets(root, nil, &stderr)
	if names(toolsFor(sets)) != "where,query,refs,unit_show,ready,judge_pending,judge" {
		t.Errorf("the project's groups: %s", names(toolsFor(sets)))
	}
	sets, _ = offeredToolsets(root, []string{"units"}, &stderr)
	if names(toolsFor(sets)) != "rule_add,unit_move,unit_rename" {
		t.Errorf("the flag takes the project's place: %s", names(toolsFor(sets)))
	}
	if _, err := offeredToolsets(root, []string{"nope"}, &stderr); err == nil || !strings.Contains(err.Error(), "find, work, units, progress, review") {
		t.Errorf("an unknown group is refused, naming the groups: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 2\nmcp:\n  toolsets: [nope]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sets, _ = offeredToolsets(root, nil, &stderr)
	if names(toolsFor(sets)) != "where,query,refs,unit_show,test_changed,check,close" || !strings.Contains(stderr.String(), "offering the default groups") {
		t.Errorf("an anchors.yaml that does not load: the default, said: %s / %s", names(toolsFor(sets)), stderr.String())
	}
	s := &mcpServer{tools: toolsFor([]string{"find"})}
	if strings.Contains(s.instructions(), "close") {
		t.Errorf("the instructions name only the tools offered:\n%s", s.instructions())
	}
}

func TestMCP_guides(t *testing.T) {
	t.Run("MCSPM-B06: The guides are resources", func(t *testing.T) {})
	root := &cobra.Command{Use: "anchors"}
	guide := &cobra.Command{Use: "guide"}
	guide.AddCommand(&cobra.Command{Use: "waivers", Short: "sparing a gate on the record", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(guide)
	var ran [][]string
	s := &mcpServer{tools: toolsFor([]string{"find"}), guides: guidesOf(root), run: func(_ context.Context, argv []string, _ func(string)) (string, error) {
		ran = append(ran, argv)
		return "# Waivers", nil
	}}
	got, _ := serveLines(t, s, strings.NewReader(strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":2,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"anchors://guide/waivers"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"anchors://guide/../../etc"}}`,
	}, "\n")+"\n"))
	if got[0]["result"].(map[string]any)["capabilities"].(map[string]any)["resources"] == nil || !strings.Contains(got[0]["result"].(map[string]any)["instructions"].(string), "anchors://guide/<topic>") {
		t.Errorf("the resources capability, said in the instructions: %v", got[0])
	}
	list := got[1]["result"].(map[string]any)["resources"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["uri"] != "anchors://guide" || list[1].(map[string]any)["description"] != "sparing a gate on the record" {
		t.Errorf("the playbook and each guide: %v", list)
	}
	c := got[2]["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)
	if c["text"] != "# Waivers" || len(ran) != 1 || strings.Join(ran[0], " ") != "guide waivers" {
		t.Errorf("a read runs the guide: %v %v", c, ran)
	}
	if e, ok := got[3]["error"].(map[string]any); !ok || e["code"] != float64(-32002) || len(ran) != 1 {
		t.Errorf("an unknown resource runs nothing: %v", got[3])
	}
}

func TestMCP_progressAndCancel(t *testing.T) {
	t.Run("MCSPM-B07: A long tool reports progress and stops when cancelled", func(t *testing.T) {})
	release := make(chan struct{})
	s := &mcpServer{tools: toolsFor(every), run: func(ctx context.Context, argv []string, progress func(string)) (string, error) {
		if argv[0] == "where" {
			if progress != nil {
				t.Error("a short tool reports no progress")
			}
			return "{}", nil
		}
		if progress != nil {
			progress("· running unit")
			progress("· too soon, dropped")
		}
		if argv[0] == "check" {
			close(release)
			<-ctx.Done()
			return "half", ctx.Err()
		}
		return `{"ok":true}`, nil
	}, every: time.Hour}
	pr, pw := io.Pipe()
	go func() {
		w := func(l string) { _, _ = pw.Write([]byte(l + "\n")) }
		w(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"test_changed","arguments":{},"_meta":{"progressToken":"tok"}}}`)
		w(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"where","arguments":{"code":"X"},"_meta":{"progressToken":"t2"}}}`)
		w(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"check","arguments":{}}}`)
		<-release
		w(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":3,"reason":"user"}}`)
		_ = pw.Close()
	}()
	got, notes := serveLines(t, s, pr)
	if len(notes) != 1 || notes[0]["method"] != "notifications/progress" {
		t.Fatalf("one progress notification, the second line too soon: %v", notes)
	}
	if p := notes[0]["params"].(map[string]any); p["progressToken"] != "tok" || p["progress"] != float64(1) || p["message"] != "· running unit" {
		t.Errorf("the progress names the token and the line: %v", p)
	}
	if got[0]["result"].(map[string]any)["isError"] != false {
		t.Errorf("the long call answers: %v", got[0])
	}
	r := got[2]["result"].(map[string]any)
	if text := r["content"].([]any)[0].(map[string]any)["text"].(string); r["isError"] != true || !strings.Contains(text, "cancelled: anchors check --changed was stopped") {
		t.Errorf("a cancelled call says it was stopped: %v", r)
	}
}

func TestMCP_badMessages(t *testing.T) {
	t.Run("MCSPM-E01: Bad messages are answered and the server goes on", func(t *testing.T) {})
	s := &mcpServer{tools: toolsFor(every), run: func(context.Context, []string, func(string)) (string, error) { return "", nil }}
	got, _ := serveLines(t, s, strings.NewReader(strings.Join([]string{`not json`,
		`{"jsonrpc":"2.0","id":1,"method":"nope"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`}, "\n")+"\n"))
	if len(got) != 4 {
		t.Fatalf("each answered: %v", got)
	}
	// the parse error has a null id and sorts first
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
	c.SetArgs([]string{"--list", "--root", t.TempDir()})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"✓ where ", "  judge ", "✓ offered here (find, work)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out.String())
		}
	}
}

func TestMCP_judgeVerdicts(t *testing.T) {
	t.Run("MCSPM-B08: Many verdicts in one judge call", func(t *testing.T) {})
	var ran [][]string
	var input string
	s := &mcpServer{tools: toolsFor(every), run: func(_ context.Context, argv []string, _ func(string)) (string, error) {
		ran = append(ran, argv)
		if b, err := os.ReadFile(argv[len(argv)-1]); err == nil {
			input = string(b)
		}
		return "recorded", nil
	}}
	calls := []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"judge","arguments":{"verdicts":[{"target":"src/a.go","gate":"g","verdict":"pass"},{"target":"src/b.go","gate":"g","verdict":"fail","reason":"l1\nl2"}]}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"judge","arguments":{"verdicts":[]}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"judge","arguments":{"gate":"g","verdicts":[{"target":"src/a.go","gate":"g","verdict":"pass"}]}}}`,
	}
	got, _ := serveLines(t, s, strings.NewReader(strings.Join(calls, "\n")+"\n"))
	if len(ran) != 1 || strings.Join(ran[0][:2], " ") != "judge --from-file" {
		t.Fatalf("one batch run, through --from-file: %q", ran)
	}
	lines := strings.Split(strings.TrimSpace(input), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"target":"src/a.go"`) || !strings.Contains(lines[1], `"reason":"l1\nl2"`) {
		t.Errorf("each verdict one JSON line of the file: %q", input)
	}
	if _, err := os.Stat(ran[0][2]); !os.IsNotExist(err) {
		t.Errorf("the input file is removed after the run: %v", err)
	}
	for _, i := range []int{1, 2} {
		if r := got[i]["result"].(map[string]any); r["isError"] != true {
			t.Errorf("call %d runs nothing and is a tool error: %v", i+1, r)
		}
	}
}

func TestMCP_filesTools(t *testing.T) {
	t.Run("MCSPM-B09: The files tools run read, write and edit, and pass their result on as it is", func(t *testing.T) {})
	var mu sync.Mutex
	ran := map[string][]string{} // the calls run at once: each by its command
	input := map[string]string{}
	s := &mcpServer{tools: toolsFor([]string{"files"}), run: func(_ context.Context, argv []string, _ func(string)) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		ran[argv[0]] = argv
		if b, err := os.ReadFile(argv[len(argv)-1]); err == nil {
			input[argv[0]] = string(b)
		}
		if argv[0] == "edit" {
			return `{"content":[{"type":"text","text":"✗ conflict"}],"structuredContent":{"protocol":"anchors.edit/v1","results":[{"path":"a.go","outcome":"conflict"}]},"isError":true}`, errors.New("exit status 1")
		}
		return `{"content":[{"type":"text","text":"ok"}],"structuredContent":{"protocol":"anchors.read/v1"},"isError":false}`, nil
	}}
	calls := []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read","arguments":{"file":"a.go","offset":3,"limit":2,"hash_only":true}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"edit","arguments":{"file":"a.go","hash":"h1","edits":[{"old_text":"x","new_text":"y"}]}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"edit","arguments":{"file":"a.go","files":["b.go"],"edits":[{"old_text":"x","new_text":"y"}]}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"write","arguments":{"file":"n.go","content":"package n"}}}`,
	}
	got, _ := serveLines(t, s, strings.NewReader(strings.Join(calls, "\n")+"\n"))
	if len(ran) != 3 {
		t.Fatalf("three runs (file and files together run nothing): %q", ran)
	}
	if strings.Join(ran["read"], " ") != "read a.go --json --offset 3 --limit 2 --hash-only" {
		t.Errorf("read: %q", ran["read"])
	}
	if strings.Join(ran["edit"][:5], " ") != "edit --file a.go --json --request-file" || !strings.Contains(input["edit"], `"hashes":{"a.go":"h1"}`) {
		t.Errorf("edit names its file on the command line: %q %s", ran["edit"], input["edit"])
	}
	r := got[1]["result"].(map[string]any)
	if r["isError"] != true || r["structuredContent"].(map[string]any)["protocol"] != "anchors.edit/v1" {
		t.Errorf("a refused edit keeps its structured result: %v", r)
	}
	if got[2]["result"].(map[string]any)["isError"] != true {
		t.Error("file and files together is an error")
	}
	if w := ran["write"]; len(w) < 4 || strings.Join(w[:4], " ") != "write n.go --json --content-file" || input["write"] != "package n" {
		t.Errorf("write passes its content through a file: %q %q", w, input["write"])
	}
}
