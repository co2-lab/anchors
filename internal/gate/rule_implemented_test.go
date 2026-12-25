// @anchors
//   code: RITRL
//   ref: RLIMR

package gate

import (
	"github.com/co2-lab/anchors/internal/testkit"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
)

// rodaRegraImpl monta o par spec+código em disco e roda o gate. O nome do arquivo de
// código deriva do da spec (é assim que o gate acha o alvo).
func rodaRegraImpl(t *testing.T, spec, codigo string) (Verdict, string) {
	t.Helper()
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(codigo), 0o644))
	cabecalho := "<!-- @anchors\n  code: SBNKX\n-->\n"
	if strings.Contains(spec, "AAAAX-") {
		cabecalho = "<!-- @anchors\n  code: AAAAX\n-->\n"
	}
	return checkRuleImplemented(cabecalho+spec,
		mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg())
}

// TestSpecQueFalaSozinhaEhAcusada guarda o defeito que motivou o gate: uma spec de handler
// ganhou 5 regras novas (98 linhas de catálogo) e o handler correspondente não ganhou uma
// linha. Metade de uma feature era código morto declarado como pronto, e os 26 gates
// ficaram verdes — porque a spec existe, o código existe, e os dois se referenciam pelo
// header.
func TestSpecQueFalaSozinhaEhAcusada(t *testing.T) {
	t.Run("RLIMR-B01: A spec whose rules the code ignores is accused, and the verdict names them", func(t *testing.T) {})
	// O caso REALX: a unidade já entrou na prática (o código marca `B01`), e a spec ganhou
	// regras novas que ninguém implementou. É diferente da dívida de migração — aqui há
	// declaração, e ela está incompleta.
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "h.ts"), []byte(
		"// @anchors\n//   ref: MRHMX\n// MRHMX-B01: marca o lançamento\nexport function marcar() { return 1 }\n"), 0o644))

	spec := `<!-- @anchors
  code: MRHMX
-->
## Regras
| Regra | Efeito |
| --- | --- |
| ` + "`MRHMX-B01`" + ` | marca o lançamento |
| ` + "`MRHMX-B04`" + ` | aciona a migração |
| ` + "`MRHMX-B05`" + ` | a ordem é migrar depois mudar o estado |
`
	v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "h.spec.md"}, root, nil, ruleCfg())
	if v != Fail {
		t.Fatalf("spec com regra que o código ignora deve reprovar; veio %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "MRHMX-B04") {
		t.Errorf("a mensagem precisa nomear a regra órfã; veio: %s", msg)
	}
}

// A DISPENSA DECLARADA é o que troca heurística por confronto. Exigir todas as regras
// marcadas seria falso (restrição é satisfeita pela ausência de código); "ao menos uma"
// não diz nada sobre as outras quinze. Quem escreve a spec declara, regra a regra.
func TestDispensaDeclaradaFechaAConta(t *testing.T) {
	t.Run("RLIMR-B02: A rule waived with a written reason closes the account", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(
		"// MTVRX-B01: resolve a versão vigente\nexport const f = 1\n"), 0o644))

	semDispensa := `<!-- @anchors
  code: MTVRX
-->
| Regra | Efeito |
| --- | --- |
| ` + "`MTVRX-B01`" + ` | resolve a versão |
| ` + "`MTVRX-X01`" + ` | NÃO faz I/O |
`
	v, msg := checkRuleImplemented(semDispensa, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg())
	if v != Fail {
		t.Fatalf("X01 sem código e sem dispensa deve reprovar; veio %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "@no-code") {
		t.Errorf("a mensagem tem de ensinar a saída declarada; veio: %s", msg)
	}

	comDispensa := strings.Replace(semDispensa,
		"| `MTVRX-X01` | NÃO faz I/O |",
		"| `MTVRX-X01` | NÃO faz I/O @no-code: satisfeita pela ausência de import |", 1)
	if v, msg := checkRuleImplemented(comDispensa, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg()); v != Pass {
		t.Errorf("dispensa declarada COM razão fecha a conta; veio %v (%s)", v, msg)
	}

	// Marcador nu não dispensa nada — a razão escrita é o que torna a dispensa uma
	// prestação de contas em vez de um jeito de calar o gate.
	nu := strings.Replace(semDispensa, "| `MTVRX-X01` | NÃO faz I/O |", "| `MTVRX-X01` | NÃO faz I/O @no-code: |", 1)
	if v, _ := checkRuleImplemented(nu, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg()); v != Fail {
		t.Errorf("`@no-code:` sem razão não pode dispensar; veio %v", v)
	}
}

// A unidade que não declarou NADA é dívida de MIGRAÇÃO, não defeito: nasceu antes da
// prática. Medido no repositório de origem: 3.114 regras em 590 unidades. Acusá-las
// reprovaria 98% do projeto, e um gate assim é desligado no primeiro dia.
func TestUnidadeAnteriorAPraticaEhPendencia(t *testing.T) {
	t.Run("RLIMR-B03: A unit that predates the practice is a divergence item, not a failure", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "v.ts"), []byte("export const f = 1\n"), 0o644))
	spec := "<!-- @anchors\n  code: ANTGX\n-->\n| `ANTGX-B01` | faz algo |\n| `ANTGX-B02` | faz outro |\n"

	v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "v.spec.md"}, root, nil, ruleCfg())
	if v != Diverge {
		t.Errorf("nenhuma regra declarada = dívida de migração (Pending); veio %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "anterior à prática") && !strings.Contains(msg, "precedes") {
		t.Errorf("a mensagem tem de NOMEAR a dívida, não fingir aprovação; veio: %s", msg)
	}
}

// Sem código no disco quem acusa é o `unit-complete`; duplicar a cobrança faria dois
// gates apontando o mesmo dedo.
func TestSemCodigoNaoEhAssunto(t *testing.T) {
	t.Run("RLIMR-B05: A spec with no linked code is not this gate's subject", func(t *testing.T) {})
	spec := "<!-- @anchors\n  code: NOVAX\n-->\n| `NOVAX-B01` | faz algo |\n"
	if v, _ := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "x.spec.md"}, t.TempDir(), nil, ruleCfg()); v != Skip {
		t.Errorf("sem código, Skip; veio %v", v)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A PENDÊNCIA DE MIGRAÇÃO TEM DE VENCER.
//
// Ela existe para não reprovar 98% de um projeto que nasceu antes da prática. Mas sem
// uma saída ela nunca acaba — e pendência que não vence é indistinguível de "ninguém
// olhou". Medido: uma spec descrevia "mantém o cartão selecionado" enquanto o código era
// um CRUD sem seleção; o gate VIU a regra ausente, caiu no ramo de migração e devolveu
// pendência. O defeito atravessou os 44 gates.
func TestRegraImplementada_marcacaoExigidaVenceAPendencia(t *testing.T) {
	t.Run("RLIMR-B04: Declaring the requirement turns the divergence item into a failure", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(
		"export const useStore = () => ({ addAccount() {} })\n"), 0o644))
	spec := "<!-- @anchors\n  code: SBNKX\n-->\n| `SBNKX-B01` | selecionar cartão | atualiza o contexto |\n"
	n := mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}

	// Sem declaração: migração em curso, pendência (o comportamento de hoje).
	if v, _ := checkRuleImplemented(spec, n, root, nil, ruleCfg()); v != Diverge {
		t.Errorf("sem `rule_marking` a dívida é pendência: %v", v)
	}

	// Declarado: a migração acabou, e a unidade é cobrada como qualquer outra.
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{RuleMarkingPolicy: "required"}, Layers: ruleCfg().Layers})
	v, msg := checkRuleImplemented(spec, n, root, nil, cfg)
	if v != Fail {
		t.Fatalf("com `rule_marking: required` a pendência vira reprovação: %v", v)
	}
	if !strings.Contains(msg, "spec descreve mesmo esta unidade") && !strings.Contains(msg, "spec actually describes this unit") {
		t.Errorf("a mensagem deve levantar a hipótese de spec errada: %s", msg)
	}
}

// Com a marcação exigida, quem JÁ marca segue passando — a exigência não pune quem
// está em dia.
func TestRegraImplementada_marcacaoExigidaNaoPuneQuemMarca(t *testing.T) {
	t.Run("RLIMR-I01: Requiring the marking never punishes whoever already marks", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(
		"// SBNKX-B01: inclui a conta\nexport function addAccount() {}\n"), 0o644))
	spec := "<!-- @anchors\n  code: SBNKX\n-->\n| `SBNKX-B01` | incluir conta | acrescenta à lista |\n"
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{RuleMarkingPolicy: "required"}, Layers: ruleCfg().Layers})

	if v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"},
		root, nil, cfg); v != Pass {
		t.Errorf("quem marca a regra passa: %v (%s)", v, msg)
	}
}

// O ALVO entre colchetes nomeia a quem a dispensa se aplica.
//
// Sem ele, o marcador vale para a regra da linha — e isso basta quando cada regra está na
// sua. Mas uma spec pode ter seis regras marcadas no código e duas que não têm onde ser
// marcadas: declarar as duas numa linha só, nomeando-as, é mais legível que espalhar o
// marcador por linhas que não falam disso.
func TestNoMarkComAlvoNomeado(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "u.ts"), []byte("// MTVRX-B01: resolve\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := "<!-- @anchors\ncode: MTVRX\n-->\n\n## Regras\n\n" +
		"| Regra | Efeito |\n| --- | --- |\n" +
		"| `MTVRX-B01` | resolve a versão |\n" +
		"| `MTVRX-X01` | NÃO faz I/O |\n" +
		"| `MTVRX-X02` | NÃO toca no relógio |\n"
	n := mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}

	// Sem dispensa, as duas reprovam.
	if v, _ := checkRuleImplemented(base, n, root, nil, ruleCfg()); v != Fail {
		t.Fatal("preparo: X01 e X02 sem código deveriam reprovar")
	}

	// UMA linha nomeando AS DUAS fecha a conta das duas.
	agrupada := base + "\n> `@no-mark:[MTVRX-X01, MTVRX-X02]` satisfeitas pela AUSÊNCIA de código\n"
	if v, msg := checkRuleImplemented(agrupada, n, root, nil, ruleCfg()); v != Pass {
		t.Errorf("a declaração agrupada deveria dispensar as duas; veio %v (%s)", v, msg)
	}

	// E o alvo MANDA: nomear X01 numa linha que fala de X02 dispensa X01, não X02.
	soUma := base + "\n> `@no-mark:[MTVRX-X01]` só esta\n"
	v, msg := checkRuleImplemented(soUma, n, root, nil, ruleCfg())
	if v != Fail {
		t.Fatalf("X02 continua sem dispensa e deve reprovar; veio %v", v)
	}
	if !strings.Contains(msg, "MTVRX-X02") {
		t.Errorf("a mensagem deveria acusar X02, não X01: %s", msg)
	}
	if strings.Contains(msg, "MTVRX-X01") {
		t.Errorf("X01 foi dispensada e não pode aparecer no achado: %s", msg)
	}
}

// `@no-code` continua valendo: quem já escreveu não pode ver a spec quebrar por uma
// renomeação. O nome mudou porque o antigo mente — o código EXISTE (um `tsconfig.json`
// decide como tudo compila); o que não existe é a MARCAÇÃO.
func TestNomeAntigoNoCodeContinuaValendo(t *testing.T) {
	t.Run("RLIMR-I02: The identity survives a rename", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "u.ts"), []byte("// MTVRX-B01: resolve\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := "<!-- @anchors\ncode: MTVRX\n-->\n\n## Regras\n\n" +
		"| Regra | Efeito |\n| --- | --- |\n" +
		"| `MTVRX-B01` | resolve a versão |\n" +
		"| `MTVRX-X01` | NÃO faz I/O @no-code: satisfeita pela ausência |\n"
	if v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg()); v != Pass {
		t.Errorf("`@no-code` deveria continuar dispensando; veio %v (%s)", v, msg)
	}
}

// SEM alvo, o marcador vale para a spec INTEIRA — equivale a `[all]`.
//
// É a saída de quem tem uma unidade em que NADA se marca: nomear todas as regras seria
// repetir a mesma razão N vezes, e repetição em declaração é onde a divergência começa.
// A forma é mais forte que a nomeada, e por isso a razão importa mais: ela dispensa o
// gate inteiro para aquele arquivo.
func TestNoMarkSemAlvoValeParaTodas(t *testing.T) {
	t.Run("RLIMR-B06: A waiver with no named rule covers every rule of the spec", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "u.ts"), []byte("nada marcado aqui\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := "<!-- @anchors\ncode: MTVRX\n-->\n\n## Regras\n\n" +
		"| Regra | Efeito |\n| --- | --- |\n" +
		"| `MTVRX-B01` | resolve a versão |\n" +
		"| `MTVRX-X01` | NÃO faz I/O |\n" +
		"\n> `@no-mark:` esta unidade descreve configuração, e nada nela recebe marcação\n"
	n := mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}
	if v, msg := checkRuleImplemented(spec, n, root, nil, ruleCfg()); v != Pass {
		t.Errorf("sem alvo deveria dispensar todas; veio %v (%s)", v, msg)
	}
	// `[all]` explícito é a mesma coisa, escrita para quem prefere ver a intenção.
	explicito := strings.Replace(spec, "@no-mark:", "@no-mark:[all]", 1)
	if v, msg := checkRuleImplemented(explicito, n, root, nil, ruleCfg()); v != Pass {
		t.Errorf("`[all]` explícito deveria dispensar todas; veio %v (%s)", v, msg)
	}
}

// Sem alvo NA LINHA DE UMA REGRA, a dispensa é só dela: medido num projeto, um `@no-mark:` numa
// única linha de tabela dispensava a spec inteira — as outras regras, sem marca no código,
// passavam sem que ninguém tivesse dispensado nenhuma.
func TestNoMarkSemAlvoNaLinhaDeUmaRegraValeSoParaEla(t *testing.T) {
	t.Run("RLIMR-B06: A waiver with no named rule covers the rule of its line, or every rule outside one", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "u.ts"), []byte("nada marcado aqui\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := "<!-- @anchors\ncode: MTVRX\n-->\n\n## Regras\n\n" +
		"| Regra | Efeito |\n| --- | --- |\n" +
		"| `MTVRX-B01` | resolve a versão |\n" +
		"| `MTVRX-X01` | NÃO faz I/O @no-mark: satisfeita pela ausência de import |\n" +
		"\n### MTVRX-B02 — lê o arquivo @no-mark: não há linha que o realize\n"
	n := mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}
	v, msg := checkRuleImplemented(spec, n, root, nil, ruleCfg())
	if v == Pass || !strings.Contains(msg, "MTVRX-B01") || strings.Contains(msg, "MTVRX-X01") || strings.Contains(msg, "MTVRX-B02") {
		t.Errorf("a dispensa de uma linha não pode cobrir a MTVRX-B01; veio %v (%s)", v, msg)
	}
}

// A régua é DETERMINÍSTICA: a marca existe, ou a dispensa existe com razão. Se o código
// marcado faz o que a regra descreve é JULGAMENTO, e julgamento é de outra classe de gate.
func TestRegraImplementada_naoJulgaSeAImplementacaoEstaCerta(t *testing.T) {
	t.Run("RLIMR-X01: The gate does not judge whether the implementation is correct", func(t *testing.T) {})
	root := t.TempDir()
	// A marca está lá; o que a função faz não tem relação com "resolve a versão".
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(
		"// MTVRX-B01: resolve a versão vigente\nexport function f() { return 42 }\n"), 0o644))
	spec := "<!-- @anchors\n  code: MTVRX\n-->\n| `MTVRX-B01` | resolve a versão |\n"
	if v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg()); v != Pass {
		t.Errorf("o gate julgou o MÉRITO da implementação, e a régua é a marca: %v (%s)", v, msg)
	}
}

// Exigir marca de TODA regra seria falso por construção: restrição é satisfeita pela
// AUSÊNCIA de código, e ausência não tem onde receber comentário. Medido no projeto de
// origem, a régua ingênua daria 3.121 achados — e uma lista assim é ignorada inteira.
func TestRegraImplementada_naoExigeMarcaDeTodaRegra(t *testing.T) {
	t.Run("RLIMR-X02: The gate does not demand a mark on EVERY rule", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "u.ts"), []byte(
		"// MTVRX-B01: resolve a versão vigente\nexport const f = 1\n"), 0o644))
	spec := `<!-- @anchors
  code: MTVRX
-->
| Regra | Efeito |
| --- | --- |
| ` + "`MTVRX-B01`" + ` | resolve a versão |
| ` + "`MTVRX-X01`" + ` | NÃO faz I/O @no-code: satisfeita pela ausência de import |
`
	if v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg()); v != Pass {
		t.Errorf("a restrição dispensada com razão fecha a conta: %v (%s)", v, msg)
	}
}

func TestRuleImplemented_Errors(t *testing.T) {
	t.Run("RLIMR-E01: A code file that cannot be read is pending, naming the file", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(root, "u.ts")
		must(t, os.WriteFile(target, []byte("export const x = 1\n"), 0o000))
		if _, err := os.ReadFile(target); err == nil {
			t.Skip("the file is still readable (running as root): the condition cannot be built here")
		}
		spec := "<!-- @anchors\n  code: SBNKX\n-->\n| `SBNKX-B01` | does something |\n"
		v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "u.spec.md"}, root, nil, ruleCfg())
		if v != Pending || !strings.Contains(msg, "u.ts") {
			t.Fatalf("expected Pending naming u.ts, got %v (%s)", v, msg)
		}
	})
}

func TestRuleImplemented_dataStatesWhenRequired(t *testing.T) {
	t.Run("RLIMR-B07: With data_states.required, the code cites each data state the spec defines", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "h.ts"), []byte(
		"// @anchors\n//   ref: HOMEH\n// HOMEH-B01: shows the summary\n// HOMEH-DS-hero-income: the income hero\nexport function hero() { return 1 }\n"), 0o644))
	spec := "<!-- @anchors\n  code: HOMEH\n-->\n## Rules\n| Rule | Effect |\n| --- | --- |\n| `HOMEH-B01` | shows the summary |\n\n" +
		"## Data States\n| State | When |\n| --- | --- |\n| `DS-hero-income` | income > 0 |\n| `DS-hero-empty` | income = 0 |\n"
	defer func() { dataStatesRequired = false }()
	n := mapx.Node{Kind: mapx.KindSpec, ID: "h.spec.md"}
	if v, msg := checkRuleImplemented(spec, n, root, nil, ruleCfg()); v == Fail {
		t.Errorf("off: the data states are not asked of the code: %v %s", v, msg)
	}
	dataStatesRequired = true
	if v, msg := checkRuleImplemented(spec, n, root, nil, ruleCfg()); v != Fail || !strings.Contains(msg, "HOMEH-DS-hero-empty") || strings.Contains(msg, "hero-income") {
		t.Errorf("on: the data state the code does not cite is named: %v %s", v, msg)
	}
}

// ruleCfg is a project whose code is TypeScript: where a spec's code is looked for.
func ruleCfg() *config.Config {
	return testkit.WithComments(&config.Config{Layers: map[string]config.Layer{"code": {Pattern: "**/*.ts", Kind: "code"}}})
}

func TestRulesAreLookedForInEveryFileOfTheUnit(t *testing.T) {
	t.Run("RLIMR-B08: The rules are looked for in every code file of the unit", func(t *testing.T) {})
	root := t.TempDir()
	must(t, os.WriteFile(filepath.Join(root, "page.tsx"), []byte("// HLPXX-B01: lists the topics\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(root, "HelpIndex.tsx"), []byte("// HLPXX-B02: filters by the query\n"), 0o644))
	spec := "<!-- @anchors\n  code: HLPXX\n-->\n## Rules\n| Rule | Effect |\n| --- | --- |\n| `HLPXX-B01` | lists |\n| `HLPXX-B02` | filters |\n"
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "page.spec.md", Kind: mapx.KindSpec}, {ID: "page.tsx", Kind: mapx.KindCode}, {ID: "HelpIndex.tsx", Kind: mapx.KindCode}},
		Edges: []mapx.Edge{{From: "page.spec.md", To: "page.tsx", Type: mapx.EdgeSpecifies}, {From: "page.spec.md", To: "HelpIndex.tsx", Type: mapx.EdgeSpecifies}}}
	if v, msg := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "page.spec.md"}, root, g, ruleCfg()); v != Pass {
		t.Errorf("each rule is marked in one of the unit's files: %v %s", v, msg)
	}
	if v, _ := checkRuleImplemented(spec, mapx.Node{Kind: mapx.KindSpec, ID: "page.spec.md"}, root, nil, ruleCfg()); v == Pass {
		t.Error("with only the page, B02 is missing")
	}
}

func TestMentionImplementsNoRule(t *testing.T) {
	t.Run("RLIMR-B09: A mention implements no rule", func(t *testing.T) {})
	root := t.TempDir()
	spec := "<!-- @anchors\n  code: MNTNX\n-->\n# M\n\n| Effect | Description |\n| --- | --- |\n| `MNTNX-B01` | It works. |\n"
	write := func(p, s string) {
		if err := os.WriteFile(filepath.Join(root, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("m.spec.md", spec)
	write("m.ts", "// @mentions: MNTNX-B01\nexport function f() {}\n")
	if v, _ := checkRuleImplemented(spec, mapx.Node{ID: "m.spec.md", Kind: mapx.KindSpec}, root, nil, ruleCfg()); v == Pass {
		t.Error("the mention marks nothing")
	}
	write("m.ts", "// MNTNX-B01: works\nexport function f() {}\n")
	if v, msg := checkRuleImplemented(spec, mapx.Node{ID: "m.spec.md", Kind: mapx.KindSpec}, root, nil, ruleCfg()); v != Pass {
		t.Errorf("a mark of the rule implements it: %s %s", v, msg)
	}
}
