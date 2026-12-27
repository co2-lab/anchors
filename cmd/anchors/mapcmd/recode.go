// @anchors
//   code: RCCMR
//   ref: RCDEO

package mapcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/recode"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// `anchors recode <antigo> <novo>` renomeia um código de identidade e propaga a troca
// por todas as superfícies textuais (header code:/ref:, scenario-codes, refs cruzadas)
// em TODO o projeto. Dry-run por padrão; --apply grava e reconstrói o mapa.
//
// É a base da estabilidade REVERSÍVEL do código: antes, renomear à mão espalhava
// resíduo (o app de referência tem um TXDT→TCDT incompleto que prova isso). Este comando fecha essa
// lacuna. O prefixo de testID e o rename de ARQUIVOS seguem o dialeto que o projeto
// declara em `recode:` no anchors.yaml; sem ele, só o texto muda.
func newRecodeCmd() *cobra.Command {
	var root string
	var apply bool
	cmd := &cobra.Command{
		Use:   "recode <old|file> <new>",
		Short: "Rename an identity code and propagate it across the project",
		Long: `Swaps an identity code (e.g. TCDT → TCTX) across every surface:
  • the @anchors header (code:/ref:, comma-separated lists included);
  • derived scenario-codes (CODEX-B01, CODEX-S02, CODE-DS-*, CODEX-VR, CODE-FP01b…);
  • bare mentions of the code in cross-references from other units.

DRY-RUN by default: shows each occurrence classified, writes nothing. --apply writes and
rebuilds the map (the graph is reindexed from the headers, the source of truth).

It also renames (git mv) every file whose name holds the code on its boundaries
(` + "`ABCDX-S01.yaml`" + `, ` + "`Screen.ABCDX-VR-01.png`" + `), and follows the rule and scenario codes into
the versioned files the map does not govern (a runner script, the progress file).

When anchors.yaml declares a ` + "`recode:`" + ` block, it also:
  • swaps the testID prefixes derived from the code (recode.test_id: lower, and
    recode.test_id_forms: templates such as ":{{lower:4}}");
  • renames the files whose name matches recode.file_patterns for the code.
Without a testID convention, the testIDs are left, counted, and the block to declare is shown.

Applied, the proofs follow the codes — the scenarios proven under OLD are proven under NEW —,
and every file it rewrote keeps its evidence: the recode swapped codes and nothing else.

Validates: NEW must not already belong to another unit (collision); OLD must exist; both
must have a length declared in code_lengths.

OLD may be given as a file of the unit: its code is read from the map.

  anchors recode TCDT TCTX            # dry-run: what would change
  anchors recode src/TextCard.tsx TCTX  # the same, naming a file of the unit
  anchors recode TCDT TCTX --apply    # applies + rebuilds the map`,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) == 1 {
				return fmt.Errorf("recode takes the code to rename (or a file of its unit) and the new code — `anchors code \"<name>\"` gives a free one")
			}
			return cobra.ExactArgs(2)(c, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			// A file of the unit names its code: the map says it.
			if code, ok, err := unitCodeOfFile(absRoot, args[0]); err != nil {
				return err
			} else if ok {
				fmt.Fprintf(os.Stderr, "· %s is of the unit %s\n", args[0], code)
				args[0] = code
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load %s: %w", config.DefaultFile, err)
			}
			old, new := strings.ToUpper(args[0]), strings.ToUpper(args[1])

			plan, err := recode.BuildPlan(absRoot, cfg, old, new)
			if err != nil {
				return err
			}

			// Relatório (dry-run e apply mostram o plano).
			fmt.Printf("recode %s → %s: %d file(s), %d content substitution(s)", plan.Old, plan.New, len(plan.Files), plan.Total)
			if plan.TestIDs > 0 {
				fmt.Printf(", %d testID(s)", plan.TestIDs)
			}
			if len(plan.Renames) > 0 {
				fmt.Printf(", %d file(s) to rename", len(plan.Renames))
			}
			fmt.Print("\n\n")
			for _, fc := range plan.Files {
				byKind := map[string]int{}
				for _, o := range fc.Occurrences {
					byKind[o.Kind]++
				}
				fmt.Printf("  %s\n", fc.Path)
				for _, k := range []string{"header", "scenario-code", "bare-ref"} {
					if byKind[k] > 0 {
						fmt.Printf("      %-14s %d\n", k, byKind[k])
					}
				}
			}
			if len(plan.Renames) > 0 {
				fmt.Println("\n  rename (git mv):")
				for _, r := range plan.Renames {
					fmt.Printf("      %s → %s\n", r.From, r.To)
				}
			}
			if plan.TestIDLegacy != "" {
				fmt.Printf("\n  ⚠ %s\n", plan.TestIDLegacy)
			}
			if plan.TestIDUndeclared > 0 {
				fmt.Printf("\n  ⚠ %d testID(s) start with %q, and anchors.yaml declares no testID convention: the recode leaves them.\n", plan.TestIDUndeclared, strings.ToLower(plan.Old)+"-")
				fmt.Println("    Declare how the project derives testIDs from a code, and run the recode again:")
				fmt.Println("      recode:")
				fmt.Println("        test_id: lower                    # the code in lower case: abcdx-…")
				fmt.Println("        test_id_forms: [\":{{lower:4}}\"]  # more forms, if the project has them")
			}
			for _, f := range plan.FormsRefused {
				fmt.Printf("\n  ⚠ testID form %s: left out, renaming it would rename that unit's testIDs too\n", f)
			}
			fmt.Println()

			if !apply {
				fmt.Println("(dry-run — nothing was written. Review the above and run with --apply to write.)")
				return nil
			}

			n, err := plan.Apply(absRoot)
			if err != nil {
				// O recode aplica em MASSA, e o Apply para no primeiro problema. Sair só
				// com o erro esconderia o que já aconteceu: o disco ficou num estado
				// intermediário — parte aplicada, parte não, e o mapa apontando para a
				// forma antiga. Quem não souber disso vai reexecutar sobre um projeto
				// meio convertido.
				if n > 0 {
					fmt.Printf("⚠ %d file(s) had ALREADY been changed before the failure.\n", n)
					fmt.Println("  the project is half converted and the map still describes the old form.")
					fmt.Println("  review with `git status` before running again.")
				}
				return err
			}
			fmt.Printf("✓ %d file(s) rewritten.\n", n)

			// Reconstrói o mapa a partir dos headers (fonte da verdade) — não edita o
			// graph por regex, para não perpetuar divergências header↔graph.
			files, serr := scan.Walk(absRoot, cfg)
			if serr != nil {
				return fmt.Errorf("map rebuild (scan): %w", serr)
			}
			g := mapx.Build(files, cfg, gitmeta.AllCommitDates(absRoot))
			mapPath := filepath.Join(absRoot, mapx.DefaultPath)
			// O rebuild segue o do `map build`: carrega o mapa anterior e preserva o que
			// os headers não contêm — carimbos e julgamentos das arestas que sobreviveram,
			// e o grafo de FLUXO, que só o `process build` preenche. Antes o recode
			// construía do zero e salvava: todo julgamento de IA e o fluxo inteiro sumiam
			// em silêncio (medido: julgamentos 1→0, flow nil).
			var perdidos string
			if err := mapx.WithLock(mapPath, func() error {
				if anterior, lerr := mapx.Load(mapPath); lerr == nil {
					mapx.FollowMoves(g, anterior, gitmeta.Renames(absRoot))
					// The recode swapped codes and nothing else: the proofs follow the
					// codes, and the files it rewrote keep their evidence.
					mapx.CarryRecode(anterior, map[string]string{plan.Old: plan.New}, plan.Revisions(),
						fmt.Sprintf("recode %s → %s: only the code's citations swapped", plan.Old, plan.New), gitmeta.Today())
					mapx.PreserveStamps(g, anterior)
					g.Flow = anterior.Flow
					perdidos = stampLossWarning(anterior, g)
				}
				if serr := mapx.Save(g, mapPath); serr != nil {
					return fmt.Errorf("map rebuild (save): %w", serr)
				}
				return nil
			}); err != nil {
				return err
			}
			fmt.Printf("✓ map rebuilt (%d nodes).\n", len(g.Nodes))
			if perdidos != "" {
				fmt.Print(perdidos)
			}
			fmt.Println("  check it with `anchors check --all`.")
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&apply, "apply", false, "writes the changes (without this, it is a dry-run)")
	return cmd
}

// unitCodeOfFile is the unit code of a file the arg names, read from the map; false when the
// arg names no file — it is a code.
func unitCodeOfFile(absRoot, arg string) (string, bool, error) {
	if !strings.ContainsAny(arg, "/.\\") {
		return "", false, nil
	}
	rel := relTo(absRoot, arg)
	if _, err := os.Stat(filepath.Join(absRoot, filepath.FromSlash(rel))); err != nil {
		return "", false, nil
	}
	g, err := mapx.LoadGraphOnly(filepath.Join(absRoot, mapx.DefaultPath))
	if err != nil {
		return "", false, fmt.Errorf("load map: %w (run `anchors map build`)", err)
	}
	n := g.Node(rel)
	if n == nil || n.Code == "" {
		return "", false, fmt.Errorf("%s holds no unit code in the map — `anchors map build` registers it, or name the code", rel)
	}
	return n.Code, true, nil
}
