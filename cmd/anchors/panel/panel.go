// @anchors
//   code: PNCMP
//   ref: CLPNC

package panel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/spf13/cobra"
)

// PanelProtocol is the document `anchors panel --json` writes.
const PanelProtocol = "anchors.panel/v1"

// Panel is what a project's panel reads in one process: each part the document its own
// command writes, in that command's protocol, or the reason it has none.
type Panel struct {
	Protocol    string `json:"protocol"`
	GeneratedAt string `json:"generatedAt"`
	// AnchorsVersion is the binary that wrote the panel: its reader needs no second call.
	AnchorsVersion string                     `json:"anchorsVersion"`
	Parts          map[string]json.RawMessage `json:"parts"`
	// Errors are, by part, why it is not in Parts: the command's error and what it said.
	Errors map[string]string `json:"errors,omitempty"`
	// Took is, by part, how long it took, in milliseconds.
	Took map[string]int64 `json:"took"`
}

// panelPart is one part: its name and the command that writes it.
type panelPart struct {
	name string
	args func(o panelOptions) []string
}

type panelOptions struct {
	root, resolvedSince string
	limit               int
	offline             bool
}

// panelParts are the parts, in the order they run.
var panelParts = []panelPart{
	{"board", func(o panelOptions) []string {
		a := []string{"board", "--json", "--open", "--resolved-since", o.resolvedSince}
		if o.limit > 0 {
			a = append(a, "--limit", strconv.Itoa(o.limit))
		}
		return a
	}},
	{"check", func(panelOptions) []string { return []string{"check", "--last", "--json"} }},
	{"check-changed", func(panelOptions) []string { return []string{"check", "--last=changed", "--json"} }},
	{"check-ci", func(o panelOptions) []string {
		if o.offline {
			return []string{"check", "--last", "--ci", "--offline", "--json"}
		}
		return []string{"check", "--last", "--ci", "--json"}
	}},
	{"runs", func(panelOptions) []string { return []string{"monitor", "runs", "--json"} }},
	{"branch-flow", func(panelOptions) []string { return []string{"branch", "flow", "--json"} }},
	{"progress", func(panelOptions) []string { return []string{"progress", "--json"} }},
	{"roadmap", func(panelOptions) []string { return []string{"roadmap", "--json"} }},
}

// Nested marks a command run as a part of the panel: the root's pre-run reads it, and the part
// records no run of its own, opens no journal event and says no notice — the panel is the run.
var Nested bool

// Register adds `anchors panel` to the root. newRoot builds the command tree a part runs in —
// the entry point's own root, with its pre-run —; a reader of the commands' help (the site's
// generator) passes nil.
func Register(root *cobra.Command, newRoot func() *cobra.Command) {
	root.AddCommand(newPanelCmd(newRoot))
}

func newPanelCmd(newRoot func() *cobra.Command) *cobra.Command {
	var o panelOptions
	var only, skip []string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "panel",
		Short: "Write in one process what a project's panel reads: board, checks, runs, branches, progress, roadmap",
		Long: `Writes, as anchors.panel/v1, what a panel of the project reads, each part the document its
own command writes — in that command's protocol, unchanged —, all in one process:

  board          anchors board --json --open --resolved-since <window> [--limit N]
  check          anchors check --last --json
  check-changed  anchors check --last=changed --json
  check-ci       anchors check --last --ci --json  (--offline: the last read, with its age)
  runs           anchors monitor runs --json
  branch-flow    anchors branch flow --json
  progress       anchors progress --json
  roadmap        anchors roadmap --json

A panel that ran the eight commands loaded the map eight times; here the map is read once
from disk and then from its cache (.anchors/cache/). A part that has nothing to say — no
check kept yet, a CI not reachable — is in "errors" with why, and the others are written.
"took" says, by part, how long it took. --only and --skip choose the parts.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !asJSON {
				return fmt.Errorf("anchors panel writes only --json: it is read by a panel, not a person")
			}
			if newRoot == nil {
				return fmt.Errorf("anchors panel runs only from the entry point")
			}
			p := runPanel(newRoot, o, only, skip, time.Now())
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(p)
		},
	}
	cmd.Flags().StringVar(&o.root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the panel as anchors.panel/v1")
	cmd.Flags().StringVar(&o.resolvedSince, "resolved-since", "7d", "the board keeps the tickets resolved within this window")
	cmd.Flags().IntVar(&o.limit, "limit", 500, "the board keeps at most this many tickets (0: all)")
	cmd.Flags().BoolVar(&o.offline, "offline", false, "check-ci gives the last result it read, with its age, asking the CI nothing")
	cmd.Flags().StringSliceVar(&only, "only", nil, "write only these parts")
	cmd.Flags().StringSliceVar(&skip, "skip", nil, "leave these parts out")
	return cmd
}

// runPanel runs each part chosen and gathers its document.
func runPanel(newRoot func() *cobra.Command, o panelOptions, only, skip []string, now time.Time) Panel {
	p := Panel{Protocol: PanelProtocol, GeneratedAt: now.UTC().Format(time.RFC3339), AnchorsVersion: common.Version,
		Parts: map[string]json.RawMessage{}, Errors: map[string]string{}, Took: map[string]int64{}}
	chosen := func(name string) bool {
		if len(only) > 0 && !contains(only, name) {
			return false
		}
		return !contains(skip, name)
	}
	for _, part := range panelParts {
		if !chosen(part.name) {
			continue
		}
		start := time.Now()
		out, said, err := runNested(newRoot, append(part.args(o), "--root", o.root))
		p.Took[part.name] = time.Since(start).Milliseconds()
		doc := bytes.TrimSpace(out)
		if len(doc) > 0 && json.Valid(doc) {
			p.Parts[part.name] = json.RawMessage(doc)
			continue
		}
		why := strings.TrimSpace(said)
		if err != nil && why == "" {
			why = err.Error()
		}
		if why == "" {
			why = "the command wrote no document"
		}
		p.Errors[part.name] = why
	}
	if len(p.Errors) == 0 {
		p.Errors = nil
	}
	return p
}

// runNested runs one command of the tree in this process and returns what it wrote to its
// output and to its errors. The process's own stdout and stderr are borrowed for it: a
// command writes to os.Stdout as often as to its command's output.
func runNested(newRoot func() *cobra.Command, args []string) (out []byte, said string, err error) {
	outFile, ferr := os.CreateTemp("", "anchors-panel-*")
	if ferr != nil {
		return nil, "", ferr
	}
	defer os.Remove(outFile.Name())
	errFile, ferr := os.CreateTemp("", "anchors-panel-*")
	if ferr != nil {
		_ = outFile.Close()
		return nil, "", ferr
	}
	defer os.Remove(errFile.Name())
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outFile, errFile
	Nested = true
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("the command failed: %v", r)
			}
		}()
		root := newRoot()
		root.SetArgs(args)
		root.SetOut(outFile)
		root.SetErr(errFile)
		root.SilenceUsage = true
		root.SilenceErrors = true
		err = root.Execute()
	}()
	Nested = false
	os.Stdout, os.Stderr = stdout, stderr
	_ = outFile.Close()
	_ = errFile.Close()
	out, _ = os.ReadFile(outFile.Name())
	e, _ := os.ReadFile(errFile.Name())
	return out, lastLines(string(e), 5), err
}

// lastLines are the last n lines of a text: the reason a command gives comes last.
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
