// @anchors
//   code: MSGMC
//   ref: MCSTM

package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// mock-carimbado: o dublê carrega a marca do trecho que ele substitui, e o gate
// RECALCULA essa marca contra o módulo real.
//
// É a camada agnóstica do par que ataca mock drift. O `mock-tipado` resolve o problema
// onde a linguagem ajuda (tipos estruturais fazem o compilador conferir a superfície do
// módulo), e só ali: a maior parte dos ecossistemas não tem `Partial<typeof X>`, e nem
// em TypeScript ele alcança a forma do VALOR devolvido — medido, 202 testes dublavam um
// hook do React Query com dois campos onde o real devolve ~15, e o tipo não distingue
// "parcial deliberado" de "defasado".
//
// O carimbo não interpreta o código: ele o LÊ. Hash de texto pega qualquer mudança —
// assinatura, corpo, tipo, constante — e funciona em Python, Ruby, Go ou JS puro, sem
// extrator por linguagem.
//
// O gate RECALCULA em vez de validar formato. Um carimbo que ninguém confronta é
// teatro: quem edita o teste o regeneraria para casar com o próprio mock, e ele passaria
// a certificar a si mesmo. Recalcular é o que torna o mecanismo à prova de quem escreve.
func checkMockStamped(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindTest {
		return Skip, i18n.T("gate.mock_stamped.skip_not_test")
	}
	detector, err := doubleDetector(cfg)
	if err != nil {
		// Regex inválido é erro de CONFIGURAÇÃO, não do arquivo sob análise — e precisa
		// falhar alto: silenciá-lo faria o gate varrer zero dublês e reportar verde.
		return Fail, fmt.Sprintf(i18n.T("gate.mock_stamped.fail_mock_detect_compile"), err)
	}
	if detector == nil {
		// Pending, not Skip, when nobody decided: the gate did NOT check, and an
		// indeterminate answer kept it out of the pending items and of the doctor — a
		// project with 43 tests never learned the field was missing (reported from
		// a project). The opt-out is the decision that makes it a Skip.
		if cfg != nil && cfg.DialectAt(n.ID).WaivedField("mock_detect") {
			return Skip, i18n.T("gate.mock_stamped.skip_opt_out")
		}
		return Pending, i18n.T("gate.mock_stamped.pending_no_mock_detect")
	}

	carimbos := declaredStamps(content)

	// AUSÊNCIA de carimbo é acusada, não pulada — e isto é a metade mais importante do
	// gate.
	//
	// Um carimbo divergente ACUSA; um carimbo ausente é SILÊNCIO, que é o mesmo "falha
	// aberto" que o `unit-complete` existe para fechar. Se a ausência passasse, o
	// carimbo viraria opcional na prática: quem não põe nunca é cobrado, e o mecanismo
	// protegeria apenas quem já escolheu ser protegido — isso é convenção, não gate.
	//
	// A tentação de pular vem de olhar projeto LEGADO, onde ligar a cobrança produz
	// centenas de achados de uma vez. Mas desenhar por esse caso transformaria um
	// problema de migração numa propriedade permanente do framework: todo projeto
	// futuro herdaria a frouxidão para acomodar um projeto antigo. Num projeto que
	// NASCE com o Anchors não há dívida — o primeiro dublê é escrito depois do gate
	// existir, e cobrar custa um carimbo.
	//
	// O legado se resolve com o vocabulário que já existe: `blocking: false` durante a
	// adoção, e opt-out por unidade com razão escrita onde a decisão for deliberada.
	var semCarimbo []string
	doubled := detectedDoubles(content, detector)
	for _, d := range cfg.MemberDoubles(content, n.ID) {
		doubled = append(doubled, d.Module)
	}
	for _, modulo := range doubled {
		if !isGovernedModule(modulo, n.ID, cfg.DialectAt(n.ID), g) {
			continue // biblioteca de terceiro não é cobrada (ver `ehModuloRegido`)
		}
		if !moduleHasStamp(modulo, n.ID, cfg.DialectAt(n.ID), g, carimbos) {
			semCarimbo = append(semCarimbo, modulo)
		}
	}
	if len(semCarimbo) > 0 {
		return Fail, fmt.Sprintf(i18n.T("gate.mock_stamped.fail_missing_stamps"),
			len(semCarimbo), strings.Join(semCarimbo, ", "))
	}
	if len(carimbos) == 0 {
		return Skip, i18n.T("gate.mock_stamped.skip_no_governed_modules")
	}

	var divergentes []string
	for _, c := range carimbos {
		atual, holds, err := stampHolds(root, c, cfg)
		if err != nil {
			divergentes = append(divergentes, fmt.Sprintf("%s (%v)", c.anchor, err))
			continue
		}
		if !holds {
			divergentes = append(divergentes, fmt.Sprintf(i18n.T("gate.mock_stamped.stamp_diff_line"),
				c.file, c.anchor, c.hash, atual))
		}
	}
	if len(divergentes) == 0 {
		return Pass, ""
	}
	return Fail, fmt.Sprintf(i18n.T("gate.mock_stamped.fail_drift"),
		len(divergentes), strings.Join(divergentes, "\n  - "))
}

// moduleHasStamp ties the double to a stamp by the FILE the stamp names. The double's
// specifier (`@app/shared/seal/seal`, a directory `…/evaluators`) and the stamp's path
// (`packages/shared/src/seal/seal.ts`, `…/evaluators/index.ts`) name the same file by two
// roads. The gate resolves the specifier as `anchors stamp` does, so what the writer
// stamped is what the gate finds: a comparison of suffixes, with the head of a specifier
// dropped by itself, missed a path an alias maps into `src/` and a directory's index.
func moduleHasStamp(modulo, testID string, d config.Dialect, g *mapx.Graph, carimbos []declaredStamp) bool {
	// The module is resolved as the stamp writer resolves it (moduleCandidates): the
	// project's aliases, its extensions — a directory's `/index.ts` —, then the tail. A
	// stamp covers the double when it names one of those files.
	cands := map[string]bool{}
	for _, c := range moduleCandidates(modulo, testID, d, g) {
		cands[c] = true
	}
	for _, c := range carimbos {
		if cands[filepath.ToSlash(c.file)] {
			return true
		}
	}
	return false
}

// declaredStamp — o que o teste afirma sobre o trecho que dubla.
type declaredStamp struct {
	file   string // caminho do módulo, relativo à raiz
	anchor string // a LINHA INTEIRA que abre o trecho (conteúdo, nunca número)
	count  int    // quantas linhas a partir da âncora entram no hash
	hash   string // o hash gravado
}

// stampRE casa a anotação:
//
//	// @contract: caminho/do/modulo.ts | export function useX( | 10 | 361280fb
//
// O separador é `|` porque a âncora é uma linha de código e pode conter vírgula, dois
// pontos e parênteses — qualquer separador mais comum a partiria no meio.
var stampRE = regexp.MustCompile(
	`@contract:\s*([^|\n]+?)\s*\|\s*(.+?)\s*\|\s*(\d+)\s*\|\s*([0-9a-f]+)`)

// StampedModules are the modules a test file's `@contract` stamps point at, each once, in
// the order they first appear — what `stamp --refresh` takes when it is handed the test.
func StampedModules(content string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range declaredStamps(content) {
		if !seen[s.file] {
			seen[s.file] = true
			out = append(out, s.file)
		}
	}
	return out
}

func declaredStamps(content string) []declaredStamp {
	var out []declaredStamp
	for _, m := range stampRE.FindAllStringSubmatch(content, -1) {
		count, err := strconv.Atoi(m[3])
		if err != nil || count <= 0 {
			continue
		}
		out = append(out, declaredStamp{
			file: m[1], anchor: m[2], count: count, hash: m[4],
		})
	}
	return out
}

// stampHolds says whether a stamp matches its module today: by the snippet read without the
// chain's flags, or — for a stamp taken while the flags were already in the module — by the
// snippet as written.
func stampHolds(root string, c declaredStamp, cfg *config.Config) (current string, holds bool, err error) {
	h, raw, err := recomputeStampBoth(root, c, cfg)
	if err == nil && (h == c.hash || (raw != "" && raw == c.hash)) {
		return h, true, nil
	}
	if onlyCommentsMoved(root, c, cfg) {
		return h, true, nil
	}
	if err != nil {
		return "", false, err
	}
	return h, false, nil
}

// onlyCommentsMoved says whether the stamped block differs from the version the stamp was
// taken at only in its comments: the version is found in the module's history by its hash, and
// the block's code — without comments, blank lines left out — is the same today, a comment
// line added inside it or not. A comment changes no contract, as it changes no evidence
// (EvidenceOf): measured on a project, a rule's mark edited in a comment (`// RPBTR-B02:` →
// `// RPBTR-B02/RPBTR-A01:`) broke 81 stamps, each asking a refresh that reconfirms nothing.
func onlyCommentsMoved(root string, c declaredStamp, cfg *config.Config) bool {
	cs := cfg.CommentsFor(c.file)
	if cs == nil || c.count <= 0 {
		return false
	}
	then, ok := stampedVersion(root, c, cs)
	if !ok {
		return false
	}
	before, ok := stampedCode(then, c.anchor, c.count, cs)
	if !ok || len(before) == 0 {
		return false
	}
	now, err := readFile(root, c.file)
	if err != nil {
		return false
	}
	after, ok := codeFrom(string(now), c.anchor, len(before), cs)
	return ok && slices.Equal(before, after)
}

// stampedVersion is the module's content at the newest commit whose block hashes to the
// stamp, among the last ones that touched it; false when none does.
func stampedVersion(root string, c declaredStamp, cs *config.Comments) (string, bool) {
	key := root + "\x00" + c.file + "\x00" + c.anchor + "\x00" + c.hash
	if v, ok := stampedVersions.Load(key); ok {
		s := v.(string)
		return s, s != ""
	}
	found := ""
	args := append([]string{"-C", root, "log", "-n", "50", "--format=%H"}, historyHeads(root)...)
	out, err := exec.Command("git", append(args, "--", c.file)...).Output()
	if err == nil {
		for _, sha := range strings.Fields(string(out)) {
			b, ok := gitmeta.AtCommit(root, sha, c.file)
			if !ok {
				continue
			}
			lines := strings.Split(string(b), "\n")
			h, _ := snippetOf(stampLines(lines, cs), stripChainFlag(c.anchor, cs), c.count)
			raw, _ := snippetOf(lines, c.anchor, c.count)
			if h == c.hash || raw == c.hash {
				found = string(b)
				break
			}
		}
	}
	stampedVersions.Store(key, found)
	return found, found != ""
}

var stampedVersions sync.Map

// historyHeads are the commits whose history holds the stamped version: HEAD, and the other
// side of a merge, cherry-pick, revert or rebase still in progress. During a merge HEAD is the
// branch being merged into, and the version a stamp was taken at lives on the side coming in:
// read from HEAD alone, the same tree that passes on its own branch failed in the merge's
// pre-commit (reported from a project).
func historyHeads(root string) []string {
	heads := []string{"HEAD"}
	for _, ref := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD"} {
		if exec.Command("git", "-C", root, "rev-parse", "-q", "--verify", ref).Run() == nil {
			heads = append(heads, ref)
		}
	}
	return heads
}

// stampedCode is the code of the block a stamp covers in a content: its `count` lines from the
// anchor, without comments, blank lines left out.
func stampedCode(content, anchor string, count int, cs *config.Comments) ([]string, bool) {
	snip, ok := StampSnippet(content, anchor, count, cs)
	if !ok {
		return nil, false
	}
	return stampCodeLines(snip, cs), true
}

// codeFrom is the first n lines of code from the anchor — the line whose code is the anchor's —,
// comments and blank lines left out; false when the anchor is absent or repeated.
func codeFrom(content, anchor string, n int, cs *config.Comments) ([]string, bool) {
	lines := stampCodeLines(strings.Join(stampLines(strings.Split(content, "\n"), cs), "\n"), cs)
	want := stampCodeLines(stripChainFlag(anchor, cs), cs)
	if len(want) != 1 {
		return nil, false
	}
	idx := -1
	for i, l := range lines {
		if l == want[0] {
			if idx >= 0 {
				return nil, false
			}
			idx = i
		}
	}
	if idx < 0 {
		return nil, false
	}
	end := idx + n
	if end > len(lines) {
		end = len(lines)
	}
	return lines[idx:end], true
}

// stampCodeLines are a text's lines of code: comments out, trailing blanks trimmed, the lines left
// blank dropped.
func stampCodeLines(s string, cs *config.Comments) []string {
	var out []string
	for _, l := range strings.Split(scan.CodeOf(s, cs), "\n") {
		if l = strings.TrimRight(l, " \t\r"); strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// recomputeStampBoth reads the module and returns the hash of the stamped snippet today, read
// without the chain's flags — a dependency flag appended to an import line, a used-by line
// inserted above a symbol change no contract (reported from a project: 270 stamps broken by the
// chain's `--fix`) —, and the hash of the snippet as written, when its anchor is still found
// as written.
func recomputeStampBoth(root string, c declaredStamp, cfg *config.Config) (string, string, error) {
	cs := cfg.CommentsFor(c.file)
	b, err := readFile(root, c.file)
	if err != nil {
		return "", "", fmt.Errorf(i18n.T("gate.mock_stamped.err_module_not_found"), c.file)
	}
	written := strings.Split(string(b), "\n")
	h, err := snippetOf(stampLines(written, cs), stripChainFlag(c.anchor, cs), c.count)
	if err != nil {
		return "", "", err
	}
	raw, _ := snippetOf(written, c.anchor, c.count)
	return h, raw, nil
}

// snippetOf is the hash of the `count` lines from the unique line equal to `anchor`.
//
// A âncora é procurada por CONTEÚDO — é o que torna o carimbo imune a deslocamento.
// Duas ocorrências da mesma linha tornam o alvo ambíguo, e o gate prefere acusar a
// escolher uma: um carimbo que aponta para "alguma das duas" não prova nada.
func snippetOf(linhas []string, anchor string, count int) (string, error) {
	idx := -1
	ocorrencias := 0
	for i, l := range linhas {
		if strings.TrimRight(l, "\r") == anchor {
			ocorrencias++
			if idx < 0 {
				idx = i
			}
		}
	}
	switch {
	case ocorrencias == 0:
		// A âncora sumiu: renome, remoção ou reescrita da linha. É achado, não erro de
		// ferramenta — e falha EXPLÍCITA é melhor que silêncio, porque o dublê
		// certamente está desatualizado.
		return "", fmt.Errorf("%s", i18n.T("gate.mock_stamped.err_anchor_not_found"))
	case ocorrencias > 1:
		return "", fmt.Errorf(i18n.T("gate.mock_stamped.err_anchor_ambiguous"), ocorrencias)
	}
	fim := idx + count
	if fim > len(linhas) {
		fim = len(linhas)
	}
	return snippetHash(strings.Join(linhas[idx:fim], "\n")), nil
}

// stripChainFlag is a line without the chain's flags (scan.StripChainFlag) — the reading the
// map's evidence revisions share, kinded dependencies (`@dep[db]:`) included.
func stripChainFlag(l string, cs *config.Comments) string { return scan.StripChainFlag(l, cs) }

// stampLines are a module's lines as a stamp reads them: without the lines that only carry a
// flag of the chains, and without the flag at the end of a line.
func stampLines(lines []string, cs *config.Comments) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if scan.ChainFlagOnly(l, cs) {
			continue
		}
		out = append(out, stripChainFlag(l, cs))
	}
	return out
}

// snippetHash — sha256 truncado em 8 hex. Truncado porque o carimbo mora numa linha de
// comentário e é lido por humano; 32 bits bastam para detectar mudança acidental, que é
// o que este gate persegue (não há adversário forjando colisão contra o próprio teste).
func snippetHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}

// doubleDetector compila o regex que ESTE projeto usa para escrever um dublê.
//
// Devolve (nil, nil) quando o projeto não declara — e é o que desliga o gate. A
// alternativa (embutir o padrão jest/vitest como default) faria o gate rodar num
// projeto Python, casar zero dublês e reportar VERDE sobre o que não conferiu.
func doubleDetector(cfg *config.Config) (*regexp.Regexp, error) {
	if cfg == nil || cfg.Derived == nil {
		return nil, nil
	}
	p := strings.TrimSpace(cfg.Derived.MockDetect)
	if p == "" {
		return nil, nil
	}
	re, err := regexp.Compile(p)
	if err != nil {
		return nil, err
	}
	if re.NumSubexp() < 1 {
		return nil, fmt.Errorf("%s", i18n.T("gate.mock_stamped.err_capture_group_required"))
	}
	return re, nil
}

// detectedDoubles aplica o padrão do projeto e devolve os módulos dublados.
func detectedDoubles(content string, re *regexp.Regexp) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 && strings.TrimSpace(m[1]) != "" {
			out = append(out, m[1])
		}
	}
	return out
}

// TestsStamping returns the test nodes whose `@contract` stamps point at `file`.
//
// It is what makes the person who CHANGES a module see the doubles it breaks. The gate
// recomputes a stamp when the TEST is checked, and a `check --changed` of the module
// alone never checked its tests: the drift surfaced days later, to whoever next touched
// one of them, far from the change that caused it. With these tests in the impact of the
// changed module, the same pre-commit that commits the change lists every double that now
// reproduces the old contract — and the author updates them in the same commit.
func TestsStamping(g *mapx.Graph, root, file string) []string {
	if g == nil || file == "" {
		return nil
	}
	return StampIndex(g, root).Tests(file)
}

// Stamps is every `@contract` stamp of the map's tests, by the module it points at: each test
// read once. Asking it for many modules is what a check over a large change does — reading
// every test again for each changed file made the selection grow with the change times the
// map (reported from a project: 18 minutes over 4,600 changed files, before any gate ran).
type Stamps map[string][]string

// StampIndex reads the map's tests once and indexes their stamps by module.
func StampIndex(g *mapx.Graph, root string) Stamps {
	idx := Stamps{}
	if g == nil {
		return idx
	}
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindTest {
			continue
		}
		b, err := readFile(root, n.ID)
		if err != nil || !strings.Contains(string(b), "@contract:") {
			continue
		}
		seen := map[string]bool{}
		for _, c := range declaredStamps(string(b)) {
			f := filepath.ToSlash(c.file)
			if !seen[f] {
				seen[f] = true
				idx[f] = append(idx[f], n.ID)
			}
		}
	}
	return idx
}

// Tests are the tests whose stamps point at file, in the map's order.
func (s Stamps) Tests(file string) []string {
	if file == "" {
		return nil
	}
	return s[filepath.ToSlash(file)]
}

// StampRefresh is one `@contract` stamp that `RefreshStamps` found diverging from the
// module it points at.
type StampRefresh struct {
	Test   string // the test holding the stamp
	Line   int    // 1-based line of the stamp in the test
	File   string // the module the stamp points at
	Anchor string
	Count  int
	Old    string // the hash written in the stamp
	New    string // the hash of the snippet today; empty when it cannot be recomputed
	Err    string // why the stamp could not be refreshed (anchor gone or ambiguous)
}

// RefreshStamps updates the hash of every stamp that points at `file` and no longer matches
// it, in every test of the map, and returns what it found.
//
// It is the command side of "who changes a function updates its doubles": run by the
// author of the change, it answers with the list of doubles that reproduced the old
// contract — the ones to adjust in the same commit. A stamp whose anchor line is gone or
// ambiguous is NOT refreshed: the member was renamed or removed, and only a person can say
// which new line the double now stands for.
//
// With write=false it only reports.
func RefreshStamps(g *mapx.Graph, root, file string, write bool, cfg *config.Config) ([]StampRefresh, error) {
	// @no-guard: a nil map or an empty file reach TestsStamping, which guards both and lists none
	var out []StampRefresh
	for _, t := range TestsStamping(g, root, file) {
		path := filepath.Join(root, t)
		b, err := os.ReadFile(path)
		if err != nil {
			return out, err
		}
		lines := strings.Split(string(b), "\n")
		changed := false
		for i, l := range lines {
			m := stampRE.FindStringSubmatchIndex(l)
			if m == nil {
				continue
			}
			c := declaredStamp{file: l[m[2]:m[3]], anchor: l[m[4]:m[5]], hash: l[m[8]:m[9]]}
			c.count, _ = strconv.Atoi(l[m[6]:m[7]])
			if filepath.ToSlash(c.file) != filepath.ToSlash(file) || c.count <= 0 {
				continue
			}
			r := StampRefresh{Test: t, Line: i + 1, File: c.file, Anchor: c.anchor, Count: c.count, Old: c.hash}
			atual, holds, err := stampHolds(root, c, cfg)
			if err != nil {
				r.Err = err.Error()
				out = append(out, r)
				continue
			}
			if holds {
				continue
			}
			r.New = atual
			out = append(out, r)
			lines[i] = l[:m[8]] + atual + l[m[9]:]
			changed = true
		}
		if changed && write {
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

// StampSnippet returns the `count` lines that start at the unique `anchor` line of
// `content` — the block a stamp covers — or false when the anchor is absent or repeated.
func StampSnippet(content, anchor string, count int, cs *config.Comments) (string, bool) {
	linhas := stampLines(strings.Split(content, "\n"), cs)
	anchor = stripChainFlag(anchor, cs)
	idx := -1
	for i, l := range linhas {
		if l == anchor {
			if idx >= 0 {
				return "", false
			}
			idx = i
		}
	}
	if idx < 0 {
		return "", false
	}
	fim := idx + count
	if fim > len(linhas) {
		fim = len(linhas)
	}
	return strings.Join(linhas[idx:fim], "\n"), true
}

// StampsHolding are the `@contract` stamps of a test's content that match their module
// today, keyed `<module>|<hash>`. Taken before a mechanical rewrite of the project (a
// migration renaming codes inside the stamped snippets), it is what tells the stamps the
// rewrite broke from the ones that were already stale.
func StampsHolding(root, content string, cfg *config.Config) map[string]bool {
	out := map[string]bool{}
	for _, c := range declaredStamps(content) {
		if c.count <= 0 {
			continue
		}
		if _, holds, err := stampHolds(root, c, cfg); err == nil && holds {
			out[filepath.ToSlash(c.file)+"|"+c.hash] = true
		}
	}
	return out
}

// RefreshHeldStamps rewrites, in a test's content, the hash of each stamp whose
// `<module>|<hash>` key is in `held` and that no longer matches its module: the stamps that
// held before a mechanical rewrite follow it, and a stamp already stale stays stale. It
// returns the content and how many stamps it refreshed.
func RefreshHeldStamps(root, content string, held map[string]bool, cfg *config.Config) (string, int) {
	lines := strings.Split(content, "\n")
	n := 0
	for i, l := range lines {
		m := stampRE.FindStringSubmatchIndex(l)
		if m == nil {
			continue
		}
		c := declaredStamp{file: l[m[2]:m[3]], anchor: l[m[4]:m[5]], hash: l[m[8]:m[9]]}
		c.count, _ = strconv.Atoi(l[m[6]:m[7]])
		if c.count <= 0 || !held[filepath.ToSlash(c.file)+"|"+c.hash] {
			continue
		}
		atual, holds, err := stampHolds(root, c, cfg)
		if err != nil || holds {
			continue
		}
		lines[i] = l[:m[8]] + atual + l[m[9]:]
		n++
	}
	return strings.Join(lines, "\n"), n
}
