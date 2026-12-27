// @anchors
//   code: INCMN
//   ref: NGSTI

package mapcmd

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/testlist"

	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/logscan"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/testsig"
	"github.com/spf13/cobra"
)

// `anchors ingest` consome os artefatos que o RUNNER do projeto já gera (o Anchors
// não roda o teste) e os amarra ao grafo: execução (JUnit → passou/falhou) e
// cobertura de linha (lcov → % por arquivo). Daí deriva a cobertura por CENÁRIO
// (cada código de cenário da spec tem um teste que PASSOU?). O sinal leva a rev do
// nó — fica stale se o arquivo mudar depois (não confie em teste de versão antiga).
// common.ViaAnchorsTest é ligado pelo `anchors test`/`anchors mutation` antes de ingerir.
//
// A distinção é o ponto: aqueles comandos rodam a suíte E ingerem numa operação só, então
// o sinal corresponde à execução que acabou de acontecer. Quem chama `ingest` direto pode
// estar ingerindo um relatório de uma hora atrás — e o mapa passa a afirmar uma cobertura
// que já não vale.
var ViaAnchorsTest bool

// MutationTargets are the files a targeted mutation run (`anchors mutation --changed`,
// `--target`) handed to the tool. One the report does not list was measured and gave no
// mutant: it is recorded so, and `mutation-score` answers "nothing to mutate" instead of
// asking forever for a run that has already happened. Empty on a full run, where a file
// the report omits may simply be out of the tool's reach.
var MutationTargets []string

// CoverageTargets are the files a partial run (`anchors test --changed`) handed to its runner.
// Their coverage is whole: the tests related to a file are every test that can reach it. Any
// other file in the report was measured by a few of its tests only, or not loaded at all and
// reported at 0% (jest with `collectCoverageFrom`): taken, it would replace a whole
// measurement with a part of one. Nil takes every file of the report.
var CoverageTargets []string

// AutoPartialLcov says the lcov of a hand ingestion with neither --partial nor --whole is
// whole only when the run's JUnit ran every test of the suite, and partial otherwise.
var AutoPartialLcov bool

// ranTests are the test files the JUnit reports of this ingestion ran, gathered across its
// reports: a partial lcov with no CoverageTargets is taken only for the files these tests
// measured whole (`Graph.WhollyMeasured`).
var ranTests = map[string]bool{}

func newIngestCmd() *cobra.Command {
	var root, mapPath, lcov, mutation, layer, scope, suite string
	var junits []string
	var late LateRun
	var partial, whole bool
	var logs bool
	cmd := &cobra.Command{
		Use:   "ingest",
		Short: "Ingest test signals (JUnit/lcov) the project generated and bind them to the map",
		Long: `Consumes the test runner's artifacts and writes the signals into the map:

  anchors ingest --junit results.xml      execution: which tests passed/failed
  anchors ingest --lcov coverage.info     line coverage per code file (a suite's: with its --junit, or --whole / --partial)
  anchors ingest --mutation mutation.json  mutation: does the test PROVE the line, or only run it?
  anchors ingest --mutation m.json --scope isolated   the unit's test only
  anchors ingest --mutation m.json --scope full       with the dependents' tests
  anchors ingest --junit r.xml --lcov c.info   several in one pass
  anchors ingest --junit a.xml --junit b.xml   several suites, each its own
  anchors ingest --junit old.xml --ran-at 2026-10-10T14:30:00 --alias PHA1=PHA1P
                                          a report of an earlier run, read with today's codes

A manual ingestion stamps each proof as its run found the files: the run is placed in time
(--ran-at, the report's timestamp, or its file's modification time), and each file a proof
stands on is confronted with its content at the commit of that time. A file changed since
stales the proof; a code only renamed (--alias) does not.

Anchors does NOT run the test — you run it (jest --coverage, go test -coverprofile,
pytest-cov…) and hand over the report. From the execution, Anchors also derives coverage per
SCENARIO: a scenario code (SPCRX-V01) is PROVEN if it appears in a case that passed.
Run 'anchors coverage' afterwards to see the spec requirements with no green test.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(junits) == 0 && lcov == "" && mutation == "" && !logs {
				return fmt.Errorf("provide --junit <file>, --lcov <file>, --mutation <file> and/or --logs")
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			// Each JUnit report is a suite of its own, ingested in turn — the reports the
			// flag names, every one of them; the coverage and mutation go with the last.
			// One `--suite` cannot name several suites.
			if len(junits) > 1 && suite != "" {
				return fmt.Errorf("--suite names one suite, and %d --junit reports were given: ingest each with its own --suite", len(junits))
			}
			if len(junits) == 0 && (lcov != "" || mutation != "") {
				junits = []string{""}
			}
			if partial && whole {
				return fmt.Errorf("--partial and --whole say opposite things: give one")
			}
			// By hand, nothing says whether the run behind a suite's lcov was the whole suite:
			// its JUnit tells, and without one the person does. A report no suite declares is
			// kept under its own path and replaces no suite's measure.
			AutoPartialLcov = false
			if lcov != "" && !partial && !whole && !ViaAnchorsTest {
				_, AutoPartialLcov = suiteOfLcov(absRoot, lcov)
			}
			defer func() { AutoPartialLcov = false }()
			if AutoPartialLcov && (len(junits) == 0 || junits[0] == "") {
				return fmt.Errorf("%s", i18n.T("ingest.lcov_needs_extent"))
			}
			// The coverage and the mutation go with the LAST report, once every report's
			// tests are known: a partial lcov is taken for the files they measured whole.
			ranTests = map[string]bool{}
			for i, junit := range junits {
				l, m := lcov, mutation
				if i < len(junits)-1 {
					l, m = "", ""
				}
				if err := IngestArtifactsLate(absRoot, mapPath, junit, l, m, layer, scope, suite, partial, late); err != nil {
					return err
				}
			}
			if logs {
				return ingestLogs(absRoot, mapPath)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&logs, "logs", false,
		"scan the logs declared in `logs.paths` and bind the failure occurrences to the specs that declare them")
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&mapPath, "map", "", "path to the map")
	cmd.Flags().StringVar(&late.RanAt, "ran-at", "", "when the run happened — a time (2026-10-10T14:30:00) or the commit it measured; default: the report's timestamp, else its file's modification time. Each file a proof stands on is stamped as that run found it")
	cmd.Flags().StringVar(&late.Zone, "report-zone", "", "how a report timestamp with no zone is read: utc (the jest junit) or local; default: whichever the report file's modification time allows")
	cmd.Flags().StringArrayVar(&late.Aliases, "alias", nil, "a code renamed since the run, OLD=NEW (a unit's — PHA1=PHA1P — or a scenario's), repeatable: the report and the files are read with the new code")
	cmd.Flags().StringVar(&late.AliasFile, "alias-file", "", "a file of aliases, one OLD=NEW per line")
	cmd.Flags().StringArrayVar(&junits, "junit", nil, "JUnit XML file (execution result); repeat it for several suites, each ingested as its own")
	cmd.Flags().StringVar(&lcov, "lcov", "", "lcov .info file (line coverage)")
	cmd.Flags().StringVar(&mutation, "mutation", "", "mutation JSON report. The FORMAT belongs to the project: declare it in the mutation-score gate of anchors.yaml, key 'format' (default 'mutation-testing-elements' — Stryker/PIT/Infection/mutmut; 'gremlins' for Go)")
	cmd.Flags().StringVar(&layer, "layer", "", "test layer of this suite (unit|integration|e2e…); default the layer of the suite in anchors.yaml whose junit/lcov is this report, or unit")
	cmd.Flags().BoolVar(&whole, "whole", false, "the --lcov report is a WHOLE run of its suite, every test: taken for every file it lists. Without --partial or --whole, an lcov ingested by hand is whole only when its --junit ran every test of the suite, and an lcov with no --junit is refused")
	cmd.Flags().BoolVar(&partial, "partial", false, "the report is a PARTIAL run (only some tests): scenarios it did not run keep their earlier proof, and its lcov counts only for the files whose every test of the suite ran in its --junit. `anchors test --changed` sets it")
	cmd.Flags().StringVar(&suite, "suite", "", "name of this suite in the map (default: the JUnit path relative to the root). Proofs are kept per suite, so each workspace's report only speaks for itself")
	cmd.Flags().StringVar(&scope, "scope", "", "scope of the suite that ran the mutants: `isolated` (only the unit's test) or `full` (with the dependents). Ingesting both allows reading the DIFFERENCE — how much the unit depends on third parties to prove itself; an isolated run marks no branch likely dead (`branch-coverage`)")
	return cmd
}

// IngestArtifacts é o miolo da ingestão, separado do comando para que `anchors test` e
// `anchors mutation` possam ingerir o que acabaram de produzir sem reimplementar nada
// nem invocar o próprio binário de novo. É o que fecha o par "rodar" / "ingerir" que
// antes exigia um humano no meio.
func IngestArtifacts(absRoot, mapPath, junit, lcov, mutation, layer, scope, suite string, partial bool) error {
	ranTests = map[string]bool{}
	return IngestArtifactsLate(absRoot, mapPath, junit, lcov, mutation, layer, scope, suite, partial, LateRun{})
}

// IngestArtifactsLate is IngestArtifacts placing a manual ingestion's run:
// the report is read through the aliases, and each file its proofs stand on is stamped as the
// run measured it. A run `anchors test` just made is ingested as it ended.
func IngestArtifactsLate(absRoot, mapPath, junit, lcov, mutation, layer, scope, suite string, partial bool, late LateRun) error {
	aliases, err := late.aliases()
	if err != nil {
		return err
	}
	if err := late.checkZone(); err != nil {
		return err
	}
	if ViaAnchorsTest && (len(aliases) > 0 || late.RanAt != "") {
		return fmt.Errorf("--alias and --ran-at place a late run; `anchors test` ingests the run it just made")
	}
	if err := warnIfManualIngest(absRoot); err != nil {
		return err
	}
	if layer == "" {
		layer = layerOfReports(absRoot, junit, lcov)
	}
	{
		{
			if mapPath == "" {
				mapPath = filepath.Join(absRoot, mapx.DefaultPath)
			}
			// The ingestion changes only signals, and it reads the map UNDER the lock: a
			// parallel ingest or check writing in between is in what is read here, and
			// what they wrote is kept (`mapx.Lock`).
			unlock, err := mapx.Lock(mapPath)
			if err != nil {
				return err
			}
			defer unlock()
			g, err := mapx.Load(mapPath)
			if err != nil {
				return fmt.Errorf("load map: %w (run `anchors map build`)", err)
			}
			// O vocabulário de letras é do PROJETO: sem isto, um cenário de letra
			// declarada (ex.: `-I01`) não é reconhecido no nome do caso JUnit, e o
			// requisito aparece sem teste verde mesmo tendo um teste que passa.
			// O formato do relatório de MUTAÇÃO é do PROJETO, declarado junto do gate
			// (`gates: - name: mutation-score / format: gremlins`). Vazio = o canônico
			// Mutation Testing Elements, que é o default para todo projeto existente.
			mutationFormat := config.FormatMTE
			// The project's configuration, kept for the execution ingest: the dialect says
			// how a test file defines its tests (`caseFileResolver`).
			var projectCfg *config.Config
			if cfg, cerr := config.Load(filepath.Join(absRoot, config.DefaultFile)); cerr == nil {
				projectCfg = cfg
				testsig.SetRuleLetters(cfg.RuleLetters())
				// The code length too, when the project DECLARES one: reading JUnit is
				// permissive by default (4 and 5), and a `[6]` project's cases were never
				// read. Undeclared, the permissive default stays.
				if len(cfg.CodeLengths) > 0 {
					testsig.SetCodeLenPattern(config.CodeLengthPattern())
				}
				mutationFormat = cfg.MutationFormat()
				// A run that just ended ran against the tree as it is. A spec edited after
				// the last `map build` still has its old rev in the map, and a proof
				// stamped with it read as stale once the map was rebuilt: the run proved
				// the new text, and scenario-coverage said "no execution ingested". A
				// manual ingestion keeps the map's revs — its report may be older than
				// the tree.
				if ViaAnchorsTest {
					// A file created after the last `map build` has no node, and its proof
					// had nowhere to go: a new spec's rules were proven and dropped, and
					// scenario-coverage blocked it. The missing files enter first — read
					// alone, with their units (`mapx.AddFiles`); the map lock is already held.
					if paths, perr := scan.GovernedPaths(absRoot, cfg); perr == nil {
						read := func(ps []string) ([]scan.File, error) { return scan.ScanPaths(absRoot, cfg, ps) }
						if added, aerr := g.AddFiles(paths, read, cfg, nil); aerr == nil && len(added) > 0 {
							fmt.Printf("map: %d new file(s) added before the ingestion: %s\n", len(added), strings.Join(added, ", "))
						}
					}
					if files, werr := scan.Walk(absRoot, cfg); werr == nil {
						g.RefreshRevs(files)
					}
				}
			}
			now := time.Now().Format(time.RFC3339)

			if junit != "" {
				rep, err := readReport(junit, aliases)
				if err != nil {
					return fmt.Errorf("parse JUnit: %w", err)
				}
				// A reporter with no `file` attribute (Go's): the file is found from the
				// case's class and its top-level test name, when exactly one test file of
				// the project defines it.
				if projectCfg != nil {
					tests, declared, lerr := gate.ProjectTests(absRoot, g, projectCfg)
					switch {
					case lerr != nil:
						fmt.Printf("  warning: the tests could not be listed to bind JUnit cases by name: %v\n", lerr)
					case declared:
						if n := bindCasesByName(rep, tests); n > 0 {
							fmt.Printf("junit: %d case(s) bound to their test by the name the lister gives\n", n)
						}
					}
				}
				fileOf := caseFileResolver(g, projectCfg, absRoot)
				caseFile := func(c testsig.CaseResult) string {
					if c.File != "" {
						return c.File
					}
					return fileOf(c.Class, c.Name)
				}
				// A manual ingestion is stamped with what its run measured, not with the
				// tree it finds.
				if !ViaAnchorsTest {
					if fi, err := os.Stat(junit); err == nil {
						late.written = fi.ModTime()
					}
					at, sha, err := late.runTime(absRoot, junit, rep)
					if err != nil {
						return err
					}
					lateCfg := projectCfg
					if lateCfg == nil {
						lateCfg = &config.Config{}
					}
					run := &mapx.RunAsOf{
						Unchanged: unchangedSince(absRoot, g, lateCfg, at, sha, aliases),
						RanAt:     at.Format(time.RFC3339),
						Remapped:  aliasNames(aliases),
					}
					run.ByFile, run.ByCode = late.suiteRuns(absRoot, g, lateCfg, rep, caseFile, aliases)
					g.SetRunAsOf(run)
					defer g.SetRunAsOf(nil)
				}
				byFile := map[string]mapx.ExecByFile{}
				for _, c := range rep.Cases {
					c.File = caseFile(c)
					if c.File == "" {
						continue // sem arquivo, não dá para amarrar ao nó
					}
					e := byFile[c.File]
					e.Seconds += c.Seconds
					switch {
					case c.Failed:
						e.Failed++
					case c.Skipped:
						e.Skipped++
					default:
						e.Passed++
					}
					byFile[c.File] = e
				}
				proven := rep.PassedCodes()
				// monta os cenários DECLARADOS por cada spec (lendo o arquivo — o
				// mapx não toca disco), para o cruzamento de cobertura semântica.
				declaredByNode := map[string][]string{}
				scenarios := featureScenarios(g, absRoot)
				for _, n := range g.Nodes {
					// SPEC e FLAG: os dois declaram cenarios que um teste pode provar.
					//
					// A flag entrou depois, e sem ela os cenarios de flag (`-G`) nunca
					// chegavam ao mapa: o teste nomeava o codigo, o relatorio o trazia, e o
					// cruzamento o descartava por o no' nao ser spec. O `flag-covered`
					// respondia "nenhuma execucao ingerida" com a suite verde na mao.
					//
					// And the DOCTRINE: its journey rows (`-J`) and flow legs (`-L`) are scenarios
					// an end-to-end test proves, and without it a green e2e of a leg proved
					// nothing (reported from a project). Only those: the doctrine's rules are
					// proven through the specs that realize them.
					if n.Kind == mapx.KindProduct {
						if codes, err := common.CodesInFileOfUnit(filepath.Join(absRoot, n.ID), n.Code); err == nil {
							var comb []string
							for _, c := range codes {
								if _, rest, ok := strings.Cut(c, "-"); ok && (strings.HasPrefix(rest, "J") || strings.HasPrefix(rest, "L")) {
									comb = append(comb, c)
								}
							}
							if len(comb) > 0 {
								declaredByNode[n.ID] = comb
							}
						}
						continue
					}
					if n.Kind != mapx.KindSpec && n.Kind != mapx.KindFlag {
						continue
					}
					if codes, err := common.CodesInFileOfUnit(filepath.Join(absRoot, n.ID), n.Code); err == nil && len(codes) > 0 {
						declaredByNode[n.ID] = withoutCitedRules(filepath.Join(absRoot, n.ID), n.Code, codes, scenarios[n.ID])
					}
				}
				g.SetScenarios(scenarios)
				byFile = resolveByFile(g, mapx.KindTest, byFile, absRoot, junit)
				for _, t := range g.RanTests(byFile) {
					ranTests[t] = true
				}
				// The suite is the REPORT: in a monorepo each workspace ingests its own, and
				// without the key one suite's proof erased the others' (see ProvenBySuite).
				key := suite
				if key == "" {
					key = suiteKey(absRoot, junit)
					warnUndeclared(absRoot, key, "--junit")
				}
				var seen map[string]bool
				if partial {
					seen = rep.SeenCodes()
				}
				mf, mc := g.IngestExecutionSuite(byFile, proven, seen, declaredByNode, layer, key, now)
				fmt.Printf("execution: %d case(s), %d test file(s) matched, %d scenario(s) proven\n",
					len(rep.Cases), mf, mc)
				if len(byFile) > 0 && mf == 0 {
					fmt.Println("  warning: no test file matched — the report names no file the map knows: use a reporter that writes the 'file' attribute, or check that each case's class names its test's folder and that one test file there defines the top-level test")
				}
				dropSuperseded(g, key, layer, partial, rep.SeenCodes(), declaredReports(absRoot))
			}

			if lcov != "" {
				rep, err := testsig.ParseLCOV(lcov)
				if err != nil {
					return fmt.Errorf("parse lcov: %w", err)
				}
				byFile := map[string]mapx.FileCov{}
				for _, fc := range rep.Files {
					byFile[fc.File] = mapx.FileCov{Covered: fc.CoveredLines, Total: fc.TotalLines, Lines: fc.Lines, Branches: fc.Branches}
				}
				byFile = resolveByFile(g, mapx.KindCode, byFile, absRoot, lcov)
				// A report ingested by hand with neither --partial nor --whole is whole only when
				// its JUnit ran every test of the suite: a jest of a few tests with --coverage
				// lists every file it collects, those no test loaded at 0%, and taken whole it
				// sank the suite's measure of hundreds of files (reported from a project).
				lcovPartial := partial
				if AutoPartialLcov && !partial {
					if g.SuiteWhollyRan(ranTests, junitSuiteOfLcov(absRoot, lcov, suite)) {
						fmt.Println(i18n.T("ingest.lcov_whole_by_junit", len(ranTests)))
					} else {
						lcovPartial = true
						fmt.Println(i18n.T("ingest.lcov_partial_by_junit", len(ranTests)))
					}
				}
				if lcovPartial && CoverageTargets != nil {
					keep := map[string]bool{}
					for _, t := range CoverageTargets {
						rel := filepath.ToSlash(t)
						if r, err := filepath.Rel(absRoot, t); err == nil && filepath.IsAbs(t) {
							rel = filepath.ToSlash(r)
						}
						keep[rel] = true
					}
					left := 0
					for f := range byFile {
						if !keep[f] {
							delete(byFile, f)
							left++
						}
					}
					if left > 0 {
						fmt.Printf("coverage: %d file(s) outside the run's impact path left as they were — a partial run measures them only in part\n", left)
					}
				} else if lcovPartial {
					// BY HAND, a partial run names no targets: the tests it ran say what it
					// measured. A runner reports every file it was told to collect, the ones no
					// test loaded at 0% — taken, a run of a few tests sank the coverage of
					// hundreds of files it never touched (reported from a project).
					whole := g.WhollyMeasured(ranTests, junitSuiteOfLcov(absRoot, lcov, suite))
					left := 0
					for f := range byFile {
						if !whole[f] {
							delete(byFile, f)
							left++
						}
					}
					if left > 0 {
						fmt.Println(i18n.T("ingest.partial_lcov_left", left, len(ranTests)))
					}
				}
				markPredating(byFile, absRoot, lcov)
				// The suite is the REPORT, as for JUnit: unit and integration each speak
				// for the lines they measured, and neither erases the other.
				key := suite
				if key == "" {
					key = suiteKey(absRoot, lcov)
					warnUndeclared(absRoot, key, "--lcov")
				}
				m := g.IngestCoverageLayer(byFile, key, layer, now)
				fmt.Printf("coverage: %d file(s) in the lcov, %d code node(s) matched\n", len(rep.Files), m)
				// A whole run of the suite that declares this report: the files it covers and
				// the report left out are recorded as omitted — the coverage gates tell that
				// from "never measured". A partial run lists only what it ran.
				if !lcovPartial {
					if s, ok := suiteOfLcov(absRoot, lcov); ok {
						if n := g.MarkCoverageOmitted(byFile, s.Covers); n > 0 {
							fmt.Printf("coverage: %d file(s) the suite covers are not in its report (no instrumentable line, or outside what the tool collects)\n", n)
						}
					}
				}
				dropSuperseded(g, key, layer, lcovPartial, nil, declaredReports(absRoot))
			}

			if mutation != "" {
				rep, err := testsig.ParseMutationFormat(mutation, mutationFormat)
				if err != nil {
					return fmt.Errorf("parse mutation: %w", err)
				}
				byFile := map[string]mapx.FileMutation{}
				sobreviventes := 0
				for file, fm := range rep.Files {
					byFile[file] = mapx.FileMutation{
						Killed: fm.Killed, Survived: fm.Survived,
						NoCoverage: fm.NoCoverage, Ignored: fm.Ignored, TimedOut: fm.TimedOut, Static: fm.Static, Score: fm.Score,
						NoCoverageAt: fm.NoCoverageAt, SurvivedAt: fm.SurvivedAt,
					}
					sobreviventes += fm.Survived
				}
				byFile = resolveByFile(g, mapx.KindCode, srcFallback(g, byFile), absRoot, mutation)
				semMutante := 0
				for _, t := range MutationTargets {
					rel := filepath.ToSlash(t)
					if r, err := filepath.Rel(absRoot, t); err == nil && filepath.IsAbs(t) {
						rel = filepath.ToSlash(r)
					}
					if n := g.Node(rel); n != nil && n.Kind == mapx.KindCode {
						if _, listed := byFile[rel]; !listed {
							byFile[rel] = mapx.FileMutation{}
							semMutante++
						}
					}
				}
				if semMutante > 0 {
					fmt.Printf("mutation: %d targeted file(s) gave no mutant — measured, nothing to mutate\n", semMutante)
				}
				m := g.IngestMutationScoped(byFile, scope, now, rep.Low, rep.High)
				fmt.Printf("mutation (%s): %d file(s) in the report, %d code node(s) matched, %d surviving mutant(s)\n",
					mutationFormat, len(rep.Files), m, sobreviventes)
				if sobreviventes > 0 {
					fmt.Println("  each survivor is a change to the code that the tests did NOT notice.")
				}
			}

			if err := mapx.Save(g, mapPath); err != nil {
				return fmt.Errorf("save map: %w", err)
			}
			fmt.Println("signals written into the map. See them with `anchors coverage`.")
			return nil
		}
	}
}

// caseFileResolver finds the test file of a JUnit case whose reporter emits no `file`.
//
// Go's reporters write the package import path as the class
// (`github.com/acme/app/src/handlers`) and `TestX/subtest` as the name, and nothing
// else: with no file, no case reached its node, and the ingest said "0 test file(s)
// matched" over a green suite (reported from a project; this repository was the same).
//
// Read without knowing the language: the class names a project folder by path SUFFIX —
// leading segments are dropped until one exists under the root, which takes a module
// prefix off —, and the case's file is the one test file of that folder that DEFINES the
// top-level test (the name before `/`), by the dialect's `definition`. A class that names
// no folder, a name no file defines, or one two files define gives no file: guessing would
// put one test's result on another's node.
func caseFileResolver(g *mapx.Graph, cfg *config.Config, absRoot string) func(class, name string) string {
	// Each test file is read by its own dialect's `definition`.
	defs := map[string]*regexp.Regexp{}
	defOf := func(id string) *regexp.Regexp {
		if cfg == nil {
			return nil
		}
		d := cfg.DialectAt(id).Definition
		if re, ok := defs[d]; ok {
			return re
		}
		var re *regexp.Regexp
		if strings.TrimSpace(d) != "" {
			re, _ = regexp.Compile(d)
		}
		defs[d] = re
		return re
	}
	testsByDir := map[string][]string{}
	for _, n := range g.Nodes {
		if n.Kind == mapx.KindTest {
			dir := path.Dir(n.ID)
			testsByDir[dir] = append(testsByDir[dir], n.ID)
		}
	}
	definedIn := map[string]map[string][]string{} // folder → defined name → files
	return func(class, name string) string {
		if class == "" || name == "" {
			return ""
		}
		sep := "/"
		if !strings.Contains(class, "/") {
			sep = "."
		}
		segs := strings.Split(strings.Trim(class, sep), sep)
		dir := ""
		for i := range segs {
			cand := path.Join(segs[i:]...)
			if _, ok := testsByDir[cand]; ok {
				dir = cand
				break
			}
		}
		// A package at the module's root names no folder below it (its class is the module
		// path itself): the root's test files are the candidates, and the single-definer
		// rule below still decides.
		if _, ok := testsByDir["."]; dir == "" && ok {
			dir = "."
		}
		if dir == "" {
			return ""
		}
		names, ok := definedIn[dir]
		if !ok {
			names = map[string][]string{}
			for _, id := range testsByDir[dir] {
				b, err := os.ReadFile(filepath.Join(absRoot, filepath.FromSlash(id)))
				if err != nil {
					continue // @resilient: an unreadable test file defines nothing here; the map notices a missing file
				}
				def := defOf(id)
				if def == nil {
					continue
				}
				owner := def.SubexpIndex("owner")
				for _, m := range def.FindAllStringSubmatch(string(b), -1) {
					for i, v := range m[1:] {
						if v != "" && i+1 != owner {
							names[v] = append(names[v], id)
							break
						}
					}
				}
			}
			definedIn[dir] = names
		}
		top, _, _ := strings.Cut(name, "/")
		if files := names[top]; len(files) == 1 {
			return files[0]
		}
		return ""
	}
}

// resolveByFile rewrites the report's keys to the exact ID of the owning node (see
// mapx.ResolveReportPaths) and drops, with a warning, the ones that stay ambiguous — a
// workspace-relative path matching nodes of two workspaces that the report's directory
// does not break the tie for. Without this BOTH nodes received the signal.
func resolveByFile[T any](g *mapx.Graph, kind mapx.Kind, byFile map[string]T, absRoot, report string) map[string]T {
	paths := make([]string, 0, len(byFile))
	for p := range byFile {
		paths = append(paths, p)
	}
	resolved, ambiguous := g.ResolveReportPaths(kind, paths, relToRoot(absRoot, report))
	// Two report paths can resolve to the SAME node (one workspace-relative, one from the
	// root). Iterating the map directly let the last one win, in random order — the same
	// report could write different numbers on two runs. The path that already IS the node
	// ID wins; otherwise the first in sorted order, and the collision is reported.
	sorted := make([]string, 0, len(byFile))
	for p := range byFile {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	out := make(map[string]T, len(byFile))
	from := map[string]string{}
	var collisions []string
	for _, p := range sorted {
		id, ok := resolved[p]
		if !ok {
			continue
		}
		if prev, taken := from[id]; taken {
			if p == id && prev != id {
				out[id], from[id] = byFile[p], p
			}
			collisions = append(collisions, id)
			continue
		}
		out[id], from[id] = byFile[p], p
	}
	if len(collisions) > 0 {
		fmt.Printf("  warning: %d node(s) named by more than one path in %s — kept one, deterministically:\n", len(collisions), filepath.Base(report))
		for _, c := range collisions {
			fmt.Printf("    %s (from %s)\n", c, from[c])
		}
	}
	if len(ambiguous) > 0 {
		sort.Strings(ambiguous)
		fmt.Printf("  warning: %d path(s) in %s match more than one node and the report's folder does not decide — left WITHOUT signal:\n", len(ambiguous), filepath.Base(report))
		for _, a := range ambiguous {
			fmt.Printf("    %s\n", a)
		}
		fmt.Println("  make the runner write paths from the repository root (lcov: projectRoot; jest-junit: filePathPrefix).")
	}
	return out
}

// bindCasesByName binds each JUnit case whose name carries no code to the test the lister
// names the same (`name`): the case takes the test's title, so its codes are read, and the
// test's file when the report gave none. A runner whose names cannot hold a code — a Rust
// function — is then read with no rewrite of its report. A case's name matches a test's
// name whole, else by its last segments after `::`, `.` or `/`; a case naming its file keeps
// only the tests of that file; a case that matches no test, or two, is left as it came.
func bindCasesByName(rep *testsig.ExecReport, tests []testlist.Test) int {
	var named []testlist.Test
	for _, t := range tests {
		if t.Name != "" {
			named = append(named, t)
		}
	}
	if len(named) == 0 {
		return 0
	}
	bound := 0
	for i := range rep.Cases {
		c := &rep.Cases[i]
		if len(testsig.CodesInCase(c.Name)) > 0 {
			continue
		}
		var exact, suffix []testlist.Test
		for _, t := range named {
			if c.File != "" && !sameFile(c.File, t.File) {
				continue
			}
			switch {
			case c.Name == t.Name:
				exact = append(exact, t)
			case strings.HasSuffix(c.Name, "::"+t.Name) || strings.HasSuffix(c.Name, "."+t.Name) || strings.HasSuffix(c.Name, "/"+t.Name):
				suffix = append(suffix, t)
			}
		}
		cands := exact
		if len(cands) == 0 {
			cands = suffix
		}
		if len(cands) != 1 {
			continue
		}
		c.Name = cands[0].Title
		if c.File == "" {
			c.File = cands[0].File
		}
		bound++
	}
	return bound
}

// sameFile says whether a report's file and a lister's file are one: equal, or one ends with
// the other at a folder boundary.
func sameFile(a, b string) bool {
	a, b = filepath.ToSlash(a), filepath.ToSlash(b)
	return a == b || strings.HasSuffix(a, "/"+b) || strings.HasSuffix(b, "/"+a)
}

// srcFallback cuts at `/src/` only the mutation report's paths that match no code node as
// written — a runner run from a package folder writing absolute paths of its own machine.
// A path that names a node, or several, is kept whole: cutting it first made two crates' files
// of one name collide. A cut that would land on a path already in the report is not made.
func srcFallback[T any](g *mapx.Graph, byFile map[string]T) map[string]T {
	out := make(map[string]T, len(byFile))
	var moved []string
	for p, v := range byFile {
		cut := testsig.SrcCut(p)
		if cut == p || matchesAnyNode(g, mapx.KindCode, p) {
			out[p] = v
			continue
		}
		moved = append(moved, p)
	}
	sort.Strings(moved)
	for _, p := range moved {
		cut := testsig.SrcCut(p)
		if _, taken := out[cut]; taken {
			out[p] = byFile[p]
			continue
		}
		out[cut] = byFile[p]
	}
	return out
}

// matchesAnyNode says whether a report path names at least one node of the kind.
func matchesAnyNode(g *mapx.Graph, kind mapx.Kind, p string) bool {
	resolved, ambiguous := g.ResolveReportPaths(kind, []string{p}, "")
	if len(ambiguous) > 0 {
		return true
	}
	id, ok := resolved[p]
	if !ok {
		return false
	}
	n := g.Node(id)
	return n != nil && n.Kind == kind
}

// suiteKey is the identity of a suite in the map, and it has to be the same on every
// machine — otherwise each machine writes its own entry and none ever replaces another.
//
// A report INSIDE the repository is keyed by its path from the root. A report OUTSIDE it
// (CI writing to `/tmp/junit.xml`) would become `../../../../tmp/junit.xml`, with a depth
// that depends on where the runner checked the repository out. It is keyed by its file
// name instead — or, when it lies in another working copy (a worktree, a clone), by its
// path inside that copy: a project's worktrees live outside the repository, each
// workspace writing `test-output/junit/<run>.xml`, and keyed by name alone the backend's
// and the mobile's reports of one run shared an entry, the second erasing the first's
// proof (reported from a project). Two reports outside any working copy with the same name
// still share one — `--suite` names it explicitly when that matters.
// SuiteKey is the key a report's signals are kept under in the map: the report's path
// relative to the root. `--budget` reads the recorded run times under the same key.
func SuiteKey(absRoot, report string) string { return suiteKey(absRoot, report) }

func suiteKey(absRoot, report string) string {
	rel := relToRoot(absRoot, report)
	// Still absolute when no relative path exists — a report on another drive, on
	// Windows: it is outside the repository too, and keying it by its full path would
	// give the same suite a different key on every machine.
	if rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(filepath.FromSlash(rel)) || path.IsAbs(rel) {
		if inCopy := relToWorkingCopy(report); inCopy != "" {
			return mapx.ExternalSuitePrefix + inCopy
		}
		return mapx.ExternalSuitePrefix + filepath.Base(report)
	}
	return rel
}

// relToWorkingCopy is the report's path inside the working copy that holds it — the
// nearest folder above it with a `.git`, a directory or a worktree's file — or "" when no
// folder above it has one.
func relToWorkingCopy(report string) string {
	abs, err := filepath.Abs(report)
	if err != nil {
		return ""
	}
	for dir := filepath.Dir(abs); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			if rel, err := filepath.Rel(dir, abs); err == nil {
				return filepath.ToSlash(rel)
			}
			return ""
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}

// dropExternal removes, after a FULL run of a suite inside the repository, what reports
// from outside it left in the map for what this run measured again: the scenarios it saw
// (`seen`, a JUnit run) or the files it covered in its own test layer (`seen` nil, an lcov
// run) — see
// mapx.DropExternalProof. A partial run measured only its cut, so it replaces nothing it did
// not run; and an external report does not drop its own kind.
func dropExternal(g *mapx.Graph, key, layer string, partial bool, seen map[string]bool) {
	dropSuperseded(g, key, layer, partial, seen, nil)
}

// dropSuperseded is dropExternal, and when the run is a suite the configuration declares
// (`declared`, its reports' keys), it also supersedes the reports no suite declares: runs of
// a few tests under names of their own, which no later run replaced. A run of an undeclared
// report supersedes nothing.
func dropSuperseded(g *mapx.Graph, key, layer string, partial bool, seen map[string]bool, declared map[string]bool) {
	if partial || mapx.IsExternalSuite(key) {
		return
	}
	superseded := mapx.IsExternalSuite
	if declared[key] {
		superseded = func(s string) bool { return mapx.IsExternalSuite(s) || !declared[s] }
	}
	var dropped []string
	if seen != nil {
		dropped = g.DropSupersededProof(seen, superseded)
	} else {
		dropped = g.DropSupersededCoverage(key, layer, superseded)
	}
	if len(dropped) > 0 {
		fmt.Printf("  dropped, from %d report(s) ingested from outside the repository or declared by no suite, what this run measured again: %s — the rest of their proof stays\n",
			len(dropped), strings.Join(dropped, ", "))
	}
}

// warnUndeclared tells, for a report inside the repository that no suite of a project with
// suites declares, that it is kept apart under its path until the declared suite's full run
// supersedes it, and how to make it replace instead.
func warnUndeclared(absRoot, key, flag string) {
	declared := declaredReports(absRoot)
	if len(declared) == 0 || declared[key] || mapx.IsExternalSuite(key) {
		return
	}
	fmt.Printf("· %s is no suite's report (tests:): its evidence is kept under its own path until a full run of the declared suite measures the same again. To replace instead of piling up, ingest it as the suite's report, or name it with --suite.\n", key)
}

// declaredReports are the keys of the reports the configuration's suites declare.
func declaredReports(absRoot string) map[string]bool {
	cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
	if err != nil {
		return nil
	}
	out := map[string]bool{}
	for _, s := range cfg.Tests {
		for _, r := range []string{s.JUnit, s.Lcov} {
			if r != "" {
				out[suiteKey(absRoot, filepath.Join(absRoot, r))] = true
			}
		}
	}
	return out
}

// relToRoot returns the report's path relative to the project root, with `/`.
func relToRoot(absRoot, report string) string {
	rel := report
	if abs, err := filepath.Abs(report); err == nil {
		if r, err := filepath.Rel(absRoot, abs); err == nil {
			rel = r
		}
	}
	return filepath.ToSlash(rel)
}

// warnIfManualIngest reclama de uma ingestão feita fora do `anchors test`.
//
// AVISA por padrão e só BARRA quando o projeto declara `manual_ingest_blocks: true`. A
// razão de não barrar sempre é que há usos legítimos — um CI que rodou a suíte noutro
// job, uma ferramenta que o `tests:` não cobre —, e derrubá-los tiraria a saída de quem
// tem razão.
func warnIfManualIngest(absRoot string) error {
	if ViaAnchorsTest {
		return nil
	}
	cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
	if err != nil {
		return nil // sem config não há o que exigir
	}
	// Sem `tests:` declarado o `anchors test` não roda, e exigir que se use o que não
	// existe seria mandar o projeto para um beco sem saída.
	if len(cfg.Tests) == 0 && len(cfg.Mutation) == 0 {
		return nil
	}
	if cfg.Workflow.IngestManualBarra() {
		return fmt.Errorf("MANUAL ingestion refused — this project declares " +
			"`manual_ingest_blocks: true`.\n" +
			"  Use `anchors test` (or `anchors mutation`): it runs the suite AND ingests in a " +
			"single operation, and that is what guarantees the signal in the map corresponds to the last " +
			"run.\n" +
			"  Ingesting by hand, you can run the suite, edit the code and ingest the " +
			"old report — and the map starts asserting a coverage that no longer holds")
	}
	fmt.Fprintln(os.Stderr, "⚠ MANUAL ingestion: the signal may not correspond to the last run.")
	fmt.Fprintln(os.Stderr, "  `anchors test` runs the suite and ingests in a single operation — that is what")
	fmt.Fprintln(os.Stderr, "  guarantees the map reflects what has just run. To REFUSE manual")
	fmt.Fprintln(os.Stderr, "  ingestion, declare `manual_ingest_blocks: true` under `workflow:`.")
	return nil
}

// ingestLogs varre os logs do projeto e amarra as ocorrências às specs que as declaram.
//
// O Anchors VARRE — ele não pede o resultado pronto, ao contrário do que a primeira versão
// deste eixo fazia. O que torna isso possível sem ditar formato é que o log carrega o
// CÓDIGO da falha: `CRED-E01` é a mesma sequência de caracteres em JSON, em texto puro ou
// em syslog, e procurar o código dispensa entender o formato.
func ingestLogs(absRoot, mapPath string) error {
	if mapPath == "" {
		mapPath = filepath.Join(absRoot, mapx.DefaultPath)
	}
	cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
	if err != nil {
		return err
	}
	if cfg.Logs == nil || len(cfg.Logs.Paths) == 0 {
		return fmt.Errorf("no log declared — add `logs.paths` to anchors.yaml with the globs of your log files")
	}
	unlock, err := mapx.Lock(mapPath)
	if err != nil {
		return err
	}
	defer unlock()
	g, err := mapx.Load(mapPath)
	if err != nil {
		return err
	}
	res, err := logscan.Scan(absRoot, cfg, g)
	if err != nil {
		return err
	}
	if res == nil {
		return nil
	}

	// A ocorrência vai para a SPEC que declara a regra — é dela a falha, e é nela que a
	// conclusão sobre a causa vai ser escrita depois.
	byRule := map[string]*mapx.Node{}
	for i := range g.Nodes {
		n := &g.Nodes[i]
		if n.Kind != mapx.KindSpec {
			continue
		}
		b, err := os.ReadFile(filepath.Join(absRoot, n.ID))
		if err != nil {
			continue
		}
		for _, m := range logscan.SpecFailureCodes(string(b)) {
			byRule[m] = n
		}
		n.Failures = nil
	}
	bound := 0
	for _, o := range res.Occurrences {
		n, ok := byRule[o.Rule]
		if !ok {
			continue
		}
		// A REV da spec no momento da ingestão: a ocorrência envelhece se a spec mudar,
		// porque a falha observada era da versão anterior da regra.
		o.Rev = n.Rev
		n.Failures = append(n.Failures, o)
		bound++
	}
	if err := mapx.Save(g, mapPath); err != nil {
		return err
	}

	fmt.Printf("logs: %d file(s), %d line(s) — %d occurrence(s) bound to %d spec rule(s)\n",
		res.Files, res.Lines, bound, len(res.Occurrences))
	if len(res.Unknown) == 0 {
		return nil
	}
	// O ACHADO da camada, e o que nenhuma observability dá: o log mostra um erro que a
	// spec não previu. Ele não entra no mapa (amarrá-lo inventaria dono para uma falha
	// órfã), mas some em silêncio se não for dito aqui.
	fmt.Printf("\n⚠ %d failure code(s) in the log that NO spec declares:\n", len(res.Unknown))
	codes := make([]string, 0, len(res.Unknown))
	for c := range res.Unknown {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		fmt.Printf("    %-12s %d occurrence(s)\n", c, res.Unknown[c])
	}
	fmt.Println("  Somebody is handling and logging a failure the spec never declared —")
	fmt.Println("  or the code is a typo. Both are worth a look.")
	return nil
}

// markPredating flags the files the lcov report is OLDER than.
//
// A node's rev is read at ingestion time, not when the report was written: an old
// integration lcov ingested today was stamped with today's rev, and its lines — numbered
// for the text before the edit — joined the union as if fresh. Measured in the reference
// project: unit fresh at 73/75, integration from the day before at 0/76, union 73/106 =
// 69%. The report's mtime against the file's is the evidence the report carries: a file
// changed after the report was written is not the file the report measured.
func markPredating(byFile map[string]mapx.FileCov, absRoot, report string) {
	ri, err := os.Stat(report)
	if err != nil {
		return
	}
	for file, cov := range byFile {
		p := file
		if !filepath.IsAbs(p) {
			p = filepath.Join(absRoot, file)
		}
		fi, err := os.Stat(p)
		if err != nil {
			continue
		}
		if fi.ModTime().After(ri.ModTime()) {
			cov.Predates = true
			byFile[file] = cov
		}
	}
}

// junitSuiteOfLcov is the key the JUnit reports of an lcov's suite are kept under: the one
// `--suite` names, else the `junit:` of the declared suite whose `lcov:` is this report; ""
// when neither says.
func junitSuiteOfLcov(absRoot, lcov, suite string) string {
	if suite != "" {
		return suite
	}
	if s, ok := suiteOfLcov(absRoot, lcov); ok && s.JUnit != "" {
		return suiteKey(absRoot, filepath.Join(absRoot, filepath.FromSlash(s.JUnit)))
	}
	return ""
}

// suiteOfLcov is the declared test suite whose `lcov:` is this report.
// layerOfReports is the layer of the suite that declares one of the reports (`junit:` or
// `lcov:` in `tests:`) when the ingestion names none: a flow's report ingested by hand is the
// e2e suite's, not `unit`'s. A report no suite declares gets none here, and is read as `unit`.
func layerOfReports(absRoot, junit, lcov string) string {
	cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
	if err != nil {
		return ""
	}
	for _, r := range []struct {
		path string
		of   func(config.Suite) string
	}{{junit, func(s config.Suite) string { return s.JUnit }}, {lcov, func(s config.Suite) string { return s.Lcov }}} {
		if r.path == "" {
			continue
		}
		for _, s := range cfg.Tests {
			if p := r.of(s); p != "" && sameReport(absRoot, p, r.path) && s.Layer != "" {
				return s.Layer
			}
		}
	}
	return ""
}

// sameReport says whether two paths name the same report, relative to the root or not.
func sameReport(absRoot, a, b string) bool {
	abs := func(p string) string {
		if !filepath.IsAbs(p) {
			p = filepath.Join(absRoot, p)
		}
		return filepath.Clean(p)
	}
	return abs(a) == abs(b)
}

func suiteOfLcov(absRoot, lcov string) (config.Suite, bool) {
	cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
	if err != nil {
		return config.Suite{}, false
	}
	want := filepath.Clean(lcov)
	if !filepath.IsAbs(want) {
		want = filepath.Join(absRoot, want)
	}
	for _, s := range cfg.Tests {
		if s.Lcov == "" {
			continue
		}
		p := s.Lcov
		if !filepath.IsAbs(p) {
			p = filepath.Join(absRoot, p)
		}
		if filepath.Clean(p) == filepath.Clean(want) {
			return s, true
		}
	}
	return config.Suite{}, false
}

// ruleCodeShape is a rule's code — `UNIT-B01`, a letter or two and a number —, the codes a
// spec declares as a rule's line; a data state (`UNIT-DS-…`) or a flow is not one.
func ruleCodeShape(unit string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(unit) + `-[A-Z]{1,2}` + config.RuleNumber + `$`)
}

// withoutCitedRules keeps, of the codes a spec's file names, the rules it declares as a rule's
// line or that its features tag a scenario of, and every code of another shape. A rule cited
// only in a sentence and tagged by no feature — "the old `UNIT-B01`" in the rule that replaced
// it — is not declared: it kept the old suites' proof of it in the map, and the spec at their
// revision for good (reported from a project). A rule a feature tags is declared whatever the
// form of its line — a plain list item (“ - `UNIT-B06`: … “) is one (reported from a
// project: its green test stopped counting). A spec with no rule line keeps every code.
func withoutCitedRules(path, unit string, codes, scenarios []string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return codes
	}
	defined := map[string]bool{}
	re := scan.RuleDefinitionRE()
	for _, line := range strings.Split(string(b), "\n") {
		if m := re.FindStringSubmatch(line); m != nil {
			defined[m[1]] = true
		}
	}
	if len(defined) == 0 {
		return codes
	}
	for _, c := range scenarios {
		defined[testsig.ScenarioRoot(c)] = true
	}
	shape := ruleCodeShape(unit)
	var out []string
	for _, c := range codes {
		if r := testsig.ScenarioRoot(c); shape.MatchString(r) && !defined[r] {
			continue
		}
		out = append(out, c)
	}
	return out
}

// featureScenarios are the scenarios the features of each spec declare (`covered_by`), with
// their variants — what the ingestion keeps of a proof (mapx.SetScenarios).
func featureScenarios(g *mapx.Graph, absRoot string) map[string][]string {
	out := map[string][]string{}
	for _, e := range g.Edges {
		if e.Type != mapx.EdgeCoveredBy {
			continue
		}
		b, err := os.ReadFile(filepath.Join(absRoot, e.To))
		if err != nil {
			continue // @resilient: an unreadable feature declares nothing; the map notices a missing file
		}
		out[e.From] = append(out[e.From], testsig.FeatureScenarios(string(b))...)
	}
	return out
}
