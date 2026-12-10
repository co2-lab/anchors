// @anchors
//   code: STMPA
//   ref: GRPRG

package mapx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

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
	if err := saveSignals(SignalsFileFor(path), signals); err != nil {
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
			Flow *FlowGraph `yaml:"flow,omitempty"`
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
func Load(path string) (*Graph, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	signals, err := os.ReadFile(SignalsFileFor(path))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return LoadBytesWithSignals(data, signals, path)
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
	keys := resolveKeys(&g)
	if err := attachSignals(&g, signals, keys, SignalsFileFor(path)); err != nil {
		return nil, err
	}
	dropEmptySignals(&g)
	return &g, nil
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

// saveSignals writes the signals file, unless it already holds these bytes; with nothing to
// keep and no file, it writes none.
func saveSignals(path string, b []byte) error {
	old, err := os.ReadFile(path)
	if err != nil && len(b) == 0 {
		return nil
	}
	if err == nil && bytes.Equal(old, b) {
		return nil
	}
	return os.WriteFile(path, b, 0o644)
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
