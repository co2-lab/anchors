// @anchors
//   code: DLTSA
//   ref: DLCTI

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDialectFor_onlyWhatIsDeclared(t *testing.T) {
	t.Run("DLCTI-B01: A project's dialect is what it declares, and nothing fills it", func(t *testing.T) {})
	for name, c := range map[string]*Config{"nil config": nil, "no dialect block": {}, "a family alone": {Dialect: &Dialect{Family: "go"}}} {
		d := c.DialectFor()
		if d.SetPromise != "" || d.SetSlice != "" || d.ExportedFunc != "" || d.Loop != "" || d.Cursor != "" ||
			len(d.HandlePatterns) != 0 || d.Tests != nil || d.Definition != "" || d.EnvRead != "" {
			t.Errorf("%s: nothing comes from a family or a default, got %+v", name, d)
		}
	}
	c := &Config{Dialect: &Dialect{Family: "go", Loop: `\bloop\b`}}
	if d := c.DialectFor(); d.Loop != `\bloop\b` || d.ExportedFunc != "" {
		t.Errorf("the declared fields are read as declared, got %+v", d)
	}
}

func TestGherkinFor(t *testing.T) {
	t.Run("DLCTI-B06: The Gherkin language defaults to English, is found in any case, and one outside the table keeps its code with English keywords", func(t *testing.T) {})
	for _, tc := range []struct {
		declared, lang, scenario string
	}{
		{"", "en", "Scenario"},
		{"pt", "pt", "Cenário"},
		{"PT", "pt", "Cenário"},
		{"eo", "eo", "Scenario"}, // Esperanto: Gherkin knows it, the table does not
		// A table key with capitals: the lookup once lower-cased the declaration first,
		// so zh-CN was never reached and got English keywords.
		{"zh-CN", "zh-CN", "场景"},
		{"ZH-cn", "zh-CN", "场景"},
		{"en-AU", "en-AU", "Scenario"}, // outside the table: kept as declared
	} {
		lang, kw := Dialect{GherkinLanguage: tc.declared}.GherkinFor()
		if lang != tc.lang || kw.Scenario != tc.scenario {
			t.Errorf("GherkinFor(%q) = %q/%q, want %q/%q", tc.declared, lang, kw.Scenario, tc.lang, tc.scenario)
		}
	}
}

func TestGherkinScenarioAlternatives(t *testing.T) {
	t.Run("DLCTI-B07: Every way to open a scenario, in every language, deduplicated and longest first", func(t *testing.T) {})
	alts := GherkinScenarioAlternatives()
	seen := map[string]bool{}
	for i, a := range alts {
		if seen[a] {
			t.Errorf("%q appears twice", a)
		}
		seen[a] = true
		if i > 0 && len(alts[i-1]) < len(a) {
			t.Errorf("%q (longer) comes after %q", a, alts[i-1])
		}
	}
	for _, want := range []string{"Scenario", "Scenario Outline", "Example", "Esquema do Cenário", "Cenario", "シナリオ"} {
		if !seen[want] {
			t.Errorf("missing %q", want)
		}
	}
	pos := func(s string) int {
		for i, a := range alts {
			if a == s {
				return i
			}
		}
		return -1
	}
	if pos("Esquema do Cenário") > pos("Cenário") {
		t.Error("the outline must be tried before the scenario it contains")
	}
}

func TestGherkinThenAlternatives(t *testing.T) {
	t.Run("DLCTI-B08: Every result keyword, in every language, sorted", func(t *testing.T) {})
	got := GherkinThenAlternatives()
	if !sort.StringsAreSorted(got) {
		t.Errorf("not sorted: %v", got)
	}
	want := map[string]bool{}
	for _, kw := range gherkinByLang {
		want[kw.Then] = true
	}
	if len(got) != len(want) {
		t.Errorf("got %d keywords, want %d: %v", len(got), len(want), got)
	}
	for _, g := range got {
		if !want[g] {
			t.Errorf("%q is not a result keyword of the table", g)
		}
	}
}

func TestDialectCompile(t *testing.T) {
	t.Run("DLCTI-B09: An empty or invalid pattern compiles to nothing", func(t *testing.T) {})
	var d Dialect
	if d.Compile("") != nil {
		t.Error("an empty pattern must compile to nil")
	}
	if d.Compile(`(?<=x)y`) != nil {
		t.Error("an invalid pattern must compile to nil")
	}
	if re := d.Compile(`\bfor\b`); re == nil || !re.MatchString("for x") {
		t.Error("a valid pattern must compile and match")
	}
}

func TestWaivedField(t *testing.T) {
	t.Run("DLCTI-B10: The opt-out is read by the YAML field name, ignoring case and spaces", func(t *testing.T) {})
	d := Dialect{OptOut: []string{" Collection_Query ", "CollectionQuery"}}
	if !d.WaivedField("collection_query") {
		t.Error("collection_query was waived (case and spaces aside)")
	}
	if d.WaivedField("exported_func") {
		t.Error("exported_func was not waived")
	}
	if (Dialect{OptOut: []string{"HTTPStatus"}}).WaivedField("http_status") {
		t.Error("the Go field name is not the YAML name and must not waive it")
	}
	if (Dialect{}).WaivedField("collection_query") {
		t.Error("with no opt-out nothing is waived")
	}
}

func TestGherkinFor_keywordsAreReadable(t *testing.T) {
	t.Run("DLCTI-I02: The keywords written for any language are among those every reader recognises", func(t *testing.T) {})
	scen := map[string]bool{}
	for _, a := range GherkinScenarioAlternatives() {
		scen[a] = true
	}
	then := map[string]bool{}
	for _, a := range GherkinThenAlternatives() {
		then[a] = true
	}
	for lang := range gherkinByLang {
		_, kw := Dialect{GherkinLanguage: lang}.GherkinFor()
		if !scen[kw.Scenario] || !scen[kw.Outline] || !then[kw.Then] {
			t.Errorf("%s: %q/%q/%q written but not recognised by the readers", lang, kw.Scenario, kw.Outline, kw.Then)
		}
	}
}

func TestGherkinExamplesAlternatives(t *testing.T) {
	t.Run("DLCTI-B18: Every examples keyword, in every language, sorted", func(t *testing.T) {})
	got := GherkinExamplesAlternatives()
	if !sort.StringsAreSorted(got) {
		t.Errorf("sorted, got %v", got)
	}
	seen := map[string]int{}
	for _, k := range got {
		seen[k]++
	}
	for _, want := range []string{"Examples", "Exemplos", "Ejemplos", "Beispiele", "例"} {
		if seen[want] != 1 {
			t.Errorf("%q once, got %d in %v", want, seen[want], got)
		}
	}
	if len(seen) != len(got) {
		t.Errorf("each keyword once, got %v", got)
	}
}

func TestFalliblePatterns_familyFillsWhatTheProjectDidNotDeclare(t *testing.T) {
	t.Run("DLCTI-B21: The fallible patterns are the project's, and the family's only when the project declares none", func(t *testing.T) {})
	own := []FalliblePattern{{Call: `\bload\(`, Handled: `err`, Window: 5}}
	c := &Config{Dialect: &Dialect{FalliblePatterns: own}}
	if got := c.DialectFor().FalliblePatterns; len(got) != 1 || got[0].Call != `\bload\(` || got[0].Window != 5 {
		t.Errorf("the project's patterns stay: %+v", got)
	}
	if got := (&Config{}).DialectFor().FalliblePatterns; len(got) != 0 {
		t.Errorf("no family, no project patterns, nothing: %+v", got)
	}
	if DefaultFallibleWindow <= 0 {
		t.Error("the default window is a positive number of lines")
	}
}

func TestImportResolve_byName(t *testing.T) {
	t.Run("DLCTI-B25: The import resolution declares imports by name", func(t *testing.T) {})
	path := filepath.Join(t.TempDir(), "anchors.yaml")
	if err := os.WriteFile(path, []byte("version: 8\ndialect:\n  family: ocaml\n  import_resolve:\n    by_name: true\n    name_case: lower_first\n    extensions: [.ml]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if r := c.DialectFor().ImportResolve; r == nil || !r.ByName || r.NameCase != "lower_first" || r.Extensions[0] != ".ml" {
		t.Errorf("resolution: %+v", r)
	}
}

func TestDialect_testHandles(t *testing.T) {
	t.Run("DLCTI-B27: The test handle patterns are read and checked on load", func(t *testing.T) {})
	c, err := load(t, "version: 8\nlayers: {}\ndialect:\n  test_handles:\n    exposed: ['testID=\"(?P<testid>[a-z-]+)\"']\n    mentioned: ['-(?P<suffix>row)']\n    queried: ['id: (?P<prefix>[a-z-]+)']\n")
	if err != nil {
		t.Fatal(err)
	}
	if th := c.Dialect.TestHandles; th == nil || len(th.Exposed) != 1 || len(th.Mentioned) != 1 || len(th.Queried) != 1 {
		t.Errorf("the three lists are read: %+v", c.Dialect.TestHandles)
	}
	for _, c := range []struct{ yaml, names string }{
		{"exposed: ['(?P<testid>[a-z']", "test_handles.exposed[0]` does not compile"},
		{"queried: ['id: ([a-z]+)']", "test_handles.queried[0]` captures with none of the groups testid, prefix"},
		{"queried: ['-(?P<suffix>row)']", "test_handles.queried[0]` captures with none"},
	} {
		if _, err := load(t, "version: 8\nlayers: {}\ndialect:\n  test_handles:\n    "+c.yaml+"\n"); err == nil || !strings.Contains(err.Error(), c.names) {
			t.Errorf("%s: the config is refused naming the pattern, got %v", c.yaml, err)
		}
	}
}

func TestPattern_engine(t *testing.T) {
	t.Run("DLCTI-B29: A dialect pattern runs over the whole content, as an expression or a region", func(t *testing.T) {})
	src := "a\nimport {\n  One,\n  Two as Deux,\n  Three\n} from './x'\n"
	across := Pattern{Re: `import\s*\{[^}]*\}\s*from\s*'(?P<path>[^']+)'`}
	ms := across.FindAll(src)
	if len(ms) != 1 || LineOf(src, ms[0].Start) != 2 || LineOf(src, ms[0].Groups["path"].Start) != 6 || ms[0].Listed {
		t.Fatalf("one match from line 2, its path on line 6: %+v", ms)
	}
	region := Pattern{Within: `\{(?P<within>[^}]*)\}`, Each: `(?P<name>\w+)\s*(?:,|$)`}
	var names []string
	for _, m := range region.FindAll(src) {
		if !m.Listed || m.Region != ms[0].Start+len("import ") {
			t.Errorf("the region's names share its start and are listed: %+v", m)
		}
		names = append(names, m.Groups["name"].Value+"@"+strconv.Itoa(LineOf(src, m.Start)))
	}
	if strings.Join(names, ",") != "One@3,Deux@4,Three@5" {
		t.Errorf("each name of the region, on its line: %v", names)
	}
	goOnly := Patterns{{Re: `(?P<path>x)`, Files: "**/*.go"}}
	if len(goOnly.FindAll("x", "a/b.ts")) != 0 || len(goOnly.FindAll("x", "a/b.go")) != 1 {
		t.Error("files narrows the pattern to its glob")
	}
	var loaded struct {
		P Patterns `yaml:"p"`
	}
	if err := yaml.Unmarshal([]byte("p:\n  - '(?P<path>a)'\n  - within: '(?P<within>b)'\n    each: '(?P<path>c)'\n    files: '**/*.go'\n"), &loaded); err != nil ||
		len(loaded.P) != 2 || loaded.P[0].Re != "(?P<path>a)" || loaded.P[1].Each != "(?P<path>c)" || loaded.P[1].Files != "**/*.go" {
		t.Errorf("written as text or as a map: %v %+v", err, loaded.P)
	}
	if out, _ := yaml.Marshal(loaded.P); !strings.HasPrefix(string(out), "- (?P<path>a)\n- within:") {
		t.Errorf("a pattern that is only an expression is written as text:\n%s", out)
	}
	for _, c := range []struct {
		p    Pattern
		says string
	}{
		{Pattern{Re: `(?P<path>[`}, "does not compile"},
		{Pattern{Within: `(?P<within>x)`}, "a region needs both"},
		{Pattern{Within: `(x)`, Each: `(?P<path>x)`}, "has no `within` group"},
		{Pattern{Re: `(x)`}, "captures with none of the groups path"},
		{Pattern{Re: `(?P<path>x)`, Files: "[a"}, "not a valid glob"},
	} {
		if err := (Patterns{c.p}).Validate("dialect.imports", []string{"path"}); err == nil || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), "dialect.imports[0]") {
			t.Errorf("%+v: refused naming it (%q), got %v", c.p, c.says, err)
		}
	}
}

func TestImportResolve_scopedAliases(t *testing.T) {
	t.Run("DLCTI-B33: Aliases scoped to the importers a glob matches", func(t *testing.T) {})
	r := &ImportResolve{
		Aliases: map[string]string{"@/": "apps/mobile/", "@backend/": "packages/backend/"},
		Scoped: []ScopedAliases{
			{Files: "apps/site/**", Aliases: map[string]string{"@/": "apps/site/src/"}},
			{Files: "apps/**", Aliases: map[string]string{"@/": "never/"}},
		},
	}
	if got := r.AliasesFor("apps/mobile/src/x.ts"); got["@/"] != "never/" {
		t.Errorf("a scoped entry matching the importer wins over the global: %v", got)
	}
	got := r.AliasesFor("apps/site/src/a/b.test.tsx")
	if got["@/"] != "apps/site/src/" || got["@backend/"] != "packages/backend/" {
		t.Errorf("the first matching entry wins, the global ones kept: %v", got)
	}
	if got := r.AliasesFor("packages/backend/x.ts"); got["@/"] != "apps/mobile/" {
		t.Errorf("no entry matches: the global aliases: %v", got)
	}
	if (*ImportResolve)(nil).AliasesFor("x") != nil {
		t.Error("no resolution, no aliases")
	}
	for _, bad := range []string{
		"  import_resolve:\n    scoped:\n      - aliases: {\"@/\": x/}\n",
		"  import_resolve:\n    scoped:\n      - files: 'apps/**'\n",
	} {
		p := filepath.Join(t.TempDir(), "anchors.yaml")
		if err := os.WriteFile(p, []byte("version: 8\ndialect:\n"+bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "import_resolve.scoped[0]") {
			t.Errorf("refused naming the entry: %v", err)
		}
	}
}

func TestDialectAt_aFileIsReadWithItsLayersDialect(t *testing.T) {
	t.Run("DLCTI-B37: Each layer names the dialect of `dialects:` its files are written in, and a file is read with that dialect alone", func(t *testing.T) {})
	c, err := load(t, twoDialects)
	if err != nil {
		t.Fatal(err)
	}
	ts, goD := c.DialectAt("apps/web/pay.ts"), c.DialectAt("services/api/pay.go")
	if ts.Loop != `\bfor\s*\(` || goD.Loop != `\bfor\b` || goD.EnvRead != "" || ts.EnvRead == "" {
		t.Errorf("each file reads its own dialect, nothing of the other: ts=%+v go=%+v", ts, goD)
	}
	if c.CommentsFor("services/api/pay.go") == nil || c.CommentsFor("apps/web/pay.ts") == nil || c.CommentsFor("apps/web/x.go") != nil {
		t.Error("the comments are the file's dialect's: a .go file in a TS layer has none")
	}
	if c.DialectOfLayer("handler").Family != "go" || c.DialectPathAt("services/api/pay.go") != "dialects.go" {
		t.Errorf("a layer's dialect and where it is declared: %q %q", c.DialectOfLayer("handler").Family, c.DialectPathAt("services/api/pay.go"))
	}
	t.Run("DLCTI-X02: Declaring another dialect changes the reading only of the layers that name it", func(t *testing.T) {})
	one, err := load(t, strings.Replace(strings.Replace(twoDialects, "    dialect: go\n", "    dialect: ts\n", 1), "  go:\n    family: go\n    loop: '\\bfor\\b'\n    opt_out: [env_read]\n    comments:\n      - files: \"**/*.go\"\n        line: [\"//\"]\n", "", 1))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(one.DialectAt("apps/web/pay.ts"), ts) {
		t.Errorf("the TS layer reads as before the Go dialect was declared:\n%+v\n%+v", one.DialectAt("apps/web/pay.ts"), ts)
	}
}

func TestDialectAt_oneDialectIsEveryLayers(t *testing.T) {
	t.Run("DLCTI-B38: One dialect is every layer's: the one `dialect:` block, or a `dialects:` declaring one", func(t *testing.T) {})
	c, err := load(t, "version: 8\ndialects:\n  go:\n    loop: x\nlayers:\n  code:\n    pattern: \"**/*.go\"\n    kind: code\n")
	if err != nil {
		t.Fatal(err)
	}
	if c.DialectAt("a.go").Loop != "x" || c.DialectFor().Loop != "x" {
		t.Errorf("a layer naming none reads the one dialect: %+v", c.DialectAt("a.go"))
	}
	single, err := load(t, "version: 8\ndialect:\n  loop: y\nlayers:\n  code:\n    pattern: \"**/*.go\"\n    kind: code\n")
	if err != nil {
		t.Fatal(err)
	}
	if single.DialectAt("a.go").Loop != "y" || !reflect.DeepEqual(single.DialectAt("a.go"), single.DialectFor()) {
		t.Error("the one `dialect:` block is every file's, as it always was")
	}
}

func TestDialectAt_theProjectsFields(t *testing.T) {
	t.Run("DLCTI-B39: Beside `dialects:`, `dialect:` holds what is about no language, which every dialect reads; a file whose layer names none has it alone", func(t *testing.T) {})
	c, err := load(t, twoDialects)
	if err != nil {
		t.Fatal(err)
	}
	if lang, _ := c.DialectAt("services/api/pay.go").GherkinFor(); lang != "pt" {
		t.Errorf("every dialect reads the project's Gherkin language, got %q", lang)
	}
	spec := c.DialectAt("apps/web/pay.spec.md")
	if spec.GherkinLanguage != "pt" || spec.Loop != "" || spec.Family != "" {
		t.Errorf("a spec's layer names no dialect: the project's fields alone, got %+v", spec)
	}
	if d := c.DialectFor(); d.GherkinLanguage != "pt" || d.Loop != "" {
		t.Errorf("a question about no file reads the project's fields, got %+v", d)
	}
}

func TestLoad_refusesADialectTheLayersCannotReadBy(t *testing.T) {
	t.Run("DLCTI-B40: The load refuses a lexicon beside `dialects:`, a project field in a dialect, a dialect nobody declares, and a layer of code or tests naming none among several", func(t *testing.T) {})
	for name, c := range map[string]struct{ from, to, want string }{
		"a lexicon in dialect:":        {"  gherkin_language: pt\n", "  gherkin_language: pt\n  loop: x\n", "dialect.loop: beside `dialects:`"},
		"a project field in a dialect": {"    family: go\n", "    family: go\n    gherkin_language: en\n", "dialects.go.gherkin_language: the project's"},
		"an undeclared dialect":        {"    dialect: go\n", "    dialect: rust\n", "layers.handler.dialect: names \"rust\""},
		"a code layer naming none":     {"    dialect: go\n", "", "layers.handler: a layer of code names the dialect"},
	} {
		if _, err := load(t, strings.Replace(twoDialects, c.from, c.to, 1)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want a refusal with %q, got %v", name, c.want, err)
		}
	}
	if _, err := load(t, "version: 8\nlayers:\n  code:\n    pattern: \"**/*.go\"\n    kind: code\n    dialect: go\n"); err == nil || !strings.Contains(err.Error(), "declares no `dialects:`") {
		t.Errorf("a layer naming a dialect with no `dialects:` is refused, got %v", err)
	}
	if _, err := load(t, twoDialects); err != nil {
		t.Errorf("a spec layer names no dialect and loads: %v", err)
	}
}

func TestLoad_checksEveryDialectsPatterns(t *testing.T) {
	t.Run("DLCTI-B41: Each dialect's patterns are checked on load as the one dialect's are, named at their place", func(t *testing.T) {})
	_, err := load(t, strings.Replace(twoDialects, "    loop: '\\bfor\\b'\n", "    loop: '(unclosed'\n", 1))
	if err == nil || !strings.Contains(err.Error(), "dialects.go.loop") {
		t.Errorf("a pattern of a dialect that does not compile is named at its place, got %v", err)
	}
}

func TestPremises_perDialect(t *testing.T) {
	t.Run("DLCTI-B42: A field a gate presupposes is pending at each dialect that neither declares nor waives it, and does not apply when every dialect waives it", func(t *testing.T) {})
	c, err := load(t, twoDialects)
	if err != nil {
		t.Fatal(err)
	}
	if missing, waived := c.Premises(Gate{Presupposes: []string{"dialect.loop"}}); len(missing)+len(waived) != 0 {
		t.Errorf("every dialect declares loop: the gate applies, got %v %v", missing, waived)
	}
	if missing, waived := c.Premises(Gate{Presupposes: []string{"dialect.env_read"}}); len(missing)+len(waived) != 0 {
		t.Errorf("ts declares env_read and go waives it: the gate applies, got %v %v", missing, waived)
	}
	if missing, _ := c.Premises(Gate{Presupposes: []string{"dialect.cursor"}}); !reflect.DeepEqual(missing, []string{"dialects.go.cursor", "dialects.ts.cursor"}) {
		t.Errorf("each dialect missing it is named, got %v", missing)
	}
	all, err := load(t, strings.Replace(twoDialects, "    family: ts\n", "    family: ts\n    opt_out: [cursor]\n", 1))
	if err != nil {
		t.Fatal(err)
	}
	all.Dialects["go"].OptOut = append(all.Dialects["go"].OptOut, "cursor")
	if missing, waived := all.Premises(Gate{Presupposes: []string{"dialect.cursor"}}); len(missing) != 0 || len(waived) != 1 {
		t.Errorf("every dialect waiving it: the gate does not apply, got %v %v", missing, waived)
	}
	if missing, _ := c.Premises(Gate{Presupposes: []string{"dialect.gherkin_language"}}); len(missing) != 0 {
		t.Errorf("a project field is the project's to declare, got %v", missing)
	}
}

func TestFamilyOfFile(t *testing.T) {
	t.Run("DLCTI-B43: A file's family is the family whose example reads its language; what every family comments alike tells none", func(t *testing.T) {})
	for f, want := range map[string]string{"services/a.go": "go", "apps/x.tsx": "ts", "a.py": "python", "ci.yaml": "", "README": ""} {
		if got := FamilyOfFile(f); got != want {
			t.Errorf("%s: family %q, want %q", f, got, want)
		}
	}
}

func TestLayerOf_settlesTwoMatchingLayers(t *testing.T) {
	t.Run("DLCTI-I03: A file is read with one dialect: of the layers matching it, the declared priority, then the longest pattern, then the name decide", func(t *testing.T) {})
	c, err := load(t, twoDialects+"  any:\n    pattern: \"**/*.go\"\n    kind: code\n    dialect: ts\n")
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := c.LayerOf(`services\api\pay.go`); l != "handler" || c.DialectAt("services/api/pay.go").Family != "go" {
		t.Errorf("the longer pattern wins and gives its dialect: %q", l)
	}
	c.Layers["any"] = Layer{Pattern: "**/*.go", Kind: "code", Dialect: "ts", Priority: 1}
	if l, _ := c.LayerOf("services/api/pay.go"); l != "any" || c.DialectAt("services/api/pay.go").Family != "ts" {
		t.Errorf("a declared priority wins and gives its dialect: %q", l)
	}
}

// twoDialects is a project with TS apps and Go services, each layer naming its dialect.
const twoDialects = `version: 8
dialect:
  gherkin_language: pt
dialects:
  ts:
    family: ts
    loop: '\bfor\s*\('
    env_read: 'process\.env\.(\w+)'
    comments:
      - files: "**/*.ts"
        line: ["//"]
  go:
    family: go
    loop: '\bfor\b'
    opt_out: [env_read]
    comments:
      - files: "**/*.go"
        line: ["//"]
layers:
  screen:
    pattern: "apps/**/*.ts"
    kind: code
    dialect: ts
  handler:
    pattern: "services/**/*.go"
    kind: code
    dialect: go
  spec:
    pattern: "**/*.spec.md"
    kind: spec
`

func TestDialect_importResolveAndNavigationCall(t *testing.T) {
	t.Run("DLCTI-B23: import_resolve and navigation_call are read from the dialect", func(t *testing.T) {})
	c, err := load(t, "version: 8\nlayers: {}\ndialect:\n  import_resolve:\n    extensions: [.ts, /index.ts]\n    aliases:\n      \"@/\": \"src/\"\n  navigation_call: 'navigate\\(''(?P<route>\\w+)'''\n")
	if err != nil {
		t.Fatal(err)
	}
	d := c.DialectFor()
	if d.ImportResolve == nil || len(d.ImportResolve.Extensions) != 2 || d.ImportResolve.Aliases["@/"] != "src/" || !strings.Contains(d.NavigationCall, "route") {
		t.Errorf("got %+v %q", d.ImportResolve, d.NavigationCall)
	}
	sep, err := load(t, "version: 8\nlayers: {}\ndialect:\n  import_resolve:\n    separator: '.'\n")
	if err != nil || sep.DialectFor().ImportResolve.Separator != "." {
		t.Errorf("the separator is read: %v", err)
	}
}
