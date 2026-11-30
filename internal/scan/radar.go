// @anchors
//   code: DMCDC
//   ref: DCMTD

package scan

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// A decision compared on criteria — the ADR's radar — keeps its data in the ADR itself, in a
// fenced block whose info string is `radar`: the scale, the criteria with their weights, the
// options with a score and its evidence per criterion and the criterion that vetoes them, the
// option chosen, and the adjustments that explain a choice other than the computed winner. The
// result is computed, never typed; the table a reader sees is derived from it.

// Radar is the decision matrix an ADR holds.
type Radar struct {
	Scale       RadarScale        `yaml:"scale"`
	Criteria    []RadarCriterion  `yaml:"criteria"`
	Options     []RadarOption     `yaml:"options"`
	Chosen      string            `yaml:"chosen"`
	Adjustments []RadarAdjustment `yaml:"adjustments,omitempty"`
}

// RadarScale is the range a score lies in.
type RadarScale struct {
	Min float64 `yaml:"min"`
	Max float64 `yaml:"max"`
}

// RadarCriterion is a criterion and its weight, with why it weighs that.
type RadarCriterion struct {
	Name   string  `yaml:"name"`
	Weight float64 `yaml:"weight"`
	Why    string  `yaml:"why,omitempty"`
}

// RadarOption is an option: its score and evidence per criterion, and the criterion that vetoes
// it, when one does.
type RadarOption struct {
	Name     string             `yaml:"name"`
	Scores   map[string]float64 `yaml:"scores"`
	Evidence map[string]string  `yaml:"evidence,omitempty"`
	Veto     string             `yaml:"veto,omitempty"`
}

// RadarAdjustment explains a choice other than the winner.
type RadarAdjustment struct {
	Option string `yaml:"option"`
	Reason string `yaml:"reason"`
}

var radarBlockRE = regexp.MustCompile("(?s)```radar\\s*\\n(.*?)\\n```")

// ExtractRadar reads the radar an ADR holds, or why it does not read; nil and empty when it
// holds none.
func ExtractRadar(content []byte) (*Radar, string) {
	m := radarBlockRE.FindSubmatch(content)
	if len(m) < 2 {
		return nil, ""
	}
	var r Radar
	dec := yaml.NewDecoder(strings.NewReader(string(m[1])))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("the radar block: %w", err).Error()
	}
	return &r, ""
}

// Mean is an option's weighted mean over the criteria, a criterion it has no score for counting
// as the scale's minimum.
func (r Radar) Mean(o RadarOption) float64 {
	var sum, weights float64
	for _, c := range r.Criteria {
		s, ok := o.Scores[c.Name]
		if !ok {
			s = r.Scale.Min
		}
		sum += c.Weight * s
		weights += c.Weight
	}
	if weights == 0 {
		return 0
	}
	return sum / weights
}

// Winner is the option the weighted mean ranks first among those no criterion vetoes, the
// first by name on a tie; empty when every option is vetoed.
func (r Radar) Winner() string {
	type ranked struct {
		name string
		mean float64
	}
	var rs []ranked
	for _, o := range r.Options {
		if o.Veto == "" {
			rs = append(rs, ranked{o.Name, r.Mean(o)})
		}
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].mean != rs[j].mean {
			return rs[i].mean > rs[j].mean
		}
		return rs[i].name < rs[j].name
	})
	if len(rs) == 0 {
		return ""
	}
	return rs[0].name
}

// Table is the radar as a reader sees it: a row per criterion with its weight and each option's
// score, the weighted mean of each, the vetoes, and the winner and the choice.
func (r Radar) Table() string {
	var b strings.Builder
	b.WriteString("| Criterion | Weight |")
	for _, o := range r.Options {
		b.WriteString(" " + o.Name + " |")
	}
	b.WriteString("\n| --- | --- |" + strings.Repeat(" --- |", len(r.Options)) + "\n")
	for _, c := range r.Criteria {
		b.WriteString(fmt.Sprintf("| %s | %g |", c.Name, c.Weight))
		for _, o := range r.Options {
			if s, ok := o.Scores[c.Name]; ok {
				b.WriteString(fmt.Sprintf(" %g |", s))
			} else {
				b.WriteString(" — |")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("| **Weighted mean** | |")
	for _, o := range r.Options {
		cell := fmt.Sprintf("%.2f", r.Mean(o))
		if o.Veto != "" {
			cell += " (vetoed: " + o.Veto + ")"
		}
		b.WriteString(" **" + cell + "** |")
	}
	b.WriteString("\n\nWinner: **" + r.Winner() + "** · Chosen: **" + r.Chosen + "**\n")
	return b.String()
}

var radarTableRE = regexp.MustCompile(`(?s)(<!-- radar:start -->\n)(.*?)(<!-- radar:end -->)`)

// RenderedRadar is the derived table an ADR holds between its markers, and whether it has them.
func RenderedRadar(content []byte) (string, bool) {
	m := radarTableRE.FindSubmatch(content)
	if len(m) < 4 {
		return "", false
	}
	return string(m[2]), true
}

// WithRadarTable is the ADR with its derived table written between its markers.
func WithRadarTable(content []byte, table string) []byte {
	return radarTableRE.ReplaceAll(content, []byte("${1}"+strings.ReplaceAll(table, "$", "$$")+"${3}"))
}
