// @anchors
//   code: NWCMN
//   ref: NWARN

package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/migra"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// kindList names every kind of the catalog, sorted. The help and the refusal named 3 of
// the 7 (spec, feature, test), hiding plan, product, process and action; reading the catalog
// keeps them from drifting again.
func kindList() string {
	kinds := make([]string, 0, len(templates))
	for k := range templates {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return strings.Join(kinds, ", ")
}

// `anchors new <kind> <nome>` emite o ESQUELETO de um artefato da unidade (spec,
// feature, test) já com o cabeçalho @anchors e a identidade (code/ref) resolvidos —
// o piso que o `check` exige. O anchors "não gera conteúdo", mas gerar a MOLDURA
// correta (header + seções obrigatórias) é estrutura, não conteúdo: tira o atrito de
// começar um arquivo e garante que ele nasce conforme.
//
// Parametrizável por kind: cada kind tem seções DEFAULT (entram sempre) e OPCIONAIS
// (entram com --with). --without remove uma default. --list-sections mostra o menu.
func newNewCmd() *cobra.Command {
	var root, codeStr, out, preset string
	var with, without []string
	var listSections bool

	cmd := &cobra.Command{
		Use:   "new <kind> <name>",
		Short: "Emit the skeleton of an artifact (spec, feature, test, plan…) per the ruler",
		Long: `Generates the frame of a unit artifact with the @anchors header and the
identity already resolved:

  anchors new spec Login --out src/screens/Login.spec.md      → new code + default sections
  anchors new spec Calc --preset backend-logic --out src/business-logic/Calc.spec.md
  anchors new spec Login --out <path> --with auth,deps
  anchors new spec Card  --out <path> --without overview
  anchors new feature Login --out <path> --code ABCD
  anchors new spec --list-sections    → sections (with "when to use") and presets of the kind

--out is mandatory: the artifact is born NEXT TO the unit it describes (the spec beside
the code, the feature beside the spec) — never at the repository root.

Kinds: ` + kindList() + `. A spec, plan, product, process flow or action gets a new CODE
(unique in the map); feature and test get a REF (pointing at the spec). Use --code to pin
the identity by hand.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := strings.ToLower(args[0])
			tpl, ok := templates[kind]
			if !ok {
				return fmt.Errorf("unknown kind %q — use: %s", kind, kindList())
			}

			if listSections {
				printSections(kind, tpl)
				return nil
			}
			if len(args) < 2 {
				return fmt.Errorf("provide the unit name (e.g.: `anchors new %s Login`)", kind)
			}
			name := args[1]

			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}

			// identidade: spec é dona (code:), feature/test REFERENCIAM (ref:).
			//
			// A distinção decide de onde a identidade vem, e errá-la produz um órfão por
			// construção: gerar um código NOVO para uma feature faz o `ref:` apontar para
			// uma spec que não existe. Aconteceu — `anchors new feature metadataVersioning`
			// cunhou `MTVA` em vez de referenciar a spec irmã, que declarava `MTVR`. Quem
			// confiasse no scaffold criaria a peça já desconectada da unidade.
			//
			// Então: para feature/test, a identidade é LIDA da spec irmã (o `--out` diz
			// onde a peça nasce; a spec correspondente está no lugar que a Estrutura
			// manda). Só se não houver spec é que se gera — e aí com aviso, porque o mais
			// provável é que o caminho esteja errado, não que a spec deva nascer depois.
			id := strings.ToUpper(codeStr)
			if id == "" && kind != "spec" {
				rcfg, cerr := common.LoadConfig(absRoot)
				if cerr != nil {
					return cerr
				}
				if ref, origem := refDaSpecIrma(absRoot, out, name, rcfg); ref != "" {
					id = ref
					fmt.Printf("identity: `%s` (read from %s)\n", id, filepath.ToSlash(origem))
				}
			}
			if id == "" {
				id, err = resolveNewCode(absRoot, name)
				if err != nil {
					return err
				}
				// O aviso vale para quem REFERENCIA uma spec (`ref:`), e nao para todo
				// kind que nao seja spec.
				//
				// A condicao era `kind != "spec"`, e acusava tambem o `plan` e a
				// `product` — dois artefatos que POSSUEM identidade (`code:`) e nao
				// apontam para spec nenhuma. O texto dizia "a product referencia a spec
				// (`ref:`); sem spec ela nasce ORFA e o unit-complete vai acusar", tres
				// afirmacoes falsas sobre uma doutrina de produto, que nao tem unidade.
				if tpl.idField == "ref" {
					fmt.Printf("warning: no spec found for this target — I generated the code `%s`.\n"+
						"  A %s references the spec (`ref:`); without a spec, it is born ORPHANED and the\n"+
						"  unit-complete gate will flag it. Check the --out, or create the spec first.\n", id, kind)
				}
			}

			sections, ordem, err := resolveSectionsWithPreset(tpl, preset, with, without)
			if err != nil {
				return err
			}

			outPath := out
			if outPath == "" {
				// A RAIZ do repo é o lugar errado em praticamente todo caso: o artefato
				// mora COM a unidade que ele descreve (a spec ao lado do .ts, a feature
				// ao lado da spec). Gravar na raiz por default produz um arquivo que o
				// próprio `check` depois acusa de fora de lugar — então recusamos e
				// dizemos o que fazer, em vez de adivinhar o diretório errado em silêncio.
				return fmt.Errorf("provide where the artifact should be born with --out "+
					"(e.g.: --out packages/backend/business-logic/%s%s). The artifact lives "+
					"next to the unit it describes, not at the repository root", name, tpl.ext)
			}
			if !filepath.IsAbs(outPath) {
				outPath = filepath.Join(absRoot, outPath)
			}

			// Só agora: o dialeto de comentário do header vem da EXTENSÃO do arquivo de
			// destino, então o render precisa do caminho já resolvido.
			// A config traz o DIALETO (para o esqueleto de teste nascer na linguagem certa)
			// e as camadas (para recusar o artefato em camada declarativa). Sem config, o
			// `new` continua funcionando com os defaults — é comando de bootstrap.
			cfg, cerr := common.LoadConfig(absRoot)
			if cerr != nil {
				return cerr
			}
			content := renderArtifact(tpl, name, id, outPath, absRoot, sections, ordem, cfg)
			// A file that refs its unit is born with a code of its own too: since format 7
			// every governed file is addressable by one.
			if tpl.idField == "ref" {
				content = withOwnCode(content, absRoot, outPath, tpl.kind, cfg)
			}
			// A camada do ALVO decide se essa spec pode existir. Recusar aqui é o
			// ponto mais barato: antes do arquivo nascer.
			if cfg != nil {
				if err := refuseIfRecognizedLayer(absRoot, outPath, cfg, kind); err != nil {
					return err
				}
			}
			if _, statErr := os.Stat(outPath); statErr == nil {
				return fmt.Errorf("%s already exists — I do not overwrite (use --out for another path)", outPath)
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
				return err
			}
			fmt.Printf("✓ %s created (%s: %s)\n", outPath, tpl.idField, id)

			// THE PLAN is tracked as a demand of anchors.progress.md from the start, one stage
			// per phase: progress is state and lives apart from
			// the decision, and a plan with no demand invites marking `[x]` in the plan itself.
			if kind == "plan" {
				planRel := common.RelTo(absRoot, outPath)
				var demand string
				if err := progress.Update(absRoot, cfg.ProgressUnit(), func(f *progress.File) error {
					var e error
					demand, e = f.PlanDemand(planRel, content, "")
					return e
				}); err != nil {
					// Not a failure of `new`: the plan was born; it is tracked by hand.
					fmt.Printf("  ⚠ not tracked in %s: %v\n", progress.FileName, err)
				} else {
					fmt.Printf("✓ tracked as demand %s in %s — `anchors progress add task %s …` adds its work\n",
						demand, progress.FileName, demand)
				}
			}

			// The artifact enters the map now, with its unit's links — read alone, not the tree.
			// Before, a new spec had no node until the next `map build`, and the proof of its
			// first test run was dropped for having nowhere to go.
			if cfg != nil {
				if added, err := mapx.AddFilesAt(absRoot, filepath.Join(absRoot, mapx.DefaultPath),
					[]string{common.RelTo(absRoot, outPath)}, cfg); err != nil {
					fmt.Printf("  ⚠ not added to the map (%v) — `anchors map build` will\n", err)
				} else if len(added) > 0 {
					fmt.Printf("✓ added to the map: %s\n", strings.Join(added, ", "))
				}
			}

			fmt.Println("  fill in the sections and run `anchors check --changed " + common.RelTo(absRoot, outPath) + "`")
			return nil
		},
	}

	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&codeStr, "code", "", "use this identity code (otherwise generate a unique one)")
	// It said "default: <name><ext> at the root" — but --out is mandatory, and the root
	// is exactly where the command refuses to write.
	cmd.Flags().StringVar(&out, "out", "", "output path, mandatory: next to the unit the artifact describes")
	cmd.Flags().StringSliceVar(&with, "with", nil, "add OPTIONAL sections (csv)")
	cmd.Flags().StringSliceVar(&without, "without", nil, "remove DEFAULT sections (csv)")
	cmd.Flags().StringVar(&preset, "preset", "", "section set of a unit kind (see --list-sections)")
	cmd.Flags().BoolVar(&listSections, "list-sections", false, "list the sections of the kind and exit")
	return cmd
}

// section é um bloco nomeado do artefato. Default entra sempre (salvo --without);
// !Default entra só com --with. body pode conter os placeholders {name} e {id}.
type section struct {
	Key string
	// As is the catalog section whose TITLE this one takes — a variant body of the same
	// section (`load-states` is a States section): the gates find it by that title, and a
	// project that renamed the section renames this one too.
	As      string
	Title   string
	Default bool
	Body    string
	// Purpose diz QUANDO usar esta seção — o critério de escolha, não o que ela contém.
	// Seções VARIANTES (ex.: `contract` vs `signature`) descrevem o mesmo papel em
	// dialetos diferentes; quem escreve a spec decide qual cabe, e o Purpose torna essa
	// decisão informada em vez de chute.
	Purpose string
	// Variants nomeia as outras seções que cobrem o MESMO papel (alternativas). O
	// --list-sections as mostra juntas, para a escolha ser consciente.
	Variants []string
	// Realizes é a LETRA de tipo de regra que esta seção cataloga (`B` para efeitos,
	// `X` para restrições…). Serve para traduzir o título GENÉRICO do template para o
	// nome que o PROJETO usa: `rule_types` já declara `X → "Modelo de Dado"`, e sem essa
	// ligação o preset emite "Restrições" num projeto onde 50 specs vizinhas escrevem
	// "Modelo de Dado".
	//
	// O problema que resolve, medido: o preset `schema` emitia Contrato/Regras/Auth
	// enquanto os 50 vizinhos usavam Modelo de Dado/Comportamentos/Permissões e Acesso.
	// Duas fontes da própria régua discordando — e o CLI não avisava. Renomear as seções
	// no framework seria pior: poria a convenção de um projeto dentro do engine.
	Realizes string
	// Feeds nomeia os GATES que esta seção alimenta. É a ligação que faltava: sem ela, o
	// catálogo sabe QUANDO usar cada seção (Purpose) mas não sabe que omiti-la CEGA um
	// gate — e a escolha parece preferência de estilo quando é decisão de cobertura.
	//
	// O problema que resolve, medido: um projeto real nasceu com o catálogo empobrecido e
	// escreveu 25 specs `layer: screen`, das quais 24 sem rota. O `route-declared` existe,
	// com doutrina escrita — e ficou cego em 96% dos alvos sem que nada reclamasse. A
	// `Default: true` só age no momento do `anchors new spec`; não alcança spec já escrita.
	//
	// Com este campo o catálogo vira a FONTE ÚNICA: o `--list-sections` mostra "alimenta:
	// route-declared", e o `doctor` deriva os avisos `secao-ausente`/`secao-recomendada`
	// do MESMO lugar — em vez de uma segunda lista em outro arquivo, que divergiria.
	Feeds []string
}

// template descreve a moldura de um kind: dialeto de comentário do header, campo de
// identidade (code|ref), extensão e o catálogo de seções (ordenado).
type template struct {
	kind     string
	ext      string
	idField  string // "code" (dono) ou "ref" (referencia a spec)
	headerFn func(id, outPath string, cs *config.Comments) string
	sections []section
}

// renderArtifact monta o arquivo: header @anchors + seções escolhidas, na ordem do
// catálogo. Substitui {name}/{id} no corpo de cada seção.
// outPath entra porque o dialeto de comentário do header depende da EXTENSÃO real do
// arquivo — um `.py` não leva `//`.
func renderArtifact(t template, name, id, outPath, root string, chosen map[string]bool, ordem []string, cfg *config.Config) string {
	lang, kw := cfg.DialectFor().GherkinFor()
	var b strings.Builder
	// a feature recebe o IDIOMA (para a linha `# language:`); os demais, o caminho (para
	// o dialeto de comentário). Cada headerFn usa o que lhe interessa.
	headerArg := outPath
	if t.kind == "feature" {
		headerArg = lang
	}
	rel := outPath
	if r, err := filepath.Rel(root, outPath); err == nil && filepath.IsAbs(outPath) {
		rel = r
	}
	b.WriteString(t.headerFn(id, headerArg, cfg.CommentsFor(filepath.ToSlash(rel))))
	// A ordem das seções é o FIO DE LEITURA da spec, então ela é do preset quando há um:
	// numa spec de store, "Shape do Estado" precisa vir antes de "Invariantes" (não se
	// pode enunciar invariante sobre um estado que o leitor ainda não conhece). Sem
	// preset, vale a ordem do catálogo.
	// O léxico de seções é da CAMADA do alvo (ver `section_titles`): resolver uma vez,
	// fora do loop.
	camadaDoArtefato := targetLayer(root, outPath, cfg)
	var parts []renderedSection
	for _, s := range sortSections(t, chosen, ordem) {
		body := strings.NewReplacer("{name}", name, "{id}", id).Replace(sectionBody(t.kind, s, cfg))
		// Traduz o título GENÉRICO para o nome que ESTE projeto usa, quando `rule_types`
		// declara um. Sem isso o preset emitia "Restrições" num projeto cujas 50 specs
		// vizinhas escrevem "Modelo de Dado" — duas fontes da própria régua discordando,
		// e o autor tendo de escolher entre obedecer o template ou os vizinhos.
		body = translateTitle(t.kind, body, s, cfg, camadaDoArtefato)
		// {TEST_BODY} é resolvido pelo DIALETO: o esqueleto de caso de teste tem sintaxe,
		// e sintaxe é do projeto (ver testBody em new_templates.go).
		if strings.Contains(body, "{TEST_BODY}") {
			body = strings.ReplaceAll(body, "{TEST_BODY}", testBody(id))
		}
		// A tag de REGIME é do projeto (`derived.regimes` faz o de-para para o regime
		// canônico). Cravar `@unit-level` gerava um cenário que o gate de correspondência
		// não confronta em projeto nenhum que use outro vocabulário — e o `work` já
		// ensinava que "a tag é do PROJETO e não é traduzível". O template contradizia
		// a própria régua.
		body = strings.ReplaceAll(body, "{UNIT_TAG}", unitRegimeTag(cfg))
		// The plan's concerns are the project's (`concerns:`): one answer line per declared
		// concern, its question as the TODO, so the plan is born asking each one.
		if strings.Contains(body, "{CONCERNS}") {
			body = strings.ReplaceAll(body, "{CONCERNS}", concernLines(cfg))
		}
		// palavras-chave do Gherkin no idioma do projeto (default `en`).
		body = strings.NewReplacer(
			"{FEATURE}", kw.Feature, "{SCENARIO}", kw.Scenario, "{OUTLINE}", kw.Outline,
			"{GIVEN}", kw.Given, "{WHEN}", kw.When, "{THEN}", kw.Then, "{EXAMPLES}", kw.Examples,
		).Replace(body)
		parts = append(parts, renderedSection{s: s, body: body})
	}
	if t.kind == "spec" {
		parts = numberRuleCodes(parts, id)
		parts = nestInRulesHome(parts, cfg, camadaDoArtefato)
	}
	for _, p := range parts {
		b.WriteString(p.body)
	}
	return b.String()
}

// renderedSection is a section of the artifact with its body resolved.
type renderedSection struct {
	s    section
	body string
}

// numberRuleCodes keeps two sections of the same letter from defining the same code: each
// template starts its letter at 01, and a spec with the rules and the loading sections was
// born with `-B01` twice. The rules section keeps its codes; another section of the letter
// takes the next free number for each code it would repeat. A section citing a code
// (`Rule uses`) realizes no letter and is left as it is: it cites the rules section's.
func numberRuleCodes(parts []renderedSection, id string) []renderedSection {
	codeRE := regexp.MustCompile(regexp.QuoteMeta(id) + `-([A-Z])(` + config.RuleNumber + `)\b`)
	used := map[string]bool{}
	next := map[string]int{}
	claim := func(i int) {
		for _, m := range codeRE.FindAllStringSubmatch(parts[i].body, -1) {
			if m[1] == parts[i].s.Realizes {
				used[m[0]] = true
				if n, _ := strconv.Atoi(m[2]); n >= next[m[1]] {
					next[m[1]] = n + 1
				}
			}
		}
	}
	order := []int{}
	for i, p := range parts {
		if p.s.Key == "rules" {
			order = append([]int{i}, order...)
		} else if p.s.Realizes != "" {
			order = append(order, i)
		}
	}
	for k, i := range order {
		if k == 0 {
			claim(i)
			continue
		}
		renamed := map[string]string{}
		parts[i].body = codeRE.ReplaceAllStringFunc(parts[i].body, func(code string) string {
			m := codeRE.FindStringSubmatch(code)
			if m[1] != parts[i].s.Realizes || !used[code] {
				return code
			}
			if r, ok := renamed[code]; ok {
				return r
			}
			r := fmt.Sprintf("%s-%s%02d", id, m[1], next[m[1]])
			next[m[1]]++
			renamed[code] = r
			return r
		})
		claim(i)
	}
	return parts
}

// nestInRulesHome puts a section of the rules' letter inside the rules section when the
// layer names the rules section and gives that section no title of its own: there the
// letter's first title in `rule_types` would open a second section for the same rules
// beside the one the layer declares (a project: "Efeitos" beside "Rules (Regras de
// Negócio)"). It goes in as a subsection under its catalog title, in the project's
// language.
func nestInRulesHome(parts []renderedSection, cfg *config.Config, camada string) []renderedSection {
	home := -1
	for i, p := range parts {
		if p.s.Key == "rules" {
			home = i
		}
	}
	if home < 0 || cfg == nil || cfg.SectionTitle("rules", "", camada) == "" {
		return parts
	}
	letter := parts[home].s.Realizes
	var out []renderedSection
	var nested []string
	for i, p := range parts {
		key := p.s.Key
		if p.s.As != "" {
			key = p.s.As
		}
		if i == home || p.s.Realizes != letter || cfg.SectionTitle(key, "", camada) != "" {
			out = append(out, p)
			continue
		}
		title := i18n.TIn(langOf(cfg), "section.title."+titleKey("spec", key))
		if title == "" {
			title = p.s.Title
		}
		body := p.body
		if m := sectionTitleRE.FindStringIndex(body); m != nil {
			body = body[:m[0]] + "### " + title + "\n" + body[m[1]:]
		}
		nested = append(nested, body)
	}
	for i := range out {
		if out[i].s.Key == "rules" {
			out[i].body = strings.TrimRight(out[i].body, "\n") + "\n\n" + strings.Join(nested, "")
		}
	}
	return out
}

// resolveSections aplica with/without ao default do template, validando os nomes.
func resolveSections(t template, with, without []string) (map[string]bool, error) {
	valid := map[string]bool{}
	for _, s := range t.sections {
		valid[s.Key] = true
	}
	for _, w := range append(append([]string{}, with...), without...) {
		if w != "" && !valid[w] {
			return nil, fmt.Errorf("unknown section %q — see `anchors new %s --list-sections`", w, t.kind)
		}
	}
	chosen := map[string]bool{}
	for _, s := range t.sections {
		chosen[s.Key] = s.Default
	}
	for _, w := range with {
		if w != "" {
			chosen[w] = true
		}
	}
	for _, w := range without {
		if w != "" {
			chosen[w] = false
		}
	}
	return chosen, nil
}

// resolveSectionsWithPreset resolve as seções partindo de um PRESET (se dado) em vez
// dos defaults do kind. --with/--without seguem valendo por cima, para refinar.
func resolveSectionsWithPreset(t template, preset string, with, without []string) (map[string]bool, []string, error) {
	if preset == "" {
		c, err := resolveSections(t, with, without)
		return c, nil, err // sem preset: ordem do catálogo
	}
	if t.kind != "spec" {
		return nil, nil, fmt.Errorf("--preset only applies to `spec` (current kind: %s)", t.kind)
	}
	def, ok := specPresets[preset]
	if !ok {
		return nil, nil, fmt.Errorf("unknown preset %q — see `anchors new spec --list-sections`", preset)
	}
	valid := map[string]bool{}
	for _, s := range t.sections {
		valid[s.Key] = true
	}
	for _, w := range append(append([]string{}, with...), without...) {
		if w != "" && !valid[w] {
			return nil, nil, fmt.Errorf("unknown section %q — see `anchors new %s --list-sections`", w, t.kind)
		}
	}
	chosen := map[string]bool{}
	for _, s := range t.sections {
		chosen[s.Key] = false
	}
	for _, k := range def.Sections {
		chosen[k] = true
	}
	for _, w := range with {
		if w != "" {
			chosen[w] = true
		}
	}
	for _, w := range without {
		if w != "" {
			chosen[w] = false
		}
	}
	return chosen, def.Sections, nil
}

// sortSections devolve as seções escolhidas na ORDEM do preset (quando há um), com as
// adicionadas por --with logo depois — na ordem do catálogo, que é o único critério
// disponível para quem o preset não previu.
func sortSections(t template, chosen map[string]bool, ordem []string) []section {
	porChave := map[string]section{}
	for _, s := range t.sections {
		porChave[s.Key] = s
	}
	var out []section
	visto := map[string]bool{}
	for _, k := range ordem {
		if chosen[k] && !visto[k] {
			if s, ok := porChave[k]; ok {
				out = append(out, s)
				visto[k] = true
			}
		}
	}
	for _, s := range t.sections {
		if chosen[s.Key] && !visto[s.Key] {
			out = append(out, s)
			visto[s.Key] = true
		}
	}
	return out
}

func printSections(kind string, t template) {
	fmt.Println(i18n.T("new.sections.header", kind) + "\n")
	for _, s := range t.sections {
		tag := i18n.T("new.sections.tag_optional")
		if s.Default {
			tag = i18n.T("new.sections.tag_default")
		}
		// O TÍTULO da seção é o mesmo que vai para dentro do artefato: resolvido pelo
		// catálogo `section.title.*`, com o literal do catálogo como piso para as seções
		// que não são `##` (os fragmentos de cabeçalho) e para idioma sem tradução.
		titulo := s.Title
		if tr := i18n.TIn(i18n.Current(), "section.title."+titleKey(t.kind, s.Key)); tr != "" {
			titulo = tr
		}
		fmt.Printf("  [%s] %-12s %s\n", tag, s.Key, titulo)
		// O Purpose também é traduzido; o literal do catálogo é o piso para idioma sem
		// tradução, e para seção nova cuja chave ainda não foi escrita.
		if proposito := sectionPurpose(t.kind, s); proposito != "" {
			fmt.Printf("             ↳ %s: %s\n", i18n.T("new.sections.when"), proposito)
		}
		if len(s.Variants) > 0 {
			fmt.Printf("             ↳ "+i18n.T("new.sections.alt")+"\n", strings.Join(s.Variants, ", "))
		}
		// Os gates que a seção alimenta. É o que torna a escolha uma decisão de COBERTURA
		// em vez de preferência de estilo: omitir a seção cega o gate, e sem esta linha
		// quem lê não tem como saber.
		if len(s.Feeds) > 0 {
			fmt.Printf("             ↳ "+i18n.T("new.sections.feeds")+"\n", strings.Join(s.Feeds, ", "))
		}
	}
	if kind == "spec" && len(specPresets) > 0 {
		fmt.Println("\n" + i18n.T("new.sections.presets"))
		names := make([]string, 0, len(specPresets))
		for n := range specPresets {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			p := specPresets[n]
			fmt.Printf("  %-15s %s\n", n, p.Desc)
			fmt.Printf("  %-15s   "+i18n.T("new.sections.of")+"\n", "", strings.Join(p.Sections, ", "))
		}
	}
	fmt.Println("\n" + i18n.T("new.sections.footer1"))
	fmt.Println(i18n.T("new.sections.footer2"))
}

// resolveNewCode gera um código único para a unidade, ligado à Estrutura (usa o
// prefixo de módulo da layer se houver) — mesma lógica de `anchors code`.
func resolveNewCode(root, nameOrPath string) (string, error) {
	mapPath := filepath.Join(root, mapx.DefaultPath)
	taken, _, err := takenCodes(mapPath)
	if err != nil {
		// sem mapa (projeto novo): gera sem checar unicidade — melhor que travar.
		taken = map[string]bool{}
	}
	// A config vem ANTES de qualquer geração, e fora do ramo do caminho: é o `Load` que
	// dispara o SetSlotsHook, e sem ele o gerador emite no comprimento canônico (5) mesmo
	// num projeto que declara `code_lengths: [4]`. O `Load` já morou dentro do `if` abaixo,
	// e o efeito era `anchors new spec receiptMatch` → RCMTR (5) enquanto o MESMO comando
	// com caminho → RCMT (4): a identidade dependia da forma do argumento, não do projeto.
	cfg, cfgErr := config.Load(filepath.Join(root, config.DefaultFile))
	// Camada 1 (code_prefix da layer) tem precedência; senão o caminho decide via
	// GenerateFromPath (dir-pai p/ basename genérico ou desempate de colisão).
	if strings.ContainsRune(nameOrPath, '/') {
		prefix := ""
		if cfgErr == nil {
			rel := common.RelTo(root, nameOrPath)
			if layer, _ := scan.Classify(rel, cfg); layer != "" {
				if l, ok := cfg.Layers[layer]; ok {
					prefix = l.CodePrefix
				}
			}
		}
		if prefix != "" {
			return code.GenerateFromPathWithPrefix(nameOrPath, cfg.UnitName(nameOrPath), prefix, cfg.DialectAt(nameOrPath).IsGenericBasename(cfg.UnitName(nameOrPath)), taken), nil
		}
		return code.GenerateFromPath(nameOrPath, cfg.UnitName(nameOrPath), cfg.DialectAt(nameOrPath).IsGenericBasename(cfg.UnitName(nameOrPath)), taken), nil
	}
	return code.GenerateUnique(nameOrPath, taken), nil
}

// refuseIfRecognizedLayer barra a criação de uma SPEC para um alvo de camada
// RECONHECIDA (`regime: declarativo` — dao/infra/resource). Essas camadas são
// declaradas justamente para SAIR do escrutínio: elas não originam regra, logo não têm
// spec. Sem esta guarda a ferramenta gera alegremente o arquivo que a doutrina proíbe —
// e a contradição só aparece muito depois, na revisão (ou nunca).
//
// A checagem é sobre o ALVO que a spec descreveria (o `.ts` irmão), não sobre o
// caminho da própria spec.
func refuseIfRecognizedLayer(root, outPath string, cfg *config.Config, kind string) error {
	if kind != "spec" || cfg == nil {
		return nil
	}
	rel, err := filepath.Rel(root, outPath)
	if err != nil {
		return nil // fora da raiz: não é nosso caso
	}
	// o alvo é o irmão sem o sufixo .spec.md — tentamos as extensões usuais.
	base := strings.TrimSuffix(rel, ".spec.md")
	for _, ext := range []string{".ts", ".tsx", ".go", ".py", ".js"} {
		layer, _ := scan.Classify(base+ext, cfg)
		if layer == "" {
			continue
		}
		l, ok := cfg.Layers[layer]
		if !ok || l.Regime != "declarativo" {
			continue
		}
		return fmt.Errorf("`%s` is a RECOGNIZED layer (regime: declarativo) — it has no spec.\n"+
			"  Layers like this are declared in anchors.yaml precisely to leave scrutiny: "+
			"they do not originate rules (they only translate/configure), so there is nothing to specify.\n"+
			"  If there is a DECISION to document, it belongs to the layer that decides (e.g.: the schema "+
			"decides the model; the DAO only translates it). See `layers.%s` in anchors.yaml.", layer, layer)
	}
	return nil
}

// unitRegimeTag devolve a tag que ESTE projeto usa para o regime unitário, lida do
// de-para `derived.regimes`. Sem de-para declarado, emite um marcador TODO em vez de
// chutar uma tag: um cenário com a tag errada passa despercebido (nenhum gate o
// confronta), enquanto um TODO visível é corrigido na hora.
func unitRegimeTag(cfg *config.Config) string {
	if cfg != nil && cfg.Derived != nil {
		// ordena para o resultado ser estável entre execuções (mapa não tem ordem).
		var tags []string
		for tag, canônico := range cfg.Derived.Regimes {
			if canônico == "unit" {
				tags = append(tags, tag)
			}
		}
		if len(tags) > 0 {
			sort.Strings(tags)
			return "@" + tags[0]
		}
	}
	return "@TODO-tag-de-regime (declare o de-para em `derived.regimes` do anchors.yaml)"
}

// refDaSpecIrma acha a identidade que uma feature/teste deve REFERENCIAR: o `code:` da
// spec da mesma unidade. Procura onde a Estrutura manda a spec morar — ao lado da peça
// (co-location) — tentando os sufixos usuais sobre o mesmo tronco de nome.
//
// Devolve (código, caminho-de-onde-veio) ou ("", "") se não achar.
func refDaSpecIrma(root, outPath, name string, cfg *config.Config) (string, string) {
	if outPath == "" {
		return "", ""
	}
	abs := outPath
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, outPath)
	}
	dir := filepath.Dir(abs)
	// The unit's name: the file's without what the layers add to it (`x.feature`,
	// `x.test.ts` where a template names a test so).
	base := cfg.UnitName(abs)
	if base == "" {
		base = name
	}
	cand := filepath.Join(dir, base+".spec.md")
	b, err := os.ReadFile(cand)
	if err != nil {
		return "", ""
	}
	if c := codeDoHeaderSpec(string(b)); c != "" {
		rel, rerr := filepath.Rel(root, cand)
		if rerr != nil {
			rel = cand
		}
		return c, rel
	}
	return "", ""
}

// Compilado por CHAMADA e não em `var`: o comprimento do código vem da config do
// projeto (`code_lengths`), carregada DEPOIS dos globais. Um `var` congelaria o
// default e a declaração do projeto não teria efeito.
func specHeaderCodeRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `code:\s*([A-Z0-9]` + config.CodeLengthPattern() + `)\b`)
}

func codeDoHeaderSpec(content string) string {
	if m := specHeaderCodeRE().FindStringSubmatch(content); m != nil {
		return m[1]
	}
	return ""
}

// translateTitle substitui o cabeçalho `## <genérico>` pelo nome que o projeto usa para a
// mesma letra de tipo de regra.
//
// A fonte é `rule_types[].sections` — que o projeto JÁ declara para o gate `rule-types`.
// Nada novo a configurar: a informação existia e não estava ligada ao `new`.
//
// Usa o PRIMEIRO título declarado para a letra, que é a convenção dominante do projeto.
// Se o projeto não declara a letra, o título genérico fica — o framework não inventa nome.
// langOf devolve o idioma do projeto, com o default do framework quando não declarado.
// sectionBody resolve o CORPO da seção no idioma do projeto, caindo no literal do
// catálogo quando não há tradução — o que mantém funcionando toda seção cuja chave ainda
// não foi escrita.
//
// O `\n` vem escapado do JSON (o catálogo guarda a mesma forma que o código-fonte Go
// escreve), então é desfeito aqui.
func sectionBody(kind string, s section, cfg *config.Config) string {
	t := i18n.TIn(langOf(cfg), "section.body."+titleKey(kind, s.Key))
	if t == "" {
		return s.Body
	}
	return strings.ReplaceAll(t, `\n`, "\n")
}

// sectionPurpose resolve o "quando usar" da seção no idioma corrente, caindo no literal
// do catálogo quando não há tradução.
func sectionPurpose(kind string, s section) string {
	if t := i18n.TIn(i18n.Current(), "section.purpose."+titleKey(kind, s.Key)); t != "" {
		return t
	}
	return s.Purpose
}

// concernLines are the plan's answer lines, one per declared concern, each a TODO carrying the
// concern's question; with none declared, the line that says how to declare them.
func concernLines(cfg *config.Config) string {
	names := cfg.ConcernNames()
	if len(names) == 0 {
		return i18n.TIn(langOf(cfg), "new.concerns_none") + "\n"
	}
	var b strings.Builder
	for _, n := range names {
		b.WriteString("@concern " + n + ": TODO")
		if ask := cfg.ConcernAsk(n); ask != "" {
			b.WriteString(" — " + ask)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func langOf(cfg *config.Config) string {
	if cfg != nil && cfg.Lang != "" {
		return cfg.Lang
	}
	return i18n.Default
}

// titleKey converte a chave da seção no sufixo usado no catálogo i18n: as chaves JSON
// separam palavras por `_`, e as do catálogo de seções por `-`. TODAS as do plano ganham
// o prefixo `plan_`, porque a mesma palavra nomeia seções diferentes nos dois tipos.
//
// A lista era de chaves, e deixava `title` de fora: o plano gerado recebia o corpo do
// título de SPEC ("— TODO purpose in one sentence"), e o `section.purpose.phases` escrito
// para o plano nunca era lido, porque o plano procurava `plan_phases`. Pelo tipo do
// artefato não há o que esquecer quando uma seção nova entra.
func titleKey(kind, k string) string {
	k = strings.ReplaceAll(k, "-", "_")
	if kind == "plan" {
		return "plan_" + k
	}
	return k
}

func translateTitle(kind, body string, s section, cfg *config.Config, camada string) string {
	if cfg == nil {
		return body
	}
	// 1) `section_titles` renomeia POR CHAVE — cobre qualquer seção do catálogo.
	//
	// A tradução por `rule_types` (abaixo) só alcança seções que realizam uma letra de
	// regra, e era a única que existia. As três seções que divergiram num E2E real —
	// `contract`, `domain`, `effects` — não têm `Realizes`, então nunca eram traduzidas:
	// o preset emitia "Contrato/Domínio/Efeitos" onde as 50 specs vizinhas escreviam
	// "Modelo de Dado/Comportamentos/Notas de Implementação", e NENHUMA das três
	// coincidia. Dois agentes escreveram em dialetos opostos, cada um obedecendo a uma
	// fonte da régua, os dois verdes nos gates.
	titleOf := s.Key
	if s.As != "" {
		titleOf = s.As
	}
	local := cfg.SectionTitle(titleOf, "", camada)
	// 2) `rule_types.sections` continua valendo para as seções de regra — é onde o
	// projeto já declarava o nome da seção junto com a letra que ela cataloga.
	if local == "" && s.Realizes != "" {
		local = ownSectionTitle(cfg.RuleTypes, s.Realizes)
	}
	// 3) o IDIOMA do projeto (`lang:`). Último na precedência de propósito: o léxico
	// próprio do projeto vence a tradução do framework — quem declarou "Modelo de Dado"
	// quer "Modelo de Dado", não "Domain", mesmo num projeto `lang: en`.
	//
	// Antes deste passo o catálogo emitia PORTUGUÊS para todo projeto — inclusive
	// `lang: en` e `lang: es` —, contradizendo o default do próprio framework
	// (i18n.Default = "en"). Ninguém tropeçou porque os dois projetos que existiam eram
	// pt-BR: o defeito era invisível para seus únicos usuários.
	if local == "" {
		local = i18n.TIn(langOf(cfg), "section.title."+titleKey(kind, titleOf))
	}
	if local == "" {
		return body
	}
	m := sectionTitleRE.FindStringSubmatch(body)
	if m == nil || strings.EqualFold(strings.TrimSpace(m[2]), local) {
		return body
	}
	return strings.Replace(body, m[0], m[1]+" "+local+"\n", 1)
}

var sectionTitleRE = regexp.MustCompile(`(?m)^(#{2,4})\s+([^\n]+)\n`)

// targetLayer resolve a camada da unidade que este artefato descreve — usada para achar
// o léxico de seções DAQUELA camada (`section_titles`). O alvo é o irmão sem o sufixo de
// peça derivada; sem alvo reconhecível, devolve vazio e vale o padrão do framework.
// artifactDialect is the dialect of the file being written: its layer's.
func artifactDialect(root, outPath string, cfg *config.Config) config.Dialect {
	rel, err := filepath.Rel(root, outPath)
	if err != nil {
		return cfg.DialectFor()
	}
	return cfg.DialectAt(filepath.ToSlash(rel))
}

func targetLayer(root, outPath string, cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	rel, err := filepath.Rel(root, outPath)
	if err != nil {
		return ""
	}
	// A camada do ALVO primeiro, sempre. Classificar o próprio caminho da peça devolve a
	// camada genérica da peça (`spec`, `feature`) — que não tem léxico próprio e não é a
	// unidade que a spec descreve. Tentar o alvo depois nunca acontecia, porque a peça
	// sempre casa: a spec de um modelo era classificada como `spec`, não `schema-model`.
	base := strings.TrimSuffix(strings.TrimSuffix(rel, ".spec.md"), ".feature")
	if base != rel {
		exts := []string{".ts", ".tsx", ".go", ".py", ".js"}
		// O alvo que EXISTE no disco decide. Sem isto, a primeira extensão que casa
		// QUALQUER camada vence — e um catch-all casa tudo: a spec de uma tela
		// (`P.spec.md`, irmã de `P.tsx`) era classificada como `mobile-code`, porque
		// `P.ts` casava o catch-all e a busca parava ali. A camada errada traz o léxico
		// errado, e a spec nasce em dialeto que nenhuma vizinha usa.
		for _, ext := range exts {
			if _, err := os.Stat(filepath.Join(root, base+ext)); err != nil {
				continue
			}
			if l, _ := scan.Classify(base+ext, cfg); l != "" {
				return l
			}
		}
		// Nenhum alvo no disco (a spec nasce ANTES do código, que é o caso normal):
		// a extensão mais específica vence a mais genérica — `.tsx` antes de `.ts`,
		// porque quem tem camada própria costuma ser a específica.
		for _, ext := range []string{".tsx", ".ts", ".go", ".py", ".js"} {
			if l, _ := scan.Classify(base+ext, cfg); l != "" {
				return l
			}
		}
	}
	if l, _ := scan.Classify(rel, cfg); l != "" {
		return l
	}
	return ""
}

// withOwnCode writes, in a rendered header that only refs its unit, the file's own code —
// generated from its name and its type, unique among the codes of the map.
func withOwnCode(content, absRoot, outPath, kind string, cfg *config.Config) string {
	taken, _, err := takenCodes(filepath.Join(absRoot, mapx.DefaultPath))
	if err != nil {
		taken = map[string]bool{}
	}
	rel, err := filepath.Rel(absRoot, outPath)
	if err != nil {
		rel = outPath
	}
	rel = filepath.ToSlash(rel)
	f := scan.File{Path: rel, Kind: kind}
	if cfg != nil {
		f.Layer = targetLayer(absRoot, outPath, cfg)
	}
	c, ok := migra.FileCodeFor(f, cfg, taken)
	if !ok {
		// Every code the file could take is taken: none is written, and a person chooses one.
		fmt.Fprintf(os.Stderr, "⚠ %s: the generator finds no free code — write one in its header and say why (`@code-chosen: <why>`)\n", rel)
		return content
	}
	return migra.WithHeaderCode(content, c, cfg.CommentsFor(rel))
}

// ownSectionTitle is the section title the project lists for a rule letter that is the
// letter's OWN: the first of its titles no other letter lists too. A section every letter
// lists — "Uso das regras", where rules of all letters say what they use — is no letter's
// title, and taking it as the first made the scaffold write three sections under that one
// name, for the effects, the constraints and the uses (reported from a project). With no
// title of its own, the first is kept.
func ownSectionTitle(types []config.RuleType, letter string) string {
	shared := map[string]int{}
	for _, rt := range types {
		seen := map[string]bool{}
		for _, t := range rt.Sections {
			k := strings.ToLower(strings.TrimSpace(t))
			if !seen[k] {
				seen[k] = true
				shared[k]++
			}
		}
	}
	for _, rt := range types {
		if !strings.EqualFold(rt.Letter, letter) || len(rt.Sections) == 0 {
			continue
		}
		for _, t := range rt.Sections {
			if shared[strings.ToLower(strings.TrimSpace(t))] == 1 {
				return t
			}
		}
		return rt.Sections[0]
	}
	return ""
}
