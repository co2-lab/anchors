// @anchors
//   code: DMCDC
//   ref: DCMTD

package scan

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/i18n"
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
	// Decisive is the criterion the decision leans on; the sensitivity reports the winner
	// without it.
	Decisive string `yaml:"decisive,omitempty"`
	// SVG is where the radar's chart is written, relative to the ADR's folder.
	SVG string `yaml:"svg,omitempty"`
	// Revisions are the changes of weights or scores made after the decision was accepted, each
	// with its date and why: history is not rewritten.
	Revisions []RadarRevision `yaml:"revisions,omitempty"`
}

// RadarRevision is a change of the radar's weights or scores after the decision was accepted.
type RadarRevision struct {
	Date string `yaml:"date"`
	What string `yaml:"what"`
	Why  string `yaml:"why"`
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
	return r.meanBy(o, func(c RadarCriterion) float64 { return c.Weight })
}

// meanBy is an option's mean over the criteria under the weights given.
func (r Radar) meanBy(o RadarOption, weight func(RadarCriterion) float64) float64 {
	var sum, weights float64
	for _, c := range r.Criteria {
		s, ok := o.Scores[c.Name]
		if !ok {
			s = r.Scale.Min
		}
		sum += weight(c) * s
		weights += weight(c)
	}
	if weights == 0 {
		return 0
	}
	return sum / weights
}

// Winner is the option the weighted mean ranks first among those no criterion vetoes, the
// first by name on a tie; empty when every option is vetoed.
func (r Radar) Winner() string {
	return r.winnerBy(r.Mean)
}

// EqualWinner is the winner were every criterion weighed the same.
func (r Radar) EqualWinner() string {
	return r.winnerBy(func(o RadarOption) float64 { return r.meanBy(o, func(RadarCriterion) float64 { return 1 }) })
}

// WinnerWithout is the winner were the criterion left out; empty when the radar has no such
// criterion.
func (r Radar) WinnerWithout(criterion string) string {
	found := false
	for _, c := range r.Criteria {
		found = found || c.Name == criterion
	}
	if !found {
		return ""
	}
	return r.winnerBy(func(o RadarOption) float64 {
		return r.meanBy(o, func(c RadarCriterion) float64 {
			if c.Name == criterion {
				return 0
			}
			return c.Weight
		})
	})
}

// winnerBy is the option the mean given ranks first among those no criterion vetoes.
func (r Radar) winnerBy(mean func(RadarOption) float64) string {
	type ranked struct {
		name string
		mean float64
	}
	var rs []ranked
	for _, o := range r.Options {
		if o.Veto == "" {
			rs = append(rs, ranked{o.Name, mean(o)})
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
// score — the criterion that vetoes an option says so —, and each option's weighted mean, the
// chosen one in bold, an option vetoed said eliminated.
func (r Radar) Table(l RadarLabels) string {
	num := func(n float64, prec int) string {
		v := strconv.FormatFloat(n, 'f', prec, 64)
		if l.Comma {
			v = strings.Replace(v, ".", ",", 1)
		}
		return v
	}
	var b strings.Builder
	b.WriteString("| " + l.Criterion + " | " + l.Weight + " |")
	for _, o := range r.Options {
		name := o.Name
		if o.Name == r.Chosen {
			name = "**" + name + "**"
		}
		b.WriteString(" " + name + " |")
	}
	b.WriteString("\n|---|---:|" + strings.Repeat("---:|", len(r.Options)) + "\n")
	for _, c := range r.Criteria {
		b.WriteString("| " + c.Name + " | " + num(c.Weight, -1) + " |")
		for _, o := range r.Options {
			switch s, ok := o.Scores[c.Name]; {
			case o.Veto == c.Name:
				b.WriteString(" " + l.Veto + " |")
			case ok:
				b.WriteString(" " + num(s, -1) + " |")
			default:
				b.WriteString(" — |")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("| **" + l.Result + "** | |")
	for _, o := range r.Options {
		if o.Veto != "" {
			b.WriteString(" " + l.Eliminated + " |")
		} else {
			b.WriteString(" **" + num(r.Mean(o), 2) + "** |")
		}
	}
	b.WriteString("\n")
	return b.String()
}

// Labels are the radar's words in the language of Anchors' messages: the project's `lang`.
func Labels() RadarLabels {
	lang := i18n.Current()
	return RadarLabels{
		Hint: i18n.T("radar.hint"), Chosen: i18n.T("radar.chosen"), Vetoed: i18n.T("radar.vetoed"),
		Criterion: i18n.T("radar.criterion"), Weight: i18n.T("radar.weight"), Result: i18n.T("radar.result"),
		Veto: i18n.T("radar.veto"), Eliminated: i18n.T("radar.eliminated"),
		Comma: !strings.HasPrefix(lang, "en"),
	}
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

// Weighed is what the radar weighs and scores — each criterion's weight and each option's
// scores and veto —, to confront two revisions of it.
func (r Radar) Weighed() string {
	var b strings.Builder
	for _, c := range r.Criteria {
		fmt.Fprintf(&b, "%s=%g;", c.Name, c.Weight)
	}
	for _, o := range r.Options {
		fmt.Fprintf(&b, "|%s veto=%s", o.Name, o.Veto)
		for _, c := range r.Criteria {
			if s, ok := o.Scores[c.Name]; ok {
				fmt.Fprintf(&b, " %s=%g", c.Name, s)
			}
		}
	}
	return b.String()
}

// RadarLabels are the words of a radar's chart, in the project's language.
type RadarLabels struct {
	Hint, Chosen, Vetoed                        string
	Criterion, Weight, Result, Veto, Eliminated string
	// Comma writes the decimals with a comma.
	Comma bool
}

// The chart's palette and geometry.
const (
	svgSurface   = "#fcfcfb"
	svgText      = "#0b0b0b"
	svgSecondary = "#52514e"
	svgGrid      = "#d9d8d3"
	svgWidth     = 760
	svgCX        = 380.0
	svgCY        = 245.0
	svgRadius    = 150.0
)

var svgSeries = []struct{ color, dash, marker string }{
	{"#2a78d6", "", "circle"},
	{"#eb6834", "7 4", "square"},
	{"#1baf7a", "2 4", "diamond"},
	{"#8a5cd6", "10 3 2 3", "triangle"},
}

// SVGChart is the radar drawn: an axis per criterion with its weight, a ring per score of the
// scale, a polygon per option no criterion vetoes, and a legend with each one's weighted mean;
// the options vetoed are named under it. Derived, never drawn by hand.
func (r Radar) SVGChart(id, title string, l RadarLabels) string {
	count := len(r.Criteria)
	maxScore := r.Scale.Max
	if maxScore <= 0 {
		maxScore = 5
	}
	point := func(i int, score float64) (x, y, cos float64) {
		angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(count)
		rad := svgRadius * score / maxScore
		return svgCX + rad*math.Cos(angle), svgCY + rad*math.Sin(angle), math.Cos(angle)
	}
	f := func(n float64) string { return strconv.FormatFloat(n, 'f', 1, 64) }
	poly := func(score func(i int) float64) string {
		var pts []string
		for i := 0; i < count; i++ {
			x, y, _ := point(i, score(i))
			pts = append(pts, f(x)+","+f(y))
		}
		return strings.Join(pts, " ")
	}
	esc := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "&", "&amp;"), "<", "&lt;") }
	mean := func(o RadarOption) string {
		m := strconv.FormatFloat(r.Mean(o), 'f', 2, 64)
		if l.Comma {
			m = strings.Replace(m, ".", ",", 1)
		}
		return m
	}
	marker := func(series int, x, y float64, tip string) string {
		sr := svgSeries[series%len(svgSeries)]
		shared := `fill="` + sr.color + `" stroke="` + svgSurface + `" stroke-width="2"`
		t := ""
		if tip != "" {
			t = "<title>" + esc(tip) + "</title>"
		}
		switch sr.marker {
		case "triangle":
			return `<polygon points="` + f(x) + "," + f(y-7) + " " + f(x+7) + "," + f(y+6) + " " + f(x-7) + "," + f(y+6) + `" ` + shared + ">" + t + "</polygon>"
		case "square":
			return `<rect x="` + f(x-5) + `" y="` + f(y-5) + `" width="10" height="10" ` + shared + ">" + t + "</rect>"
		case "diamond":
			return `<polygon points="` + f(x) + "," + f(y-7) + " " + f(x+7) + "," + f(y) + " " + f(x) + "," + f(y+7) + " " + f(x-7) + "," + f(y) + `" ` + shared + ">" + t + "</polygon>"
		}
		return `<circle cx="` + f(x) + `" cy="` + f(y) + `" r="5.5" ` + shared + ">" + t + "</circle>"
	}
	var plotted, vetoed []RadarOption
	for _, o := range r.Options {
		if o.Veto != "" {
			vetoed = append(vetoed, o)
		} else {
			plotted = append(plotted, o)
		}
	}
	legendTop := 465
	height := legendTop + len(plotted)*26 + 8
	if len(vetoed) > 0 {
		height += 26
	}
	var p []string
	p = append(p,
		fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif">`, svgWidth, height, esc(title)),
		"<title>"+esc(id)+": "+esc(title)+"</title>",
		fmt.Sprintf(`<rect width="%d" height="%d" fill="%s"/>`, svgWidth, height, svgSurface),
		`<text x="24" y="30" font-size="16" font-weight="600" fill="`+svgText+`">`+esc(title)+"</text>",
		`<text x="24" y="50" font-size="12" fill="`+svgSecondary+`">`+esc(l.Hint)+"</text>",
	)
	for score := 1.0; score <= maxScore; score++ {
		p = append(p, `<polygon points="`+poly(func(int) float64 { return score })+`" fill="none" stroke="`+svgGrid+`" stroke-width="1"/>`)
		x, y, _ := point(0, score)
		p = append(p, `<text x="`+f(x+10)+`" y="`+f(y+12)+`" font-size="10" fill="`+svgSecondary+`">`+strconv.FormatFloat(score, 'f', -1, 64)+"</text>")
	}
	for i, c := range r.Criteria {
		ex, ey, _ := point(i, maxScore)
		lx, ly, cos := point(i, maxScore+0.4)
		anchor := "end"
		switch {
		case math.Abs(cos) < 0.1:
			anchor = "middle"
		case cos > 0:
			anchor = "start"
		}
		p = append(p,
			fmt.Sprintf(`<line x1="%g" y1="%g" x2="%s" y2="%s" stroke="%s" stroke-width="1"/>`, svgCX, svgCY, f(ex), f(ey), svgGrid),
			`<text x="`+f(lx)+`" y="`+f(ly+4)+`" text-anchor="`+anchor+`" font-size="12" fill="`+svgText+`">`+esc(c.Name)+" ("+strconv.FormatFloat(c.Weight, 'f', -1, 64)+")</text>")
	}
	for k := len(plotted) - 1; k >= 0; k-- {
		o := plotted[k]
		sr := svgSeries[k%len(svgSeries)]
		dash := ""
		if sr.dash != "" {
			dash = ` stroke-dasharray="` + sr.dash + `"`
		}
		score := func(i int) float64 {
			if s, ok := o.Scores[r.Criteria[i].Name]; ok {
				return s
			}
			return r.Scale.Min
		}
		p = append(p, `<polygon points="`+poly(score)+`" fill="`+sr.color+`" fill-opacity="0.08" stroke="`+sr.color+`" stroke-width="2" stroke-linejoin="round"`+dash+"/>")
		for i, c := range r.Criteria {
			x, y, _ := point(i, score(i))
			p = append(p, marker(k, x, y, o.Name+", "+c.Name+": "+strconv.FormatFloat(score(i), 'f', -1, 64)))
		}
	}
	for k, o := range plotted {
		sr := svgSeries[k%len(svgSeries)]
		y := legendTop + k*26
		dash := ""
		if sr.dash != "" {
			dash = ` stroke-dasharray="` + sr.dash + `"`
		}
		suffix := ""
		if o.Name == r.Chosen {
			suffix = " (" + l.Chosen + ")"
		}
		p = append(p,
			fmt.Sprintf(`<line x1="24" y1="%d" x2="60" y2="%d" stroke="%s" stroke-width="2"%s/>`, y, y, sr.color, dash),
			marker(k, 42, float64(y), ""),
			fmt.Sprintf(`<text x="70" y="%d" font-size="13" fill="%s">%s%s: %s</text>`, y+4, svgText, esc(o.Name), suffix, mean(o)))
	}
	if len(vetoed) > 0 {
		var names []string
		for _, o := range vetoed {
			names = append(names, o.Name)
		}
		y := legendTop + len(plotted)*26
		p = append(p, fmt.Sprintf(`<text x="24" y="%d" font-size="12" fill="%s">%s: %s</text>`, y+4, svgSecondary, esc(l.Vetoed), esc(strings.Join(names, ", "))))
	}
	p = append(p, "</svg>")
	return strings.Join(p, "\n") + "\n"
}

var adrTitleRE = regexp.MustCompile(`(?m)^#\s+(.+)$`)

// ADRTitle is the ADR's first heading, its code and the separator after it left out.
func ADRTitle(content []byte, code string) string {
	m := adrTitleRE.FindSubmatch(content)
	if len(m) < 2 {
		return code
	}
	t := strings.TrimSpace(string(m[1]))
	if code != "" {
		t = strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(t, code), " :—-–"))
	}
	if t == "" {
		return code
	}
	return t
}
