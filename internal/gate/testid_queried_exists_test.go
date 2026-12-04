// @anchors
//   code: TQETT
//   ref: TQETS

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/oldlexicon"
	"github.com/co2-lab/anchors/internal/testkit"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
)

// fixtureConsultado monta um projeto mínimo com as duas pontas que o gate confronta:
// o CÓDIGO (que expõe) e a superfície E2E (que consulta).
func fixtureConsultado(t *testing.T, codigo, flow string) (string, *config.Config) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "flows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tela.tsx"), []byte(codigo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "flows", "F-A01.yaml"), []byte(flow), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{
		TestHandle: "testID",
		Surfaces:   map[string]string{"e2e": "e2e"},
		Files:      map[string]config.Padroes{"e2e": {"flows"}},
	}, Dialect: &config.Dialect{TestHandles: oldlexicon.FamilyTestHandles("ts", "testID")}})
	return root, cfg
}

// codeGraph is the map of the fixture: each file outside the flows is a code node, or a
// test node when its name says so — what the project's layers would give the map.
func codeGraph(t *testing.T, root string) *mapx.Graph {
	t.Helper()
	g := &mapx.Graph{}
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		switch {
		case strings.HasPrefix(rel, "flows/"):
		case strings.Contains(info.Name(), ".test.") || strings.Contains(info.Name(), ".spec."):
			g.Nodes = append(g.Nodes, mapx.Node{ID: rel, Kind: mapx.KindTest})
		default:
			g.Nodes = append(g.Nodes, mapx.Node{ID: rel, Kind: mapx.KindCode})
		}
		return nil
	})
	return g
}

func TestConsultadoExiste_handleQueExistePassa(t *testing.T) {
	t.Run("TQETS-B04: A queried handle that exists in code passes", func(t *testing.T) {})
	t.Run("TQETS-X01: Handles exposed in code but unused in flows are not accused", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<View testID=":abcd-tela" />`,
		"- assertVisible:\n    id: ':abcd-tela'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("handle exposto pelo código deveria passar, veio %v: %s", v, d)
	}
}

// O caso que motivou o gate: o flow procura um id que ninguém expõe.
func TestConsultadoExiste_handleInventadoReprova(t *testing.T) {
	t.Run("TQETS-B05: A queried handle missing from code fails", func(t *testing.T) {})
	t.Run("TQETS-B06: The verdict names the missing handle and the querying flows", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<View testID=":abcd-tela" />`,
		"- tapOn:\n    id: ':abcd-botao-que-ninguem-expoe'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Fail {
		t.Fatalf("handle inexistente deveria reprovar, veio %v: %s", v, d)
	}
	if !strings.Contains(d, "abcd-botao-que-ninguem-expoe") {
		t.Fatalf("o laudo deve NOMEAR o handle ausente; veio: %s", d)
	}
	if !strings.Contains(d, "F-A01.yaml") {
		t.Fatalf("o laudo deve nomear o flow que consulta, senão o achado não é acionável; veio: %s", d)
	}
}

// O caso mais grave, e o que o runner nunca dá: num assertNotVisible o id inexistente
// faz o teste PASSAR. É verde por vacuidade.
func TestConsultadoExiste_assertNotVisibleVacuoReprova(t *testing.T) {
	t.Run("TQETS-B07: A negative assertion on a missing handle fails", func(t *testing.T) {})
	t.Run("TQETS-I03: Negative assertions are checked against code presence", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<View testID=":abcd-tela" />`,
		"- assertNotVisible:\n    id: ':abcd-controles-de-edicao'\n")
	v, _ := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Fail {
		t.Fatalf("assertNotVisible sobre id inexistente é verde-por-vacuidade e deve reprovar, veio %v", v)
	}
}

// Template no código (`:item-${id}`) cobre a instância que o flow procura (`:item-3`).
// Sem isto todo id com sufixo dinâmico viraria achado.
func TestConsultadoExiste_templateCobreInstancia(t *testing.T) {
	t.Run("TQETS-B08: An exposed template handle covers a queried instance", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		"<View testID={`:abcd-item-${id}`} />",
		"- tapOn:\n    id: ':abcd-item-3'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("instância de template exposto deveria passar, veio %v: %s", v, d)
	}
}

// O inverso: o flow procura por PADRÃO (regex do Maestro) e o código expõe a instância.
func TestConsultadoExiste_regexDoFlowCasaCabeca(t *testing.T) {
	t.Run("TQETS-B09: A regex pattern in a flow matches an exposed prefix head", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		"<View testID={`:abcd-linha-${i}`} />",
		"- tapOn:\n    id: ':abcd-linha-.*maestro-001'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("regex do flow deve casar a cabeça exposta, veio %v: %s", v, d)
	}
}

// Id COMPOSTO em runtime pelo próprio flow: o valor final não existe até a execução, e
// acusá-lo seria inventar defeito.
func TestConsultadoExiste_interpolacaoDoFlowNaoAcusa(t *testing.T) {
	t.Run("TQETS-B10: A flow handle with runtime interpolation does not trigger a failure", func(t *testing.T) {})
	t.Run("TQETS-X02: Flow expressions requiring runtime execution are not evaluated", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<View testID=":abcd-tela" />`,
		"- tapOn:\n    id: \"${':abcd-x-' + output.data.ns}\"\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("id interpolado pelo runner não é confrontável e não deve acusar, veio %v: %s", v, d)
	}
}

// Handle guardado em TABELA de consulta (não colado ao atributo). O reconhecedor
// estrito não o vê; aqui ele tem de contar, senão o gate acusa quem cumpre.
func TestConsultadoExiste_handleEmTabelaConta(t *testing.T) {
	t.Run("TQETS-B11: A marked handle defined in a lookup table counts as exposed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		"const rotas = { Family: ':abcd-navigate-to-family' }",
		"- tapOn:\n    id: ':abcd-navigate-to-family'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("handle em tabela de consulta existe no código e não deve acusar, veio %v: %s", v, d)
	}
}

// Template atrás de fallback (`?? `) — a forma do AlertSheet do app de referência.
func TestConsultadoExiste_templateAtrasDeFallbackConta(t *testing.T) {
	t.Run("TQETS-B12: A template behind a nullish coalescing fallback counts as exposed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		"<Btn testID={btn.testID ?? `:abcd-alert-sheet-button-${i}`} />",
		"- tapOn:\n    id: ':abcd-alert-sheet-button-1'\n")
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("template atrás de `??` existe no código e não deve acusar, veio %v: %s", v, d)
	}
}

// Sufixo composto num componente FILHO, a partir de prop: o id final
// (`:ctdt-list-row-0`) não existe em arquivo nenhum — a cabeça vem de quem renderiza
// (`testID=":ctdt-list"`) e o sufixo nasce no filho. Sem reconhecer isto o gate acusava
// 8 flows corretos do app de referência de uma vez.
func TestConsultadoExiste_sufixoCompostoNoFilhoConta(t *testing.T) {
	t.Run("TQETS-B13: A suffix composed in a child component counts as exposed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<List testID=":abcd-list" />`,
		"- tapOn:\n    id: ':abcd-list-row-0'\n")
	// O componente filho compõe o sufixo a partir da prop recebida.
	if err := os.WriteFile(filepath.Join(root, "List.tsx"),
		[]byte("<Row testID={testID ? `${testID}-row-${index}` : undefined} />"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("sufixo composto no filho existe em runtime e não deve acusar, veio %v: %s", v, d)
	}
}

// Sufixo TERMINAL composto da prop de mesmo nome: `${testID}-toggle` no atom Input
// gera `:reis-register-input-password-toggle` — que não CONTÉM "-toggle-", só termina
// em "-toggle". O gate acusava esse handle de inexistente, e eu cheguei a "consertar"
// um flow correto por causa disso (o toque no olho virou toque em ponto neutro, que
// apagou a senha já digitada).
func TestConsultadoExiste_sufixoTerminalConta(t *testing.T) {
	t.Run("TQETS-B14: A terminal suffix composed from a prop counts as exposed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<Input testID=":abcd-input-password" />`,
		"- tapOn:\n    id: ':abcd-input-password-toggle'\n")
	if err := os.WriteFile(filepath.Join(root, "Input.tsx"),
		[]byte("<Btn testID={testID ? `${testID}-toggle` : undefined} />"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Pass {
		t.Fatalf("sufixo terminal composto existe em runtime e não deve acusar, veio %v: %s", v, d)
	}
}

// Arquivo de TESTE não expõe handle — ele consulta. Foi assim que um id fantasma
// sobreviveu no app de referência, referenciado só por um teste de unidade.
func TestConsultadoExiste_testeNaoContaComoExposicao(t *testing.T) {
	t.Run("TQETS-B15: A handle appearing only in a test file does not count as exposed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t,
		`<View testID=":abcd-tela" />`,
		"- tapOn:\n    id: ':abcd-fantasma'\n")
	if err := os.WriteFile(filepath.Join(root, "tela.test.tsx"),
		[]byte(`getByTestId(':abcd-fantasma')`), 0o644); err != nil {
		t.Fatal(err)
	}
	v, _ := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Fail {
		t.Fatalf("id presente só em arquivo de teste não está exposto e deve reprovar, veio %v", v)
	}
}

// With no pattern declared the gate measures nothing: the core reads no syntax of a
// handle, and assuming JSX or Maestro would report green over what it never read.
func TestConsultadoExiste_semPadroesFicaPendente(t *testing.T) {
	t.Run("TQETS-B01: Without the exposed and queried patterns declared the gate is pending, naming the field", func(t *testing.T) {})
	t.Run("TQETS-I01: Missing configuration never reports a pass", func(t *testing.T) {})
	t.Run("TQETS-X03: No default pattern is assumed", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-x'\n")
	queried := cfg.Dialect.TestHandles.Queried
	cfg.Dialect.TestHandles.Queried = nil
	if v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg); v != Pending || !strings.Contains(d, "dialect.test_handles.queried") {
		t.Fatalf("with no queried pattern the gate is pending, naming it: %v %s", v, d)
	}
	cfg.Dialect.TestHandles = &config.TestHandles{Queried: queried}
	if v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg); v != Pending || !strings.Contains(d, "dialect.test_handles.exposed") {
		t.Fatalf("with no exposed pattern the gate is pending, naming it: %v %s", v, d)
	}
	cfg.Dialect = nil
	if v, _ := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg); v != Pending {
		t.Fatalf("with no dialect the gate is pending, got %v", v)
	}
}

// Sem superfície e2e declarada não há o que varrer: Skip, nunca Pass — "não medi" não
// é "está limpo".
func TestConsultadoExiste_semSuperficieE2EPula(t *testing.T) {
	t.Run("TQETS-B02: The gate skips when no E2E surface is configured", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-x'\n")
	cfg.Derived.Files = map[string]config.Padroes{}
	v, _ := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Skip {
		t.Fatalf("sem superfície declarada o gate deve pular, veio %v", v)
	}
}

func TestConsultadoExiste_semHandlesExpostosNoCodigoPula(t *testing.T) {
	t.Run("TQETS-B03: The gate skips when no exposed handles exist in code", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t, `const x = 1;`, "- tapOn:\n    id: ':abcd-x'\n")
	v, _ := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Skip {
		t.Fatalf("sem handles no código o gate deve pular, veio %v", v)
	}
}

func TestConsultadoExiste_agrupaAchadosPorHandleID(t *testing.T) {
	t.Run("TQETS-I02: Findings are grouped by handle identifier", func(t *testing.T) {})
	root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-inexistente'\n")
	if err := os.WriteFile(filepath.Join(root, "flows", "F-A02.yaml"),
		[]byte("- tapOn:\n    id: ':abcd-inexistente'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
	if v != Fail {
		t.Fatalf("esperava Fail, veio %v: %s", v, d)
	}
	if strings.Count(d, "abcd-inexistente") != 1 {
		t.Fatalf("esperava ID agrupado apenas uma vez no cabeçalho do achado; laudo: %s", d)
	}
	if !strings.Contains(d, "F-A01.yaml") || !strings.Contains(d, "F-A02.yaml") {
		t.Fatalf("esperava ambos os flows citados na mesma linha do handle; laudo: %s", d)
	}
}

func TestQueriedTestIDExists_Errors(t *testing.T) {
	t.Run("TQETS-E01: A declared E2E directory missing from disk skips the gate", func(t *testing.T) {
		root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-missing'\n")
		if err := os.RemoveAll(filepath.Join(root, "flows")); err != nil {
			t.Fatal(err)
		}
		v, msg := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
		if v != Skip {
			t.Fatalf("a declared but missing E2E directory must skip, got %v: %s", v, msg)
		}
	})
}

// What the gate could not read is never approved, and no handle is accused while a source
// that might expose it is unread.
func TestConsultadoExiste_unreadableIsPending(t *testing.T) {
	t.Run("TQETS-E02: An unreadable flow or source leaves the verdict pending", func(t *testing.T) {})
	testkit.SkipWithoutPOSIXPermissions(t)
	if os.Geteuid() == 0 {
		t.Skip("root reads a chmod 000 file")
	}
	// An unreadable flow: it may be the one querying a missing handle.
	root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- assertVisible:\n    id: ':abcd-tela'\n")
	hidden := filepath.Join(root, "flows", "F-A02.yaml")
	if err := os.WriteFile(hidden, []byte("- assertVisible:\n    id: ':abcd-ghost'\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(hidden, 0o644)
	if v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg); v != Pending || !strings.Contains(d, "F-A02.yaml") {
		t.Fatalf("an unreadable flow must leave the verdict Pending naming it, got %v: %s", v, d)
	}

	// An unreadable source: the handle the flow queries may live there.
	root2, cfg2 := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- assertVisible:\n    id: ':abcd-other'\n")
	src := filepath.Join(root2, "other.tsx")
	if err := os.WriteFile(src, []byte(`<View testID=":abcd-other" />`), 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(src, 0o644)
	if v, d := checkQueriedTestIDExists("", mapx.Node{}, root2, codeGraph(t, root2), cfg2); v != Pending || !strings.Contains(d, "other.tsx") {
		t.Fatalf("with a source unread, the missing handle is not accused: want Pending naming it, got %v: %s", v, d)
	}
}

func writeFlow(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "flows", name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConsultadoExiste_reportDetails(t *testing.T) {
	t.Run("TQETS-B06: The verdict names the missing handle and the querying flows", func(t *testing.T) {
		root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`,
			"- tapOn:\n    id: ':abcd-b-missing'\n") // F-A01.yaml
		writeFlow(t, root, "F-Z01.yaml", "- tapOn:\n    id: ':abcd-a-missing'\n- tapOn:\n    id: ':abcd-b-missing'\n")
		writeFlow(t, root, "helper.js", "// id: ':abcd-js-missing'\n")             // matches no queried pattern
		writeFlow(t, root, "F-Y01.yml", "- tapOn:\n    id: ':abcd-yml-missing'\n") // .yml is a flow
		v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg)
		if v != Fail {
			t.Fatalf("got %v: %s", v, d)
		}
		ia, ib := strings.Index(d, "abcd-a-missing"), strings.Index(d, "abcd-b-missing")
		if ia < 0 || ib < 0 || ia > ib {
			t.Errorf("the handles are listed in id order: %s", d)
		}
		if !strings.Contains(d, "queried in: flows/F-A01.yaml, flows/F-Z01.yaml") {
			t.Errorf("the flows of one handle are listed in path order: %s", d)
		}
		if !strings.Contains(d, "abcd-yml-missing") || strings.Contains(d, "abcd-js-missing") {
			t.Errorf("a flow is what the queried patterns find, not an extension: %s", d)
		}
	})

	t.Run("TQETS-B02: The E2E surface may be declared by an override", func(t *testing.T) {
		root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-missing'\n")
		cfg.Derived.Files = nil
		cfg.Derived.Overrides = []config.DerivedOverride{
			{Files: map[string]config.Padroes{"code": {"src"}}}, // no e2e pattern here
			{Files: map[string]config.Padroes{"e2e": {"flows"}}},
		}
		if v, d := checkQueriedTestIDExists("", mapx.Node{}, root, codeGraph(t, root), cfg); v != Fail {
			t.Errorf("the override's surface is confronted: %v (%s)", v, d)
		}
	})

	t.Run("TQETS-E02: An unreadable source directory is never approved", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads through permissions")
		}
		testkit.SkipWithoutPOSIXPermissions(t)
		root, cfg := fixtureConsultado(t, `<View testID=":abcd-tela" />`, "- tapOn:\n    id: ':abcd-tela'\n")
		locked := filepath.Join(root, "locked")
		if err := os.Mkdir(locked, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		g := codeGraph(t, root)
		g.Nodes = append(g.Nodes, mapx.Node{ID: "locked/x.tsx", Kind: mapx.KindCode})
		v, d := checkQueriedTestIDExists("", mapx.Node{}, root, g, cfg)
		if v != Pending || !strings.Contains(d, "locked") {
			t.Errorf("the unreadable directory is named: %v (%s)", v, d)
		}
	})
}

func TestQueriedHandles(t *testing.T) {
	flow := "- tapOn:\n    id: ':abcd-one'\n- tapOn:\n    id: \"abcd-two\"\n" +
		"- tapOn:\n    id: 'ab-c'\n" + // four characters, with a dash: the floor itself
		"- tapOn:\n    id: 'abc'\n" + // below the floor
		"- tapOn:\n    id: '.*-row-x'\n" + // a pattern with no static head
		"- tapOn:\n    id: 'abcd-list-.*'\n"
	got := queriedHandles(flow, "flows/f.yaml", oldlexicon.FamilyTestHandles("ts", "testID").Queried)
	want := []string{"abcd-one", "abcd-two", "ab-c", "abcd-list"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExposedHandleRecognisers_collectEveryOccurrence(t *testing.T) {
	src := "const m = { A: ':abcd-one', B: ':abcd-two' }\n" +
		"testID={`${testID}-row-${i}`} other={`${id}-cell-${j}`}\n"
	if got := handlesIn(src, "x.tsx", oldlexicon.FamilyTestHandles("ts", "testID").Mentioned); strings.Join(got, ",") != ":abcd-one,:abcd-two,*-row-*,*-cell-*" {
		t.Errorf("the mentioned patterns find every occurrence = %v", got)
	}
}
