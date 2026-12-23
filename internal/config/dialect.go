// @anchors
//   code: DLCNA
//   ref: DLCTI

package config

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

// Dialect é o LÉXICO da linguagem do projeto — a ponte entre um gate agnóstico e um
// código concreto.
//
// Por que existe: alguns gates confrontam uma verdade que vale em qualquer linguagem
// ("uma função que promete o conjunto não pode devolver a primeira página"), mas para
// enxergá-la precisam reconhecer uma FUNÇÃO EXPORTADA no arquivo. Isso é sintaxe, e
// sintaxe é do projeto, não do framework.
//
// Cravar o dialeto no gate tem um custo que já pagamos, medido: a primeira versão do
// `sibling-guard` exigia `export function` e ficou cega para 291 de 298 funções dos
// models do app de referência (97,6% são `export async function`). Um dialeto errado NÃO dá erro — dá
// silêncio, e o gate passa verde por não ver nada. Gate cego é pior que gate ausente,
// porque ocupa a linha do relatório com um ✓.
//
// Como o projeto declara, no anchors.yaml:
//
//	dialect:
//	  # family resolve tudo de uma vez para as linguagens conhecidas
//	  family: python
//	  # ou, para uma linguagem que o Anchors não conhece, declare os padrões:
//	  exported_func: '^\s*pub fn (\w+)'
//	  block_end: '^\}'
//
// `family` é atalho, não exclusividade: qualquer campo declarado explicitamente vence o
// que a família traz. E se nada for declarado, o gate que depende do dialeto se declara
// PENDENTE dizendo o que falta — nunca finge que verificou (QUALITY §7, o terceiro estado).
type Dialect struct {
	// Family resolve o léxico de uma linguagem conhecida de uma vez. Ver dialectFamilies.
	Family string `yaml:"family,omitempty"`
	// OptOut lista os campos que o projeto declara NÃO ter — e não pretende ter
	// (`opt_out: [collection_query]`). O gate que depende de um campo dispensado sai como
	// Skip silencioso em vez de Pending.
	//
	// Existe porque "não declarei ainda" e "não se aplica a mim" são estados diferentes com
	// o mesmo sintoma. Um projeto sem banco nenhum não tem `collection_query` para declarar,
	// e cobrar dele eternamente transforma o relatório em ruído que se aprende a ignorar —
	// o que apaga também os avisos que importam.
	//
	// O opt-out é EXPLÍCITO de propósito: some do relatório porque alguém decidiu, e a
	// decisão fica escrita no anchors.yaml onde a próxima pessoa a encontra. É o oposto de
	// desaparecer por omissão, que é o defeito que este campo consertaria se fosse default.
	OptOut []string `yaml:"opt_out,omitempty"`
	// ExportedFunc casa a declaração de uma função visível de fora do módulo. Deve ter ao
	// menos um grupo de captura com o NOME.
	ExportedFunc string `yaml:"exported_func,omitempty"`
	// ParamName casa o nome de um parâmetro na assinatura (um grupo de captura).
	ParamName string `yaml:"param_name,omitempty"`
	// Loop casa uma construção de repetição — o sinal de que um cursor está sendo drenado.
	Loop string `yaml:"loop,omitempty"`
	// CollectionQuery casa uma consulta que devolve MUITOS registros (o alvo do gate de
	// paginação). É a parte mais específica de stack: um projeto DynamoDB e um projeto SQL
	// não se parecem.
	CollectionQuery string `yaml:"collection_query,omitempty"`
	// Cursor casa o token de continuação do provedor de dados.
	Cursor string `yaml:"cursor,omitempty"`
	// SetPromise casa os PREFIXOS de nome que prometem o conjunto inteiro; SetSlice casa
	// os que declaram um recorte. São convenções de nomenclatura, e por isso o default
	// serve à maioria dos projetos em qualquer linguagem.
	SetPromise string `yaml:"set_promise,omitempty"`
	SetSlice   string `yaml:"set_slice,omitempty"`
	// HTTPStatus casa o STATUS HTTP que o código devolve, com um grupo de captura
	// para o número. É o léxico mais dependente de stack que existe: um handler
	// Lambda/API Gateway devolve `{ statusCode: 403 }`, um Go net/http chama
	// `w.WriteHeader(http.StatusForbidden)`, um Rails faz `render status: :forbidden`.
	// O gate `contract-status-declared` é agnóstico; este campo é o que o ensina a ler.
	HTTPStatus string `yaml:"http_status,omitempty"`
	// HTTPStatusDynamic casa a devolução de status por VARIÁVEL (`statusCode: s`),
	// o sinal de um helper que recebe o status por parâmetro. Com ele presente, o
	// gate para de afirmar que um status declarado é fantasma — os valores passados
	// ao helper podem incluí-lo por um caminho que a leitura textual não alcança.
	HTTPStatusDynamic string `yaml:"http_status_dynamic,omitempty"`
	// EnvRead casa a LEITURA de uma variável de ambiente no código, capturando o nome
	// (`os.Getenv("X")`, `process.env.X`, `System.getenv("X")`). O gate `env-declared` é
	// agnóstico; este campo é o que o ensina a ler. Um projeto com leitor próprio
	// (`config.get("X")`) declara o seu.
	EnvRead string `yaml:"env_read,omitempty"`
	// GherkinLanguage é o código de idioma do Gherkin (`en`, `pt`, `es`, `fr`…) — o que
	// vai na linha `# language:` e decide as palavras-chave da feature. Default `en`, o
	// idioma nativo do Gherkin: cravar um idioma específico obrigaria todo projeto a
	// escrever feature na língua de quem fez o framework.
	GherkinLanguage string `yaml:"gherkin_language,omitempty"`
	// GuardPatterns lista padrões adicionais ou customizados que caracterizam uma
	// guarda de parâmetro no sibling-guard. Use `{{param}}` onde o nome do parâmetro deve casar.
	GuardPatterns []string `yaml:"guard_patterns,omitempty"`
	// Imports are the import statements of this project's files, each pattern capturing the
	// imported path in its `path` group; the match is the statement, the line of `path` is
	// where its `@dep:` goes. A statement may span lines — the pattern says how. The chain
	// gates (dep-declared, dep-honored, used-by-declared) read imports only through them: the
	// core knows no syntax of an import.
	Imports Patterns `yaml:"imports,omitempty"`
	// ImportNames are what an import statement brings, read on the statement's text: a
	// `name` group per name brought, or a `default` group for the module's default.
	ImportNames Patterns `yaml:"import_names,omitempty"`
	// Declarations are what a line of a file declares for others to import, read below a
	// `@used-by:` flag and by its fixer: a `name` group per name, or a `default` group for the
	// module's default. A region (`within`/`each`) is a list: its names need the flag to
	// say which one it speaks of.
	Declarations Patterns `yaml:"declarations,omitempty"`
	// TypeImportPattern recognises an import statement that brings types only — nothing of
	// the imported file runs with the importer —, read on the statement's text. The
	// dependency fixer flags such an import `@dep[type]:`.
	TypeImportPattern string `yaml:"type_import_pattern,omitempty"`
	// HandlePatterns recognise a path that HANDLES a failure instead of letting it escape.
	//
	// It is NOT "find the catch". Nailing `catch` would nail the syntax of one family of
	// languages, and handling takes many shapes that look nothing alike:
	//
	//	if (x == null) { return refuse() }        handles
	//	try { ... } catch (e) { ... }             handles
	//	match result { Err(e) => ... }            handles
	//	if err != nil { return fmt.Errorf(...) }  handles
	//
	// What they have in common is not the shape, it is the EFFECT: the failure becomes part
	// of the flow and the application carries on — which is what makes it resilient. So the
	// patterns come from the project, like the guard ones: whoever knows the shape in the
	// local dialect is whoever writes in it.
	HandlePatterns []string `yaml:"handle_patterns,omitempty"`
	// LogPatterns recognise the RECORDING of the occurrence.
	//
	// It is the piece that sustains everything else, and the one nobody charges: a handling
	// path that swallows the failure without recording anything is the perfect silence —
	// the failure happens, nothing knows, and no tool downstream has anything to read.
	LogPatterns []string `yaml:"log_patterns,omitempty"`
	// FalliblePatterns are the calls that CAN FAIL — a query, a fetch, a read from a
	// device —, each with what counts as handling it and how many lines after the call
	// the handling may stand. A unit whose code makes one is a unit that can fail, whether
	// or not anybody wrote it down: the failure gates ask its spec for the failure, and
	// each call for its handling.
	FalliblePatterns []FalliblePattern `yaml:"fallible_patterns,omitempty"`
	// SignatureEnd matches where a function's signature ends after its exported_func match —
	// the `{` of the brace languages, Python's `:` —: the parameters are read up to it.
	// Empty: the signature is what exported_func matched.
	SignatureEnd string `yaml:"signature_end,omitempty"`
	// Limits recognise a limit on a query in the code (pagination-honored): each pattern
	// captures the limit's `name` and its `value` (a literal: hidden from the caller) or its
	// `param` (an identifier: the caller's contract when it is a parameter of the function);
	// a pattern with a `type` group reads a type annotation, which is no limit passed.
	Limits Patterns `yaml:"limits,omitempty"`
	// StatementEnd matches a line of code (comments blanked) that ends a statement: the
	// failure gates climb from a call to its statement's first line until one (`;`, `}`, `)`
	// in the ts example). Empty: a statement is the call's line.
	StatementEnd string `yaml:"statement_end,omitempty"`
	// Comments say how the project's files write a comment, by glob (see Comments): the
	// header, the chain's flags and the evidence are read through them, and a file no entry
	// covers has none — the gates that need its comments say so.
	Comments []Comments `yaml:"comments,omitempty"`
	// TestHandles say how this project's code exposes a test handle, and how its flows query
	// one — the patterns the handle gates read (testid-consistent, testid-queried-exists,
	// identity-consistent). The core knows no syntax of its own: with none declared, those
	// gates measure nothing. FamilyTestHandles gives a family's example to start from.
	TestHandles *TestHandles `yaml:"test_handles,omitempty"`
	// ImportResolve says how an import's path becomes a file of the project: the
	// extensions and index files tried, and the aliases the project's build maps. The
	// dependency gates resolve each real import with it, to confront it with its `@dep:`.
	ImportResolve *ImportResolve `yaml:"import_resolve,omitempty"`
	// NavigationCall recognises a navigation call and captures its destination — the route
	// name — in the group `route`. The navigation gates confront each call with its
	// `@navigates:` flag.
	NavigationCall string `yaml:"navigation_call,omitempty"`
	// Tests says how the project's tests are written, so the gates that read a test's
	// title (feature-test-match, test-traceable, scenario-coverage) can find it. It is the
	// project's knowledge, not the engine's: the test library decides how a test opens.
	// Either a fixed `pattern` (the call that opens a test, up to its parenthesis; the
	// title is the string literal after it) or a `script` the project provides, which
	// prints the tests under the contract of the `testlist` package. Never both.
	Tests *TestsSource `yaml:"tests,omitempty"`
	// Definition recognises a name the code DEFINES — a function, a type, a class — with
	// the name in a capture group (the first non-empty one). `test-exercises-unit` reads it
	// on both sides: the names a unit defines are what its test must reach, and the same
	// name defined again in the test is the unit copied instead of exercised. Which lines
	// define a name is the language's, so it comes from the family or from the project.
	Definition string `yaml:"definition,omitempty"`
	// GenericBasenames are the file names that are a role in their folder and not the unit —
	// `handler`, `index` —: a code generated for such a file is made from its folder's name
	// (functions/manage-metadata/handler.ts → manage-metadata). Compared ignoring case.
	GenericBasenames []string `yaml:"generic_basenames,omitempty"`
}

// TestsSource is how the project's tests are read: a fixed pattern or a script.
type TestsSource struct {
	Pattern string `yaml:"pattern,omitempty"`
	Script  string `yaml:"script,omitempty"`
	// Assertion recognises an assertion inside a test's body, for `test-has-assertion`:
	// the test library's own (`expect(`, `t.Errorf`) and the project's helpers that assert.
	// A test with none passes whatever the code does.
	Assertion string `yaml:"assertion,omitempty"`
	// BlockOpen matches a line that leaves a block open at its end (`{`, `(`, `[`, Ruby's
	// `do`), BlockClose a line that starts by closing one: a test's body is read by them and
	// by its indentation. Empty: by its indentation alone.
	BlockOpen  string `yaml:"block_open,omitempty"`
	BlockClose string `yaml:"block_close,omitempty"`
	// EmptyBody matches a test opened and closed with nothing inside (`{}`): with labels, the
	// block around it stands for its body.
	EmptyBody string `yaml:"empty_body,omitempty"`
	// Placeholder matches a placeholder of a table-driven test's title (Jest's `%s`, `$name`,
	// `${name}`): not a word of the title.
	Placeholder string `yaml:"placeholder,omitempty"`
	// CaseTemplate is the frame of one new test case in this project's library, written by
	// `anchors rule add` at the end of the unit's test file: `{{code}}` is the new rule's
	// code, `{{title}}` its text, `{{ident}}` the code with its dash dropped (for a name a
	// language wants as an identifier). Anchors writes no language's syntax: without it, the
	// rule and its scenario are written and the test is left to write, said.
	CaseTemplate string `yaml:"case_template,omitempty"`
}

// GherkinKeywords são as palavras-chave da feature no idioma do projeto. Só os idiomas
// que o Gherkin oficialmente suporta entram aqui — não é uma tradução nossa, é a mesma
// tabela que Cucumber/Behave/SpecFlow usam.
type GherkinKeywords struct {
	Feature, Scenario, Outline, Given, When, Then, Examples string
	// ScenarioSynonyms are the other ways the official Gherkin table lets a scenario open
	// in this language — `Example:` in English, `Exemplo:` and the unaccented `Cenario:`
	// in Portuguese. They are READ, never written: the scaffold keeps using `Scenario`.
	//
	// Without them a reader goes blind on valid features. Measured when `non-empty` began
	// counting scenarios: a feature written with `Rule:` + `Example:` (standard Gherkin 6)
	// failed a BLOCKING gate as "feature with no scenario".
	ScenarioSynonyms []string
}

var gherkinByLang = map[string]GherkinKeywords{
	"en":    {"Feature", "Scenario", "Scenario Outline", "Given", "When", "Then", "Examples", []string{"Example", "Scenario Template"}},
	"pt":    {"Funcionalidade", "Cenário", "Esquema do Cenário", "Dado", "Quando", "Então", "Exemplos", []string{"Cenario", "Exemplo", "Esquema do Cenario"}},
	"es":    {"Característica", "Escenario", "Esquema del escenario", "Dado", "Cuando", "Entonces", "Ejemplos", []string{"Ejemplo"}},
	"fr":    {"Fonctionnalité", "Scénario", "Plan du scénario", "Soit", "Quand", "Alors", "Exemples", []string{"Exemple"}},
	"de":    {"Funktionalität", "Szenario", "Szenariogrundriss", "Angenommen", "Wenn", "Dann", "Beispiele", []string{"Beispiel"}},
	"it":    {"Funzionalità", "Scenario", "Schema dello scenario", "Dato", "Quando", "Allora", "Esempi", []string{"Esempio"}},
	"nl":    {"Functionaliteit", "Scenario", "Abstract Scenario", "Gegeven", "Als", "Dan", "Voorbeelden", []string{"Voorbeeld"}},
	"ru":    {"Функция", "Сценарий", "Структура сценария", "Дано", "Когда", "Тогда", "Примеры", []string{"Пример"}},
	"ja":    {"機能", "シナリオ", "シナリオテンプレート", "前提", "もし", "ならば", "例", nil},
	"zh-CN": {"功能", "场景", "场景大纲", "假如", "当", "那么", "例子", []string{"剧本"}},
}

// GherkinScenarioAlternatives são TODAS as formas de abrir um cenário, em todos os
// idiomas da tabela — inclusive as de Esquema/Outline. Serve a quem LÊ features: um
// parser precisa reconhecer o que qualquer projeto escreveu, não só o idioma de um.
//
// Por que a lista completa, e não o idioma configurado: um parser que só reconhecesse o
// idioma declarado ficaria cego num repositório com features herdadas noutro idioma — e
// ficar cego aqui significa reportar VERDE sobre cenários que não se enxerga. Aconteceu:
// `Esquema do Cenário` (a forma de Scenario Outline em português) não era reconhecida, e
// 108 cenários de um projeto real eram invisíveis para um gate BLOQUEANTE.
func GherkinScenarioAlternatives() []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, kw := range gherkinByLang {
		// o Esquema ANTES do Cenário: em vários idiomas o esquema CONTÉM a palavra
		// "cenário" (`Esquema do Cenário`), então a alternativa mais longa precisa ser
		// tentada primeiro — senão casa o prefixo e perde o resto.
		add(kw.Outline)
		add(kw.Scenario)
		for _, syn := range kw.ScenarioSynonyms {
			add(syn)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j]) // mais longo primeiro
		}
		return out[i] < out[j]
	})
	return out
}

// GherkinThenAlternatives são todas as formas do passo de RESULTADO, em todos os idiomas
// da tabela. Quem LÊ features precisa reconhecer o que qualquer projeto escreveu — ficar
// cego num idioma herdado significaria reportar verde sobre o que não se enxerga.
func GherkinThenAlternatives() []string {
	seen := map[string]bool{}
	var out []string
	for _, kw := range gherkinByLang {
		if kw.Then != "" && !seen[kw.Then] {
			seen[kw.Then] = true
			out = append(out, kw.Then)
		}
	}
	sort.Strings(out)
	return out
}

// GherkinExamplesAlternatives are every way to open an outline's examples table, in every
// language of the table, sorted. A reader must recognise what any project wrote.
func GherkinExamplesAlternatives() []string {
	seen := map[string]bool{}
	var out []string
	for _, kw := range gherkinByLang {
		if kw.Examples != "" && !seen[kw.Examples] {
			seen[kw.Examples] = true
			out = append(out, kw.Examples)
		}
	}
	sort.Strings(out)
	return out
}

// GherkinFor devolve as palavras-chave do idioma configurado (ou `en`).
//
// The lookup ignores case and answers the table's own spelling of the code. It used to
// lower-case the declaration and look that up, so `zh-CN` (a key with capitals) was never
// reached: a project that declared it got English keywords.
func (d Dialect) GherkinFor() (string, GherkinKeywords) {
	lang := d.GherkinLanguage
	if lang == "" {
		lang = "en"
	}
	for code, kw := range gherkinByLang {
		if strings.EqualFold(code, lang) {
			return code, kw
		}
	}
	// Idioma que o Gherkin suporta mas não temos na tabela: preserva a declaração do
	// projeto na linha `# language:` (o parser dele resolve) e usa o inglês no esqueleto,
	// em vez de traduzir por conta própria.
	return lang, gherkinByLang["en"]
}

// DialectFor devolve o dialeto EFETIVO: a família (se declarada) com os campos
// explícitos do projeto por cima, e os defaults de nomenclatura no piso.
//
// Beside `dialects:` it is the project's fields alone — every lexicon is a layer's, read with
// DialectAt —, or the one dialect `dialects:` declares.
func (c *Config) DialectFor() Dialect {
	if c != nil && len(c.Dialects) > 0 {
		if len(c.Dialects) == 1 {
			return c.lexicon(c.DialectNames()[0])
		}
		return c.projectDialect()
	}
	var d Dialect
	if c != nil && c.Dialect != nil {
		d = *c.Dialect
	}
	// Nothing comes from the family: what a language looks like is the project's to declare.
	// The family's lexicon is an example — FamilyLexicon —,
	// written by `anchors init` and `anchors migrate`, and offered by the doctor.
	return d
}

// IsGenericBasename says whether a file's name is one the project calls generic — a role in
// its folder, the folder being the unit (`dialect.generic_basenames`, compared ignoring case).
func (d Dialect) IsGenericBasename(name string) bool {
	for _, g := range d.GenericBasenames {
		if strings.EqualFold(g, name) {
			return true
		}
	}
	return false
}

// Compile compila um padrão do dialeto, devolvendo nil se vazio ou inválido — quem chama
// trata nil como "o projeto não declarou este padrão" e responde Pendente.
func (d Dialect) Compile(pattern string) *regexp.Regexp {
	if pattern == "" {
		return nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	return re
}

// WaivedField diz se o projeto declarou opt-out para um campo do dialeto.
//
// A comparação é sobre o NOME YAML do campo (`collection_query`), não o do Go: quem escreve
// o opt-out está lendo o anchors.yaml, e pedir a tradução mental para `CollectionQuery`
// convidaria ao erro silencioso — um nome que não casa nada é opt-out que não vale, e o
// gate seguiria pendente sem explicar por quê.
func (d Dialect) WaivedField(campoYAML string) bool {
	for _, c := range d.OptOut {
		if strings.EqualFold(strings.TrimSpace(c), campoYAML) {
			return true
		}
	}
	return false
}

// EnvReadPattern is how this project's code reads an environment variable: its own
// `env_read`, or "" — no family's is read by itself, nor every family's together.
func (d Dialect) EnvReadPattern() string { return d.EnvRead }

// FalliblePattern is a call that can fail, and what handles it (see FalliblePatterns). The
// families know their own (React Query, SWR, fetch and axios for `ts`; HTTP and SQL for
// `go`; `requests` for `python`) — see FamilyFalliblePatterns.
type FalliblePattern struct {
	// Call recognises the call that can fail (a regular expression). Its `name` group, when
	// it has one — `\b(?P<name>apiCall)(?:<[^()]*>)?\(` —, is the name a failure cites the
	// call by: the pattern knows its language, and the core reads no syntax of its own. Its
	// `propagates` group, when it takes part in the match —
	// `(?P<propagates>\breturn\s+)?\bhttp\.(?P<name>Get)\(` —, says the call's result is the
	// unit's own, so its failure is the caller's to handle.
	Call string `yaml:"call"`
	// Handled recognises its handling — the error read, a catch, an error callback.
	Handled string `yaml:"handled,omitempty"`
	// Window is how many lines after the call the handling may stand; 0 is the default.
	Window int `yaml:"window,omitempty"`
}

// DefaultFallibleWindow is the window when a pattern declares none: a destructuring and
// the early returns of a component fit in it, the next component does not.
const DefaultFallibleWindow = 25

// TestHandles are the patterns that find test handles in code and in flows (see
// Dialect.TestHandles). Each pattern names what it captures in a group:
//
//   - `testid`: a handle, whole — `testID=":abcd-save"`.
//   - `prefix`: the head of a family of handles the rest of which is runtime data — a
//     template, a helper composing `${base}-${option}` —; it reads as `head-*`. A value one
//     pattern captures as a prefix is not also a whole handle by another.
//   - `suffix` (Mentioned only): a segment composed onto a head that comes from outside the
//     file — `${testID}-row`; it reads as `*-row-*`.
type TestHandles struct {
	// Exposed: where the code exposes a handle. What these find is what a unit owns — the
	// handles its spec declares, the acronyms its identity is confronted by.
	Exposed Patterns `yaml:"exposed,omitempty"`
	// Mentioned: what else in the code makes a handle exist without exposing it at the
	// attribute — a fallback, a table of handles, a suffix composed in a child. Only
	// testid-queried-exists reads it, to know a queried handle exists somewhere.
	Mentioned Patterns `yaml:"mentioned,omitempty"`
	// Queried: how an end-to-end flow queries a handle — testid-queried-exists reads it.
	Queried Patterns `yaml:"queried,omitempty"`
}

// validate says which pattern is wrong (see Pattern.Validate).
func (th *TestHandles) validate() error {
	for _, l := range []struct {
		field    string
		patterns Patterns
		groups   []string
	}{
		{"exposed", th.Exposed, []string{"testid", "prefix", "suffix"}},
		{"mentioned", th.Mentioned, []string{"testid", "prefix", "suffix"}},
		{"queried", th.Queried, []string{"testid", "prefix"}},
	} {
		if err := l.patterns.Validate("dialect.test_handles."+l.field, l.groups); err != nil {
			return err
		}
	}
	return nil
}

// ImportResolve is how an import's path becomes a file (see Dialect.ImportResolve).
type ImportResolve struct {
	// Extensions are tried in order after the path: `.ts`, `.tsx`, `/index.ts`.
	Extensions []string `yaml:"extensions,omitempty"`
	// Aliases map a path prefix to a directory of the project: `"@/": "apps/mobile/src/"`.
	Aliases map[string]string `yaml:"aliases,omitempty"`
	// ByName: the import pattern captures a module NAME, not a path, wherever it stands on a
	// line — a qualified reference in the middle of the code (OCaml's `Eval.apply`), with no
	// import line to carry a flag. The name resolves to the project's code file named after
	// it (NameCase, Extensions), and the file's `@dep:` flags are its own, one per module it
	// uses, on lines of their own below the header.
	ByName bool `yaml:"by_name,omitempty"`
	// NameCase is how a module name becomes a file name: `lower_first` (`Js_pilha` →
	// `js_pilha`), `lower`, or empty for the name as written.
	NameCase string `yaml:"name_case,omitempty"`
	// Separator is what separates the directories of an import path when it is not `/`:
	// Python's `.` (`app.core.money`). Leading separators climb from the importer — `.x` is
	// beside it, `..x` one directory up.
	Separator string `yaml:"separator,omitempty"`
	// Scoped are aliases that hold only for the importers a glob matches — each workspace's
	// own `paths`, `@/` meaning `apps/mobile/` in one app and `apps/site/src/` in
	// another. An importer's scoped aliases win over Aliases for the same prefix.
	Scoped []ScopedAliases `yaml:"scoped,omitempty"`
}

// ScopedAliases are aliases for the importers its glob matches (see ImportResolve.Scoped).
type ScopedAliases struct {
	Files   string            `yaml:"files" path:"glob"`
	Aliases map[string]string `yaml:"aliases"`
}

// AliasesFor are the aliases an import of the file at rel resolves through: Aliases, with
// those of every scoped entry whose glob matches rel over them — the first entry wins a
// prefix two entries declare.
func (r *ImportResolve) AliasesFor(rel string) map[string]string {
	if r == nil {
		return nil
	}
	if len(r.Scoped) == 0 {
		return r.Aliases
	}
	out := map[string]string{}
	for k, v := range r.Aliases {
		out[k] = v
	}
	rel = strings.TrimPrefix(path.Clean(strings.ReplaceAll(rel, "\\", "/")), "./")
	for i := len(r.Scoped) - 1; i >= 0; i-- {
		if (&Comments{Files: r.Scoped[i].Files}).matches(rel) {
			for k, v := range r.Scoped[i].Aliases {
				out[k] = v
			}
		}
	}
	return out
}
