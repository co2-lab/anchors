// @anchors
//   code: GVING
//   ref: GVOPG

package health

import (
	"path"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"gopkg.in/yaml.v3"
)

// checkGovernanceOpportunities identifica oportunidades de governança e configurações
// subótimas com base nos artefatos existentes no grafo e na configuração do projeto.
//
// O doctor e o check usam este mecanismo para apontar gates canônicos e boas práticas
// que nasceram depois da criação do projeto ou que ainda não foram adotados.
func checkGovernanceOpportunities(g *mapx.Graph, cfg *config.Config) []Finding {
	if cfg == nil || g == nil {
		return nil
	}

	var out []Finding
	hasKind := map[mapx.Kind]bool{}
	for _, n := range g.Nodes {
		hasKind[n.Kind] = true
	}

	gateMap := map[string]config.Gate{}
	for _, gt := range cfg.Gates {
		gateMap[gt.Name] = gt
	}

	// 0a. comments: the files of the map whose comments the project does not declare — their
	// header and flags cannot be read, and each gate that needs them says so. The examples
	// of every family cover the ones they know; an extension none knows is named alone.
	if missing := filesWithoutComments(g, cfg); len(missing) > 0 {
		var known []config.Comments
		var unknown []string
		for _, ext := range missing {
			if ex := exampleCommentsFor("x" + ext); ex != nil {
				known = appendComments(known, *ex)
			} else {
				unknown = append(unknown, ext)
			}
		}
		block := ""
		if len(known) > 0 {
			block = dialectBlockYAML(map[string]any{"comments": known})
		}
		out = append(out, Finding{
			Check:    "sugestao-comments",
			Severity: Info,
			Subject:  "comments",
			Detail:   i18n.T("health.opportunity.comments", strings.Join(missing, ", "), strings.Join(unknown, ", "), block),
		})
	}

	// The lexicon a declared gate waits for is the doctor's `premissa-ausente`: Anchors knows
	// no language, so it names the field, never a language's pattern for it.

	// 1. evidence-fresh: projeto tem testes e código, mas não monitora frescor (teste stale)
	if hasKind[mapx.KindTest] && hasKind[mapx.KindCode] {
		if _, ok := gateMap["evidence-fresh"]; !ok {
			out = append(out, Finding{
				Check:    "sugestao-gate",
				Severity: Info,
				Subject:  "evidence-fresh",
				Detail:   i18n.T("health.opportunity.evidence_fresh"),
			})
		}
	}

	// 2. no-secret-leaked: projeto tem código, mas não checa segredos
	if hasKind[mapx.KindCode] {
		if gt, ok := gateMap["no-secret-leaked"]; !ok {
			out = append(out, Finding{
				Check:    "sugestao-gate",
				Severity: Info,
				Subject:  "no-secret-leaked",
				Detail:   i18n.T("health.opportunity.no_secret_leaked"),
			})
		} else if !gt.IsBlocking() {
			// Gate configurado como subótimo: segredo no git não tem volta simples
			out = append(out, Finding{
				Check:    "gate-subotimo",
				Severity: Info,
				Subject:  "no-secret-leaked",
				Detail:   i18n.T("health.opportunity.no_secret_blocking"),
			})
		}
	}

	// 3. dependency-vulnerable: projeto tem código, mas não audita CVEs de dependências
	if hasKind[mapx.KindCode] {
		if _, ok := gateMap["dependency-vulnerable"]; !ok {
			out = append(out, Finding{
				Check:    "sugestao-gate",
				Severity: Info,
				Subject:  "dependency-vulnerable",
				Detail:   i18n.T("health.opportunity.dependency_vulnerable"),
			})
		}
	}

	// 4. no-duplication: projeto tem código, mas não mede copy-paste
	if hasKind[mapx.KindCode] {
		if _, ok := gateMap["no-duplication"]; !ok {
			out = append(out, Finding{
				Check:    "sugestao-gate",
				Severity: Info,
				Subject:  "no-duplication",
				Detail:   i18n.T("health.opportunity.no_duplication"),
			})
		}
	}

	// 5. Configuração subótima de testes: tem nós de teste mas não tem junit configurado
	if hasKind[mapx.KindTest] {
		hasJunit := false
		for _, t := range cfg.Tests {
			if t.JUnit != "" {
				hasJunit = true
				break
			}
		}
		if !hasJunit {
			out = append(out, Finding{
				Check:    "config-subotima",
				Severity: Info,
				Subject:  "tests.junit",
				Detail:   i18n.T("health.opportunity.tests_junit"),
			})
		}
	}

	// 6. Every other catalog gate that relates to a declared layer and is not declared: the
	// four above were the only ones named, and a project whose layers eight more checks
	// cover never learned they existed (reported from a project). Each says what it
	// measures and, when it needs a field first, which.
	named := map[string]bool{}
	for _, f := range out {
		named[f.Subject] = true
	}
	for _, gt := range cfg.ApplicableUndeclared() {
		if named[gt.Name] {
			continue
		}
		detail := i18n.T("health.opportunity.catalog", strings.TrimRight(gt.Describe(), ". "), gt.Name)
		if len(gt.Presupposes) > 0 {
			detail += i18n.T("health.opportunity.catalog_presupposes", strings.Join(gt.Presupposes, ", "))
		}
		out = append(out, Finding{Check: "sugestao-gate", Severity: Info, Subject: gt.Name, Detail: detail})
	}

	return out
}

// QuickGovernanceHints devolve uma lista condensada das oportunidades de governança mais
// relevantes para exibição rápida e não obstrutiva (por exemplo, no rodapé do `check`).
//
// A catalog suggestion whose gate presupposes a field the project has not declared is left
// to the doctor: in the footer it would nudge a gate that, declared, only waits.
func QuickGovernanceHints(g *mapx.Graph, cfg *config.Config) []Finding {
	waits := map[string]bool{}
	for _, gt := range cfg.ApplicableUndeclared() {
		if missing, _ := cfg.Premises(gt); len(missing) > 0 {
			waits[gt.Name] = true
		}
	}
	var findings []Finding
	for _, f := range checkGovernanceOpportunities(g, cfg) {
		if f.Check == "sugestao-gate" && waits[f.Subject] {
			continue
		}
		findings = append(findings, f)
	}
	if len(findings) > 2 {
		return findings[:2]
	}
	return findings
}

// filesWithoutComments are the extensions of the map's code, test and support files whose
// comments the project declares in no entry, sorted.
func filesWithoutComments(g *mapx.Graph, cfg *config.Config) []string {
	seen := map[string]bool{}
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindCode && n.Kind != mapx.KindTest {
			continue
		}
		if cfg.CommentsFor(n.ID) == nil {
			ext := path.Ext(n.ID)
			if ext == "" {
				ext = path.Base(n.ID)
			}
			seen[ext] = true
		}
	}
	out := make([]string, 0, len(seen))
	for e := range seen {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// exampleCommentsFor is the entry of the families' examples that covers the file, or nil.
func exampleCommentsFor(rel string) *config.Comments {
	return (&config.Config{Dialect: &config.Dialect{Comments: config.AllComments()}}).CommentsFor(rel)
}

// appendComments adds the entry unless it is in the list already.
func appendComments(list []config.Comments, c config.Comments) []config.Comments {
	for _, x := range list {
		if x.Files == c.Files {
			return list
		}
	}
	return append(list, c)
}

// dialectBlockYAML writes fields of the dialect as the block to copy under `dialect:`,
// indented as the tips show it. yaml quotes each pattern as it must be quoted.
func dialectBlockYAML(fields map[string]any) string {
	b, err := yaml.Marshal(fields)
	if err != nil {
		return ""
	}
	var out strings.Builder
	for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		out.WriteString("\n    " + l)
	}
	return out.String()
}
