// @anchors
//   code: OLAPL
//   ref: LDLXC

// Package oldlexicon is what the binary before format 8 knew of each language: the lexicon
// it filled every empty dialect field from, the chain patterns, the test handles, the shapes
// of a route and of a mock. Anchors reads only what a project declares; this table is kept
// for one use alone — `anchors migrate` crossing format 8 writes, once, what the old binary
// applied, so the upgrade changes no verdict — and as the fixtures of the tests.
package oldlexicon

import (
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// dialectFamilies traz o léxico das famílias sintáticas comuns. Não é uma lista fechada:
// é o atalho para quem está numa delas. Fora delas, declare os campos.
//
// A regra de inclusão aqui é a mesma dos formatos ingeridos (JUnit, lcov, Mutation
// Testing Elements): entra o que é amplamente difundido, não o que um vendor específico
// usa. Nomes de VENDOR (QueryCommand, do SDK da AWS) ficam fora — vêm de
// `collection_query`, declarado pelo projeto.
var dialectFamilies = map[string]config.Dialect{
	// C-like com `export`: TS, JS. Cobre `export async function`, `export const f = (…)`,
	// e os métodos exportados por classe.
	"ts": {
		// What can fail in a TS app and what handles it: React Query (the hooks and the
		// mutation), SWR, fetch and axios. A project with its own data hooks adds them, or
		// declares `fallible_patterns: []` to turn these off.
		FalliblePatterns: []config.FalliblePattern{
			// Each names the function a failure cites in its `name` group, takes a type
			// argument (`useQuery<Budget>(`): the generic call is the common one in TS, and
			// says in its `propagates` group that a call `return`ed or an arrow's body, with or
			// without `await`, hands its failure to the caller.
			{Call: `(?P<propagates>(?:\breturn|=>)\s*(?:await\s+)?)?\b(?P<name>use(?:Query|SuspenseQuery|InfiniteQuery|SuspenseInfiniteQuery|Queries|Mutation))(?:<[^()]*>)?\(`,
				Handled: `\bisError\b|\berror\b|\bonError\b|\bthrowOnError\b|\bstatus\b|\bcatch\b`},
			{Call: `(?P<propagates>(?:\breturn|=>)\s*(?:await\s+)?)?\b(?P<name>useSWR(?:Infinite|Immutable|Mutation)?)(?:<[^()]*>)?\(`, Handled: `\berror\b|\bonError\b`},
			{Call: `(?P<propagates>(?:\breturn|=>)\s*(?:await\s+)?)?\b(?P<name>fetch)\(`, Handled: `\.catch\(|\bcatch\b|\.ok\b|\bthrow\b`},
			{Call: `(?P<propagates>(?:\breturn|=>)\s*(?:await\s+)?)?\b(?P<name>axios)(?:\.\w+)?(?:<[^()]*>)?\(`, Handled: `\.catch\(|\bcatch\b`},
		},
		EnvRead:      "process\\.env\\.([A-Za-z_][A-Za-z0-9_]*)|process\\.env\\[\\s*['\"`]([A-Za-z_][A-Za-z0-9_]*)['\"`]\\s*\\]|import\\.meta\\.env\\.([A-Za-z_][A-Za-z0-9_]*)",
		ExportedFunc: `(?m)^export\s+(?:async\s+)?function\s+(\w+)\s*\(|^export\s+const\s+(\w+)\s*=\s*(?:async\s+)?[\(<]`,
		// `(?:[(,]|^)` ancora no abre-parêntese ou na vírgula — os parâmetros podem estar
		// todos na MESMA linha (`(userId: string, limit: number)`), então ancorar só em
		// início de linha perderia todos menos o primeiro.
		ParamName: `(?:[(,]|^)\s*(\w+)\s*[:)]`,
		Loop:      `\b(do|while|for|forEach)\b`,
		Cursor:    `(?i)(nextToken|continuationToken|nextCursor|nextPageToken|hasNextPage|offset)`,
		// Envelope do API Gateway/Lambda (`statusCode: 403`) e helpers de resposta
		// que recebem o status como 1º argumento (`jsonResponse(409, …)`, `fail(400)`).
		HTTPStatus:        `statusCode:\s*(\d{3})|\b[A-Za-z_$][\w$]*\(\s*(\d{3})\s*[,)]`,
		HTTPStatusDynamic: `statusCode:\s*[A-Za-z_$]`,
		HandlePatterns: []string{
			// `catch (e) {` and `catch {`: the binding is optional since ES2019, and a
			// handler without it was invisible (reported from the reference app).
			`\bcatch\s*[({]`,
			`\.catch\(`,
			`if\s*\([^)]*(?:==|===)\s*null`,
			`if\s*\(\s*!`,
			`\bthrow\s+new\b`,
		},
		LogPatterns: []string{
			`\b(?:logger|log|console)\s*\.\s*(?:error|warn|fatal|exception)\b`,
			`\bcaptureException\b`,
		},
		// Jest, Vitest and Mocha: `it`/`test`/`describe`, also modified by `.only`,
		// `.skip`, or `.each(table)` with the table's parentheses nested one level.
		// A test opens with `it`, `test` or `describe` — also `.only`, `.skip` or
		// `.each(table)`, the table maybe typed (`.each<Kind>(table)`) —, its title quoted by
		// `'`, `"` or a backtick. The type was not read, and a typed table's rows read as
		// never run (reported from a project).
		Tests: &config.TestsSource{Pattern: `\b(?:it|test|describe)(?:\.each\s*(?:<(?:[^<>()]|<[^<>()]*>)*>\s*)?\((?:[^()]|\([^()]*\))*\)|\.only|\.skip)?\s*\(\s*(?:'(?P<title>(?:[^'\\\n]|\\.)*)'|"(?P<title2>(?:[^"\\\n]|\\.)*)"|` + "`(?P<title3>[^`]*)`)",
			BlockOpen: `[{(\[]\s*$`, BlockClose: `^\s*[}\])]`, EmptyBody: `\{\s*\}`,
			Placeholder: `%[#a-zA-Z%]|\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_.]*`,
			Assertion:   `\bexpect(?:\.\w+)?\s*\(|\bassert(?:\.\w+)?\s*\(`},
		// Functions, classes, and constants bound to an arrow function, at any depth.
		Definition: `(?m)^\s*(?:export\s+(?:default\s+)?)?(?:async\s+)?(?:function\*?\s+(\w+)|class\s+(\w+)|(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s*)?(?:\([^)]*\)|\w+)\s*=>)`,
	},
	"go": {
		// What can fail in Go and what handles it: an HTTP request and a database call, both
		// answered by reading their error.
		FalliblePatterns: []config.FalliblePattern{
			// Each names the function a failure cites in its `name` group.
			{Call: `(?P<propagates>\breturn\s+)?\bhttp\.(?P<name>Get|Post|Head|PostForm)\(`, Handled: `\berr\s*!=\s*nil|\berrors\.`},
			{Call: `\.(?P<name>Do)\(`, Handled: `\berr\s*!=\s*nil|\berrors\.`},
			{Call: `\.(?P<name>(?:Query|QueryRow|Exec)(?:Context)?)\(`, Handled: `\berr\s*!=\s*nil|\.Err\(\)|\berrors\.`},
		},
		EnvRead: "os\\.(?:Getenv|LookupEnv)\\(\\s*\"([A-Za-z_][A-Za-z0-9_]*)\"\\s*\\)",
		// Em Go a exportação é a MAIÚSCULA inicial — não uma palavra-chave.
		ExportedFunc: `(?m)^func\s+(?:\([^)]*\)\s+)?([A-Z]\w*)\s*\(`,
		ParamName:    `(\w+)\s+\*?\w`,
		Loop:         `\bfor\b`,
		Cursor:       `(?i)(nextToken|continuationToken|nextPageToken|cursor|offset)`,
		// net/http: `w.WriteHeader(403)` ou a constante nomeada; e o httptest/gin
		// `c.JSON(409, …)`. A constante vira número pelo mapa do gate.
		HTTPStatus:        `WriteHeader\(\s*(\d{3})\s*\)|\bJSON\(\s*(\d{3})\s*,|http\.Status(\w+)`,
		HTTPStatusDynamic: `WriteHeader\(\s*[a-z]`,
		HandlePatterns: []string{
			// Both shapes: `if err != nil` and `if err := f(); err != nil`. The second is
			// the commoner one in Go (986 of them in Anchors itself) and the first pattern
			// alone missed it, so the handling it does was invisible to the failure gates.
			`\bif\b[^\n{]*\berr\s*!=\s*nil`,
			`\brecover\(\)`,
			`==\s*nil\s*\{`,
			`\berrors\.(?:Is|As)\(`,
			// An error held in a FIELD, not a variable: GORM's `if result.Error != nil`.
			// The `err` word above never saw it, and a repository that handled every
			// failure of its queries failed `failure-handled` (reported from a project).
			`\.Error\s*!=\s*nil`,
			// A sentinel error returned: `return ErrNotFound`, `return nil, ErrX`. The
			// failure becomes a value the caller decides on — handled here.
			`\breturn\b[^\n]*\bErr[A-Z]\w*`,
		},
		LogPatterns: []string{
			`\b(?:log|logger|slog)\.(?:Error|Warn|Fatal|Printf|Print)\b`,
			`\bfmt\.Errorf\(`,
			// Propagating is recording in Go, like `fmt.Errorf`: the error goes up to whoever
			// logs it. Two shapes the patterns above missed — the error field returned
			// (`return nil, result.Error`, never `e.Error()`, which turns it into text) and
			// the sentinel returned.
			`\breturn\b[^\n]*\.Error\s*(?:$|[,;)}])`,
			`\breturn\b[^\n]*\bErr[A-Z]\w*`,
		},
		// The standard library: a test names its cases with `t.Run("title", …)`.
		Tests: &config.TestsSource{Pattern: `\bt\.Run\(\s*(?:"(?P<title>(?:[^"\\\n]|\\.)*)"|` + "`(?P<title2>[^`]*)`)",
			Assertion: `\bt\.(?:Error|Errorf|Fatal|Fatalf|Fail|FailNow)\b`,
			BlockOpen: `[{(\[]\s*$`, BlockClose: `^\s*[}\])]`, EmptyBody: `\{\s*\}`},
		// Functions, methods and types, at the top level.
		// A method is named WITH its receiver's type (the `owner` group): a test's fake that
		// implements an interface defines `fakePinger.Ping`, and the unit's `GormPinger.Ping`
		// is another definition — the same bare name read them as a copy.
		Definition: `(?m)^(?:func\s+\(\s*(?:\w+\s+)?\*?(?P<owner>\w+)(?:\[[^\]]*\])?\s*\)\s+(\w+)|func\s+(\w+)|type\s+(\w+))`,
	},
	"python": {
		// What can fail in Python and what handles it: an HTTP request through `requests`.
		FalliblePatterns: []config.FalliblePattern{
			{Call: `(?P<propagates>\breturn\s+)?\brequests\.(?P<name>get|post|put|patch|delete|head|request)\(`, Handled: `\bexcept\b|raise_for_status|status_code`},
		},
		EnvRead: "os\\.(?:getenv|environ\\.get)\\(\\s*['\"]([A-Za-z_]\\w*)['\"]|os\\.environ\\[\\s*['\"]([A-Za-z_]\\w*)['\"]\\s*\\]",
		// Sem palavra-chave de exportação: convenção é o underscore inicial marcar o
		// privado, então "exportada" = def no nível do módulo sem `_`.
		ExportedFunc: `(?m)^(?:async\s+)?def\s+([a-zA-Z]\w*)\s*\(`,
		Definition:   `(?m)^\s*(?:async\s+)?def\s+(\w+)|^\s*class\s+(\w+)`,
		ParamName:    `(\w+)\s*[:=,)]`,
		Loop:         `\b(for|while)\b`,
		Cursor:       `(?i)(next_token|continuation_token|next_cursor|next_page_token|offset)`,
	},
	"java": {
		EnvRead:      "System\\.getenv\\(\\s*\"([A-Za-z_]\\w*)\"\\s*\\)",
		ExportedFunc: `(?m)^\s*public\s+(?:static\s+)?(?:async\s+)?[\w<>\[\],\s]+\s+(\w+)\s*\(`,
		ParamName:    `\w[\w<>\[\]]*\s+(\w+)\s*[,)]`,
		Loop:         `\b(do|while|for)\b`,
		Cursor:       `(?i)(nextToken|continuationToken|nextPageToken|pageable)`,
	},
	"rust": {
		EnvRead:      "env::var(?:_os)?\\(\\s*\"([A-Za-z_]\\w*)\"\\s*\\)",
		ExportedFunc: `(?m)^\s*pub\s+(?:async\s+)?fn\s+(\w+)\s*[\(<]`,
		ParamName:    `(\w+)\s*:`,
		Loop:         `\b(for|while|loop)\b`,
		Cursor:       `(?i)(next_token|continuation_token|next_cursor|offset)`,
	},
	"ruby": {
		EnvRead:      "ENV\\[\\s*['\"]([A-Za-z_]\\w*)['\"]\\s*\\]|ENV\\.fetch\\(\\s*['\"]([A-Za-z_]\\w*)['\"]",
		ExportedFunc: `(?m)^\s*def\s+([a-z]\w*)`,
		ParamName:    `(\w+)\s*[:,)]`,
		Loop:         `\b(each|while|until|for|loop)\b`,
		Cursor:       `(?i)(next_token|continuation_token|next_cursor|offset)`,
	},
	"php": {
		EnvRead:      "getenv\\(\\s*['\"]([A-Za-z_]\\w*)['\"]\\s*\\)|\\$_ENV\\[\\s*['\"]([A-Za-z_]\\w*)['\"]\\s*\\]",
		ExportedFunc: `(?m)^\s*(?:public\s+)?function\s+(\w+)\s*\(`,
		ParamName:    `\$(\w+)`,
		Loop:         `\b(do|while|for|foreach)\b`,
		Cursor:       `(?i)(nextToken|continuationToken|nextCursor|offset)`,
	},
	"csharp": {
		EnvRead:      "Environment\\.GetEnvironmentVariable\\(\\s*\"([A-Za-z_]\\w*)\"\\s*\\)",
		ExportedFunc: `(?m)^\s*public\s+(?:static\s+)?(?:async\s+)?[\w<>\[\],\s]+\s+(\w+)\s*\(`,
		ParamName:    `\w[\w<>\[\]]*\s+(\w+)\s*[,)]`,
		Loop:         `\b(do|while|for|foreach)\b`,
		Cursor:       `(?i)(nextToken|continuationToken|nextPageToken)`,
	},
	// OCaml: a top-level `let` is visible from outside the module unless an `.mli` hides
	// it; `open M` is the import line (reported from a project, where these
	// patterns were first declared by hand).
	"ocaml": {
		EnvRead:      "Sys\\.getenv(?:_opt)?\\s+\"([A-Za-z_][A-Za-z0-9_]*)\"",
		ExportedFunc: `(?m)^let\s+(?:rec\s+)?([a-z_][A-Za-z0-9_']*)`,
		Loop:         `\b(for|while)\b`,
	},
	"kotlin": {
		EnvRead:      "System\\.getenv\\(\\s*\"([A-Za-z_]\\w*)\"\\s*\\)",
		ExportedFunc: `(?m)^\s*(?:public\s+)?(?:suspend\s+)?fun\s+(\w+)\s*[\(<]`,
		ParamName:    `(\w+)\s*:`,
		Loop:         `\b(do|while|for|forEach)\b`,
		Cursor:       `(?i)(nextToken|continuationToken|nextPageToken)`,
	},
}

// Estes dois defaults NÃO são de linguagem — são convenções de NOMENCLATURA, difundidas o
// bastante para servirem de piso em qualquer stack (`listUsers`, `list_users`,
// `GetAllItems`). O projeto sobrepõe se o vocabulário dele for outro (outro idioma, por
// exemplo: `listar`, `buscarTodos`).
const (
	// O verbo de conjunto pode vir DEPOIS de um prefixo de provedor: `cognitoListDevices`,
	// `s3ListObjects`, `dynamo_query_all` prometem o conjunto tanto quanto `listDevices`.
	// Só o `^` deixava o prefixo ESCONDER a promessa — medido no caso que originou a regra
	// do cursor descartado: `cognitoListDevices` jogava fora o PaginationToken e o gate nem
	// olhava, porque o nome não casava.
	//
	// O verbo tem de COMEÇAR e TERMINAR palavra, senão `all` interno gera falso positivo:
	// `allocateSlot` e `callbackUrl` casavam com a versão frouxa. Início = começo da string,
	// `_`, ou minúscula/dígito antes (camelCase); fim = final, `_`, ou próxima maiúscula.
	//
	// Sem lookbehind/lookahead: Go (RE2) não os tem, e o regex simplesmente NÃO COMPILA —
	// o gate trata o padrão como nil e passa a aprovar tudo em silêncio. Aconteceu aqui, e
	// o teste do caso real foi o que pegou. Em RE2 a fronteira se expressa consumindo o
	// caractere vizinho num grupo, o que basta porque só o VERBO é consultado.
	defaultSetPromise = `(?:^|_|[a-z0-9])(?:[Ll]ist|[Gg]etAll|get_all|[Ff]indAll|find_all|[Ff]etchAll|fetch_all|[Qq]ueryAll|query_all|[Aa]ll|[Tt]odos|[Ll]istar)(?:$|_|[A-Z]|\b)`
	defaultSetSlice   = `(?i)^(list|get|find|fetch|query|listar|buscar)_?(First|Recent|Latest|Top|Page|Some|Sample|Next|Primeiros|Recentes)`
)

// ExampleGenericBasenames are the example of `generic_basenames`: the roles a file plays in
// the folder of a serverless function, a package or a route, never applied by itself.
func ExampleGenericBasenames() []string {
	return []string{"handler", "index", "resource", "mod", "main", "types", "route", "routes", "schema", "config"}
}

// NamingExample is the example of the two naming conventions — set_promise and set_slice —,
// a list of verbs in English and Portuguese: every family's example carries it.
func NamingExample() (promise, slice string) { return defaultSetPromise, defaultSetSlice }

// FamilyLexicon is the family's example of the lexicon the gates read — exported_func,
// param_name, loop, cursor, http_status, env_read, handle_patterns, log_patterns, tests,
// definition, statement_end — with the naming conventions set_promise and set_slice: what
// `anchors init` and `anchors migrate` write and the doctor offers, never applied by itself.
// An unknown family gives nil.
func FamilyLexicon(family string) *config.Dialect {
	base, ok := dialectFamilies[strings.ToLower(family)]
	if !ok {
		return nil
	}
	ex := config.Dialect{
		ExportedFunc: base.ExportedFunc, ParamName: base.ParamName, Loop: base.Loop,
		Cursor: base.Cursor, HTTPStatus: base.HTTPStatus, HTTPStatusDynamic: base.HTTPStatusDynamic,
		EnvRead: base.EnvRead, Definition: base.Definition, Tests: base.Tests,
		HandlePatterns: append([]string(nil), base.HandlePatterns...),
		LogPatterns:    append([]string(nil), base.LogPatterns...),
		SetPromise:     defaultSetPromise, SetSlice: defaultSetSlice,
		StatementEnd:     familyStatementEnd(family),
		Limits:           exampleLimits(),
		SignatureEnd:     familySignatureEnd(family),
		GuardPatterns:    exampleGuards(family),
		GenericBasenames: ExampleGenericBasenames(),
	}
	return &ex
}

// familySignatureEnd is where a function's signature ends in the family's code.
func familySignatureEnd(family string) string {
	switch strings.ToLower(family) {
	case "python":
		return `:\s*(?:#.*)?\n`
	case "ruby":
		return `\n`
	}
	return `\{`
}

// exampleGuards are the guards most languages write over a parameter, `{{param}}` its name:
// a filter by it, an early exit or a throw because of it, a default for it.
func exampleGuards(family string) []string {
	return []string{
		`\.filter\([^)]*{{param}}\b`,
		`\b{{param}}\s*\.\s*filter\(`,
		`if\s*\(?[^\n{:]*\b{{param}}\b[^\n{:]*\)?\s*[:{]?\s*(throw|return|raise|panic)`,
		`\b{{param}}\b[^\n]*\?\?`,
		`(throw|assert|raise|panic)[^\n]*\b{{param}}\b`,
	}
}

// exampleLimits are the limits most data APIs write — `limit`, `max`, `pageSize`, `take`,
// `top` —, as a default (`limit = 100`, past a type annotation), a literal (`Limit: 50`) or
// an identifier passed (`Limit: limit`), with the type names a signature annotates them with.
func exampleLimits() config.Patterns {
	name := `(?i)\b(?P<name>limit|max|maxItems|maxKeys|maxResults|pageSize|page_size|take|top|first)\b`
	return config.Patterns{
		{Re: name + `[^=\n]*?=\s*(?P<value>\d+)`},
		{Re: name + `\s*[:=]\s*(?P<value>\d+)`},
		{Re: name + `\s*[:=]\s*(?P<param>\w+)`},
		{Re: name + `\s*:\s*(?P<type>(?i:number|int|integer|long|short|byte|float|double|decimal|uint\d*|int\d*|usize|i\d+|u\d+|bigint|size_t))\b`},
	}
}

// familyStatementEnd is the line ending a statement in the family's code: the brace and
// semicolon languages end one at `;`, `}` or `)`; the others have no example.
func familyStatementEnd(family string) string {
	switch strings.ToLower(family) {
	case "ts", "go", "java", "kotlin", "csharp", "rust", "php":
		return `[;})]$`
	}
	return ""
}

// KnownDialectFamilies lista as famílias com léxico embutido (para mensagens de erro e
// para o `anchors init` perguntar).
func KnownDialectFamilies() []string {
	out := make([]string, 0, len(dialectFamilies))
	for k := range dialectFamilies {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FamilyFalliblePatterns are what the family knows can fail, and what handles it. They are
// not applied by themselves: `anchors init` writes them into a new project's dialect, and
// the governance tips suggest them to a project that declared none — a project's failure
// gates are measured with them before they bar with them.
func FamilyFalliblePatterns(family string) []config.FalliblePattern {
	base, ok := dialectFamilies[strings.ToLower(family)]
	if !ok {
		return nil
	}
	return append([]config.FalliblePattern(nil), base.FalliblePatterns...)
}

// FamilyTestHandles is the family's example of config.TestHandles for the attribute the project
// marks its elements with (`testID`, `data-testid`): what `anchors init` writes and the
// governance tips suggest. It is never applied by itself — the gates read only what the
// project declares. A family with no example, or no attribute, gives none.
func FamilyTestHandles(family, attr string) *config.TestHandles {
	if strings.ToLower(family) != "ts" || strings.TrimSpace(attr) == "" {
		return nil
	}
	// The attribute, or a prop derived from it (`backTestID`, `confirmTestID`), as a JSX
	// attribute or an object key.
	a := `(?i)\b[a-z]*` + regexp.QuoteMeta(attr) + `[a-z]*`
	id := `:?[a-zA-Z][a-zA-Z0-9._-]*`
	re := func(s string) config.Pattern { return config.Pattern{Re: s} }
	return &config.TestHandles{
		Exposed: config.Patterns{
			re(a + `\s*[=:]\s*\{?["'](?P<testid>` + id + `)["']`),
			// A prop ending in Prefix gives a child the head of its handles.
			re(a + `prefix\s*[=:]\s*\{?["'](?P<prefix>` + id + `)["']`),
			re(a + "\\s*[=:]\\s*\\{?`(?P<testid>" + id + ")`"),
			re(a + "\\s*[=:]\\s*\\{?`(?P<prefix>" + id + ")\\$\\{"),
			// A handle whose head is the caller's — `${testID}-option-${v}` —: what the unit
			// adds to it is its own segment, the head an id it was given.
			re(a + "\\s*[=:]\\s*\\{?`\\$\\{[^}]*\\}(?P<suffix>[^`$]*)"),
			// A conditional handle: every literal right after a `?` or a `:` of it — its
			// branches, nested or not —, never a condition's (`kind === 'email'`). The region
			// starts at the first `?`, and may hold templates (`${i}`).
			{Within: a + "\\s*=\\s*\\{[^?{}]*(?P<within>\\?(?:[^{}]|\\$\\{[^{}]*\\})*)\\}",
				Each: `[?:]\s*["'](?P<testid>` + id + `)["']|[?:]\s*` + "`(?P<prefix>" + id + ")\\$\\{"},
		},
		Mentioned: config.Patterns{
			// A handle marked with `:` anywhere: a fallback, a table of handles.
			re("[\"'`](?P<testid>:[a-zA-Z][a-zA-Z0-9._-]*[a-zA-Z0-9._])[\"'`]"),
			re("[\"'`](?P<prefix>:[a-zA-Z][a-zA-Z0-9._-]*)\\$\\{"),
			// A segment a child composes onto the head its parent gives it.
			re("`\\$\\{[a-zA-Z_][a-zA-Z0-9_.]*\\}(?P<suffix>-[a-zA-Z][a-zA-Z0-9-]*)"),
		},
		// Maestro flows: `id: ':abcd-save'`, or a regular expression whose head is static.
		Queried: config.Patterns{
			re(`(?m)^\s*id:\s*["'](?P<testid>` + id + `)["']\s*$`),
			re(`(?m)^\s*id:\s*["'](?P<prefix>:?[a-zA-Z][a-zA-Z0-9_-]*)[.*+?\[(]`),
		},
	}
}

// FamilyChain is the family's example of the chain patterns — Imports, ImportNames,
// Declarations, TypeImportPattern, config.ImportResolve —, as a dialect holding only them: what
// `anchors init` writes and the governance tips suggest. It is never applied by itself: the
// chain gates read only what the project declares. A family with no example gives nil.
func FamilyChain(family string) *config.Dialect {
	ident := `[\p{L}_$][\p{L}\p{N}_$]*`
	re := func(s string) config.Pattern { return config.Pattern{Re: s} }
	switch strings.ToLower(family) {
	case "ts":
		code := "**/*.{ts,tsx,js,jsx,mjs,cjs,mts,cts}"
		return &config.Dialect{
			Imports: config.Patterns{
				// `import … from '…'` and `export … from '…'`: a list of names in braces may
				// span lines; anything else stays on the keyword's line.
				// Both plainly run, unless `import type`.
				{Re: `(?m)^[ \t]*(?:import|export)\b(?:[^'";{}\n]|\{[^}]*\})*?\bfrom\s*['"](?P<path>[^'"]+)['"]`, Files: code, Runs: true},
				// An import for its effect alone: `import './polyfills'`.
				{Re: `(?m)^[ \t]*import\s*['"](?P<path>[^'"]+)['"]`, Files: code, Runs: true},
				// `typeof import('…')`: a type of the module, nothing of it runs — read before
				// the dynamic import below, which would take the same path.
				{Re: `\btypeof\s+import\(\s*['"](?P<path>[^'"]+)['"]\s*\)(?:\.` + ident + `)?`, Files: code},
				// `require('…')` and `import('…')`, with what is destructured from them or the
				// member read from them.
				{Re: `(?:\{[^{}]*\}\s*=\s*(?:await\s+)?)?\b(?:require|import)\(\s*['"](?P<path>[^'"]+)['"]\s*\)(?:\.` + ident + `)?`, Files: code},
				// A Maestro flow running another, relative to itself.
				{Re: `(?m)^\s*(?:-\s*)?(?:runFlow:|file:)\s*['"]?(?P<path>[^'"\s#{}]+\.ya?ml)\b`, Files: "**/*.{yaml,yml}", Relative: true},
			},
			ImportNames: config.Patterns{
				// The names in braces: `{ A, B as C }` brings A and B, `type A` brings A.
				{Within: `^[ \t]*(?:import|export)\b[^{'"]*\{(?P<within>[^}]*)\}`, Each: `(?:^|,)\s*(?:type\s+)?(?P<name>` + ident + `)`},
				// The default import: `import X from`, `import X, { … } from`.
				re(`^[ \t]*import\s+(?:type\s+)?(?P<default>` + ident + `)\s*(?:,|\s+from\b)`),
				// A destructuring of a dynamic import: `const { a, b: c } = await import('…')`.
				{Within: `\{(?P<within>[^{}]*)\}\s*=\s*(?:await\s+)?(?:require|import)\(`, Each: `(?:^|,)\s*(?P<name>` + ident + `)`},
				// A member read from it: `import('…').Name`.
				re(`\b(?:require|import)\([^)]*\)\.(?P<name>` + ident + `)`),
			},
			Declarations: config.Patterns{
				// At the top level of the file: a name declared inside a function is no one's to
				// import.
				re(`(?m)^export\s+default\b(?P<default>)`),
				re(`(?m)^module\.exports\s*=(?P<default>)`),
				re(`(?m)^(?:export\s+)?(?:declare\s+)?(?:default\s+)?(?:abstract\s+)?(?:async\s+)?(?:function\*?|const|let|var|class|interface|type|enum)\s+(?P<name>` + ident + `)`),
				// An export list, on one line or several: `export { A, B as C } from '…'`
				// declares A and C.
				{Within: `(?m)^export\s+(?:type\s+)?\{(?P<within>[^}]*)\}`, Each: `(?P<name>` + ident + `)\s*(?:,|$)`},
			},
			// `import type {…}`, braces whose every name is a type — `import { type A, type B }` —,
			// or `typeof import('…')`.
			TypeImportPattern: `^\s*typeof\b|^\s*(?:import|export)\s+type\b|^\s*(?:import|export)\s*\{(?:\s*type\s+[\p{L}_$][\p{L}\p{N}_$]*(?:\s+as\s+[\p{L}_$][\p{L}\p{N}_$]*)?\s*,?)+\s*\}`,
			ImportResolve:     &config.ImportResolve{Extensions: []string{".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx", "/index.js"}},
		}
	case "go":
		goIdent := `[\p{L}_][\p{L}\p{N}_]*`
		return &config.Dialect{
			Imports: config.Patterns{
				{Re: `(?m)^import\s+(?:[\w.]+\s+)?"(?P<path>[^"]+)"`, Files: "**/*.go"},
				// An import block: each path on its own line.
				{Within: `(?m)^import\s*\((?P<within>[^)]*)\)`, Each: `(?m)^[ \t]*(?:[\w.]+\s+)?"(?P<path>[^"]+)"`, Files: "**/*.go"},
			},
			Declarations: config.Patterns{
				re(`(?m)^func\s+(?:\([^)]*\)\s*)?(?P<name>` + goIdent + `)`),
				re(`(?m)^(?:type|var|const)\s+(?P<name>` + goIdent + `)`),
			},
		}
	case "python":
		pyIdent := `[\p{L}_][\p{L}\p{N}_]*`
		return &config.Dialect{
			Imports: config.Patterns{
				{Re: `(?m)^[ \t]*from\s+(?P<path>[\w.]+)\s+import\b[^\n(]*(?:\([^)]*\))?`, Files: "**/*.py"},
				{Re: `(?m)^[ \t]*import\s+(?P<path>[\w.]+)`, Files: "**/*.py"},
			},
			ImportNames: config.Patterns{
				{Within: `\bimport\s+\(?(?P<within>[^)]*)\)?`, Each: `(?:^|,)\s*(?P<name>` + pyIdent + `)`},
			},
			// `app.core` is `app/core.py` or the package `app/core/`; a project maps its
			// top-level packages with aliases (`"app/": "src/app/"`).
			ImportResolve: &config.ImportResolve{Separator: ".", Extensions: []string{".py", "/__init__.py"}},
			Declarations: config.Patterns{
				re(`(?m)^(?:async\s+)?def\s+(?P<name>` + pyIdent + `)`),
				re(`(?m)^class\s+(?P<name>` + pyIdent + `)`),
				re(`(?m)^(?P<name>` + pyIdent + `)\s*(?::[^=\n]*)?=`),
			},
		}
	case "ocaml":
		return &config.Dialect{
			Imports: config.Patterns{
				// A module named after `open`, or qualifying a name anywhere: `Eval.apply`. A
				// constructor — `Some x` — qualifies nothing, and is not read.
				{Re: `\bopen!?\s+(?P<path>[A-Z][A-Za-z0-9_']*)`, Files: "**/*.ml"},
				{Re: `\b(?P<path>[A-Z][A-Za-z0-9_']*)\.[A-Za-z_(]`, Files: "**/*.ml"},
			},
			// dune names a module's file after it, first letter lowered.
			ImportResolve: &config.ImportResolve{ByName: true, NameCase: "lower_first", Extensions: []string{".ml"}},
		}
	}
	return nil
}

// FamilyNavigationCall is the family's example of `navigation_call`, its destination in the
// group `route`: what `anchors init` writes and the governance tips suggest, never applied by
// itself. A family with none gives "".
func FamilyNavigationCall(family string) string {
	switch strings.ToLower(family) {
	case "ts":
		// React Navigation and the routers that look like it: `navigation.navigate('Goal')`,
		// `router.push({ pathname: '/goal' })`, the back and reset calls with no route.
		return `\b(?:navigation|navigator|router|nav)\s*\.\s*(?:navigate|push|replace|reset|goBack|back|pop|popToTop|dispatch)\s*\(\s*(?:\{\s*(?:name|pathname)\s*:\s*)?(?:['"](?P<route>[A-Za-z0-9_/.:-]+)['"])?`
	}
	return ""
}

// FamilyMocks is the family's example of how its tests write a double, for the mock gates —
// `derived.mock_detect` (the double and the module it replaces), `mock_contract` (what binds
// it to the module), `mock_factory` (a double with a hand-written factory), `mock_typed` (a
// type binding the factory): what `anchors init` and `anchors migrate` write and the doctor
// offers, never applied by itself. A family with none gives nil.
func FamilyMocks(family string) *config.Derived {
	switch strings.ToLower(family) {
	case "ts":
		return &config.Derived{
			MockDetect:   "(?:jest|vi)\\s*\\.\\s*mock\\s*\\(\\s*['\"`]([^'\"`]+)",
			MockContract: "Partial<typeof import('{{module}}')>",
			// A second argument that is no options object: the factory. An automock
			// (`jest.mock('x')`) or Vitest's `{ spy: true }` mirrors the module.
			MockFactory: "(?:jest|vi)\\s*\\.\\s*mock\\s*\\(\\s*(?:['\"`][^'\"`]*['\"`]|[^,()]*\\([^()]*\\))\\s*,\\s*[^\\s{)]",
			// A return annotation between the factory's parameters and its arrow.
			MockTyped: "\\)\\s*:\\s*\\S[^\\n]*=>",
		}
	case "python":
		return &config.Derived{MockDetect: "(?:mock\\.)?patch\\(['\"]([^'\"]+)", MockContract: "autospec=True"}
	}
	return nil
}

// FamilyRoutePattern is the family's example of `derived.route_pattern` — how the app
// registers a route, its name in a capture group —: React Navigation's and Expo Router's
// `name="X"`, a stack's param list `X: undefined`, a CDK API's `addResource('x')`. Never
// applied by itself; a family with none gives "".
func FamilyRoutePattern(family string) string {
	if strings.ToLower(family) == "ts" {
		return `name="([A-Za-z][A-Za-z0-9_]*)"|(?m)^\s{2,}([A-Za-z][A-Za-z0-9_]*)\s*:\s*(?:undefined|\{)|addResource\('([a-z0-9][a-z0-9/_-]*)'`
	}
	return ""
}
