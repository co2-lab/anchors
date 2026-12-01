// @anchors
//   code: MCCMR
//   ref: MDCMR

package ops

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/spf13/cobra"
)

// A module is a package of gates for one area of conformance (CNFGO-B89). `anchors module` says
// what each one holds and how a project adopts it: the gates to declare, the method guide in
// effect, and the block that adopts it with its severity lowered, so a project sees where the
// module would bar before it bars. It writes nothing: the project pastes what it takes.

func newModuleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "module",
		Short: "Say the conformance modules, the gates each holds, and the block that adopts one",
	}
	cmd.AddCommand(newModuleListCmd(), newModuleShowCmd())
	return cmd
}

func newModuleListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the modules Anchors has, with how many gates each holds",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var names []string
			for m := range config.ModuleGates {
				names = append(names, m)
			}
			sort.Strings(names)
			for _, m := range names {
				fmt.Fprintf(cmd.OutOrStdout(), "%s  %d gate(s)\n", m, len(config.ModuleGates[m]))
			}
			return nil
		},
	}
}

func newModuleShowCmd() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "show <module>",
		Short: "Show a module's gates, its method guide in effect, and the block that adopts it with its severity lowered",
		Long: "Shows each gate of the module — what it measures, the kinds of layer it reads, whether the project\n" +
			"already declares it —, the method guide its judgments read (the project's `method:`, else the one\n" +
			"Anchors ships), and the anchors.yaml block that adopts it: the module with `severity: { fail: inform }`,\n" +
			"so its gates inform where they would bar, and the gates the project does not declare yet. The\n" +
			"record layers are the project's to declare (kind adr, decision, requirement…, with code_pattern):\n" +
			"Anchors proposes no structure. Nothing is written.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			gates, ok := config.ModuleGates[name]
			if !ok {
				var names []string
				for m := range config.ModuleGates {
					names = append(names, m)
				}
				sort.Strings(names)
				return fmt.Errorf("no module %q (Anchors has: %s)", name, strings.Join(names, ", "))
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if errors.Is(err, fs.ErrNotExist) {
				cfg, err = &config.Config{}, nil
			}
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			printModule(cmd.OutOrStdout(), name, gates, cfg)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	return cmd
}

// moduleKinds say, by module, the kinds of record layer its gates read and what each declares.
var moduleKinds = map[string]string{
	"architecture": "kind adr, decision, requirement, principle or premise, with the pattern of their codes (code_pattern)",
	"risk":         "kind risk, threat, vulnerability or data-class, with the pattern of their codes (code_pattern) and the header of each field\n(columns:); a risk layer its scale, respond_at and owners, a vulnerability layer its severities and deadlines",
}

// printModule says the module's gates, its method in effect, and the block that adopts it.
func printModule(out io.Writer, name string, gates []string, cfg *config.Config) {
	catalog := map[string]config.Gate{}
	for _, g := range initx.DefaultGates(map[string]bool{"spec": true, "feature": true, "test": true, "code": true, "guide": true, "plan": true}, false) {
		catalog[g.Name] = g
	}
	declared := map[string]bool{}
	for _, g := range cfg.Gates {
		declared[g.Name] = true
	}
	fmt.Fprintf(out, "%s — %d gate(s)\n\n", name, len(gates))
	var missing []config.Gate
	for _, n := range gates {
		g := catalog[n]
		mark := "  "
		if declared[n] {
			mark = "✓ "
		} else {
			missing = append(missing, g)
		}
		kind := ""
		if g.IsJudgment() {
			kind = " (judgment)"
		}
		fmt.Fprintf(out, "%s%s%s on %s\n    %s\n", mark, n, kind, strings.Join(g.On, ", "), g.Measures)
	}
	method := cfg.MethodOf(name)
	if method != "" {
		source := "the project's"
		if cfg.Modules[name].Method == "" {
			source = "the one Anchors ships"
		}
		fmt.Fprintf(out, "\nmethod guide: %s (%s)\n", method, source)
	}
	fmt.Fprintf(out, "\nTo adopt it, its gates informing where they would bar:\n\nmodules:\n  %s:\n    severity: { fail: inform, pending: inform }\n", name)
	if len(missing) > 0 {
		fmt.Fprintln(out, "gates:")
		// A gate named alone takes the rest from the catalog: what it checks, where, and the
		// question of a judgment.
		for _, g := range missing {
			fmt.Fprintf(out, "  - name: %s\n", g.Name)
			if !g.IsJudgment() {
				fmt.Fprintln(out, "    blocking: true")
			}
		}
	}
	fmt.Fprintf(out, "\nThe record layers are yours to declare — %s.\nRemove the severity once the gates are green, to bar.\n", moduleKinds[name])
}
