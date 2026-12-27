// @anchors
//   code: ICGNT
//   ref: INCHN

package gate

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/testsig"
)

// Checkers internos: verificações que o CLI faz lendo TEXTO (não invoca ferramenta
// externa). São a instância "determinística interna" do medidor (QUALITY §3). Cada
// um recebe o conteúdo do alvo e devolve veredito + detalhe.
//
// Este registro é extensível: um gate no anchors.yaml com `check: <nome>` roteia
// para o checker de nome correspondente aqui.
var internalCheckers = map[string]func(content string, n mapx.Node) (Verdict, string){
	"non-empty":           checkNonEmpty,
	"has-code":            checkHasScenarioCode,
	"guide-has-checklist": checkGuideHasChecklist,
	"coverage-delta":      checkCoverageDelta,
	"tests-pass":          checkTestsPass,
	"route-declared":      checkRouteDeclared,
}

// checkersWithRoot são checkers que precisam da RAIZ do projeto (ex.: para invocar
// git), além do conteúdo. Roteados à parte dos checkers puros de conteúdo.
var checkersWithRoot = map[string]func(content string, n mapx.Node, root string) (Verdict, string){
	"updated-at-atual": checkUpdatedAt,
}

// checkersWithGraph são checkers RELACIONAIS: confrontam um nó contra seus vizinhos no
// mapa (arestas). Recebem o grafo, a raiz (para ler os arquivos vizinhos) e a config (p/
// o de-para de regimes e as superfícies da unidade — STRUCTURE §2.3). É a classe de gates
// que atravessa a unidade — ex.: feature↔test (cada cenário da feature está implementado
// no teste ligado, roteado pelo regime do cenário?).
var checkersWithGraph = map[string]func(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string){
	"line-coverage":                   checkLineCoverage,
	"mutation-score":                  checkMutationScoreUnderLoad,
	"progress-honest":                 checkProgressHonest,
	"plan-doctrine-exists":            checkPlanDoctrineExists,
	"doctrine-realized":               checkDoctrineRealized,
	"freeze-consistent":               checkFreezeConsistent,
	"guidance-linked":                 checkGuidanceLinked,
	"progress-intact":                 checkProgressIntact,
	"tests-retried":                   checkTestsRetried,
	"frozen-touched":                  checkFrozenTouched,
	"scenario-coverage":               checkScenarioCoverage,
	"revision-orphans":                checkRevisionOrphans,
	"feature-spec-match":              checkFeatureSpecMatch,
	"test-feature-match":              checkTestFeatureMatch,
	"flag-scenario-grammar":           checkFlagScenarioGrammar,
	"flag-scenarios-complete":         checkFlagScenariosComplete,
	"flag-scenario-exists":            checkFlagScenarioExists,
	"flag-scenario-governs":           checkFlagScenarioGoverns,
	"flag-covered":                    checkFlagCovered,
	"spec-doctrine-exists":            checkSpecDoctrineExists,
	"doctrine-not-duplicated":         checkDoctrineNotDuplicated,
	"spec-realizes-doctrine":          checkSpecRealizesDoctrine,
	"failure-handled":                 checkFailureHandled,
	"failure-logged":                  checkFailureLogged,
	"failure-declared":                checkFailureDeclared,
	"feature-test-match":              checkFeatureTestMatch,
	"scenario-identity":               checkScenarioIdentity,
	"scenario-type-aligned":           checkScenarioTypeAligned,
	"scenario-letter-declared":        checkScenarioLetterDeclared,
	"spec-feature-match":              checkSpecFeatureMatch,
	"code-reference-valid":            checkCodeReferenceValid,
	"symbol-exists":                   checkSymbolExists,
	"cross-unit-citation":             checkCrossUnitCitation,
	"code-conforms":                   checkCodeConforms,
	"mutants-concluded":               checkMutantsConcluded,
	"failure-outcomes-answered":       checkFailureOutcomesAnswered,
	"journey-decided":                 checkJourneyDecided,
	"journey-proven":                  checkJourneyProven,
	"flow-linked":                     checkFlowLinked,
	"flow-decided":                    checkFlowDecided,
	"flow-complete":                   checkFlowComplete,
	"flow-proven":                     checkFlowProven,
	"flow-exceptions":                 checkFlowExceptions,
	"shared-write-decided":            checkSharedWriteDecided,
	"cache-gone-decided":              checkCacheGoneDecided,
	"failure-cause-closed":            checkFailureCauseClosed,
	"scenario-asserts":                checkScenarioAsserts,
	"domain-declared":                 checkDomainDeclared,
	"rule-uses-declared":              checkRuleUsesDeclared,
	"rule-uses-resolve":               checkRuleUsesResolve,
	"rule-uses-implemented":           checkRuleUsesImplemented,
	"contract-impact":                 checkContractImpact,
	"single-test-per-unit":            checkSingleTestPerUnit,
	"test-has-assertion":              checkTestHasAssertion,
	"test-exercises-unit":             checkTestExercisesUnit,
	"test-ref-matches-unit":           checkTestRefMatchesUnit,
	"branch-coverage":                 checkBranchCoverage,
	"examples-match":                  checkExamplesMatch,
	"variants-proven":                 checkVariantsProven,
	"reads-written":                   checkReadsWritten,
	"external-proven":                 checkExternalProven,
	"recording-current":               checkRecordingCurrent,
	"bypass-proven":                   checkBypassProven,
	"states-required":                 checkStatesRequired,
	"header-layer-declared":           checkHeaderLayerDeclared,
	"schema-bound":                    checkSchemaBound,
	"operation-implemented":           checkOperationImplemented,
	"contract-version-bumped":         checkContractVersionBumped,
	"client-version-current":          checkClientVersionCurrent,
	"contract-generated":              checkContractGenerated,
	"twins-agree":                     checkTwinsAgree,
	"table-specified":                 checkTableSpecified,
	"version-tested":                  checkVersionTested,
	"workflow-of-scenario":            checkWorkflowOfScenario,
	"architecture-tree":               checkArchitectureTree,
	"layer-in-container":              checkLayerInContainer,
	"relationship-honored":            checkRelationshipHonored,
	"component-specified":             checkComponentSpecified,
	"api-on-relationship":             checkAPIOnRelationship,
	"data-ownership":                  checkDataOwnership,
	"containers-agree":                checkContainersAgree,
	"runbook-for-failure":             checkRunbookForFailure,
	"incident-closed":                 checkIncidentClosed,
	"token-defined":                   checkTokenDefined,
	"states-designed":                 checkStatesDesigned,
	"inventory-specified":             checkInventorySpecified,
	"record-code-unique":              checkRecordCodeUnique,
	"record-shape":                    checkRecordShape,
	"record-cited-exists":             checkRecordCitedExists,
	"record-cited-superseded":         checkRecordCitedSuperseded,
	"record-history-kept":             checkRecordHistoryKept,
	"decision-realised":               checkDecisionRealised,
	"matrix-floor":                    checkMatrixFloor,
	"radar-rendered":                  checkRadarRendered,
	"matrix-fragile":                  checkMatrixFragile,
	"risk-exposure-computed":          checkRiskExposureComputed,
	"risk-owned":                      checkRiskOwned,
	"risk-responded":                  checkRiskResponded,
	"risk-accepted-decided":           checkRiskAcceptedDecided,
	"threat-controlled":               checkThreatControlled,
	"vulnerability-deadline":          checkVulnerabilityDeadline,
	"matrix-history":                  checkMatrixHistory,
	"requirement-evidenced":           checkRequirementEvidenced,
	"requirement-accepted":            checkRequirementAccepted,
	"trigger-fired":                   checkTriggerFired,
	"decision-parameter":              checkDecisionParameter,
	"matrix-guide-shape":              checkMatrixGuideShape,
	"presentation-exhaustive":         checkPresentationExhaustive,
	"presentation-conflict":           checkPresentationConflict,
	"presentation-copy-single-source": checkPresentationCopySingleSource,
	"presentation-observable":         checkPresentationObservable,
	// Precisa de `cfg` para ler a própria opção `enforce_section_language` — ver checkSpecSections.
	"spec-sections": checkSpecSections,
	"header-valid": func(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
		if cfg.LayerHeadless(n.Layer) {
			return Skip, i18n.T("gate.header.skip_headless", n.Layer)
		}
		if v, msg := checkHeaderConforms(content, n, cfg); v != Pass {
			return v, msg
		}
		return checkOwnCode(content, n, g, cfg.CommentsFor(n.ID))
	},
	"count-honored":            checkCountHonored,
	"trigger-declared":         checkTriggerDeclared,
	"route-exists":             checkRouteExists,
	"placeholder-filled":       checkPlaceholderFilled,
	"rule-implemented":         checkRuleImplemented,
	"vr-baseline":              checkVRBaseline,
	"vr-states-covered":        checkVRStatesCovered,
	"vr-scenarios-tested":      checkVRScenariosTested,
	"vr-scenarios-of-states":   checkVRScenariosOfStates,
	"vr-tests-of-scenarios":    checkVRTestsOfScenarios,
	"contract-tested":          checkContractTested,
	"api-contracts-resolve":    checkAPIContractsResolve,
	"api-errors-declared":      checkAPIErrorsDeclared,
	"error-codes-honored":      checkErrorCodesHonored,
	"validation-transitions":   checkValidationTransitions,
	"error-message-declared":   checkErrorMessageDeclared,
	"env-declared":             checkEnvDeclared,
	"dep-declared":             checkDepDeclared,
	"dep-honored":              checkDepHonored,
	"used-by-declared":         checkUsedByDeclared,
	"nav-annotated":            checkNavAnnotated,
	"nav-matches-spec":         checkNavMatchesSpec,
	"nav-symmetric":            checkNavSymmetric,
	"nav-reachable":            checkNavReachable,
	"test-level-codes":         checkTestLevelCodes,
	"duplication":              checkDuplication,
	"ref-resolves":             checkRefResolves,
	"layer-boundary":           checkLayerBoundary,
	"dependency-honored":       checkDependencyHonored,
	"contract-status-declared": checkContractStatusDeclared,
	"proof-crosses-boundary":   checkProofCrossesBoundary,
	"unit-complete":            checkUnitComplete,
	"plan-seeds-valid":         checkPlanSeedsValid,
	"plan-source-declared":     checkPlanSourceDeclared,
	"plan-concerns":            checkPlanConcerns,
	"phase-ordered":            checkPhaseOrdered,
	"phase-exists":             checkPhaseExists,
	"parent-valid":             checkParentValid,
	"plan-revised":             checkPlanRevised,
	"plan-change-justified":    checkPlanChangeJustified,
	"obligation-honored":       checkObligationHonored,
	"sibling-guard":            checkSiblingGuard,
	"pagination-honored":       checkPaginationHonored,
	"open-questions-resolved":  checkOpenQuestions,
	"rule-types":               checkRuleTypes,
	"identity-consistent":      checkIdentityConsistent,
	"region-pair-honored":      checkRegionPairHonored,
	"evidence-fresh":           checkEvidenceFresh,
	"testid-consistent":        checkTestIDCoherent,
	"section-required":         checkSectionRequired,
	"testid-queried-exists":    checkQueriedTestIDExists,
	"mock-typed":               checkMockTyped,
	"mock-stamped":             checkMockStamped,
	"test-traceable":           checkTestTraceable,
	"code-cataloged":           checkCodeCataloged,
	"value-anchored":           checkValueAnchored,
	"docs-fresh":               checkDocsFresh,
	"docs-covered":             checkDocsCovered,
	"doc-required":             checkDocRequired,
	"doc-self-contained":       checkDocSelfContained,
}

func runInternal(name string, n mapx.Node, root string, graph *mapx.Graph, cfg *config.Config) (Verdict, string) {
	content, err := readFile(root, n.ID)
	if err != nil {
		return Fail, i18n.T("gate.read_file_failed", err.Error())
	}
	if ownTextChecks[name] {
		return ownTextScoped(name, string(content), n, root, graph, cfg)
	}
	return dispatchInternal(name, string(content), n, root, graph, cfg)
}

// ownTextChecks are the checks whose verdict depends only on the file's own text, path, kind
// and the configuration — never the map, the project's other files, git or an ingested
// signal. A change cannot break such a file without editing it, so an incremental check
// charges it only for what the change wrote (`ownTextScoped`). `code-conforms` reads git for
// a renamed file's past names and applies the same rule itself (`CDCNC-B13`, `B17`).
//
// A check joins the list only when its signature ignores the root and the graph and its body
// reads no signal: `TestOwnTextChecks` holds the list to that.
var ownTextChecks = map[string]bool{
	"non-empty": true, "has-code": true, "guide-has-checklist": true, "route-declared": true,
	"dependency-honored": true, "header-layer-declared": true, "matrix-floor": true,
	"matrix-fragile": true, "matrix-guide-shape": true, "record-shape": true,
	"region-pair-honored": true, "risk-exposure-computed": true, "risk-owned": true,
	"scenario-identity": true, "scenario-letter-declared": true, "scenario-type-aligned": true,
	"spec-sections": true,
}

// ownTextScoped runs a check of the file's own text as an incremental check should: a file of
// the impact radius the change did not edit is skipped, and in a file it edited what failed at
// the base the change is measured from is inherited. A new gate, or one made stricter, charged
// every file of the radius for what each held long before: 298 files of one project barred a
// fix that touched none of them. `check --all` names no base, and judges every file whole.
//
// The findings are compared by their text with the numbers dropped — line numbers move with
// the edit — and counted: one more of the same is new. With anything new the verdict stands
// with all its findings, the inherited ones still in sight.
func ownTextScoped(name, content string, n mapx.Node, root string, graph *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if cfg != nil && len(cfg.Alterados) > 0 && !actuallyChanged(n.ID, cfg.Alterados) {
		return Skip, i18n.T("gate.own_text.not_changed")
	}
	v, msg := dispatchInternal(name, content, n, root, graph, cfg)
	if v != Fail && v != Diverge {
		return v, msg
	}
	before, ok := contentAtBase(root, n.ID, cfg)
	if !ok {
		return v, msg
	}
	bv, bmsg := dispatchInternal(name, before, n, root, graph, cfg)
	if bv != Fail && bv != Diverge {
		return v, msg
	}
	if newFindings(msg, bmsg) {
		return v, msg
	}
	return Skip, i18n.T("gate.own_text.inherited", msg)
}

// findingDigitsRE are the numbers a finding carries — lines, counts — dropped to compare it.
var findingDigitsRE = regexp.MustCompile(`\d+`)

// newFindings says the message holds a finding the base's did not: each part — a line, or a
// clause after "; " — compared with its numbers dropped, and counted.
func newFindings(msg, base string) bool {
	parts := func(s string) []string {
		var out []string
		for _, l := range strings.Split(s, "\n") {
			for _, p := range strings.Split(l, "; ") {
				if p = strings.TrimSpace(findingDigitsRE.ReplaceAllString(p, "#")); p != "" {
					out = append(out, p)
				}
			}
		}
		return out
	}
	had := map[string]int{}
	for _, p := range parts(base) {
		had[p]++
	}
	for _, p := range parts(msg) {
		if had[p] == 0 {
			return true
		}
		had[p]--
	}
	return false
}

// dispatchInternal runs the named check over a content.
func dispatchInternal(name, content string, n mapx.Node, root string, graph *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if fn, ok := checkersWithGraph[name]; ok {
		return fn(content, n, root, graph, cfg)
	}
	if fn, ok := checkersWithRoot[name]; ok {
		return fn(content, n, root)
	}
	fn, ok := internalCheckers[name]
	if !ok {
		return Pending, i18n.T("gate.checker_not_implemented", name)
	}
	return fn(content, n)
}

// checkersComGate: os agregados que precisam saber QUAL instância os invocou.
//
// Os demais checkers respondem a mesma pergunta sempre, e por isso `cfg` lhes basta. Um
// gate GENÉRICO não: `marker-parity` só sabe o que procurar depois de ler o próprio
// `marker_prefix`, e um projeto declara vários deles. Sem o `config.Gate` aqui, todas as
// instâncias veriam a mesma configuração — ou nenhuma.
var checkersComGate = map[string]func(g config.Gate, root string, graph *mapx.Graph, cfg *config.Config) (Verdict, string){
	"marker-parity": checkMarkerParity,
	// AGREGADO: um veredito por DOCUMENTO, não por unidade. A versão por-nó produziu 37
	// cards que escreviam nos mesmos dois arquivos, e cada merge invalidava os outros 36.
	"doc-required": checkDocRequiredAggregate,
	// The stages the workflows call against the ones the configuration declares: a question
	// of the project, never of one file.
	"pipeline-wired": checkPipelineWired,
	// A product's version against the one at HEAD: a question of the project's sources.
	"version-forward": checkVersionForward,
	"changelog-valid": checkChangelogValid,
}

// runInternalAggregate executa um checker interno de escopo batch/project.
//
// Difere do `runInternal` num ponto que não é detalhe: NÃO há arquivo para ler. O
// escopo é o conjunto, então o checker recebe um nó vazio e se orienta por `root` e
// `cfg`. Tentar ler o conteúdo de um alvo aqui (como o runInternal faz) devolveria
// erro de leitura e o gate reprovaria por um arquivo que nunca existiu.
func runInternalAggregate(g config.Gate, root string, graph *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if fn, ok := checkersComGate[g.Check]; ok {
		return fn(g, root, graph, cfg)
	}
	fn, ok := checkersWithGraph[g.Check]
	if !ok {
		return Pending, i18n.T("gate.aggregate_checker_unknown", g.Check)
	}
	return fn("", mapx.Node{}, root, graph, cfg)
}

// non-empty: the file is not empty nor whitespace only. Trivial, but it catches
// placeholders.
//
// For a FEATURE, though, "not empty" cannot be measured in bytes. The Gherkin header
// (`# language`, the @anchors header, the tags and the `Feature:` line) already fills
// eight lines WITHOUT declaring a single scenario — and the file passed, because
// `TrimSpace` only catches the literally empty file.
//
// Measured in the reference app: 12 features under `services/` with exactly that shape —
// eight lines, zero scenarios — all approved by this gate while it was blocking. The
// empty shell crossed the pipeline looking like coverage: the unit had its three pieces,
// and the middle one said nothing.
//
// What counts as substance depends on the artifact, and for a feature it is the SCENARIO
// — the unit the feature exists to declare.
func checkNonEmpty(content string, n mapx.Node) (Verdict, string) {
	if strings.TrimSpace(content) == "" {
		return Fail, i18n.T("gate.empty_file")
	}
	if n.Kind == mapx.KindFeature && !scenarioRE.MatchString(content) {
		return Fail, i18n.T("gate.feature_no_scenario")
	}
	return Pass, ""
}

// spec-sections: uma spec deve CATALOGAR ao menos uma regra/estado com código — o
// sinal mínimo de que não é um esqueleto vazio (SPEC §8). Um item catalogado conta em
// qualquer forma ESTRUTURADA com identidade:
//   - cabeçalho:      `### CODE-...`
//   - linha de tabela: `| CODE-... |`  (ou `| \`CODE-...\` |`)
//   - bullet-negrito:  `- **CODE-...**` (marcação deliberada, não prosa)
//
// O que NÃO conta é uma menção SOLTA em prosa (sem heading, tabela nem negrito). O
// gate mede substância (a regra tem código e um lugar), não a forma exata — o app de referência usa
// os três formatos e todos cumprem o espírito.
// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func specHeadingRE() *regexp.Regexp {
	return regexp.MustCompile("(?m)^###\\s+[A-Z0-9]" + config.CodeLengthPattern() + "-")
}

// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func specTableRE() *regexp.Regexp {
	return regexp.MustCompile("(?m)^\\|\\s*`?[A-Z0-9]" + config.CodeLengthPattern() + "-")
}

// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func specBoldBulletRE() *regexp.Regexp {
	return regexp.MustCompile("(?m)^\\s*[-*]\\s*\\*\\*`?[A-Z0-9]" + config.CodeLengthPattern() + "-")
}

// updated-at-atual: o `updated_at` do header bate com a data do ÚLTIMO COMMIT que
// tocou o arquivo (só ANO-MÊS-DIA — nunca hora; editar num horário e commitar noutro
// do mesmo dia é OK). A manutenção do campo é de quem alterou; este gate confronta e
// força a correção quando o dia diverge — a âncora não pode mentir sobre quando mudou.
// Reparável por `anchors check --fix` (escreve a data do commit no header).
var updatedAtRE = regexp.MustCompile(`updated_at:\s*(\d{4}-\d{2}-\d{2})`)

func checkUpdatedAt(content string, n mapx.Node, root string) (Verdict, string) {
	m := updatedAtRE.FindStringSubmatch(content)
	if m == nil {
		return Skip, "" // sem updated_at declarado — o gate header-valid cobra o header
	}
	declared := m[1]

	// EDIÇÃO NÃO-COMMITADA: a "última alteração" é AGORA, não o último commit (que é
	// de um dia anterior). Desempate pela data do SISTEMA: o header deve dizer HOJE
	// (o dia da alteração em curso). Se disser, ok; senão, o autor esqueceu de
	// atualizar para o dia em que está mexendo.
	mudou, sabido := uncommitted(root, n.ID)
	if !sabido {
		// Sem git não há como saber se o arquivo mudou NEM qual foi o último commit.
		// Antes isto caía no ramo "commitado" e devolvia "arquivo sem commit
		// (novo/untracked)" — uma afirmação FALSA e específica, que mandava o autor
		// investigar o arquivo quando o que falta é o repositório.
		return Skip, i18n.T("gate.updated_at.no_git")
	}
	if mudou {
		today := gitmeta.Today()
		if declared == today {
			return Pass, "" // atualizado para hoje (a alteração em curso)
		}
		// Only the date differs from HEAD: today is not owed — the content did not change, and
		// `anchors touch` rightly bumps no date alone. Sending the author to it was a dead end
		// (reported from a project): HEAD's date is the way back. The very content of HEAD is
		// judged as HEAD is, by its last commit.
		headDate, dateOnly := dateOnlyChange(content, root, n.ID)
		switch {
		case !dateOnly:
			return Fail, i18n.T("gate.updated_at.uncommitted_diff", declared, today, today)
		case headDate != declared:
			return Fail, i18n.T("gate.updated_at.date_only", declared, headDate, headDate, n.ID)
		}
	}

	// COMMITADO: compara com a data do último commit que tocou o arquivo (só o dia).
	gitDate, ok := lastCommitDate(root, n.ID)
	if !ok {
		return Pending, i18n.T("gate.updated_at.no_commit")
	}
	if declared != gitDate {
		return Fail, i18n.T("gate.updated_at.diff", declared, gitDate, gitDate)
	}
	return Pass, ""
}

// dateOnlyChange says whether `content` differs from the file at HEAD only by its
// `updated_at`, and gives HEAD's date.
func dateOnlyChange(content, root, rel string) (headDate string, ok bool) {
	base, inHead := gitmeta.AtHead(root, rel)
	if !inHead {
		return "", false
	}
	m := updatedAtRE.FindStringSubmatch(base)
	if m == nil || updatedAtRE.ReplaceAllString(base, "updated_at: ") != updatedAtRE.ReplaceAllString(content, "updated_at: ") {
		return "", false
	}
	return m[1], true
}

// identidade no header: `code:` (posse — o dono, ex.: a spec) OU `ref:` (referência —
// o resto da unidade aponta o código da unidade que realiza/cobre/prova). Um dos dois
// é obrigatório para camadas REGIDAS; qual depende do papel do arquivo. Camadas
// RECONHECIDAS (sem spec) usam `layer:` como identidade mínima (ver `anchors guide header`).
// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func headerCodeRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `code:\s*[A-Z0-9]` + config.CodeLengthPattern() + `\b`)
}

// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func headerRefRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `ref:\s*[A-Z0-9]` + config.CodeLengthPattern() + `\b`)
}

var headerLayerRE = regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `layer:\s*\S+`)

// headerLayerValueRE captura o VALOR do `layer:` declarado no header.
var headerLayerValueRE = regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `layer:\s*(\S+)`)

// isRecognizedLayer decide se o arquivo pertence a uma layer reconhecida — pela tag
// do nó OU pelo `layer:` DECLARADO no header. O header importa porque um TESTE de um
// arquivo de layer reconhecida é classificado como `kind: test` (o pattern de test é
// mais específico que o da layer), perdendo a tag da layer; mas ele declara
// `layer: <reconhecida>` no header, e o header é a fonte da verdade da identidade.
func isRecognizedLayer(n mapx.Node, content string) bool {
	// A Estrutura do projeto é a fonte da verdade: uma layer com `regime: declarativo`
	// é RECONHECIDA (não origina regra), qualquer que seja seu nome — o vocabulário de
	// camadas pertence ao projeto (anchors.yaml), não ao engine. Ver STRUCTURE.md.
	if n.Regime == "declarativo" {
		return true
	}
	// REGIME DECLARADO E DIFERENTE encerra a decisão: o projeto disse o que a layer é, e
	// o fallback por nome não pode contradizê-lo.
	//
	// Sem esta linha, a Estrutura era fonte da verdade só na direção que DISPENSA. Uma
	// layer `infra` que declara `regime: regra` continuava caindo no fallback — e ali
	// `infra` é um dos nomes canônicos de layer declarativa (DAO, adaptador, o que não
	// decide nada).
	//
	// Medido no projeto de referência: `packages/infra/` é CDK COM regra — três unidades
	// com 19 regras e invariantes somados, 61 testes, toda mutação detectada — e o
	// `unit-complete` respondia INDETERMINADO nas três, por causa do NOME da layer. Nem
	// passa nem acusa, e parece cobertura.
	// NO NAME DECIDES. A fallback to fixed layer names (`dao`, `infra`, `presentation`,
	// `domain-types`) used to exempt them when no regime was declared: a structure guessed
	// from names, in a gate, against "Anchors proposes no structure". Only the regime the
	// project declares makes a layer recognized (measured
	// first: two projects declare `regime: declarativo` on all four).
	return false
}

// isRecognizedLayerCfg decide o mesmo, consultando a ESTRUTURA para a layer que a spec
// declara no header.
//
// A distinção existe porque o nó de uma SPEC tem `layer: spec` — ela casa `**/*.spec.md`,
// e o `Regime` copiado para o nó é o da layer `spec`, não o da unidade. O regime que o
// projeto declarou para `infra` nunca chegava aqui, e a decisão caía no fallback por nome.
//
// Medido: `packages/infra/` do projeto de referência é CDK COM regra — três unidades, 19
// regras e invariantes somados, 61 testes —, o projeto declarou `regime: comportamental`
// na layer, e o `unit-complete` seguiu respondendo INDETERMINADO. Nem passa nem acusa, e
// parece cobertura.
func isRecognizedLayerCfg(n mapx.Node, content string, cfg *config.Config) bool {
	if n.Regime == "declarativo" {
		return true
	}
	// A layer da UNIDADE, que a spec declara no header — e o regime QUE O PROJETO deu a
	// ela. Declarado e diferente de `declarativo` encerra a decisão: a Estrutura é fonte
	// da verdade nas duas direções, não só na que dispensa.
	if cfg != nil {
		if m := headerLayerValueRE.FindStringSubmatch(content); m != nil {
			if l, ok := cfg.Layers[strings.TrimSpace(m[1])]; ok && l.Regime != "" {
				return l.Regime == "declarativo"
			}
		}
	}
	return isRecognizedLayer(n, content)
}

// commentsUndeclared is the alert of a gate that needs a file's comments — its header, its
// flags — when the project declares none for it (`dialect.comments`): the core knows no
// language's comments, and a gate that cannot read the file says so instead of passing.
func commentsUndeclared(rel string) (Verdict, string) {
	return Pending, i18n.T("gate.comments_undeclared", rel)
}

// header-valid: o arquivo tem o BLOCO DE CABEÇALHO do Anchors (`@anchors`) no topo, com o
// mínimo obrigatório — a identidade (`code:`, `ref:`, ou `layer:` onde não há unidade). O
// guide de header (anchors guide header) é a régua; este gate verifica presença + mínimo,
// em qualquer dialeto de comentário. Detalhes extras (updated_at, tags) são opcionais — o
// gate só cobra o piso.
func checkHeaderConforms(content string, n mapx.Node, cfg *config.Config) (Verdict, string) {
	// Arquivo BINÁRIO não carrega cabeçalho — não há sintaxe de comentário num PNG.
	// A identidade dele está no NOME (`<Unidade>.<CODE>-VR-<variante>.png`), que é o
	// que o `identity-consistent` confronta. Cobrar header aqui exigiria o impossível
	// e barraria todo commit de baseline visual.
	if isBinary(content) {
		return Skip, i18n.T("gate.header.binary")
	}
	// ROTEIRO de teste executável (.yaml do runner e2e): mesma razão do binário acima,
	// por um caminho diferente. A identidade dele está no NOME do arquivo
	// (`<CODE>-A01.yaml`, que é como o `tested-by` o encontra) e nas `tags:`, que o
	// próprio runner consome — e o formato é do RUNNER, não nosso: um bloco `@anchors`
	// no topo de um YAML de flow é comentário morto para quem o executa.
	//
	// A alternativa era retrofitar 717 arquivos com um cabeçalho que nenhum deles jamais
	// teve — e o gate só passou a vê-los porque a layer `e2e-flow` os trouxe para o
	// grafo (para que a execução de E2E pudesse deixar carimbo). Cobrar deles um contrato
	// escrito depois seria transformar a chegada ao mapa em 717 defeitos retroativos.
	cs := cfg.CommentsFor(n.ID)
	if cs == nil {
		return commentsUndeclared(n.ID)
	}
	// The header is the block AT THE TOP, read as the map reads it (`scan.AnchorsHeader`):
	// an `@anchors` further down — a fixture in a test, a template, a message — is text.
	// Read over the whole file, a code file with the word in a string had "a header
	// without identity", and one with none at the top passed the block test.
	block := scan.AnchorsHeader([]byte(content), cs)
	if block == nil {
		// A block below the top, with no reason declared, is not read as the header: the
		// map takes the file as having none.
		if scan.HeaderOffTop([]byte(content), cs) {
			return Fail, i18n.T("gate.header.off_top")
		}
		return Fail, i18n.T("gate.header.missing_block")
	}
	content = string(block)
	// A `code:` or `ref:` whose value is not an identity code is not read as one: without
	// naming it, the file was told it has no identity, and whoever wrote `code: foo-1` went
	// looking for a missing line that was there.
	if field, value, ok := malformedHeaderCode(content); ok {
		return Fail, i18n.T("gate.header.code_malformed", field, value, codeLengthsText())
	}
	// A guide or a document belongs to no unit: no spec owns it and it points at none, so
	// its minimal honest identity is the layer it is in — the same as a recognized layer's.
	// A test SUPPORT file — helpers and fixtures shared by other tests — belongs to no
	// single unit either.
	if n.Kind == mapx.KindGuide || n.Kind == mapx.KindDoc || n.Support {
		if !headerLayerRE.MatchString(content) &&
			!headerCodeRE().MatchString(content) && !headerRefRE().MatchString(content) {
			return Fail, i18n.T("gate.header.recognized_missing_id")
		}
		return Pass, ""
	}
	// Camada RECONHECIDA (sem spec): `layer:` é a identidade mínima suficiente. The layer is
	// read as the project declares it: a test node carries no regime of its own, and by the
	// name alone only the canonical names passed — a declarative layer the project named
	// otherwise (`shared-data`) failed "no identity".
	if isRecognizedLayerCfg(n, content, cfg) {
		if !headerLayerRE.MatchString(content) &&
			!headerCodeRE().MatchString(content) && !headerRefRE().MatchString(content) {
			return Fail, i18n.T("gate.header.recognized_missing_id")
		}
		return Pass, ""
	}
	// Camada REGIDA (ou spec): exige posse ou referência.
	if !headerCodeRE().MatchString(content) && !headerRefRE().MatchString(content) {
		return Fail, i18n.T("gate.header.governed_missing_id")
	}
	return Pass, ""
}

// headerCodeValueRE captures each `code:` and `ref:` line of a header with its whole value.
var headerCodeValueRE = regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `(code|ref):[^\S\n]*([^\n]*)$`)

// malformedHeaderCode returns the first `code:` or `ref:` value of a header block that is
// not an identity code — upper-case letters and digits, at a length the project declares.
// A `ref:` may list several codes, separated by commas or spaces; a block comment's closer
// ends the value.
func malformedHeaderCode(block string) (field, value string, ok bool) {
	valid := regexp.MustCompile(`^[A-Z0-9]` + config.CodeLengthPattern() + `$`)
	for _, m := range headerCodeValueRE.FindAllStringSubmatch(block, -1) {
		v := m[2]
		for _, closer := range []string{"-->", "*/"} {
			if i := strings.Index(v, closer); i >= 0 {
				v = v[:i]
			}
		}
		for _, c := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\r' }) {
			if !valid.MatchString(c) {
				return m[1], c, true
			}
		}
	}
	return "", "", false
}

// codeLengthsText is the lengths the project declares, for a reader: "5", "4 or 5".
func codeLengthsText() string {
	ls := make([]string, 0, len(config.CodeLengths))
	for _, l := range config.CodeLengths {
		ls = append(ls, strconv.Itoa(l))
	}
	if len(ls) <= 1 {
		return strings.Join(ls, "")
	}
	return strings.Join(ls[:len(ls)-1], ", ") + " or " + ls[len(ls)-1]
}

// checkOwnCode: does the header carry the file's OWN code, and is no other file in the map
// carrying the same one? Since format 7 every governed file is addressable by a code of its
// own — the dependency chain (`dep:` on the importer, `@used-by` on what it exports) names
// files by it —, and a `ref:` alone names the unit, not the file. Two files with one code
// are one address for two places: whoever follows it lands on either.
func checkOwnCode(content string, n mapx.Node, g *mapx.Graph, cs *config.Comments) (Verdict, string) {
	block := scan.AnchorsHeader([]byte(content), cs)
	if block == nil {
		return Pass, ""
	}
	m := headerOwnCodeRE().FindStringSubmatch(string(block))
	if m == nil {
		return Fail, i18n.T("gate.header.no_own_code")
	}
	if g != nil {
		var others []string
		for _, x := range g.Nodes {
			if x.ID != n.ID && x.FileCode == m[1] {
				others = append(others, x.ID)
			}
		}
		if len(others) > 0 {
			sort.Strings(others)
			return Fail, i18n.T("gate.header.code_taken", m[1], strings.Join(others, ", "))
		}
	}
	return Pass, ""
}

// headerOwnCodeRE captures the code of the header's `code:` line.
func headerOwnCodeRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `code:\s*([A-Z0-9]` + config.CodeLengthPattern() + `)\b`)
}

func checkSpecSections(content string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	// O PLACEHOLDER não é cobrado aqui, e antes era: este gate casava as frases dos
	// templates em português ("[Descreva aqui]", "TODO: descrever"), o que quebraria na
	// tradução — e, pior, duplicava o gate `placeholder-preenchido`, que faz o mesmo
	// confronto com o vocabulário universal (`TODO`/`FIXME`/`XXX`/`campo: <valor>`) e
	// sabe distinguir o marcador real do exemplo de sintaxe.
	//
	// Dois gates sobre o mesmo defeito produzem dois achados para um problema, e quem
	// corrige um continua barrado pelo outro sem entender por quê.
	catalogued := specHeadingRE().MatchString(content) ||
		specTableRE().MatchString(content) ||
		specBoldBulletRE().MatchString(content)
	if !catalogued {
		return Fail, i18n.T("gate.spec_sections.no_rules")
	}
	// "Ao menos uma" é o piso, e sozinho ele deixa passar o caso mais comum: a spec que
	// cataloga a primeira regra e escreve as outras nove em prosa. As nove ficam
	// invisíveis para TODOS os gates de identidade — não por estarem erradas, mas por não
	// terem código, e um gate que não enxerga a regra reporta verde sobre o que não
	// conferiu.
	if msg := siblingsWithoutCode(content); msg != "" {
		return Fail, msg
	}
	if msg := sectionsInWrongLanguage(content, cfg); msg != "" {
		return Fail, msg
	}
	return Pass, ""
}

// sectionsInWrongLanguage acha títulos de seção escritos em idioma DIFERENTE do `lang:`
// do projeto.
//
// Por que é um defeito, já que os confrontos de seção aceitam todos os idiomas: aceitar
// todos é o que impede a tradução do catálogo de quebrar acervo existente — decisão
// deliberada, e ela não deve virar licença para o acervo MISTO. Metade das specs com
// `## Visão Geral` e metade com `## Overview` é uma spec sem forma única, e nenhum outro
// gate reclama disso (cada um, sozinho, acha o que procura).
//
// Só reclama do que ele RECONHECE: um título fora do catálogo (`## Fora de escopo`, o
// léxico próprio do projeto) não é idioma errado, é seção que o framework não nomeia —
// acusá-la seria cobrar do projeto o vocabulário do engine.
func sectionsInWrongLanguage(content string, cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	// A opção mora no gate que hospeda este check. Sem instância declarada (o caso do
	// `--all` sintético), o default do framework vale: cobra.
	for _, g := range cfg.Gates {
		if g.Check == "spec-sections" && !g.ChecksSectionLanguage() {
			return ""
		}
	}
	lang := cfg.Lang
	if lang == "" {
		lang = i18n.Default
	}
	var fora []string
	for _, titulo := range headingTitles(content) {
		chave, idioma := i18n.SectionKeyFor(titulo)
		if chave == "" || idioma == lang {
			continue
		}
		esperado := i18n.TIn(lang, chave)
		if esperado == "" || strings.EqualFold(esperado, titulo) {
			continue
		}
		fora = append(fora, fmt.Sprintf("%q (%s) → %q", titulo, idioma, esperado))
	}
	if len(fora) == 0 {
		return ""
	}
	return i18n.T("gate.spec_sections.wrong_language", lang, strings.Join(fora, "; "))
}

// headingTitles devolve o texto dos títulos `##`..`####` do conteúdo.
func headingTitles(content string) []string {
	var out []string
	for linha := range strings.SplitSeq(content, "\n") {
		t := strings.TrimSpace(linha)
		if !strings.HasPrefix(t, "##") {
			continue
		}
		if t = strings.TrimSpace(strings.TrimLeft(t, "#")); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// seçãoVazia diz se a seção não tem CONTEÚDO — só o esqueleto.
//
// Conta como vazio: linha em branco, separador de tabela (`|---|---|`), cabeçalho de
// tabela (a linha de rótulos que precede o separador) e o divisor `---`. Qualquer outra
// coisa é conteúdo, e aí a ausência de código volta a ser o defeito que o gate pega.
func emptySection(linhas []string) bool {
	for i, l := range linhas {
		t := strings.TrimSpace(l)
		if t == "" || t == "---" {
			continue
		}
		if sepTabelaRE.MatchString(t) {
			continue
		}
		// Cabeçalho de tabela: linha de `|` cujo SUCESSOR imediato é o separador. Sem
		// olhar o sucessor, uma linha de dados seria confundida com rótulo.
		if strings.HasPrefix(t, "|") && i+1 < len(linhas) &&
			sepTabelaRE.MatchString(strings.TrimSpace(linhas[i+1])) {
			continue
		}
		return false
	}
	return true
}

// noContentRE: a dispensa honesta da SEÇÃO. Exige motivo — `@no-content` sozinho não
// conta, pelo mesmo princípio de `@no-rule`: dispensa sem porquê é a dispensa que ninguém
// revisa depois.
var noContentRE = regexp.MustCompile(`@no-content[^\S\n]*:[^\S\n]*\S+`)

var sepTabelaRE = regexp.MustCompile(`^\|[\s:|-]+\|?$`)

// leveledSectionRE casa um cabeçalho e captura o nível (para agrupar por pai) e o título.
var leveledSectionRE = regexp.MustCompile(`^(#{2,4})\s+(.+?)\s*$`)

// siblingsWithoutCode acha a seção que DEVERIA catalogar e não cataloga.
//
// O difícil é separar "seção de regra sem código" de "seção de prosa" — `## Visão Geral`
// e `## Restrições` não catalogam nada e não devem ser cobradas. A pergunta não se
// responde pelo título (cada projeto nomeia como quer), e sim pela VIZINHANÇA: entre as
// seções irmãs sob o mesmo pai, se algumas catalogam com código e outras não, as sem
// código destoam do padrão que a própria spec estabeleceu.
//
// É o mesmo princípio do `unclaimedSections` no `rule-types`: a spec declara sua forma, e
// o gate cobra coerência com ela — não com um formato que o Anchors imponha.
func siblingsWithoutCode(content string) string {
	type sec struct {
		titulo string
		nivel  int
		linhas []string
	}
	var secoes []sec
	for _, l := range strings.Split(content, "\n") {
		if m := leveledSectionRE.FindStringSubmatch(l); m != nil {
			secoes = append(secoes, sec{titulo: m[2], nivel: len(m[1])})
			continue
		}
		if len(secoes) > 0 {
			secoes[len(secoes)-1].linhas = append(secoes[len(secoes)-1].linhas, l)
		}
	}
	// Agrupa por PAI: o `##` que precede cada bloco de `###`.
	//
	// O `####` NÃO entra no grupo — ele é conteúdo do `###` que o precede, não irmão
	// dele. Tratá-los como irmãos produzia um falso positivo silencioso: a linha de
	// conteúdo vai sempre para a ÚLTIMA seção vista, então o `####` roubava as linhas
	// do pai e o `###` aparecia vazio.
	//
	// Medido em `SplashScreen.spec.md`: `### Caminhos Condicionais` tem três linhas de
	// tabela, todas dentro de `#### destination`. O gate acusava o pai de estar vazio
	// enquanto o conteúdo estava logo abaixo.
	pai := ""
	grupos := map[string][]sec{}
	for i, s := range secoes {
		if s.nivel == 2 {
			pai = s.titulo
			continue
		}
		if s.nivel > 3 {
			continue // conteúdo do `###`, não irmão dele
		}
		// O `###` herda as linhas dos `####` que o seguem: são o corpo dele.
		filhas := s
		for j := i + 1; j < len(secoes) && secoes[j].nivel > 3; j++ {
			filhas.linhas = append(filhas.linhas, secoes[j].titulo)
			filhas.linhas = append(filhas.linhas, secoes[j].linhas...)
		}
		grupos[pai] = append(grupos[pai], filhas)
	}
	for _, irmas := range grupos {
		if len(irmas) < 2 {
			continue // sem irmã não há padrão a comparar
		}
		var comCodigo, semCodigo, semConteudo []string
		for _, s := range irmas {
			// O código pode estar no TÍTULO (`### CODE-B01 — ...`) ou no corpo (tabela,
			// bullet). As duas formas contam: o gate cobra identidade, não posição.
			corpo := s.titulo + "\n" + strings.Join(s.linhas, "\n")
			if anyCodeRE.MatchString(corpo) {
				comCodigo = append(comCodigo, s.titulo)
				continue
			}
			// SEÇÃO VAZIA não é seção sem código: não há regra alguma a codificar, e
			// mandar "dê um código a cada uma" pede o impossível.
			//
			// Mas vazia sozinha NÃO absolve — são dois estados que se parecem e não são
			// o mesmo:
			//   • vazia porque NÃO SE APLICA  → decisão, e o autor a declara
			//   • vazia porque ninguém escreveu → esquecimento, e o gate tem de pegar
			//
			// Aceitar as duas em silêncio trocaria um falso positivo por um falso
			// negativo, e o segundo é pior: o gate passaria a reportar verde sobre
			// seção que ninguém preencheu.
			//
			// A saída é a dispensa HONESTA que o resto do vocabulário já usa
			// (`@no-rule`, `@no-code`, `@no-scenario`, `@no-mark`): a seção fica, e
			// quem decidiu que ela não tem conteúdo escreve o motivo.
			//
			//     ### Comportamentos Automáticos
			//
			//     @no-content: tela estática — não há efeito, timer nem carga.
			//
			// A seção PERMANECE, que é o ponto: há seções obrigatórias por exigência
			// regulatória, e apagá-las para calar o gate destruiria a obrigação junto
			// com o aviso.
			// A declaração vem PRIMEIRO: ela é texto, e por isso a seção que a carrega
			// não conta como vazia. Perguntar "está vazia?" antes rejeitaria justamente
			// quem fez a coisa certa.
			if noContentRE.MatchString(strings.Join(s.linhas, "\n")) {
				continue
			}
			if emptySection(s.linhas) {
				semConteudo = append(semConteudo, s.titulo)
				continue
			}
			semCodigo = append(semCodigo, s.titulo)
		}
		// Só acusa quando a MAIORIA das irmãs cataloga: um grupo em que só uma tem código
		// não estabeleceu padrão nenhum, e cobrar as outras seria inventar um.
		// Seção VAZIA e sem declaração: o autor não disse se decidiu ou esqueceu, e o
		// gate não tem como saber. Pede a declaração — que custa uma linha e resolve
		// para sempre.
		if len(comCodigo) > 0 && len(semConteudo) > 0 && len(semCodigo) == 0 {
			return i18n.T("gate.siblings.empty_sections",
				strings.Join(semConteudo, ", "), strings.Join(comCodigo, ", "))
		}
		if len(comCodigo) > len(semCodigo) && len(semCodigo) > 0 {
			return i18n.T("gate.siblings.missing_code",
				strings.Join(semCodigo, ", "), strings.Join(comCodigo, ", "))
		}
	}
	return ""
}

// has-code: o arquivo carrega um código de cenário (a identidade). Sem código, a
// peça é órfã invisível (TRACEABILITY §6). Aqui só verificamos presença.
// A classe de letras vem do vocabulário do projeto (`rule_types`) — ver SetRuleLetters.
var anyCodeRE = anyCodeREFor(config.DefaultRuleLetters)

// The `DS-` carries the NAME with it: a data state is `SECU-DS-bio-on`, not `SECU-DS-`.
//
// The sibling regex that reads the FEATURE (`featCodeREFor`) already captures
// `DS-[A-Za-z0-9-]+`; this one, which reads the TEST and the code, stopped at `DS-` and
// returned a prefix that exists nowhere. The two ends of the same contract read different
// grammars, and `test-feature-match` accused the test of proving `SECU-DS-` — a code
// nobody wrote — while the scenario `@SECU-DS-bio-on` was right there, declared.
//
// Measured in the reference app: 78 of the 124 "orphan" codes were this truncation.
func anyCodeREFor(letters string) *regexp.Regexp {
	return regexp.MustCompile(`\b[A-Z0-9]` + config.CodeLengthPattern() + `-(?:[` + regexp.QuoteMeta(letters) + `]` + config.RuleNumber + `|DS-[A-Za-z0-9-]+|VR(?:-[` + regexp.QuoteMeta(letters) + `]` + config.RuleNumber + `)?|CT)`)
}

// SetRuleLetters reconfigura a gramática de código dos gates para o vocabulário do
// projeto. Chamado no início do pipeline de gates (RunWithConfig).
// SetRuleLetters reconfigura TODOS os regexes deste pacote que dependem do vocabulário
// de letras do projeto. Adicionar um regex de código sem registrá-lo aqui o deixa preso
// às letras canônicas — e um cenário de letra declarada pelo projeto vira invisível para
// aquele gate, que então reporta verde sobre o que não conferiu.
func SetRuleLetters(letters string) {
	// Built again only when what they read changed: set at each run, and read by the gates
	// of the run running side by side.
	key := letters + "\x00" + config.CodeLengthPattern()
	if key == ruleLettersKey {
		return
	}
	anyCodeRE = anyCodeREFor(letters)
	featScenarioCodeRE = featCodeREFor(letters)
	ruleLettersKey = key
}

// ruleLettersKey is what anyCodeRE and featScenarioCodeRE were built from.
var ruleLettersKey string

func checkHasScenarioCode(content string, _ mapx.Node) (Verdict, string) {
	if anyCodeRE.MatchString(content) {
		return Pass, ""
	}
	return Fail, i18n.T("gate.missing_scenario_code")
}

// guide-has-checklist: um GUIDE de governança deve destilar suas regras em PONTOS DE
// CONFORMIDADE verificáveis (a seção "## Pontos de conformidade" com itens CK1, CK2…).
// Sem eles, o gate de julgamento por IA recai em heurística vaga. Este checker é
// DETERMINÍSTICO — só verifica a PRESENÇA da seção e de ao menos um item CK; a
// QUALIDADE de cada ponto é julgamento (ver `anchors guide guide`). Ver a sugestão do
// meta-guide: "a presença da checklist é um check determinístico".
// A seção é reconhecida em QUALQUER idioma do catálogo, e não só em português.
//
// O acoplamento que isto desfaz: o `anchors init` semeia o HEADER_GUIDE.md com o título
// traduzido pelo `lang:` do projeto, e a regex antiga só casava a forma portuguesa — um
// projeto `lang: en` nasceria reprovando o `guide-checklist` no primeiro `check`, por um
// guide que o próprio init acabara de escrever. Aceitar todos os idiomas é o que mantém a
// tradução do guia e o gate falando da mesma coisa.
var checklistHeadingRE = regexp.MustCompile(`(?mi)^##+\s+(?:` +
	strings.Join(escapeAll(i18n.AllTranslations("section.title.compliance_points")), "|") + `)\b`)

// escapeAll prepara títulos traduzidos para entrar numa alternância de regex.
func escapeAll(xs []string) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		if x != "" {
			out = append(out, regexp.QuoteMeta(x))
		}
	}
	if len(out) == 0 {
		out = append(out, `pontos de conformidade`)
	}
	return out
}

var checklistItemRE = regexp.MustCompile(`(?m)\bCK\d+\b`)

// --- sinais de teste ingeridos (execução, cobertura) — QUALITY §5 Execução ---

// scenario-coverage: cada código de cenário que a spec DECLARA tem um teste que
// PASSOU (está em Signal.ProvenCodes)? Fecha o gate de Rastreabilidade — não basta
// existir teste, cada requisito precisa estar provado. Pending se nada foi ingerido.
func checkScenarioCoverage(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	// THE LAYER'S OPT-OUT HOLDS HERE TOO. A layer that declares `tested-by` in
	// `optional_unit_edges` has no tests by declaration — "the model declares; the unit
	// that consumes it is what proves it" — and `unit-complete` honours that. This gate
	// ignored it and charged a green test for every rule: in the reference app, every schema-model spec
	// failed (about 130 findings) over tests the Structure says do not exist. Where the
	// rules of such a layer must be proven, the proof belongs to the unit that consumes it,
	// and that unit's scenarios are charged there.
	if cfg != nil && optionalPieces(n, cfg, g)["tested-by"] {
		return Skip, i18n.T("gate.scenario_coverage.skip_tested_by_optional")
	}
	// Só os requisitos DEFINIDOS por esta spec, não toda menção de código no texto.
	//
	// O `anyCodeRE` sobre o conteúdo inteiro casa também o que a spec CITA ao justificar
	// as regras dela — e uma spec bem escrita cita muito. Medido no app de referência: a
	// `GoLiveChecklist` tinha 6 requisitos e o gate cobrava 18 cenários, 15 deles de
	// outras unidades (`CRPNC-B03`, `MTTLM-B02`, `DTSTD-B06`…). Nenhum daqueles cenários
	// poderia ser provado por um teste desta unidade — o gate pedia o impossível, e a
	// mensagem sugeria que a spec estava mal coberta.
	//
	// O `definedRequirements` é a mesma função que o `spec-feature-match` usa: ela casa
	// TÍTULO DE SEÇÃO (`### CODE-B01 — …`) e respeita `@no-scenario`. Duas leituras do que
	// é "um requisito desta spec" divergiriam — e divergiam.
	declared := definedRequirements(content)
	if len(declared) == 0 {
		return Skip, "" // spec sem requisito definido — nada a cobrir
	}
	if n.SignalStale() {
		return Pending, i18n.T("gate.stale_test_signal")
	}

	// TWO QUESTIONS, and merging them loses the answer to both.
	//
	//   WRITTEN  some test NAMES this scenario code   (static, always answerable)
	//   GREEN    that test RAN and PASSED             (needs ingested execution)
	//
	// The earlier version asked only the second, and on a project that never ingested a
	// report it answered Pending for everything — "nobody measured" —, hiding the scenarios
	// nobody tested. And the static question alone would be the opposite error: a written
	// test may never have run.
	//
	// It is the same ruler as `flag-covered`, and for the same reason: the fix for "no test"
	// is writing one; the fix for "written and not run" is running the suite. A verdict
	// that does not tell them apart sends the reader down the wrong path half the time.
	// A rule is proven when EVERY scenario its features declare is — each variant `#NN` a
	// scenario of its own. Read by the rule alone, a skipped `#02` was "proven" by the green
	// `#01` beside it, and a suite that never ran passed as run.
	// A rule changed since its scenarios were proven, and nothing else of the spec did: its
	// proofs are stale, and the others stand.
	ingested := n.Signal != nil
	var provenCodes []string
	staleRule := map[string]bool{}
	// A rule whose scenarios only a suite of an earlier revision proves, while another suite
	// ran on this one, is stale too — for another reason, said with the suite to run again.
	behindRule := map[string][]string{}
	if ingested {
		provenCodes = n.Signal.FreshProven()
		behind := n.Signal.BehindCodes(n.Rev)
		for _, c := range n.Signal.StaleCodes {
			base, _, _ := strings.Cut(c, "#")
			if suites, ok := behind[c]; ok {
				for _, s := range suites {
					if !slices.Contains(behindRule[base], s) {
						behindRule[base] = append(behindRule[base], s)
					}
				}
				continue
			}
			staleRule[base] = true
		}
	}
	scenarios := specScenarios(root, g, n.ID)
	proven := testsig.RulesProven(provenCodes, scenarios)
	written, err := codesNamedByTests(declared, root, g, n.ID, cfg)
	if err != nil {
		return Fail, i18n.T("gate.tests_source.failed", err)
	}

	var noTest, notGreen, changed, behindCodes, behindSuites []string
	seen := map[string]bool{}
	for _, code := range declared {
		if seen[code] {
			continue
		}
		seen[code] = true
		switch {
		case proven[code]:
			// proven: nothing to charge
		case staleRule[code]:
			changed = append(changed, code)
		case len(behindRule[code]) > 0:
			behindCodes = append(behindCodes, code)
			for _, s := range behindRule[code] {
				if !slices.Contains(behindSuites, s) {
					behindSuites = append(behindSuites, s)
				}
			}
		case written[code]:
			if missing := testsig.UnprovenScenarios(code, provenCodes, scenarios); len(missing) > 0 {
				notGreen = append(notGreen, missing...)
			} else {
				notGreen = append(notGreen, code)
			}
		default:
			noTest = append(noTest, code)
		}
	}
	sort.Strings(behindSuites)
	stale := func() string {
		var parts []string
		if len(changed) > 0 {
			parts = append(parts, i18n.T("gate.scenario_rule_changed", len(changed), strings.Join(changed, ", ")))
		}
		if len(behindCodes) > 0 {
			parts = append(parts, i18n.T("gate.scenario_suite_behind", len(behindCodes), strings.Join(behindCodes, ", "), strings.Join(behindSuites, ", ")))
		}
		return strings.Join(parts, "\n")
	}
	if len(noTest) == 0 && len(notGreen) == 0 {
		if msg := stale(); msg != "" {
			return Pending, msg
		}
		return Pass, ""
	}

	var b strings.Builder
	if msg := stale(); msg != "" {
		b.WriteString(msg + "\n")
	}
	if len(noTest) > 0 {
		b.WriteString(i18n.T("gate.scenario_missing_test", len(noTest), strings.Join(noTest, ", ")))
	}
	if len(notGreen) > 0 {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		if !ingested {
			b.WriteString(i18n.T("gate.scenario_written_not_ingested", len(notGreen), strings.Join(notGreen, ", ")))
		} else {
			b.WriteString(i18n.T("gate.scenario_written_not_green", len(notGreen), strings.Join(notGreen, ", ")))
		}
	}
	return Fail, strings.TrimRight(b.String(), "\n")
}

// codesNamedByTests answers the STATIC half: which of these codes some test names.
//
// It walks the tests LINKED to this node (`tested-by` edges) and, when there are none,
// every test in the graph — a flag has no edge to its tests, and a spec does not always
// have one.
//
// When the project says how its tests are written (`dialect.tests`, or its family's), a
// code is named in a file the source lists tests in when a test's TITLE cites it: that is
// where a test says which scenario it proves, and a code elsewhere in the file (a fixture,
// a helper) is not a test of it. Without that declaration, or in a file the source lists
// no test in (it does not describe that file), the code counts anywhere in the file
// outside comments — a comment cites another unit, it does not implement it. An error reading the declared source is returned, not taken for
// "no test names it".
// strippedTests holds, per map, each test file's text without its line comments: a spec with
// no test linked reads every test of the project, and on a project each of 727 specs read them all
// again — two minutes of a check.
type strippedTests struct {
	g      *mapx.Graph
	bodies map[string]string
	missed map[string]bool
}

var (
	strippedMu    sync.Mutex
	strippedCache = map[string]*strippedTests{}
)

func strippedTest(root string, g *mapx.Graph, rel string, d config.Dialect) (string, bool) {
	strippedMu.Lock()
	c, ok := strippedCache[root]
	if !ok || c.g != g {
		c = &strippedTests{g: g, bodies: map[string]string{}, missed: map[string]bool{}}
		strippedCache[root] = c
	}
	if b, ok := c.bodies[rel]; ok {
		strippedMu.Unlock()
		return b, true
	}
	if c.missed[rel] {
		strippedMu.Unlock()
		return "", false
	}
	strippedMu.Unlock()
	raw, err := readFile(root, rel)
	strippedMu.Lock()
	defer strippedMu.Unlock()
	if err != nil {
		c.missed[rel] = true
		return "", false
	}
	body := stripComments(string(raw), rel, d)
	c.bodies[rel] = body
	return body, true
}

func codesNamedByTests(codes []string, root string, g *mapx.Graph, id string, cfg *config.Config) (map[string]bool, error) {
	written := map[string]bool{}
	if g == nil || root == "" {
		return written, nil
	}
	var paths []string
	for _, e := range g.Neighbors(id).Out {
		if e.Type == mapx.EdgeTestedBy {
			paths = append(paths, e.To)
		}
	}
	if len(paths) == 0 {
		for _, node := range g.Nodes {
			if node.Kind == mapx.KindTest {
				paths = append(paths, node.ID)
			}
		}
	}
	paths = realTests(g, paths)
	tests, declared, err := projectTests(root, g, cfg)
	if err != nil {
		return nil, err
	}
	listed := listedFiles(tests)
	byFile := testsByFile(tests)
	var unread []string
	for _, tp := range paths {
		if declared && listed[tp] {
			for _, t := range byFile[tp] {
				for _, c := range codes {
					if t.Names(c) {
						written[c] = true
					}
				}
			}
		} else {
			unread = append(unread, tp)
		}
	}
	for _, tp := range unread {
		body, ok := strippedTest(root, g, tp, cfg.DialectAt(tp))
		if !ok {
			continue
		}
		for _, c := range codes {
			if strings.Contains(body, c) {
				written[c] = true
			}
		}
	}
	return written, nil
}

// coverageAbsence answers the coverage gates for a file the coverage report has no line
// of, when that is known: listed with no instrumentable line at its revision, it has
// nothing to cover (Skip); left out of a whole run of a suite that covers it, it is a
// divergence — a tool omits a file with no instrumentable line (istanbul, types alone), and
// it omits as well a file outside what it collects. Never listed and never omitted, it is
// not known, and the gate says it was never measured.
func coverageAbsence(n mapx.Node) (Verdict, string, bool) {
	s := n.Signal
	if s == nil || s.TotalLines > 0 {
		return "", "", false
	}
	switch {
	case s.CoverageRev != "" && s.CoverageRev == n.Rev:
		return Skip, i18n.T("gate.coverage.no_instrumentable"), true
	case s.CoverageOmitted != "" && s.CoverageOmitted == n.Rev:
		return Diverge, i18n.T("gate.coverage.omitted"), true
	}
	return "", "", false
}

// line-coverage: a cobertura de linha do nó de código alcança o piso? O piso é o do gate
// (`min_coverage`, 70% sem declaração), ou o de um glob de `coverage_floors` que case o
// arquivo, com a razão escrita — e a reprovação a cita. Pending se não ingerida.
func checkLineCoverage(_ string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if v, msg, ok := coverageAbsence(n); ok {
		return v, msg
	}
	if n.Signal == nil || n.Signal.TotalLines == 0 {
		return Pending, i18n.T("gate.no_line_coverage")
	}
	if n.SignalStale() {
		return Pending, i18n.T("gate.stale_coverage")
	}
	threshold, glob, why := gateEntry(cfg, "line-coverage").CoverageFloorFor(n.ID)
	if n.Signal.LineCoverage < threshold {
		msg := i18n.T("gate.line_coverage_low", n.Signal.LineCoverage, threshold)
		if glob != "" {
			msg += i18n.T("gate.line_coverage_floor", glob, why)
		}
		return Fail, msg
	}
	return Pass, ""
}

// coverage-delta: a cobertura de linha deste nó de código CAIU desde a ingestão
// anterior? Pega a regressão de cobertura (código pode estar coberto no diff mas ter
// derrubado a cobertura de outra parte). Pending se não há baseline.
func checkCoverageDelta(_ string, n mapx.Node) (Verdict, string) {
	if v, msg, ok := coverageAbsence(n); ok {
		return v, msg
	}
	// Never measured is not known: pending, as line-coverage says.
	if n.Signal == nil || n.Signal.TotalLines == 0 {
		return Pending, i18n.T("gate.no_line_coverage")
	}
	// Measured once has no earlier measure to compare with — the first ingestion —, apart
	// from an earlier measure of 0%, which is one: a rise or a hold from 0% is real.
	if !n.Signal.PrevMeasured && n.Signal.PrevLineCoverage == 0 {
		return Skip, i18n.T("gate.no_coverage_baseline")
	}
	if n.SignalStale() {
		return Pending, i18n.T("gate.stale_coverage")
	}
	delta := n.Signal.LineCoverage - n.Signal.PrevLineCoverage
	if delta < -0.01 {
		return Fail, i18n.T("gate.coverage_dropped", n.Signal.PrevLineCoverage, n.Signal.LineCoverage, delta)
	}
	return Pass, ""
}

// mutation-score: dos mutantes que rodaram neste arquivo, o teste matou o suficiente?
//
// Este é o único gate que responde "o teste PROVA a linha?" — todos os outros respondem
// "a linha executou?" ou "a peça existe?". Um mutante SOBREVIVENTE é uma alteração no
// código que a suíte não percebeu; logo, uma linha que ninguém prova. Já vimos, medido:
// arquivo com 16 testes verdes e 100% de cobertura onde apagar a guarda `!removed &&`
// não derrubava NENHUM teste.
//
// PENDING (não Fail) quando o projeto não ingeriu mutação: exigir a ferramenta seria o
// framework decidindo pelo projeto — nem toda linguagem/stack tem uma que rode em tempo
// viável. Mas Pending não é silêncio: aparece no status e no doctor com o que falta e o
// que se perde por não ter. A alavanca do projeto é declarar o gate como blocking no
// anchors.yaml quando ele já tiver a ferramenta rodando.
// checkMutationScoreUnderLoad is `mutation-score` with the gate's own `timeout_ceiling`.
//
// A timed-out mutant counts as killed, and under load the tool times out mutants the
// test would not have caught. When the timed-out share of a file's mutants is above the
// ceiling, the score is not trusted either way: Pending, measure again — and the way to
// measure again is to learn first how long a mutant really takes (a run with no time
// limit, or an absurd one), then lower the limit from there. Below the ceiling the score
// decides as usual, and a failure also says how many were killed by the time limit.
func checkMutationScoreUnderLoad(content string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	v, msg := checkMutationScore(content, n)
	if n.Signal == nil || n.Signal.MutantsTimedOut == 0 || v == Skip {
		return v, msg
	}
	ceiling := config.DefaultTimeoutCeiling
	if cfg != nil {
		for _, g := range cfg.Gates {
			if g.Check == "mutation-score" {
				ceiling = g.TimeoutCeilingOrDefault()
				break
			}
		}
	}
	ran := n.Signal.MutantsKilled + n.Signal.MutantsSurvived
	if ran > 0 && float64(n.Signal.MutantsTimedOut)/float64(ran) > ceiling && v != Pending {
		return Pending, i18n.T("gate.mutation.under_load", n.Signal.MutantsTimedOut, ran,
			100*float64(n.Signal.MutantsTimedOut)/float64(ran), 100*ceiling)
	}
	if v == Fail {
		msg += i18n.T("gate.mutation.timed_out_note", n.Signal.MutantsTimedOut)
	}
	return v, msg
}

func checkMutationScore(content string, n mapx.Node) (Verdict, string) {
	v, msg := mutationVerdict(content, n)
	// The static survivors are out of the score, and named in the detail, whatever the verdict:
	// out of the score with no word, they would vanish without a trace.
	if n.Signal != nil && n.Signal.MutantsStatic > 0 && (v == Pass || v == Fail || v == Diverge) {
		msg = strings.TrimSpace(msg + " " + staticNote(n.Signal.MutantsStatic))
	}
	return v, msg
}

// staticNote names the survivors out of the tool's reach.
func staticNote(n int) string { return i18n.T("gate.mutation.static_apart", n) }

func mutationVerdict(_ string, n mapx.Node) (Verdict, string) {
	// `MutantsIgnored` entra na condição, e é o que separa "a ferramenta nunca rodou aqui"
	// de "ela rodou e não havia o que medir". Sem ele, um arquivo cujos mutantes foram
	// TODOS ignorados recebia "rode a ferramenta de mutação" — sobre um arquivo em que ela
	// já tinha rodado e feito a coisa certa. O pedido era impossível de atender: rodar de
	// novo daria o mesmo resultado.
	if n.Signal == nil || (n.Signal.MutantsKilled == 0 && n.Signal.MutantsSurvived == 0 &&
		n.Signal.MutantsIgnored == 0 && n.Signal.MutantsNoCoverage == 0 && n.Signal.MutantsStatic == 0) {
		// The tool LISTED the file at this revision and generated no mutant — an alias, a
		// re-export (`export const A = B`): it was measured, and there is nothing to mutate.
		// Never listed, it was never measured.
		if n.Signal != nil && n.Signal.MutationAtRev != "" && n.Signal.MutationAtRev == n.Rev {
			return Skip, i18n.T("gate.mutation.nothing_to_mutate")
		}
		return Pending, i18n.T("gate.mutation.no_signal")
	}
	if n.MutationStale() {
		// Mutation is measured out of the commit, and it is slow: a file whose last score
		// met the floor is not remeasured on every change (the default run leaves it out).
		// Its stale score says "to measure again", not "could not measure": it does not
		// block. Below the floor, or never trusted, it stays pending.
		floor := n.Signal.MutationLow
		if floor <= 0 {
			floor = 70
		}
		if ran := n.Signal.MutantsKilled + n.Signal.MutantsSurvived; ran > 0 && n.Signal.MutationScore >= floor &&
			float64(n.Signal.MutantsTimedOut)/float64(ran) <= config.DefaultTimeoutCeiling {
			return Skip, i18n.T("gate.mutation.stale_above_floor", n.Signal.MutationScore, floor)
		}
		return Pending, i18n.T("gate.mutation.stale")
	}
	// NO MUTANT RAN: there is no score (see ParseMutation) and no verdict of this gate —
	// it does not apply, as for a file listed with no mutant at all. It was Pass, over a
	// score of 100 nobody measured. The two reasons belong to other owners:
	//
	//	tudo ignorado      → não há regra a provar (tabela, tipo, reexport)
	//	tudo sem cobertura → não há TESTE que execute o arquivo, e quem cobra isso é o
	//	                     gate de cobertura de linha, não este
	//
	// Cobrar aqui duplicaria o achado no melhor caso e, no pior — o medido no app de referência —,
	// afogaria os zeros REAIS: 187 arquivos marcavam 0% quase todos por falta de teste, e
	// no meio deles se perdiam os poucos em que o teste roda e não verifica nada.
	if n.Signal.MutantsKilled == 0 && n.Signal.MutantsSurvived == 0 {
		if n.Signal.MutantsNoCoverage > 0 {
			return Skip, i18n.T("gate.mutation.none_covered", n.Signal.MutantsNoCoverage)
		}
		if n.Signal.MutantsStatic > 0 {
			return Skip, strings.TrimSpace(staticNote(n.Signal.MutantsStatic))
		}
		return Skip, i18n.T("gate.mutation.all_ignored", n.Signal.MutantsIgnored)
	}
	// A régua é do PROJETO e chega junto com a medida: `thresholds` é campo OBRIGATÓRIO
	// do schema Mutation Testing Elements, com `low` e `high` obrigatórios dentro dele.
	// Declará-los também no anchors.yaml criaria duas fontes para o mesmo número, que
	// divergem em silêncio no dia em que uma mudar. O default do engine só entra quando
	// a ferramenta não declarou.
	//
	// Os dois separam perguntas que um limiar só não distingue:
	//
	//	< low        reprova — abaixo do ACEITÁVEL
	//	low … high   passa, e APARECE no relatório: aceitável, ainda não DESEJÁVEL
	//	>= high      passa limpo
	//
	// A faixa do meio não bloqueia nada, de propósito — um aviso que barra é um erro com
	// outro nome. Ela existe para impedir que "aceitável" seja lido como "pronto". Com um
	// limiar só é preciso escolher entre dois erros: posto no desejável, reprova trabalho
	// bom o bastante e vira ruído que se aprende a ignorar; posto no aceitável, a unidade
	// de 71% e a de 95% aparecem iguais, e some a informação de onde ainda há o que ganhar.
	threshold := n.Signal.MutationLow
	if threshold <= 0 {
		threshold = 70.0
	}
	desejavel := n.Signal.MutationHigh

	// Quando os DOIS escopos foram ingeridos, o veredito é sobre o ISOLADO — é ele
	// que responde "o teste desta unidade prova o que ela faz?". O completo entra na
	// mensagem como contexto, e a diferença entre os dois é o achado:
	//
	// Medido em dois projetos reais: um átomo de UI marcou 8% isolado / 77% completo,
	// e uma função pura de negócio marcou 27% / 77%. Nos dois, a maior parte dos
	// mutantes só morre nos DEPENDENTES. Olhando só o completo, os dois pareciam
	// saudáveis; olhando o par, o que se vê é acoplamento — quem prova a unidade são
	// os outros, e um refactor nela não é protegido pelos próprios testes.
	// Um escopo medido contra OUTRA versão do arquivo não entra no veredito. O gate
	// julga pelo ISOLADO, então herdar um isolado velho — renovado de carona quando só
	// o `full` foi reingerido — faria o veredito sair de um número medido sobre código
	// que já mudou. Fora do par, o total continua valendo e a leitura cai no caminho
	// de um escopo só, que é o comportamento honesto para "só um deles é atual".
	iso, temIso := n.Signal.MutationByScope["isolated"]
	full, temFull := n.Signal.MutationByScope["full"]
	if temIso && iso.Stale(n.Rev) {
		temIso = false
	}
	if temFull && full.Stale(n.Rev) {
		temFull = false
	}
	if temIso && temFull {
		delta := full.Score - iso.Score
		ctx := fmt.Sprintf("isolado %.0f%%, completo %.0f%% (delta %.0fp)",
			iso.Score, full.Score, delta)
		if iso.Score < threshold {
			// A leitura do delta sai INTEIRA do comparaDelta. Antes havia uma frase fixa
			// ("Delta alto significa que quem prova esta unidade são os dependentes")
			// concatenada aqui, que aparecia mesmo com delta baixo — e o laudo se
			// contradizia: "os dois escopos concordam … Delta alto significa …".
			return Fail, i18n.T("gate.mutation.isolated_failed",
				iso.Score, threshold, ctx, iso.Survived,
				compareDelta(delta))
		}
		if faixa := middleRange(iso.Score, threshold, desejavel, iso.Survived); faixa != "" {
			return Diverge, faixa + " — " + ctx + " " + AdvisoryMarker
		}
		return Pass, ""
	}

	// One scope current: its numbers, the isolated before the full as above. The totals are
	// the LAST ingestion's whatever its scope, so reading them made the verdict depend on the
	// order of the runs — an isolated run then one with no scope gave the second's score,
	// the other order the first's. The totals stay for a project that names no scope.
	score, survived := n.Signal.MutationScore, n.Signal.MutantsSurvived
	switch {
	case temIso:
		score, survived = iso.Score, iso.Survived
	case temFull:
		score, survived = full.Score, full.Survived
	}
	if score < threshold {
		return Fail, i18n.T("gate.mutation.failed", score, threshold, survived)
	}
	if faixa := middleRange(score, threshold, desejavel, survived); faixa != "" {
		return Diverge, faixa + " " + AdvisoryMarker
	}
	return Pass, ""
}

// middleRange devolve o laudo de ACEITÁVEL-MAS-NÃO-DESEJÁVEL, ou "" quando não se
// aplica. Devolver Pending (não Fail) é o ponto: a unidade passou, e o que se está
// dizendo é "dá para ir além", não "está errado".
//
// Sem `high` declarado, a faixa não existe e o gate volta ao comportamento de um limiar
// só — nenhum projeto é obrigado a adotar o conceito para continuar usando o gate.
func middleRange(score, minimo, desejavel float64, sobreviventes int) string {
	if desejavel <= 0 || desejavel <= minimo || score >= desejavel {
		return ""
	}
	return i18n.T("gate.mutation.middle_range",
		score, minimo, desejavel, desejavel-score, sobreviventes)
}

// compareDelta traduz a diferença entre os escopos numa frase acionável.
func compareDelta(delta float64) string {
	switch {
	case delta >= 40:
		return i18n.T("gate.mutation.delta_high")
	case delta >= 15:
		return i18n.T("gate.mutation.delta_medium")
	default:
		return i18n.T("gate.mutation.delta_low")
	}
}

// tests-pass: o nó de teste tem 0 falhas (do resultado de execução ingerido)?
func checkTestsPass(_ string, n mapx.Node) (Verdict, string) {
	if n.Support {
		return Skip, i18n.T("gate.support.skip")
	}
	if n.Signal == nil || (n.Signal.Passed == 0 && n.Signal.Failed == 0 && n.Signal.Skipped == 0) {
		return Pending, i18n.T("gate.tests_pass.no_signal")
	}
	if n.SignalStale() {
		return Pending, i18n.T("gate.tests_pass.stale")
	}
	if n.Signal.Failed > 0 {
		if msg := failedByLayer(n.Signal.ByLayer); msg != "" {
			return Fail, msg
		}
		return Fail, i18n.T("gate.tests_pass.failed", n.Signal.Failed, n.Signal.Passed)
	}
	return Pass, ""
}

// failedByLayer names, for a test ingested in more than one layer, the layers that fail and
// what the others hold, and how a failure in a layer is retired: an ingestion replaces only
// its own --layer, so a green run ingested in another layer leaves the failure where it was
// (reported from a project: a run ingested with `--layer backend` kept failing a file the
// `--layer unit` ingestions said was green). Empty when the test has a single layer.
func failedByLayer(layers map[string]mapx.LayerExec) string {
	if len(layers) < 2 {
		return ""
	}
	names := make([]string, 0, len(layers))
	for l := range layers {
		names = append(names, l)
	}
	sort.Strings(names)
	var failing, others []string
	failed, first := 0, ""
	for _, l := range names {
		ex := layers[l]
		if ex.Failed > 0 {
			if first == "" {
				first = l
			}
			failed += ex.Failed
			failing = append(failing, i18n.T("gate.tests_pass.layer_failing", l, ex.Failed, ex.Passed))
			continue
		}
		others = append(others, i18n.T("gate.tests_pass.layer_passing", l, ex.Passed))
	}
	if len(failing) == 0 {
		return ""
	}
	return i18n.T("gate.tests_pass.failed_layers", failed, strings.Join(failing, "; "), strings.Join(others, "; "), first)
}

func checkGuideHasChecklist(content string, _ mapx.Node) (Verdict, string) {
	if !checklistHeadingRE.MatchString(content) {
		return Fail, i18n.T("gate.guide_checklist.missing_section")
	}
	if !checklistItemRE.MatchString(content) {
		return Fail, i18n.T("gate.guide_checklist.missing_items")
	}
	return Pass, ""
}

// isBinary decide se o conteúdo é binário pela presença de byte NUL nos primeiros
// 8 KB — a mesma heurística que o git usa para decidir se mostra o diff. Os gates
// que leem TEXTO (header, spellcheck, asserções) não têm o que fazer com esses
// arquivos, e cobrá-los produz uma exigência impossível de cumprir.
func isBinary(content string) bool {
	n := len(content)
	if n > 8000 {
		n = 8000
	}
	return strings.IndexByte(content[:n], 0) >= 0
}

// placeholderProsaRE: o marcador solto no corpo da spec — `TODO`, `FIXME`, `XXX` ou um
// `<placeholder entre sinais>`, com ou sem o texto que o acompanha.
//
// O vocabulário é o mesmo do gate `placeholder-preenchido`, e é universal: nenhum projeto
// traduz `TODO`. A frase que vem depois dele ("descrever", "describe", "escribir") pode
// mudar com o idioma do template, e por isso não entra na régua.

// specScenarios are the scenario codes the features covering the spec declare, with their
// variants — what each rule of the spec must have proven.
func specScenarios(root string, g *mapx.Graph, specID string) []string {
	if g == nil {
		return nil
	}
	var out []string
	for _, e := range g.Edges {
		if e.Type != mapx.EdgeCoveredBy || e.From != specID {
			continue
		}
		b, err := readFile(root, e.To)
		if err != nil {
			continue // @resilient: an unreadable feature declares nothing; the map notices a missing file
		}
		out = append(out, testsig.FeatureScenarios(string(b))...)
	}
	return out
}
