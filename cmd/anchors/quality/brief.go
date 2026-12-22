// @anchors
//   code: BRFIG
//   ref: BRFIE

package quality

import (
	"encoding/json"
	"fmt"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/co2-lab/anchors/internal/position"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/spf13/cobra"
)

// briefOut is where a session stands, in the contract anchors.brief/v1: the branch and the
// gates it runs, where it merges, and the versions that write and judge the project.
type briefOut struct {
	Protocol string `json:"protocol"`
	Branch   string `json:"branch"`
	// Override is the branch_overrides pattern the branch takes, empty for none.
	Override string   `json:"override,omitempty"`
	GatesRun int      `json:"gatesRun"`
	GatesOf  int      `json:"gatesOf"`
	MergesTo []string `json:"mergesTo,omitempty"`
	Versions versions `json:"versions"`
	// Session is $ANCHORS_SESSION, empty when unset.
	Session string `json:"session,omitempty"`
	// Step is where the work in this worktree last was: the step the newest journaled run here
	// was the work of, with its exits (anchors.position/v1's step); nil with none.
	Step *position.Step `json:"step,omitempty"`
}

// versions are the Anchors versions a project meets: the binary here, the one that wrote the
// map, the floor the project declares, and the one the CI last ran.
type versions struct {
	Binary     string `json:"binary"`
	Map        string `json:"map,omitempty"`
	MinVersion string `json:"minVersion,omitempty"`
	CI         string `json:"ci,omitempty"`
	CICommit   string `json:"ciCommit,omitempty"`
}

// briefOf reads where the session stands. Nothing is run: the configuration, the map's header
// and the local CI notes answer.
func briefOf(root string, cfg *config.Config) briefOut {
	b := briefOut{Protocol: "anchors.brief/v1", Branch: RunBranch(root), Session: os.Getenv("ANCHORS_SESSION")}
	b.Versions.Binary = common.Version
	if cfg != nil {
		b.GatesOf, b.GatesRun = len(cfg.Gates), len(cfg.Gates)
		b.Versions.MinVersion = cfg.MinVersion
		probe := *cfg
		probe.Gates = append([]config.Gate(nil), cfg.Gates...)
		if o, err := probe.ApplyBranch(b.Branch); err == nil && o != nil {
			b.Override, b.GatesRun, b.GatesOf = o.Pattern, o.Ran, o.Of
		}
		b.MergesTo = cfg.BranchFlow.BasesOf(b.Branch)
	}
	b.Versions.Map = mapWriter(filepath.Join(root, mapx.DefaultPath))
	b.Versions.CI, b.Versions.CICommit = ciVersion(root)
	if l, err := journal.Read(journal.Dir(root), "", 0); err == nil && len(l.Runs) > 0 {
		var opt flowx.Options
		if cfg != nil {
			opt.BeforePlan = cfg.BeforePlanFlows()
		}
		if r, err := flowx.Read(root, opt); err == nil {
			b.Step = position.Where(l.Runs, root, r)
		}
	}
	return b
}

// mapWriter is the version the map's header says wrote it, read from its first lines.
func mapWriter(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, _ := f.Read(buf)
	for _, l := range strings.Split(string(buf[:n]), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "generated_by:"); ok {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// ciVersion is the version the newest CI note along the branch's first parents names, read
// from the local notes only: a brief fetches nothing.
func ciVersion(root string) (string, string) {
	out, err := exec.Command("git", "-C", root, "rev-list", "--first-parent", "-n", "50", "HEAD").Output()
	if err != nil {
		return "", ""
	}
	for _, sha := range strings.Fields(string(out)) {
		b, ok := cistatus.ReadNote(root, sha)
		if !ok {
			continue
		}
		var lc LastCheck
		if json.Unmarshal(b, &lc) == nil && lc.AnchorsVersion != "" {
			return lc.AnchorsVersion, shortSHA(sha)
		}
	}
	return "", ""
}

// printBrief writes the brief in a few lines, for a person or an agent starting a session.
func printBrief(b briefOut) {
	if b.Override != "" {
		fmt.Println(i18n.T("brief.branch_override", b.Branch, b.Override, b.GatesRun, b.GatesOf))
	} else {
		fmt.Println(i18n.T("brief.branch_all", cmpOr(b.Branch, "(detached HEAD)"), b.GatesOf))
	}
	if len(b.MergesTo) > 0 {
		fmt.Println(i18n.T("brief.merges_to", strings.Join(b.MergesTo, ", "), b.MergesTo[0]))
	}
	v := b.Versions
	line := i18n.T("brief.versions", v.Binary, cmpOr(v.Map, "?"), cmpOr(v.MinVersion, "—"), cmpOr(v.CI, "?"))
	if v.CICommit != "" {
		line += " (" + v.CICommit + ")"
	}
	fmt.Println(line)
	if differ := versionsDiffer(v); differ {
		fmt.Println(i18n.T("brief.versions_differ"))
	}
	if b.Session == "" {
		fmt.Println(i18n.T("brief.no_session"))
	}
	if s := b.Step; s != nil {
		var codes []string
		for _, c := range s.Candidates {
			codes = append(codes, strings.TrimSpace(c.Code+" "+c.Title))
		}
		fmt.Println(i18n.T("brief.where", strings.Join(codes, " | "), s.Command, s.Result, s.At.Local().Format("01-02 15:04")))
	}
}

// versionsDiffer says whether the binary, the map's writer and the CI name different releases;
// a dev binary and an unknown version are left out.
func versionsDiffer(v versions) bool {
	seen := map[string]bool{}
	for _, x := range []string{v.Binary, v.Map, v.CI} {
		if x != "" && x != "dev" && x != "?" {
			seen[strings.TrimPrefix(x, "v")] = true
		}
	}
	return len(seen) > 1
}

func cmpOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func newBriefCmd() *cobra.Command {
	var root string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "brief",
		Short: "Where this session stands: the branch's gates, where it merges, the versions",
		Long: `Says, in a few lines and without running anything, what a person or an agent needs before
working on a branch:

  • the branch and how many gates run on it (its branch_overrides entry, or all);
  • the branches it merges into, and the command that checks it as the merge will
    ('anchors ready <target>');
  • the Anchors versions: this binary, the one that wrote the map, the project's min_version
    and the one the CI last ran (read from the local CI notes) — when they differ, the map
    oscillates between them;
  • whether ANCHORS_SESSION names this session.

--json gives the same in the contract anchors.brief/v1.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, _ := config.Load(filepath.Join(absRoot, config.DefaultFile))
			b := briefOf(absRoot, cfg)
			if asJSON {
				out, err := json.MarshalIndent(b, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(out))
				return nil
			}
			printBrief(b)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "the brief in the contract anchors.brief/v1")
	return cmd
}
