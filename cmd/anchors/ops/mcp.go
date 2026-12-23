// @anchors
//   code: MCCMM
//   ref: MCSPM

package ops

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/cmd/anchors/common"
)

// mcpTool is one tool the server offers: what it answers, when to reach for it, its
// arguments, and the anchors command line it runs.
type mcpTool struct {
	Name        string
	Description string
	Params      []mcpParam
	Argv        func(args map[string]any) ([]string, error)
}

type mcpParam struct {
	Name, Type, Description string
	Required                bool
	Enum                    []string // the values it takes, when they are few
}

// mcpInstructions are what the server tells the agent once, at the start: when each tool
// replaces a search, a read or a chain of commands.
const mcpInstructions = `Anchors knows this project's map: every unit (spec, feature, test, code), each rule's code, where it is written, the tests that prove it and when they last did.
Before grep or Read for an Anchors code (a unit like LOGIN, a rule like LOGIN-B01), call where: it answers the pieces, the spec line, the scenarios, the tests, the last proof and who cites it, in one call.
Before grep for a function, type or name the project defines, call refs: it answers the definition and each use with the lines around, the unit and the tests to run after changing it.
Before reading the four files of a unit, call unit_show.
After an edit, call test_changed (impact, run and ingest in one call), then check: no file lists, no reading of saved output.
To add a rule, call rule_add; to move or rename a unit, unit_move or unit_rename.
For the work's progress, call progress (summary, groups, show; start and done mark a task).
To commit, stage the files with git add and call close: message, tests, gates and commit in one call.
Each tool returns JSON.`

// mcpTools are the tools of this version; each phase adds its own.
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
	return []mcpTool{
		{
			Name: "where",
			Description: "Where an Anchors code lives, from the map, in one call — use it INSTEAD of grep/Read for a unit code (LOGIN) or a rule code (LOGIN-B01). " +
				"For a unit: its pieces (spec, feature, test, code), each rule with its proof state, the last check's open findings on its files, and who cites it. " +
				"For a rule: the spec line, the scenarios and tests that carry it, the last proof (proven/unproven/stale/frozen, suites, when) and who cites it outside the unit. A file of the map answers its unit.",
			Params: []mcpParam{{Name: "code", Type: "string", Description: "a unit code, a rule code, or a file of the map", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				c, err := need(a, "code")
				return []string{"where", c, "--json"}, err
			},
		},
		{
			Name: "refs",
			Description: "Where a name the code defines (function, type, constant) is defined and used, outside comments — use it INSTEAD of grep for a symbol. " +
				"Each hit comes with the lines around it, the unit of its file and, in a test, the rule the test proves; the answer ends with the tests of the units that use it: what to run after changing it. " +
				"Loose text (a message, a phrase) is still grep's.",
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
			Name: "unit_show",
			Description: "Everything about one unit in one call — use it INSTEAD of reading its spec, feature, test and code to find your way: " +
				"the pieces, each rule with its spec line, scenarios, tests and last proof, who cites the unit, and the findings the last check left open on its files.",
			Params: []mcpParam{{Name: "target", Type: "string", Description: "a file of the unit, or its code", Required: true}},
			Argv: func(a map[string]any) ([]string, error) {
				t, err := need(a, "target")
				return []string{"unit", "show", t, "--json"}, err
			},
		},
		{
			Name: "check",
			Description: "Run the project's gates over a change — use it INSTEAD of `anchors check` with a list of files, and instead of reading .anchors/check-changed.txt for ✗. " +
				"With no files it takes what the worktree changed against HEAD. It answers the short listing: each finding that bars with its way out, one line counting what only informs, and the verdict. " +
				"Pass gate to list one gate's findings, informative ones included.",
			Params: []mcpParam{
				{Name: "files", Type: "array", Description: "the changed files (default: what the worktree changed)"},
				{Name: "gate", Type: "string", Description: "only this gate, with all its findings"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				argv := append([]string{"check", "--changed"}, strs(a, "files")...)
				if g := str(a, "gate"); g != "" {
					argv = append(argv, "--gate", g)
				}
				return argv, nil
			},
		},
		{
			Name: "test_changed",
			Description: "Run again the tests a change can break and record their results in the map, in ONE call — use it INSTEAD of chaining impact, the test runner and `anchors ingest`. " +
				"With no files it takes what the worktree changed against HEAD. It answers anchors.test/v1: each suite's command, result, counts, the failing tests with their message, and the log holding the whole output.",
			Params: []mcpParam{{Name: "files", Type: "array", Description: "the changed files (default: what the worktree changed)"}},
			Argv: func(a map[string]any) ([]string, error) {
				return append(append([]string{"test", "--changed"}, strs(a, "files")...), "--json"), nil
			},
		},
		{
			Name:        "rule_add",
			Description: "Add a rule to a unit with its code allocated: the spec row, the feature scenario and (with dialect.tests.case_template) the test case, in one call — use it INSTEAD of picking the next code by hand and editing three files.",
			Params: []mcpParam{
				{Name: "unit", Type: "string", Description: "a file of the unit, or its code", Required: true},
				{Name: "rule", Type: "string", Description: "the rule, one line", Required: true},
			},
			Argv: func(a map[string]any) ([]string, error) {
				u, err := need(a, "unit")
				if err != nil {
					return nil, err
				}
				r, err := need(a, "rule")
				return []string{"rule", "add", u, r}, err
			},
		},
		{
			Name:        "unit_move",
			Description: "Move every piece of a unit (spec, feature, test, code) into a folder together, with git mv — use it INSTEAD of moving the files one by one. It answers the lines that still name an old path, to fix.",
			Params: []mcpParam{
				{Name: "unit", Type: "string", Description: "a file of the unit, or its code", Required: true},
				{Name: "folder", Type: "string", Description: "the folder, from the root", Required: true},
			},
			Argv: func(a map[string]any) ([]string, error) {
				u, err := need(a, "unit")
				if err != nil {
					return nil, err
				}
				f, err := need(a, "folder")
				return []string{"unit", "move", u, f}, err
			},
		},
		{
			Name:        "unit_rename",
			Description: "Rename every piece of a unit together (Login.spec.md, Login.feature, Login.test.ts → the new name), keeping the code — use it INSTEAD of renaming the files one by one.",
			Params: []mcpParam{
				{Name: "unit", Type: "string", Description: "a file of the unit, or its code", Required: true},
				{Name: "name", Type: "string", Description: "the new name, not a path", Required: true},
			},
			Argv: func(a map[string]any) ([]string, error) {
				u, err := need(a, "unit")
				if err != nil {
					return nil, err
				}
				n, err := need(a, "name")
				return []string{"unit", "rename", u, n}, err
			},
		},
		{
			Name: "progress",
			Description: "The project's progress (anchors.progress.md) in one call — use it INSTEAD of reading the progress file, which is never edited by hand. " +
				"summary: each demand and its stages; groups: each group; show: every task, of one demand with id. start and done mark the task id in progress (held by you) or done.",
			Params: []mcpParam{
				{Name: "action", Type: "string", Description: "what to do", Required: true, Enum: []string{"summary", "groups", "show", "start", "done"}},
				{Name: "id", Type: "string", Description: "a demand (show), a group (groups) or a task (start, done)"},
			},
			Argv: func(a map[string]any) ([]string, error) {
				act, err := need(a, "action")
				if err != nil {
					return nil, err
				}
				id, _ := a["id"].(string)
				id = strings.TrimSpace(id)
				switch act {
				case "summary":
					return []string{"progress", "summary"}, nil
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
					return []string{"progress", act, id}, nil
				}
				return nil, fmt.Errorf("action is one of summary, groups, show, start, done — not %q", act)
			},
		},
		{
			Name: "close",
			Description: "Close what is staged in ONE call — use it INSTEAD of checking the message, running the tests, the check and `git commit` one by one. " +
				"It refuses a message the commit-msg hook would refuse before anything runs, runs the tests the staged files can break, the pre-commit gates (by the commit's hook when installed), and commits. " +
				"It stops at the first step that fails and answers what it printed. It never stages: `git add` the files first.",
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
	}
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

// mcpServer answers the Model Context Protocol over a line-per-message stream.
type mcpServer struct {
	tools []mcpTool
	// run runs an anchors command line and answers its standard output; a failure answers
	// the output too, with the error.
	run func(argv []string) (string, error)
}

func (s *mcpServer) serve(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var m rpcMessage
		if err := json.Unmarshal(line, &m); err != nil {
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{Code: -32700, Message: "parse error: " + err.Error()}})
			continue
		}
		if len(m.ID) == 0 {
			continue // a notification: nothing is answered
		}
		result, rerr := s.handle(m)
		resp := map[string]any{"jsonrpc": "2.0", "id": m.ID}
		if rerr != nil {
			resp["error"] = rerr
		} else {
			resp["result"] = result
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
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
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "anchors", "version": common.Version},
			"instructions":    mcpInstructions,
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		var list []map[string]any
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
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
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
			text, err := s.run(argv)
			if err != nil {
				return toolText(strings.TrimSpace(text+"\n"+err.Error()), true), nil
			}
			return toolText(text, false), nil
		}
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", p.Name)}
	}
	return nil, &rpcError{Code: -32601, Message: "method not found: " + m.Method}
}

func toolText(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
}

// runSelf runs this same binary with the command line, in the server's directory: each tool
// is the command an agent would type, answering what the command answers.
func runSelf(argv []string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	c := exec.Command(self, argv...)
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		return strings.TrimSpace(out.String() + "\n" + errb.String()), fmt.Errorf("anchors %s: %w", strings.Join(argv, " "), err)
	}
	return out.String(), nil
}

func newMCPCmd() *cobra.Command {
	var list bool
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve Anchors to an agent as MCP tools, over stdin/stdout",
		Long: `A Model Context Protocol server over stdio: each tool is an anchors command answering
JSON, offered with a description that says when to call it instead of a search, a read or a
chain of commands. The Anchors plugin for Claude Code starts it; any MCP host can:

    { "mcpServers": { "anchors": { "command": "anchors", "args": ["mcp"] } } }

Each tool is one permission a host grants, with no long command line and no env prefix.

  --list   print the tools and what each answers, and exit`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s := &mcpServer{tools: mcpTools(), run: runSelf}
			if list {
				for _, t := range s.tools {
					fmt.Fprintf(cmd.OutOrStdout(), "%-10s %s\n", t.Name, t.Description)
				}
				return nil
			}
			return s.serve(cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "print the tools and exit")
	return cmd
}
