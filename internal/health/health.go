// @anchors
//   code: HLINH
//   ref: DCTRO

// Package health é o validador de saúde do ecossistema (QUALITY §5.2) — a visão
// GLOBAL. Diferente dos gates (que confrontam nó contra critério, incremental), o
// health varre o mapa + a config + o disco e caça as pontas SISTÊMICAS: integridade
// do mapa, órfãos, camadas frouxas, cobertura de gates. Ele APRESENTA e REGISTRA,
// mas NÃO bloqueia (roda sob demanda, fora do caminho de merge; "detecta e
// apresenta, não arbitra", CONCEPT §2).
package health

import (
	"encoding/json"
	"fmt"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/snapshot"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/issue"
	"github.com/co2-lab/anchors/internal/load"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/roadmap"
	"github.com/co2-lab/anchors/internal/scan"
)

// Severity de um achado.
type Severity string

const (
	Warn Severity = "warn" // ponta aberta / débito — precisa de atenção
	Info Severity = "info" // observação — não é problema
)

// Finding é um achado sistêmico do doctor.
type Finding struct {
	Check    string // qual verificação (ex.: "aresta-morta", "orfao-identidade")
	Severity Severity
	Subject  string // o nó/aresta/camada afetado
	Detail   string
}

// Report é o resultado da varredura.
type Report struct {
	Findings []Finding
	Nodes    int
	Edges    int
	Layers   int
}

// Warnings devolve só os achados de atenção.
func (r Report) Warnings() []Finding {
	var w []Finding
	for _, f := range r.Findings {
		if f.Severity == Warn {
			w = append(w, f)
		}
	}
	return w
}

// Diagnose roda todas as verificações sistêmicas. root é a raiz (para checar o
// disco). Puro em relação a (graph, cfg); toca o disco só para read/stat.
func Diagnose(g *mapx.Graph, cfg *config.Config, root string) Report {
	r := Report{Nodes: len(g.Nodes), Edges: len(g.Edges), Layers: cfg.DeclaredLayers()}
	r.Findings = append(r.Findings, checkMapFidelity(g, root)...)
	r.Findings = append(r.Findings, checkOrphans(g)...)
	r.Findings = append(r.Findings, checkDuplicateCodes(g, cfg)...)
	r.Findings = append(r.Findings, checkLooseLayers(g, cfg)...)
	r.Findings = append(r.Findings, checkCommitMsgHook(root)...)
	r.Findings = append(r.Findings, checkHooksPathAway(root)...)
	r.Findings = append(r.Findings, checkGateCoverage(g, cfg)...)
	r.Findings = append(r.Findings, checkSkipOnValid(cfg)...)
	r.Findings = append(r.Findings, checkMissingTools(cfg)...)
	r.Findings = append(r.Findings, checkPresupposedFields(cfg)...)
	r.Findings = append(r.Findings, checkFamilyIgnored(cfg)...)
	r.Findings = append(r.Findings, checkGitMissing(cfg, root)...)
	r.Findings = append(r.Findings, checkGitHubEnv(cfg, root)...)
	r.Findings = append(r.Findings, checkBranchFlowEnforced(cfg, root)...)
	r.Findings = append(r.Findings, checkPlanNeeds(g)...)
	r.Findings = append(r.Findings, checkMissingSignals(g)...)
	r.Findings = append(r.Findings, checkPendingDecisions(g, root, cfg)...)
	r.Findings = append(r.Findings, checkGovernanceOpportunities(g, cfg)...)
	r.Findings = append(r.Findings, checkSpecSections(g, cfg, root)...)
	r.Findings = append(r.Findings, checkLooseDemands(root)...)
	r.Findings = append(r.Findings, checkProgressRequired(cfg, root)...)
	r.Findings = append(r.Findings, checkJudgmentsUnweighed(cfg, root)...)
	r.Findings = append(r.Findings, checkFindingsUnweighed(cfg, root)...)
	r.Findings = append(r.Findings, checkQueryDir(cfg, root)...)
	r.Findings = append(r.Findings, checkMachineQueue()...)
	r.Findings = append(r.Findings, checkSlowOnCommit(cfg)...)
	r.Findings = append(r.Findings, checkMinVersion(cfg)...)
	r.Findings = append(r.Findings, checkSignalsUntracked(root)...)
	r.Findings = append(r.Findings, checkWorkingAreaIgnored(root)...)
	r.Findings = append(r.Findings, checkFormattersOverAnchors(root)...)
	r.Findings = append(r.Findings, checkManagedUndeclared(root, cfg)...)
	r.Findings = append(r.Findings, checkSnapshotsHeld(root)...)
	r.Findings = append(r.Findings, checkSpellcheckExcludes(cfg, root)...)
	r.Findings = append(r.Findings, checkLedger(cfg, root)...)
	r.Findings = append(r.Findings, checkCommentsWithoutStrings(cfg)...)
	r.Findings = append(r.Findings, checkCaseTemplate(cfg)...)
	r.Findings = append(r.Findings, checkPluginOffered(root)...)
	r.Findings = append(r.Findings, checkMCPOffered(root)...)
	r.Findings = append(r.Findings, checkNativeDenied(root, cfg)...)
	r.Findings = append(r.Findings, checkNavImportNames(cfg)...)
	r.Findings = append(r.Findings, checkMapCache(os.Getenv)...)
	r.Findings = append(r.Findings, checkNavEntryLayers(cfg)...)
	r.Findings = append(r.Findings, checkMentionsUnknown(g)...)
	r.Findings = append(r.Findings, checkProcessFlows(cfg, root)...)
	r.Findings = append(r.Findings, checkProductFlows(g, cfg, root)...)
	r.Findings = append(r.Findings, checkJournalSession(cfg)...)
	r.Findings = append(r.Findings, checkMemberDoubles(cfg)...)
	r.Findings = append(r.Findings, checkSpecRefUnit(g, root)...)
	r.Findings = append(r.Findings, checkHeaderKeys(g, cfg, root)...)
	r.Findings = append(r.Findings, checkPropagationPending(cfg, root)...)
	r.Findings = append(r.Findings, checkConcerns(cfg, g)...)
	r.Findings = append(r.Findings, checkFlowDeclared(cfg)...)
	r.Findings = append(r.Findings, checkSetupDecided(cfg)...)
	r.Findings = append(r.Findings, checkOutbox(cfg, root)...)
	r.Findings = append(r.Findings, checkRoadmapDates(g, root)...)
	r.Findings = append(r.Findings, checkDisk(cfg, root)...)
	r.Findings = append(r.Findings, checkProcesses(cfg, root)...)
	sortFindings(r.Findings)
	return r
}

// --- identidade DUPLICADA (colisão de código de cenário, TRACEABILITY §3) ---
//
// O código de cenário deve ser ÚNICO por unidade. Quando duas unidades em pastas
// diferentes carregam o MESMO código, é uma colisão: a rastreabilidade cruza fios e
// a propagação gera arestas espúrias (uma spec "propaga" para o teste de outra
// unidade só porque compartilham o código). Este check pega a colisão na raiz — é a
// contrapartida de "identidade-ausente".
func checkDuplicateCodes(g *mapx.Graph, cfg *config.Config) []Finding {
	// Só kinds que são DONOS de identidade contam. doc/guide/plan apenas REFERENCIAM
	// códigos (documentam, planejam) — não são donos, então não colidem.
	owns := func(k mapx.Kind) bool {
		switch k {
		case mapx.KindSpec, mapx.KindFeature, mapx.KindTest, mapx.KindCode:
			return true
		}
		return false
	}
	// O dono de um código é a UNIDADE, não o diretório. Unidade = o stem co-locado
	// (dir/nome sem os sufixos .spec.md/.feature/.test.*). Assim a mesma unidade
	// espalhada em lib/+screens/ (irmãs, stems iguais) não conta como colisão; só
	// stems REALMENTE distintos compartilhando um código é que colidem.
	unitsByCode := map[string]map[string]bool{}
	for _, n := range g.Nodes {
		if n.Code == "" || !owns(n.Kind) {
			continue
		}
		// opt-out honesto: o arquivo declarou @anchors-shared-code — seus códigos
		// pertencem a outra unidade de propósito, não são posse. Não conta.
		if n.SharedCode {
			continue
		}
		if unitsByCode[n.Code] == nil {
			unitsByCode[n.Code] = map[string]bool{}
		}
		unitsByCode[n.Code][unitStem(n.ID, cfg)] = true
	}
	var out []Finding
	for code, units := range unitsByCode {
		if len(units) < 2 {
			continue // um só dono (uma unidade, mesmo em pastas irmãs) — ok
		}
		owners := make([]string, 0, len(units))
		for u := range units {
			owners = append(owners, u)
		}
		sort.Strings(owners)
		// Só a colisão CROSS-DOMAIN é reportada — dois donos em features/domínios
		// DIFERENTES cruzam a rastreabilidade e geram propagação espúria (Warn).
		// Unidades da MESMA feature (a tela + sua lib de domínio) compartilhando
		// código é DELIBERADO e legítimo: não é achado — um "alerta" que nunca exige
		// ação é ruído, então não o emitimos.
		if !crossDomain(owners) {
			continue
		}
		out = append(out, Finding{
			"identidade-duplicada", Warn, code,
			i18n.T("health.duplicate_identity", strings.Join(owners, ", ")),
		})
	}
	return out
}

// crossDomain: os donos pertencem a features/domínios DIFERENTES? Usa o segmento de
// feature (features/<x>) como domínio; se todos compartilham o mesmo, é intra-feature.
func crossDomain(owners []string) bool {
	domain := func(p string) string {
		parts := strings.Split(p, "/")
		for i, s := range parts {
			if s == "features" && i+1 < len(parts) {
				return "features/" + parts[i+1]
			}
		}
		return parts[0] // fora de features/: o topo (apps, packages, …) já separa
	}
	first := domain(owners[0])
	for _, o := range owners[1:] {
		if domain(o) != first {
			return true
		}
	}
	return false
}

// unitStem is the identity of a file's UNIT: its folder and its unit's name
// (`config.UnitName`), so Login.spec.md, Login.feature, Login.test.tsx and Login.tsx collapse
// into ".../Login" when the layers' templates say a test is `{{name}}.test.{{ext}}`. Joined with
// a forward slash: it is compared with the map's ids and cut by "/" (crossDomain).
func unitStem(id string, cfg *config.Config) string {
	return path.Join(path.Dir(filepath.ToSlash(id)), cfg.UnitName(id))
}

// --- integridade do mapa: arestas mortas / nós fantasma (TRACEABILITY §6) ---

func checkMapFidelity(g *mapx.Graph, root string) []Finding {
	var out []Finding
	exists := func(id string) bool {
		_, err := os.Stat(filepath.Join(root, id))
		return err == nil
	}
	// nós cujo arquivo sumiu
	nodeIDs := map[string]bool{}
	for _, n := range g.Nodes {
		nodeIDs[n.ID] = true
		if !exists(n.ID) {
			out = append(out, Finding{"no-fantasma", Warn, n.ID, i18n.T("health.ghost_node")})
		}
	}
	// arestas apontando para nó inexistente (aresta morta)
	for _, e := range g.Edges {
		if !nodeIDs[e.From] || !nodeIDs[e.To] {
			out = append(out, Finding{"aresta-morta", Warn, e.From + " → " + e.To, i18n.T("health.dead_edge")})
		}
	}
	return out
}

// --- órfãos (TRACEABILITY §6) ---

func checkOrphans(g *mapx.Graph) []Finding {
	var out []Finding

	// índice: um nó é `from` de alguma aresta? (usado para detectar spec sem realização)
	hasOutgoing := map[string]bool{}
	for _, e := range g.Edges {
		hasOutgoing[e.From] = true
	}

	for _, n := range g.Nodes {
		switch n.Kind {
		// NB: código SEM spec NÃO é órfão — é o caso normal. Utils, constantes, hooks,
		// lib pura não precisam de spec; specs são para as unidades que as merecem
		// (telas, componentes). Marcar todo código sem spec como débito seria ruído.
		// A direção que importa é a INVERSA (abaixo): uma SPEC sem código é que é um
		// requisito sem encarnação.
		case mapx.KindSpec:
			// spec sem código realizado — requisito sem encarnação
			if !hasOutgoing[n.ID] {
				out = append(out, Finding{"spec-sem-realizacao", Warn, n.ID, i18n.T("health.spec_without_implementation")})
			}
			// identidade ausente (o órfão invisível): spec sem código de cenário
			if n.Code == "" {
				out = append(out, Finding{"identidade-ausente", Warn, n.ID, i18n.T("health.missing_identity")})
			}
		}
	}
	return out
}

// managedHook is the line every hook `anchors install-hooks` writes carries.
const managedHook = "managed-by: anchors install-hooks"

// checkCommitMsgHook reports a pre-commit Anchors installed with no commit-msg of its own:
// the pre-commit then bars a failure at once, and a waiver in the commit message
// (`[skip-<gate>@<CODE>: why]`) has no hook to read it. Hooks installed before commit-msg
// existed stayed so (reported from a project: a waiver never worked there).
func checkCommitMsgHook(root string) []Finding {
	dir, ok := gitmeta.HooksDir(root)
	if !ok {
		return nil
	}
	pre, err := os.ReadFile(filepath.Join(dir, "pre-commit"))
	if err != nil || !strings.Contains(string(pre), managedHook) {
		return nil
	}
	if msg, err := os.ReadFile(filepath.Join(dir, "commit-msg")); err == nil && strings.Contains(string(msg), managedHook) {
		return nil
	}
	return []Finding{{"hooks-desatualizados", Warn, filepath.ToSlash(filepath.Join(dir, "commit-msg")), i18n.T("health.commit_msg_missing")}}
}

// checkSignalsUntracked warns when git tracks the map and not the signals file beside it:
// the evidence measured on the map lives there since format 9, and a commit of the map alone
// leaves the other clones and the CI with the structure and none of the proofs.
// checkWorkingAreaIgnored warns a git project whose .gitignore lacks Anchors' working area:
// every task, run and cache file Anchors writes then shows as a change (reported from a
// project initialized with no prompt, which wrote no .gitignore).
func checkWorkingAreaIgnored(root string) []Finding {
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		return nil
	}
	if missing := initx.MissingIgnored(root); len(missing) > 0 {
		return []Finding{{"working-area-not-ignored", Warn, ".gitignore", i18n.T("health.working_area_not_ignored", strings.Join(missing, ", "))}}
	}
	return nil
}

// checkManagedUndeclared names the lockfiles a project holds that `managed:` does not declare:
// declared, the agents reading one are pointed to its tool's command.
func checkManagedUndeclared(root string, cfg *config.Config) []Finding {
	var out []Finding
	for _, m := range initx.ManagedFound(root, cfg) {
		out = append(out, Finding{"managed-undeclared", Info, strings.Join(m.Files, ", "), i18n.T("health.managed_undeclared", strings.Join(m.Files, ", "), m.By, m.Ask)})
	}
	return out
}

// checkSnapshotsHeld says how many copies of discarded work the guard holds, and how much room
// they take: kept in the git dir, they are out of sight of the tree.
func checkSnapshotsHeld(root string) []Finding {
	ms, err := snapshot.List(root)
	if err != nil || len(ms) == 0 {
		return nil
	}
	var bytes int64
	for _, m := range ms {
		bytes += m.Bytes
	}
	return []Finding{{"snapshots-held", Info, "snapshots", i18n.T("health.snapshots_held", len(ms), bytes/1024, ms[len(ms)-1].At)}}
}

// checkFormattersOverAnchors warns a project whose formatter rewrites the files Anchors writes:
// a rewritten progress file no longer matches its sum, and every write is refused.
func checkFormattersOverAnchors(root string) []Finding {
	var out []Finding
	for _, tool := range initx.FormattersOverAnchors(root) {
		out = append(out, Finding{"formatter-over-anchors", Warn, tool, i18n.T("health.formatter_over_anchors", tool)})
	}
	return out
}

func checkSignalsUntracked(root string) []Finding {
	tracked := func(rel string) bool {
		return exec.Command("git", "-C", root, "ls-files", "--error-unmatch", "--", rel).Run() == nil
	}
	if !tracked(mapx.DefaultPath) {
		return nil
	}
	var out []Finding
	if _, err := os.Stat(filepath.Join(root, mapx.SignalsFile)); err == nil && !tracked(mapx.SignalsFile) {
		out = append(out, Finding{"signals-untracked", Warn, mapx.SignalsFile, i18n.T("health.signals_untracked")})
	}
	// The deltas are new files at every commit that measured: one the commit left behind keeps
	// its evidence on this machine alone.
	if b, err := exec.Command("git", "-C", root, "ls-files", "--others", "--exclude-standard", "--", mapx.SignalsDir).Output(); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		out = append(out, Finding{"signals-untracked", Warn, mapx.SignalsDir, i18n.T("health.signal_deltas_untracked", mapx.SignalsDir)})
	}
	// Many deltas cost a read each at every load: the default branch folds them into the base.
	if entries, err := os.ReadDir(filepath.Join(root, mapx.SignalsDir)); err == nil && len(entries) > SignalDeltasToCompact {
		out = append(out, Finding{"signals-to-compact", Info, mapx.SignalsDir, i18n.T("health.signals_to_compact", len(entries), SignalDeltasToCompact)})
	}
	return out
}

// checkSpellcheckExcludes warns of a gate that runs typos over the project with the files Anchors
// writes left in — the map, its signals and their deltas —: their keys and hashes read as
// misspellings, a thousand false errors on a project, and a seed before v0.2.107 ran it so. A
// typos configuration of the project that names the signals is the other way out.
func checkSpellcheckExcludes(cfg *config.Config, root string) []Finding {
	if cfg == nil {
		return nil
	}
	for _, name := range []string{"_typos.toml", "typos.toml", ".typos.toml"} {
		if b, err := os.ReadFile(filepath.Join(root, name)); err == nil && strings.Contains(string(b), mapx.SignalsDir) {
			return nil
		}
	}
	var out []Finding
	for _, g := range cfg.Gates {
		fields := strings.Fields(g.Run)
		if len(fields) == 0 || fields[0] != "typos" || strings.Contains(g.Run, mapx.SignalsDir) {
			continue
		}
		name := g.ID
		if name == "" {
			name = g.Name
		}
		out = append(out, Finding{"spellcheck-reads-anchors", Warn, name, i18n.T("health.spellcheck_reads_anchors", name, initx.TyposRun(), mapx.SignalsDir)})
	}
	return out
}

// checkLedger notes where the CI's notes grow: in the project's own repository when it has
// them and declares no ledger, or forever in a ledger with no keep.
func checkLedger(cfg *config.Config, root string) []Finding {
	if cfg == nil {
		return nil
	}
	if cfg.Ledger == nil {
		if exec.Command("git", "-C", root, "rev-parse", "-q", "--verify", "refs/notes/anchors").Run() != nil {
			return nil
		}
		return []Finding{{"ledger-undeclared", Info, "ledger", i18n.T("health.ledger_undeclared")}}
	}
	if cfg.Ledger.KeepDays() == 0 {
		return []Finding{{"ledger-keeps-forever", Info, "ledger", i18n.T("health.ledger_keeps_forever")}}
	}
	return nil
}

// checkCommentsWithoutStrings warns of a comments entry with markers and no strings: a marker
// inside a string — a glob "**/*.pem" holds `/*` — opens a comment that is not one, and the
// code after it is hidden from every gate that reads the code without its comments (reported
// from a project: a parameter a rule uses, read as absent).
func checkCommentsWithoutStrings(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	look := func(where string, d *config.Dialect) {
		if d == nil {
			return
		}
		for i, c := range d.Comments {
			if len(c.Strings) == 0 && (len(c.Line) > 0 || len(c.Block) > 0) {
				subject := fmt.Sprintf("%s.comments[%d]", where, i)
				out = append(out, Finding{"comments-without-strings", Warn, subject, i18n.T("health.comments_without_strings", c.Files)})
			}
		}
	}
	look("dialect", cfg.Dialect)
	names := make([]string, 0, len(cfg.Dialects))
	for n := range cfg.Dialects {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		look("dialects."+n, cfg.Dialects[n])
	}
	return out
}

// checkCaseTemplate informs a dialect that says how its tests are written and not how a new
// one is framed: `anchors rule add` then writes the rule and its scenario, and leaves the test
// case to write by hand.
func checkCaseTemplate(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	look := func(where string, d *config.Dialect) {
		if d == nil || d.Tests == nil || strings.TrimSpace(d.Tests.CaseTemplate) != "" {
			return
		}
		if d.Tests.Pattern != "" || d.Tests.Script != "" {
			out = append(out, Finding{"case-template-missing", Info, where + ".tests", i18n.T("health.case_template_missing")})
		}
	}
	look("dialect", cfg.Dialect)
	names := make([]string, 0, len(cfg.Dialects))
	for n := range cfg.Dialects {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		look("dialects."+n, cfg.Dialects[n])
	}
	return out
}

// checkPluginOffered informs a project that works with Claude Code — it keeps .claude/ or a
// CLAUDE.md — and does not recommend the Anchors plugin in its settings: the plugin shows the
// branch's brief at a session's start and refuses a bad commit message before the gates run.
// A plugin the team turned off (false) is a decision, and nothing is said.
// checkMCPOffered informs a project whose agents' setup declares MCP servers (.mcp.json) and
// not Anchors' (`anchors mcp`): those agents then find their way with grep and Read, and chain
// the commands one by one. The Anchors plugin brings the server in Claude Code, so a project
// that recommends it is not told.
func checkMCPOffered(root string) []Finding {
	if root == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		return nil
	}
	var m struct {
		Servers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	for _, s := range m.Servers {
		if strings.TrimSuffix(filepath.Base(filepath.ToSlash(s.Command)), ".exe") == "anchors" && len(s.Args) > 0 && s.Args[0] == "mcp" {
			return nil
		}
	}
	if pluginEnabled(root) {
		return nil
	}
	return []Finding{{"mcp-not-offered", Info, ".mcp.json", i18n.T("health.mcp_not_offered")}}
}

// pluginEnabled says whether the project's Claude Code settings recommend the Anchors plugin.
func pluginEnabled(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json"))
	if err != nil {
		return false
	}
	var s struct {
		Enabled map[string]any `json:"enabledPlugins"`
	}
	if json.Unmarshal(b, &s) != nil {
		return false
	}
	_, ok := s.Enabled["anchors@anchors"]
	return ok
}

func checkPluginOffered(root string) []Finding {
	if root == "" {
		return nil
	}
	_, dir := os.Stat(filepath.Join(root, ".claude"))
	_, md := os.Stat(filepath.Join(root, "CLAUDE.md"))
	if dir != nil && md != nil {
		return nil
	}
	if pluginEnabled(root) {
		return nil
	}
	return []Finding{{"plugin-not-offered", Info, ".claude/settings.json", i18n.T("health.plugin_not_offered")}}
}

// checkProcessFlows warns of a code in `process.before_plan` that no flow declares: the
// project meant a step of its own before the plan, and the process skips it in silence.
func checkProcessFlows(cfg *config.Config, root string) []Finding {
	var out []Finding
	// Process flows at the old place are not read: the project's steps would be skipped.
	if root != "" {
		if legacy := flowx.LegacyFiles(root); len(legacy) > 0 {
			out = append(out, Finding{"process-flow-legacy", Warn, legacy[0].From, i18n.T("health.process_flow_legacy", len(legacy), legacy[0].From, legacy[0].To)})
		}
	}
	return append(out, checkBeforePlanFlows(cfg, root)...)
}

// navOutRE finds a screen's Out table: the navigation a product flow is drafted from.
var navOutRE = regexp.MustCompile(`(?mi)^###\s+(?:out|saída|saida|salida)\s*$`)

// checkProductFlows speaks of the product flows. A project with doctrine and screens that
// declare where they lead, and no flow, is offered the draft: the way through is already
// declared, piece by piece, and nothing tied it (reported from a project). A project whose
// flows have legs and whose `rule_types` has no `L` is warned: its legs are read as no rule.
func checkProductFlows(g *mapx.Graph, cfg *config.Config, root string) []Finding {
	if g == nil || root == "" {
		return nil
	}
	var doctrines []string
	flows, screens := 0, 0
	for _, n := range g.Nodes {
		switch {
		case n.Kind == mapx.KindProduct && strings.HasSuffix(n.ID, ".doctrine.md"):
			doctrines = append(doctrines, n.ID)
			if b, err := os.ReadFile(filepath.Join(root, n.ID)); err == nil {
				flows += len(gate.ParseProductFlows(string(b)))
			}
		case n.Kind == mapx.KindSpec && screens == 0:
			if b, err := os.ReadFile(filepath.Join(root, n.ID)); err == nil && navOutRE.Match(b) {
				screens++
			}
		}
	}
	if len(doctrines) == 0 {
		return nil
	}
	sort.Strings(doctrines)
	if flows > 0 {
		if cfg != nil && len(cfg.RuleTypes) > 0 && !strings.Contains(cfg.RuleLetters(), "L") {
			return []Finding{{"product-flow-letter", Warn, config.DefaultFile, i18n.T("health.product_flow_letter")}}
		}
		return nil
	}
	if screens == 0 {
		return nil
	}
	entry := "<screen>"
	if cfg != nil && cfg.Navigation != nil && len(cfg.Navigation.Entry) > 0 {
		entry = cfg.Navigation.Entry[0]
	}
	return []Finding{{"product-flow-none", Info, doctrines[0], i18n.T("health.product_flow_none", len(doctrines), doctrines[0], entry)}}
}

// checkBeforePlanFlows warns of a code in `process.before_plan` that no flow declares.
func checkBeforePlanFlows(cfg *config.Config, root string) []Finding {
	codes := cfg.BeforePlanFlows()
	if len(codes) == 0 || root == "" {
		return nil
	}
	g, err := flowx.Load(root, flowx.Options{BeforePlan: codes})
	if err != nil {
		return nil
	}
	var out []Finding
	for _, c := range flowx.UnknownSlotFlows(g, codes) {
		out = append(out, Finding{"process-flow-unknown", Warn, config.DefaultFile, i18n.T("health.process_flow_unknown", c)})
	}
	return out
}

// checkJournalSession informs that `journal.session_env` names a variable this environment
// does not have: the runs here go to the journal without the hosting session, and whoever
// shows the work cannot tell which session ran them. It is a note: a person's terminal has
// no hosting session, and that is no fault.
func checkJournalSession(cfg *config.Config) []Finding {
	if cfg == nil || cfg.Journal == nil || cfg.Journal.SessionEnv == "" || cfg.JournalOff() {
		return nil
	}
	if strings.TrimSpace(os.Getenv(cfg.Journal.SessionEnv)) != "" {
		return nil
	}
	return []Finding{{"journal-session-unset", Info, config.DefaultFile, i18n.T("health.journal_session_unset", cfg.Journal.SessionEnv)}}
}

// SignalDeltasToCompact is how many signal deltas the doctor lets pile up before it suggests
// folding them into the base.
const SignalDeltasToCompact = 50

// PropagationPending lists, one line each, the propagation pairs whose source has not come
// back to its destination (`branch_flow.propagate`). The branch commands own the
// confrontation and set it; unset, the doctor says nothing of it.
var PropagationPending func(root string, f *config.BranchFlow) []string

// checkPropagationPending repeats, on every diagnosis, each source that has not come back —
// mode warn included, which refuses nothing and is only ever said: the work it asks for is
// said until it is done.
func checkPropagationPending(cfg *config.Config, root string) []Finding {
	if PropagationPending == nil || cfg == nil || cfg.BranchFlow == nil {
		return nil
	}
	var out []Finding
	for _, l := range PropagationPending(root, cfg.BranchFlow) {
		out = append(out, Finding{"propagation-pending", Warn, "branch_flow.propagate", i18n.T("health.propagation_pending", l)})
	}
	return out
}

// checkHooksPathAway reports a core.hooksPath that points away from the hooks Anchors
// installed: the hooks are in the repository's own hooks folder, and git runs another, so
// every commit skips the gates on the machine (reported from a project: a commit made with
// the hooks pointed at /dev/null went in unconfronted). It catches the setting left in the
// configuration, never a one-off `git -c core.hooksPath=…`: that leaves nothing behind, and
// the gates the CI runs on the pull request are what confront such a commit.
func checkHooksPathAway(root string) []Finding {
	dir, ok := gitmeta.HooksDir(root)
	if !ok {
		return nil
	}
	if pre, err := os.ReadFile(filepath.Join(dir, "pre-commit")); err == nil && strings.Contains(string(pre), managedHook) {
		return nil
	}
	common, ok := gitmeta.CommonDir(root)
	if !ok || filepath.Clean(filepath.Join(common, "hooks")) == filepath.Clean(dir) {
		return nil
	}
	pre, err := os.ReadFile(filepath.Join(common, "hooks", "pre-commit"))
	if err != nil || !strings.Contains(string(pre), managedHook) {
		return nil
	}
	return []Finding{{"hooks-desviados", Warn, filepath.ToSlash(dir), i18n.T("health.hooks_path_away", filepath.ToSlash(dir))}}
}

// --- pilares frouxos: camada declarada sem arquivos; guide que não rege nada ---

func checkLooseLayers(g *mapx.Graph, cfg *config.Config) []Finding {
	var out []Finding
	// contagem de nós por kind e por "é regido"
	kindCount := map[mapx.Kind]int{}
	for _, n := range g.Nodes {
		kindCount[n.Kind]++
	}
	// camada declarada na config mas sem nenhum nó do seu kind
	for name, l := range cfg.Layers {
		if kindCount[mapx.Kind(l.Kind)] == 0 && !l.MayBeEmpty {
			out = append(out, Finding{"camada-vazia", Warn, name, i18n.T("health.empty_layer")})
		}
	}
	// guide que não aparece como `from` de nenhuma aresta governs (não rege nada)
	governsFrom := map[string]bool{}
	for _, e := range g.Edges {
		if e.Type == mapx.EdgeGoverns {
			governsFrom[e.From] = true
		}
	}
	for _, n := range g.Nodes {
		if n.Kind == mapx.KindGuide && !governsFrom[n.ID] {
			// um guide que não rege ninguém NÃO é guide — é doc parado. É débito de
			// Estrutura (Warn): ou falta a regra `governs` (o guide rege algo que não
			// foi declarado), ou o arquivo deveria ser kind `doc`.
			out = append(out, Finding{"guide-sem-governo", Warn, n.ID, i18n.T("health.ungoverned_guide")})
		}
	}
	return out
}

// --- cobertura de gates: kinds sem nenhum gate declarado (meta-gate, §5.1) ---

func checkGateCoverage(g *mapx.Graph, cfg *config.Config) []Finding {
	var out []Finding
	// kinds presentes no projeto
	present := map[string]bool{}
	for _, n := range g.Nodes {
		present[string(n.Kind)] = true
	}
	// kinds cobertos por algum gate
	covered := map[string]bool{}
	for _, gt := range cfg.Gates {
		// An implicit gate confronts every kind with Anchors' own grammar, the same in every
		// project: it covers none of the project's own rules, and counted it would hide
		// every hole.
		if gt.Implicit {
			continue
		}
		for _, k := range gt.On {
			covered[k] = true
		}
	}
	var kinds []string
	for k := range present {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		// código e doc podem legitimamente não ter gate próprio; specs/features/testes sim
		if !covered[k] && (k == "spec" || k == "feature" || k == "test") {
			out = append(out, Finding{"kind-sem-gate", Warn, k, i18n.T("health.kind_without_gate")})
		}
	}
	return out
}

// checkMissingSignals acusa os sinais de verificação que o projeto NÃO ingere.
//
// A distinção que este check materializa: o Anchors pode EXIGIR que a spec decida e que
// a peça exista — isso é dele. Não pode exigir que o projeto tenha uma ferramenta de
// mutação ou um reporter JUnit: depende de stack, de linguagem, de tempo de CI. Exigir
// seria o framework decidindo pelo projeto.
//
// Mas não exigir não é o mesmo que ficar calado. Sem esses sinais, uma família inteira
// de gates fica Pending — passa por verde no relatório e certifica trabalho que ninguém
// mediu. O doctor é o lugar certo para o alerta: apresenta o risco, nomeia o que se
// perde, e deixa a decisão com o projeto.
//
// A escala de severidade segue o que se perde:
//   - execução (JUnit): Warn — sem ele nem se sabe se o teste passou.
//   - cobertura (lcov): Warn — sem ela não se sabe se a linha rodou.
//   - mutação: Info — o mais caro de adotar; a ausência é aceitável, a ignorância não.
func checkMissingSignals(g *mapx.Graph) []Finding {
	var códigos, testes int
	var comExec, comCov, comMut int
	// ingerido: a JUnit report WAS ingested — its proven scenarios are on the specs —
	// whatever it matched of the test files.
	ingerido := false
	for _, n := range g.Nodes {
		if n.Signal != nil && len(n.Signal.ProvenBySuite) > 0 {
			ingerido = true
		}
		switch n.Kind {
		case mapx.KindCode:
			códigos++
			if n.Signal != nil && n.Signal.TotalLines > 0 {
				comCov++
			}
			if n.Signal != nil && (n.Signal.MutantsKilled > 0 || n.Signal.MutantsSurvived > 0) {
				comMut++
			}
		case mapx.KindTest:
			testes++
			if n.Signal != nil && (n.Signal.Passed > 0 || n.Signal.Failed > 0 || n.Signal.Skipped > 0) {
				comExec++
			}
		}
	}

	var out []Finding
	// "Nothing ingested" and "ingested, nothing matched" have different fixes: the first is
	// to run the ingest, the second is the report's shape. Saying the first for the second
	// sent a project to ingest again, and again, the report it had just ingested (reported
	// from a project).
	if testes > 0 && comExec == 0 {
		key := "health.missing_signal.junit"
		if ingerido {
			key = "health.missing_signal.junit_unmatched"
		}
		out = append(out, Finding{"sinal-ausente", Warn, "execução (JUnit)", i18n.T(key, testes)})
	}
	if códigos > 0 && comCov == 0 {
		out = append(out, Finding{"sinal-ausente", Warn, "cobertura (lcov)",
			i18n.T("health.missing_signal.lcov", códigos)})
	}
	if códigos > 0 && comMut == 0 {
		out = append(out, Finding{"sinal-ausente", Info, "mutação",
			i18n.T("health.missing_signal.mutation")})
	} else if comMut > 0 && comMut < códigos {
		out = append(out, Finding{"sinal-ausente", Info, "mutação (parcial)",
			i18n.T("health.missing_signal.mutation_partial", comMut, códigos)})
	}
	return out
}

func sortFindings(fs []Finding) {
	sort.Slice(fs, func(i, j int) bool {
		if fs[i].Check != fs[j].Check {
			return fs[i].Check < fs[j].Check
		}
		return fs[i].Subject < fs[j].Subject
	})
}

// checkSkipOnValid acusa perspectiva desconhecida em `skip_on`.
//
// Vale porque o campo é uma lista de EXCLUSÃO por nome: um typo (`chnage`) não casa
// perspectiva nenhuma, o gate segue rodando nas duas, e o autor acredita tê-lo
// desligado numa delas. O erro é silencioso justamente do lado perigoso — quem escreveu
// `skip_on` queria menos execução e recebeu mais, sem nenhum sinal.
func checkSkipOnValid(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	validas := map[string]bool{
		config.PerspectiveChange: true,
		config.PerspectiveAll:    true,
	}
	var out []Finding
	for _, gt := range cfg.Gates {
		for _, p := range gt.SkipOn {
			if !validas[p] {
				out = append(out, Finding{"skip-on-invalido", Warn, gt.Name,
					i18n.T("health.invalid_skip_on", p)})
			}
		}
	}
	return out
}

// --- ferramenta AUSENTE (gate declarado que não tem como rodar) ---
//
// Um gate com `needs_tool` cuja ferramenta não está no PATH é PULADO pelo motor
// (Skip, nunca Fail — ver gate.ferramentaAusente). Isso protege o veredito, mas abre
// um risco novo: gate que não roda é indistinguível de gate que passou, para quem só
// olha o verde. O projeto ficaria descoberto exatamente na medida em que ninguém
// notasse.
//
// É aqui que a ausência tem de aparecer, e não a cada varredura: o doctor é lido uma
// vez e resolvido, enquanto um aviso no `check` viraria ruído a cada commit — e ruído
// recorrente treina a equipe a ignorar, que é o oposto do que este aviso quer.
//
// Warn, não Info: a cobertura que o projeto DECLARA ter não é a que ele tem.
func checkMissingTools(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	for _, gt := range cfg.Gates {
		if gt.NeedsTool == "" {
			continue
		}
		if _, err := exec.LookPath(gt.NeedsTool); err == nil {
			continue
		}
		msg := i18n.T("health.missing_tool", gt.NeedsTool, gt.Name)
		if gt.InstallHint != "" {
			msg += " — " + gt.InstallHint
		}
		out = append(out, Finding{"ferramenta-ausente", Warn, gt.Name, msg})
	}
	return out
}

// checkFamilyIgnored names each `family:` a dialect declares: it has no effect, since Anchors
// knows no language beyond how its files comment, and a reader would take it for a lexicon the
// gates use.
func checkFamilyIgnored(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	if cfg.Dialect != nil && strings.TrimSpace(cfg.Dialect.Family) != "" {
		out = append(out, Finding{"familia-ignorada", Info, "dialect.family", i18n.T("health.family_ignored", "dialect.family")})
	}
	for _, name := range cfg.DialectNames() {
		if d := cfg.Dialects[name]; d != nil && strings.TrimSpace(d.Family) != "" {
			where := "dialects." + name + ".family"
			out = append(out, Finding{"familia-ignorada", Info, where, i18n.T("health.family_ignored", where)})
		}
	}
	return out
}

// checkPresupposedFields names the gates declared over a configuration field the project
// does not declare (`presupposes`), and has not waived in `dialect.opt_out`.
//
// The gate itself answers Pending on every target, which the check counts; what nobody saw
// is WHICH field, once, for the whole project — a project with 43 tests learned only from
// a person asking why (reported from a project). Warn, like a missing tool: the gate the
// project declares measures nothing until the field is declared or waived.
func checkPresupposedFields(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	for _, gt := range cfg.Gates {
		missing, _ := cfg.Premises(gt)
		if len(missing) > 0 {
			out = append(out, Finding{"premissa-ausente", Warn, gt.Name, i18n.T("health.presupposed_missing", gt.Name, strings.Join(missing, ", "))})
		}
	}
	return out
}

// --- git AUSENTE (o substrato que não avisa quando falta) ---
//
// Git não é conforto do Anchors: é de onde vêm o carimbo de alteração das âncoras
// (gitmeta), a cobertura de diff, o pre-commit e — no modo `github` — o repositório da
// fila de trabalho. Nada disso falha ruidosamente quando o git falta; simplesmente não
// acontece — e o que o usuário perde não é sinalizado por nenhum erro.
//
// É o mesmo motivo de `checkFerramentasAusentes`: o doctor existe para avisar COM
// ANTECEDÊNCIA, antes de o usuário descobrir o buraco no meio de um trabalho e
// investigar a camada errada.
//
// Os dois casos são achados DIFERENTES porque o conserto é diferente: sem o binário,
// instalar; sem o repositório, iniciar. Uma mensagem que colapse os dois manda o
// usuário procurar o problema onde ele não está.
func checkGitMissing(cfg *config.Config, root string) []Finding {
	return gitMissing(cfg, root, gitNoPath())
}

// gitNoPath é uma variável, e não uma chamada direta, para que o teste alcance o caso
// "git não instalado" numa máquina que TEM git. Sem isso a distinção que separa
// "instalar" de "iniciar" ficaria sem cobertura justamente na metade mais rara — a que
// ninguém reproduz por acidente.
var gitNoPath = func() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func gitMissing(cfg *config.Config, root string, instalado bool) []Finding {
	if !instalado {
		return []Finding{{"git-ausente", Warn, "git", i18n.T("health.git_missing")}}
	}
	if hasRepo(root) {
		return nil
	}
	det := i18n.T("health.git_no_repo")
	// No modo `github` isso deixa de ser débito e vira impedimento: a fila de trabalho
	// mora nas issues de um repositório, e sem repo não há de onde puxar.
	if cfg.GitHubMode() {
		det = i18n.T("health.git_github_no_repo")
	}
	return []Finding{{"git-ausente", Warn, "repositório", det}}
}

// hasRepo sobe a árvore procurando `.git` (arquivo ou diretório: worktree e submódulo
// usam um ponteiro `gitdir:`). Não roda `git` — a resposta é sobre o DISCO, e serve
// igual quando o binário não existe.
func hasRepo(root string) bool {
	dir := root
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		pai := filepath.Dir(dir)
		if pai == dir {
			return false
		}
		dir = pai
	}
}

// --- `needs` quebrado e CICLO entre planos (BOOTSTRAP.md §7) ---
//
// O `needs:` de um plano declara ORDEM DE TRABALHO: "não comece antes daquele terminar".
// É o que permite escrever a sequência inteira de planos de uma vez e liberar aos poucos
// — o arquivo existe, mas o card só nasce quando o pré-requisito fecha.
//
// Duas formas de quebrar, e as duas são silenciosas sem este check:
//
//   - apontar para um plano que NÃO EXISTE: a dependência simplesmente não é respeitada,
//     e o trabalho começa fora de ordem sem nada acusar;
//   - CICLO (A precisa de B, B precisa de A): nenhum dos dois pode começar, nunca, e o
//     board fica com dois cards que ninguém pega sem que se saiba por quê.
func checkPlanNeeds(g *mapx.Graph) []Finding {
	planos := map[string]bool{}
	for _, n := range g.Nodes {
		if n.Kind == mapx.KindPlan {
			planos[n.ID] = true
		}
	}
	if len(planos) == 0 {
		return nil
	}

	// As arestas `needs` que o mapa conseguiu ligar.
	depende := map[string][]string{}
	for _, e := range g.Edges {
		if e.Type == mapx.EdgeNeeds {
			depende[e.From] = append(depende[e.From], e.To)
		}
	}

	var out []Finding

	// `needs` para plano inexistente: o mapa DESCARTA essas arestas (não liga a nada),
	// então a ausência é invisível no grafo — e o efeito é a dependência simplesmente
	// não valer, com o trabalho começando fora de ordem sem nada acusar.
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindPlan {
			continue
		}
		for _, alvo := range n.Needs {
			// A phase of another plan is the phase-exists gate's to confront.
			if !planos[alvo] && !config.IsPhaseCode(alvo) {
				out = append(out, Finding{"needs-quebrado", Warn, n.ID,
					i18n.T("health.needs_broken", alvo)})
			}
		}
	}

	// Ciclo: uma busca em profundidade por nó, marcando o caminho em curso.
	estado := map[string]int{} // 0=novo, 1=no caminho, 2=fechado
	var caminho []string
	var visita func(string) bool
	visita = func(p string) bool {
		estado[p] = 1
		caminho = append(caminho, p)
		for _, alvo := range depende[p] {
			if estado[alvo] == 1 {
				// Only the cycle: the path from where the walk STARTED can carry plans that
				// merely lead into it (`x → a ⇄ b` read "x → a → b → a"), and x is not stuck.
				ciclo := caminho[slices.Index(caminho, alvo):]
				out = append(out, Finding{"needs-ciclo", Warn, p,
					i18n.T("health.needs_cycle", strings.Join(ciclo, " → ")+" → "+alvo)})
				return true
			}
			if estado[alvo] == 0 && visita(alvo) {
				return true
			}
		}
		caminho = caminho[:len(caminho)-1]
		estado[p] = 2
		return false
	}
	// In path order, not map order: ranging over the map picked the starting plan at
	// random, and with two cycles, or a plan leading into one, the finding changed
	// between two runs over the same map.
	ordem := make([]string, 0, len(planos))
	for p := range planos {
		ordem = append(ordem, p)
	}
	sort.Strings(ordem)
	for _, p := range ordem {
		if estado[p] == 0 {
			caminho = nil
			if visita(p) {
				break // um ciclo relatado basta: o segundo seria o mesmo problema
			}
		}
	}
	return out
}

// --- a demand whose plan does not hold ---
//
// A demand of anchors.progress.md developing a plan that is gone — deleted before it was
// committed, moved outside a commit — or a plan another demand already develops: its work is
// counted against nothing, or split in two counts. No gate sees it, since the progress file is
// confronted only for being intact; the doctor says it once, with the way out. Warn: the
// progress the project reads is not the one it has.
// checkMachineQueue warns of a machine file (~/.anchors/machine.yaml) that does not read: every
// command then runs at once, unqueued, and nothing else says why.
func checkMachineQueue() []Finding {
	if _, err := load.LoadMachine(); err != nil {
		return []Finding{{"machine-queue-invalid", Warn, load.MachineFile(), i18n.T("health.machine_queue_invalid", err)}}
	}
	return nil
}

// checkJudgmentsUnweighed says, once, that the progress file counts the judgments of each plan
// but weighs none: a project with judgment gates and a progress file that declared no
// `progress.weights.judgment`. Info: counting them is the design, weighing them the project's
// choice.
func checkJudgmentsUnweighed(cfg *config.Config, root string) []Finding {
	if root == "" || cfg == nil || cfg.ProgressWeight("judgment") > 0 {
		return nil
	}
	if cfg.Progress != nil {
		if _, declared := cfg.Progress.Weights["judgment"]; declared {
			return nil
		}
	}
	if _, err := os.Stat(progress.Path(root)); err != nil {
		return nil
	}
	for _, g := range cfg.Gates {
		if g.IsJudgment() {
			return []Finding{{"judgments-unweighed", Info, "progress.weights.judgment", i18n.T("health.judgments_unweighed")}}
		}
	}
	return nil
}

// checkFindingsUnweighed says, once, that the progress file counts the findings of issues/ by
// plan and weighs none, when the project keeps a progress file and an issue, and declares no
// progress.weights.finding; a weight declared, 0 included, says nothing.
func checkFindingsUnweighed(cfg *config.Config, root string) []Finding {
	if root == "" || cfg == nil {
		return nil
	}
	if cfg.Progress != nil {
		if _, declared := cfg.Progress.Weights["finding"]; declared {
			return nil
		}
	}
	if _, err := os.Stat(progress.Path(root)); err != nil {
		return nil
	}
	for _, st := range issue.States {
		if names, _ := issue.List(root, st); len(names) > 0 {
			return []Finding{{"findings-unweighed", Info, "progress.weights.finding", i18n.T("health.findings_unweighed")}}
		}
	}
	return nil
}

// checkQueryDir warns of a query.dir declared whose folder is not there: `anchors query <name>`
// finds none of the project's queries in it.
func checkQueryDir(cfg *config.Config, root string) []Finding {
	if root == "" || cfg == nil || cfg.Query == nil || strings.TrimSpace(cfg.Query.Dir) == "" {
		return nil
	}
	if st, err := os.Stat(filepath.Join(root, cfg.QueryDir())); err == nil && st.IsDir() {
		return nil
	}
	return []Finding{{"query-dir-missing", Warn, "query.dir", i18n.T("health.query_dir_missing", cfg.QueryDir())}}
}

// checkProgressRequired warns, per requirement of progress.require, of the items older than it
// that lack what it asks: how many, the first ones, and where the commands that fill them are.
func checkProgressRequired(cfg *config.Config, root string) []Finding {
	if root == "" || cfg == nil || cfg.Progress == nil || cfg.Progress.Require == nil {
		return nil
	}
	if _, err := os.Stat(progress.Path(root)); err != nil {
		return nil
	}
	f, err := progress.Load(root)
	if err != nil {
		return nil
	}
	dated := func(plan string) bool {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plan)))
		if err != nil {
			return false
		}
		m, _ := roadmap.PlanMarks(string(b))
		return m.Start != "" && m.Target != ""
	}
	by := map[string][]string{}
	var needs []string
	for _, it := range progress.Missing(f, cfg.Requires, dated) {
		if by[it.Need] == nil {
			needs = append(needs, it.Need)
		}
		by[it.Need] = append(by[it.Need], it.ID)
	}
	var out []Finding
	for _, n := range needs {
		ids := by[n]
		first := ids
		if len(first) > 3 {
			first = first[:3]
		}
		out = append(out, Finding{"progress-required-missing", Warn, "progress.require." + n,
			i18n.T("health.progress_required_missing", len(ids), n, strings.Join(first, ", "))})
	}
	return out
}

func checkLooseDemands(root string) []Finding {
	if root == "" {
		return nil
	}
	if _, err := os.Stat(progress.Path(root)); err != nil {
		return nil
	}
	f, err := progress.Load(root)
	if err != nil {
		return nil // progress-intact is the gate that fails it
	}
	var out []Finding
	if b, err := os.ReadFile(progress.Path(root)); err == nil && progress.IsLegacyFile(string(b)) {
		out = append(out, Finding{"progress-format-v1", Warn, progress.FileName, i18n.T("health.progress_format_v1", progress.FileName)})
	}
	for _, l := range progress.LooseDemands(f, root) {
		check, detail := "demand-plan-missing", i18n.T("health.demand_plan_missing", l.Plan, l.Demand)
		if l.Shared != "" {
			check, detail = "demand-plan-shared", i18n.T("health.demand_plan_shared", l.Plan, l.Shared, l.Demand)
		}
		out = append(out, Finding{check, Warn, l.Demand, detail})
	}
	return out
}

// --- a costly gate charged at every commit ---
//
// A gate declared `cost: slow` with no `when:`, or one naming the pre-commit, runs in every
// commit's hook, and each try that bars pays it whole (reported from a project: forty minutes a
// commit). The doctor names it once, with the ways out: the phases that charge it, a cache
// over its inputs, or fail-fast for the hooks. Info: the project may want it there.
// checkMinVersion notes a configuration with no version floor. Each release can add a key,
// and a machine with an older binary refused the file that used one with "field … not
// found" (reported from a project: a check machine two releases behind). With the floor
// declared, that binary asks to be updated instead.
func checkMinVersion(cfg *config.Config) []Finding {
	if cfg == nil || strings.TrimSpace(cfg.MinVersion) != "" {
		return nil
	}
	return []Finding{{"min-version-missing", Info, "anchors.yaml", i18n.T("health.min_version_missing")}}
}

func checkSlowOnCommit(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	for _, g := range cfg.Gates {
		if !g.IsSlow() || !g.RunsIn(config.PhasePreCommit) || cfg.GateDisabled(g.Name) {
			continue
		}
		out = append(out, Finding{"slow-on-commit", Info, g.Name, i18n.T("health.slow_on_commit")})
	}
	return out
}

// checkMemberDoubles warns that `derived.mock_member_detect` is declared where no dialect
// declares both `imports` and `import_names`: its bindings are resolved through the file's
// imports, and with nothing to read them by every member double drops out in silence — the
// gates would read none and report green.
func checkMemberDoubles(cfg *config.Config) []Finding {
	if cfg == nil || cfg.Derived == nil || strings.TrimSpace(cfg.Derived.MockMemberDetect) == "" {
		return nil
	}
	ds := []config.Dialect{cfg.DialectFor()}
	for _, d := range cfg.Dialects {
		if d != nil {
			ds = append(ds, *d)
		}
	}
	for _, d := range ds {
		if len(d.Imports) > 0 && len(d.ImportNames) > 0 {
			return nil
		}
	}
	return []Finding{{"mock-member-unresolvable", Warn, config.DefaultFile, i18n.T("health.mock_member_unresolvable")}}
}

// checkSpecRefUnit warns of a spec whose `ref:` made another code its unit's — the map reads
// a file's unit from its `ref:`, and a spec's own code is its unit's — when the spec numbers no
// rule from that code: every rule it declares belongs to no unit, and no test proves any of them
// (reported from a project: a spec citing its feature and test in `ref:` became the feature's
// unit, and 30 green tests proved 0 scenarios).
func checkSpecRefUnit(g *mapx.Graph, root string) []Finding {
	var out []Finding
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindSpec || n.FileCode == "" || n.Code == "" || n.Code == n.FileCode {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil {
			continue // @resilient: a spec that cannot be read is the map fidelity check's to report
		}
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(n.Code) + `-[A-Z]{1,2}\d`).Match(b) {
			continue
		}
		out = append(out, Finding{"spec-ref-not-unit", Warn, n.ID, i18n.T("health.spec_ref_not_unit", n.Code, n.FileCode)})
	}
	return out
}

// headerKeys are the `key:` lines Anchors reads in a file's `@anchors` block.
var headerKeys = map[string]bool{
	"code": true, "ref": true, "updated_at": true, "layer": true, "dep": true, "needs": true,
	"parent": true, "reads": true, "writes": true, "caches": true, "revises": true, "frozen": true,
	"c4-level": true, "c4-element": true, "details": true, "stage": true, "unit": true,
	"identified_as": true, "obligation_waived": true, "obligation_pending": true,
	// The codes a whole file repeats the decisions of (scan.extractMentions).
	"mentions": true,
	// The predicates an obligation is opened by (`trigger-declared`).
	"carries": true, "processing": true, "renders": true, "shared-with": true, "retains": true, "transfers": true,
	// Gherkin's own directive, which a feature's comment block carries.
	"language": true,
}

// projectHeaderKeys are the keys the project's obligations read (`when: "carries: pii"`).
func projectHeaderKeys(cfg *config.Config) map[string]bool {
	out := map[string]bool{}
	for _, o := range cfg.Obligations {
		if k, _, ok := strings.Cut(o.When, ":"); ok {
			out[strings.TrimSpace(k)] = true
		}
	}
	return out
}

// headerBlockKeys are the keys of a header block's `key: value` lines: those that follow the
// `@anchors` line, up to the first line that is neither a key nor a flag — the prose a
// comment goes on with below the block is not read.
func headerBlockKeys(block []byte) []string {
	var out []string
	for i, line := range strings.Split(string(block), "\n") {
		if i == 0 && strings.Contains(line, "@anchors") {
			continue
		}
		if m := headerKeyRE.FindStringSubmatch(line); m != nil {
			out = append(out, m[1])
			continue
		}
		if headerFlagRE.MatchString(line) {
			continue
		}
		break
	}
	return out
}

// headerFlagRE is an `@flag` line of a header block, in any comment syntax.
var headerFlagRE = regexp.MustCompile(`^\s*(?://|#|--|<!--|\*|;+)?\s*@[A-Za-z]`)

// headerKeyRE is a `key: value` line of a header block, in any comment syntax.
var headerKeyRE = regexp.MustCompile(`^\s*(?://|#|--|<!--|\*|;+)?\s*([a-z][a-z0-9_-]*):(?:\s|$)`)

// checkHeaderKeys warns of a `key:` in a file's `@anchors` block that Anchors does not read: it
// is ignored in silence, and whoever wrote it believes it does something (reported from a
// project: a spec's `code_file:` naming the code it describes linked nothing). One finding per
// key, with how many files carry it and the first ones.
func checkHeaderKeys(g *mapx.Graph, cfg *config.Config, root string) []Finding {
	if cfg == nil {
		return nil
	}
	project := projectHeaderKeys(cfg)
	files := map[string][]string{}
	for _, n := range g.Nodes {
		cs := cfg.CommentsFor(n.ID)
		if cs == nil {
			continue
		}
		b, err := readHead(filepath.Join(root, filepath.FromSlash(n.ID)), 16<<10)
		if err != nil {
			continue // @resilient: an unreadable file has no header to read
		}
		for _, k := range headerBlockKeys(scan.AnchorsHeader(b, cs)) {
			if !headerKeys[k] && !project[k] {
				files[k] = append(files[k], n.ID)
			}
		}
	}
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []Finding
	for _, k := range keys {
		fs := files[k]
		sort.Strings(fs)
		shown := fs
		if len(shown) > 3 {
			shown = shown[:3]
		}
		out = append(out, Finding{"header-key-unknown", Warn, fs[0], i18n.T("health.header_key_unknown", k, len(fs), strings.Join(shown, ", "))})
	}
	return out
}

// readHead reads at most limit bytes from the start of a file: a header is at the top.
func readHead(p string, limit int) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := make([]byte, limit)
	n, err := io.ReadFull(f, b)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return b[:n], nil
}

// checkNativeDenied warns a project whose Claude Code settings deny the native tools that
// write a file while anchors.yaml offers no MCP `files` tools: the agent is left with no way to
// write but the shell. `install-hooks --plugin --deny-native` refuses it; a settings file edited
// by hand, or a toolset taken out since, gets here.
func checkNativeDenied(root string, cfg *config.Config) []Finding {
	if root == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json"))
	if err != nil {
		return nil
	}
	var s struct {
		Permissions struct {
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	if json.Unmarshal(b, &s) != nil {
		return nil
	}
	var denied []string
	for _, d := range s.Permissions.Deny {
		if d == "Edit" || d == "Write" || d == "MultiEdit" || d == "NotebookEdit" {
			denied = append(denied, d)
		}
	}
	if len(denied) == 0 || slices.Contains(cfg.MCPToolsetsOn(), "files") {
		return nil
	}
	return []Finding{{"native-denied-without-files", Warn, ".claude/settings.json", i18n.T("health.native_denied_without_files", strings.Join(denied, ", "))}}
}

// checkNavImportNames tells, when a navigation gate is declared, of a screen layer whose
// dialect reads imports but not the names they bring: a file its screens import counts
// whole for their navigation, every call in it — a hook imported from the router brings
// every route (NCGNV-B10).
func checkNavImportNames(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	nav := false
	for _, g := range cfg.Gates {
		if strings.HasPrefix(g.Check, "nav-") {
			nav = true
			break
		}
	}
	if !nav {
		return nil
	}
	var layers []string
	for name := range cfg.ScreenLayers() {
		if _, ok := cfg.Layers[name]; !ok {
			continue
		}
		if d := cfg.DialectOfLayer(name); len(d.Imports) > 0 && len(d.ImportNames) == 0 {
			layers = append(layers, name)
		}
	}
	if len(layers) == 0 {
		return nil
	}
	sort.Strings(layers)
	return []Finding{{"nav-imports-whole", Info, "anchors.yaml", i18n.T("health.nav_imports_whole", strings.Join(layers, ", "))}}
}

// checkMapCache tells when the map's cache is off: every command parses the whole map and lays
// its signals again, which a large project feels on each one.
func checkMapCache(env func(string) string) []Finding {
	if env("ANCHORS_MAP_CACHE") != "off" {
		return nil
	}
	return []Finding{{"map-cache-off", Info, "ANCHORS_MAP_CACHE", i18n.T("health.map_cache_off")}}
}

// checkNavEntryLayers tells, when nav-reachable is declared, of several screen layers measured
// from the same entry routes with none declared an entry layer: a site's pages, opened by their
// URL, are reached by no navigation of the app.
func checkNavEntryLayers(cfg *config.Config) []Finding {
	if cfg == nil || cfg.Navigation == nil || len(cfg.Navigation.EntryLayers) > 0 {
		return nil
	}
	declared := false
	for _, g := range cfg.Gates {
		if g.Check == "nav-reachable" || (g.Check == "" && g.Name == "nav-reachable") {
			declared = true
			break
		}
	}
	if !declared {
		return nil
	}
	var layers []string
	for name := range cfg.ScreenLayers() {
		if _, ok := cfg.Layers[name]; ok {
			layers = append(layers, name)
		}
	}
	if len(layers) < 2 {
		return nil
	}
	sort.Strings(layers)
	return []Finding{{"nav-entry-layers", Info, "anchors.yaml", i18n.T("health.nav_entry_layers", strings.Join(layers, ", "))}}
}

// checkMentionsUnknown warns of each file whose mentions cite a code that resolves to no file —
// a unit no file declares, a rule its spec does not define: the place is looked at again by
// nothing, since no change of what it meant to cite reaches it.
func checkMentionsUnknown(g *mapx.Graph) []Finding {
	if g == nil {
		return nil
	}
	var out []Finding
	for _, n := range g.Nodes {
		if len(n.MentionsUnknown) > 0 {
			out = append(out, Finding{"mentions-unknown", Warn, n.ID, i18n.T("health.mentions_unknown", strings.Join(n.MentionsUnknown, ", "))})
		}
	}
	return out
}
