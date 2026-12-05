// @anchors
//   code: RCSCR
//   ref: DCRCD

package scan

import (
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
)

// The decisions a project's code depends on — its ADRs, its minor decisions, its requirements,
// its principles — are records in its own scheme of codes (`ADR-0003`, `D-17`, `RNF-02`), kept
// in files of layers of their kind. A record is a document — an ADR, whose code is in its title
// or header — or a row of a table whose first column is the code — a log of decisions. Its
// status comes from the vocabulary of the project (`accepted`, `aceita`); a superseded one names
// its successor. A file cites a record by writing its code, as a rule is cited, and that is how
// the code says what decision it realises.

// Record is one record a file declares.
type Record struct {
	Code   string `yaml:"code"`
	Kind   string `yaml:"kind"`
	Status string `yaml:"status,omitempty"`
	// Successor is the record that supersedes this one.
	Successor string `yaml:"successor,omitempty"`
	// NoCode is why the record is realised by no code — a process decision (`@no-code: why`).
	NoCode string `yaml:"no_code,omitempty"`
	Line   int    `yaml:"line"`
	// Fields are the cells of a row under the headers its layer's `columns:` name, by field.
	Fields map[string]string `yaml:"fields,omitempty"`
	// Cites are the record codes the row names, other than its own, when its layer reads columns.
	Cites []string `yaml:"cites,omitempty"`
}

var (
	recordStatusRE = regexp.MustCompile(`(?im)^\s*(?:[-*]\s*)?\**(?:status|estado|situação|situacao)\**\s*[:|]\s*\**\s*([^|*\n]+?)\s*\**\s*(?:\||$)`)
	supersededRE   = regexp.MustCompile(`(?i)(?:superseded by|substituíd[ao] por|substituid[ao] por|reemplazad[ao] por)\s*:?\s*\**\s*([A-Za-z0-9_.-]+)`)
	noCodeRE       = regexp.MustCompile(`@no-code:\s*(\S[^|\n]*)`)
)

// StatusesOf are the canonical statuses of a kind of record: a decision is proposed, accepted,
// superseded…; a risk is open, mitigated, accepted or closed; a threat's control is planned,
// implemented, tested or accepted; a vulnerability is open, fixed or accepted (RSKIX).
func StatusesOf(kind string) []string {
	switch kind {
	case "risk":
		return []string{"open", "mitigated", "accepted", "closed"}
	case "threat":
		return []string{"planned", "implemented", "tested", "accepted"}
	case "vulnerability":
		return []string{"open", "fixed", "accepted"}
	}
	return []string{"proposed", "accepted", "superseded", "rejected", "deprecated"}
}

// isCanonical says whether a status is one of the kind's canonical names.
func isCanonical(status, kind string) bool {
	for _, c := range StatusesOf(kind) {
		if c == status {
			return true
		}
	}
	return false
}

// statusOf is a status written in the project's words, in its canonical name: the layer's
// synonyms first, then the canonical names themselves.
func statusOf(raw string, l config.Layer) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	for word, canonical := range l.Statuses {
		if w := strings.ToLower(word); s == w || strings.HasPrefix(s, w+" ") {
			return canonical
		}
	}
	for _, c := range StatusesOf(l.Kind) {
		if strings.HasPrefix(s, c) {
			return c
		}
	}
	return s
}

// extractRecords reads the records of a file of a record layer: the document's own, when its
// title or header names a code; else each row of a table whose first cell is a code.
func extractRecords(content []byte, l config.Layer) []Record {
	pattern := strings.TrimSpace(l.CodePattern)
	if pattern == "" {
		return nil
	}
	codeRE := codeREOf(pattern)
	text := string(content)
	lines := strings.Split(text, "\n")
	var out []Record
	var header []string
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trim, "|"), "|")
		if i+1 < len(lines) && tableSeparatorRE.MatchString(strings.TrimSpace(lines[i+1])) {
			header = header[:0]
			for _, c := range cells {
				header = append(header, headerName(c))
			}
			continue
		}
		first := stripInlineCode(strings.TrimSpace(cells[0]))
		m := codeRE.FindStringSubmatch(first)
		if len(m) < 2 || strings.TrimSpace(first) != m[1] {
			continue
		}
		r := Record{Code: m[1], Kind: l.Kind, Line: i + 1}
		if len(l.Columns) > 0 {
			// The layer names its columns: each field is the cell under its header, and the status
			// is the one its column holds, never a word met in another cell.
			r.Fields = fieldsOf(cells, header, l.Columns)
			if st := r.Fields["status"]; st != "" {
				r.Status = statusOf(st, l)
			}
		} else {
			for _, c := range cells[1:] {
				if st := statusOf(c, l); isCanonical(st, l.Kind) {
					r.Status = st
					break
				}
			}
		}
		if s := supersededRE.FindStringSubmatch(trim); len(s) > 1 {
			r.Successor = s[1]
		}
		if nc := noCodeRE.FindStringSubmatch(trim); len(nc) > 1 {
			r.NoCode = strings.TrimSpace(nc[1])
		}
		out = append(out, r)
	}
	if len(out) > 0 {
		return out
	}
	// A document of its own: the code in its header or its first heading.
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "#") && !strings.Contains(trim, "code:") {
			continue
		}
		m := codeRE.FindStringSubmatch(trim)
		if len(m) < 2 {
			continue
		}
		r := Record{Code: m[1], Kind: l.Kind, Line: i + 1}
		if s := recordStatusRE.FindStringSubmatch(text); len(s) > 1 {
			r.Status = statusOf(s[1], l)
		}
		if s := supersededRE.FindStringSubmatch(text); len(s) > 1 {
			r.Successor = s[1]
		}
		if nc := noCodeRE.FindStringSubmatch(text); len(nc) > 1 {
			r.NoCode = strings.TrimSpace(nc[1])
		}
		return []Record{r}
	}
	return nil
}

var tableSeparatorRE = regexp.MustCompile(`^\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?$`)

// headerName is a header cell as the layer's columns name it: without emphasis, code marks and
// case.
func headerName(cell string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(cell), "*_` "))
}

// fieldsOf are the row's cells under the headers the layer's columns name, by field.
func fieldsOf(cells, header []string, columns map[string]string) map[string]string {
	out := map[string]string{}
	for field, head := range columns {
		want := headerName(head)
		for i, h := range header {
			if h == want && i < len(cells) {
				if v := strings.TrimSpace(cells[i]); v != "" {
					out[field] = v
				}
				break
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// rowCites are, for each record a layer reads by columns, the record codes its row names other
// than its own: the decision that accepts a risk, the runbook that answers it.
func rowCites(content []byte, records []Record, cfg *config.Config) {
	lines := strings.Split(string(content), "\n")
	for i := range records {
		r := &records[i]
		if r.Fields == nil || r.Line < 1 || r.Line > len(lines) {
			continue
		}
		r.Cites = recordCites([]byte(lines[r.Line-1]), []Record{*r}, cfg)
	}
}

// codeREs are the record patterns compiled, by pattern.
var codeREs sync.Map

// codeREOf is a record layer's pattern as a whole-word regular expression. The configuration
// refuses a pattern that does not compile when it loads (CNFGO-E17), so every one that reaches
// here compiles.
func codeREOf(pattern string) *regexp.Regexp {
	if re, ok := codeREs.Load(pattern); ok {
		return re.(*regexp.Regexp)
	}
	re := regexp.MustCompile(`\b(` + pattern + `)\b`)
	codeREs.Store(pattern, re)
	return re
}

// ExtractRecords is extractRecords, for the gates that read a record file at another revision.
func ExtractRecords(content []byte, l config.Layer) []Record { return extractRecords(content, l) }

// recordCites are the record codes a file names, by the patterns of the project's record
// layers, sorted and once each; a record file's own codes are not citations.
func recordCites(content []byte, own []Record, cfg *config.Config) []string {
	mine := map[string]bool{}
	for _, r := range own {
		mine[r.Code] = true
	}
	seen := map[string]bool{}
	for _, l := range cfg.Layers {
		pattern := strings.TrimSpace(l.CodePattern)
		if pattern == "" {
			continue
		}
		for _, m := range codeREOf(pattern).FindAllStringSubmatch(string(content), -1) {
			if !mine[m[1]] {
				seen[m[1]] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil
	}
	return out
}

// CitesIn are the record codes a text names, by the patterns of the project's record layers:
// a cell of a row, read by a gate.
func CitesIn(text string, cfg *config.Config) []string { return recordCites([]byte(text), nil, cfg) }
