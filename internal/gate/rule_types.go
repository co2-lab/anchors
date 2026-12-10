// @anchors
//   code: RTGRL
//   ref: RLTYR

package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// rule-types-consistentes: o VOCABULÁRIO de tipos de regra é extensível — cada letra do
// código (`{CODE}-<letra><NN>`) é a inicial do termo que nomeia a seção da spec —, mas
// precisa ser DECLARADO (`rule_types` no anchors.yaml). Uma letra não declarada é
// invisível para a rastreabilidade: a regra aparece na spec, na `.feature` e no teste,
// e mesmo assim o `feature-test-match` não a enxerga (o regex de código não a casa).
// Esse é o pior tipo de furo — parece coberto e não está.
//
// Confronta três coisas (nesta ordem de gravidade):
//  1. LETRA NÃO DECLARADA — a spec usa `{CODE}-Z01` e `Z` não consta no vocabulário.
//  2. SEÇÃO SEM LETRA — a spec cataloga regras sob um título que nenhuma letra reivindica.
//  3. CONFLITO DE LETRA — duas seções DIFERENTES reivindicam a MESMA letra (erro de
//     configuração; detectado no vocabulário, não no arquivo).
//
// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func ruleCodeRE() *regexp.Regexp {
	return regexp.MustCompile(`\b[A-Z0-9]` + config.CodeLengthPattern() + `-([A-Z])` + config.RuleNumber + `\b`)
}

// canonicalLetters confronta a spec contra `config.DefaultRuleLetters` — o que o gate faz
// quando o projeto não declarou vocabulário próprio.
//
// Uma letra fora das canônicas é invisível para a rastreabilidade: o `feature-test-match`
// não a enxerga, mesmo com feature e teste escritos. O achado é o mesmo do modo declarado;
// muda só o conserto sugerido, porque aqui o projeto ainda não tem onde declarar.
func canonicalLetters(content string) (Verdict, string) {
	canonicas := map[string]bool{}
	for _, l := range config.DefaultRuleLetters {
		canonicas[string(l)] = true
	}
	var fora []string
	visto := map[string]bool{}
	for _, m := range ruleCodeRE().FindAllStringSubmatch(content, -1) {
		l := m[1]
		if canonicas[l] || visto[l] {
			continue
		}
		visto[l] = true
		fora = append(fora, l)
	}
	if len(fora) == 0 {
		return Pass, ""
	}
	sort.Strings(fora)
	return Fail, i18n.T("gate.rule_types.invalid", config.DefaultRuleLetters, strings.Join(fora, ", "))
}

// specSectionRE captura os títulos de seção (## / ### / ####) de uma spec.
var specSectionRE = regexp.MustCompile(`(?m)^#{2,4}\s+(.+?)\s*$`)

func checkRuleTypes(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	// SEM `rule_types` declarado o gate confronta as LETRAS CANÔNICAS.
	//
	// Ele fazia `Skip` aqui, e o efeito era que um gate CANÔNICO — semeado pelo `init` em
	// todo projeto — nunca media nada: aparecia na tabela do `check`, ocupava linha, e
	// reportava indeterminado para sempre. É o silêncio que o Anchors combate em todo
	// resto: um gate declarado que não confronta nada dá a impressão de defesa que não
	// existe.
	//
	// Só a verificação (1) — letra fora do vocabulário — tem o que fazer nesse modo. As
	// outras duas dependem de SEÇÕES e TERMOS, que só existem quando o projeto declara o
	// vocabulário; cobrá-las contra um vocabulário implícito seria inventar regra que
	// ninguém escreveu.
	if cfg == nil || len(cfg.RuleTypes) == 0 {
		return canonicalLetters(content)
	}

	// (3) CONFLITO no próprio vocabulário: mesma letra reivindicada por seções distintas.
	if msg := conflictingLetters(cfg.RuleTypes); msg != "" {
		return Fail, msg
	}

	declared := map[string]bool{}
	for _, rt := range cfg.RuleTypes {
		declared[strings.ToUpper(strings.TrimSpace(rt.Letter))] = true
	}

	// (1) LETRA NÃO DECLARADA usada neste arquivo.
	var undeclared []string
	seen := map[string]bool{}
	for _, m := range ruleCodeRE().FindAllStringSubmatch(content, -1) {
		l := m[1]
		if declared[l] || seen[l] {
			continue
		}
		seen[l] = true
		undeclared = append(undeclared, l)
	}
	if len(undeclared) > 0 {
		sort.Strings(undeclared)
		return Fail, i18n.T("gate.rule_types.undeclared", strings.Join(undeclared, ", "))
	}

	// (2) SEÇÃO QUE CATALOGA REGRAS mas cujo título nenhuma letra reivindica.
	if msg := unclaimedSections(content, cfg.RuleTypes, citingTitles(cfg)); msg != "" {
		return Fail, msg
	}

	// (4) SEÇÃO DECLARADA `requires_code` mas PREENCHIDA SEM CÓDIGO.
	//
	// O inverso do (2): ali a seção tem código sob título não declarado; aqui ela
	// tem CONTEÚDO e nenhum código, num título que o projeto declarou como
	// catalogador de regra. É o furo por onde o cenário fica sem âncora — medido num
	// projeto real: 48 specs com "Eventos / Callbacks" preenchida e sem um único
	// código, e os cenários que provavam esses eventos emprestaram o código do
	// estado vizinho (um `-S` regendo comportamento).
	if msg := sectionsWithoutCode(content, cfg.RuleTypes); msg != "" {
		return Diverge, msg
	}
	return Pass, ""
}

// conflictingLetters acha a mesma letra reivindicada por SEÇÕES diferentes. Repetir a
// letra com as mesmas seções é só redundância; o conflito é a disputa.
func conflictingLetters(types []config.RuleType) string {
	byLetter := map[string][]string{}
	for _, rt := range types {
		l := strings.ToUpper(strings.TrimSpace(rt.Letter))
		byLetter[l] = append(byLetter[l], rt.Term)
	}
	var bad []string
	for l, terms := range byLetter {
		if len(terms) > 1 {
			bad = append(bad, fmt.Sprintf("%s (%s)", l, strings.Join(terms, " vs ")))
		}
	}
	if len(bad) == 0 {
		return ""
	}
	sort.Strings(bad)
	return "CONFLITO no vocabulário: letra(s) reivindicada(s) por mais de um termo — " +
		strings.Join(bad, "; ") + ". Cada letra pertence a UM termo/seção."
}

// definesRuleRE matches a line that DEFINES a rule: the code is the first thing on the
// line (heading `### CODEX-B01:`, bullet `- **CODEX-B01**`) or the first cell of a table
// row (`| \`CODEX-B01\` | … |`). A section that only CITES codes of other sections (e.g.
// "Test IDs (Maestro)", which references `BUTOX-A01` in the "Used in" column) does NOT
// catalogue rules — and so does not need to claim a letter.
//
// Compiled per CALL and not in a `var` — the same rule as `codeRE` (rule_implemented.go):
// the code length comes from `code_lengths`, loaded AFTER the globals. In a `var` this
// regex froze the default `[5]`, and in a `[4]` project it matched no requirement at all —
// every rules section passed as "catalogues no rule".
func definesRuleRE() *regexp.Regexp {
	return regexp.MustCompile(
		"(?m)^\\s*(?:#{2,6}\\s+|[-*]\\s+\\**|\\|\\s*)`?\\*{0,2}[A-Z0-9]" + config.CodeLengthPattern() + "-[A-Z]" + config.RuleNumber)
}

// unclaimedSections acha seções que catalogam regras (DEFINEM ao menos um código) sob um
// título que nenhuma entrada do vocabulário declara. Seções sem código, ou que só citam
// códigos alheios, são ignoradas — o gate cobra rastreabilidade, não formato.
func unclaimedSections(content string, types []config.RuleType, citing map[string]bool) string {
	claimed := map[string]bool{}
	for _, rt := range types {
		for _, s := range rt.Sections {
			claimed[normalizeSection(s)] = true
		}
	}
	lines := strings.Split(content, "\n")
	cur := ""
	// citingDepth is the level of the citing section the heading is under, 0 outside any: its
	// subsections cite too — Navigation's `### In` and `### Out` (reported from a project).
	citingDepth := 0
	var orphan []string
	seen := map[string]bool{}
	defines := definesRuleRE()
	for _, line := range lines {
		if m := specSectionRE.FindStringSubmatch(line); m != nil {
			cur = m[1]
			depth := len(line) - len(strings.TrimLeft(line, "#"))
			if citingDepth > 0 && depth <= citingDepth {
				citingDepth = 0
			}
			if citingDepth == 0 && citing[normalizeSection(cur)] {
				citingDepth = depth
			}
			continue
		}
		if citingDepth > 0 {
			continue
		}
		if cur == "" || !defines.MatchString(line) {
			continue
		}
		key := normalizeSection(cur)
		if claimed[key] || seen[key] {
			continue
		}
		// A section whose rows CITE rules — what each rule uses, the open decisions, the
		// navigation… — opens its rows with a code and catalogues none: declaring it under a
		// letter would read its citations as rules (reported from a project: every spec's
		// "Rule uses" was charged). The same sections the duplicates of this gate leave out.
		if citing[key] {
			continue
		}
		// Um título que É o próprio código (ex.: "### OCHIX-P01: Limite…") não é uma
		// seção-categoria; é o cabeçalho da regra. Não cobramos esses.
		if ruleCodeRE().MatchString(cur) {
			continue
		}
		// Idem para o cabeçalho de ENUMERADOR de Data State (`### \`campo\` — descrição`):
		// é a declaração de um campo, não uma categoria de regra.
		if strings.HasPrefix(strings.TrimSpace(cur), "`") {
			continue
		}
		seen[key] = true
		orphan = append(orphan, cur)
	}
	if len(orphan) == 0 {
		return ""
	}
	sort.Strings(orphan)
	return fmt.Sprintf("section(s) cataloguing rules with no letter declared in the vocabulary: %q. "+
		"Declare the section in `rule_types` (under the entry of the letter it uses) in anchors.yaml.",
		strings.Join(orphan, ", "))
}

func normalizeSection(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// tableRowRE: linha de corpo de tabela markdown (não o cabeçalho nem o
// separador). Duas barras bastam para ser célula; o separador é `| --- |`.
var tableRowRE = regexp.MustCompile(`^\s*\|[^|]*\|`)
var separadorTabelaRE = regexp.MustCompile(`^\s*\|[\s:|-]+\|?\s*$`)

// sectionsWithoutCode acha seção declarada `requires_code` que tem tabela preenchida e
// nenhum código de regra.
//
// Só olha TABELA: uma seção pode ter prosa explicativa sem catalogar nada. O que
// caracteriza catálogo é a linha de tabela — e é lá que o código deveria estar, na
// primeira célula, como as outras seções fazem.
func sectionsWithoutCode(content string, types []config.RuleType) string {
	exige := map[string]string{} // título normalizado → letra
	for _, rt := range types {
		for _, s := range rt.SectionsRequireCode {
			exige[normalizeSection(s)] = rt.Letter
		}
	}
	if len(exige) == 0 {
		return ""
	}

	lines := strings.Split(content, "\n")
	cur := ""
	linhas := 0
	temCodigo := false
	var achados []string
	fecha := func() {
		if cur == "" {
			return
		}
		if letra, ok := exige[normalizeSection(cur)]; ok && linhas > 0 && !temCodigo {
			achados = append(achados, fmt.Sprintf("%q (letra %s, %d linha(s))", cur, letra, linhas))
		}
		linhas, temCodigo = 0, false
	}
	for _, line := range lines {
		if m := specSectionRE.FindStringSubmatch(line); m != nil {
			fecha()
			cur = m[1]
			continue
		}
		if cur == "" {
			continue
		}
		if ruleCodeRE().MatchString(line) {
			temCodigo = true
		}
		if tableRowRE.MatchString(line) && !separadorTabelaRE.MatchString(line) &&
			!strings.Contains(strings.ToLower(line), "---") {
			linhas++
		}
	}
	fecha()

	if len(achados) == 0 {
		return ""
	}
	sort.Strings(achados)
	return fmt.Sprintf("%d section(s) the project declared as rule-cataloguing "+
		"(`sections_require_code`) are filled in WITHOUT a code: %s. Every row of those tables asserts "+
		"something verifiable, and without a code the scenario that proves it has nothing to cite — in practice, "+
		"it borrows another section's code and starts governing what is not its own. "+
		"Add a `Rule` column with the code, or drop the section from `sections_require_code` if it "+
		"merely enumerates values",
		len(achados), strings.Join(achados, "; "))
}
