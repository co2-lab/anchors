// @anchors
//   code: INICN
//   ref: ININT

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/spf13/cobra"
)

// flagsInit guarda as respostas vindas da linha de comando. Ponteiros de propósito: é o
// que distingue "não respondi" (vale o default inferido do disco) de "respondi vazio"
// (`--artifacts=""`, nenhum artefato) — dois casos com resultados opostos.
type flagsInit struct {
	preset       string
	header       bool
	contributing bool
	artifacts    []string
	gates        bool
	colocation   bool
	layers       []string
	governs      []string
	workflow     string
	repo         string
	labels       []string
	watch        bool
	concerns     bool
	gateBlocking string
	severity     string
	lang         string
}

// flagAnswers converte as flags em Respostas, consultando quais foram REALMENTE
// passadas. `cmd.Flags().Changed` é o que permite não confundir o zero-value de um bool
// com uma escolha deliberada de `false`.
func flagAnswers(cmd *cobra.Command, f *flagsInit) (initx.Respostas, error) {
	var r initx.Respostas
	if cmd.Flags().Changed("contributing") {
		r.Contributing = &f.contributing
	}
	if cmd.Flags().Changed("header") {
		r.Header = &f.header
	}
	if cmd.Flags().Changed("gates") {
		r.Gates = &f.gates
	}
	if cmd.Flags().Changed("watch") {
		r.Watch = &f.watch
	}
	if cmd.Flags().Changed("concerns") {
		r.Concerns = &f.concerns
	}
	if cmd.Flags().Changed("colocation") {
		r.Colocation = &f.colocation
	}
	if cmd.Flags().Changed("artifacts") {
		r.Artifacts = &f.artifacts
	}
	if cmd.Flags().Changed("layers") {
		r.Layers = &f.layers
	}
	if cmd.Flags().Changed("workflow") {
		r.Workflow = &f.workflow
	}
	if cmd.Flags().Changed("repo") {
		r.Repo = &f.repo
	}
	if cmd.Flags().Changed("lang") {
		r.Lang = &f.lang
	}
	if cmd.Flags().Changed("gate-blocking") {
		r.GateBlocking = &f.gateBlocking
	}
	if cmd.Flags().Changed("severity") {
		r.Severity = &f.severity
	}
	if cmd.Flags().Changed("labels") {
		r.Labels = &f.labels
	}
	if len(f.governs) > 0 {
		r.Governs = map[string][]string{}
		for _, g := range f.governs {
			guide, tags, ok := strings.Cut(g, "=")
			if !ok {
				return r, fmt.Errorf("--governs expects GUIDE=tag1,tag2 (received %q)", g)
			}
			r.Governs[guide] = strings.Split(tags, ",")
		}
	}
	return r, nil
}

// runInitNonInteractive é o `init` para quem não tem terminal: um agente operando o CLI.
//
// Sem ele, o fluxo em que o usuário pede a uma IA para iniciar o projeto (BOOTSTRAP.md
// §5) trava no comando central — a guarda de TTY aborta, e o agente fica sem como
// prosseguir.
//
// São DUAS chamadas, e a separação é o que dá ao agente o que perguntar ao usuário:
//
//  1. `--questions` devolve as perguntas em JSON, com opções, default inferido do disco,
//     e o que cada resposta MUDA no projeto;
//  2. as respostas voltam em flags, e a saída traz o veredito de CADA uma.
func runInitNonInteractive(cmd *cobra.Command, root string, f *flagsInit, aceitarDefaults bool) error {
	p, err := initx.Infer(root)
	if err != nil {
		return fmt.Errorf("inference: %w", err)
	}
	qs := initx.Questions(p)

	r, err := flagAnswers(cmd, f)
	if err != nil {
		return err
	}

	// SEM respostas, o comando PERGUNTA — não decide. Escrever aceitando todos os
	// defaults produziria, num projeto novo, um anchors.yaml com zero camadas e zero
	// artefatos: carrega sem erro e não governa nada, que é o mesmo arquivo inútil que
	// a guarda de TTY existe para impedir.
	//
	// Aceitar os defaults continua possível, mas tem de ser DITO (`--defaults`):
	// assim "não respondi" e "aceito tudo" nunca são a mesma coisa.
	if !answeredSomething(r) && !aceitarDefaults {
		return emitJSON(map[string]any{
			"projeto":           root,
			"precisa_descobrir": initx.PrecisaDescobrir(root, p),
			"escrito":           false,
			"perguntas":         qs,
			"como_responder": "pass the answers in flags (e.g.: --artifacts=spec,feature,test " +
				"--colocation) and call again; or --defaults to accept the defaults " +
				"inferred from the disk",
		})
	}
	status := initx.ValidateAnswers(qs, r)

	// Uma resposta inválida recusa o CONJUNTO. Escrever as válidas produziria um
	// anchors.yaml que ninguém decidiu por completo — e um arquivo assim carrega sem
	// erro, governa errado, e não acusa a causa.
	if !initx.TudoAceito(status) {
		_ = emitJSON(map[string]any{
			"escrito":   false,
			"respostas": status,
			"erro":      "there are invalid answers — nothing was written",
		})
		return fmt.Errorf("invalid answers; nothing was written")
	}

	var contributing map[string]any
	if err := applyAnswers(root, p, status, &contributing); err != nil {
		return err
	}
	out := map[string]any{
		"escrito":       true,
		"arquivo":       filepath.Join(root, config.DefaultFile),
		"respostas":     status,
		"proximo_passo": nextStepAfter(root, p),
	}
	if contributing != nil {
		out["contributing"] = contributing
	}
	if sim, _ := answerValue(status, "gates").(bool); sim {
		out["gate_scripts"] = i18n.T("init.gate_scripts_note", initx.GateScriptExample(p.Family))
	}
	return emitJSON(out)
}

// answeredSomething diz se veio ao menos uma resposta. É o que separa "quero as perguntas"
// de "aqui estão as respostas" — sem precisar de uma flag para cada intenção.
func answeredSomething(r initx.Respostas) bool {
	return r.Header != nil || r.Contributing != nil || r.Artifacts != nil || r.Gates != nil ||
		r.Colocation != nil || r.Layers != nil || len(r.Governs) > 0 ||
		r.Workflow != nil || r.Repo != nil || r.Labels != nil || r.Watch != nil ||
		r.GateBlocking != nil || r.Severity != nil || r.Lang != nil
}

// applyAnswers monta o anchors.yaml a partir dos status já validados, na mesma ordem
// da TUI — cada decisão restringe a seguinte.
func applyAnswers(root string, p *initx.Proposal, status []initx.StatusResposta, contributing *map[string]any) error {
	cfg := p.Config
	valor := func(id string) any {
		for _, s := range status {
			if s.ID == id {
				return s.Valor
			}
		}
		return nil
	}

	artefatos := map[string]bool{}
	for _, a := range asList(valor("artifacts")) {
		artefatos[a] = true
	}
	initx.ApplyArtifactChoice(cfg, artefatos, map[string]string{
		"guide": p.GuideDir,
		"plan":  p.PlanDir,
	}, p.TestPattern())

	if sim, _ := valor("gates").(bool); sim {
		// Projeto novo (sem código nem artefato no disco) nasce com os gates
		// BLOQUEANTES — ver DefaultGates para o porquê da distinção.
		novo := len(p.CodeDirs) == 0 && !p.HasSpecMD && !p.HasFeature && !p.HasTest
		cfg.Gates = initx.SeedFor(cfg, initx.DefaultGates(artefatos, novo), artefatos)
		choice, _ := valor("gate_blocking").(string)
		initx.ApplyBlocking(cfg.Gates, choice)
	}
	if lang, _ := valor("lang").(string); lang != "" {
		cfg.Lang = lang
		initx.SpellcheckFor(cfg.Gates, lang)
	}
	level, _ := valor("severity").(string)
	cfg.Severity = initx.SeverityFor(level)
	if sim, _ := valor("watch").(bool); sim {
		cfg.Disk, cfg.Processes = initx.WatchSuggestion(root)
	}
	if sim, _ := valor("concerns").(bool); sim {
		cfg.Concerns = initx.DefaultConcerns()
	}
	colocado, _ := valor("colocation").(bool)
	initx.ApplyColocation(cfg, colocado, artefatos, p.TestTemplate())
	// Roots in several languages: a test layer per family, each naming its dialect.
	p.ApplyDialects(cfg)

	// Only an ANSWERED `--layers` prunes. The untouched default means "keep every code
	// layer", which is the TUI's pre-selection.
	if l := asList(valor("layers")); len(l) > 0 && !usedDefault(status, "layers") {
		keep := map[string]bool{}
		for _, n := range l {
			keep[n] = true
		}
		initx.PruneCodeLayers(cfg, keep)
	}

	// O modo é decisão HUMANA (onde a fila mora), e os modos são EXCLUDENTES. It is written
	// even when `local`: an absent block was local by default and by choice alike, and nobody
	// could tell afterwards whether the user was ever asked.
	if modo, _ := valor("workflow").(string); modo != "github" {
		cfg.Workflow = &config.Workflow{Mode: modo}
	} else {
		repo, _ := valor("repo").(string)
		cfg.Workflow = &config.Workflow{
			Mode:   config.ModeGitHub,
			Repo:   repo,
			Labels: asList(valor("labels")),
		}
	}

	initx.SeedFlows(cfg)

	// GOVERNS — validated and echoed as accepted, and then never written: the success
	// JSON said the rules were in while the file governed nothing. One rule per tag, the
	// shape the TUI writes (initx.BuildGovernRules), guides in sorted order.
	if gov, _ := valor("governs").(map[string][]string); len(gov) > 0 {
		guides := make([]string, 0, len(gov))
		for g := range gov {
			guides = append(guides, g)
		}
		sort.Strings(guides)
		for _, g := range guides {
			for _, tag := range gov[g] {
				if tag = strings.TrimSpace(tag); tag != "" {
					cfg.Governs = append(cfg.Governs, config.GovernRule{From: g, Governs: tag})
				}
			}
		}
	}

	// O header guide é semeado se pedido: é o padrão mandatório do bloco @anchors, e
	// sem ele o gate de header não tem régua para confrontar. It is a file of the project
	// like any other: with its header, under a code no file holds, governing the layers it
	// rules — decided before the configuration is saved.
	headerBody, headerRel := "", ""
	if sim, _ := valor("header").(bool); sim {
		guideDir := p.GuideDir
		if guideDir == "" {
			guideDir = "guides"
		}
		headerRel = path.Join(guideDir, "HEADER_GUIDE.md")
		headerBody = initx.WithGuideHeader(initx.RenderHeaderGuide(p.Family, nil), headerRel, "HeaderGuide", initx.TakenCodes(root, cfg))
		initx.SeedGoverns(cfg, headerRel, initx.HeaderLayerTags(cfg))
	}

	seedMinVersion(cfg, common.Version)
	initx.SeedManaged(root, cfg)
	if err := config.Save(cfg, filepath.Join(root, config.DefaultFile)); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	if _, err := initx.EnsureGitignore(root); err != nil {
		return fmt.Errorf("gitignore: %w", err)
	}
	for _, tool := range initx.FormattersOverAnchors(root) {
		fmt.Println("⚠  " + i18n.T("health.formatter_over_anchors", tool))
	}

	if headerRel != "" {
		dest := filepath.Join(root, filepath.FromSlash(headerRel))
		if os.MkdirAll(filepath.Dir(dest), 0o755) == nil {
			_ = os.WriteFile(dest, []byte(headerBody), 0o644)
		}
	}

	// CONTRIBUTING.md: seeded when the project has none; one it already has is never
	// touched, and the section that would be added goes back in the answer instead.
	if sim, _ := valor("contributing").(bool); sim {
		dest := filepath.Join(root, initx.ContributingFile)
		if _, err := os.Stat(dest); err == nil {
			*contributing = map[string]any{"escrito": false, "motivo": "exists", "trecho": initx.ContributingSection(cfg, p.GuideDir)}
		} else if os.WriteFile(dest, []byte(initx.RenderContributing(cfg, p.GuideDir)), 0o644) == nil {
			*contributing = map[string]any{"escrito": true, "arquivo": initx.ContributingFile}
		}
		var agents []map[string]any
		for _, r := range seedAgentFiles(root) {
			a := map[string]any{"arquivo": r.name, "escrito": r.written}
			if r.missing {
				a["motivo"] = "exists"
				a["trecho"] = initx.AgentsPointer
			}
			agents = append(agents, a)
		}
		if *contributing == nil {
			*contributing = map[string]any{}
		}
		(*contributing)["agentes"] = agents
	}
	return nil
}

// nextStepAfter diz ao agente o que fazer em seguida. Um comando que termina sem
// dizer isso obriga quem o chamou a adivinhar a ordem do ciclo.
func nextStepAfter(root string, p *initx.Proposal) string {
	if initx.PrecisaDescobrir(root, p) {
		return "the DISCOVER phase did not happen: run `anchors guide project` and conduct the " +
			"interview with the user before writing any code"
	}
	return "`anchors map build` — without the map, no file exists for the gates; then " +
		"the setup's other decisions (`anchors guide setup`) before the first plan"
}

// answerValue is the value the answer `id` ended with, given or defaulted.
func answerValue(status []initx.StatusResposta, id string) any {
	for _, s := range status {
		if s.ID == id {
			return s.Valor
		}
	}
	return nil
}

// usedDefault says whether the answer `id` was not given and fell back to its default.
func usedDefault(status []initx.StatusResposta, id string) bool {
	for _, s := range status {
		if s.ID == id {
			return s.UsouPada
		}
	}
	return false
}

func asList(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		var out []string
		for _, x := range t {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// emitJSON escreve na saída padrão. Indentado: quem lê isto é um agente, mas um humano
// depurando o fluxo lê a mesma saída.
func emitJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// releaseVersion is a release's version as `min_version` takes it: digits and dots, no `v`.
var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// seedMinVersion writes the release that initialized the project as its `min_version`: the
// file is born with the keys this binary knows, and an older one reading it asks to be
// updated instead of refusing a key it never heard of. A development build names no release
// and writes none; a floor already declared is kept.
func seedMinVersion(cfg *config.Config, running string) {
	if v := strings.TrimPrefix(running, "v"); cfg.MinVersion == "" && releaseVersion.MatchString(v) {
		cfg.MinVersion = v
	}
}
