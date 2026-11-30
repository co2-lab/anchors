// @anchors
//   code: DRCDC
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
}

var (
	recordStatusRE = regexp.MustCompile(`(?im)^\s*(?:[-*]\s*)?\**(?:status|estado|situação|situacao)\**\s*[:|]\s*\**\s*([^|*\n]+?)\s*\**\s*(?:\||$)`)
	supersededRE   = regexp.MustCompile(`(?i)(?:superseded by|substituíd[ao] por|substituid[ao] por|reemplazad[ao] por)\s*:?\s*\**\s*([A-Za-z0-9_.-]+)`)
	noCodeRE       = regexp.MustCompile(`@no-code:\s*(\S[^|\n]*)`)
)

var canonicalStatus = map[string]bool{"proposed": true, "accepted": true, "superseded": true, "rejected": true, "deprecated": true}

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
	for _, c := range []string{"proposed", "accepted", "superseded", "rejected", "deprecated"} {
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
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trim, "|"), "|")
		first := stripInlineCode(strings.TrimSpace(cells[0]))
		m := codeRE.FindStringSubmatch(first)
		if len(m) < 2 || strings.TrimSpace(first) != m[1] {
			continue
		}
		r := Record{Code: m[1], Kind: l.Kind, Line: i + 1}
		for _, c := range cells[1:] {
			if st := statusOf(c, l); canonicalStatus[st] {
				r.Status = st
				break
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
