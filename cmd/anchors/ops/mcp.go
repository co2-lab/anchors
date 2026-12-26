// @anchors
//   code: MCCMM
//   ref: MCSPM

package ops

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
)

// mcpTool is one tool the server offers: its group, what it answers in one sentence, when to
// reach for it, its arguments, and the anchors command line it runs.
type mcpTool struct {
	Name        string
	Toolset     string // the group a project offers or not (config.MCPToolsets)
	Description string // one sentence: what it answers
	When        string // when to call it instead of a search, a read or a chain of commands — said once, in the instructions
	Long        bool   // runs long enough to report progress and be cancelled
	Params      []mcpParam
	Argv        func(args map[string]any) ([]string, error)
	// Raw: the command, run with --json, prints the tool's result itself (content,
	// structuredContent, isError), passed on as it is — refused or not.
	Raw bool
	// Input, when it gives bytes, is written to a temporary file whose path ends the command
	// line, removed after the run: what is too long or too structured for an argument (a list
	// of verdicts, each with a report).
	Input func(args map[string]any) ([]byte, error)
}

type mcpParam struct {
	Name, Type, Description string
	Required                bool
	Enum                    []string       // the values it takes, when they are few
	Items                   map[string]any // an array's item schema; strings when nil
}

// mcpGuide is one guide offered as a resource: read when wanted, weighing on no session before.
type mcpGuide struct{ Topic, About string }

func guideURI(topic string) string {
	if topic == "" {
		return "anchors://guide"
	}
	return "anchors://guide/" + topic
}

// instructions are what the server tells the agent once, at the start: when each offered
// tool replaces a search, a read or a chain of commands, and where the guides are.
func (s *mcpServer) instructions() string {
	var b strings.Builder
	b.WriteString("Anchors knows this project's map: every unit (spec, feature, test, code), each rule's code, where it is written, the tests that prove it and when they last did. Its tools answer from it in one call:\n")
	for _, t := range s.tools {
		fmt.Fprintf(&b, "- %s: %s\n", t.Name, t.When)
	}
	if len(s.guides) > 0 {
		b.WriteString("The guides (how to write a spec, the gates and their ways out, waivers, codes…) are resources: read anchors://guide/<topic> when the question comes up.\n")
	}
	b.WriteString("Tools that run long report progress and stop when the call is cancelled.")
	return b.String()
}

// mcpTools are every tool of this version, each in its group.
func mcpTools() []mcpTool {
	str := func(args map[string]any, k string) string {
		v, _ := args[k].(string)
		return strings.TrimSpace(v)
	}
	need := func(args map[string]any, k string) (string, error) {
		v := str(args, k)
		if v == "" {
			return "", fmt.Errorf("the argument %q is required", k)
		}
		return v, nil
	}
	two := func(a map[string]any, k1, k2 string, argv func(x, y string) []string) ([]string, error) {
		x, err := need(a, k1)
		if err != nil {
			return nil, err
		}
		y, err := need(a, k2)
		return argv(x, y), err
	}
	files := mcpParam{Name: "files", Type: "array", Description: "the changed files (default: what the worktree changed)"}
	unit := mcpParam{Name: "unit", Type: "string", Description: "a file of the unit, or its code", Required: true}
	return []mcpTool{
		{
			Name: "where", Toolset: "find",
			Description: "Where a unit or rule code lives: its pieces, spec line, scenarios, tests, last proof and citers.",
			When:        "before grep or Read for a unit code (LOGIN) or a rule code (LOGIN-B01)",
			Params:      []mcpParam{{Name: "code", Type: "string", Description: "a unit code, a rule code, or a file of the map", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				c, err := need(a, "code")
				return []string{"where", c, "--json"}, err
			},
		},
		{
			Name: "query", Toolset: "find",
			Description: "Answers SQL over the map, the rules and proofs, the last check, issues, progress and grep() of files.",
			When:        "instead of a chain of greps and a script that joins or counts what they found",
			Params: []mcpParam{
				{Name: "name", Type: "string", Description: "a named query: unproven-rules, blocking-findings, open-tasks, grep… or the project's queries/<name>.sql"},
				{Name: "sql", Type: "string", Description: "a statement that reads (SELECT, WITH), when no name fits"},
				{Name: "params", Type: "object", Description: "the statement's :name parameters, as {name: value}"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				q := str(a, "name")
				if q == "" {
					q = str(a, "sql")
				}
				if q == "" {
					return nil, fmt.Errorf("give name or sql")
				}
				argv := []string{"query", q, "--json"}
				if ps, ok := a["params"].(map[string]any); ok {
					keys := make([]string, 0, len(ps))
					for k := range ps {
						keys = append(keys, k)
					}
					sort.Strings(keys)
					for _, k := range keys {
						argv = append(argv, "--param", fmt.Sprintf("%s=%v", k, ps[k]))
					}
				}
				return argv, nil
			},
		},
		{
			Name: "refs", Toolset: "find",
			Description: "Where a name the code defines is defined and used, with the lines around, the units and the tests to run.",
			When:        "before grep for a function, type or name the project defines (loose text stays grep's)",
			Params: []mcpParam{
				{Name: "symbol", Type: "string", Description: "the name, matched as a whole word", Required: true},
				{Name: "context", Type: "integer", Description: "lines kept on each side of a hit (default 2)"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				s, err := need(a, "symbol")
				argv := []string{"refs", s, "--json"}
				if c, ok := a["context"].(float64); ok {
					argv = append(argv, "--context", fmt.Sprint(int(c)))
				}
				return argv, err
			},
		},
		{
			Name: "unit_show", Toolset: "find",
			Description: "A unit's pieces, rules with their places and proofs, citers, and the last check's open findings.",
			When:        "before reading a unit's spec, feature, test and code to find your way",
			Params: []mcpParam{{Name: "target", Type: "string", Description: "a file of the unit, or its code", Required: true},
				{Name: "view", Type: "string", Description: "rules: each rule's code, proof state, spec and test lines cut short — fits inline; judge: each rule's spec line and its tests' lines, whole, for judging rule-test-coherent; empty: everything"}},
			Argv: func(a map[string]any) ([]string, error) {
				t, err := need(a, "target")
				argv := []string{"unit", "show", t, "--json"}
				if v, ok := a["view"].(string); ok && v != "" {
					argv = append(argv, "--view", v)
				}
				return argv, err
			},
		},
		{
			Name: "test_changed", Toolset: "work", Long: true,
			Description: "Runs the tests a change can break and records them in the map, answering anchors.test/v1.",
			When:        "after an edit, instead of impact, the test runner and `anchors ingest`",
			Params:      []mcpParam{files},
			Argv: func(a map[string]any) ([]string, error) {
				return append(append([]string{"test", "--changed"}, strs(a, "files")...), "--json"), nil
			},
		},
		{
			Name: "check", Toolset: "work", Long: true,
			Description: "Runs the gates over a change, answering what bars with its way out and a count of the rest.",
			When:        "after test_changed, instead of `anchors check` with a file list or reading .anchors/check-changed.txt",
			Params:      []mcpParam{files, {Name: "gate", Type: "string", Description: "only this gate, with all its findings"}},
			Argv: func(a map[string]any) ([]string, error) {
				argv := append([]string{"check", "--changed"}, strs(a, "files")...)
				if g := str(a, "gate"); g != "" {
					argv = append(argv, "--gate", g)
				}
				return argv, nil
			},
		},
		{
			Name: "close", Toolset: "work", Long: true,
			Description: "Commits what is staged: the message checked, the tests, the gates, the commit; stops at the first that fails.",
			When:        "to commit, after `git add` of the files you changed, instead of commit-msg, the tests, the check and `git commit` one by one",
			Params: []mcpParam{
				{Name: "message", Type: "string", Description: "the commit message, `type(scope): what changed` and its body", Required: true},
				{Name: "dry_run", Type: "boolean", Description: "say the steps, run none"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				m, err := need(a, "message")
				argv := []string{"close", "-m", m}
				if d, ok := a["dry_run"].(bool); ok && d {
					argv = append(argv, "--dry-run")
				}
				return argv, err
			},
		},
		{
			Name: "rule_add", Toolset: "units",
			Description: "Adds a rule to a unit under its next code: the spec row, the scenario and the test case.",
			When:        "instead of picking the next rule code by hand and editing three files",
			Params:      []mcpParam{unit, {Name: "rule", Type: "string", Description: "the rule, one line", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				return two(a, "unit", "rule", func(u, r string) []string { return []string{"rule", "add", u, r} })
			},
		},
		{
			Name: "unit_move", Toolset: "units",
			Description: "Moves every piece of a unit into a folder with git mv, answering the lines that still name an old path.",
			When:        "instead of moving a unit's files one by one",
			Params:      []mcpParam{unit, {Name: "folder", Type: "string", Description: "the folder, from the root", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				return two(a, "unit", "folder", func(u, f string) []string { return []string{"unit", "move", u, f} })
			},
		},
		{
			Name: "unit_rename", Toolset: "units",
			Description: "Renames every piece of a unit to a new name in place, keeping its code.",
			When:        "instead of renaming a unit's files one by one",
			Params:      []mcpParam{unit, {Name: "name", Type: "string", Description: "the new name, not a path", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				return two(a, "unit", "name", func(u, n string) []string { return []string{"unit", "rename", u, n} })
			},
		},
		{
			Name: "read", Toolset: "files", Raw: true,
			Description: "A file's numbered lines, or a range of them, with the hash a write or an edit of it names.",
			When:        "instead of the host's Read, when the edit will go through edit or write: the hash it gives makes an edit over someone else's change refused or rebased",
			Params: []mcpParam{
				{Name: "file", Type: "string", Description: "the path, relative to the root or absolute inside it", Required: true},
				{Name: "offset", Type: "integer", Description: "the first line (1-based)"},
				{Name: "limit", Type: "integer", Description: "how many lines"},
				{Name: "hash_only", Type: "boolean", Description: "the hashes alone, not the content"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				f, err := need(a, "file")
				if err != nil {
					return nil, err
				}
				argv := []string{"read", f, "--json"}
				for _, k := range []string{"offset", "limit"} {
					if v, ok := a[k]; ok {
						argv = append(argv, "--"+k, fmt.Sprint(v))
					}
				}
				if b, _ := a["hash_only"].(bool); b {
					argv = append(argv, "--hash-only")
				}
				return argv, nil
			},
		},
		{
			Name: "write", Toolset: "files", Raw: true,
			Description: "Create a file, or overwrite one with the whole-file hash read gave.",
			When:        "instead of the host's Write",
			Params: []mcpParam{
				{Name: "file", Type: "string", Description: "the path, relative to the root or absolute inside it", Required: true},
				{Name: "content", Type: "string", Description: "the whole content", Required: true},
				{Name: "hash", Type: "string", Description: "the whole-file hash read gave; none creates a file that does not exist"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				f, err := need(a, "file")
				if err != nil {
					return nil, err
				}
				if _, ok := a["content"].(string); !ok {
					return nil, fmt.Errorf("the argument %q is required", "content")
				}
				argv := []string{"write", f, "--json"}
				if h := str(a, "hash"); h != "" {
					argv = append(argv, "--hash", h)
				}
				return append(argv, "--content-file"), nil
			},
			Input: func(a map[string]any) ([]byte, error) {
				c, _ := a["content"].(string)
				return []byte(c), nil
			},
		},
		{
			Name: "edit", Toolset: "files", Raw: true,
			Description: "Replace texts in one file (file) or several (files), against the hash read gave of each: all or none, rebased when the file changed elsewhere.",
			When:        "instead of the host's Edit: an edit over a change made since the read is rebased or refused, never laid over it",
			Params: []mcpParam{
				{Name: "file", Type: "string", Description: "the one file to edit (or files)"},
				{Name: "hash", Type: "string", Description: "with file: the hash read gave, of the file or of the lines read"},
				{Name: "files", Type: "array", Description: "the files a several-file edit may write, explicit paths (or file)"},
				{Name: "hashes", Type: "object", Description: "with files: {path: hash}"},
				{Name: "edits", Type: "array", Description: "the changes in order: {old_text, new_text, replace_all}, and file with files", Required: true,
					Items: map[string]any{"type": "object", "properties": map[string]any{
						"file": map[string]any{"type": "string"}, "old_text": map[string]any{"type": "string"},
						"new_text": map[string]any{"type": "string"}, "replace_all": map[string]any{"type": "boolean"}},
						"required": []string{"old_text", "new_text"}}},
			},
			Argv: func(a map[string]any) ([]string, error) {
				one := str(a, "file")
				many, _ := a["files"].([]any)
				switch {
				case one != "" && len(many) > 0:
					return nil, fmt.Errorf("file or files, not both")
				case one != "":
					return []string{"edit", "--file", one, "--json", "--request-file"}, nil
				case len(many) > 0:
					argv := []string{"edit"}
					for _, f := range many {
						s, ok := f.(string)
						if !ok || strings.TrimSpace(s) == "" {
							return nil, fmt.Errorf("files holds paths, as strings")
						}
						argv = append(argv, "--file", s)
					}
					return append(argv, "--json", "--request-file"), nil
				}
				return nil, fmt.Errorf("give file, or files")
			},
			Input: func(a map[string]any) ([]byte, error) {
				edits, _ := a["edits"].([]any)
				if len(edits) == 0 {
					return nil, fmt.Errorf("the argument %q is required", "edits")
				}
				hashes, _ := a["hashes"].(map[string]any)
				if one := str(a, "file"); one != "" {
					for _, e := range edits {
						if m, ok := e.(map[string]any); ok {
							m["file"] = one
						}
					}
					hashes = map[string]any{one: str(a, "hash")}
				}
				return json.Marshal(map[string]any{"hashes": hashes, "edits": edits})
			},
		},
		{
			Name: "progress", Toolset: "progress",
			Description: "The progress file: summary, groups, the whole tree or what lacks progress.require; start or done marks a task.",
			When:        "instead of reading anchors.progress.md, which is never edited by hand",
			Params: []mcpParam{
				{Name: "action", Type: "string", Description: "what to do", Required: true, Enum: []string{"summary", "groups", "tree", "show", "missing", "start", "done"}},
				{Name: "id", Type: "string", Description: "a demand (show), a group (groups) or a task (start, done)"},
				{Name: "spent", Type: "number", Description: "done: the effort it took, in progress.unit"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				act, err := need(a, "action")
				if err != nil {
					return nil, err
				}
				id := str(a, "id")
				switch act {
				case "summary":
					return []string{"progress", "summary"}, nil
				case "tree":
					return []string{"progress", "--json"}, nil
				case "missing":
					return []string{"progress", "missing", "--json"}, nil
				case "groups", "show":
					argv := []string{"progress", act}
					if id != "" {
						argv = append(argv, id)
					}
					return append(argv, "--json"), nil
				case "start", "done":
					if id == "" {
						return nil, fmt.Errorf("%s needs the task's id", act)
					}
					argv := []string{"progress", act, id}
					if v, ok := a["spent"]; ok && act == "done" {
						argv = append(argv, "--spent", fmt.Sprint(v))
					}
					return argv, nil
				}
				return nil, fmt.Errorf("action is one of summary, groups, tree, show, missing, start, done — not %q", act)
			},
		},
		{
			Name: "ready", Toolset: "review", Long: true,
			Description: "Whether the branch passes its merge, judged with the target branch's gates, counted by gate and file.",
			When:        "before opening or merging a pull request",
			Params: []mcpParam{
				{Name: "target", Type: "string", Description: "the target branch (default: where the branch flow merges this one)"},
				{Name: "only_blocking", Type: "boolean", Description: "count only the findings that bar"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				argv := []string{"ready"}
				if t := str(a, "target"); t != "" {
					argv = append(argv, t)
				}
				if b, ok := a["only_blocking"].(bool); ok && b {
					argv = append(argv, "--only-blocking")
				}
				return argv, nil
			},
		},
		{
			Name: "judge_pending", Toolset: "review",
			Description: "The judgments awaited: each target and gate whose question waits for a verdict.",
			When:        "when a check says a judgment is pending",
			Argv:        func(map[string]any) ([]string, error) { return []string{"judge", "--pending"}, nil },
		},
		{
			Name: "judge", Toolset: "review",
			Description: "Records a verdict on a judgment gate's question, with the report as its reason — or many verdicts at once, all or none.",
			When:        "to answer a pending judgment — the reason is the full report, multi-line, with no shell quoting; many targets in one call with verdicts, never one call per target in a loop",
			Params: []mcpParam{
				{Name: "target", Type: "string", Description: "the target judged, as judge_pending names it (with gate and verdict; or give verdicts)"},
				{Name: "gate", Type: "string", Description: "the judgment gate"},
				{Name: "verdict", Type: "string", Description: "the verdict (waived: the question's target does not exist)", Enum: []string{"pass", "fail", "waived"}},
				{Name: "reason", Type: "string", Description: "the full report, markdown; mandatory on fail"},
				{Name: "verdicts", Type: "array", Description: "many verdicts at once, in place of target, gate, verdict and reason: all validated first, none recorded if one is invalid",
					Items: map[string]any{"type": "object", "required": []string{"target", "gate", "verdict"}, "properties": map[string]any{
						"target":  map[string]any{"type": "string"},
						"gate":    map[string]any{"type": "string"},
						"verdict": map[string]any{"type": "string", "enum": []string{"pass", "fail", "waived"}},
						"reason":  map[string]any{"type": "string"},
					}}},
			},
			Input: func(a map[string]any) ([]byte, error) {
				list, ok := a["verdicts"].([]any)
				if !ok {
					return nil, nil
				}
				var b bytes.Buffer
				for _, item := range list {
					line, err := json.Marshal(item)
					if err != nil {
						return nil, err
					}
					b.Write(line)
					b.WriteByte('\n')
				}
				return b.Bytes(), nil
			},
			Argv: func(a map[string]any) ([]string, error) {
				if list, ok := a["verdicts"].([]any); ok {
					if len(list) == 0 {
						return nil, fmt.Errorf("verdicts is empty: give at least one {target, gate, verdict, reason}")
					}
					for _, k := range []string{"target", "gate", "verdict", "reason"} {
						if str(a, k) != "" {
							return nil, fmt.Errorf("verdicts carries target, gate, verdict and reason in each item: give %s inside them, not beside", k)
						}
					}
					return []string{"judge", "--from-file"}, nil
				}
				t, err := need(a, "target")
				if err != nil {
					return nil, err
				}
				g, err := need(a, "gate")
				if err != nil {
					return nil, err
				}
				v, err := need(a, "verdict")
				if err != nil {
					return nil, err
				}
				argv := []string{"judge", t, "--gate", g, "--verdict", v}
				if r := str(a, "reason"); r != "" {
					argv = append(argv, "--reason", r)
				}
				return argv, nil
			},
		},
	}
}

// toolsFor are the tools of the groups named, in the order of mcpTools.
func toolsFor(sets []string) []mcpTool {
	on := map[string]bool{}
	for _, s := range sets {
		on[s] = true
	}
	var out []mcpTool
	for _, t := range mcpTools() {
		if on[t.Toolset] {
			out = append(out, t)
		}
	}
	return out
}

// strs is a list argument's strings, blanks left out.
func strs(args map[string]any, k string) []string {
	var out []string
	switch v := args[k].(type) {
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case string:
		if strings.TrimSpace(v) != "" {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return out
}

// rpcMessage is a JSON-RPC 2.0 message, request or notification.
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// mcpRunner runs an anchors command line until ctx is done, passing each line it writes to
// stderr to progress as it comes (when progress is set), and answers its standard output; a
// failure answers the output too, with the error.
type mcpRunner func(ctx context.Context, argv []string, progress func(line string)) (string, error)

// mcpServer answers the Model Context Protocol over a line-per-message stream.
type mcpServer struct {
	tools  []mcpTool
	guides []mcpGuide
	run    mcpRunner
	// every is the least time between two progress notifications of one call.
	every time.Duration

	mu      sync.Mutex // guards the writer and the cancels
	enc     *json.Encoder
	cancels map[string]context.CancelFunc
}

func (s *mcpServer) send(v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enc.Encode(v)
}

// serve reads the messages until the stream ends. A tool call runs apart, so a cancellation
// can reach it while it runs; the stream's end waits for the calls under way.
func (s *mcpServer) serve(in io.Reader, out io.Writer) error {
	s.enc = json.NewEncoder(out)
	s.cancels = map[string]context.CancelFunc{}
	var calls sync.WaitGroup
	defer calls.Wait()
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var m rpcMessage
		if err := json.Unmarshal(line, &m); err != nil {
			_ = s.send(map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{Code: -32700, Message: "parse error: " + err.Error()}})
			continue
		}
		if len(m.ID) == 0 {
			s.notified(m)
			continue
		}
		if m.Method == "tools/call" {
			ctx, cancel := context.WithCancel(context.Background())
			key := string(bytes.TrimSpace(m.ID))
			s.mu.Lock()
			s.cancels[key] = cancel
			s.mu.Unlock()
			calls.Add(1)
			go func(m rpcMessage) {
				defer calls.Done()
				result, rerr := s.call(ctx, m)
				s.mu.Lock()
				delete(s.cancels, key)
				s.mu.Unlock()
				cancel()
				_ = s.answer(m, result, rerr)
			}(m)
			continue
		}
		result, rerr := s.handle(m)
		if err := s.answer(m, result, rerr); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *mcpServer) answer(m rpcMessage, result any, rerr *rpcError) error {
	resp := map[string]any{"jsonrpc": "2.0", "id": m.ID}
	if rerr != nil {
		resp["error"] = rerr
	} else {
		resp["result"] = result
	}
	return s.send(resp)
}

// notified acts on a notification: a cancelled call stops its command; the rest needs nothing.
func (s *mcpServer) notified(m rpcMessage) {
	if m.Method != "notifications/cancelled" {
		return
	}
	var p struct {
		RequestID json.RawMessage `json:"requestId"`
	}
	if json.Unmarshal(m.Params, &p) != nil {
		return
	}
	s.mu.Lock()
	cancel := s.cancels[string(bytes.TrimSpace(p.RequestID))]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *mcpServer) handle(m rpcMessage) (any, *rpcError) {
	switch m.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &p)
		v := p.ProtocolVersion
		if v == "" {
			v = "2025-06-18"
		}
		caps := map[string]any{"tools": map[string]any{}}
		if len(s.guides) > 0 {
			caps["resources"] = map[string]any{}
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    caps,
			"serverInfo":      map[string]any{"name": "anchors", "version": common.Version},
			"instructions":    s.instructions(),
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		list := []map[string]any{}
		for _, t := range s.tools {
			props := map[string]any{}
			required := []string{}
			for _, p := range t.Params {
				prop := map[string]any{"type": p.Type, "description": p.Description}
				if len(p.Enum) > 0 {
					prop["enum"] = p.Enum
				}
				if p.Type == "array" {
					prop["items"] = map[string]any{"type": "string"}
					if p.Items != nil {
						prop["items"] = p.Items
					}
				}
				props[p.Name] = prop
				if p.Required {
					required = append(required, p.Name)
				}
			}
			list = append(list, map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"inputSchema": map[string]any{"type": "object", "properties": props, "required": required},
			})
		}
		return map[string]any{"tools": list}, nil
	case "resources/list":
		list := []map[string]any{}
		for _, g := range s.guides {
			list = append(list, map[string]any{"uri": guideURI(g.Topic), "name": strings.TrimSpace("guide " + g.Topic), "description": g.About, "mimeType": "text/markdown"})
		}
		return map[string]any{"resources": list}, nil
	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		_ = json.Unmarshal(m.Params, &p)
		for _, g := range s.guides {
			if guideURI(g.Topic) != p.URI {
				continue
			}
			argv := []string{"guide"}
			if g.Topic != "" {
				argv = append(argv, g.Topic)
			}
			text, err := s.run(context.Background(), argv, nil)
			if err != nil {
				return nil, &rpcError{Code: -32603, Message: strings.TrimSpace(text + "\n" + err.Error())}
			}
			return map[string]any{"contents": []map[string]any{{"uri": p.URI, "mimeType": "text/markdown", "text": text}}}, nil
		}
		return nil, &rpcError{Code: -32002, Message: fmt.Sprintf("resource not found: %q", p.URI)}
	}
	return nil, &rpcError{Code: -32601, Message: "method not found: " + m.Method}
}

// call runs a tool. With a progress token, a long tool's lines on stderr go out as progress
// notifications, no closer than s.every; a cancelled call answers that it was stopped.
func (s *mcpServer) call(ctx context.Context, m rpcMessage) (any, *rpcError) {
	var p struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
		Meta      struct {
			ProgressToken any `json:"progressToken"`
		} `json:"_meta"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return nil, &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}
	}
	for _, t := range s.tools {
		if t.Name != p.Name {
			continue
		}
		argv, err := t.Argv(p.Arguments)
		if err != nil {
			return toolText(err.Error(), true), nil
		}
		if t.Input != nil {
			data, err := t.Input(p.Arguments)
			if err != nil {
				return toolText(err.Error(), true), nil
			}
			if data != nil {
				f, err := os.CreateTemp("", "anchors-mcp-*.jsonl")
				if err != nil {
					return toolText(err.Error(), true), nil
				}
				_, werr := f.Write(data)
				cerr := f.Close()
				defer os.Remove(f.Name())
				if werr != nil || cerr != nil {
					return toolText(fmt.Sprintf("write the input: %v %v", werr, cerr), true), nil
				}
				argv = append(argv, f.Name())
			}
		}
		var progress func(string)
		if t.Long && p.Meta.ProgressToken != nil {
			n, last := 0, time.Time{}
			progress = func(line string) {
				line = strings.TrimSpace(line)
				if line == "" || (!last.IsZero() && time.Since(last) < s.every) {
					return
				}
				n++
				last = time.Now()
				if r := []rune(line); len(r) > 200 {
					line = string(r[:200]) + "…"
				}
				_ = s.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/progress",
					"params": map[string]any{"progressToken": p.Meta.ProgressToken, "progress": n, "message": line}})
			}
		}
		text, err := s.run(ctx, argv, progress)
		if t.Raw && ctx.Err() == nil {
			var res map[string]any
			line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
			if json.Unmarshal([]byte(line), &res) == nil {
				return res, nil
			}
		}
		if ctx.Err() != nil {
			return toolText(strings.TrimSpace(text+"\ncancelled: anchors "+strings.Join(argv, " ")+" was stopped"), true), nil
		}
		if err != nil {
			return toolText(strings.TrimSpace(text+"\n"+err.Error()), true), nil
		}
		return toolText(text, false), nil
	}
	return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", p.Name)}
}

func toolText(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
}

// runSelf runs this same binary with the command line, in the server's directory, stopping it
// when ctx is done: each tool is the command an agent would type, answering what it answers.
func runSelf(ctx context.Context, argv []string, progress func(string)) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	c := exec.CommandContext(ctx, self, argv...)
	var out, errb bytes.Buffer
	c.Stdout = &out
	if progress == nil {
		c.Stderr = &errb
		err = c.Run()
	} else {
		pr, pw := io.Pipe()
		c.Stderr = pw
		done := make(chan struct{})
		go func() {
			defer close(done)
			sc := bufio.NewScanner(pr)
			sc.Buffer(make([]byte, 64*1024), 1024*1024)
			for sc.Scan() {
				errb.Write(sc.Bytes())
				errb.WriteByte('\n')
				progress(sc.Text())
			}
			_, _ = io.Copy(io.Discard, pr)
		}()
		err = c.Run()
		_ = pw.Close()
		<-done
	}
	if err != nil {
		return strings.TrimSpace(out.String() + "\n" + errb.String()), fmt.Errorf("anchors %s: %w", strings.Join(argv, " "), err)
	}
	return out.String(), nil
}

// guidesOf are the guide topics the root command knows: the playbook, then each subcommand.
func guidesOf(root *cobra.Command) []mcpGuide {
	for _, c := range root.Commands() {
		if c.Name() != "guide" {
			continue
		}
		out := []mcpGuide{{"", "the operating playbook: the development flow, the commands, what to report"}}
		for _, sub := range c.Commands() {
			if sub.Hidden || sub.Name() == "help" {
				continue
			}
			out = append(out, mcpGuide{sub.Name(), sub.Short})
		}
		return out
	}
	return nil
}

// offeredToolsets are the groups to offer: the flag's, else the project's, else the default.
// A project whose anchors.yaml does not load gets the default, said on stderr.
func offeredToolsets(root string, flag []string, stderr io.Writer) ([]string, error) {
	if len(flag) > 0 {
		return flag, validateToolsets(flag)
	}
	path := filepath.Join(root, config.DefaultFile)
	if _, err := os.Stat(path); err != nil {
		return config.DefaultMCPToolsets, nil
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "anchors mcp: %v — offering the default groups (%s)\n", err, strings.Join(config.DefaultMCPToolsets, ", "))
		return config.DefaultMCPToolsets, nil
	}
	return cfg.MCPToolsetsOn(), nil
}

// validateToolsets refuses a group the server does not know.
func validateToolsets(sets []string) error {
	known := map[string]bool{}
	var names []string
	for _, t := range config.MCPToolsets {
		known[t.Name] = true
		names = append(names, t.Name)
	}
	for _, s := range sets {
		if !known[s] {
			return fmt.Errorf("--toolsets: %q is no group of tools — the groups are %s", s, strings.Join(names, ", "))
		}
	}
	return nil
}

func newMCPCmd() *cobra.Command {
	var list bool
	var root string
	var toolsets []string
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve Anchors to an agent as MCP tools and guides, over stdin/stdout",
		Long: `A Model Context Protocol server over stdio. Each tool is an anchors command answering what
the command answers. Its description is one sentence; when to call it instead of a search, a
read or a chain of commands is said once, in the server's instructions. The Anchors plugin
for Claude Code starts it; any MCP host can:

    { "mcpServers": { "anchors": { "command": "anchors", "args": ["mcp"] } } }

The tools come in groups, and the project offers the ones its agents use — each description
weighs on every session of a host that lists the tools up front:

    mcp:
      toolsets: [find, work, units, progress, review, files]   # default: find, work

files (read, write, edit) reads a file with its hash and writes against it: an edit over a
change made since the read is rebased or refused. Opt-in, for trees several sessions share.

--toolsets takes the place of the project's groups. The guides are resources
(anchors://guide/<topic>): read when wanted, weighing on no session before. A long tool (the
tests, the gates, the commit, ready) reports progress and stops when the call is cancelled.

  --list   print every tool with its group, marking the ones offered, and exit`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sets, err := offeredToolsets(root, toolsets, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			s := &mcpServer{tools: toolsFor(sets), guides: guidesOf(cmd.Root()), run: runSelf, every: time.Second}
			if list {
				on := map[string]bool{}
				for _, t := range s.tools {
					on[t.Name] = true
				}
				for _, t := range mcpTools() {
					mark := " "
					if on[t.Name] {
						mark = "✓"
					}
					fmt.Fprintf(cmd.OutOrStdout(), "%s %-13s %-9s %s\n", mark, t.Name, t.Toolset, t.Description)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "\n✓ offered here (%s) — `mcp.toolsets` in anchors.yaml chooses the groups\n", strings.Join(sets, ", "))
				return nil
			}
			return s.serve(cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "print the tools and exit")
	cmd.Flags().StringVar(&root, "root", ".", "project root, whose anchors.yaml names the groups")
	cmd.Flags().StringSliceVar(&toolsets, "toolsets", nil, "the groups of tools to offer, in the place of anchors.yaml's: find, work, units, progress, review")
	return cmd
}
