// @anchors
//   code: POGPH
//   ref: PHORP

package gate

import (
	"regexp"
	"slices"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// --- a FASE do plano tem código, e a spec declara de qual depende ---
//
// O `needs:` já existia e resolvia ORDEM ENTRE PLANOS. Dentro de um plano, porém, a ordem
// vivia em prosa:
//
//	### Fase 2 — a régua mecânica (depende da Fase 1)
//
// Prosa não é confrontável. Quando o pipeline de identificação cria um card por spec, as
// cinco nascem em `to-do` indistinguíveis, e o pipeline de claim entrega qualquer uma.
//
// Medido no primeiro uso real: um agente recebeu a spec de test harness (Fase 3) com as
// Fases 1 e 2 abertas — sem `package.json` sequer, não havia onde configurar nada. Só não
// virou trabalho perdido porque a pessoa foi LER o plano; um agente que confiasse no card
// teria tentado.
//
// A fase passa a ser um item CATALOGADO, com código derivado do plano: `FNDTN-W01`. E a
// spec semeada declara `needs: FNDTN-W02` no header — a mesma palavra que o plano já usa
// para ordem, agora um nível abaixo.
//
// A identidade é o que faz a diferença: `W01` não muda quando alguém reescreve o título
// da fase, e é confrontável — "esta spec pode ser trabalhada agora?" vira uma pergunta com
// resposta, em vez de uma leitura.

// phaseRE casa o cabeçalho de uma fase catalogada: `### FNDTN-W01 — a árvore e o gerenciador`.
func phaseRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)^#{2,4}\s+([A-Z0-9]` + config.CodeLengthPattern() + `-` + config.PhaseLetter + `\d{2})\b`)
}

// PlanPhases devolve os códigos de fase catalogados no plano, na ordem em que aparecem.
func PlanPhases(content string) []string {
	var out []string
	for _, m := range phaseRE().FindAllStringSubmatch(content, -1) {
		out = append(out, m[1])
	}
	return out
}

// checkPhaseOrdered confronta a ORDEM declarada: uma fase não pode depender de outra que
// vem depois dela, nem de si mesma.
//
// Roda no PLANO, e não na spec: é o plano que declara as fases, e um ciclo entre elas é
// erro de quem escreveu o plano — a spec só aponta para uma fase que já existe.
func checkPhaseOrdered(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindPlan {
		return Skip, i18n.T("gate.phase_ordered.skip_not_plan")
	}
	fases := PlanPhases(content)
	if len(fases) == 0 {
		// Um plano sem fases catalogadas não está errado: plano pequeno não precisa de
		// fase. Pendência, e não falha — é dívida de quem quiser a ordem confrontável.
		// A pergunta é ESTRUTURAL, não lexical: o plano tem seções de terceiro nível que
		// PARECEM fase (`### <algo> — <título>`) e nenhuma catalogada?
		//
		// Antes isto casava a palavra "fase" no texto. Num plano em inglês ("Phase 1") o
		// gate nunca disparava — e foi assim que o plano da Plataforma passou meses com
		// `### Fase 1` sem código, com a ordem existindo só para quem lê.
		if hasPhaseLikeSection(content) {
			return Diverge, i18n.T("gate.phase_ordered.pending_phase_like_no_code", strings.ToUpper(n.Code))
		}
		return Skip, i18n.T("gate.phase_ordered.skip_no_phases")
	}

	// A posição de cada fase, para saber o que vem antes.
	pos := map[string]int{}
	for i, f := range fases {
		// A phase cataloged twice is counted by the duplicates mechanism, with its lines
		// (phaseOccurrences); here the first one is the phase.
		if _, repetida := pos[f]; !repetida {
			pos[f] = i
		}
	}

	// The dependency in the phase's own section: `### FNDTN-W02 — … (depends on FNDTN-W01)`.
	dependeRE := dependsOnRE()
	var erros []string
	var outras *phaseGraph
	secoes := regexp.MustCompile(`(?m)^#{2,4}\s+`).Split(content, -1)
	for _, sec := range secoes {
		m := phaseRE().FindStringSubmatch("### " + sec)
		if m == nil {
			continue
		}
		esta := m[1]
		for _, d := range dependeRE.FindAllStringSubmatch(sec, -1) {
			alvo := d[1]
			p, existe := pos[alvo]
			if !existe {
				// A phase of another plan, found in the map: the order between plans is the
				// roadmap's, and only a cycle through it is wrong (below).
				if outras == nil {
					outras = allPhaseDeps(root, g)
				}
				if _, ok := outras.plan[alvo]; !ok {
					erros = append(erros, i18n.T("gate.phase_ordered.err_target_not_in_plan", esta, alvo))
				}
				continue
			}
			if alvo == esta {
				erros = append(erros, i18n.T("gate.phase_ordered.err_self_dependency", esta))
				continue
			}
			if p > pos[esta] {
				erros = append(erros, i18n.T("gate.phase_ordered.err_future_dependency", esta, alvo))
			}
		}
	}
	if outras != nil {
		for _, f := range fases {
			if ciclo := outras.cycleFrom(f); len(ciclo) > 0 {
				erros = append(erros, i18n.T("gate.phase_ordered.err_cycle", strings.Join(ciclo, " → ")))
				break
			}
		}
	}
	if len(erros) > 0 {
		return Fail, i18n.T("gate.phase_ordered.fail_inconsistent_order", strings.Join(erros, "; "))
	}
	return Pass, ""
}

// phaseGraph is every cataloged phase of the map's plans: the plan that declares each, and the
// phases each depends on — in its own section, or, for the first phase of a plan, the phases its
// plan's `needs:` names.
type phaseGraph struct {
	plan map[string]string
	deps map[string][]string
}

// allPhaseDeps reads the phases of every plan of the map; with no map, none.
func allPhaseDeps(root string, g *mapx.Graph) *phaseGraph {
	pg := &phaseGraph{plan: map[string]string{}, deps: map[string][]string{}}
	if g == nil {
		return pg
	}
	dependeRE := dependsOnRE()
	for _, p := range g.Nodes {
		if p.Kind != mapx.KindPlan {
			continue
		}
		b, err := readFile(root, p.ID)
		if err != nil {
			continue
		}
		fases := PlanPhases(string(b))
		for _, f := range fases {
			if _, ok := pg.plan[f]; !ok {
				pg.plan[f] = p.ID
			}
		}
		for _, sec := range regexp.MustCompile(`(?m)^#{2,4}\s+`).Split(string(b), -1) {
			m := phaseRE().FindStringSubmatch("### " + sec)
			if m == nil {
				continue
			}
			for _, d := range dependeRE.FindAllStringSubmatch(sec, -1) {
				pg.deps[m[1]] = append(pg.deps[m[1]], d[1])
			}
		}
		if len(fases) > 0 {
			for _, need := range p.Needs {
				if config.IsPhaseCode(need) {
					pg.deps[fases[0]] = append(pg.deps[fases[0]], need)
				}
			}
		}
	}
	return pg
}

// cycleFrom is a cycle of phase dependencies through the phase, from it back to it; none when
// the phase waits on no cycle.
func (pg *phaseGraph) cycleFrom(start string) []string {
	var path []string
	seen := map[string]bool{}
	var walk func(string) bool
	walk = func(f string) bool {
		path = append(path, f)
		for _, d := range pg.deps[f] {
			if d == start {
				path = append(path, d)
				return true
			}
			if !seen[d] {
				seen[d] = true
				if walk(d) {
					return true
				}
			}
		}
		path = path[:len(path)-1]
		return false
	}
	if walk(start) {
		return path
	}
	return nil
}

// checkPhaseExists confronta o `needs:` de uma SPEC contra as fases catalogadas nos planos.
//
// É o outro lado do par: `fase-ordenada` cobra a coerência DENTRO do plano, e este cobra
// que a spec aponte para uma fase que existe. Um `needs: FNDTN-W09` num plano de quatro
// fases é uma dependência que nunca fecha — a spec ficaria bloqueada para sempre, e nada
// diria por quê.
func checkPhaseExists(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindSpec && n.Kind != mapx.KindPlan {
		return Skip, i18n.T("gate.phase_exists.skip_not_spec")
	}
	needs := n.Needs
	if n.Kind == mapx.KindPlan {
		// A plan's `needs:` names plans, or phases of other plans: only these are asked here.
		needs = nil
		for _, need := range n.Needs {
			if config.IsPhaseCode(need) {
				needs = append(needs, need)
			}
		}
	}
	if len(needs) == 0 {
		return Skip, i18n.T("gate.phase_exists.skip_no_needs")
	}
	if g == nil {
		return Pending, i18n.T("gate.phase_exists.pending_no_map")
	}
	// Todas as fases catalogadas em todos os planos do mapa.
	conhecidas := map[string]string{} // código da fase → plano que a declara
	for _, p := range g.Nodes {
		if p.Kind != mapx.KindPlan {
			continue
		}
		b, err := readFile(root, p.ID)
		if err != nil {
			continue
		}
		for _, f := range PlanPhases(string(b)) {
			conhecidas[f] = p.ID
		}
	}
	var ausentes []string
	for _, need := range needs {
		if _, ok := conhecidas[need]; !ok {
			ausentes = append(ausentes, need)
		}
	}
	if len(ausentes) > 0 {
		return Fail, i18n.T("gate.phase_exists.fail_unknown_phase", strings.Join(ausentes, ", "))
	}
	return Pass, ""
}

// checkParentValid confronta o `parent:` contra o que existe.
//
// Um `parent` que aponta para o nada não produz erro em lugar nenhum — produz SILÊNCIO: o
// item some da árvore (ninguém o contém) ou fica pendurado numa raiz que não deveria
// existir. É a mesma classe de defeito do `needs` quebrado, e recebe o mesmo tratamento.
//
// Aceita como pai o CÓDIGO de um artefato (`FNDTN`) ou de uma fase (`FNDTN-W01`) — a
// hierarquia é livre porque a forma de organizar trabalho varia entre projetos.
func checkParentValid(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Parent == "" {
		return Skip, i18n.T("gate.parent_valid.skip_no_parent")
	}
	if g == nil {
		return Pending, i18n.T("gate.parent_valid.pending_no_map")
	}
	if n.Parent == n.Code {
		return Fail, i18n.T("gate.parent_valid.fail_self_parent", n.Code)
	}

	// Os códigos que existem: artefatos do mapa e fases catalogadas nos planos.
	existe := map[string]bool{}
	for _, o := range g.Nodes {
		if o.Code != "" {
			existe[o.Code] = true
		}
		if o.Kind != mapx.KindPlan {
			continue
		}
		b, err := readFile(root, o.ID)
		if err != nil {
			continue
		}
		for _, f := range PlanPhases(string(b)) {
			existe[f] = true
		}
	}
	if !existe[n.Parent] {
		return Fail, i18n.T("gate.parent_valid.fail_parent_not_found", n.Parent)
	}

	// CICLO: A contém B contém A. Percorre a cadeia até a raiz.
	visto := map[string]bool{n.Code: true}
	atual := n.Parent
	for i := 0; i < 64 && atual != ""; i++ {
		if visto[atual] {
			return Fail, i18n.T("gate.parent_valid.fail_parent_cycle", atual)
		}
		visto[atual] = true
		atual = parentOf(g, atual)
	}
	return Pass, ""
}

// parentOf devolve o `parent` do nó com este código, ou vazio.
func parentOf(g *mapx.Graph, code string) string {
	for _, n := range g.Nodes {
		if n.Code == code {
			return n.Parent
		}
	}
	return "" // fase não é nó do mapa: a cadeia termina nela
}

// level3SectionRE casa `### <qualquer coisa> — <título>`: a FORMA de uma fase, sem depender
// da palavra usada para nomeá-la.
var level3SectionRE = regexp.MustCompile(`(?m)^#{3}\s+\S.*$`)

// hasPhaseLikeSection diz se o plano organiza o trabalho em seções de terceiro nível.
//
// É a estrutura, e não o vocabulário: um plano em inglês ("Phase"), em espanhol ("Fase"),
// ou que chame de "Etapa" cai igual. O que se pergunta é se existe ORDEM declarada que o
// gate não consegue confrontar por falta de código.
func hasPhaseLikeSection(content string) bool {
	return level3SectionRE.MatchString(content)
}

// dependsOnRE matches a phase's dependency written in ANY supported language: the phrase is
// the catalog's `plan.phase.depends_on` (`depends on`, `depende de`…), each translation
// listing its variants separated by `|` — Portuguese contracts the preposition (`depende
// da`, `depende do`).
//
// Only `depende de` was read before, in a plan template that writes English everywhere
// else: a project whose `lang` is English wrote `(depends on FNDTN-W01)`, the order was
// not confronted, and the gate passed saying nothing. Any language is read, not only the
// project's, for the same reason section titles are: a plan written before a `lang`
// change is still the plan.
func dependsOnRE() *regexp.Regexp {
	var alts []string
	for _, t := range i18n.AllTranslations("plan.phase.depends_on") {
		for _, v := range strings.Split(t, "|") {
			if w := strings.Fields(v); len(w) > 0 {
				for i := range w {
					w[i] = regexp.QuoteMeta(w[i])
				}
				alts = append(alts, strings.Join(w, `\s+`))
			}
		}
	}
	return regexp.MustCompile(`(?i)(?:` + strings.Join(alts, "|") + `)\s+` + "`?" + `([A-Z0-9]` +
		config.CodeLengthPattern() + `-` + config.PhaseLetter + `\d{2})`)
}

// phaseOccurrences: each phase a plan catalogs, at its heading.
func phaseOccurrences(content string, _ mapx.Node, _ string, _ *mapx.Graph, _ *config.Config) []Occurrence {
	var out []Occurrence
	for _, m := range phaseRE().FindAllStringSubmatchIndex(content, -1) {
		out = append(out, Occurrence{Key: content[m[2]:m[3]], Line: strings.Count(content[:m[0]], "\n") + 1})
	}
	return out
}

func init() {
	occurrenceReaders["phase-ordered"] = occurrenceReader{read: phaseOccurrences, verdict: Fail, hint: "gate.duplicates.hint.phase"}
}

// PhaseInfo is a cataloged phase of a plan: its code, its title and the phases its section
// says it depends on.
type PhaseInfo struct {
	Code      string
	Title     string
	DependsOn []string
}

// PlanPhaseInfos are the cataloged phases of a plan, in the order they appear: each one's code,
// the title its heading gives after the dash, and the phases its section depends on.
func PlanPhaseInfos(content string) []PhaseInfo {
	var out []PhaseInfo
	seen := map[string]bool{}
	dependeRE := dependsOnRE()
	titleRE := regexp.MustCompile(`^\S+\s*[—–-]\s*(.*)$`)
	for _, sec := range regexp.MustCompile(`(?m)^#{2,4}\s+`).Split(content, -1) {
		m := phaseRE().FindStringSubmatch("### " + sec)
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		head, _, _ := strings.Cut(sec, "\n")
		title := ""
		if t := titleRE.FindStringSubmatch(strings.TrimSpace(head)); t != nil {
			title = strings.TrimSpace(t[1])
			if i := strings.LastIndex(title, "("); i > 0 && dependeRE.MatchString(title[i:]) {
				title = strings.TrimSpace(title[:i])
			}
		}
		p := PhaseInfo{Code: m[1], Title: title, DependsOn: []string{}}
		for _, d := range dependeRE.FindAllStringSubmatch(sec, -1) {
			if !slices.Contains(p.DependsOn, d[1]) {
				p.DependsOn = append(p.DependsOn, d[1])
			}
		}
		out = append(out, p)
	}
	return out
}
