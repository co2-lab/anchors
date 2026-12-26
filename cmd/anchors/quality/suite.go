// @anchors
//   code: STCME
//   ref: STPRS

package quality

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/cmd/anchors/mapcmd"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/spf13/cobra"
)

// `anchors test` e `anchors mutation` são PROXIES: o comando é do projeto, declarado no
// anchors.yaml, e o Anchors só o executa e amarra o relatório ao mapa.
//
// Por que existem, se o projeto já sabe rodar `yarn test`: porque produzir sinal eram
// dois passos, e o segundo era esquecível. Quem roda a ferramenta e não chama
// `anchors ingest` vê o gate continuar acusando "sem sinal ingerido", como se a rodada
// não tivesse acontecido — falha silenciosa e no lado errado (parece pendência de
// qualidade, é pendência de processo). Medido num projeto real: 1008 das 1011
// pendências do `check --all` eram sinal ausente, não teste ruim.
//
// O que o Anchors NÃO faz aqui, deliberadamente: conhecer a stack. Ele não sabe o que é
// jest, pytest ou go test, não monta linha de comando, não interpreta saída. Se o
// projeto não declarou, ele não adivinha — mostra como declarar e sai. A alternativa
// (embutir convenções de runner) seria o framework decidindo a stack do projeto, que é
// exatamente o que os gates externos já provaram desnecessário: o `run:` é do projeto e
// o Anchors o executa sem saber o que é eslint.

func newTestCmd() *cobra.Command {
	return newSuiteCommand(suiteCommand{
		nome:  "test",
		curto: "Run the test suites declared in anchors.yaml and ingest the reports",
		secao: "tests",
		exemplo: `tests:
  - workspace: backend
    layer: unit
    run: "yarn test:unit"
    run_changed: "yarn test:unit --findRelatedTests {{files}}"
    junit: "packages/backend/test-output/junit/unit.xml"
    lcov: "packages/backend/test-output/coverage/lcov.info"
  - layer: integration
    run: "yarn test:integration"
    junit: "packages/backend/test-output/junit/integration.xml"
  - layer: e2e
    run: "yarn e2e"
    junit: "apps/mobile/test-output/junit/e2e.xml"`,
		usoLongo: `Runs what the PROJECT declared in ` + "`tests:`" + ` and ingests what the run left behind.

  anchors test                    every declared layer: its STALE files, whatever their last
                                  result, and the never measured (each suite's run_changed: receives them)
  anchors test --all              every file, through run: — the whole run
  anchors test --include-fresh    also the fresh files below the minimum
  anchors test --budget 60s       fastest first, until the time is spent
  anchors test unit               unit only
  anchors test unit integration   more than one, in the file's order
  anchors test -w backend         filters by workspace (monorepo)
  anchors test --changed a.ts     INCREMENTAL: only the impact path of what changed
  anchors test --then check       on passing, charges the gates with the signal still fresh

Two modes, the same as check's: FULL (without --changed) runs the "run:"; INCREMENTAL
runs the "run_changed:", which receives in {{files}} the files of the impact path -
the SAME cut that "check --changed" uses, so the two do not disagree about what
your commit moves.

Anchors does not know how to run a test — the stack is the project's. It executes the declared ` + "`run:`" + `
and binds the ` + "`junit:`" + `/` + "`lcov:`" + ` to the map, which is the step that usually gets forgotten.`,
	})
}

func newMutationCmd() *cobra.Command {
	return newSuiteCommand(suiteCommand{
		nome:  "mutation",
		curto: "Run the mutation suites declared in anchors.yaml and ingest the reports",
		secao: "mutation",
		exemplo: `mutation:
  - layer: unit
    run: "cd packages/backend && npx stryker run --mutate {{target}}"
    run_changed: "cd packages/backend && npx stryker run --mutate {{files}}"
    report: "packages/backend/reports/mutation/mutation.json"
    scope: full`,
		usoLongo: `Runs what the PROJECT declared in ` + "`mutation:`" + ` and ingests the report.

  anchors mutation                          only the files stale and below the floor, and the never measured
  anchors mutation --all                    every file, through run:
  anchors mutation --budget 10m             fastest first, one file per run, until the time is spent
  anchors mutation unit                     unit only
  anchors mutation unit --target x/y.ts     fills {{target}} in the declared command
  anchors mutation --changed x/y.ts         INCREMENTAL: mutates the impact path
  anchors mutation unit --then check        on passing, charges the gates next

In incremental mode, {{files}} receives only the CODE nodes: mutation alters the rule, and mutating
the test would invert the experiment - the test is the measuring instrument, not the object.

Mutation answers what coverage does not: change the line — does the test notice? A
SURVIVING mutant is a line nobody proves.

Mind the ` + "`scope:`" + `: with ` + "`isolated`" + ` and ` + "`full`" + ` both ingested, the gate judges by the
ISOLATED one, which is far harsher — it is the one that says whether the unit's test proves the unit,
instead of it being proven by the dependents.

A file the tool finds nothing to mutate in — a layout of metadata, a re-export — is measured too:
a report that lists it with no mutant, or omits a file it was handed, records it at its revision,
and the gate skips it. Stryker writes such a report. Only for a tool that writes NO report when it
finds nothing to mutate, ` + "`nothing_to_mutate:`" + ` is the phrase that tool prints then, as a regular
expression — check your tool's own output —, and a targeted run that passes, writes no report and
prints it records its files the same way. A run that stops with "no tests were executed" is not
one: it found a mutant and no test to run it, and the honest answer is a test.`,
	})
}

// positionalFiles are the arguments given after a command's flags, read as files of the project:
// `--changed a b c` hands the shell's `b` and `c` to the command as arguments, and they join the
// list as the comma would. Each must name a file — from the project root or from where the
// command runs —: one that names none is refused with the others, never dropped. Measured on
// a project: `check --changed a b c` judged `a` alone and read green over 1728 files it never read.
func positionalFiles(absRoot, command string, args []string) ([]string, error) {
	var files, unknown []string
	// A folder names the governed files it holds: the map's nodes inside it.
	if hasFolder(absRoot, args) {
		g, _ := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
		args = common.ExpandFolders(absRoot, args, g)
	}
	for _, a := range args {
		// The map and its signals are Anchors' own files, never judged: the pre-commit stages
		// them apart — a signal delta then lives in the index alone — and hands the staged list
		// over, so one there is skipped, not refused (measured on this project: a partial
		// commit was barred by its own delta).
		if rel := filepath.ToSlash(filepath.Clean(a)); rel == mapx.DefaultPath || rel == mapx.SignalsFile || mapx.IsSignalsPath(rel) {
			continue
		}
		if f, ok := projectFile(absRoot, a); ok {
			files = append(files, f)
			continue
		}
		unknown = append(unknown, a)
	}
	if len(unknown) > 0 {
		shown := unknown
		if len(shown) > 3 {
			shown = shown[:3]
		}
		more := ""
		if len(unknown) > len(shown) {
			more = fmt.Sprintf(" (+%d)", len(unknown)-len(shown))
		}
		return nil, fmt.Errorf("`anchors %s` takes files after its flags, and %d argument(s) name no file: %s%s",
			command, len(unknown), strings.Join(shown, " "), more)
	}
	return files, nil
}

// hasFolder says whether an argument names a folder.
func hasFolder(absRoot string, args []string) bool {
	for _, a := range args {
		if st, err := os.Stat(filepath.Join(absRoot, filepath.FromSlash(common.RelTo(absRoot, a)))); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

// projectFile is the argument as a path the commands read — relative to the root when it names a
// file there, absolute when it names one from where the command runs —, and whether it names a
// file at all.
func projectFile(absRoot, arg string) (string, bool) {
	if !filepath.IsAbs(arg) {
		if st, err := os.Stat(filepath.Join(absRoot, filepath.FromSlash(arg))); err == nil && !st.IsDir() {
			return filepath.ToSlash(filepath.Clean(arg)), true
		}
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", false
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		return abs, true
	}
	return "", false
}

// suiteCommand descreve o que muda entre `test` e `mutation` — o resto é idêntico, e
// duplicar os dois faria a mensagem de "não configurado" divergir com o tempo.
type suiteCommand struct {
	nome     string
	curto    string
	secao    string // o nome da seção no anchors.yaml, usado nas mensagens
	exemplo  string // o bloco YAML que se mostra a quem não configurou
	usoLongo string
}

func newSuiteCommand(cs suiteCommand) *cobra.Command {
	var root, target, then string
	var workspaces, changed, escopos []string
	var budget time.Duration
	var all, full, asJSON, skipFresh bool
	var picked runSelection
	cmd := &cobra.Command{
		Use:   cs.nome + " [layers...]",
		Short: cs.curto,
		Long:  cs.usoLongo,
		RunE: func(cmd *cobra.Command, args []string) error {
			view = suiteView{short: !full}
			if asJSON {
				// The answer is the only thing on stdout: what the run says goes to stderr.
				out := os.Stdout
				os.Stdout = os.Stderr
				defer func() {
					os.Stdout = out
					runs := view.runs
					if runs == nil {
						runs = []suiteRun{}
					}
					_ = printJSON(out, struct {
						Protocol string     `json:"protocol"`
						Suites   []suiteRun `json:"suites"`
					}{"anchors." + cs.nome + "/v1", runs})
				}()
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load %s: %w", config.DefaultFile, err)
			}

			declaradas := cfg.Tests
			if cs.secao == "mutation" {
				declaradas = cfg.Mutation
			}
			if len(declaradas) == 0 {
				printHowToConfigure(cs)
				return fmt.Errorf("no suite declared in `%s:` in %s", cs.secao, config.DefaultFile)
			}

			// An argument names a layer when one is declared by that name, and a file of the
			// project otherwise: the file joins `--changed`, as the comma would.
			var layers []string
			for _, a := range args {
				if slices.Contains(config.DeclaredLayers(declaradas), a) {
					layers = append(layers, a)
				} else if f, ok := projectFile(absRoot, a); ok {
					changed = append(changed, f)
				} else {
					layers = append(layers, a)
				}
			}
			if changed, err = common.ResolveChanged(absRoot, changed); err != nil {
				return err
			}
			sel, ausentes := config.SelecionaSuites(declaradas, layers, workspaces, escopos)
			if len(ausentes) > 0 {
				return fmt.Errorf("not declared in `%s:`: %s\n  declared layers:     %s\n  declared workspaces: %s\n  declared scopes:     %s\n  (an argument is a declared layer or a file of the project)",
					cs.secao, strings.Join(ausentes, ", "),
					strings.Join(config.DeclaredLayers(declaradas), ", "),
					joinOrDash(config.DeclaredWorkspaces(declaradas)),
					joinOrDash(config.DeclaredScopes(declaradas)))
			}
			// Combinação válida mas vazia não é erro de digitação — é "não existe essa
			// suíte". Dizer isso com clareza evita a leitura de que o comando rodou e
			// tudo passou, que é o que um silêncio com exit 0 comunicaria.
			if len(sel) == 0 {
				return fmt.Errorf("no suite matches layer(s) %s, workspace(s) %s and scope(s) %s in `%s:`",
					joinOrDash(layers), joinOrDash(workspaces), joinOrDash(escopos), cs.secao)
			}

			// The way the files are chosen is settled before anything loads or runs.
			if budget > 0 && len(changed) > 0 {
				return fmt.Errorf("`--budget` and `--changed` choose the files two different ways; use one")
			}
			narrowed := picked.IncludeFresh || picked.IncludePassing || picked.SkipUnmeasured
			if all && (len(changed) > 0 || narrowed) {
				return fmt.Errorf("`--all` runs every file; it does not combine with `--changed` or with the state flags")
			}
			if len(changed) > 0 && narrowed {
				return fmt.Errorf("`--changed` runs the impact path as it is; the state flags choose among the files instead — use one")
			}
			// By default a run takes only what is stale and below the minimum, and what was
			// never measured — see runSelective. `--all`, `--changed` and `--target` choose
			// the files their own way.
			if !all && len(changed) == 0 && target == "" {
				if err := runSelective(cs, sel, cfg, absRoot, target, budget, picked); err != nil {
					return err
				}
				return runChained(then, absRoot, nil)
			}

			// O caminho de impacto sai da MESMA função que o `check --changed` usa: se
			// as duas divergissem, "os gates que o meu commit move" e "os testes que o
			// meu commit move" passariam a ser conjuntos diferentes, e o incremental
			// deixaria de ser confiável exatamente onde ele é a única defesa.
			var alvos []string
			if len(changed) > 0 {
				g, mapErr := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
				if mapErr != nil {
					return fmt.Errorf("load map: %w (run `anchors map build`)", mapErr)
				}
				tests, others := splitChangedTests(g, absRoot, changed)
				var nodes []mapx.Node
				if len(others) > 0 {
					var selErr error
					if nodes, _, selErr = selectNodes(g, cfg, false, others, absRoot); selErr != nil {
						// Every file outside the layers is a change no test is about: nothing
						// to run, not a failure — `close` stopped at its tests on a commit of
						// CI files alone (reported from a project).
						var ng common.ErrNotGoverned
						if !errors.As(selErr, &ng) {
							return selErr
						}
						if len(tests) == 0 {
							fmt.Printf("· %s\nthe impact path reaches no code or test file — nothing to run.\n", selErr)
							return nil
						}
						nodes = nil // the changed tests still run
					}
				}
				nodes = append(tests, keepChangedCode(nodes, others, absRoot, cs.secao)...)
				alvos = impactFiles(nodes, cs.secao, absRoot)
				// The captures a change reaches through what their unit depends on — a hook
				// the screen reads — are not on the impact path, which follows the spec, not
				// the code's dependencies: they join it here.
				if cs.secao != "mutation" {
					var rels []string
					for _, c := range changed {
						rels = append(rels, common.RelTo(absRoot, c))
					}
					for _, t := range g.CapturesReaching(rels) {
						abs := filepath.ToSlash(filepath.Join(absRoot, filepath.FromSlash(t)))
						if !slices.Contains(alvos, abs) {
							alvos = append(alvos, abs)
						}
					}
				}
				if len(alvos) == 0 {
					fmt.Printf("the impact path reaches no %s file — nothing to run.\n",
						map[bool]string{true: "code", false: "code or test"}[cs.secao == "mutation"])
					return nil
				}
				if skipFresh && cs.secao != "mutation" {
					if ok, why := freshEvidence(g, absRoot, alvos, changed); ok {
						fmt.Println("· tests skipped: " + why)
						return runChained(then, absRoot, changed)
					}
				}
				fmt.Printf("incremental: %d file(s) on the impact path\n\n", len(alvos))
			}

			if budget > 0 {
				if err := runWithBudget(cs, sel, absRoot, target, budget); err != nil {
					return err
				}
				return runChained(then, absRoot, nil)
			}
			if err := runSuites(cs, sel, absRoot, target, alvos); err != nil {
				return err
			}
			// O encadeamento é OPT-IN e só acontece depois do sucesso: um `check` sobre
			// sinal que não foi produzido diria o mesmo de antes, e um sobre suíte que
			// falhou culparia o gate por um teste vermelho.
			return runChained(then, absRoot, changed)
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringSliceVarP(&workspaces, "workspace", "w", nil, "filters by the declared WORKSPACE (backend, mobile…) — repeatable or comma-separated. Combines with the layers: `anchors "+cs.nome+" unit -w backend`")
	// Sem `--scope`, roda TODOS os escopos declarados — e é o default certo: é o par
	// isolado+completo que produz a leitura de acoplamento do gate, e pedir dois comandos
	// para obtê-la devolveria o passo manual que estes comandos vieram eliminar.
	cmd.Flags().StringSliceVar(&escopos, "scope", nil, "filters by the declared SCOPE (`isolated`, `full`) — only on mutation. Without this, runs whichever are declared")
	cmd.Flags().StringVar(&target, "target", "", "target that replaces `{{target}}` in the declared `run:` (e.g. the file to mutate)")
	cmd.Flags().StringSliceVar(&changed, "changed", nil, "INCREMENTAL mode: changed file(s) — runs the `run_changed:` over the union of the impact paths, the same slice as `check --changed`. Repeat it, separate with commas, or list the files after the flags (an argument that is no declared layer and names a file joins this list). Alone, with no file: the files the worktree changed against HEAD")
	common.ChangedFlagDefault(cmd)
	cmd.Flags().BoolVar(&all, "all", false, "run every file of the suites through `run:`, whatever their state — the whole run, as before the state selection")
	cmd.Flags().BoolVar(&picked.IncludeFresh, "include-fresh", false, "also run files measured at the current version that are below the minimum (by default only STALE files below the minimum run)")
	cmd.Flags().BoolVar(&picked.IncludePassing, "include-passing", false, "mutation: also run stale files at the minimum or above (a test run takes every stale file by default); with --include-fresh, fresh passing files too")
	cmd.Flags().BoolVar(&picked.SkipUnmeasured, "skip-unmeasured", false, "leave out the files never measured (by default they run)")
	cmd.Flags().DurationVar(&budget, "budget", 0, "run the files FASTEST FIRST, in batches through `run_changed:`, until this much time is spent (e.g. 60s, 10m); the rest is left for a later run. The order comes from the times recorded by earlier runs; files never timed go last")
	cmd.Flags().BoolVar(&full, "full", false, "stream the runner's output live; without it each run's output goes to .anchors/"+cs.nome+"-<layer>.log and the screen gets one line per suite, with the failing tests and their message")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors."+cs.nome+"/v1 when it ends — each suite's command, result, counts, failures and log —, everything else going to stderr")
	cmd.Flags().StringVar(&then, "then", "", "on PASSING, chains Anchors commands: `check`, `coverage` (separate by comma). Opt-in — without this, it runs and stops")
	if cs.secao != "mutation" {
		cmd.Flags().BoolVar(&skipFresh, "skip-fresh", false, "with --changed: run nothing when every test the change can break already holds passing evidence at the staged tree — ingested from a run elsewhere; `anchors close` passes it")
	}
	return cmd
}

// runSuites executa cada suíte e ingere o que ela deixou. Para na primeira que falhar:
// as camadas costumam depender umas das outras (não faz sentido rodar e2e depois de a
// unit quebrar), e seguir adiante só produziria ruído sobre uma base já vermelha.
func runSuites(cs suiteCommand, suites []config.Suite, absRoot, target string, alvos []string) error {
	for _, s := range suites {
		mine := coveredBy(s, absRoot, alvos)
		if len(alvos) > 0 && len(mine) == 0 {
			fmt.Printf("[%s%s] the impact path reaches none of this suite's `paths:` — nothing to run\n\n", workspaceLabel(s), s.Layer)
			continue
		}
		junit, lcov, mutation := absPath(absRoot, s.JUnit), absPath(absRoot, s.Lcov), absPath(absRoot, s.Report)
		// An impact path too long for one command line runs in batches, each ingested as a
		// partial run, the way a budget's batches are. Refusing it left the agent to run the
		// whole suite and ingest it by hand (reported from a project: a change to files every test
		// imports gave 138 thousand characters over a ceiling of 100 thousand).
		teto := suiteArgvLimit()
		batches := [][]string{mine}
		if len(mine) > 1 {
			if whole, err := pickCommand(s, mine, target); err == nil && len(whole) > teto {
				batches = argvBatches(s, mine, teto)
				fmt.Printf("[%s%s] the impact path takes %d characters, over this platform's ceiling of %d: it runs in %d batches, each ingested as a partial run\n\n",
					workspaceLabel(s), s.Layer, len(whole), teto, len(batches))
			}
		}
		for i, batch := range batches {
			linha, err := pickCommand(s, batch, target)
			if err != nil {
				return fmt.Errorf("layer %q: %w", s.Layer, err)
			}
			fmt.Printf("━━━ %s [%s%s%s]%s ━━━\n%s\n\n", cs.nome, workspaceLabel(s), s.Layer, scopeLabel(s), batchLabel(i, len(batches), batch), linha)

			if len(linha) > teto {
				return fmt.Errorf("layer %q: the command line came out with %d characters (ceiling %d on this platform).\n"+
					"  One invocation cannot take it. Run the full mode, narrow the --changed,\n"+
					"  or adjust ANCHORS_ARGV_MAX if you know your shell can take it",
					s.Layer, len(linha), teto)
			}

			task := "test"
			if cs.secao == "mutation" {
				task = "mutation"
			}
			release := admitRun(absRoot, task, s, batch)
			inicio := time.Now()
			sampler := sampleLoad()
			said, logPath, errRun := execSuite(cs, s, linha, absRoot)
			peak, measured := sampler.Stop()

			// A ingestão acontece MESMO se o comando saiu != 0, e essa é a regra menos
			// óbvia daqui. Um runner sai != 0 exatamente quando há o que reportar: o jest
			// quando um teste falha, o Stryker quando o score fica abaixo do próprio
			// `thresholds.break`. Pular a ingestão nesse caso deixaria justamente a unidade
			// PROBLEMÁTICA sem sinal no mapa — o gate seguiria dizendo "sem sinal ingerido"
			// sobre a única que já se sabe ruim, e o vermelho pareceria ausência de medida.
			//
			// O relatório é a evidência do que aconteceu, não um prêmio por ter passado.
			// The files a targeted mutation run handed to the tool: one its report omits gave no
			// mutant (see mapcmd.MutationTargets).
			mapcmd.MutationTargets = nil
			if mutation != "" {
				mapcmd.MutationTargets = batch
				if target != "" {
					mapcmd.MutationTargets = []string{target}
				}
			}
			if len(alvos) > 0 {
				mapcmd.CoverageTargets = batch
			}
			report := standInReport(s, mutation, said, errRun, inicio)
			errIngest := ingestIfRecent(absRoot, junit, lcov, report, s, inicio, len(alvos) > 0)
			if report != mutation {
				_ = os.Remove(report)
			}
			release()
			mapcmd.MutationTargets, mapcmd.CoverageTargets = nil, nil
			if err := errIngest; err != nil {
				return fmt.Errorf("layer %q: ingest report: %w", s.Layer, err)
			}
			if errRun != nil && mutation == "" {
				passes, err := retryOnLoad(s, absRoot, target, junit, lcov, peak, measured)
				if err != nil {
					return err
				}
				if passes {
					errRun = nil
				}
			}
			reportRun(s, linha, absRoot, junit, said, logPath, inicio, errRun)
			if errRun != nil {
				return fmt.Errorf("layer %q failed: %w", s.Layer, errRun)
			}
		}

		if junit == "" && lcov == "" && mutation == "" {
			// Dizer isto em voz alta importa: sem relatório declarado o comando vira um
			// atalho de shell, e o gate continua acusando "sem sinal ingerido" — o
			// usuário precisa saber que rodou mas nada foi amarrado ao mapa.
			fmt.Printf("  [%s] passed, but the suite declares no report — nothing was ingested.\n"+
				"  Declare `junit:`/`lcov:` (or `report:`, on mutation) for the signal to reach the map.\n\n", s.Layer)
		}
		fmt.Println()
	}
	return nil
}

// batchLabel names a batch in the run's header, when the impact path was split.
func batchLabel(i, n int, batch []string) string {
	if n < 2 {
		return ""
	}
	return fmt.Sprintf(" batch %d/%d, %d file(s)", i+1, n, len(batch))
}

// ingestIfRecent só ingere o relatório que ESTA rodada produziu. A checagem de mtime
// não é zelo: quando o comando morre antes de escrever (erro de config, dependência
// faltando), o relatório da rodada ANTERIOR continua no disco — ingeri-lo gravaria no
// mapa um número velho como se fosse o de agora, que é pior que não ter número nenhum.
// partial is the incremental mode (`--changed`): the run executed only the impact path, and
// its report must not erase the proof of the tests it did not run.
// mtimeSlack is how far before the run's start a report may be stamped and still be this
// run's. A file system stamps from a clock coarser than the process's — Linux from a tick
// behind `time.Now()`, FAT to two seconds — so a report written in the run's first
// milliseconds can carry a time before the start. A report from an earlier run is older
// than that by the whole run.
const mtimeSlack = 2 * time.Second

func ingestIfRecent(absRoot, junit, lcov, mutation string, s config.Suite, inicio time.Time, partial bool) error {
	// A ingestão vem do `anchors test`: a suíte ACABOU de rodar, e o sinal corresponde a
	// ela. É o que distingue esta chamada de um `ingest` à mão.
	mapcmd.ViaAnchorsTest = true
	defer func() { mapcmd.ViaAnchorsTest = false }()
	recente := func(p string) string {
		if p == "" {
			return ""
		}
		fi, err := os.Stat(p)
		if err != nil {
			fmt.Printf("  [%s] the declared report did not show up: %s\n", s.Layer, p)
			return ""
		}
		if fi.ModTime().Before(inicio.Add(-mtimeSlack)) {
			fmt.Printf("  [%s] report OLDER than this run (%s) — not ingested, so as not to record an earlier number as if it were from now.\n",
				s.Layer, p)
			return ""
		}
		return p
	}
	j, l, m := recente(junit), recente(lcov), recente(mutation)
	if j == "" && l == "" && m == "" {
		return nil
	}
	return mapcmd.IngestArtifacts(absRoot, "", j, l, m, s.Layer, s.Scope, "", partial)
}

// workspaceLabel prefixa o workspace no cabeçalho quando existe. Sem ele, duas suítes
// `unit` de workspaces diferentes imprimem o mesmo título e a saída fica ilegível.
func workspaceLabel(s config.Suite) string {
	if s.Workspace == "" {
		return ""
	}
	return s.Workspace + "/"
}

// scopeLabel sufixa o escopo no cabeçalho. Sem ele, as duas rodadas da mesma unidade
// (isolada e completa) imprimem títulos idênticos e a saída fica ilegível — justamente
// quando as duas rodam em sequência, que é o default.
func scopeLabel(s config.Suite) string {
	if s.Scope == "" {
		return ""
	}
	return " " + s.Scope
}

// pickCommand decide entre os dois modos que o Anchors já tem em toda parte:
// COMPLETO (o projeto inteiro) e INCREMENTAL (só o caminho de impacto do que mudou).
// A simetria com o `check --all` / `check --changed` é o ponto: sem ela, o ciclo de
// quem alterou um arquivo teria um passo barato para os gates e um caro para os testes.
func pickCommand(s config.Suite, alvos []string, target string) (string, error) {
	if len(alvos) == 0 {
		return buildCommand(s.Run, target)
	}
	if strings.TrimSpace(s.RunChanged) == "" {
		// Cair para a rodada completa aqui seria o pior dos mundos: caro, e mentindo
		// sobre o que rodou — o usuário leria "passou" achando que foi o recorte dele.
		return "", fmt.Errorf("the suite declares no `run_changed:` — without it there is no incremental mode.\n"+
			"  Declare the command that receives the files, with {{files}}:\n"+
			"    run_changed: \"%s --findRelatedTests {{files}}\"   (jest example)", firstWord(s.Run))
	}
	linha := strings.ReplaceAll(s.RunChanged, "{{files}}", strings.Join(alvos, " "))
	return buildCommand(linha, target)
}

func firstWord(s string) string {
	if i := strings.IndexByte(strings.TrimSpace(s), ' '); i > 0 {
		return strings.TrimSpace(s)[:i]
	}
	return strings.TrimSpace(s)
}

// impactFiles traduz os nós do caminho de impacto nos ARQUIVOS que fazem sentido
// para cada comando. A filtragem por kind não é opinião sobre a stack: passar um
// `.spec.md` para um runner de teste ou para um mutador não significa nada, e o
// caminho de impacto do Anchors carrega a unidade inteira (spec, feature, teste, código).
//
//   - test:     código e teste — é o que `--findRelatedTests` e equivalentes esperam.
//   - mutation: só código — mutação altera a REGRA; mutar o teste inverteria o
//     experimento (o teste é o instrumento de medida, não o objeto medido).
//
// Os caminhos saem ABSOLUTOS, e isso e decisao, nao descuido. O id do no e relativo a
// raiz, mas o comando declarado quase sempre entra num workspace antes de rodar
// ("cd packages/backend && jest ..."), e ai um caminho relativo a raiz aponta para o
// lugar errado a partir do diretorio do comando. MEDIDO: jest --findRelatedTests com o
// caminho relativo a raiz, rodando DENTRO de packages/backend, achou o teste assim
// mesmo — por leniencia do jest. Outro runner falharia calado, ou rodaria a suite
// inteira achando que nao recebeu recorte. O Anchors nao tem como saber para onde o
// comando vai fazer cd, entao entrega o caminho que vale de qualquer lugar.
func impactFiles(nodes []mapx.Node, secao, absRoot string) []string {
	var out []string
	// ToSlash no fim, e não é cosmético: o comando roda dentro de `sh -c`, onde a barra
	// invertida é ESCAPE. Medido: com o separador nativo, "C:\Users\...\dedup.ts" chega
	// ao jest desfeito e a rodada acha 0 teste — sem erro, só um recorte vazio que se
	// lê como "não havia o que rodar". Com "/", o sh repassa intacto e as ferramentas
	// do Windows aceitam. Mesma regra do resto do CLI: "/" para nomear, separador
	// nativo só na API de arquivo.
	juntar := func(id string) string {
		if absRoot == "" {
			return id
		}
		return filepath.ToSlash(filepath.Join(absRoot, filepath.FromSlash(id)))
	}
	for _, n := range nodes {
		switch n.Kind {
		case mapx.KindCode:
			out = append(out, juntar(n.ID))
		case mapx.KindTest:
			if secao != "mutation" {
				out = append(out, juntar(n.ID))
			}
		}
	}
	return out
}

// suiteArgvLimit e o mesmo teto que os gates externos usam, pela mesma razao: no
// Windows o CreateProcess corta em 32767 caracteres, e o sh do MSYS2 ainda converte
// relativos em absolutos antes de chamar o .exe, multiplicando o que medimos aqui. Um
// caminho de impacto grande estoura isso com facilidade — e o modo como estoura e o
// pior possivel: o comando falha sem escrever nada, e a falha se parece com "o teste
// reprovou". Melhor dizer o que aconteceu e o que fazer.
func suiteArgvLimit() int {
	if v := os.Getenv("ANCHORS_ARGV_MAX"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	if runtime.GOOS == "windows" {
		return 6000
	}
	return 100000
}

// buildCommand substitui `{{target}}`. O erro quando falta o alvo é deliberado: rodar
// com o placeholder vazio faria o Stryker mutar o projeto INTEIRO em vez do arquivo
// pedido — caro e nada do que se pediu.
func buildCommand(run, target string) (string, error) {
	if !strings.Contains(run, "{{target}}") {
		return run, nil
	}
	if strings.TrimSpace(target) == "" {
		return "", fmt.Errorf("the declared `run:` uses {{target}} — provide --target <target>")
	}
	return strings.ReplaceAll(run, "{{target}}", target), nil
}

// execAtRoot roda via `sh -c`, como os gates externos: o comando é do projeto e pode ter
// pipe, `&&`, variável — interpretá-lo aqui seria reimplementar um shell pela metade.
// A saída vai direto para o terminal, sem captura: quem roda teste quer ver o teste
// rodando, e engolir a saída para reimprimir no fim quebra qualquer barra de progresso.
func execAtRoot(linha, absRoot string) error {
	cmd, err := shell.Command(linha) // o comando é declarado pelo projeto, como no `run:` dos gates
	if err != nil {
		return err
	}
	cmd.Dir = absRoot
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	return cmd.Run()
}

// tailMax bounds what of a run's output is kept to read its words: the end is where a tool
// says how the run went.
const tailMax = 64 << 10

// execAtRootTail is execAtRoot keeping the end of what the run printed, still shown live.
func execAtRootTail(linha, absRoot string) (string, error) {
	cmd, err := shell.Command(linha)
	if err != nil {
		return "", err
	}
	tail := &tailBuffer{max: tailMax}
	cmd.Dir = absRoot
	cmd.Stdout, cmd.Stderr, cmd.Stdin = io.MultiWriter(os.Stdout, tail), io.MultiWriter(os.Stderr, tail), os.Stdin
	err = cmd.Run()
	return tail.String(), err
}

// tailBuffer keeps the last max bytes written to it.
type tailBuffer struct {
	mu  sync.Mutex
	b   []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = append([]byte(nil), t.b[len(t.b)-t.max:]...)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}

// standInReport is the mutation report to ingest: the one the run wrote, or — when the tool
// found nothing to mutate and wrote none, and the run's words say so as the suite declares
// them — an empty report in the standard format, so each file the run was handed is recorded
// measured, with no mutant (see mapcmd.MutationTargets).
func standInReport(s config.Suite, mutation, said string, errRun error, start time.Time) string {
	if mutation == "" || errRun != nil || len(mapcmd.MutationTargets) == 0 || writtenSince(mutation, start) || !saidNothingToMutate(s, said) {
		return mutation
	}
	empty, err := emptyMutationReport()
	if err != nil {
		return mutation
	}
	fmt.Printf("  [%s] the tool found nothing to mutate and wrote no report — %d file(s) recorded as measured, with no mutant\n", s.Layer, len(mapcmd.MutationTargets))
	return empty
}

// saidNothingToMutate says whether the run's output carries the words the suite declares for
// a run that found nothing to mutate.
func saidNothingToMutate(s config.Suite, said string) bool {
	if s.NothingToMutate == "" {
		return false
	}
	re, err := regexp.Compile(s.NothingToMutate)
	return err == nil && re.MatchString(said)
}

// writtenSince says whether a report was written by this run.
func writtenSince(p string, start time.Time) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.ModTime().Before(start.Add(-mtimeSlack))
}

// emptyMutationReport writes a report in the standard format with no file: a run that had
// nothing to mutate, as the parser reads it.
func emptyMutationReport() (string, error) {
	f, err := os.CreateTemp("", "anchors-nothing-to-mutate-*.json")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.WriteString(`{"schemaVersion":"1","files":{}}`)
	return f.Name(), err
}

// absPath resolve o relatório contra a raiz. Vazio continua vazio — é o sinal de
// "esta suíte não declara este artefato".
func absPath(absRoot, p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(absRoot, filepath.FromSlash(p))
}

// runChained roda os comandos do Anchors pedidos em `--then`, no processo atual
// (não re-invoca o binário: o mapa acabou de ser salvo, e um subprocesso só pagaria
// carregamento de novo).
//
// The chained check gets the suite's own scope: the changed files of an incremental run,
// the full sweep otherwise. It got only `--root`, and a check with neither `--changed`
// nor `--all` refuses — so `--then check` failed after every passing suite.
func runChained(then, absRoot string, changed []string) error {
	for _, nome := range strings.Split(then, ",") {
		nome = strings.ToLower(strings.TrimSpace(nome))
		if nome == "" {
			continue
		}
		var sub *cobra.Command
		switch nome {
		case "check":
			sub = newCheckCmd()
		case "coverage":
			sub = newCoverageCmd()
		default:
			return fmt.Errorf("--then %q is not chainable; use `check` or `coverage`", nome)
		}
		fmt.Printf("━━━ then: anchors %s ━━━\n", nome)
		args := []string{"--root", absRoot}
		if nome == "check" {
			if len(changed) > 0 {
				args = append(args, "--changed", strings.Join(changed, ","))
			} else {
				args = append(args, "--all")
			}
		}
		sub.SetArgs(args)
		if err := sub.Execute(); err != nil {
			return err
		}
	}
	return nil
}

// printHowToConfigure é a resposta a "não configurado": mostrar o que declarar, não
// reclamar que falta. Quem chega aqui não sabe que a seção existe — mandá-lo para a
// documentação seria transferir o trabalho de descobrir.
func printHowToConfigure(cs suiteCommand) {
	fmt.Printf(`
No %s suite declared — Anchors does not guess how this project runs tests,
because the stack is yours. Declare it in %s:

%s

Each entry has three parts, and all three matter:
  layer:  the layer name, YOUR vocabulary — it is what `+"`anchors %s unit e2e`"+` filters by
  run:    the command, run via sh at the project root
  %s

Once that is done, `+"`anchors %s`"+` runs and INGESTS in one pass — the step that usually
gets left behind and makes the gate keep reporting "no signal ingested" even after the
suite has passed.
`, cs.secao, config.DefaultFile, cs.exemplo, cs.nome, reportLine(cs.secao), cs.nome)
}

func reportLine(secao string) string {
	if secao == "mutation" {
		return "report: the mutation JSON the run leaves behind (Mutation Testing Elements)"
	}
	return "junit:/lcov: the reports the run leaves behind, for Anchors to bind to the map"
}

// joinOrDash imprime uma lista de filtros, ou "—" quando o eixo não foi filtrado. O
// traço é melhor que a string vazia numa mensagem de erro: "camada(s) — com
// workspace(s) web" se lê como "qualquer camada do workspace web", que é o pedido real.
func joinOrDash(vs []string) string {
	if len(vs) == 0 {
		return "—"
	}
	return strings.Join(vs, ", ")
}

// coveredBy keeps, of absolute file paths, the ones the suite's `paths:` cover.
func coveredBy(s config.Suite, absRoot string, files []string) []string {
	if len(s.Paths) == 0 && len(s.Exclude) == 0 {
		return files
	}
	var out []string
	for _, f := range files {
		rel, err := filepath.Rel(absRoot, filepath.FromSlash(f))
		if err != nil {
			rel = f
		}
		if s.Covers(filepath.ToSlash(rel)) {
			out = append(out, f)
		}
	}
	return out
}

// splitChangedTests sets apart the changed files that are tests: a changed test runs itself, and
// nothing else. Its impact path is what the gates confront — the unit's code and what that code
// imports —, and handed to the runner it ran far more than the test: nine test files handed jest
// every source of the workspace through `--findRelatedTests`, and the whole suite ran (reported
// from a project). The other changed files keep their impact path.
func splitChangedTests(g *mapx.Graph, absRoot string, changed []string) (tests []mapx.Node, others []string) {
	byID := map[string]mapx.Node{}
	for _, n := range g.Nodes {
		byID[n.ID] = n
	}
	for _, c := range changed {
		if n, ok := byID[common.RelTo(absRoot, c)]; ok && n.Kind == mapx.KindTest {
			tests = append(tests, n)
			continue
		}
		others = append(others, c)
	}
	return tests, others
}

// keepChangedCode keeps, for a test suite, only the code that changed, and every test of the
// impact path. The path also holds the code the change imports — what the gates confront it
// with —, and that code did not change: handed to `--findRelatedTests`, it ran the tests of every
// dependency (a handler brought 68 sources of the workspace, measured on a project). The changed
// code reaches its dependents through the runner, and the tests the map knows come in by name.
// Mutation keeps the whole path's code: a changed rule mutates the code that holds it.
func keepChangedCode(nodes []mapx.Node, changed []string, absRoot, secao string) []mapx.Node {
	if secao == "mutation" {
		return nodes
	}
	in := map[string]bool{}
	for _, c := range changed {
		in[common.RelTo(absRoot, c)] = true
	}
	var out []mapx.Node
	for _, n := range nodes {
		if n.Kind != mapx.KindCode || in[n.ID] {
			out = append(out, n)
		}
	}
	return out
}
