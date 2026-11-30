// @anchors
//   code: ASCRC
//   ref: ARSPR

package scan

import (
	"regexp"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// An architecture spec fills what a C4 diagram leaves out: why, rules with codes, which contract
// operation a relationship carries, who owns which data. It is a spec like the others; its header
// says the C4 level it draws (`c4-level`), the element it details (`c4-element`, in C4's own
// words) and which row of its parent's tables (`details`), and its sections hold the tables a
// diagram is drawn from: Containers, Components, Relationships.

// Architecture is what an architecture spec declares.
type Architecture struct {
	Level      string          `yaml:"level"`
	Element    string          `yaml:"element,omitempty"`
	Details    string          `yaml:"details,omitempty"`
	Containers []ArchContainer `yaml:"containers,omitempty"`
	Components []ArchComponent `yaml:"components,omitempty"`
	Relations  []ArchRelation  `yaml:"relations,omitempty"`
}

// ArchContainer is a row of Containers: the container, the layers it holds, the data it owns.
type ArchContainer struct {
	Name       string   `yaml:"name"`
	Technology string   `yaml:"technology,omitempty"`
	Layers     []string `yaml:"layers,omitempty,flow"`
	Data       []string `yaml:"data,omitempty,flow"`
}

// ArchComponent is a row of Components: its container, its name, the spec that is it.
type ArchComponent struct {
	Container string `yaml:"container,omitempty"`
	Name      string `yaml:"name"`
	Spec      string `yaml:"spec,omitempty"`
}

// ArchRelation is a row of Relationships: who calls whom, by what, through which operation.
type ArchRelation struct {
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Protocol  string `yaml:"protocol,omitempty"`
	Operation string `yaml:"operation,omitempty"`
}

var (
	c4LevelRE   = regexp.MustCompile(`(?m)^\s*(?://|#|<!--)?\s*c4-level:\s*(\S+)`)
	c4ElementRE = regexp.MustCompile(`(?m)^\s*(?://|#|<!--)?\s*c4-element:\s*(\S+)`)
	detailsRE   = regexp.MustCompile(`(?m)^\s*(?://|#|<!--)?\s*details:\s*(.+?)\s*(?:-->)?\s*$`)
)

// sectionTitles are the titles each table's section is found under: the project's
// (`section_titles`), and English's and Portuguese's.
var sectionTitles = map[string][]string{
	"containers":    {"containers", "contêineres", "conteineres"},
	"components":    {"components", "componentes"},
	"relationships": {"relationships", "relations", "relações", "relacoes"},
}

// columns are each column's names, in English and Portuguese.
var columns = map[string][]string{
	"name":       {"name", "nome", "container", "component", "componente"},
	"technology": {"technology", "tecnologia", "tech"},
	"container":  {"container", "contêiner", "conteiner"},
	"layers":     {"layers", "camadas"},
	"data":       {"data", "dados", "data owned", "dados que possui", "owns"},
	"spec":       {"spec", "code", "código", "codigo"},
	"from":       {"from", "de"},
	"to":         {"to", "para"},
	"protocol":   {"protocol", "protocolo"},
	"operation":  {"operation", "operação", "operacao", "operationid"},
}

// extractArchitecture reads an architecture spec's header and tables; nil for a file whose header
// declares no `c4-level`.
func extractArchitecture(content []byte, cs *config.Comments, cfg *config.Config) *Architecture {
	header := AnchorsHeader(content, cs)
	m := c4LevelRE.FindSubmatch(header)
	if len(m) < 2 {
		return nil
	}
	a := &Architecture{Level: string(m[1])}
	if el := c4ElementRE.FindSubmatch(header); len(el) > 1 {
		a.Element = string(el[1])
	}
	if d := detailsRE.FindSubmatch(header); len(d) > 1 {
		a.Details = stripInlineCode(string(d[1]))
	}
	text := string(content)
	for _, row := range tableUnder(text, titlesOf("containers", cfg)) {
		name := row["name"]
		if name == "" {
			name = row["container"]
		}
		if name != "" {
			a.Containers = append(a.Containers, ArchContainer{Name: name, Technology: row["technology"], Layers: list(row["layers"]), Data: list(row["data"])})
		}
	}
	for _, row := range tableUnder(text, titlesOf("components", cfg)) {
		name := row["name"]
		if row["container"] != "" && row["name"] == row["container"] {
			name = ""
		}
		if name == "" {
			continue
		}
		a.Components = append(a.Components, ArchComponent{Container: row["container"], Name: name, Spec: row["spec"]})
	}
	for _, row := range tableUnder(text, titlesOf("relationships", cfg)) {
		if row["from"] != "" && row["to"] != "" {
			a.Relations = append(a.Relations, ArchRelation{From: row["from"], To: row["to"], Protocol: row["protocol"], Operation: row["operation"]})
		}
	}
	return a
}

func titlesOf(key string, cfg *config.Config) []string {
	out := append([]string{}, sectionTitles[key]...)
	for _, t := range cfg.SectionTitlesFor(key) {
		out = append(out, strings.ToLower(t))
	}
	return out
}

// tableUnder is the first table under a heading whose title is one of titles, its rows keyed
// by the canonical column names.
func tableUnder(text string, titles []string) []map[string]string {
	want := map[string]bool{}
	for _, t := range titles {
		want[strings.ToLower(strings.TrimSpace(t))] = true
	}
	var rows []map[string]string
	var header []string
	inSection := false
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "#") {
			if inSection && len(header) > 0 {
				break
			}
			title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(trim, "#")))
			title, _, _ = strings.Cut(title, " (")
			inSection = want[strings.TrimSpace(title)]
			continue
		}
		if !inSection || !strings.HasPrefix(trim, "|") {
			if inSection && len(header) > 0 && len(rows) > 0 && trim != "" {
				break
			}
			continue
		}
		cells := strings.Split(strings.Trim(trim, "|"), "|")
		for i := range cells {
			cells[i] = stripInlineCode(strings.TrimSpace(cells[i]))
		}
		if len(header) == 0 {
			for _, h := range cells {
				header = append(header, canonicalColumn(h))
			}
			continue
		}
		if strings.Trim(strings.Join(cells, ""), "-: ") == "" {
			continue
		}
		row := map[string]string{}
		for i, v := range cells {
			if i < len(header) && header[i] != "" && row[header[i]] == "" {
				row[header[i]] = v
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// canonicalColumn is a header cell's canonical name, or empty.
func canonicalColumn(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	for _, key := range []string{"from", "to", "protocol", "operation", "layers", "data", "spec", "technology", "container", "name"} {
		for _, n := range columns[key] {
			if h == n {
				return key
			}
		}
	}
	return ""
}

// list splits a cell's list, by commas, dropping what is no item (`—`).
func list(cell string) []string {
	var out []string
	for _, f := range strings.Split(cell, ",") {
		f = strings.TrimSpace(stripInlineCode(strings.TrimSpace(f)))
		if f != "" && f != "—" && f != "-" {
			out = append(out, f)
		}
	}
	return out
}
