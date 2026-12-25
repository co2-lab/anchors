// @anchors
//   code: BLMPB
//   ref: GRBLG

package mapx

import (
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/scan"
)

// Build monta o grafo a partir dos arquivos escaneados E da Estrutura declarada
// (a config). O CLI não sabe mais nada sobre TS/TSX ou spec.md — tudo vem da
// config (STRUCTURE §2.1: a Estrutura é o grafo virtual; o mapa é sua projeção).
//
// Arestas por origem:
//   - convention: co-location dos derivados (config.Derived) — spec→código,
//     spec→feature, feature→teste, seguindo os templates de caminho.
//   - inferred (por código de cenário): liga encarnações de um requisito onde a
//     co-location NÃO alcança (cross-target). Tipo = a relação real (tested-by),
//     não references.
//   - declared (governs): as arestas verticais de alto grau, da config.Governs.
//
// Build monta o grafo. `updatedAt` mapeia caminho→data do último commit (o carimbo
// de alteração, TRACEABILITY §rev/updated_at) — vem do git, resolvido pelo chamador
// (o mapx não invoca git para não acoplar). Pode ser nil (updated_at fica vazio).
func Build(files []scan.File, cfg *config.Config, updatedAt map[string]string) *Graph {
	g := &Graph{Version: FormatoAtual, ConfigRev: cfg.Rev()}
	// A identidade de um artefato DERIVADO vem da âncora irmã, não do texto dele. Montado
	// antes do laço porque a âncora pode aparecer depois na lista.
	ancoraDeDerivado := anchorCodeByDerived(files, cfg)
	for _, f := range files {
		var tags []string
		var regime string
		if l, ok := cfg.Layers[f.Layer]; ok {
			tags = l.Tags
			regime = l.Regime
		}
		g.Nodes = append(g.Nodes, Node{
			ID:            f.Path,
			Kind:          Kind(f.Kind),
			UpdatedAt:     updatedAt[f.Path],
			Layer:         f.Layer,
			Parent:        f.Parent,
			Upstream:      f.Upstream,
			External:      f.External,
			Support:       f.Support,
			Revises:       f.Revises,
			Code:          nodeCode(f, ancoraDeDerivado),
			FileCode:      f.HeaderCode,
			CodeDeclarado: declaredCode(f),
			Tags:          tags,
			Regime:        regime,
			NoPropagation: f.NoPropagation,
			SharedCode:    f.SharedCode,
			Needs:         f.Needs,
			OutRows:       f.OutRows,
			Items:         f.Items,
			ItemsError:    f.ItemsError,
			ContractUses:  f.ContractUses,
			Architecture:  f.Architecture,
			Records:       f.Records,
			RecordCites:   f.RecordCites,
			Resources:     resourcesOf(f),
		})
		g.Nodes[len(g.Nodes)-1].setEvidence(f.Rev, f.Evidence)
	}
	assertedRows(g, files)
	doubledFiles(g, files, cfg)

	colo := colocationEdges(files, cfg)
	g.Edges = append(g.Edges, colo...)
	g.Edges = append(g.Edges, scenarioEdges(files, colo)...)
	g.Edges = append(g.Edges, refSpecifiesEdges(files, colo)...)
	g.Edges = append(g.Edges, governsEdges(files, cfg)...)
	g.Edges = append(g.Edges, dependsOnEdges(files)...)
	g.Edges = append(g.Edges, flagEdges(files, cfg)...)
	g.Edges = append(g.Edges, seedEdges(files)...)
	g.Edges = append(g.Edges, captureEdges(files, cfg)...)
	unitLayerTags(g, files)
	g.Edges = append(g.Edges, composesEdges(files)...)
	g.Edges = append(g.Edges, readsFromEdges(files)...)
	g.Edges = append(g.Edges, itemEdges(g)...)
	mentionsEdges(g, files)
	applyFreezes(g, files, ancoraDeDerivado, cfg)

	sortGraph(g)
	return g
}

// doubledFiles writes, on each test, the code files its doubles replace: each specifier
// resolved as the dependency chain resolves an import (Modules.File). A specifier that names no
// file of the project — a third party's — or several the test's folder does not decide between
// stops nothing: the proof keeps every file it reaches, which stales it more, never less.
func doubledFiles(g *Graph, files []scan.File, cfg *config.Config) {
	m := g.Modules()
	at := map[string]int{}
	for i, n := range g.Nodes {
		at[n.ID] = i
	}
	for _, f := range files {
		if len(f.Doubles) == 0 {
			continue
		}
		seen := map[string]bool{}
		var out []string
		for _, spec := range f.Doubles {
			if file, _ := m.File(spec, f.Path, cfg.DialectAt(f.Path)); file != "" && file != f.Path && !seen[file] {
				seen[file] = true
				out = append(out, file)
			}
		}
		sort.Strings(out)
		if i, ok := at[f.Path]; ok {
			g.Nodes[i].Doubles = out
		}
	}
}

// resourcesOf are the resources a file's kinded dependency flags name, `kind:name`, sorted.
func resourcesOf(f scan.File) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range f.CodeDeps {
		if d.Kind == "" || d.Name == "" || d.Kind == scan.TypeDepKind {
			continue
		}
		k := d.Kind + ":" + d.Name
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// assertedRows ties each test to the navigation rows it asserts: the Out rows of the rules
// it cites. A rule names its row in one spec; a code no Out table holds asserts nothing.
func assertedRows(g *Graph, files []scan.File) {
	rowSpec := map[string]string{}
	for _, f := range files {
		for rule := range f.OutRows {
			rowSpec[rule] = f.Path
		}
	}
	if len(rowSpec) == 0 {
		return
	}
	for i, f := range files {
		if f.Kind != string(KindTest) {
			continue
		}
		seen := map[string]bool{}
		for _, c := range f.Codes {
			if spec, ok := rowSpec[c]; ok && !seen[c] {
				seen[c] = true
				g.Nodes[i].Asserts = append(g.Nodes[i].Asserts, OutRowKey(spec, c))
			}
		}
		sort.Strings(g.Nodes[i].Asserts)
	}
}

// dependsOnEdges constrói as arestas de REÚSO entre camadas (SPEC_TYPES §5): de cada
// spec consumidora que declarou uma Tabela de Dependências, uma aresta `depends-on`
// para o ARQUIVO de cada linha, carregando Method e o código local (DEPn) como
// metadados. Origem `declared` (a spec afirma a dependência; não é co-location nem
// inferência). Só liga a um alvo que EXISTE no grafo — uma linha que aponta arquivo
// inexistente vira aresta morta que o anti-drift do mapa (TRACEABILITY §"não mentir")
// acusa depois; aqui a omitimos para não poluir o grafo com nós fantasma.
func dependsOnEdges(files []scan.File) []Edge {
	exists := map[string]bool{}
	for _, f := range files {
		exists[f.Path] = true
	}
	var edges []Edge
	for _, f := range files {
		for _, d := range f.Deps {
			if d.File == "" || !exists[d.File] {
				continue
			}
			edges = append(edges, Edge{
				From:   f.Path,
				To:     d.File,
				Type:   EdgeDependsOn,
				Origin: OriginDeclared,
				Method: d.Method,
				Dep:    d.Code,
			})
		}
	}
	return edges
}

// seedEdges liga cada PLANO às specs que ele semeia.
//
// Sem elas o plano é órfão do grafo: `anchors impact` respondia "nenhum filho depende
// dele" sobre um plano que nomeia 11 specs, e mudar o plano não propagava para nada — o
// documento que ORIGINA o trabalho ficava fora do mapa do trabalho.
//
// Só liga o que já EXISTE. Um plano cita specs que ainda vão nascer, e uma aresta para o
// vazio seria a âncora que mente: apontaria para um arquivo ausente com a mesma cara de
// uma ligação real. O gate `plan-seeds-valid` é quem confronta a lista inteira.
func seedEdges(files []scan.File) []Edge {
	exists := map[string]bool{}
	for _, f := range files {
		exists[f.Path] = true
	}
	// Índice por NOME do arquivo: um plano cita a spec de duas formas legítimas — pelo
	// caminho (`apps/.../X.spec.md`) ou só pelo nome (`X.spec.md`), que é como se
	// escreve em prosa. Medido num repositório real: 10 das 26 citações são por nome.
	//
	// Tratar "citado por nome" como "não existe" fazia o plano parecer não-cumprido para
	// sempre — e a partida a frio da fila semeava fases antigas, já concluídas.
	porNome := map[string][]string{}
	for _, f := range files {
		base := filepath.Base(f.Path)
		porNome[base] = append(porNome[base], f.Path)
	}

	// O indice das DOUTRINAS DE PRODUTO, por codigo de unidade: a spec declara
	// `@realizes LIMIT-R03` e o mapa resolve `LIMIT` -> `product/limite.doctrine.md`.
	//
	// A spec cita o CODIGO DA REGRA, nunca o caminho, e e' deliberado: quem escreve sabe
	// qual regra esta' realizando, e exigir o caminho faria toda spec quebrar quando o
	// arquivo de doutrina fosse renomeado. Resolver codigo -> arquivo e' trabalho do mapa.
	doctrineByCode := map[string]string{}
	for _, f := range files {
		if f.Kind == string(KindProduct) && f.HeaderCode != "" {
			doctrineByCode[f.HeaderCode] = f.Path
		}
	}

	// O indice das FEATURE FLAGS, pela mesma mecanica: a spec declara
	// `@gated-by CHKUT-G02` e o mapa resolve `CHKUT` -> `flags/novo-checkout.flag.md`.
	flagByCode := map[string]string{}
	for _, f := range files {
		if f.Kind == string(KindFlag) && f.HeaderCode != "" {
			flagByCode[f.HeaderCode] = f.Path
		}
	}

	var edges []Edge
	for _, f := range files {
		// `@realizes` — a regra da spec concretiza uma regra da doutrina de produto.
		//
		// E' 1 para MUITOS: varias specs realizam a mesma regra, e uma spec realiza
		// varias. Por isso a aresta carrega o par de codigos no `Dep`/`Method`: sem eles
		// o mapa diria apenas que os dois arquivos se tocam, e o gate nao teria como
		// dizer QUAL regra ficou sem realizador.
		for _, r := range f.Realizes {
			unit, _, ok := strings.Cut(r.To, "-")
			if !ok {
				continue
			}
			target, hasDoctrine := doctrineByCode[unit]
			if !hasDoctrine {
				// Doutrina inexistente NAO vira aresta morta: o gate `realizes-resolves`
				// e' quem reporta, com o codigo na mao. Uma aresta para um arquivo que
				// nao existe faria os gates relacionais confrontarem o vazio.
				continue
			}
			edges = append(edges, Edge{
				From: f.Path, To: target, Type: EdgeRealizes,
				Origin: OriginDeclared, Dep: r.From, Method: r.To,
			})
		}
		// `@gated-by` — a regra da spec so' vale sob um cenario de feature flag.
		//
		// Espelha o `@realizes` inclusive no que NAO faz: cenario inexistente nao vira
		// aresta morta. Quem reporta e' o gate `flag-scenario-exists`, com o codigo na
		// mao — uma aresta para um arquivo que nao existe faria os gates relacionais
		// confrontarem o vazio.
		for _, r := range f.GatedBy {
			unit, _, ok := strings.Cut(r.To, "-")
			if !ok {
				continue
			}
			target, hasFlag := flagByCode[unit]
			if !hasFlag {
				continue
			}
			edges = append(edges, Edge{
				From: f.Path, To: target, Type: EdgeGatedBy,
				Origin: OriginDeclared, Dep: r.From, Method: r.To,
			})
		}
		for _, alvo := range f.Seeds {
			target := alvo
			if !exists[target] {
				// CAMINHO DECLARADO É CAMINHO — não se resolve por nome.
				//
				// A busca por nome existe para a CITAÇÃO em prosa, onde o autor escreve só
				// o arquivo. Aplicá-la a um caminho inteiro faz o mapa apontar para outro
				// diretório: medido no app de referência, o plano 0010 semeia
				// `packages/lambdas/redis/InstanceList.spec.md`, o alvo não existia ainda,
				// e a aresta foi para `packages/lambdas/database/InstanceList.spec.md` —
				// a spec do plano 0009.
				//
				// O sintoma visível foi o `anchors next` respondendo "2 de 4" e depois
				// "3 de 3" para o mesmo plano cujas quatro sementes faltam. O dano real é
				// maior: o mapa afirma que um plano semeia a spec de outro, e todo gate
				// relacional passa a confrontar o par errado.
				if strings.ContainsRune(alvo, '/') || strings.ContainsRune(alvo, filepath.Separator) {
					continue
				}
				// Só resolve por nome quando ele é ÚNICO no repositório. Dois arquivos com
				// o mesmo nome tornam a citação ambígua, e escolher um seria inventar uma
				// aresta que o autor não declarou.
				if cands := porNome[filepath.Base(alvo)]; len(cands) == 1 {
					target = cands[0]
				} else {
					continue
				}
			}
			edges = append(edges, Edge{From: f.Path, To: target, Type: EdgeSeeds, Origin: OriginDeclared})
		}
		// `needs:` — a ordem de trabalho entre planos. A aresta aponta do dependente para
		// o pré-requisito, e um alvo que não existe NÃO vira aresta: o doctor a reporta
		// como `needs-quebrado`, que é mais útil do que uma aresta morta.
		for _, alvo := range f.Needs {
			if exists[alvo] {
				edges = append(edges, Edge{From: f.Path, To: alvo, Type: EdgeNeeds, Origin: OriginDeclared})
			}
		}
	}
	return edges
}

// colocationEdges liga os derivados co-localizados usando os templates de
// config.Derived. Agrupa por stem (o {{dir}}/{{name}} da âncora) e liga a unidade.
func colocationEdges(files []scan.File, cfg *config.Config) []Edge {
	if cfg.Derived == nil {
		return nil
	}
	// índice: caminho → arquivo (para achar os derivados esperados)
	byPath := map[string]scan.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	var edges []Edge
	for _, f := range files {
		// a âncora casa por KIND (ex.: "code") — pode haver várias layers de código
		// (screen, component, mobile-code…), todas âncoras da co-location.
		if f.Kind != cfg.Derived.Anchor {
			continue
		}
		// ToSlash porque o dir alimenta {{dir}} nos templates dos derivados, e o que sai
		// dali é comparado contra ids do mapa (barra normal). No Windows o filepath.Dir
		// passa por Clean e devolve "functions\run-audits": o caminho montado não casa
		// id nenhum e a co-location inteira deixa de ligar spec/feature/teste.
		dir := filepath.ToSlash(filepath.Dir(f.Path))
		name, ext := StemOfAnchor(f.Path)
		module := filepath.Base(dir) // {{module}} — o dir-pai (ex.: run-audits em .../run-audits/handler.ts)
		// Templates efetivos = default sobrescrito pelos overrides cuja `when` casa a
		// camada da âncora (STRUCTURE.md §2.2: padrão de localização por camada quando
		// não co-localizado). Só as camadas presentes no override sobrescrevem.
		tmpls := map[string]config.Padroes{}
		for layer, tmpl := range cfg.Derived.PadroesDe() {
			tmpls[layer] = tmpl
		}
		// PRECEDÊNCIA: camada primeiro, código depois. O override por CÓDIGO é o mais
		// específico e precisa vencer — duas specs da mesma camada podem governar
		// conjuntos diferentes de arquivos (a de `tsconfig` e a de `package.json`), e sem
		// essa granularidade cada uma governaria os arquivos da outra.
		for _, ov := range cfg.Derived.Overrides {
			// A camada da UNIDADE, e não a do arquivo. Uma spec casa `**/*.spec.md` e o
			// `f.Layer` dela é `spec` — um `when: screen` nunca casaria, e o override por
			// camada seria inútil justamente para a âncora, que é quem o consulta.
			//
			// Medido: as camadas de UI do projeto de referência exigem `.tsx` no pattern,
			// o `derived.files` global diz `.ts`, e o override que reconciliava os dois
			// não era aplicado. O `unit-complete` respondia "falta o código" com o
			// arquivo no disco.
			if ov.Code != "" || ov.When != layerOfUnit(f) {
				continue
			}
			for layer, tmpl := range ov.PadroesDe() {
				tmpls[layer] = tmpl
			}
		}
		for _, ov := range cfg.Derived.Overrides {
			// nil: este laço só vê a ÂNCORA, e ela declara a identidade no header — não
			// há derivado a resolver aqui.
			if ov.Code == "" || ov.Code != nodeCode(f, nil) {
				continue
			}
			// O override por código SUBSTITUI os padrões das camadas que ele DECLARA: uma
			// spec de configuração não tem o `{{name}}.ts` da co-location, e herdá-lo
			// faria o mapa procurar um arquivo que ninguém vai escrever. Uma lista vazia
			// (`test: []`) declara "nenhum".
			//
			// As camadas que ele NÃO declara ficam com o default. Antes ele zerava o mapa
			// inteiro, e um override que nomeava só `code:` perdia a feature e o teste da
			// unidade em silêncio — por isso os overrides do anchors.yaml repetiam a
			// unidade à mão.
			for layer, tmpl := range ov.PadroesDe() {
				tmpls[layer] = tmpl
			}
			break
		}
		// Resolve o caminho esperado de cada derivado e liga se existir.
		//
		// Uma camada pode ter VÁRIOS padrões: a spec de configuração governa vários
		// arquivos (`TypeScriptConfig` descreve seis `tsconfig.json`), e ligar só o
		// primeiro deixaria os outros órfãos no mapa.
		derived := map[string]string{} // camada → PRIMEIRO caminho existente (a unidade)
		todos := map[string][]string{} // camada → TODOS os que existem (as arestas)
		for layer, padroes := range tmpls {
			for _, tmpl := range padroes {
				for _, want := range expandePadrao(resolveTemplateM(tmpl, globEscape(dir), globEscape(name), globEscape(ext), globEscape(module)), byPath) {
					if derived[layer] == "" {
						derived[layer] = want
					}
					todos[layer] = append(todos[layer], want)
				}
			}
		}
		// A ÂNCORA é a spec, e os derivados saem dela. Até a v0.1 a âncora era o código e
		// a spec vinha em `derived["spec"]` — direção invertida em relação à doutrina
		// ("da spec nascem o código, a feature e o teste").
		//
		// O código segue aceito como âncora, e aí a spec volta a ser derivada: um projeto
		// que declarou `anchor: code` não pode perder as arestas por causa desta mudança.
		spec, codigo := f.Path, derived["code"]
		if cfg.Derived.Anchor != "spec" {
			spec, codigo = derived["spec"], f.Path
		}
		feat := derived["feature"]
		test := derived["test"]
		// EVERY test the patterns find, as every code file: a unit proven by a unit test and by
		// a test in the browser (`x.test.tsx`, `x.vr.test.tsx`) declares both patterns, and
		// linking the first left the scenario the other proves with no test (reported from a
		// project).
		tests := uniqueStrings(todos["test"])
		if spec != "" && codigo != "" {
			// TODOS os arquivos que a spec governa, e não só o primeiro: uma spec de
			// configuração descreve vários, e ligar um deixaria os outros órfãos — o
			// `doctor` os reportaria como código sem spec, que é falso.
			alvos := todos["code"]
			if cfg.Derived.Anchor != "spec" {
				alvos = []string{codigo}
			}
			for _, alvo := range alvos {
				edges = append(edges, Edge{From: spec, To: alvo, Type: EdgeSpecifies, Origin: OriginConvention})
			}
		}
		if spec != "" && feat != "" {
			edges = append(edges, Edge{From: spec, To: feat, Type: EdgeCoveredBy, Origin: OriginConvention})
		}
		if feat != "" && test != "" {
			for _, t := range tests {
				edges = append(edges, Edge{From: feat, To: t, Type: EdgeTestedBy, Origin: OriginConvention})
			}
		}
		// Sem feature declarada, o teste ainda deriva da spec. Um projeto que não usa
		// feature (o próprio Anchors é um) perderia a ligação spec→teste de outro modo.
		if feat == "" && spec != "" && test != "" {
			for _, t := range tests {
				edges = append(edges, Edge{From: spec, To: t, Type: EdgeTestedBy, Origin: OriginConvention})
			}
		}
	}
	return edges
}

// refSpecifiesEdges ties each spec to the code files that join its unit by their header's
// `ref:`: a unit's second code file — the client component beside its page, a helper the
// unit splits off — is specified by the unit's spec as its first is. The path convention
// links only the file named after the spec; without this edge the other files of the unit
// were read by no gate that reads the spec's code and reached by no impact of the spec
// (reported from a project). A pair the convention already links is not linked twice.
//
// Only a file in the spec's own folder: a screen that composes components `ref:`s their codes
// too, and it is no piece of their units — the spec of a component does not describe the
// screen. Code a spec describes outside its folder is linked by `derived.overrides`.
func refSpecifiesEdges(files []scan.File, colo []Edge) []Edge {
	specsOf := map[string][]string{}
	for _, f := range files {
		if Kind(f.Kind) == KindSpec && declaredCode(f) {
			specsOf[f.HeaderCode] = append(specsOf[f.HeaderCode], f.Path)
		}
	}
	linked := map[string]bool{}
	for _, e := range colo {
		if e.Type == EdgeSpecifies {
			linked[e.From+"\x00"+e.To] = true
		}
	}
	var out []Edge
	for _, f := range files {
		if Kind(f.Kind) != KindCode {
			continue
		}
		for _, r := range f.HeaderRefs {
			for _, spec := range specsOf[r] {
				key := spec + "\x00" + f.Path
				if path.Dir(spec) != path.Dir(f.Path) || linked[key] {
					continue
				}
				linked[key] = true
				out = append(out, Edge{From: spec, To: f.Path, Type: EdgeSpecifies, Origin: OriginDeclared})
			}
		}
	}
	return out
}

// scenarioEdges liga encarnações de um mesmo código de cenário que a co-location
// NÃO ligou (cross-target). Corrige os furos #1/#2 da v1: não duplica arestas de
// co-location, e usa o tipo da RELAÇÃO (tested-by), não references.
func scenarioEdges(files []scan.File, colo []Edge) []Edge {
	// pares já ligados por co-location (para não duplicar)
	linked := map[string]bool{}
	for _, e := range colo {
		linked[e.From+"\x00"+e.To] = true
	}

	// SÓ O CÓDIGO DA PRÓPRIA UNIDADE liga. Citar não é declarar.
	//
	// Uma spec cita códigos de irmãs o tempo todo — "o `ARSTS-B05` decidiu que métrica
	// ausente não é métrica boa" — e o teste da irmã prova aquele código. Sem esta guarda,
	// o mapa conclui que um testa o outro.
	//
	// Medido no projeto de referência: 40 arestas `tested-by` para um único
	// `AreaStatus.test.ts`, vindas de specs que só o mencionavam em prosa. O `RateLimiting`
	// aparecia testado por ele e NÃO pelo próprio `RateLimiting.test.ts` — e o
	// `unit-complete` ficava indeterminado, que é o pior resultado: nem passa nem acusa.
	//
	// É a terceira porta do mesmo defeito que a v0.1.57 fechou nas outras duas (o dado de
	// teste lido como declaração, e o derivado sem âncora).
	//
	// The units of a file are the ones it `ref:`s; only a file that refs none has its own
	// `code:` as its unit. Since format 7 every file carries a code of its own, and reading
	// that one as the unit left a test in another directory unlinked from its feature: the
	// test's `LPSTI-…` codes were no longer of its "unit" `ICTNF` (reported from a project).
	unidadesDe := func(f scan.File) map[string]bool {
		if len(f.HeaderRefs) > 0 {
			out := map[string]bool{}
			for _, r := range f.HeaderRefs {
				out[r] = true
			}
			return out
		}
		if f.HeaderCode != "" {
			return map[string]bool{f.HeaderCode: true}
		}
		// Sem header, o primeiro código é a inferência que o `nodeCode` já usa.
		if len(f.Codes) > 0 {
			return map[string]bool{RuleRoot(f.Codes[0]): true}
		}
		return nil
	}

	type ref struct{ path, kind string }
	byCode := map[string][]ref{}
	for _, f := range files {
		donos := unidadesDe(f)
		for _, c := range f.Codes {
			// A citação de uma irmã não entra no índice: só o código cuja RAIZ é a
			// identidade deste arquivo.
			if !donos[RuleRoot(c)] {
				continue
			}
			byCode[c] = append(byCode[c], ref{f.Path, f.Kind})
		}
	}

	seen := map[string]bool{}
	var edges []Edge
	for _, refs := range byCode {
		var srcs []string // spec/feature
		var tests []string
		for _, r := range refs {
			switch Kind(r.kind) {
			case KindSpec, KindFeature:
				srcs = append(srcs, r.path)
			case KindTest:
				tests = append(tests, r.path)
			}
		}
		for _, s := range srcs {
			for _, t := range tests {
				// pula se co-localizados (mesmo diretório) ou já ligados
				if filepath.Dir(s) == filepath.Dir(t) {
					continue
				}
				key := s + "\x00" + t
				if linked[key] || seen[key] {
					continue
				}
				seen[key] = true
				edges = append(edges, Edge{From: s, To: t, Type: EdgeTestedBy, Origin: OriginInferred})
			}
		}
	}
	return edges
}

// governsEdges cria as arestas verticais declaradas. A régua `from` (um guide)
// rege os nós de todas as layers que carregam a tag `governs` da regra. Sempre por
// TAG — o escopo vem dos patterns dessas layers (DRY), sem glob duplicado. Isso é
// o que evita a explosão cartesiana: cada guide rege só as layers de sua tag.
func governsEdges(files []scan.File, cfg *config.Config) []Edge {
	// tag → conjunto de nomes de layer que a carregam
	layersByTag := map[string]map[string]bool{}
	for name, l := range cfg.Layers {
		for _, tag := range l.Tags {
			if layersByTag[tag] == nil {
				layersByTag[tag] = map[string]bool{}
			}
			layersByTag[tag][name] = true
		}
	}
	// nós por layer
	byLayer := map[string][]string{}
	for _, f := range files {
		byLayer[f.Layer] = append(byLayer[f.Layer], f.Path)
	}

	var edges []Edge
	for _, rule := range cfg.Governs {
		targetLayers := layersByTag[rule.Governs]
		if targetLayers == nil {
			continue // tag não declarada em nenhuma layer — nada a reger
		}
		for layerName := range targetLayers {
			for _, to := range byLayer[layerName] {
				if rule.From == to {
					continue
				}
				edges = append(edges, Edge{From: rule.From, To: to, Type: EdgeGoverns, Origin: OriginDeclared})
			}
		}
	}
	return edges
}

// stemName devolve o nome-base sem extensão e a extensão (sem ponto).
// dir/Login.tsx → ("Login", "tsx").
// StemOfAnchor extrai o nome da unidade a partir do caminho da ÂNCORA.
//
// EXPORTADA porque havia uma segunda implementação. O `anchors work` cortava o nome com
// `strings.TrimSuffix(base, filepath.Ext(rel))` — e `filepath.Ext("X.spec.md")` é `.md`,
// então o `{{name}}` saía `X.spec` e o prompt mandava criar `X.spec.ts` e
// `X.spec.test.ts`.
//
// Medido no app de referência: `anchors work code --for packages/infra/GoLiveChecklist.spec.md`
// dizia para escrever `GoLiveChecklist.spec.feature` e `GoLiveChecklist.spec.test.ts`,
// quando o padrão do projeto — e o que o MAPA usa — é `GoLiveChecklist.ts` e
// `GoLiveChecklist.test.ts`. O prompt de trabalho e o mapa discordavam sobre onde a peça
// nasce, e quem seguisse o prompt criaria arquivo que nenhum gate encontra.
//
// A âncora é a spec (`Login.spec.md`), e dela o nome da unidade é `Login` — não
// `Login.spec`, que é o que um corte na última extensão devolveria. Os sufixos de
// artefato são compostos, e cortá-los é o que faz `{{name}}` valer para os derivados.
//
// O `{{ext}}` sai VAZIO de propósito: a extensão do código não está na spec, e inventá-la
// (`.ts`? `.tsx`? `.go`?) escolheria por um projeto que não declarou. Um template que
// precise dela declara a extensão literalmente — `{{dir}}/{{name}}.test.ts` —, e assim a
// decisão fica escrita onde se lê.
func StemOfAnchor(path string) (name, ext string) {
	base := filepath.Base(path)
	for _, suf := range []string{".spec.md", ".feature"} {
		if b, ok := strings.CutSuffix(base, suf); ok {
			return b, ""
		}
	}
	// Não é um artefato de sufixo composto: cai no comportamento antigo, que serve a
	// qualquer âncora que um projeto venha a declarar.
	return stemName(path)
}

func stemName(path string) (name, ext string) {
	base := filepath.Base(path)
	if i := strings.LastIndex(base, "."); i >= 0 {
		return base[:i], base[i+1:]
	}
	return base, ""
}

// resolveTemplate expande {{dir}}, {{name}}, {{ext}} num template de caminho.
func resolveTemplate(tmpl, dir, name, ext string) string {
	return resolveTemplateM(tmpl, dir, name, ext, filepath.Base(dir))
}

// resolveTemplateM expande {{dir}}, {{name}}, {{ext}} e {{module}} (o dir-pai) — usado
// pelos padrões de localização por camada (STRUCTURE.md §2.2), onde a peça derivada
// mora numa região própria e o módulo (não o basename) compõe o caminho esperado.
func resolveTemplateM(tmpl, dir, name, ext, module string) string {
	r := strings.NewReplacer("{{dir}}", dir, "{{name}}", name, "{{ext}}", ext, "{{module}}", module)
	return r.Replace(tmpl)
}

// nodeCode decide a identidade do nó. O header DECLARADO vence: é onde o autor diz de
// quem é o arquivo. A inferência pelo primeiro código do texto é só o fallback para quem
// não declara — e ela erra quando o arquivo CITA outra unidade antes de definir a sua
// (medido: uma spec de modelo que abria referenciando `DTAXX-B11` entrava no mapa como
// dona de `DTAX`, e os gates relacionais passavam a confrontar a unidade errada).
//
// O `anchors` recebe a lista de arquivos para poder derivar a identidade de um ARTEFATO
// DERIVADO da âncora irmã — ver `codeFromSibling`.
func nodeCode(f scan.File, anchors map[string]string) string {
	// A VENDORED file has no local identity. Inferring one from its text read an example in
	// a comment as ownership: the reference app's `anchors-board.yml` entered the map as `FNDTN`,
	// the code of a plan it merely quotes.
	if f.Upstream {
		return ""
	}
	// A file that `ref:`s a unit is not its owner: its own `code:` names the FILE, and the
	// unit comes from the anchor beside it, as it always did.
	if f.HeaderCode != "" && len(f.HeaderRefs) == 0 {
		return f.HeaderCode
	}
	// A ÂNCORA IRMÃ vence a inferência pelo texto, para artefato derivado.
	//
	// Um teste ou uma feature não são donos de identidade: eles PROVAM uma unidade, e a
	// unidade é a spec ao lado. Inferir do texto ali é ler o dado de teste como
	// declaração.
	//
	// Medido no app de referência: `GoLiveChecklist.test.ts` citava `ELKAD-B01` numa string —
	// o `estadoAtual` de uma dívida fictícia, "o ELKAD-B01 preparou o caminho" — e o
	// arquivo entrou no mapa com `code: ELKAD`. O `scenario-coverage` passou a cobrar
	// vinte e um cenários de outras specs, e os três invariantes que o teste PROVAVA
	// apareciam como não provados.
	//
	// O arquivo vizinho não tem esse problema (`AreaStatus.test.ts` funciona sem header)
	// porque todas as menções dele são da própria unidade. É o caso fácil, e ele esconde
	// o defeito até alguém citar outra spec.
	if c, ok := anchors[f.Path]; ok && c != "" {
		return c
	}
	// A file that carries its own code and `ref:`s a unit names the unit itself.
	if f.HeaderCode != "" && len(f.HeaderRefs) > 0 {
		return f.HeaderRefs[0]
	}
	// A document with no header owns no unit: it cites them. A review, a report, a plan's
	// notes name the rules they speak of, and the first one cited made the file a piece of
	// that unit (reported from a project: 404 documents, a report of judgments among them,
	// each a piece of the first unit it quoted).
	if Kind(f.Kind) == KindDoc {
		return ""
	}
	return primaryCode(f.Codes)
}

// anchorCodeByDerived mapeia cada artefato DERIVADO para o código da âncora dele.
//
// A âncora é a spec (`derived.anchor`), e o vínculo é o STEM: `X.spec.md` é a âncora de
// `X.ts`, `X.feature` e `X.test.ts` no mesmo diretório. Só o que a âncora DECLARA no
// header conta — se ela mesma não tem identidade declarada, não há o que propagar.
func anchorCodeByDerived(files []scan.File, cfg *config.Config) map[string]string {
	if cfg == nil || cfg.Derived == nil {
		return nil
	}
	// stem da âncora → código declarado
	porStem := map[string]string{}
	for _, f := range files {
		if f.Kind != cfg.Derived.Anchor || f.HeaderCode == "" {
			continue
		}
		name, _ := StemOfAnchor(f.Path)
		porStem[filepath.ToSlash(filepath.Dir(f.Path))+"/"+name] = f.HeaderCode
	}
	if len(porStem) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, f := range files {
		if f.Kind == cfg.Derived.Anchor || f.HeaderCode != "" {
			continue // a âncora tem a sua; quem declarou não precisa de fallback
		}
		chave := filepath.ToSlash(filepath.Dir(f.Path)) + "/" + cfg.UnitName(f.Path)
		if c, ok := porStem[chave]; ok {
			out[f.Path] = c
		}
	}
	return out
}

// declaredCode diz se a identidade foi DECLARADA (header `code:`) ou apenas inferida do
// texto. Ver Node.CodeDeclarado para o porquê da distinção.
func declaredCode(f scan.File) bool { return f.HeaderCode != "" && len(f.HeaderRefs) == 0 }

func primaryCode(codes []string) string {
	if len(codes) == 0 {
		return ""
	}
	return strings.SplitN(codes[0], "-", 2)[0]
}

func sortGraph(g *Graph) {
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From != g.Edges[j].From {
			return g.Edges[i].From < g.Edges[j].From
		}
		if g.Edges[i].To != g.Edges[j].To {
			return g.Edges[i].To < g.Edges[j].To
		}
		// A TOTAL order. Two dependency rows of one spec on one file (`DEP1` and `DEP3` on
		// `config.go`) tie on from, to and type, and the unstable sort left them in the
		// order they were built — the same for two full builds, but not for a map a new file
		// entered incrementally, which then differed from `map build` by order alone.
		if g.Edges[i].Type != g.Edges[j].Type {
			return g.Edges[i].Type < g.Edges[j].Type
		}
		if g.Edges[i].Dep != g.Edges[j].Dep {
			return g.Edges[i].Dep < g.Edges[j].Dep
		}
		if g.Edges[i].Method != g.Edges[j].Method {
			return g.Edges[i].Method < g.Edges[j].Method
		}
		return g.Edges[i].Origin < g.Edges[j].Origin
	})
}

// PreserveStamps transfere os carimbos de validação de um grafo ANTERIOR para o recém
// construído, para as arestas que sobreviveram ao rebuild.
//
// Sem isto, o carimbo é memória de uma execução só: o `Build` cria o grafo do zero, e o
// `anchors work` prescreve `anchors map build` ANTES de todo `check` — então cada etapa
// apagava a validação da etapa anterior. Medido: `anchors stale` reportava 9.975 de 9.975
// arestas "nunca validada" num repositório com 590 specs confrontadas dezenas de vezes.
// O comando parecia quebrado e o que faltava era o rebuild não jogar fora o que já se
// sabia.
//
// A aresta é identificada por (from, to, tipo) — o mesmo par ligado pelo mesmo motivo. Se
// qualquer ponta mudou de rev, o `StaleEdges` continua acusando: preservar o carimbo não
// é fingir que o confronto é atual, é lembrar QUANDO ele aconteceu.
func PreserveStamps(novo, antigo *Graph) {
	CarryUnchangedEvidence(novo, antigo)
	preservarSinais(novo, antigo)
	if novo == nil || antigo == nil {
		return
	}
	preserveReviews(novo, antigo)
	nodeJudgments := map[string][]Judgment{}
	workTasks := map[string]string{}
	for _, n := range antigo.Nodes {
		if len(n.Judgments) > 0 {
			nodeJudgments[n.ID] = n.Judgments
		}
		if n.WorkTask != "" {
			workTasks[n.ID] = n.WorkTask
		}
	}
	for i := range novo.Nodes {
		if w, ok := workTasks[novo.Nodes[i].ID]; ok {
			novo.Nodes[i].WorkTask = w
		}
	}
	for i := range novo.Nodes {
		if js, ok := nodeJudgments[novo.Nodes[i].ID]; ok {
			novo.Nodes[i].Judgments = js
		}
	}
	carimbos := make(map[string]*Stamp, len(antigo.Edges))
	// Os julgamentos de IA seguem o mesmo caminho do carimbo: reconstruir o mapa não
	// pode apagar quem já leu. Sem isto, um `map build` entre o `judge` e o `check`
	// desfazia o julgamento — e é exatamente essa a sequência que o `check --all` roda.
	julgamentos := make(map[string][]Judgment, len(antigo.Edges))
	for i := range antigo.Edges {
		e := &antigo.Edges[i]
		k := string(e.Type) + "\x00" + e.From + "\x00" + e.To
		if e.Stamp != nil {
			carimbos[k] = e.Stamp
		}
		if len(e.Julgamentos) > 0 {
			julgamentos[k] = e.Julgamentos
		}
	}
	for i := range novo.Edges {
		e := &novo.Edges[i]
		k := string(e.Type) + "\x00" + e.From + "\x00" + e.To
		if st, ok := carimbos[k]; ok {
			e.Stamp = st
		}
		if js, ok := julgamentos[k]; ok {
			e.Julgamentos = js
		}
	}
}

// preservarSinais transfere os SINAIS DE EXECUÇÃO (teste passou? mutante sobreviveu?) do
// grafo anterior para o novo, quando o nó não mudou de rev.
//
// Mesmo defeito dos carimbos, na outra metade: o `Build` cria o grafo do zero, e o
// `anchors work` manda rodar `map build` antes de todo `check` — então cada etapa apagava
// o sinal ingerido pela anterior. Medido: depois de um `ingest --junit` casar 352 arquivos,
// um `map build` deixava o gate `testes-passam` com ⚠494 ✓0, como se nunca ninguém tivesse
// rodado a suíte.
//
// O corte é a REV: sinal de um arquivo que mudou não vale mais, e apagá-lo é o certo — é
// isso que faz `SignalStale()` acusar "reingira". Preservar só o que não mudou mantém a
// memória sem mentir sobre atualidade.
func preservarSinais(novo, antigo *Graph) {
	if novo == nil || antigo == nil {
		return
	}
	sinais := make(map[string]*TestSignal, len(antigo.Nodes))
	kept := make(map[string][]EvidenceKeep, len(antigo.Nodes))
	revs := make(map[string]string, len(antigo.Nodes))
	for i := range antigo.Nodes {
		n := &antigo.Nodes[i]
		if n.Signal != nil || len(n.EvidenceKept) > 0 {
			sinais[n.ID] = n.Signal
			kept[n.ID] = n.EvidenceKept
			revs[n.ID] = n.Rev
		}
	}
	// The declarations of kept evidence go with the signal: both speak of this revision.
	parked := make(map[string][]ParkedProof, len(antigo.Nodes))
	for i := range antigo.Nodes {
		if len(antigo.Nodes[i].ParkedProofs) > 0 {
			parked[antigo.Nodes[i].ID] = antigo.Nodes[i].ParkedProofs
		}
	}
	for i := range novo.Nodes {
		n := &novo.Nodes[i]
		s, had := sinais[n.ID]
		if had && revs[n.ID] == n.Rev {
			n.Signal = s
			n.EvidenceKept = kept[n.ID]
		}
		// A signal left behind sets its suites' proofs aside, each at the revision it proved;
		// the proofs set aside for the revision the file has now come back.
		set := parked[n.ID]
		if had && revs[n.ID] != n.Rev && s != nil {
			set = parkProofs(set, s)
		}
		n.ParkedProofs = restoreProofs(n, set)
	}
	placeUnplaced(novo, antigo)
}

// placeUnplaced gives a node the previous map did not have the line the signals file holds
// for its file, when that evidence was measured at the content the file has now — the cut
// preservarSinais makes, read from the signal's own revision since there was no node to hold
// one. In a merge the signals file brings the incoming side's new files while the map is still
// the one of HEAD: their lines were left out, and the rebuild created the nodes with nothing
// measured (reported from a project: the mutation of 16 new files erased).
func placeUnplaced(novo, antigo *Graph) {
	if len(antigo.unplaced) == 0 {
		return
	}
	byKey := make(map[string]string, len(novo.Nodes))
	for _, n := range novo.Nodes {
		byKey[NodeKey(n.ID)] = n.ID
	}
	for i := range novo.Nodes {
		n := &novo.Nodes[i]
		if n.Signal != nil {
			continue
		}
		line, ok := antigo.unplaced[NodeKey(n.ID)]
		if !ok || line.Signal == nil || line.Signal.AtRev == "" || line.Signal.AtRev != n.Rev {
			continue
		}
		s := *line.Signal
		if len(s.ClosureRev) > 0 {
			closure := make(map[string]string, len(s.ClosureRev))
			for p, r := range s.ClosureRev {
				if path, ok := byKey[p]; ok {
					p = path
				}
				closure[p] = r
			}
			s.ClosureRev = closure
		}
		n.Signal = &s
		n.ParkedProofs = restoreProofs(n, line.Parked)
	}
}

// parkedKeep bounds the proofs a node keeps set aside: the latest ones.
const parkedKeep = 20

// parkProofs adds a signal's proofs, by suite and revision, to those set aside; a suite's
// proof of a revision already set aside replaces it.
func parkProofs(set []ParkedProof, s *TestSignal) []ParkedProof {
	suites := make([]string, 0, len(s.ProvenBySuite))
	for suite := range s.ProvenBySuite {
		suites = append(suites, suite)
	}
	sort.Strings(suites)
	for _, suite := range suites {
		rev := s.ProvenRevBySuite[suite]
		if rev == "" {
			continue // a proof with no recorded revision cannot be trusted back
		}
		kept := set[:0:0]
		for _, p := range set {
			if p.Suite != suite || p.Rev != rev {
				kept = append(kept, p)
			}
		}
		set = append(kept, ParkedProof{Suite: suite, Rev: rev, Codes: append([]string(nil), s.ProvenBySuite[suite]...)})
	}
	if len(set) > parkedKeep {
		set = set[len(set)-parkedKeep:]
	}
	return set
}

// restoreProofs gives the node back the proofs set aside for the revision it has now, for
// the suites its signal does not hold, and returns the rest still set aside.
func restoreProofs(n *Node, set []ParkedProof) []ParkedProof {
	var rest []ParkedProof
	restored := false
	for _, p := range set {
		if p.Rev != n.Rev {
			rest = append(rest, p)
			continue
		}
		if n.Signal == nil {
			n.Signal = &TestSignal{}
		}
		if _, has := n.Signal.ProvenBySuite[p.Suite]; has {
			continue
		}
		if n.Signal.ProvenBySuite == nil {
			n.Signal.ProvenBySuite = map[string][]string{}
		}
		if n.Signal.ProvenRevBySuite == nil {
			n.Signal.ProvenRevBySuite = map[string]string{}
		}
		n.Signal.ProvenBySuite[p.Suite] = p.Codes
		n.Signal.ProvenRevBySuite[p.Suite] = p.Rev
		restored = true
	}
	if restored {
		n.Signal.ProvenCodes = unionProven(n.Signal.ProvenBySuite)
		n.Signal.settleUnion(n.Rev)
	}
	return rest
}

// FillSignals gives each node of `novo` that has no signal the one `src` holds for the same
// file at the same revision, with its declarations of kept evidence. It never replaces a
// signal `novo` already has: it fills what another source could not carry.
func FillSignals(novo, src *Graph) {
	if novo == nil || src == nil {
		return
	}
	byID := make(map[string]*Node, len(src.Nodes))
	for i := range src.Nodes {
		byID[src.Nodes[i].ID] = &src.Nodes[i]
	}
	for i := range novo.Nodes {
		n := &novo.Nodes[i]
		o, ok := byID[n.ID]
		if !ok || o.Rev != n.Rev {
			continue
		}
		if n.Signal == nil && o.Signal != nil {
			n.Signal = o.Signal
		}
		if len(n.EvidenceKept) == 0 && len(o.EvidenceKept) > 0 {
			n.EvidenceKept = o.EvidenceKept
		}
	}
}

// expandePadrao devolve os caminhos do mapa que casam o padrão.
//
// Sem curinga, é uma busca exata — o caminho existe ou não. Com `*`, casa vários: a spec
// de configuração descreve `packages/*/tsconfig.json`, e enumerar os pacotes na config
// obrigaria a editá-la a cada pacote novo, que é o tipo de manutenção que se esquece.
func expandePadrao(padrao string, byPath map[string]scan.File) []string {
	if !strings.ContainsAny(padrao, "*?[") {
		if _, ok := byPath[padrao]; ok {
			return []string{padrao}
		}
		return nil
	}
	var out []string
	for p := range byPath {
		// `path.Match`, not `filepath.Match`: the map's paths are slash-separated on every
		// system, and only `path.Match` honours the `\` escape everywhere — it is what keeps
		// a literal `[slug]` from being read as a character class (see `globEscape`).
		if ok, err := path.Match(padrao, p); err == nil && ok {
			out = append(out, p)
		}
	}
	sort.Strings(out) // ordem estável: o mapa não pode mudar entre execuções
	return out
}

// globEscape makes a REAL path segment literal inside a template before it becomes a
// pattern. The template's own wildcards (`packages/*/tsconfig.json`) are the author's; the
// directory and name of the anchor are data. Unescaped, a Next.js route directory
// `app/badge/[slug]/` turned `[slug]` into a character class that matches one letter, so
// the spec there found neither its code nor its feature and `unit-complete` reported
// both missing (reported from the reference app, 2026-09-25).
func globEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '*', '?', '[', ']', '{', '}', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// GlobEscape is globEscape for the other packages that turn a real path into a pattern.
// `{` and `}` are escaped too: doublestar reads them as alternation.
func GlobEscape(s string) string { return globEscape(s) }

// RuleRoot devolve a UNIDADE dona de um código de regra ou cenário.
//
// `GLCGL-B01` → `GLCGL`; `GLCGL-B01#02` → `GLCGL`. É o prefixo antes do primeiro hífen, e
// não uma regex do formato completo: o vocabulário de letras é extensível por projeto
// (`rule_types`), e uma regex aqui teria de acompanhar cada extensão — divergindo em
// silêncio na primeira que alguém declarasse.
func RuleRoot(codigo string) string {
	if i := strings.Index(codigo, "-"); i > 0 {
		return codigo[:i]
	}
	return codigo
}

// unitLayerTags tags a spec with the layer its header declares for the unit (`layer:
// screen`), and the feature that covers it with the same: a gate scoped by tag (`screen`,
// `component`, inherited from the catalog) confronts a unit by what it is, not by the layer
// of its file. A spec's file is in the spec layer, tagged `spec`, so a screen's spec never
// carried `screen` — and route-exists, route-declared and vr-baseline, declared blocking,
// had no node to measure in the whole project (reported from a project).
func unitLayerTags(g *Graph, files []scan.File) {
	unit := map[string]string{}
	for _, f := range files {
		if f.Kind == string(KindSpec) && f.HeaderLayer != "" && f.HeaderLayer != f.Layer {
			unit[f.Path] = f.HeaderLayer
		}
	}
	if len(unit) == 0 {
		return
	}
	tag := func(id, layer string) {
		i := g.nodeIndex(id)
		if i < 0 || slices.Contains(g.Nodes[i].Tags, layer) {
			return
		}
		g.Nodes[i].Tags = append(append([]string(nil), g.Nodes[i].Tags...), layer)
	}
	for id, layer := range unit {
		tag(id, layer)
	}
	for _, e := range g.Edges {
		if layer, ok := unit[e.From]; ok && e.Type == EdgeCoveredBy {
			tag(e.To, layer)
		}
	}
}

// layerOfUnit devolve a camada da UNIDADE de um arquivo.
//
// O header vence porque é onde o autor a declara; sem ele, o `Layer` do arquivo já é a
// camada da unidade para tudo o que não é spec.
func layerOfUnit(f scan.File) string {
	if f.HeaderLayer != "" {
		return f.HeaderLayer
	}
	return f.Layer
}

// readsFromEdges tie each file that reads a data (`reads:` in its header) to every other file
// that writes it (`writes:`), one edge per data, carrying the data's name. A data no file
// writes makes no edge — `reads-written` names it.
func readsFromEdges(files []scan.File) []Edge {
	writers := map[string][]string{}
	for _, f := range files {
		for _, d := range f.Writes {
			writers[d] = append(writers[d], f.Path)
		}
	}
	var out []Edge
	for _, f := range files {
		for _, d := range f.Reads {
			for _, w := range writers[d] {
				if w != f.Path {
					out = append(out, Edge{From: f.Path, To: w, Type: EdgeReadsFrom, Origin: OriginDeclared, Method: d})
				}
			}
		}
	}
	return out
}

// flagEdges are the edges the code's own flags declare, addressed by code: `@dep: CODE` on an
// import line is a `depends-on` to the file whose own code it is, carrying the symbols the
// import brings; `@navigates: CODE` on a navigation call is a `navigates-to` to that file,
// carrying the rule that triggers it. A code no file owns makes no edge — the gates name
// the dangling flag. An edge whose flag the project says has no side effect on the tests
// (`evidence.no_side_effect.flags` — `@navigates` and `@dep[type]` by default) is marked so: a
// test's evidence does not follow it. When two flags tie one file to another, one with a side
// effect wins. A `depends-on` from `@dep[type]` alone is of kind `type`; a value import of the
// same target makes it a value edge.
func flagEdges(files []scan.File, cfg *config.Config) []Edge {
	quiet := map[string]bool{}
	for _, f := range cfg.NoSideEffectFlags() {
		quiet[f] = true
	}
	byCode := map[string]string{}
	for _, f := range files {
		if f.HeaderCode != "" {
			if _, taken := byCode[f.HeaderCode]; !taken {
				byCode[f.HeaderCode] = f.Path
			}
		}
	}
	var edges []Edge
	at := map[string]int{}
	add := func(e Edge) {
		k := e.From + "\x00" + e.To + "\x00" + string(e.Type)
		if e.From == e.To {
			return
		}
		if i, ok := at[k]; ok {
			if !e.NoSideEffect {
				edges[i].NoSideEffect = false
			}
			if e.Kind == "" {
				edges[i].Kind = "" // a value import of the same target: the edge is a value one
			}
			return
		}
		at[k] = len(edges)
		edges = append(edges, e)
	}
	for _, f := range files {
		for _, d := range f.CodeDeps {
			if to, ok := byCode[d.Code]; ok && d.Code != "" {
				flag := "@dep"
				if d.Kind != "" {
					flag = "@dep[" + d.Kind + "]"
				}
				kind := ""
				if d.Kind == scan.TypeDepKind {
					kind = scan.TypeDepKind
				}
				add(Edge{From: f.Path, To: to, Type: EdgeDependsOn, Origin: OriginDeclared, Method: strings.Join(d.Symbols, ", "), NoSideEffect: quiet[flag], Kind: kind})
			}
		}
		for _, nv := range f.Navigates {
			if nv.Dormant != "" {
				continue // a dormant navigation is no edge of the map
			}
			for _, c := range nv.Codes {
				if to, ok := byCode[c]; ok {
					add(Edge{From: f.Path, To: to, Type: EdgeNavigatesTo, Origin: OriginDeclared, Method: nv.Rule, NoSideEffect: quiet["@navigates"]})
				}
			}
		}
	}
	return edges
}

// itemEdges ties each spec to the artifacts whose items carry its code (ARITR): a change to
// the spec reaches the contract, the table, the component that answers for it, and a change
// to the artifact is confronted with the spec. A file whose annotations bind an item
// references the artifact that holds it (CNMRC): a change to the contract reaches the code
// bound to it.
func itemEdges(g *Graph) []Edge {
	specs := map[string]string{}
	for _, n := range g.Nodes {
		if n.Kind == KindSpec && n.Code != "" {
			specs[n.Code] = n.ID
		}
	}
	var out []Edge
	for _, n := range g.Nodes {
		seen := map[string]bool{}
		for _, it := range n.Items {
			spec, ok := specs[it.Code]
			if !ok || seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, Edge{From: spec, To: n.ID, Type: EdgeReferences})
		}
	}
	holder := map[string]string{}
	for _, n := range g.Nodes {
		for key := range n.Items {
			holder[key] = n.ID
		}
		for _, r := range n.Records {
			holder["record:"+r.Code] = n.ID
		}
	}
	for _, n := range g.Nodes {
		seen := map[string]bool{}
		uses := append([]string{}, n.ContractUses...)
		for _, c := range n.RecordCites {
			uses = append(uses, "record:"+c)
		}
		for _, use := range uses {
			key := use
			if id, ok := strings.CutPrefix(use, "client:"); ok {
				id, _, _ = strings.Cut(id, "@")
				key = "operation:" + id
			}
			to, ok := holder[key]
			if !ok || to == n.ID || seen[to] {
				continue
			}
			seen[to] = true
			out = append(out, Edge{From: n.ID, To: to, Type: EdgeReferences})
		}
	}
	return out
}

// uniqueStrings keeps each string once, in its first place.
func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// mentionsEdges ties each file to what its mentions cite (EdgeMentions): one edge per cited
// file, carrying every place of the citing file that cites it. A code resolves to the spec
// that declares it — to the file that declares it when no spec does —, and a rule's code to
// its unit's spec when the spec defines the rule. What resolves to nothing is kept on the
// citing node (MentionsUnknown), for the doctor and the gate to name: an edge to a file that
// does not exist would confront the void.
func mentionsEdges(g *Graph, files []scan.File) {
	specOf, fileOf := map[string]string{}, map[string]string{}
	rules := map[string]map[string]string{}
	for _, f := range files {
		if !declaredCode(f) {
			continue
		}
		if Kind(f.Kind) == KindSpec {
			specOf[f.HeaderCode] = f.Path
			rules[f.Path] = f.Evidence.Rules
		} else if _, ok := fileOf[f.HeaderCode]; !ok {
			fileOf[f.HeaderCode] = f.Path
		}
	}
	for _, f := range files {
		if len(f.Mentions) == 0 {
			continue
		}
		byTarget := map[string]int{}
		var unknown []string
		for _, m := range f.Mentions {
			unit, _, isRule := strings.Cut(m.Code, "-")
			target := specOf[unit]
			if target == "" && !isRule {
				target = fileOf[unit]
			}
			if target == "" || target == f.Path || (isRule && rules[target][m.Code] == "") {
				if target != f.Path {
					unknown = append(unknown, m.Code)
				}
				continue
			}
			k, ok := byTarget[target]
			if !ok {
				g.Edges = append(g.Edges, Edge{From: f.Path, To: target, Type: EdgeMentions, Origin: OriginDeclared})
				k = len(g.Edges) - 1
				byTarget[target] = k
			}
			g.Edges[k].Mentions = append(g.Edges[k].Mentions, MentionRef{Code: m.Code, Line: m.Line, Rev: m.Rev})
		}
		if len(unknown) > 0 {
			if n := g.node(f.Path); n != nil {
				n.MentionsUnknown = unknown
			}
		}
	}
}
