// @anchors
//   code: MSTMC
//   ref: MCSTM

package gate

import (
	"github.com/co2-lab/anchors/internal/testkit"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
)

const moduloBase = `import x from 'y'

export function useAvailableMonths() {
  return 1
}

export function useMonthlySummary(
  month: string,
  userId?: string,
) {
  return { month, userId }
}
`

// O detector é do PROJETO: aqui, o dialeto jest/vitest. Sem ele o gate pula.
const detectJS = `(?:jest|vi)\.mock\(['"]([^'"]+)`

func cfgComCarimbo() *config.Config {
	return withTSMocks(testkit.WithComments(&config.Config{Derived: &config.Derived{MockDetect: detectJS}}))
}

// escreveModulo grava o módulo e devolve a raiz temporária.
func escreveModulo(t *testing.T, corpo string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src/mod.ts"), []byte(corpo), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// carimboDe calcula o valor CERTO para o trecho — é o que o gate vai recalcular.
func carimboDe(t *testing.T, corpo, ancora string, qtd int) string {
	t.Helper()
	linhas := strings.Split(corpo, "\n")
	for i, l := range linhas {
		if l == ancora {
			fim := i + qtd
			if fim > len(linhas) {
				fim = len(linhas)
			}
			return snippetHash(strings.Join(linhas[i:fim], "\n"))
		}
	}
	t.Fatalf("âncora não achada no fixture: %q", ancora)
	return ""
}

func rodaCarimbo(t *testing.T, root, teste string) (Verdict, string) {
	t.Helper()
	n := mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}
	return checkMockStamped(teste, n, root, &mapx.Graph{}, cfgComCarimbo())
}

const ancora = "export function useMonthlySummary("

func TestMockCarimbado_carimboQueBatePassa(t *testing.T) {
	t.Run("MCSTM-B02: A stamp that matches the module today passes", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	h := carimboDe(t, moduloBase, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h + "\njest.mock('src/mod')"

	if v, msg := rodaCarimbo(t, root, teste); v != Pass {
		t.Errorf("carimbo que corresponde ao módulo deve passar: %v (%s)", v, msg)
	}
}

// O caso que o gate existe para pegar: o trecho mudou e o dublê ficou para trás.
func TestMockCarimbado_trechoMudouReprova(t *testing.T) {
	t.Run("MCSTM-B03: A snippet that changed since the stamp was written fails", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	// carimbo tirado de uma versão ANTIGA (com um parâmetro a menos)
	antigo := strings.Replace(moduloBase, "  userId?: string,\n", "", 1)
	h := carimboDe(t, antigo, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h + "\njest.mock('src/mod')"

	v, msg := rodaCarimbo(t, root, teste)
	if v != Fail {
		t.Fatalf("trecho alterado deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "contrato hoje") && !strings.Contains(msg, "contract today") {
		t.Errorf("a mensagem deve mostrar o valor atual: %s", msg)
	}
}

// A razão de a âncora ser a LINHA e não o número: editar acima não pode invalidar o
// carimbo de quem não mudou. Medido no app de referência — com número de linha, um comentário na
// linha 5 quebrava o carimbo da função da linha 70.
func TestMockCarimbado_imuneADeslocamento(t *testing.T) {
	t.Run("MCSTM-B04: The stamp is immune to displacement", func(t *testing.T) {})
	h := carimboDe(t, moduloBase, ancora, 5)
	deslocado := "// comentário novo no topo\n// e outro\n" + moduloBase
	root := escreveModulo(t, deslocado)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h + "\njest.mock('src/mod')"

	if v, msg := rodaCarimbo(t, root, teste); v != Pass {
		t.Errorf("deslocar o trecho não muda o contrato dele: %v (%s)", v, msg)
	}
}

// Âncora que some (renome/remoção) é ACHADO, não erro de ferramenta: o dublê
// certamente está desatualizado, e falhar explícito é melhor que silêncio.
func TestMockCarimbado_ancoraSumidaReprova(t *testing.T) {
	t.Run("MCSTM-B05: An anchor that vanished fails with its own message", func(t *testing.T) {})
	renomeado := strings.Replace(moduloBase, ancora, "export function useMonthlySummaryV2(", 1)
	root := escreveModulo(t, renomeado)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | deadbeef\njest.mock('src/mod')"

	v, msg := rodaCarimbo(t, root, teste)
	if v != Fail {
		t.Fatalf("âncora ausente deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "renomeado ou removido") && !strings.Contains(msg, "renamed or removed") {
		t.Errorf("a mensagem deve explicar o que houve: %s", msg)
	}
}

// Âncora repetida torna o alvo ambíguo. O gate prefere ACUSAR a escolher uma: um
// carimbo que aponta para "alguma das duas" não prova nada.
func TestMockCarimbado_ancoraAmbiguaReprova(t *testing.T) {
	t.Run("MCSTM-B06: An anchor occurring more than once is ambiguous and fails", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase+"\n"+ancora+"\n  x: number,\n)\n")
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | deadbeef\njest.mock('src/mod')"

	v, msg := rodaCarimbo(t, root, teste)
	if v != Fail {
		t.Fatalf("âncora ambígua deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "ambígua") && !strings.Contains(msg, "ambiguous") {
		t.Errorf("a mensagem deve dizer que é ambígua: %s", msg)
	}
}

// `qtd` é a janela, e ela é FIXA no carimbo — o alcance fica à vista de quem lê, e o
// gate não precisa adivinhar onde o bloco termina (o que exigiria parser por linguagem).
func TestMockCarimbado_qtdDelimitaAJanela(t *testing.T) {
	t.Run("MCSTM-B07: The declared line count delimits the window", func(t *testing.T) {})
	// muda a ÚLTIMA linha do corpo, fora de uma janela de 2 linhas
	mudado := strings.Replace(moduloBase, "  return { month, userId }", "  return { month }", 1)
	root := escreveModulo(t, mudado)

	h2 := carimboDe(t, moduloBase, ancora, 2)
	teste2 := "// @contract: src/mod.ts | " + ancora + " | 2 | " + h2 + "\njest.mock('src/mod')"
	if v, _ := rodaCarimbo(t, root, teste2); v != Pass {
		t.Errorf("janela de 2 linhas não alcança a mudança: %v", v)
	}

	h9 := carimboDe(t, moduloBase, ancora, 9)
	teste9 := "// @contract: src/mod.ts | " + ancora + " | 9 | " + h9 + "\njest.mock('src/mod')"
	if v, _ := rodaCarimbo(t, root, teste9); v != Fail {
		t.Errorf("janela de 9 linhas deve alcançar a mudança: %v", v)
	}
}

// Sem `derived.mock_stamp` o gate pula: adotar o carimbo é decisão do projeto.
func TestMockCarimbado_semDeclaracaoPula(t *testing.T) {
	t.Run("MCSTM-B08: Without the dialect declared the gate goes quiet", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	n := mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | deadbeef"

	v, msg := checkMockStamped(teste, n, root, &mapx.Graph{}, testkit.WithComments(&config.Config{}))
	if v != Pending {
		t.Errorf("with nothing declared the gate did not check, and says so: %v", v)
	}
	if !strings.Contains(msg, "mock_detect") || !strings.Contains(msg, "opt_out") {
		t.Errorf("the message names the field and the opt-out: %s", msg)
	}
	waived := testkit.WithComments(&config.Config{Dialect: &config.Dialect{OptOut: []string{"mock_detect"}}})
	if v, _ := checkMockStamped(teste, n, root, &mapx.Graph{}, waived); v != Skip {
		t.Errorf("a waived field is the project's decision, and skips: %v", v)
	}
}

// Sem módulo REGIDO dublado não há carimbo a cobrar — aqui o grafo está vazio, então
// `src/mod` conta como externo. (A ausência de carimbo em módulo regido é Fail; ver
// TestMockCarimbado_ausenciaDeCarimboReprova.)
func TestMockCarimbado_semModuloRegidoPula(t *testing.T) {
	root := escreveModulo(t, moduloBase)
	if v, _ := rodaCarimbo(t, root, "jest.mock('src/mod', () => ({}))"); v != Skip {
		t.Errorf("dublê de módulo não-regido não exige carimbo: %v", v)
	}
}

// Módulo que não existe mais é achado com mensagem própria — não um crash.
func TestMockCarimbado_moduloInexistenteReprova(t *testing.T) {
	t.Run("MCSTM-B10: A stamp whose module no longer exists is a finding, not a crash", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	teste := "// @contract: src/sumiu.ts | " + ancora + " | 5 | deadbeef"

	v, msg := rodaCarimbo(t, root, teste)
	if v != Fail {
		t.Fatalf("módulo ausente deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "não encontrado") && !strings.Contains(msg, "not found") {
		t.Errorf("a mensagem deve nomear o problema: %s", msg)
	}
}

// grafoComMod — o módulo dublado é REGIDO pelo projeto, condição para a cobrança.
func grafoComMod() *mapx.Graph {
	return &mapx.Graph{Nodes: []mapx.Node{{ID: "src/mod.ts", Kind: mapx.KindCode}}}
}

// A metade mais importante do gate: AUSÊNCIA de carimbo é acusada, não pulada.
//
// Carimbo divergente ACUSA; carimbo ausente é SILÊNCIO — o mesmo "falha aberto" que o
// `unit-complete` existe para fechar. Se a ausência passasse, o carimbo viraria
// opcional na prática e o mecanismo protegeria só quem já escolheu ser protegido.
func TestMockCarimbado_ausenciaDeCarimboReprova(t *testing.T) {
	t.Run("MCSTM-B11: The absence of a stamp on a governed double is accused", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	teste := "jest.mock('src/mod', () => ({ useMonthlySummary: jest.fn() }))"

	v, msg := checkMockStamped(teste, mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest},
		root, grafoComMod(), cfgComCarimbo())
	if v != Fail {
		t.Fatalf("dublê sem carimbo deve reprovar: %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "sem carimbo") && !strings.Contains(msg, "without contract stamp") {
		t.Errorf("a mensagem deve nomear a ausência: %s", msg)
	}
}

// Terceiro segue de fora também aqui — o recorte é o mesmo do `mock-tipado`, senão o
// gate acusaria todo dublê de biblioteca e viraria ruído.
func TestMockCarimbado_terceiroSemCarimboNaoEhCobrado(t *testing.T) {
	t.Run("MCSTM-B09: A double of a module the project does not govern is not charged", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	teste := "jest.mock('@gorhom/bottom-sheet', () => ({ BottomSheet: 'View' }))"

	if v, msg := checkMockStamped(teste, mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest},
		root, grafoComMod(), cfgComCarimbo()); v != Skip {
		t.Errorf("dublê de fora do projeto não exige carimbo: %v (%s)", v, msg)
	}
}

// Carimbo presente e correto satisfaz a cobrança de ausência E a de correspondência.
func TestMockCarimbado_carimboPresenteSatisfazAmbas(t *testing.T) {
	t.Run("MCSTM-B12: A stamp present and correct satisfies both charges", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	h := carimboDe(t, moduloBase, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h +
		"\njest.mock('src/mod', () => ({ useMonthlySummary: jest.fn() }))"

	if v, msg := checkMockStamped(teste, mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest},
		root, grafoComMod(), cfgComCarimbo()); v != Pass {
		t.Errorf("dublê carimbado e correspondente deve passar: %v (%s)", v, msg)
	}
}

// Regex inválido é erro de CONFIGURAÇÃO e falha ALTO. Silenciá-lo faria o gate varrer
// zero dublês e reportar verde — o pior desfecho possível num medidor.
func TestMockCarimbado_detectorInvalidoReprova(t *testing.T) {
	t.Run("MCSTM-B13: A dialect regex that does not compile fails loudly", func(t *testing.T) {})
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{MockDetect: `jest\.mock\(([`}})
	v, msg := checkMockStamped("jest.mock('src/mod')",
		mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}, t.TempDir(), grafoComMod(), cfg)
	if v != Fail {
		t.Fatalf("padrão que não compila deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "não compila") && !strings.Contains(msg, "does not compile") {
		t.Errorf("a mensagem deve dizer que o padrão é inválido: %s", msg)
	}
}

// Sem grupo de captura o gate não sabe QUAL módulo foi dublado — é config incompleta,
// não arquivo defeituoso.
func TestMockCarimbado_detectorSemCapturaReprova(t *testing.T) {
	t.Run("MCSTM-B14: A dialect regex with no capture group fails", func(t *testing.T) {})
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{MockDetect: `jest\.mock`}})
	v, msg := checkMockStamped("jest.mock('src/mod')",
		mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}, t.TempDir(), grafoComMod(), cfg)
	if v != Fail {
		t.Fatalf("padrão sem captura deve reprovar: %v", v)
	}
	if !strings.Contains(msg, "grupo de captura") && !strings.Contains(msg, "capture group") {
		t.Errorf("a mensagem deve dizer o que falta: %s", msg)
	}
}

// O detector é do PROJETO: um dialeto diferente (Python) é reconhecido igual, desde que
// declarado. É o que torna o carimbo de fato agnóstico.
func TestMockCarimbado_detectorDeOutroDialeto(t *testing.T) {
	t.Run("MCSTM-B15: Another ecosystem's dialect is charged the same way", func(t *testing.T) {})
	cfg := testkit.WithComments(&config.Config{Derived: &config.Derived{
		MockDetect: `(?:mock\.)?patch\(['"]([^'"]+)`,
	}})
	root := escreveModulo(t, moduloBase)
	v, msg := checkMockStamped("@patch('src/mod')\ndef test_x(): pass",
		mapx.Node{ID: "x_test.py", Kind: mapx.KindTest}, root, grafoComMod(), cfg)
	if v != Fail {
		t.Fatalf("dublê Python sem carimbo deve reprovar: %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "sem carimbo") && !strings.Contains(msg, "without contract stamp") {
		t.Errorf("mesma cobrança, outro dialeto: %s", msg)
	}
}

// Nó que não é teste não é assunto deste gate: só o teste declara dublê.
func TestMockCarimbado_naoTesteNaoTemVeredito(t *testing.T) {
	t.Run("MCSTM-B01: An artifact that is not a test leaves without a verdict", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	teste := "jest.mock('src/mod', () => ({}))"
	for _, k := range []mapx.Kind{mapx.KindSpec, mapx.KindCode, mapx.KindFeature} {
		v, _ := checkMockStamped(teste, mapx.Node{ID: "x.ts", Kind: k}, root, grafoComMod(), cfgComCarimbo())
		if v != Skip {
			t.Errorf("kind %v: quer Skip, obteve %v", k, v)
		}
	}
}

// O gate RECALCULA — não valida formato. O carimbo aqui está bem formado e estava
// certo quando foi escrito; o módulo mudou depois. Se o gate só conferisse formato,
// ele passaria, e o carimbo passaria a certificar a si mesmo.
func TestMockCarimbado_recalculaEmVezDeValidarFormato(t *testing.T) {
	t.Run("MCSTM-I01: The gate recomputes the hash instead of validating the stamp's format", func(t *testing.T) {})
	h := carimboDe(t, moduloBase, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h + "\njest.mock('src/mod')"

	// Com o módulo original: passa — o carimbo é bem formado E corresponde.
	if v, msg := rodaCarimbo(t, escreveModulo(t, moduloBase), teste); v != Pass {
		t.Fatalf("carimbo correto devia passar: %v (%s)", v, msg)
	}

	// MESMO carimbo, mesmo formato, módulo alterado depois: reprova.
	mudado := strings.Replace(moduloBase, "return { month, userId }", "return { month, userId, extra: 1 }", 1)
	v, msg := rodaCarimbo(t, escreveModulo(t, mudado), teste)
	if v != Fail {
		t.Fatalf("o carimbo bem formado não basta — o gate recalcula: %v (%s)", v, msg)
	}
}

// A ligação dublê↔carimbo é pelo CAMINHO, casado por sufixo sem extensão: o dublê
// vem por alias (`@/mod`) e o carimbo por caminho de disco (`src/mod.ts`). São o
// mesmo arquivo, e exigir um resolvedor de alias seria específico do ecossistema.
func TestMockCarimbado_ligaDubleAoCarimboPeloCaminho(t *testing.T) {
	t.Run("MCSTM-I02: The double and the stamp are tied by the module's path", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	h := carimboDe(t, moduloBase, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h +
		"\njest.mock('@app/src/mod', () => ({ useMonthlySummary: jest.fn() }))"

	v, msg := checkMockStamped(teste, mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest},
		root, grafoComMod(), cfgComCarimbo())
	if v != Pass {
		t.Fatalf("alias e caminho de disco descrevem o mesmo arquivo: %v (%s)", v, msg)
	}
}

// Falha de CONFIGURAÇÃO reprova; decisão do PROJETO pula. A diferença é se alguém
// ESCOLHEU o silêncio — regex quebrado e regex sem captura são defeito, dialeto não
// declarado é escolha.
func TestMockCarimbado_configDefeituosaReprovaEscolhaPula(t *testing.T) {
	t.Run("MCSTM-I03: A configuration fault fails and a project decision skips", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	teste := "jest.mock('src/mod', () => ({}))"
	n := mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}

	casos := []struct {
		nome string
		cfg  *config.Config
		quer Verdict
	}{
		{"regex que não compila", testkit.WithComments(&config.Config{Derived: &config.Derived{MockDetect: `jest\.mock\(([`}}), Fail},
		{"regex sem captura", testkit.WithComments(&config.Config{Derived: &config.Derived{MockDetect: `jest\.mock`}}), Fail},
		{"dialeto não declarado", testkit.WithComments(&config.Config{Derived: &config.Derived{}}), Pending},
		{"dialeto dispensado", testkit.WithComments(&config.Config{Derived: &config.Derived{}, Dialect: &config.Dialect{OptOut: []string{"mock_detect"}}}), Skip},
	}
	for _, c := range casos {
		if v, msg := checkMockStamped(teste, n, root, grafoComMod(), c.cfg); v != c.quer {
			t.Errorf("%s: quer %v, obteve %v (%s)", c.nome, c.quer, v, msg)
		}
	}
}

// O carimbo é HASH DE TEXTO, e é por isso que ele pega o que um extrator de
// assinatura não pegaria: uma constante mudada DENTRO do corpo, sem tocar a
// assinatura. E pega sem precisar existir uma vez por linguagem.
func TestMockCarimbado_pegaMudancaSoNoCorpo(t *testing.T) {
	t.Run("MCSTM-X01: The gate does not interpret the code of the stamped module", func(t *testing.T) {})
	h := carimboDe(t, moduloBase, ancora, 5)
	// A assinatura fica IDÊNTICA; só o corpo muda.
	soCorpo := strings.Replace(moduloBase, "  return { month, userId }", "  return { month, userId, v: 2 }", 1)
	if !strings.Contains(soCorpo, ancora) {
		t.Fatal("a assinatura devia continuar idêntica no fixture")
	}
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + h + "\njest.mock('src/mod')"

	v, msg := rodaCarimbo(t, escreveModulo(t, soCorpo), teste)
	if v != Fail {
		t.Fatalf("mudança só no corpo devia ser acusada — hash de texto alcança: %v (%s)", v, msg)
	}
}

// Sem dialeto declarado o gate PULA, não passa. Num ecossistema onde o dublê não é
// uma chamada detectável (em Go é uma interface satisfeita, não há o que detectar),
// reportar verde sobre o que não se conferiu seria a pior falha de um medidor.
func TestMockCarimbado_semDialetoPulaEmVezDePassar(t *testing.T) {
	t.Run("MCSTM-X02: The gate carries no built-in dialect for detecting doubles", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	// Um dublê de módulo REGIDO, que sob o dialeto declarado seria Fail por ausência.
	teste := "jest.mock('src/mod', () => ({ useMonthlySummary: jest.fn() }))"
	n := mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest}

	v, _ := checkMockStamped(teste, n, root, grafoComMod(), testkit.WithComments(&config.Config{}))
	if v != Pending {
		t.Fatalf("with no dialect declared the gate is pending; green would be a lie: %v", v)
	}
	// E com o dialeto declarado, o MESMO arquivo é cobrado — prova de que o Skip
	// vem da ausência de declaração, não da ausência de dublê.
	if v2, _ := checkMockStamped(teste, n, root, grafoComMod(), cfgComCarimbo()); v2 != Fail {
		t.Fatalf("com dialeto declarado o mesmo arquivo devia ser cobrado: %v", v2)
	}
}

// A ausência de carimbo NÃO é afrouxada para acomodar legado. Desenhar pelo projeto
// antigo transformaria um problema de migração em propriedade permanente do
// framework: todo projeto futuro herdaria a frouxidão.
func TestMockCarimbado_ausenciaNaoEhAfrouxadaPorLegado(t *testing.T) {
	t.Run("MCSTM-X03: The gate does not skip the absence of a stamp to accommodate legacy code", func(t *testing.T) {})
	root := escreveModulo(t, moduloBase)
	// Vários dublês sem carimbo de uma vez — a forma que o legado tem.
	teste := "jest.mock('src/mod', () => ({}))\njest.mock('src/mod', () => ({}))\n"
	v, msg := checkMockStamped(teste, mapx.Node{ID: "x.test.ts", Kind: mapx.KindTest},
		root, grafoComMod(), cfgComCarimbo())
	if v != Fail {
		t.Fatalf("volume de achados não afrouxa a régua: %v (%s)", v, msg)
	}
	if !strings.Contains(msg, "src/mod") {
		t.Errorf("o achado devia nomear o módulo sem carimbo; msg = %q", msg)
	}
}

// O hash é TRUNCADO de propósito: ele mora numa linha de comentário e é lido por
// humano. A comparação é sobre o valor truncado, não sobre o digest inteiro.
func TestMockCarimbado_hashEhTruncadoParaLeituraHumana(t *testing.T) {
	t.Run("MCSTM-X04: The gate does not guarantee cryptographic strength", func(t *testing.T) {})
	h := snippetHash("qualquer trecho")
	if len(h) != 8 {
		t.Fatalf("o carimbo devia ser curto o bastante para caber num comentário: %q", h)
	}
	root := escreveModulo(t, moduloBase)
	certo := carimboDe(t, moduloBase, ancora, 5)
	teste := "// @contract: src/mod.ts | " + ancora + " | 5 | " + certo + "\njest.mock('src/mod')"
	if v, msg := rodaCarimbo(t, root, teste); v != Pass {
		t.Fatalf("a comparação é sobre o valor truncado: %v (%s)", v, msg)
	}
	// E um valor truncado diferente reprova — o truncamento não cega o gate.
	errado := "// @contract: src/mod.ts | " + ancora + " | 5 | 00000000\njest.mock('src/mod')"
	if v, _ := rodaCarimbo(t, root, errado); v != Fail {
		t.Fatalf("truncar não pode cegar a comparação: %v", v)
	}
}

// A MODULE WITH A DOT IN ITS NAME (`auth.store`). The gate used to strip an "extension"
// from the specifier and cut part of the name, so a stamp on `auth.store.ts` never matched
// the double of `@/src/stores/auth.store`. Measured after stamping a real project: 93
// tests still failed as "double without stamp", all like this.
func TestGenerateStamps_moduleWithADotInItsName(t *testing.T) {
	t.Run("MCSTM-B16: A module with a dot in its name is matched to its stamp", func(t *testing.T) {})
	test := "jest.mock('@/src/stores/auth.store')\n"
	root, g := stampProject(t, map[string]string{"src/stores/auth.store.ts": realHooks, "src/Home.test.tsx": test})
	out, written, _, err := GenerateStamps(test, "src/Home.test.tsx", root, g, stampCfg())
	if err != nil || len(written) != 1 {
		t.Fatalf("expected one stamp: %v %v", written, err)
	}
	if v, msg := checkMockStamped(out, mapx.Node{ID: "src/Home.test.tsx", Kind: mapx.KindTest}, root, g, stampCfg()); v != Pass {
		t.Errorf("the stamp on auth.store.ts does not satisfy the double of auth.store: %v / %s", v, msg)
	}
}

// WHOEVER CHANGES A MODULE SEES THE DOUBLES IT BREAKS. TestsStamping finds the tests whose
// stamps point at a file, so check --changed <module> checks them in the same commit; the
// drift message names the module file, so the author knows which change caused it.
func TestTestsStamping_findsTheDoublesOfAChangedModule(t *testing.T) {
	t.Run("MCSTM-B17: Changing a module checks the doubles stamped against it", func(t *testing.T) {})
	test := "jest.mock('@/src/hooks/balance', () => ({\n  useBalance: jest.fn(),\n}))\n\nit('shows', () => {})\n"
	other := "jest.mock('@/src/hooks/other', () => ({}))\nit('x', () => {})\n"
	root, g := stampProject(t, map[string]string{
		"apps/mobile/src/hooks/balance.ts":       realHooks,
		"apps/mobile/src/hooks/other.ts":         "export function other() {}\n",
		"apps/mobile/src/screens/Home.test.tsx":  test,
		"apps/mobile/src/screens/Other.test.tsx": other,
	})
	testID := "apps/mobile/src/screens/Home.test.tsx"
	stamped, _, _, err := GenerateStamps(test, testID, root, g, stampCfg())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, testID), []byte(stamped), 0o644); err != nil {
		t.Fatal(err)
	}

	got := TestsStamping(g, root, "apps/mobile/src/hooks/balance.ts")
	if len(got) != 1 || got[0] != testID {
		t.Fatalf("the test stamping balance.ts should be found, and only it: %v", got)
	}
	t.Run("MCSTM-B26: The stamp index reads each test once and answers every module", func(t *testing.T) {
		idx := StampIndex(g, root)
		if got := idx.Tests("apps/mobile/src/hooks/balance.ts"); len(got) != 1 || got[0] != testID {
			t.Errorf("the index names the stamping test: %v", got)
		}
		if got := idx.Tests("apps/mobile/src/hooks/other.ts"); len(got) != 0 {
			t.Errorf("no stamp points at other.ts: %v", got)
		}
		if got := idx.Tests(""); got != nil {
			t.Errorf("no file, no tests: %v", got)
		}
	})
	if got := TestsStamping(g, root, "apps/mobile/src/hooks/other.ts"); len(got) != 0 {
		t.Errorf("no stamp points at other.ts (its double is unstamped): %v", got)
	}

	changed := strings.Replace(realHooks, "['balance', id]", "['balance', id, 'v2']", 1)
	if err := os.WriteFile(filepath.Join(root, "apps/mobile/src/hooks/balance.ts"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	v, msg := checkMockStamped(stamped, mapx.Node{ID: testID, Kind: mapx.KindTest}, root, g, stampCfg())
	if v != Fail || !strings.Contains(msg, "apps/mobile/src/hooks/balance.ts") {
		t.Errorf("the drift must fail and name the module file, got %v: %s", v, msg)
	}
}

// anchors stamp --refresh <module>: whoever changes a function refreshes the stamps that
// point at it and gets, in the answer, the doubles that reproduced the old contract. A
// stamp whose anchor is gone is not refreshed — only a person can say what it now stands
// for.
func TestRefreshStamps(t *testing.T) {
	t.Run("MCSTM-B18: The author of a change refreshes the stamps and gets the doubles to adjust", func(t *testing.T) {})
	test := "jest.mock('@/src/hooks/balance', () => ({\n  useBalance: jest.fn(),\n  useLimits: jest.fn(),\n}))\n\nit('shows', () => {})\n"
	root, g := stampProject(t, map[string]string{
		"apps/mobile/src/hooks/balance.ts":      realHooks,
		"apps/mobile/src/screens/Home.test.tsx": test,
	})
	testID := "apps/mobile/src/screens/Home.test.tsx"
	stamped, written, _, err := GenerateStamps(test, testID, root, g, stampCfg())
	if err != nil || len(written) != 2 {
		t.Fatalf("expected two stamps: %v %v", written, err)
	}
	if err := os.WriteFile(filepath.Join(root, testID), []byte(stamped), 0o644); err != nil {
		t.Fatal(err)
	}
	mod := filepath.Join(root, "apps/mobile/src/hooks/balance.ts")
	node := mapx.Node{ID: testID, Kind: mapx.KindTest}

	// useBalance changes; useLimits does not.
	changed := strings.Replace(realHooks, "['balance', id]", "['balance', id, 'v2']", 1)
	if err := os.WriteFile(mod, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}

	// Dry run: reports, writes nothing.
	got, err := RefreshStamps(g, root, "apps/mobile/src/hooks/balance.ts", false, testkit.WithComments(nil))
	if err != nil || len(got) != 1 || got[0].Anchor != "export function useBalance(id) {" || got[0].New == "" || got[0].New == got[0].Old {
		t.Fatalf("only the useBalance stamp diverges, with a new hash: %+v %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, testID)); string(b) != stamped {
		t.Error("a dry run wrote the test")
	}

	// Write: the stamp is updated and the gate passes again.
	if _, err := RefreshStamps(g, root, "apps/mobile/src/hooks/balance.ts", true, testkit.WithComments(nil)); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, testID))
	if v, msg := checkMockStamped(string(b), node, root, g, stampCfg()); v != Pass {
		t.Fatalf("after the refresh the stamps match the module: %v %s", v, msg)
	}

	// The member is renamed: the anchor is gone, and the stamp is NOT refreshed.
	renamed := strings.Replace(changed, "export function useBalance(id) {", "export function useSaldo(id) {", 1)
	if err := os.WriteFile(mod, []byte(renamed), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ = RefreshStamps(g, root, "apps/mobile/src/hooks/balance.ts", true, testkit.WithComments(nil))
	if len(got) != 1 || got[0].Err == "" || got[0].New != "" {
		t.Errorf("a stamp whose anchor is gone must be reported, not refreshed: %+v", got)
	}
}

func TestMockStamped_Errors(t *testing.T) {
	t.Run("MCSTM-E01: A stamp with a non-positive line count is not a stamp", func(t *testing.T) {
		root, g := stampProject(t, map[string]string{"src/hooks/balance.ts": realHooks})
		test := "// @contract: src/hooks/balance.ts | export function useBalance(id) { | 0 | deadbeef\n" +
			"jest.mock('@/src/hooks/balance', () => ({ useBalance: jest.fn() }))\n"
		v, msg := checkMockStamped(test, mapx.Node{ID: "src/Home.test.tsx", Kind: mapx.KindTest}, root, g, stampCfg())
		if v != Fail || !strings.Contains(msg, "without contract stamp") {
			t.Fatalf("a zero-line stamp must leave the double charged as unstamped, got %v: %s", v, msg)
		}
	})

	t.Run("MCSTM-E02: A test missing from disk is left out of the doubles of a changed module", func(t *testing.T) {
		test := "// @contract: src/hooks/balance.ts | export function useBalance(id) { | 3 | deadbeef\n"
		root, g := stampProject(t, map[string]string{"src/hooks/balance.ts": realHooks, "src/Home.test.tsx": test})
		g.Nodes = append(g.Nodes, mapx.Node{ID: "src/Gone.test.tsx", Kind: mapx.KindTest})
		got := TestsStamping(g, root, "src/hooks/balance.ts")
		if len(got) != 1 || got[0] != "src/Home.test.tsx" {
			t.Fatalf("the missing test is left out and the present one still found: %v", got)
		}
	})
}

func TestStampedModules(t *testing.T) {
	t.Run("MCSTM-B19: The modules a test's stamps point at", func(t *testing.T) {})
	test := "// @contract: src/b.ts | export function b( | 3 | 0000aaaa\n" +
		"// @contract: src/a.ts | export function a( | 2 | 0000bbbb\n" +
		"// @contract: src/b.ts | export function c( | 1 | 0000cccc\n"
	if got := StampedModules(test); strings.Join(got, ",") != "src/b.ts,src/a.ts" {
		t.Errorf("each module once, in order, got %v", got)
	}
	if got := StampedModules("it('x')\n"); len(got) != 0 {
		t.Errorf("no stamp, no module, got %v", got)
	}
}

func TestRefreshHeldStamps_onlyTheOnesThatHeld(t *testing.T) {
	t.Run("MCSTM-B20: The stamps that held before a mechanical rewrite are refreshed after it, and a stamp already stale stays stale", func(t *testing.T) {})
	root := t.TempDir()
	mod := "export const a = 1 // LOGI-B01\nexport const b = 2\n"
	if err := os.WriteFile(filepath.Join(root, "m.ts"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	good := snippetHash("export const a = 1 // LOGI-B01")
	test := "// @contract: m.ts | export const a = 1 // LOGI-B01 | 1 | " + good + "\n" +
		"// @contract: m.ts | export const b = 2 | 1 | deadbeef\n"
	held := StampsHolding(root, test, testkit.WithComments(nil))
	if !held["m.ts|"+good] || held["m.ts|deadbeef"] || len(held) != 1 {
		t.Fatalf("only the stamp that matches holds: %v", held)
	}
	// the rewrite widens the code in the module and in the stamp's anchor line
	if err := os.WriteFile(filepath.Join(root, "m.ts"), []byte(strings.ReplaceAll(mod, "LOGI-", "LOGIN-")), 0o644); err != nil {
		t.Fatal(err)
	}
	test = strings.ReplaceAll(test, "LOGI-", "LOGIN-")
	out, n := RefreshHeldStamps(root, test, held, testkit.WithComments(nil))
	want := snippetHash("export const a = 1 // LOGIN-B01")
	if n != 1 || !strings.Contains(out, "| 1 | "+want+"\n") || !strings.Contains(out, "| 1 | deadbeef") {
		t.Errorf("the held stamp follows, the stale one stays (%d):\n%s", n, out)
	}
}

func TestMockCarimbado_chainFlagsChangeNoContract(t *testing.T) {
	t.Run("MCSTM-B21: The chain's flags change no contract: a stamp holds when a dependency flag joins its anchor line or a used-by or kinded dependency line joins its block, a stamp taken over the flags holds too, and a real change still fails", func(t *testing.T) {})
	imp := "import React, { useEffect } from 'react'"
	before := imp + "\n\n" + moduloBase
	hImport := carimboDe(t, before, imp, 1)
	hFunc := carimboDe(t, before, ancora, 5)
	// The chain's --fix: a flag at the end of the import, a used-by line above the symbol,
	// inside the stamped block of the import's neighbour.
	after := strings.Replace(before, imp, imp+" // @dep: REACT", 1)
	after = strings.Replace(after, ancora, "// @used-by: ARNAA, WLLTW\n// @dep[api]: profile.get\n"+ancora, 1)
	root := escreveModulo(t, after)
	teste := "// @contract: src/mod.ts | " + imp + " | 1 | " + hImport + "\n" +
		"// @contract: src/mod.ts | " + ancora + " | 5 | " + hFunc + "\njest.mock('src/mod')"
	if v, msg := rodaCarimbo(t, root, teste); v != Pass {
		t.Errorf("the flags change no contract: %v (%s)", v, msg)
	}
	// A stamp taken while the flag was already on the line, as written, holds too.
	withFlag := imp + " // @dep: REACT"
	hWritten := carimboDe(t, after, withFlag, 1)
	if v, msg := rodaCarimbo(t, root, "// @contract: src/mod.ts | "+withFlag+" | 1 | "+hWritten+"\njest.mock('src/mod')"); v != Pass {
		t.Errorf("a stamp taken over the flags holds: %v (%s)", v, msg)
	}
	// A real change to the stamped block still fails.
	changed := strings.Replace(after, "  userId?: string,\n", "  userId: string,\n", 1)
	root2 := escreveModulo(t, changed)
	if v, _ := rodaCarimbo(t, root2, teste); v != Fail {
		t.Errorf("a real change still fails: %v", v)
	}
}

func TestMockCarimbado_inlineBlockFlagChangesNoContract(t *testing.T) {
	t.Run("MCSTM-B22: A flag in a block comment inside a line — the navigation fixer's form on a JSX line — changes no contract, and the code after it stays in the snippet", func(t *testing.T) {})
	jsx := "export function Card({ onOpen }) {\n  return <Pressable onPress={() => nav.navigate('Detail')}>\n}\n"
	h := carimboDe(t, jsx, "export function Card({ onOpen }) {", 3)
	flagged := strings.Replace(jsx, "nav.navigate('Detail')}>", "nav.navigate('Detail') /* @navigates: DETLS */}>", 1)
	root := escreveModulo(t, flagged)
	teste := "// @contract: src/mod.ts | export function Card({ onOpen }) { | 3 | " + h + "\njest.mock('src/mod')"
	if v, msg := rodaCarimbo(t, root, teste); v != Pass {
		t.Errorf("the inline flag changes no contract: %v (%s)", v, msg)
	}
	// What follows the comment is code: changing it still fails.
	changed := strings.Replace(flagged, "*/}>", "*/} disabled>", 1)
	if v, _ := rodaCarimbo(t, escreveModulo(t, changed), teste); v != Fail {
		t.Errorf("a change after the comment is a change: %v", v)
	}
}

func TestMockStamped_writerAndGateResolveAlike(t *testing.T) {
	t.Run("MCSTM-B23: The stamp the writer wrote covers an aliased module and a directory's index", func(t *testing.T) {})
	test := "jest.mock('@app/shared/seal/seal', () => ({ renderSealSvg: jest.fn() }))\n" +
		"jest.mock('@backend/functions/run-audits/evaluators')\n"
	testID := "apps/landing/src/Badge.test.tsx"
	root, g := stampProject(t, map[string]string{
		"packages/shared/src/seal/seal.ts":                          "export function renderSealSvg(o) {\n  return ''\n}\n",
		"packages/backend/functions/run-audits/evaluators/index.ts": "export function evaluate() {\n  return 1\n}\n",
		testID: test,
	})
	cfg := stampCfg()
	cfg.Dialect.ImportResolve.Extensions = []string{".ts", "/index.ts"}
	cfg.Dialect.ImportResolve.Aliases["@app/shared/"] = "packages/shared/src/"
	out, written, skipped, err := GenerateStamps(test, testID, root, g, cfg)
	if err != nil || len(written) != 2 || len(skipped) != 0 {
		t.Fatalf("both doubles are stamped: %+v %+v %v", written, skipped, err)
	}
	if v, msg := checkMockStamped(out, mapx.Node{ID: testID, Kind: mapx.KindTest}, root, g, cfg); v != Pass {
		t.Errorf("what the writer stamped is what the gate finds: %v / %s", v, msg)
	}
}

func TestMockStamped_onlyCommentsMoved(t *testing.T) {
	t.Run("MCSTM-B24: A stamp holds when its block changed only in comments since the version it was taken at", func(t *testing.T) {})
	hooks := strings.Replace(realHooks, "export function useBalance(id) {\n", "export function useBalance(id) {\n  // BLNCH-B01: loads the balance\n", 1)
	test := "jest.mock('@/src/hooks/balance', () => ({\n  useBalance: jest.fn(),\n  useLimits: jest.fn(),\n}))\n\nit('shows', () => {})\n"
	root, g := stampProject(t, map[string]string{"apps/mobile/src/hooks/balance.ts": hooks, "apps/mobile/src/screens/Home.test.tsx": test})
	testID := "apps/mobile/src/screens/Home.test.tsx"
	stamped, _, _, err := GenerateStamps(test, testID, root, g, stampCfg())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, testID), []byte(stamped), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "base"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	mod := filepath.Join(root, "apps/mobile/src/hooks/balance.ts")
	node := mapx.Node{ID: testID, Kind: mapx.KindTest}
	for name, c := range map[string]struct {
		body string
		want Verdict
	}{
		"a comment edited":          {strings.Replace(hooks, "// BLNCH-B01:", "// BLNCH-B01/BLNCH-A01:", 1), Pass},
		"a comment at a line's end": {strings.Replace(hooks, "fetchBalance(id))", "fetchBalance(id)) // BLNCH-S01", 1), Pass},
		"a comment line added":      {strings.Replace(hooks, "  return useQuery(['balance'", "  // BLNCH-E01: the error\n  return useQuery(['balance'", 1), Pass},
		"the code changed":          {strings.Replace(hooks, "['balance', id]", "['balance', id, 'v2']", 1), Fail},
	} {
		if err := os.WriteFile(mod, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if v, msg := checkMockStamped(stamped, node, root, g, stampCfg()); v != c.want {
			t.Errorf("%s: want %v, got %v %s", name, c.want, v, msg)
		}
	}
}

func TestMockStamped_holdsInAMergeInProgress(t *testing.T) {
	t.Run("MCSTM-B25: A stamp holds in the merge that brings its branch in", func(t *testing.T) {})
	hooks := strings.Replace(realHooks, "export function useBalance(id) {\n", "export function useBalance(id) {\n  // BLNCH-B01: loads the balance\n", 1)
	test := "jest.mock('@/src/hooks/balance', () => ({\n  useBalance: jest.fn(),\n  useLimits: jest.fn(),\n}))\n\nit('shows', () => {})\n"
	testID := "apps/mobile/src/screens/Home.test.tsx"
	modID := "apps/mobile/src/hooks/balance.ts"
	root, g := stampProject(t, map[string]string{"README.md": "base\n"})
	git := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	write := func(rel, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", ".")
	git("commit", "-qm", "base")
	git("checkout", "-qb", "feature")
	write(modID, hooks)
	write(testID, test)
	g.Nodes = append(g.Nodes, mapx.Node{ID: modID, Kind: mapx.KindCode}, mapx.Node{ID: testID, Kind: mapx.KindTest})
	root2, g2 := root, g
	stamped, _, _, err := GenerateStamps(test, testID, root2, g2, stampCfg())
	if err != nil {
		t.Fatal(err)
	}
	write(testID, stamped)
	git("add", ".")
	git("commit", "-qm", "stamped")
	write(modID, strings.Replace(hooks, "// BLNCH-B01:", "// BLNCH-B01/BLNCH-A01:", 1))
	git("commit", "-qam", "a comment edited")
	git("checkout", "-q", "main")
	git("merge", "--no-ff", "--no-commit", "feature")
	node := mapx.Node{ID: testID, Kind: mapx.KindTest}
	if v, msg := checkMockStamped(stamped, node, root2, g2, stampCfg()); v != Pass {
		t.Errorf("the stamp holds in the open merge as on its branch: %v %s", v, msg)
	}
}
