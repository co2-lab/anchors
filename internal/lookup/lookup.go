// @anchors
//   code: LKAPL
//   ref: LKPOU

// Package lookup answers the questions an agent asks before it edits — where a code lives,
// who uses a name, what a unit holds and how it stands — from the map, the files the map
// holds and the last check. It reads and stores nothing; the commands and the MCP tools
// print what it answers.
package lookup

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/testsig"
)

// Inputs are what a lookup reads.
type Inputs struct {
	Root   string
	Graph  *mapx.Graph
	Config *config.Config
	// Findings are the last check's, with when it ran (empty for none).
	Findings []Finding
	CheckAt  string
	// ReadFile reads a file of the project by its path from the root; nil reads the disk.
	ReadFile func(rel string) (string, bool)
}

// Finding is one finding of the last check on a file.
type Finding struct {
	Gate    string `json:"gate"`
	Target  string `json:"target"`
	Verdict string `json:"verdict"`
	Blocks  bool   `json:"blocks"`
	Detail  string `json:"detail,omitempty"`
}

// Place is a line of a file.
type Place struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
	// Unit is the code of the unit the file belongs to; empty outside one.
	Unit string `json:"unit,omitempty"`
}

// Piece is a file of a unit, with its kind in the map (spec, feature, test, code…).
type Piece struct {
	Kind string `json:"kind"`
	File string `json:"file"`
}

// Proof is how a rule stands with the tests the map last ingested.
type Proof struct {
	// State is proven, unproven, stale (the spec changed after the proof) or frozen.
	State  string   `json:"state"`
	Suites []string `json:"suites,omitempty"`
	At     string   `json:"at,omitempty"`
}

// Rule is a rule of a unit: where it is written, the scenarios and tests that carry its code,
// and its proof.
type Rule struct {
	Code      string  `json:"code"`
	Spec      *Place  `json:"spec,omitempty"`
	Scenarios []Place `json:"scenarios,omitempty"`
	Tests     []Place `json:"tests,omitempty"`
	Proof     Proof   `json:"proof"`
}

// Unit is what a unit holds: its pieces, its rules, who cites it and the last check's
// findings on its files.
type Unit struct {
	Code     string    `json:"code"`
	Pieces   []Piece   `json:"pieces"`
	Rules    []Rule    `json:"rules,omitempty"`
	CitedBy  []Place   `json:"cited_by,omitempty"`
	Findings []Finding `json:"findings,omitempty"`
	CheckAt  string    `json:"check_at,omitempty"`
}

// Kinds of what an argument names.
const (
	KindUnit = "unit"
	KindRule = "rule"
	KindFile = "file"
	KindNone = ""
)

var ruleCodeRE = regexp.MustCompile(`^([A-Z0-9]{3,8})-([A-Z]{1,3}\d+[a-z]?)$`)

// Resolve says what the argument names in the map — a unit's code (or a file's own code, read
// as its unit), a rule's code, a file of the map — and the unit's code; KindNone otherwise.
func Resolve(g *mapx.Graph, arg string) (kind, unit string) {
	if g == nil {
		return KindNone, ""
	}
	arg = strings.TrimSpace(arg)
	if n := g.Node(filepath.ToSlash(arg)); n != nil {
		return KindFile, n.Code
	}
	up := strings.ToUpper(arg)
	if m := ruleCodeRE.FindStringSubmatch(up); m != nil && hasUnit(g, m[1]) {
		return KindRule, m[1]
	}
	for _, n := range g.Nodes {
		if n.Code == up {
			return KindUnit, up
		}
	}
	for _, n := range g.Nodes {
		if n.FileCode == up && n.Code != "" {
			return KindUnit, n.Code
		}
	}
	return KindNone, ""
}

func hasUnit(g *mapx.Graph, code string) bool {
	for _, n := range g.Nodes {
		if n.Code == code {
			return true
		}
	}
	return false
}

// UnitOf is the unit of the code: its pieces in the map's order by kind, its spec's rules each
// with its places and proof, the files outside the unit that cite its code, and the last
// check's findings on its files.
func UnitOf(in Inputs, code string) Unit {
	u := Unit{Code: code, Pieces: []Piece{}, CheckAt: in.CheckAt}
	own := map[string]bool{}
	var spec *mapx.Node
	for i, n := range in.Graph.Nodes {
		if n.Code != code {
			continue
		}
		own[n.ID] = true
		u.Pieces = append(u.Pieces, Piece{Kind: string(n.Kind), File: n.ID})
		if n.Kind == mapx.KindSpec && spec == nil {
			spec = &in.Graph.Nodes[i]
		}
	}
	sort.SliceStable(u.Pieces, func(i, j int) bool { return kindRank(u.Pieces[i].Kind) < kindRank(u.Pieces[j].Kind) })
	if spec != nil {
		if content, ok := in.read(spec.ID); ok {
			codes := gate.SpecRequirements(content, in.Config)
			sort.Strings(codes)
			for _, c := range codes {
				u.Rules = append(u.Rules, ruleOf(in, spec, c))
			}
		}
	}
	u.CitedBy = Citations(in, code, own)
	for _, f := range in.Findings {
		if own[f.Target] && f.Verdict != "pass" && f.Verdict != "skip" {
			u.Findings = append(u.Findings, f)
		}
	}
	return u
}

// RuleOf is the rule of the code, read from its unit's spec, with who cites it outside the
// unit.
func RuleOf(in Inputs, ruleCode string) (Rule, []Place) {
	ruleCode = strings.ToUpper(ruleCode)
	m := ruleCodeRE.FindStringSubmatch(ruleCode)
	if m == nil {
		return Rule{Code: ruleCode, Proof: Proof{State: "unproven"}}, nil
	}
	own := map[string]bool{}
	var spec *mapx.Node
	for i, n := range in.Graph.Nodes {
		if n.Code == m[1] {
			own[n.ID] = true
			if n.Kind == mapx.KindSpec && spec == nil {
				spec = &in.Graph.Nodes[i]
			}
		}
	}
	return ruleOf(in, spec, ruleCode), Citations(in, ruleCode, own)
}

func ruleOf(in Inputs, spec *mapx.Node, code string) Rule {
	r := Rule{Code: code, Proof: Proof{State: "unproven"}}
	unit := strings.SplitN(code, "-", 2)[0]
	word := codeRE(code)
	tag := regexp.MustCompile(`@` + regexp.QuoteMeta(code) + `(?:[^A-Za-z0-9_]|$)`)
	var scenarioText []string
	for _, n := range in.Graph.Nodes {
		if n.Code != unit {
			continue
		}
		content, ok := in.read(n.ID)
		if !ok {
			continue
		}
		switch n.Kind {
		case mapx.KindSpec:
			if r.Spec == nil {
				if p := firstLine(n.ID, content, word); p != nil {
					p.Unit = unit
					r.Spec = p
				}
			}
		case mapx.KindFeature:
			r.Scenarios = append(r.Scenarios, lines(n.ID, unit, content, tag)...)
			scenarioText = append(scenarioText, testsig.FeatureScenarios(content)...)
		case mapx.KindTest:
			r.Tests = append(r.Tests, lines(n.ID, unit, content, word)...)
		}
	}
	if spec == nil {
		return r
	}
	if len(spec.WithoutFrozenRules([]string{code})) == 0 {
		r.Proof.State = "frozen"
		return r
	}
	s := spec.Signal
	if s == nil {
		return r
	}
	if testsig.RulesProven(s.FreshProven(), scenarioText)[code] {
		r.Proof.State = "proven"
	} else if contains(s.StaleCodes, code) {
		r.Proof.State = "stale"
	}
	for suite, codes := range s.ProvenBySuite {
		if contains(codes, code) {
			r.Proof.Suites = append(r.Proof.Suites, suite)
		}
	}
	sort.Strings(r.Proof.Suites)
	r.Proof.At = s.RanAt
	if r.Proof.At == "" {
		r.Proof.At = s.IngestedAt
	}
	return r
}

// Citations are the lines of the map's files outside skip that carry the code as a whole word
// — a unit's code also in its derived forms (CODE-B01) —, comments included: a citation is
// often a comment.
func Citations(in Inputs, code string, skip map[string]bool) []Place {
	re := codeRE(code)
	if !ruleCodeRE.MatchString(code) {
		re = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + regexp.QuoteMeta(code) + `(?:-[A-Z]{1,3}\d+[a-z]?)?(?:[^A-Za-z0-9_]|$)`)
	}
	var out []Place
	for _, n := range in.Graph.Nodes {
		if skip[n.ID] || n.External {
			continue
		}
		content, ok := in.read(n.ID)
		if !ok || !strings.Contains(content, code) {
			continue
		}
		out = append(out, lines(n.ID, n.Code, content, re)...)
	}
	return out
}

func codeRE(code string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + regexp.QuoteMeta(code) + `(?:[^A-Za-z0-9_]|$)`)
}

func lines(file, unit, content string, re *regexp.Regexp) []Place {
	var out []Place
	for i, l := range strings.Split(content, "\n") {
		if re.MatchString(l) {
			out = append(out, Place{File: file, Line: i + 1, Text: clip(l), Unit: unit})
		}
	}
	return out
}

func firstLine(file, content string, re *regexp.Regexp) *Place {
	for i, l := range strings.Split(content, "\n") {
		if re.MatchString(l) {
			return &Place{File: file, Line: i + 1, Text: clip(l)}
		}
	}
	return nil
}

func clip(l string) string {
	l = strings.TrimSpace(l)
	if r := []rune(l); len(r) > 200 {
		return string(r[:200]) + "…"
	}
	return l
}

func kindRank(k string) int {
	switch mapx.Kind(k) {
	case mapx.KindSpec:
		return 0
	case mapx.KindFeature:
		return 1
	case mapx.KindTest:
		return 2
	case mapx.KindCode:
		return 3
	}
	return 4
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func (in Inputs) read(rel string) (string, bool) {
	if in.ReadFile != nil {
		return in.ReadFile(rel)
	}
	b, err := os.ReadFile(filepath.Join(in.Root, filepath.FromSlash(rel)))
	if err != nil {
		return "", false
	}
	return string(b), true
}
