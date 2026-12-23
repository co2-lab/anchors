// @anchors
//   code: RFAPR
//   ref: LKPOU

package lookup

import (
	"regexp"
	"strings"
)

// Hit is a line that names the symbol, with the lines around it, the unit of its file, and,
// in a test, the rule the test nearest above it proves.
type Hit struct {
	Place
	Before []string `json:"before,omitempty"`
	After  []string `json:"after,omitempty"`
	// Source is the line as written, its indentation kept.
	Source string `json:"source"`
	Kind   string `json:"kind"` // the file's kind in the map
	Rule   string `json:"rule,omitempty"`
}

// Refs is where a symbol is defined and used in the map's files.
type Refs struct {
	Symbol      string `json:"symbol"`
	Definitions []Hit  `json:"definitions"`
	Uses        []Hit  `json:"uses"`
	// Tests are the tests of the units the symbol is used in, by unit.
	Tests map[string][]string `json:"tests,omitempty"`
	// NoDefinition says no dialect `definition:` covers the files, so no line is told apart
	// as the definition.
	NoDefinition bool `json:"no_definition,omitempty"`
}

var anyRuleRE = regexp.MustCompile(`[A-Z0-9]{3,8}-[A-Z]{1,3}\d+[a-z]?`)

// RefsOf finds the symbol as a whole word in the map's files, outside their comments (as the
// project's `comments:` say them): a line the dialect's `definition:` reads as defining that
// name is a definition, every other one a use. context is the lines kept on each side.
func RefsOf(in Inputs, symbol string, context int) Refs {
	r := Refs{Symbol: symbol, Definitions: []Hit{}, Uses: []Hit{}, Tests: map[string][]string{}}
	word := regexp.MustCompile(`(?:^|[^\p{L}\p{N}_$])` + regexp.QuoteMeta(symbol) + `(?:[^\p{L}\p{N}_$]|$)`)
	anyDefinition := false
	units := map[string]bool{}
	for _, n := range in.Graph.Nodes {
		if n.External {
			continue
		}
		content, ok := in.read(n.ID)
		if !ok || !strings.Contains(content, symbol) {
			continue
		}
		bare := content
		var defRE *regexp.Regexp
		if in.Config != nil {
			bare = in.Config.CommentsFor(n.ID).Blank(content)
			d := in.Config.DialectAt(n.ID)
			defRE = d.Compile(d.Definition)
		}
		if defRE != nil {
			anyDefinition = true
		}
		defined := definedLines(bare, defRE, symbol)
		all := strings.Split(content, "\n")
		for i, l := range strings.Split(bare, "\n") {
			if !word.MatchString(l) {
				continue
			}
			h := Hit{Place: Place{File: n.ID, Line: i + 1, Text: clip(all[i]), Unit: n.Code}, Source: strings.TrimRight(all[i], " \t\r"), Kind: string(n.Kind)}
			h.Before = around(all, i-context, i)
			h.After = around(all, i+1, i+1+context)
			if n.Kind == "test" {
				h.Rule = ruleAbove(all, i)
			}
			if defined[i] {
				r.Definitions = append(r.Definitions, h)
			} else {
				r.Uses = append(r.Uses, h)
				if n.Code != "" {
					units[n.Code] = true
				}
			}
		}
	}
	for _, n := range in.Graph.Nodes {
		if n.Kind == "test" && units[n.Code] {
			r.Tests[n.Code] = append(r.Tests[n.Code], n.ID)
		}
	}
	r.NoDefinition = !anyDefinition
	return r
}

// definedLines are the line indexes where the definition pattern captures the symbol.
func definedLines(bare string, re *regexp.Regexp, symbol string) map[int]bool {
	out := map[int]bool{}
	if re == nil {
		return out
	}
	for _, m := range re.FindAllStringSubmatchIndex(bare, -1) {
		for g := 1; g*2+1 < len(m); g++ {
			s, e := m[g*2], m[g*2+1]
			if s < 0 || bare[s:e] != symbol {
				continue
			}
			if name := re.SubexpNames()[g]; name == "owner" {
				continue
			}
			out[strings.Count(bare[:s], "\n")] = true
			break
		}
	}
	return out
}

func around(all []string, from, to int) []string {
	if from < 0 {
		from = 0
	}
	if to > len(all) {
		to = len(all)
	}
	if from >= to {
		return nil
	}
	out := make([]string, 0, to-from)
	for _, l := range all[from:to] {
		out = append(out, strings.TrimRight(l, " \t\r"))
	}
	return out
}

// ruleAbove is the rule code nearest above the line, on the line itself or up to 60 lines up —
// a test's title names the rule it proves.
func ruleAbove(all []string, i int) string {
	for j := i; j >= 0 && j >= i-60; j-- {
		if m := anyRuleRE.FindString(all[j]); m != "" {
			return m
		}
	}
	return ""
}
