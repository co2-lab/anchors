// @anchors
//   code: PLINP
//   ref: RCPLR

package recode

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/scan"
)

// FileChange é o que o recode faria num arquivo: o conteúdo novo e as ocorrências que
// motivaram a troca (para o dry-run mostrar).
type FileChange struct {
	Path        string
	Occurrences []Occurrence
	NewContent  string
	count       int
}

// FileRename é um arquivo cujo NOME contém o código: o recode faz git mv (dialeto).
type FileRename struct {
	From, To string
}

// Plan é o resultado do planejamento: os arquivos a mudar + as validações.
type Plan struct {
	Old, New string
	Files    []FileChange
	Total    int // total de substituições de CONTEÚDO

	// Dialeto de projeto (só quando o anchors.yaml declara `recode:`):
	TestIDs      int          // substituições de prefixo de testID (parte do Total? não — separado)
	Renames      []FileRename // arquivos a renomear (git mv)
	TestIDLegacy string       // aviso: prefixo esperado ausente, mas este candidato existe

	// TestIDUndeclared counts the testIDs prefixed by the old code in lower case when the
	// project declares no testID convention: the recode leaves them, and says what to declare.
	TestIDUndeclared int
	// FormsRefused are the testID forms left out because another unit's code cuts to the
	// same prefix, each with that unit.
	FormsRefused []string
}

// BuildPlan varre o projeto e monta o plano de recode de OLD→NEW. Valida:
//   - OLD e NEW bem-formados;
//   - NEW não está em uso por OUTRA unidade (colisão) — a menos que seja o próprio OLD;
//   - OLD realmente existe em algum arquivo (senão não há o que renomear).
//
// Não escreve nada — só lê. O comando decide dry-run vs apply.
func BuildPlan(root string, cfg *config.Config, old, new string) (*Plan, error) {
	// O comprimento vem do `code_lengths` do projeto, e a mensagem diz qual. Ela dizia
	// "expected 4 chars" fixo — mentira num projeto de código de 5, que recebia a
	// recusa de um código de 4 com a instrução de usar 4.
	if !ValidCode(old) {
		return nil, errors.New(i18n.T("recode.source_invalid", old, lengthsText()))
	}
	if !ValidCode(new) {
		return nil, errors.New(i18n.T("recode.target_invalid", new, lengthsText()))
	}
	if old == new {
		return nil, fmt.Errorf("source and target are the same code (%s)", old)
	}

	files, err := scan.Walk(root, cfg)
	if err != nil {
		return nil, fmt.Errorf("scanning the project: %w", err)
	}

	// Colisão: NEW já é de alguma unidade? Pelo header (`code: NEW`) ou por um código de
	// cenário dela (`NEW-B01`). A versão anterior comparava o NEW nu com `f.Codes`, que
	// só guarda códigos de cenário (`NEW-B01`) — nunca iguais a um código nu, então a
	// checagem nunca disparava e o recode fundia duas identidades em silêncio.
	for _, f := range files {
		if owns(f, new) {
			return nil, errors.New(i18n.T("recode.target_in_use", new, f.Path))
		}
	}

	// Dialeto de projeto (opcional): prefixo de testID + patterns de nome de arquivo.
	oldTID, newTID := "", ""
	// A file whose name holds the old code on its boundaries is renamed with it, declared or
	// not, as `code fix` renames it: a flow named by its scenario's code left behind ran no more.
	filePatterns := []string{"**/*{{code}}*"}
	plan := &Plan{Old: old, New: new}
	type form struct{ old, new string }
	var forms []form
	if cfg.Recode != nil {
		oldTID = TestIDPrefix(old, cfg.Recode.TestID)
		newTID = TestIDPrefix(new, cfg.Recode.TestID)
		filePatterns = append(append([]string(nil), cfg.Recode.FilePatterns...), filePatterns...)
		for _, f := range cfg.Recode.TestIDForms {
			o, n := TestIDPrefix(old, f), TestIDPrefix(new, f)
			if o == "" || n == "" || o == n || o == oldTID {
				continue
			}
			if CutsCode(f) {
				if other := sharedCut(files, f, o, old); other != "" {
					plan.FormsRefused = append(plan.FormsRefused, fmt.Sprintf("%s (%s cuts to the same prefix)", f, other))
					continue
				}
			}
			forms = append(forms, form{o, n})
		}
	}
	undeclared := oldTID == "" && len(forms) == 0
	governed := map[string]bool{}
	legacyHits := 0 // ocorrências de um prefixo de testID divergente (aviso de legado)
	for _, f := range files {
		governed[f.Path] = true
		content, rerr := os.ReadFile(filepath.Join(root, f.Path))
		if rerr != nil {
			continue
		}
		if undeclared {
			plan.TestIDUndeclared += CountTestIDPrefix(string(content), strings.ToLower(old))
		}
		occ := Find(string(content), old)
		newContent, n := Rewrite(string(content), old, new)

		// dialeto: troca também o prefixo de testID derivado (se declarado).
		tn := 0
		if oldTID != "" {
			newContent, tn = RewriteTestIDs(newContent, oldTID, newTID)
			plan.TestIDs += tn
			// aviso de legado: só olhamos arquivos DA UNIDADE (que têm header/scenario do
			// código) — se este arquivo tem testIDs mas o prefixo esperado não bateu, é
			// um prefixo divergente (recode manual anterior). Não conhecemos o prefixo
			// antigo; só que o esperado sumiu e há testIDs. Conta independente das
			// outras trocas no arquivo.
			if tn == 0 && n > 0 {
				legacyHits += CountAnyTestID(string(content))
			}
		}
		for _, fm := range forms {
			var k int
			newContent, k = RewriteTestIDs(newContent, fm.old, fm.new)
			tn += k
			plan.TestIDs += k
		}

		if n == 0 && tn == 0 {
			continue
		}
		plan.Files = append(plan.Files, FileChange{
			Path: f.Path, Occurrences: occ, NewContent: newContent, count: n + tn,
		})
		plan.Total += n
	}

	// The versioned files the map does not govern — a runner script, the progress file —
	// follow the rule and scenario codes, never the bare code, which there is as likely a
	// word (`RewriteRuleCodes`); the configuration follows the code where it is cited as one.
	// Only what git tracks: an untracked file may be another session's work.
	tracked, _ := trackedFiles(root)
	for _, rel := range tracked {
		if governed[rel] || rel == "anchors.graph.yaml" || rel == "anchors.signals.jsonl" {
			continue
		}
		b, rerr := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if rerr != nil || !isText(b) {
			continue
		}
		var out string
		var n int
		if rel == config.DefaultFile {
			out, n = RewriteCited(string(b), old, new)
		} else {
			out, n = RewriteRuleCodes(string(b), old, new)
		}
		if n == 0 {
			continue
		}
		plan.Files = append(plan.Files, FileChange{Path: rel, Occurrences: Find(string(b), old), NewContent: out, count: n})
		plan.Total += n
	}

	// renames de arquivo cujo NOME contém o código (dialeto).
	if len(filePatterns) > 0 {
		if renames, rerr := findRenames(root, old, new, filePatterns); rerr == nil {
			plan.Renames = renames
		}
	}

	// aviso de legado: o prefixo de testID esperado (oldTID) não apareceu em lugar
	// nenhum, mas há um candidato divergente (ex.: código-antigo minúsculo). Reporta.
	if oldTID != "" && plan.TestIDs == 0 && legacyHits > 0 {
		plan.TestIDLegacy = fmt.Sprintf("the expected testID prefix %q was not found; "+
			"there are %d testID(s) with a divergent prefix (likely a previous manual recode). "+
			"The recode does NOT touch them (it does not guess) — standardize them by hand to the prefix derived from the code", oldTID, legacyHits)
	}

	if plan.Total == 0 && plan.TestIDs == 0 && len(plan.Renames) == 0 && plan.TestIDUndeclared == 0 {
		return nil, fmt.Errorf("the code %s does not appear in any file of the project", old)
	}
	sort.Slice(plan.Files, func(i, j int) bool { return plan.Files[i].Path < plan.Files[j].Path })
	return plan, nil
}

// sharedCut is another unit whose code a cutting form gives the same prefix as the old code:
// renaming that prefix would rename the other unit's testIDs too.
func sharedCut(files []scan.File, form, prefix, old string) string {
	seen := map[string]bool{}
	for _, f := range files {
		c := f.HeaderCode
		if c == "" || c == old || seen[c] {
			continue
		}
		seen[c] = true
		if TestIDPrefix(c, form) == prefix {
			return c
		}
	}
	return ""
}

// trackedFiles are the files git tracks, relative to root; known=false outside git.
func trackedFiles(root string) ([]string, bool) {
	cmd := exec.Command("git", "ls-files", "--cached", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, filepath.ToSlash(f))
		}
	}
	return files, true
}

// isText says a file is text to rewrite: valid UTF-8 with no NUL byte — never a baseline.
func isText(b []byte) bool { return bytes.IndexByte(b, 0) < 0 && utf8.Valid(b) }

// owns diz se o arquivo já pertence ao código: declarado no header ou prefixo de um
// dos seus códigos de cenário.
func owns(f scan.File, code string) bool {
	if f.HeaderCode == code {
		return true
	}
	for _, c := range f.Codes {
		if strings.HasPrefix(c, code+"-") {
			return true
		}
	}
	return false
}

// lengthsText descreve os comprimentos de código aceitos (`5`, `4/6`) — os mesmos que o
// ValidCode aplica.
func lengthsText() string {
	parts := make([]string, len(config.CodeLengths))
	for i, l := range config.CodeLengths {
		parts[i] = strconv.Itoa(l)
	}
	return strings.Join(parts, "/")
}

// Revisions are the revision of each file's content after the plan, at the path it ends at:
// what a rebuilt map gives the files the recode rewrote or renamed.
func (p *Plan) Revisions() map[string]string {
	to := map[string]string{}
	for _, r := range p.Renames {
		to[r.From] = r.To
	}
	out := map[string]string{}
	for _, fc := range p.Files {
		path := fc.Path
		if t, ok := to[path]; ok {
			path = t
		}
		out[path] = scan.ShortHash([]byte(fc.NewContent))
	}
	return out
}

// findRenames varre o filesystem (não só as layers — .png/.yaml podem estar fora do
// grafo) por arquivos cujo NOME casa os patterns para o código old, e devolve o git mv.
func findRenames(root, old, new string, patterns []string) ([]FileRename, error) {
	var out []FileRename
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel) // the project's paths, as the map and the patterns write them
		if FileMatchesCode(rel, old, patterns) {
			to := RenameFilePath(rel, old, new)
			if to != rel {
				out = append(out, FileRename{From: rel, To: to})
			}
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
	return out, err
}

func skipDir(name string) bool {
	switch name {
	case "node_modules", ".git", "dist", "build", "vendor", ".next", "coverage", ".expo":
		return true
	}
	return false
}

// Apply grava as mudanças do plano no disco: reescreve conteúdo e renomeia arquivos
// (git mv, com fallback para rename simples fora de repo git). Retorna quantos
// arquivos foram escritos + renomeados.
func (p *Plan) Apply(root string) (int, error) {
	written := 0
	for _, fc := range p.Files {
		abs := filepath.Join(root, fc.Path)
		info, err := os.Stat(abs)
		mode := os.FileMode(0o644)
		if err == nil {
			mode = info.Mode()
		}
		if err := os.WriteFile(abs, []byte(fc.NewContent), mode); err != nil {
			return written, fmt.Errorf("writing %s: %w", fc.Path, err)
		}
		written++
	}
	for _, r := range p.Renames {
		if err := gitMoves(root, r.From, r.To); err != nil {
			return written, fmt.Errorf("renaming %s → %s: %w", r.From, r.To, err)
		}
		written++
	}
	return written, nil
}

// gitMoves renomeia via `git mv` (preserva history + stage). FORA de um repositório,
// cai num os.Rename simples — ali o rename É o comportamento certo, e não há histórico
// a preservar.
//
// O que ele deliberadamente NÃO faz é usar o rename para contornar uma RECUSA do git.
// A versão anterior tratava as duas coisas como uma só ("não é repo git (ou git mv
// falhou) → rename direto"), e a diferença é grande: quando há repositório e o `git mv`
// falha, ele está recusando por um motivo — conflito em curso, lock do índice, arquivo
// fora do controle de versão. Mover assim mesmo deixa o índice inconsistente com o
// disco, em silêncio.
//
// O estrago era proporcional ao comando: o recode renomeia em MASSA. Bastava a recusa
// no meio de 40 renomeações para metade ir staged e metade ir untracked+deleted, com
// `Apply` retornando sucesso — e o rastro que permitiria desfazer é exatamente o que
// não foi criado.
func gitMoves(root, from, to string) error {
	if dir := filepath.Dir(filepath.Join(root, to)); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	if gitmeta.Check(root) != gitmeta.Disponível {
		// Sem git ou sem repositório: o rename é o único caminho, e é o correto.
		return os.Rename(filepath.Join(root, from), filepath.Join(root, to))
	}
	// SEM `-k`. O `-k` manda o git PULAR em silêncio o que não consegue mover (um
	// arquivo ainda não rastreado, por exemplo) e sair com status 0 — o rename não
	// acontece, `err` é nil, e o Apply conta como feito. Um projeto recém-inicializado,
	// onde nada foi commitado ainda, teria o recode anunciando "✓ 40 arquivos
	// reescritos" com os 40 parados no lugar.
	cmd := exec.Command("git", "mv", from, to)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	// Arquivo ainda não rastreado não é recusa a respeitar: não há histórico a
	// preservar, então o rename direto faz o que o usuário pediu — e o índice não fica
	// inconsistente, porque o git nunca soube deste arquivo.
	if strings.Contains(string(out), "not under version control") {
		return os.Rename(filepath.Join(root, from), filepath.Join(root, to))
	}
	return fmt.Errorf("`git mv %s %s` refused: %s\n"+
		"   (there is a repository here, so the file was NOT moved behind its back — moving without "+
		"git would leave the index diverging from disk, and that is what makes undoing hard)",
		from, to, strings.TrimSpace(string(out)))
}

// Batch is the cited-only rename of many codes at once, as a migration makes it: one walk
// of the project, each file read and rewritten once for every code, and the files whose
// names carry a code renamed with it. Planning each code on its own read the whole project
// once per code — hours for a project with hundreds.
type Batch struct {
	Files   []FileChange
	Renames []FileRename
	// Per old code: the cited occurrences rewritten, the files they were in, and the files
	// renamed.
	Count, InFiles, Renamed map[string]int
	// Bare are the bare mentions left alone, per old code and file, for a person to judge.
	Bare map[string]map[string][]BareMention
}

// BuildBatchCited plans the cited-only rename of each old → new pair (RewriteCited), over
// the project's governed files and the files whose names carry a code (`patterns`, as
// `recode.file_patterns`).
func BuildBatchCited(root string, cfg *config.Config, pairs [][2]string, patterns []string) (*Batch, error) {
	files, err := scan.Walk(root, cfg)
	if err != nil {
		return nil, fmt.Errorf("scanning the project: %w", err)
	}
	to := map[string]string{}
	for _, p := range pairs {
		to[p[0]] = p[1]
	}
	set := NewCitedSet(to)
	b := &Batch{Count: map[string]int{}, InFiles: map[string]int{}, Renamed: map[string]int{},
		Bare: map[string]map[string][]BareMention{}}
	for _, f := range files {
		raw, rerr := os.ReadFile(filepath.Join(root, f.Path))
		if rerr != nil {
			continue
		}
		// A binary — a VR baseline, an image — is never rewritten as text: a code's letters
		// inside compressed bytes are no citation, and rewriting them corrupts the file.
		if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
			continue
		}
		content, counts, bare := set.Rewrite(string(raw))
		total := 0
		for old, n := range counts {
			b.Count[old] += n
			b.InFiles[old]++
			total += n
		}
		for old, ms := range bare {
			if b.Bare[old] == nil {
				b.Bare[old] = map[string][]BareMention{}
			}
			b.Bare[old][f.Path] = ms
		}
		if total > 0 {
			b.Files = append(b.Files, FileChange{Path: f.Path, NewContent: content, count: total})
		}
	}
	if len(patterns) > 0 {
		err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				if d != nil && d.IsDir() && skipDir(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			rel, rerr := filepath.Rel(root, p)
			if rerr != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			to := rel
			for _, pr := range pairs {
				if strings.Contains(path.Base(to), pr[0]) && FileMatchesCode(to, pr[0], patterns) {
					if n := RenameFilePath(to, pr[0], pr[1]); n != to {
						to = n
						b.Renamed[pr[0]]++
					}
				}
			}
			if to != rel {
				b.Renames = append(b.Renames, FileRename{From: rel, To: to})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(b.Files, func(i, j int) bool { return b.Files[i].Path < b.Files[j].Path })
	sort.Slice(b.Renames, func(i, j int) bool { return b.Renames[i].From < b.Renames[j].From })
	return b, nil
}

// Apply writes the batch: the rewritten files first, then the renames (`git mv` in a
// repository, as Plan.Apply).
func (b *Batch) Apply(root string) error {
	p := &Plan{Files: b.Files, Renames: b.Renames}
	_, err := p.Apply(root)
	return err
}
