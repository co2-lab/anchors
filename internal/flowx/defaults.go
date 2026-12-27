// @anchors
//   code: DFLTS
//   ref: FLBLF

package flowx

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/mapx"
)

// defaultsFS carries the flows and actions every project follows: the process is Anchors'
// rule, so it travels in the binary, and a new version improves it everywhere at once. A
// project overrides a flow or an action by writing one with the same code under its own
// `process/`, and adds flows of its own beside them.
//
//go:embed all:defaults
var defaultsFS embed.FS

// DefaultPrefix marks the path of a flow or action read from the binary, so a reader tells
// Anchors' own from the project's.
const DefaultPrefix = "anchors:"

// Options are what the project's configuration says about the flows.
type Options struct {
	// BeforePlan are the codes of the project's flows that run before the plan, in order.
	BeforePlan []string
}

var fileCodeRE = regexp.MustCompile(`(?m)^\s*(?://|#|<!--)?\s*code:\s*([A-Z0-9]{3,6})\b`)

// fileCode is the code a flow or action file declares in its header; empty when it declares
// none.
func fileCode(content string) string {
	head := content
	if len(head) > 600 {
		head = head[:600]
	}
	if m := fileCodeRE.FindStringSubmatch(head); m != nil {
		return m[1]
	}
	return ""
}

type source struct {
	rel     string
	content string
}

// Load is the flow graph a project works by: Anchors' flows and actions, each replaced by
// the project's file with the same code, plus the project's own; then the project's flows
// before the plan placed in the slot that awaits them.
func Load(root string, opt Options) (*mapx.FlowGraph, error) {
	r, err := Read(root, opt)
	if err != nil {
		return nil, err
	}
	return r.Graph, nil
}

// File is one flow or action file as the process reads it.
type File struct {
	Path    string // `anchors:process/worker.process.md` for Anchors' own, `process/x.process.md` for the project's
	Code    string // the code its header declares
	Action  bool   // an action; otherwise a flow
	Title   string // its first heading
	Command string // an action's command, the first `anchors …` its heading names
}

// Read is what Load reads, with the files it came from and a fingerprint of them: the same
// flows and the same `process:` give the same fingerprint, and a reader that kept a position
// knows when the definition under it changed.
type Reading struct {
	Graph       *mapx.FlowGraph
	Files       []File
	Fingerprint string
}

var headingRE = regexp.MustCompile(`(?m)^#\s+(.+)$`)
var commandRE = regexp.MustCompile("`(anchors [^`]+)`")

// Read loads the flows a project follows (see Load), keeping the files and the fingerprint.
func Read(root string, opt Options) (*Reading, error) {
	actions, flows, err := defaultSources()
	if err != nil {
		return nil, err
	}
	pActions, err := projectSources(filepath.Join(root, ActionsDir), ActionsDir, ActionSuffix)
	if err != nil {
		return nil, err
	}
	pFlows, err := projectSources(filepath.Join(root, Dir), Dir, FlowSuffix)
	if err != nil {
		return nil, err
	}
	actions, flows = overlay(actions, pActions), overlay(flows, pFlows)
	r := &Reading{Graph: assemble(actions, flows, opt)}
	h := sha256.New()
	for _, list := range [][]source{actions, flows} {
		for _, src := range list {
			f := File{Path: src.rel, Code: fileCode(src.content), Action: strings.HasSuffix(src.rel, ActionSuffix)}
			if m := headingRE.FindStringSubmatch(src.content); m != nil {
				f.Title = strings.TrimSpace(m[1])
				if f.Action {
					if c := commandRE.FindStringSubmatch(m[1]); c != nil {
						f.Command = c[1]
					}
				}
			}
			r.Files = append(r.Files, f)
			fmt.Fprintf(h, "%s\x00%s\x00", src.rel, src.content)
		}
	}
	fmt.Fprintf(h, "before_plan\x00%s", strings.Join(opt.BeforePlan, ","))
	r.Fingerprint = hex.EncodeToString(h.Sum(nil))[:16]
	return r, nil
}

// assemble parses the actions, then the flows, into one graph, and fills the slots.
func assemble(actions, flows []source, opt Options) *mapx.FlowGraph {
	g := &mapx.FlowGraph{}
	for _, list := range [][]source{actions, flows} {
		for _, s := range list {
			states, transitions := parse(s.content, s.rel)
			g.States = append(g.States, states...)
			g.Transitions = append(g.Transitions, transitions...)
		}
	}
	fillSlot(g, "before_plan", opt.BeforePlan)
	return g
}

func defaultSources() (actions, flows []source, err error) {
	err = fs.WalkDir(defaultsFS, "defaults", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, rerr := defaultsFS.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		rel := DefaultPrefix + strings.TrimPrefix(p, "defaults/")
		switch {
		case strings.HasSuffix(p, ActionSuffix):
			actions = append(actions, source{rel, string(b)})
		case strings.HasSuffix(p, FlowSuffix):
			flows = append(flows, source{rel, string(b)})
		}
		return nil
	})
	return actions, flows, err
}

// projectSources reads the files of one suffix in a folder of the project, in name order; a
// missing folder is none, an unreadable one is an error.
func projectSources(dir, rel, suffix string) ([]source, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), suffix) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var out []source
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		out = append(out, source{filepath.ToSlash(filepath.Join(rel, n)), string(b)})
	}
	return out, nil
}

// overlay puts the project's files over Anchors': one with the same code replaces it in its
// place, the others come after.
func overlay(base, project []source) []source {
	byCode := map[string]int{}
	for i, s := range base {
		if c := fileCode(s.content); c != "" {
			byCode[c] = i
		}
	}
	out := append([]source(nil), base...)
	for _, s := range project {
		if i, ok := byCode[fileCode(s.content)]; ok && fileCode(s.content) != "" {
			out[i] = s
			continue
		}
		out = append(out, s)
	}
	return out
}

// fillSlot places the project's flows in the step that awaits them: the step leads to the
// first flow's entry, each flow's terminal steps lead to the next one's entry, and the last
// flow's terminal steps lead where the step led when the project declared none. A code that
// names no flow is left out here; `UnknownSlotFlows` reports it.
func fillSlot(g *mapx.FlowGraph, slot string, codes []string) {
	var chain []string
	for _, c := range codes {
		if _, ok := FlowFile(g, c); ok {
			chain = append(chain, c)
		}
	}
	if len(chain) == 0 {
		return
	}
	for _, st := range g.States {
		if st.Slot != slot {
			continue
		}
		var after []mapx.FlowTransition
		var kept []mapx.FlowTransition
		for _, t := range g.Transitions {
			if t.From == st.Code && t.On == "" {
				after = append(after, t)
				continue
			}
			kept = append(kept, t)
		}
		g.Transitions = kept
		from := []string{st.Code}
		for _, c := range chain {
			file, _ := FlowFile(g, c)
			entry, ok := Entry(g, file)
			if !ok {
				continue
			}
			for _, f := range from {
				g.Transitions = append(g.Transitions, mapx.FlowTransition{From: f, To: entry.Code, Flow: st.Flow})
			}
			from = nil
			for _, s := range StatesOf(g, file) {
				if s.Terminal {
					from = append(from, s.Code)
				}
			}
		}
		for _, f := range from {
			for _, t := range after {
				g.Transitions = append(g.Transitions, mapx.FlowTransition{From: f, To: t.To, When: t.When, Flow: st.Flow})
			}
		}
	}
}
