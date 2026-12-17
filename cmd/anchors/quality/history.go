// @anchors
//   code: HSCMH
//   ref: HSTRY

package quality

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/spf13/cobra"
)

// HistoryProtocol is the contract of `anchors history --json`.
const HistoryProtocol = "anchors.history/v1"

// HistoryEntry is one commit of the history: what the CI recorded of it.
type HistoryEntry struct {
	Commit          string         `json:"commit"`
	CheckedAt       string         `json:"checkedAt"`
	Passed          bool           `json:"passed"`
	Gates           []GateCounts   `json:"gates"`
	Findings        []CheckFinding `json:"findings,omitempty"`
	FindingsOmitted map[string]int `json:"findingsOmitted,omitempty"`
}

// History is the CI's results along a branch, newest first.
type History struct {
	Protocol string         `json:"protocol"`
	Ref      string         `json:"ref"`
	Gate     string         `json:"gate,omitempty"`
	Entries  []HistoryEntry `json:"entries"`
}

// newHistoryCmd reads the CI's results commit by commit. Each commit's result is the note the CI
// kept of it, in the ledger or origin: the history needs no file in the project, and no merge —
// a branch's history is the notes of its own commits, and a merge brings the other branch's
// commits with their notes.
func newHistoryCmd() *cobra.Command {
	var root, gate, ref string
	var limit int
	var asJSON, findings bool
	cmd := &cobra.Command{
		Use:   "history",
		Short: "The CI's results commit by commit along a branch, or one gate's — read from the notes the CI keeps",
		Long: `Reads the result the CI kept of each commit — the git note ` + "`anchors check --publish`" + ` writes, in the
ledger (` + "`ledger:`" + ` in anchors.yaml) or in origin — along the branch's first-parent history,
newest first. A commit with no note (the CI did not run on it) is left out.

  anchors history                       every commit: passed or not, failures, divergences, pendings
  anchors history --gate unit-complete  one gate's counts commit by commit
  anchors history --gate X --findings   and its findings at each commit
  anchors history --json                the contract anchors.history/v1`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			_ = cistatus.FetchNotes(absRoot, cistatus.LedgerRemote(cfg.Ledger)) // @resilient: no notes on the remote yet — the local ones answer
			h, err := readHistory(absRoot, ref, gate, limit, findings)
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(h)
			}
			printHistory(h)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&gate, "gate", "", "one gate's counts commit by commit")
	cmd.Flags().StringVar(&ref, "ref", "HEAD", "the branch or commit whose history is read")
	cmd.Flags().IntVar(&limit, "limit", 30, "how many commits back to look")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the history in the contract anchors.history/v1")
	cmd.Flags().BoolVar(&findings, "findings", false, "with --gate, the gate's findings at each commit")
	return cmd
}

// readHistory is the notes of the last `limit` first-parent commits of ref, newest first; with a
// gate, its counts alone, and its findings when asked.
func readHistory(root, ref, gate string, limit int, findings bool) (History, error) {
	h := History{Protocol: HistoryProtocol, Ref: ref, Gate: gate, Entries: []HistoryEntry{}}
	out, err := exec.Command("git", "-C", root, "rev-list", "--first-parent", "-n", strconv.Itoa(limit), ref).Output()
	if err != nil {
		return h, fmt.Errorf("%s", i18n.T("history.no_ref", ref))
	}
	for _, sha := range strings.Fields(string(out)) {
		b, ok := cistatus.ReadNote(root, sha)
		if !ok {
			continue
		}
		var lc LastCheck
		if err := json.Unmarshal(b, &lc); err != nil || lc.Protocol == "" {
			continue // @resilient: a note this binary cannot read is left out, the others are listed
		}
		e := HistoryEntry{Commit: sha, CheckedAt: lc.CheckedAt, Passed: lc.Passed, Gates: lc.Gates}
		if gate != "" {
			e.Gates = nil
			for _, g := range lc.Gates {
				if g.Name == gate {
					e.Gates = append(e.Gates, g)
				}
			}
			if findings {
				for _, f := range lc.Findings {
					if f.Gate == gate {
						e.Findings = append(e.Findings, f)
					}
				}
				if n := lc.FindingsOmitted[gate]; n > 0 {
					e.FindingsOmitted = map[string]int{gate: n}
				}
			}
		}
		if e.Gates == nil {
			e.Gates = []GateCounts{}
		}
		h.Entries = append(h.Entries, e)
	}
	return h, nil
}

// printHistory prints one line per commit: its result as a whole, or the gate's counts.
func printHistory(h History) {
	if len(h.Entries) == 0 {
		fmt.Println(i18n.T("history.none", h.Ref))
		return
	}
	for _, e := range h.Entries {
		mark := "✓"
		if !e.Passed {
			mark = "✗"
		}
		var fail, diverge, pending int
		for _, g := range e.Gates {
			fail += g.Fail
			diverge += g.Diverge
			pending += g.Pending
		}
		if h.Gate != "" && len(e.Gates) == 0 {
			fmt.Printf("%s  %s  %s  %s\n", shortSHA(e.Commit), e.CheckedAt, mark, i18n.T("history.gate_absent", h.Gate))
			continue
		}
		fmt.Printf("%s  %s  %s  ✗%d  ⚠%d  ?%d\n", shortSHA(e.Commit), e.CheckedAt, mark, fail, diverge, pending)
		for _, f := range e.Findings {
			fmt.Printf("      %s %s — %s\n", f.Verdict, f.Target, firstLineOf(f.Detail))
		}
		if n := e.FindingsOmitted[h.Gate]; n > 0 {
			fmt.Println("      " + i18n.T("history.omitted", n))
		}
	}
}
