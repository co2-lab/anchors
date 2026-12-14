// @anchors
//   code: WRCMD
//   ref: WRCMA

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// WorkflowProtocol is the document `anchors workflow --json` writes: the board's flows.
const WorkflowProtocol = "anchors.workflow/v1"

func newWorkflowCmd() *cobra.Command {
	var root string
	var asJSON, asYAML bool
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: "Print the board's flows: the columns, their roles and the moves between them",
		Long: `Prints the flows the board follows — the ones ` + "`workflow.flows`" + ` declares in anchors.yaml,
or Anchors' own when it declares none —: each column by id and name with its roles (initial,
final with its resolution, active, waiting, claims, needs a person, review, backlog, the WIP
limit, the branch it must be worked on), and each move with who may make it and what it requires.

--json writes them in anchors.workflow/v1 (the board carries the same under ` + "`workflows`" + `);
--yaml writes them as the block to paste under ` + "`workflow:`" + ` in anchors.yaml, the start of a
project's own flow. ` + "`anchors guide workflow`" + ` explains every role and requirement.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			flows := cfg.FlowsOf()
			switch {
			case asJSON:
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]any{"protocol": WorkflowProtocol,
					"contracts": map[string]string{boardproto.WorkflowContract: boardproto.ResourceVersion},
					"declared":  cfg.FlowsDeclared(), "flows": flows})
			case asYAML:
				enc := yaml.NewEncoder(os.Stdout)
				enc.SetIndent(2)
				return enc.Encode(map[string]any{"flows": flows})
			}
			printFlows(flows, cfg.FlowsDeclared())
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the flows in anchors.workflow/v1")
	cmd.Flags().BoolVar(&asYAML, "yaml", false, "write the flows as the block to paste under `workflow:` in anchors.yaml")
	return cmd
}

// printFlows is each flow as a person reads it: its columns with their roles, its moves with
// who may make them and what they require.
func printFlows(flows []config.Flow, declared bool) {
	if !declared {
		fmt.Println(i18n.T("workflow.default_note"))
	}
	for _, f := range flows {
		fmt.Printf("\n%s (%s)%s\n", f.Name, f.ID, map[bool]string{true: " — default", false: ""}[f.Default])
		if a := f.AppliesTo; a != nil {
			fmt.Printf("  %s\n", i18n.T("workflow.applies", strings.Join(append(append([]string{}, a.Kinds...), a.Labels...), ", ")))
		}
		if b := f.Branches; b != nil {
			fmt.Printf("  %s\n", i18n.T("workflow.branches", orDash(strings.Join(b.Only, ", ")), orDash(strings.Join(b.Never, ", "))))
		}
		for _, c := range f.Columns {
			fmt.Printf("  [%s] %s — %s\n", c.ID, c.Name, strings.Join(columnRoles(c), ", "))
		}
		for _, t := range f.Moves {
			line := fmt.Sprintf("  %s → %s  %s (%s)", strings.Join(t.From, "|"), t.To, t.Name, t.ID)
			if len(t.Who) > 0 {
				line += "  who: " + strings.Join(t.Who, ", ")
			}
			if len(t.Requires) > 0 {
				var rs []string
				for _, r := range t.Requires {
					rs = append(rs, requirementText(r))
				}
				line += "  requires: " + strings.Join(rs, ", ")
			}
			fmt.Println(line)
		}
	}
}

func columnRoles(c config.FlowColumn) []string {
	roles := []string{c.Category}
	add := func(on bool, s string) {
		if on {
			roles = append(roles, s)
		}
	}
	add(c.Initial, "initial")
	add(len(c.InitialFor) > 0, "initial for "+strings.Join(c.InitialFor, "/"))
	add(c.Final, "final: "+c.Resolution)
	add(c.Active, "active")
	add(c.Claims, "claims")
	add(c.NeedsPerson, "needs a person")
	add(c.Review, "review")
	add(c.Backlog, "backlog")
	add(c.WIP > 0, fmt.Sprintf("wip %d", c.WIP))
	add(c.Branch != "", "branch "+c.Branch)
	return roles
}

func requirementText(r config.FlowRequirement) string {
	switch {
	case r.Check != "":
		return r.Check
	case r.Gate != "":
		clean, scope := r.Clean, r.Scope
		if clean == "" {
			clean = "fail"
		}
		if scope == "" {
			scope = "card"
		}
		return fmt.Sprintf("gate %s clean to %s on the %s", r.Gate, clean, scope)
	}
	return "branch " + r.Branch
}
