// @anchors
//   code: STMPA
//   ref: GRPRG

package mapx

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"gopkg.in/yaml.v3"
)

// DefaultPath é onde o mapa material vive na raiz do projeto.
const DefaultPath = "anchors.graph.yaml"

// GeneratedBy é a versão do binário que escreve o mapa, preenchida pelo `main` no início.
//
// Existe porque um binário DESATUALIZADO não avisa — ele grava o formato que conhece, e
// desfaz o que a versão nova escreveu. Medido: depois de renomear um campo do carimbo, o
// `anchors` do PATH (build local anterior) revertia as 26 linhas a cada `check`, e o mapa
// ficava oscilando entre os dois formatos, com conflito a cada PR.
//
// O `--version` não denunciava: os dois builds locais se identificam como "dev". Só o
// diff do mapa mostrava, e para isso alguém precisa estar olhando.
var GeneratedBy string

// Save escreve o grafo como YAML material e versionável.
func Save(g *Graph, path string) error {
	// O FORMATO é de quem ESCREVE, não do chamador.
	//
	// O `Save` já carimbava a versão do binário e deixava o `version:` por conta de quem
	// montou o grafo — e um `Graph{}` sem o campo gravava `version: 0`, que na leitura
	// vira "formato 1: precisa migrar". O arquivo nasceria pedindo migração para um
	// formato em que ele já está.
	g.Version = FormatoAtual
	g.GeradoPor = GeneratedBy
	stored, signals, err := storedForm(g)
	if err != nil {
		return err
	}
	data, err := marshalGraph(stored)
	if err != nil {
		return err
	}
	if err := saveSignals(path, signals, FreshSignals(g)); err != nil {
		return err
	}
	// SE SÓ O `gerado_por` MUDOU, não reescreve. Sem isto o campo causaria justamente a
	// oscilação que existe para denunciar: o build local grava "dev", o CI grava "0.1.10",
	// e cada um desfaz o do outro a cada execução.
	//
	// A comparação é do CONTEÚDO — o mapa é derivado, e reescrevê-lo idêntico não é
	// operação neutra: muda o mtime, e é o diff que importa.
	completo := append([]byte(graphHeader), data...)
	// A comparação é com o arquivo COMPLETO, header incluído. A primeira versão comparava
	// só o YAML contra o arquivo em disco — e como o disco tem o header, nunca eram
	// iguais: a guarda não guardava nada, e só o teste isolado mostrou.
	//
	// A NEWER RELEASE is the exception: it stamps itself even when nothing else changed.
	// Otherwise the map kept the release that last changed it, and the `check` warning
	// ("written by 0.1.248, this is 0.1.258 — run `map build` with the new one") could not
	// be cleared: `map build` wrote nothing, so the warning stayed. An older release never
	// restamps, and neither does `dev`, which no release orders against — so the field
	// still cannot oscillate.
	//
	// The file on disk is read once, and compared as bytes: a project's map of 30 MB was
	// read twice and copied into strings four times on every save.
	if atual, err := os.ReadFile(path); err == nil && sameIgnoringGeneratedBy(atual, completo) &&
		!newerRelease(GeneratedBy, generatedByIn(atual)) {
		return nil
	}
	return os.WriteFile(path, completo, 0o644)
}

// marshalGraph writes the graph as yaml.Marshal writes it, a node and an edge at a time.
// yaml.v3's emitter keeps every event of a document until the document ends, so a map
// marshalled whole held gigabytes: a project's 30 MB map allocated 3.5 GB to be saved,
// and `anchors test` held 3.2 GB after its runner ended. Each item is marshalled in the
// same place of the document — the list under its key —, so the bytes are the same.
func marshalGraph(g *Graph) ([]byte, error) {
	var out bytes.Buffer
	head, err := yaml.Marshal(struct {
		Version   int    `yaml:"version"`
		GeradoPor string `yaml:"generated_by,omitempty"`
		ConfigRev string `yaml:"config_rev,omitempty"`
	}{g.Version, g.GeradoPor, g.ConfigRev})
	if err != nil {
		return nil, err
	}
	out.Write(head)
	if err := marshalList(&out, "nodes", len(g.Nodes), func(i int) any {
		return struct {
			L []Node `yaml:"nodes"`
		}{g.Nodes[i : i+1]}
	}); err != nil {
		return nil, err
	}
	if err := marshalList(&out, "edges", len(g.Edges), func(i int) any {
		return struct {
			L []Edge `yaml:"edges"`
		}{g.Edges[i : i+1]}
	}); err != nil {
		return nil, err
	}
	if g.Flow != nil {
		flow, err := yaml.Marshal(struct {
			Flow *FlowGraph `yaml:"process,omitempty"`
		}{g.Flow})
		if err != nil {
			return nil, err
		}
		out.Write(flow)
	}
	return out.Bytes(), nil
}

// marshalList writes `key:` and then each item, marshalled alone under the same key, with
// the key's line dropped; an empty list is written as yaml.Marshal writes it.
func marshalList(out *bytes.Buffer, key string, n int, one func(int) any) error {
	if n == 0 {
		out.WriteString(key + ": []\n")
		return nil
	}
	out.WriteString(key + ":\n")
	prefix := []byte(key + ":\n")
	for i := 0; i < n; i++ {
		b, err := yaml.Marshal(one(i))
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(b, prefix) {
			return fmt.Errorf("map: %s[%d] did not marshal as a list item", key, i)
		}
		out.Write(b[len(prefix):])
	}
	return nil
}

// sameIgnoringGeneratedBy says whether two maps are the same but for who generated them.
// The field is a line of the head, before the first list.
func sameIgnoringGeneratedBy(a, b []byte) bool {
	ha, ra := splitHead(a)
	hb, rb := splitHead(b)
	return bytes.Equal(ra, rb) && bytes.Equal(generatedByLineRE.ReplaceAll(ha, nil), generatedByLineRE.ReplaceAll(hb, nil))
}

// splitHead parts a map at its first list: the head holds the scalar fields.
func splitHead(b []byte) ([]byte, []byte) {
	if i := bytes.Index(b, []byte("\nnodes:")); i >= 0 {
		return b[:i+1], b[i+1:]
	}
	return b, nil
}

// Load lê um grafo existente do disco, with the signals kept beside it.
// A read is kept in `.anchors/cache/` for the next, while its sources stay as they were
// (cache.go).
func Load(path string) (*Graph, error) {
	key, keyed := "", false
	if !cacheDisabled() {
		key, keyed = sourceKey(path)
	}
	if keyed {
		if g, signals, ok := loadCached(path, key); ok {
			return settleRead(&g, signals, path)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	base, deltas, err := ReadSignalLayers(path)
	if err != nil {
		return nil, err
	}
	signals := OverlaySignals(base, deltas)
	if !keyed {
		return LoadBytesWithSignals(data, signals, path)
	}
	var g Graph
	if err := yaml.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	if err := ConfereFormato(path, g.Version); err != nil {
		return nil, err
	}
	storeCached(path, key, g, signals)
	return settleRead(&g, signals, path)
}

// LoadPrevious reads the map a rebuild starts from: what it keeps — stamps, judgments,
// signals, the flow — comes from it. No map, or one that does not read (a merge left its
// markers in it), gives none, and the rebuild starts afresh. A map in a format this binary
// does not read is refused: rebuilt over, it was a migration that left its evidence behind
// in silence (reported from a project: a rebuild over format 8 wrote format 9 with no
// signals file, and the proofs were gone until a gate missed them).
func LoadPrevious(path string) (*Graph, error) {
	g, err := Load(path)
	if err == nil {
		return g, nil
	}
	var fe *ErroDeFormato
	if errors.As(err, &fe) {
		return nil, err
	}
	return nil, nil
}

// LoadGraphOnly reads a map file alone, with no signals file beside it: the merge driver's
// sides are temporary files, and the signals are merged by their own driver.
func LoadGraphOnly(path string) (*Graph, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadBytes(data, path)
}

// SaveGraphOnly writes the map file alone: what the graph holds of signals is not written.
func SaveGraphOnly(g *Graph, path string) error {
	g.Version = FormatoAtual
	g.GeradoPor = GeneratedBy
	stored, _, err := storedForm(g)
	if err != nil {
		return err
	}
	data, err := marshalGraph(stored)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append([]byte(graphHeader), data...), 0o644)
}

// LoadBytes reads a map from its bytes — one git keeps, for instance — with the same
// format check as Load; `name` says where it came from in the errors. The signals are not
// read: LoadBytesWithSignals takes them.
func LoadBytes(data []byte, name string) (*Graph, error) {
	return LoadBytesWithSignals(data, nil, name)
}

// LoadBytesWithSignals reads a map and its signals file from their bytes.
func LoadBytesWithSignals(data, signals []byte, name string) (*Graph, error) {
	path := name
	var g Graph
	if err := yaml.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	// O FORMATO é conferido ANTES de o mapa ser usado, e não depois.
	//
	// Um arquivo que este binário não sabe ler não deve ser parcialmente interpretado: os
	// campos que ele reconhece carregam, os que não reconhece somem, e a próxima gravação
	// escreve o que sobrou. É assim que se perde dado sem nada acusar — e o `julgamentos`
	// renomeado para `judgments` é o exemplo: os carimbos evaporariam e o `check` recobraria
	// o que alguém já respondeu.
	if err := ConfereFormato(path, g.Version); err != nil {
		return nil, err
	}
	return settleRead(&g, signals, path)
}

// settleRead completes a map as read: its edges under the nodes' ids, and its signals on
// its nodes.
func settleRead(g *Graph, signals []byte, path string) (*Graph, error) {
	if err := ConfereFormato(path, g.Version); err != nil {
		return nil, err
	}
	keys := resolveKeys(g)
	if err := attachSignals(g, signals, keys, SignalsFileFor(path)); err != nil {
		return nil, err
	}
	dropEmptySignals(g)
	return g, nil
}

// graphHeader opens the map file.
const graphHeader = "# anchors.graph.yaml — o mapa de dependências (gerado por `anchors map build`)\n" +
	"# Material e versionado. Fonte de verdade do grafo; índices em memória são cache.\n"

var generatedByLineRE = regexp.MustCompile(`(?m)^generated_by:.*\n`)

// generatedByOnDisk is the release the map on disk says wrote it; empty when there is none.
func generatedByOnDisk(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return generatedByIn(b)
}

// generatedByIn is the release a map's bytes say wrote it; empty when they say none.
func generatedByIn(b []byte) string {
	head, _ := splitHead(b)
	m := generatedByLineRE.Find(head)
	if m == nil {
		return ""
	}
	return strings.Trim(strings.TrimSpace(strings.TrimPrefix(string(m), "generated_by:")), `"'`)
}

// newerRelease says whether `running` is a release later than `stored`. Either one not
// being a release (`dev`, empty) answers no.
func newerRelease(running, stored string) bool {
	o, err := config.VersionOrder(running, stored)
	return err == nil && o > 0
}

// dropEmptySignals turns a signal that holds nothing into no signal. A signal means
// something was measured, and the gates read its presence that way; an empty one — the
// record of kept evidence lived in the signal for two releases, and a file with nothing
// measured got one — made scenario-coverage read "execution ingested, nothing proven".
func dropEmptySignals(g *Graph) {
	for i := range g.Nodes {
		if s := g.Nodes[i].Signal; s != nil && reflect.DeepEqual(*s, TestSignal{}) {
			g.Nodes[i].Signal = nil
		}
	}
}

// --- the evidence lives beside the map, and the map names its nodes by a short key ---
//
// The map held two things that change for different reasons: the structure — nodes, layers,
// edges —, which changes with the code, and the evidence measured on it — proofs, coverage,
// mutation, times —, which changes at every ingestion with no line of code changed. Together
// they passed 50 MB on a project, the size GitHub warns at, and every ingestion rewrote the
// file the merge driver and the diff had to read whole. The evidence now lives in
// `anchors.signals.jsonl`, beside the map: one line per measured node, in the map's order, as
// compact JSON — a line merges and diffs on its own, and is read without building a YAML
// document of the whole. Neither file is compressed: git deltas and diffs text, and a
// compressed file changes whole at every write.
//
// Inside both files a node is named by its key — the first twelve hex digits of the sha256
// of its path —, written once as `id:` in its own entry: the edges' ends and the files a
// signal's closure read carry the key. The key is computed from the path, never stored
// beside it. Two paths with one key are refused when the map is written, naming both.

// SignalsFile is where the evidence measured on the map's nodes is kept.
const SignalsFile = "anchors.signals.jsonl"

// SignalsFileFor is the signals file that goes with a map file: beside it, named after it.
func SignalsFileFor(graphPath string) string {
	dir, base := filepath.Split(graphPath)
	switch {
	case base == DefaultPath:
		base = SignalsFile
	case strings.HasSuffix(base, ".graph.yaml"):
		base = strings.TrimSuffix(base, ".graph.yaml") + ".signals.jsonl"
	case strings.HasSuffix(base, ".yaml"):
		base = strings.TrimSuffix(base, ".yaml") + ".signals.jsonl"
	default:
		base += ".signals.jsonl"
	}
	return dir + base
}

// nodeKey is NodeKey, replaceable by a test that needs two paths to share a key.
var nodeKey = NodeKey

// NodeKey is the short key a node is named by inside the map's files.
func NodeKey(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:6])
}

var nodeKeyRE = regexp.MustCompile(`^[0-9a-f]{12}$`)

// signalLine is one node's evidence in the signals file.
type signalLine struct {
	Node   string        `json:"n"`
	Signal *TestSignal   `json:"signal,omitempty"`
	Parked []ParkedProof `json:"parked,omitempty"`
}

// storedForm is the graph as its file holds it — no signals, the edges' ends by key — and
// the signals file's bytes.
func storedForm(g *Graph) (*Graph, []byte, error) {
	keyOf := make(map[string]string, len(g.Nodes))
	owner := make(map[string]string, len(g.Nodes))
	for _, n := range g.Nodes {
		k := nodeKey(n.ID)
		if other, ok := owner[k]; ok && other != n.ID {
			return nil, nil, fmt.Errorf("map: %q and %q share the key %s — rename one of them", other, n.ID, k)
		}
		owner[k], keyOf[n.ID] = n.ID, k
	}
	end := func(p string) (string, error) {
		if k, ok := keyOf[p]; ok {
			return k, nil
		}
		if nodeKeyRE.MatchString(p) && owner[p] != "" {
			return "", fmt.Errorf("map: an edge names %q, which is not a node and is the key of %q", p, owner[p])
		}
		return p, nil
	}
	out := *g
	out.Nodes = make([]Node, len(g.Nodes))
	var signals bytes.Buffer
	for i, n := range g.Nodes {
		if n.Signal != nil || len(n.ParkedProofs) > 0 {
			line := signalLine{Node: keyOf[n.ID], Signal: keyedClosure(n.Signal, keyOf), Parked: n.ParkedProofs}
			b, err := json.Marshal(line)
			if err != nil {
				return nil, nil, err
			}
			signals.Write(b)
			signals.WriteByte('\n')
		}
		n.Signal, n.ParkedProofs = nil, nil
		out.Nodes[i] = n
	}
	out.Edges = make([]Edge, len(g.Edges))
	for i, e := range g.Edges {
		var err error
		if e.From, err = end(e.From); err != nil {
			return nil, nil, err
		}
		if e.To, err = end(e.To); err != nil {
			return nil, nil, err
		}
		out.Edges[i] = e
	}
	return &out, signals.Bytes(), nil
}

// SignalsOf is the signals file the graph's evidence makes, as a save writes it whole.
func SignalsOf(g *Graph) ([]byte, error) {
	_, signals, err := storedForm(g)
	return signals, err
}

// keyedClosure is the signal with the files its closure read named by key.
func keyedClosure(s *TestSignal, keyOf map[string]string) *TestSignal {
	if s == nil || len(s.ClosureRev) == 0 {
		return s
	}
	c := *s
	c.ClosureRev = make(map[string]string, len(s.ClosureRev))
	for p, r := range s.ClosureRev {
		if k, ok := keyOf[p]; ok {
			p = k
		}
		c.ClosureRev[p] = r
	}
	return &c
}

// SIGNAL LAYERS. The signals file is a snapshot, one line per node, and every ingestion
// rewrote it: two pull requests that ingested touched the same file, and a host that merges on
// its side — with no merge driver — called each of them conflicting as soon as the other landed
// (reported from a project). The snapshot is now the BASE, and what a commit measures is written
// beside it, in a file of its own under `anchors.signals.d/`: only the lines that changed, and a
// `{"n": <key>, "gone": true}` for a node whose evidence went. Two branches never write the same
// file, so they never conflict. A reader lays the deltas over the base in the order of their
// names (UTC time first); `anchors map compact-signals`, on the default branch, folds them back
// into the base.

// SignalsDir is the folder of the signal deltas beside the default map.
const SignalsDir = "anchors.signals.d"

// SignalsDirFor is the folder of signal deltas that goes with a map file.
func SignalsDirFor(graphPath string) string {
	return strings.TrimSuffix(SignalsFileFor(graphPath), ".jsonl") + ".d"
}

// IsSignalsPath says whether a path, relative to the root, is the default map's signals: the
// base file or a delta.
func IsSignalsPath(rel string) bool {
	rel = filepath.ToSlash(rel)
	return rel == SignalsFile || strings.HasPrefix(rel, SignalsDir+"/")
}

// SignalLayer is one delta: its file name and its content.
type SignalLayer struct {
	Name    string
	Content []byte
}

// ReadSignalLayers reads the base signals file of a map and its deltas, in order; a missing
// base or folder is empty.
func ReadSignalLayers(graphPath string) (base []byte, deltas []SignalLayer, err error) {
	base, err = os.ReadFile(SignalsFileFor(graphPath))
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	dir := SignalsDirFor(graphPath)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, nil, err
		}
		deltas = append(deltas, SignalLayer{Name: e.Name(), Content: b})
	}
	SortSignalLayers(deltas)
	return base, deltas, nil
}

// SortSignalLayers puts deltas in the order they are laid: by name.
func SortSignalLayers(deltas []SignalLayer) {
	sort.Slice(deltas, func(i, j int) bool { return deltas[i].Name < deltas[j].Name })
}

// signalSet is the lines of a layer by node key, in the order the keys first came.
type signalSet struct {
	order []string
	line  map[string][]byte
	gone  map[string]bool
}

func newSignalSet() *signalSet {
	return &signalSet{line: map[string][]byte{}, gone: map[string]bool{}}
}

// lay puts a layer's lines over the set: a line replaces its node's, a `gone` removes it —
// and is kept as `gone` when the set is a delta itself.
func (s *signalSet) lay(b []byte) {
	for _, raw := range bytes.Split(b, []byte("\n")) {
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 {
			continue
		}
		var head struct {
			N    string `json:"n"`
			Gone bool   `json:"gone"`
		}
		if err := json.Unmarshal(raw, &head); err != nil || head.N == "" {
			continue // @resilient: a line that does not read is left to attachSignals' own report when it is in the base
		}
		if _, seen := s.line[head.N]; !seen && !s.gone[head.N] {
			s.order = append(s.order, head.N)
		}
		if head.Gone {
			delete(s.line, head.N)
			s.gone[head.N] = true
			continue
		}
		delete(s.gone, head.N)
		s.line[head.N] = append([]byte(nil), raw...)
	}
}

// bytes is the set as a file: its lines in order, and its `gone` marks when keepGone.
func (s *signalSet) bytes(keepGone bool) []byte {
	var out bytes.Buffer
	for _, k := range s.order {
		switch {
		case s.line[k] != nil:
			out.Write(s.line[k])
			out.WriteByte('\n')
		case keepGone && s.gone[k]:
			fmt.Fprintf(&out, "{\"n\":%q,\"gone\":true}\n", k)
		}
	}
	return out.Bytes()
}

// OverlaySignals is the signals a base and its deltas make together: the base's lines in its
// order, each replaced or removed by the deltas in theirs, and the nodes only the deltas have
// after them.
func OverlaySignals(base []byte, deltas []SignalLayer) []byte {
	if len(deltas) == 0 {
		return base
	}
	s := newSignalSet()
	s.lay(base)
	for _, d := range deltas {
		s.lay(d.Content)
	}
	return s.bytes(false)
}

// signalsDiff is the delta from have to want: want's lines that have lacks or holds otherwise,
// and a `gone` for each node have has and want does not.
func signalsDiff(have, want []byte) []byte {
	h, w := newSignalSet(), newSignalSet()
	h.lay(have)
	w.lay(want)
	d := newSignalSet()
	for _, k := range w.order {
		if !bytes.Equal(h.line[k], w.line[k]) {
			d.order = append(d.order, k)
			d.line[k] = w.line[k]
		}
	}
	for _, k := range h.order {
		if h.line[k] != nil && w.line[k] == nil {
			d.order = append(d.order, k)
			d.gone[k] = true
		}
	}
	return d.bytes(true)
}

// SecondsDrift is how far a test file's time may move before the move is kept: a run on a
// busy machine takes several times as long as on an idle one, and a time is read only to
// order the tests by cost (`--budget`).
const SecondsDrift = 2.0

// SettleSignals keeps, of want, only what the evidence changed: a node whose line differs from
// have's only in when it was ingested keeps have's line, and a suite's time that moved less
// than SecondsDrift either way keeps have's. Every full ingestion stamps every node it reads
// with its time, and the delta of a commit was nearly the whole file (reported from a project);
// `ingested_at` reads now as when the node's evidence last changed. The nodes in fresh — the
// capture tests, whose ingestion time is read as when they last ran (`divergedParts`) — keep
// want's time.
func SettleSignals(have, want []byte, fresh map[string]bool) []byte {
	h, w := newSignalSet(), newSignalSet()
	h.lay(have)
	w.lay(want)
	changed := false
	for _, k := range w.order {
		old, cur := h.line[k], w.line[k]
		if old == nil || bytes.Equal(old, cur) {
			continue
		}
		var o, c signalLine
		if json.Unmarshal(old, &o) != nil || json.Unmarshal(cur, &c) != nil || o.Signal == nil || c.Signal == nil {
			continue
		}
		settleSeconds(o.Signal, c.Signal)
		at := c.Signal.IngestedAt
		if !fresh[k] {
			c.Signal.IngestedAt = o.Signal.IngestedAt
		}
		b, err := json.Marshal(c)
		if err != nil {
			continue
		}
		if !bytes.Equal(b, old) && c.Signal.IngestedAt != at {
			c.Signal.IngestedAt = at // the evidence changed: it was ingested now
			if b, err = json.Marshal(c); err != nil {
				continue
			}
		}
		w.line[k] = b
		changed = true
	}
	if !changed {
		return want
	}
	return w.bytes(false)
}

// settleSeconds puts back the time each suite had when the new one is within SecondsDrift of it.
func settleSeconds(old, cur *TestSignal) {
	for suite, s := range cur.SecondsBySuite {
		was, ok := old.SecondsBySuite[suite]
		if ok && was > 0 && s > 0 && s <= was*SecondsDrift && was <= s*SecondsDrift {
			cur.SecondsBySuite[suite] = was
		}
	}
}

// FreshSignals are the nodes whose ingestion time is read as when they last ran — the capture
// tests —, which SettleSignals leaves with the time of their last ingestion.
func FreshSignals(g *Graph) map[string]bool {
	out := map[string]bool{}
	for _, e := range g.Edges {
		if e.Type == EdgeCaptures {
			out[nodeKey(e.From)] = true
		}
	}
	return out
}

// SignalsPlan is what a save writes to keep the signals: the base whole — a project with no
// signals yet —, or one delta, new or the open one rewritten.
type SignalsPlan struct {
	Changed bool
	Whole   bool // the base is written whole: Base
	Base    []byte
	Delta   SignalLayer // the delta to write, otherwise
}

// newDeltaName is a delta's name: its UTC time first, so names sort as they were made, and a
// random tail, so two machines never make the same.
var newDeltaName = func() string {
	var r [4]byte
	_, _ = rand.Read(r[:])
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(r[:]) + ".jsonl"
}

// PlanSignals decides how to keep want, settled over what the layers hold (SettleSignals), over
// the layers there are. Nothing is written when they
// already make want. A project with neither a base nor a delta gets the base. Otherwise the
// difference goes to the newest delta when open says it is not committed yet — one delta per
// commit, however many saves made it —, or to a new delta.
func PlanSignals(want, base []byte, deltas []SignalLayer, open func(name string) bool, fresh map[string]bool) SignalsPlan {
	have := OverlaySignals(base, deltas)
	want = SettleSignals(have, want, fresh)
	if bytes.Equal(have, want) {
		return SignalsPlan{}
	}
	if len(base) == 0 && len(deltas) == 0 {
		return SignalsPlan{Changed: true, Whole: true, Base: want}
	}
	diff := signalsDiff(have, want)
	if len(diff) == 0 {
		return SignalsPlan{} // the same lines, in another order: the layers already hold want
	}
	if n := len(deltas); n > 0 && open(deltas[n-1].Name) {
		s := newSignalSet()
		s.lay(deltas[n-1].Content)
		s.lay(diff)
		return SignalsPlan{Changed: true, Delta: SignalLayer{Name: deltas[n-1].Name, Content: s.bytes(true)}}
	}
	return SignalsPlan{Changed: true, Delta: SignalLayer{Name: newDeltaName(), Content: diff}}
}

// DeltaOpen says whether a delta file is still to be committed: HEAD of the repository that
// holds it does not have it. Outside git every delta is open.
var DeltaOpen = func(dir, name string) bool {
	return exec.Command("git", "-C", dir, "cat-file", "-e", "HEAD:./"+name).Run() != nil
}

// saveSignals keeps the map's signals as its layers say: nothing when they already hold
// these, the base for a project with none, a delta otherwise.
func saveSignals(graphPath string, want []byte, fresh map[string]bool) error {
	base, deltas, err := ReadSignalLayers(graphPath)
	if err != nil {
		return err
	}
	dir := SignalsDirFor(graphPath)
	plan := PlanSignals(want, base, deltas, func(name string) bool { return DeltaOpen(dir, name) }, fresh)
	switch {
	case !plan.Changed:
		return nil
	case plan.Whole:
		return os.WriteFile(SignalsFileFor(graphPath), plan.Base, 0o644)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, plan.Delta.Name), plan.Delta.Content, 0o644)
}

// CompactSignals folds a map's deltas into its base and removes them, returning how many it
// folded. It belongs to the default branch: a branch that compacts rewrites the base, the file
// every other branch reads.
func CompactSignals(graphPath string) (int, error) {
	base, deltas, err := ReadSignalLayers(graphPath)
	if err != nil || len(deltas) == 0 {
		return 0, err
	}
	if err := os.WriteFile(SignalsFileFor(graphPath), OverlaySignals(base, deltas), 0o644); err != nil {
		return 0, err
	}
	dir := SignalsDirFor(graphPath)
	for _, d := range deltas {
		if err := os.Remove(filepath.Join(dir, d.Name)); err != nil {
			return 0, err
		}
	}
	_ = os.Remove(dir) // @resilient: a folder that still holds something else stays
	return len(deltas), nil
}

// resolveKeys turns the edges' keys back into paths, and returns each key's path. An end
// that is no node's key is a path already — a map written before the keys, or a file
// outside the map.
func resolveKeys(g *Graph) map[string]string {
	keys := make(map[string]string, len(g.Nodes))
	for _, n := range g.Nodes {
		keys[nodeKey(n.ID)] = n.ID
	}
	for i := range g.Edges {
		if id, ok := keys[g.Edges[i].From]; ok {
			g.Edges[i].From = id
		}
		if id, ok := keys[g.Edges[i].To]; ok {
			g.Edges[i].To = id
		}
	}
	return keys
}

// attachSignals puts each line of the signals file on its node. A line whose node the map
// does not have is set apart (unplaced): a save writes only the evidence of the nodes there
// are, and a rebuild gives the line to the node it creates for that file — in a merge the
// signals file brings the incoming side's new files before the map has their nodes.
func attachSignals(g *Graph, b []byte, keys map[string]string, name string) error {
	if len(bytes.TrimSpace(b)) == 0 {
		return nil
	}
	at := make(map[string]int, len(g.Nodes))
	for i, n := range g.Nodes {
		at[n.ID] = i
	}
	for i, raw := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var line signalLine
		if err := json.Unmarshal(raw, &line); err != nil {
			return fmt.Errorf("%s:%d: %w", name, i+1, err)
		}
		id, ok := keys[line.Node]
		if !ok {
			if g.unplaced == nil {
				g.unplaced = map[string]signalLine{}
			}
			g.unplaced[line.Node] = line
			continue
		}
		n := &g.Nodes[at[id]]
		if s := line.Signal; s != nil && len(s.ClosureRev) > 0 {
			closure := make(map[string]string, len(s.ClosureRev))
			for p, r := range s.ClosureRev {
				if path, ok := keys[p]; ok {
					p = path
				}
				closure[p] = r
			}
			s.ClosureRev = closure
		}
		n.Signal, n.ParkedProofs = line.Signal, line.Parked
	}
	return nil
}

// MergeSignals merges two sides of the signals file, as git's merge driver: a node only one
// side measured keeps that side's line; a node both measured keeps the side that ingested
// last (`ingested_at`), ours on a tie, with the proofs either side set aside. Our lines keep
// their order and theirs follow; the next save of the map puts them in its order.
func MergeSignals(ours, theirs []byte) ([]byte, error) {
	parse := func(b []byte, side string) ([]signalLine, error) {
		var out []signalLine
		for i, raw := range bytes.Split(b, []byte("\n")) {
			if len(bytes.TrimSpace(raw)) == 0 {
				continue
			}
			var l signalLine
			if err := json.Unmarshal(raw, &l); err != nil {
				return nil, fmt.Errorf("%s side, line %d: %w", side, i+1, err)
			}
			out = append(out, l)
		}
		return out, nil
	}
	a, err := parse(ours, "our")
	if err != nil {
		return nil, err
	}
	b, err := parse(theirs, "their")
	if err != nil {
		return nil, err
	}
	at := make(map[string]int, len(a))
	for i, l := range a {
		at[l.Node] = i
	}
	ingested := func(l signalLine) string {
		if l.Signal == nil {
			return ""
		}
		return l.Signal.IngestedAt
	}
	for _, l := range b {
		i, ok := at[l.Node]
		if !ok {
			at[l.Node] = len(a)
			a = append(a, l)
			continue
		}
		parked := append(append([]ParkedProof(nil), a[i].Parked...), l.Parked...)
		if ingested(l) > ingested(a[i]) {
			a[i] = l
		}
		a[i].Parked = uniqueParked(parked)
	}
	var out bytes.Buffer
	for _, l := range a {
		line, err := json.Marshal(l)
		if err != nil {
			return nil, err
		}
		out.Write(line)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}

// uniqueParked is the proofs set aside, each suite and revision once.
func uniqueParked(ps []ParkedProof) []ParkedProof {
	seen := map[string]bool{}
	var out []ParkedProof
	for _, p := range ps {
		if k := p.Suite + "\x00" + p.Rev; !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}
