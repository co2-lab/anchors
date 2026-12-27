// @anchors
//   code: NCGNA
//   ref: NCGNV

package gate

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// THE NAVIGATION CHAIN, flagged in the code and confronted with the screens' specs:
//
//	nav-annotated     every navigation call carries `@navigates:` (or `@no-nav:`), naming
//	                  the screen its route leads to
//	nav-matches-spec  the screen's Out table and its code's `@navigates:` name the same screens
//	nav-symmetric     A's Out leads to B exactly when B's In comes from A
//	nav-reachable     every screen is reachable from the app's entry routes
//
// Every navigation counts — `goBack`, `reset`, `popToTop` too: a back navigation names
// the screens it returns to. Anchors reads the calls with a pattern (the dialect's
// `navigation_call`, or the family's) and the screens by their specs' route and name.

// Screen is a screen of the app, as its spec declares it.
type Screen struct {
	Spec  string   // the spec's path
	Code  string   // the unit's code
	Codes []string // every code that names it: the unit's, and its files' own
	Name  string   // the spec's stem — `GoalEditScreen`
	Route string   // the route the spec declares — `GoalEdit`
	Layer string   // the spec's layer — what `navigation.entry_layers` names
	Out   []NavRow // where it leads (the Out table)
	In    []NavRow // where it comes from (the In table)
}

// NavRow is a row of a navigation table: the screen it names, and the rule of the row.
type NavRow struct {
	Name   string // as written: a screen's name or route
	Rule   string
	Action string // what the person does, as the table says it — a product flow's `when`
}

// navigationCallRE is the pattern of a navigation call: the project's `navigation_call`, or
// nil. No family gives it by itself — the core knows no syntax of a navigation; the
// family's example (config.FamilyNavigationCall) is offered by `init` and the doctor.
func navigationCallRE(d config.Dialect) *regexp.Regexp {
	if p := strings.TrimSpace(d.NavigationCall); p != "" {
		return d.Compile(p)
	}
	return nil
}

var (
	navInHeadingRE  = regexp.MustCompile(`(?i)^#{2,4}\s+(?:Entrada|Entry|In|Incoming|Origem|Origin)\b`)
	navOutHeadingRE = regexp.MustCompile(`(?i)^#{2,4}\s+(?:Sa[íi]da|Exit|Out|Outgoing|Destino|Destination)\b`)
	navToCols       = []string{"destino", "destination", "to", "target", "alvo"}
	navFromCols     = []string{"origem", "origin", "from", "source", "fonte"}
	navRuleCols     = []string{"regra", "rule", "regla"}
)

// navTables reads a screen spec's In and Out tables.
func navTables(content string) (in, out []NavRow) {
	var cur *[]NavRow
	var nameCols []string
	var header []string
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case navInHeadingRE.MatchString(t):
			cur, nameCols, header = &in, navFromCols, nil
			continue
		case navOutHeadingRE.MatchString(t):
			cur, nameCols, header = &out, navToCols, nil
			continue
		case strings.HasPrefix(t, "#"):
			cur = nil
			continue
		}
		if cur == nil || !strings.HasPrefix(t, "|") {
			continue
		}
		cells := cellsOf(t)
		if header == nil {
			for _, c := range cells {
				header = append(header, strings.ToLower(strings.TrimSpace(c)))
			}
			continue
		}
		if strings.Trim(strings.Join(cells, ""), ":- ") == "" {
			continue
		}
		row := map[string]string{}
		for i, c := range cells {
			if i < len(header) {
				row[header[i]] = strings.TrimSpace(c)
			}
		}
		name, _ := col(row, nameCols...)
		rule, _ := col(row, navRuleCols...)
		name = strings.Trim(name, "` *")
		if name == "" || blank(name) {
			continue
		}
		action, _ := col(row, "action", "ação", "acao", "acción", "accion", "trigger", "gatilho")
		*cur = append(*cur, NavRow{Name: name, Rule: strings.Trim(citedCodeRE.FindString(rule), "`"), Action: strings.TrimSpace(action)})
	}
	return in, out
}

// screenIndex is the app's screens, read once per map.
type screenIndex struct {
	g       *mapx.Graph
	screens []*Screen
	byName  map[string][]*Screen // by stem and by route, lower-cased; a name two apps share holds both
	byCode  map[string]*Screen
	bySpec  map[string]*Screen
}

var (
	screensMu    sync.Mutex
	screensCache = map[string]*screenIndex{}
)

// screensOf is the index of the app's screens: the specs whose layer is `screen`.
func screensOf(root string, g *mapx.Graph) *screenIndex {
	screensMu.Lock()
	defer screensMu.Unlock()
	if idx, ok := screensCache[root]; ok && idx.g == g {
		return idx
	}
	idx := &screenIndex{g: g, byName: map[string][]*Screen{}, byCode: map[string]*Screen{}, bySpec: map[string]*Screen{}}
	if g == nil {
		return idx
	}
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindSpec {
			continue
		}
		b, err := readFile(root, n.ID)
		if err != nil || !isScreen(n, string(b)) {
			continue
		}
		s := &Screen{Spec: n.ID, Code: n.Code, Name: strings.TrimSuffix(path.Base(n.ID), ".spec.md"), Route: declaredRoute(string(b)), Layer: layerOf(n, string(b))}
		s.In, s.Out = navTables(string(b))
		if s.Code != "" {
			s.Codes = append(s.Codes, s.Code)
		}
		for _, e := range g.Neighbors(n.ID).Out {
			if e.Type == mapx.EdgeSpecifies {
				if c := g.Node(e.To); c != nil && c.FileCode != "" {
					s.Codes = append(s.Codes, c.FileCode)
				}
			}
		}
		idx.screens = append(idx.screens, s)
		idx.bySpec[s.Spec] = s
		for _, c := range s.Codes {
			idx.byCode[c] = s
		}
		seen := map[string]bool{}
		for _, k := range []string{s.Name, strings.TrimSuffix(s.Name, "Screen"), s.Route} {
			if k = strings.ToLower(strings.Trim(k, "/")); k != "" && !seen[k] {
				seen[k] = true
				idx.byName[k] = append(idx.byName[k], s)
			}
		}
	}
	sort.Slice(idx.screens, func(i, j int) bool { return idx.screens[i].Spec < idx.screens[j].Spec })
	for _, ss := range idx.byName {
		sort.Slice(ss, func(i, j int) bool { return ss[i].Spec < ss[j].Spec })
	}
	screensCache[root] = idx
	return idx
}

// screenNamed is the screen a table cell or a route names, as read from the file at `from`:
// a screen's code names it alone; a name or a route that several screens share — two apps of
// one repository, each with its Profile — is the one nearest `from`, the screen sharing the
// longest folder with it (reported from a project: apps/shop and apps/shop-admin share 30 screen
// names, and every Out row of one app resolved to the other's).
func (idx *screenIndex) screenNamed(name, from string) *Screen {
	key := strings.Trim(name, "` ")
	if s := idx.byCode[key]; s != nil {
		return s
	}
	cands := idx.screensNamed(key)
	if len(cands) <= 1 || from == "" {
		if len(cands) == 0 {
			return nil
		}
		return cands[0]
	}
	best, bestDepth := cands[0], -1
	for _, c := range cands {
		if d := sharedDirs(c.Spec, from); d > bestDepth {
			best, bestDepth = c, d
		}
	}
	return best
}

// screensNamed are every screen a name or a route names, in the order of their specs.
func (idx *screenIndex) screensNamed(name string) []*Screen {
	return idx.byName[strings.ToLower(strings.Trim(strings.Trim(name, "` "), "/"))]
}

// sharedDirs is how many leading folders two paths share.
func sharedDirs(a, b string) int {
	da, db := strings.Split(path.Dir(a), "/"), strings.Split(path.Dir(b), "/")
	n := 0
	for n < len(da) && n < len(db) && da[n] == db[n] {
		n++
	}
	return n
}

// screenOfNode is the screen a code file belongs to: the screen whose spec specifies it.
func (idx *screenIndex) screenOfNode(id string) *Screen {
	if idx.g == nil {
		return nil
	}
	for _, e := range idx.g.Neighbors(id).In {
		if e.Type == mapx.EdgeSpecifies {
			if s := idx.bySpec[e.From]; s != nil {
				return s
			}
		}
	}
	return nil
}

// NavCall is a navigation call of a file, with the flag that answers it.
type NavCall struct {
	Line  int
	Route string // the destination the call names; empty for a back or a dynamic one
	Flag  *scan.Navigation
}

// navCallsOf are the navigation calls of a file, each with its flag (on its line, or alone
// on the line above).
func navCallsOf(content, rel string, d config.Dialect) []NavCall {
	re := navigationCallRE(d)
	if re == nil {
		return nil
	}
	route := re.SubexpIndex("route")
	flags := map[int]scan.Navigation{}
	for _, f := range scan.NavigatesIn([]byte(content), d.CommentsFor(rel)) {
		flags[f.Line] = f
	}
	var out []NavCall
	for i, code := range codeLines(content, rel, d) {
		if strings.TrimSpace(code) == "" {
			continue
		}
		m := re.FindStringSubmatch(code)
		if m == nil {
			continue
		}
		c := NavCall{Line: i + 1}
		if route >= 0 {
			c.Route = m[route]
		}
		if f, ok := flags[i+1]; ok {
			f := f
			c.Flag = &f
		}
		out = append(out, c)
	}
	return out
}

// checkNavAnnotated: does every navigation call carry its flag, naming the screen its
// route leads to?
func checkNavAnnotated(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if !chainUnit(n) {
		return Skip, i18n.T("gate.dep_chain.skip_not_code")
	}
	d := cfg.DialectAt(n.ID)
	if navigationCallRE(d) == nil {
		return Pending, i18n.T("gate.nav_chain.pending_no_pattern")
	}
	idx := screensOf(root, g)
	var gaps []string
	for _, c := range navCallsOf(content, n.ID, d) {
		if c.Flag == nil {
			gaps = append(gaps, i18n.T("gate.nav_chain.call_unflagged", c.Line, nonEmpty(c.Route)))
			continue
		}
		if c.Flag.Waiver != "" || c.Route == "" {
			continue
		}
		target := idx.screenNamed(c.Route, n.ID)
		if target == nil {
			continue // a route no screen spec declares: route-exists asks about it
		}
		if !anyIn(c.Flag.Codes, target.Codes) {
			gaps = append(gaps, i18n.T("gate.nav_chain.call_wrong_screen", c.Line, strings.Join(c.Flag.Codes, ", "), c.Route, target.Code))
		}
	}
	if len(gaps) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(gaps, "; ") + i18n.T("gate.nav_chain.guide")
}

func nonEmpty(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func anyIn(xs, ys []string) bool {
	for _, x := range xs {
		if contains(ys, x) {
			return true
		}
	}
	return false
}

// flaggedTargets are the screens the `@navigates:` flags of a screen's code name — its own
// files and the components they render (screenFiles). In a file reached by an import that
// names its symbols, only the flags inside those symbols' declarations count: a screen that
// imports a hook from the app's router does not lead where every route does (reported from
// a project: 26 screens importing `useMe` from the router and `initials` from the menu each
// "navigated" to every menu item).
func flaggedTargets(s *Screen, root string, idx *screenIndex, cfg *config.Config) map[string]bool {
	out := map[string]bool{}
	if idx.g == nil {
		return out
	}
	for _, r := range screenFiles(s, root, idx, cfg) {
		b, err := readFile(root, r.file)
		if err != nil {
			continue
		}
		keep := declaredSpans(string(b), r.file, cfg, r.syms)
		for _, fl := range scan.NavigatesIn(b, cfg.CommentsFor(r.file)) {
			if fl.Dormant != "" {
				continue // a call kept for a feature not turned on: no edge yet
			}
			if keep != nil && !keep(fl.Line) {
				continue
			}
			for _, c := range fl.Codes {
				if t := idx.byCode[c]; t != nil {
					out[t.Spec] = true
				}
			}
		}
	}
	return out
}

// reached is a file a screen's code reaches, and the symbols the imports that reach it name:
// nil when it counts whole — a file the spec specifies, a default-less import of the whole
// module, a dependency no import statement names.
type reached struct {
	file string
	syms map[string]bool
}

// screenFiles are the code files a screen navigates from: the files its spec specifies, and
// every file they reach along the `@dep:` chain — a card, a header, a gate overlay, and the
// components those render —, stopping at a file another screen specifies: a navigation call
// in a component counts for every screen that renders it (reported from a project: a card's flags
// were nobody's, and the screen it alone led to was unreachable). A file reached by imports
// that name their symbols carries those symbols, and is followed on only through the imports
// those symbols' declarations use.
func screenFiles(s *Screen, root string, idx *screenIndex, cfg *config.Config) []reached {
	at := map[string]int{}
	var out []reached
	var queue []string
	for _, e := range idx.g.Neighbors(s.Spec).Out {
		if e.Type == mapx.EdgeSpecifies {
			if _, ok := at[e.To]; !ok {
				at[e.To] = len(out)
				out = append(out, reached{file: e.To})
				queue = append(queue, e.To)
			}
		}
	}
	// grow merges what a new import brings into a file already reached; it says whether the
	// file now counts for more.
	grow := func(r *reached, syms map[string]bool) bool {
		if r.syms == nil {
			return false
		}
		if syms == nil {
			r.syms = nil
			return true
		}
		more := false
		for k := range syms {
			if !r.syms[k] {
				r.syms[k] = true
				more = true
			}
		}
		return more
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		from := out[at[cur]]
		content, _ := readFile(root, cur)
		d := cfg.DialectAt(cur)
		used := usedText(string(content), cur, cfg, from.syms)
		byTarget := map[string][]RealImport{}
		for _, imp := range ImportsOf(string(content), cur, d, idx.g) {
			if imp.Target != "" {
				byTarget[imp.Target] = append(byTarget[imp.Target], imp)
			}
		}
		for _, e := range idx.g.Neighbors(cur).Out {
			if e.Type != mapx.EdgeDependsOn {
				continue
			}
			n := idx.g.Node(e.To)
			if n == nil || n.Kind != mapx.KindCode {
				continue
			}
			if other := idx.screenOfNode(e.To); other != nil && other != s {
				continue
			}
			syms, follow := importedSymbols(byTarget[e.To], used)
			if !follow {
				continue
			}
			if k, ok := at[e.To]; ok {
				if grow(&out[k], syms) {
					queue = append(queue, e.To)
				}
				continue
			}
			at[e.To] = len(out)
			out = append(out, reached{file: e.To, syms: syms})
			queue = append(queue, e.To)
		}
	}
	return out
}

// importedSymbols are the symbols the imports of one file bring, nil when one brings the whole
// module or no import statement names the dependency; and whether the dependency is followed
// at all: with `used` — the text of the declarations the importer counts by — an import is
// followed only when one of its symbols appears there.
func importedSymbols(imps []RealImport, used *regexp.Regexp) (map[string]bool, bool) {
	if len(imps) == 0 {
		return nil, true
	}
	syms := map[string]bool{}
	follow := used == nil
	whole := false
	for _, imp := range imps {
		if len(imp.Symbols) == 0 {
			whole = true
			follow = true
			continue
		}
		for _, sym := range imp.Symbols {
			syms[sym] = true
		}
		if used != nil && used.MatchString(strings.Join(imp.Symbols, " ")) {
			follow = true
		}
	}
	if whole {
		return nil, follow
	}
	return syms, follow
}

// usedText is a matcher of the words the declarations of the symbols use, so an import is
// followed only when they name one of its symbols; nil when the file counts whole.
func usedText(content, rel string, cfg *config.Config, syms map[string]bool) *regexp.Regexp {
	if syms == nil {
		return nil
	}
	keep := declaredSpans(content, rel, cfg, syms)
	if keep == nil {
		return nil
	}
	words := map[string]bool{}
	wordRE := regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$]*`)
	for i, l := range strings.Split(content, "\n") {
		if keep(i + 1) {
			for _, w := range wordRE.FindAllString(l, -1) {
				words[w] = true
			}
		}
	}
	list := make([]string, 0, len(words))
	for w := range words {
		list = append(list, regexp.QuoteMeta(w))
	}
	if len(list) == 0 {
		return regexp.MustCompile(`$^`)
	}
	sort.Strings(list)
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9_$])(?:` + strings.Join(list, "|") + `)(?:$|[^A-Za-z0-9_$])`)
}

// declaredSpans says whether a line (1-based) stands in the declaration of one of the
// symbols: from the line it starts to the line before the next declaration of the file.
// nil when the file counts whole — no symbols, or none of them declared where the dialect
// reads declarations.
func declaredSpans(content, rel string, cfg *config.Config, syms map[string]bool) func(int) bool {
	if syms == nil {
		return nil
	}
	d := cfg.DialectAt(rel)
	code := blankComments(content, rel, d)
	type decl struct {
		line int
		name string
	}
	var decls []decl
	for _, m := range d.Declarations.FindAll(code, rel) {
		name := m.Groups["name"].Value
		if m.Has("default") {
			name = "default"
		}
		decls = append(decls, decl{config.LineOf(code, m.Region), name})
	}
	// With no `declarations`, the dialect's `definition` — the names the code defines, at
	// the top of the file — tells the declarations apart as well.
	if len(decls) == 0 && d.Definition != "" {
		if re := d.Compile(d.Definition); re != nil {
			for _, m := range re.FindAllStringSubmatchIndex(code, -1) {
				name := ""
				for g := 2; g+1 < len(m); g += 2 {
					if m[g] >= 0 {
						name = code[m[g]:m[g+1]]
						break
					}
				}
				// Only a definition at the top of the file starts a declaration: a `const`
				// inside a function body is part of it.
				if st := m[0]; st < len(code) && (code[st] == ' ' || code[st] == '\t') {
					continue
				}
				line := config.LineOf(code, m[0])
				if strings.Contains(code[m[0]:m[1]], "default") {
					decls = append(decls, decl{line, "default"})
				}
				if name != "" {
					decls = append(decls, decl{line, name})
				}
			}
		}
	}
	sort.SliceStable(decls, func(i, j int) bool { return decls[i].line < decls[j].line })
	type span struct{ from, to int }
	var spans []span
	for i, dc := range decls {
		if !syms[dc.name] {
			continue
		}
		to := 1 << 30
		for _, nx := range decls[i+1:] {
			if nx.line > dc.line {
				to = nx.line - 1
				break
			}
		}
		spans = append(spans, span{dc.line, to})
	}
	if len(spans) == 0 {
		return nil
	}
	return func(line int) bool {
		for _, sp := range spans {
			if line >= sp.from && line <= sp.to {
				return true
			}
		}
		return false
	}
}

// screenSpec reads a screen spec node into its screen, or nil when the node is no screen.
func screenSpec(n mapx.Node, root string, g *mapx.Graph) (*Screen, *screenIndex) {
	if n.Kind != mapx.KindSpec {
		return nil, nil
	}
	idx := screensOf(root, g)
	return idx.bySpec[n.ID], idx
}

// checkNavMatchesSpec: do the screen's Out table and its code's flags name the same screens?
func checkNavMatchesSpec(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	s, idx := screenSpec(n, root, g)
	if s == nil {
		return Skip, i18n.T("gate.nav_chain.skip_not_screen")
	}
	flagged := flaggedTargets(s, root, idx, cfg)
	declared := map[string]bool{}
	var gaps []string
	for _, r := range s.Out {
		t := idx.screenNamed(r.Name, s.Spec)
		if t == nil {
			gaps = append(gaps, i18n.T("gate.nav_chain.out_unknown", r.Name))
			continue
		}
		declared[t.Spec] = true
		if !flagged[t.Spec] {
			gaps = append(gaps, i18n.T("gate.nav_chain.out_unflagged", t.Name, t.Code))
		}
	}
	for spec := range flagged {
		if !declared[spec] {
			t := idx.bySpec[spec]
			gaps = append(gaps, i18n.T("gate.nav_chain.flag_undeclared", t.Name, t.Code))
		}
	}
	if len(gaps) == 0 {
		return Pass, ""
	}
	sort.Strings(gaps)
	return Fail, strings.Join(gaps, "; ") + i18n.T("gate.nav_chain.guide")
}

// checkNavSymmetric: does every Out of the screen meet an In of its destination, and every
// In meet an Out of its origin?
func checkNavSymmetric(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	s, idx := screenSpec(n, root, g)
	if s == nil {
		return Skip, i18n.T("gate.nav_chain.skip_not_screen")
	}
	names := func(of *Screen, rows []NavRow) map[string]bool {
		out := map[string]bool{}
		for _, r := range rows {
			if t := idx.screenNamed(r.Name, of.Spec); t != nil {
				out[t.Spec] = true
			}
		}
		return out
	}
	var gaps []string
	for _, r := range s.Out {
		t := idx.screenNamed(r.Name, s.Spec)
		if t != nil && t.Spec != s.Spec && !names(t, t.In)[s.Spec] {
			gaps = append(gaps, i18n.T("gate.nav_chain.out_without_in", t.Name, s.Name))
		}
	}
	for _, r := range s.In {
		o := idx.screenNamed(r.Name, s.Spec)
		if o != nil && o.Spec != s.Spec && !names(o, o.Out)[s.Spec] {
			gaps = append(gaps, i18n.T("gate.nav_chain.in_without_out", o.Name, s.Name))
		}
	}
	if len(gaps) == 0 {
		return Pass, ""
	}
	sort.Strings(gaps)
	return Fail, strings.Join(gaps, "; ") + i18n.T("gate.nav_chain.guide")
}

// NavEdges are the app's navigation, screen to screen: the Out tables and the code's flags.
func NavEdges(root string, g *mapx.Graph, cfg *config.Config) map[string]map[string]bool {
	idx := screensOf(root, g)
	out := map[string]map[string]bool{}
	add := func(from, to string) {
		if out[from] == nil {
			out[from] = map[string]bool{}
		}
		out[from][to] = true
	}
	for _, s := range idx.screens {
		for _, r := range s.Out {
			if t := idx.screenNamed(r.Name, s.Spec); t != nil {
				add(s.Spec, t.Spec)
			}
		}
		for t := range flaggedTargets(s, root, idx, cfg) {
			add(s.Spec, t)
		}
	}
	for from, tos := range ruledFlags(root, idx, cfg) {
		for t := range tos {
			add(from, t)
		}
	}
	return out
}

// ruledEdges is ruledFlags of one map, read once: every flow and every gate walks the same.
type ruledEdges struct {
	g     *mapx.Graph
	edges map[string]map[string]bool
}

var (
	ruledMu    sync.Mutex
	ruledCache = map[string]ruledEdges{}
)

// ruledFlags are the navigation flags of code no screen specifies — a route wrapper, a
// navigator — that name the rule they realize (`@navigates: CODE [UNIT-B04]`): the move
// is the screen's whose rule it is. A flag with no rule there is nobody's: which screen it
// leaves from is not said (reported from a project: a route file rendered the screens and
// held their navigation, and none of it counted).
func ruledFlags(root string, idx *screenIndex, cfg *config.Config) map[string]map[string]bool {
	ruledMu.Lock()
	defer ruledMu.Unlock()
	if r, ok := ruledCache[root]; ok && r.g == idx.g {
		return r.edges
	}
	out := map[string]map[string]bool{}
	if idx.g == nil {
		return out
	}
	defer func() { ruledCache[root] = ruledEdges{idx.g, out} }()
	owned := map[string]bool{}
	for _, s := range idx.screens {
		for _, e := range idx.g.Neighbors(s.Spec).Out {
			if e.Type == mapx.EdgeSpecifies {
				owned[e.To] = true
			}
		}
	}
	for _, n := range idx.g.Nodes {
		if n.Kind != mapx.KindCode || owned[n.ID] {
			continue
		}
		b, err := readFile(root, n.ID)
		if err != nil || !bytes.Contains(b, []byte("@navigates:")) {
			continue
		}
		for _, fl := range scan.NavigatesIn(b, cfg.CommentsFor(n.ID)) {
			if fl.Dormant != "" || fl.Rule == "" {
				continue
			}
			unit, _, _ := strings.Cut(fl.Rule, "-")
			from := idx.byCode[unit]
			if from == nil {
				continue
			}
			for _, c := range fl.Codes {
				if t := idx.byCode[c]; t != nil {
					if out[from.Spec] == nil {
						out[from.Spec] = map[string]bool{}
					}
					out[from.Spec][t.Spec] = true
				}
			}
		}
	}
	return out
}

// reachable is the screens reachable from the entry routes, computed once per map: walking
// the navigation for each screen read every screen's spec and code again — on a project, 727 times,
// four and a half minutes of a check.
type reachable struct {
	g     *mapx.Graph
	entry string
	seen  map[string]bool
}

var (
	reachableMu    sync.Mutex
	reachableCache = map[string]*reachable{}
)

func reachableScreens(root string, g *mapx.Graph, idx *screenIndex, entries, entryLayers []string, cfg *config.Config) map[string]bool {
	reachableMu.Lock()
	defer reachableMu.Unlock()
	key := strings.Join(entries, "\x00") + "\x01" + strings.Join(entryLayers, "\x00")
	if r, ok := reachableCache[root]; ok && r.g == g && r.entry == key {
		return r.seen
	}
	edges := NavEdges(root, g, cfg)
	seen := map[string]bool{}
	var queue []string
	// An entry route is the project's, read from no file: every screen it names is an entry
	// — each app of a repository enters at its own.
	for _, e := range entries {
		for _, t := range idx.screensNamed(e) {
			if !seen[t.Spec] {
				seen[t.Spec] = true
				queue = append(queue, t.Spec)
			}
		}
	}
	// A screen of an entry layer is entered by its address — a site's page, by its URL.
	for _, s := range idx.screens {
		if slices.Contains(entryLayers, s.Layer) && !seen[s.Spec] {
			seen[s.Spec] = true
			queue = append(queue, s.Spec)
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for next := range edges[cur] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	reachableCache[root] = &reachable{g: g, entry: key, seen: seen}
	return seen
}

// checkNavReachable: is the screen reachable from the app's entry routes?
func checkNavReachable(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	s, idx := screenSpec(n, root, g)
	if s == nil {
		return Skip, i18n.T("gate.nav_chain.skip_not_screen")
	}
	if cfg == nil || cfg.Navigation == nil || len(cfg.Navigation.Entry)+len(cfg.Navigation.EntryLayers) == 0 {
		return Pending, i18n.T("gate.nav_chain.pending_no_entry")
	}
	if reachableScreens(root, g, idx, cfg.Navigation.Entry, cfg.Navigation.EntryLayers, cfg)[s.Spec] {
		return Pass, ""
	}
	return Fail, i18n.T("gate.nav_chain.unreachable", s.Name, strings.Join(cfg.Navigation.Entry, ", ")) + i18n.T("gate.nav_chain.guide")
}

// fixNavFlags writes the `@navigates:` of each unflagged navigation call whose route
// resolves to a single screen — a back navigation and a dynamic route are the author's.
func fixNavFlags(content string, n mapx.Node, root string, g *mapx.Graph) (string, bool, string) {
	if !chainUnit(n) || g == nil {
		return content, false, ""
	}
	d := fixConfig.DialectAt(n.ID)
	idx := screensOf(root, g)
	lines := strings.Split(content, "\n")
	cs := d.CommentsFor(n.ID)
	marker := cs.LineMarker()
	if marker == "" {
		return content, false, "" // no comment to write the flag in
	}
	var done []string
	for _, c := range navCallsOf(content, n.ID, d) {
		if c.Flag != nil || c.Route == "" {
			continue
		}
		t := idx.screenNamed(c.Route, n.ID)
		if t == nil || t.Code == "" {
			continue
		}
		l := lines[c.Line-1]
		if !cs.TakesLineComment(cs.CutLine(l)) {
			// A line whose end takes no line comment — the syntax's `no_line_after`: after
			// a JSX tag the line is text the app renders, and a `// @navigates:` there shows on
			// screen (reported from a project). The flag goes in the syntax's first block comment
			// right after the call, inside its expression; a call whose end is not found, or a
			// syntax with no block comment, is left to the author.
			at := navCallEnd(l, navigationCallRE(d))
			if at < 0 || len(cs.Block) == 0 {
				continue
			}
			b := plainBlock(cs)
			lines[c.Line-1] = l[:at] + " " + b.Open + " @navigates: " + t.Code + " " + b.Close + l[at:]
		} else {
			lines[c.Line-1] = strings.TrimRight(l, " \t") + " " + marker + " @navigates: " + t.Code + cs.CloseFor(marker)
		}
		done = append(done, fmt.Sprintf("%d %s", c.Line, t.Code))
	}
	if len(done) == 0 {
		return content, false, ""
	}
	return strings.Join(lines, "\n"), true, i18n.T("gate.fix.nav_written", strings.Join(done, ", "))
}

// plainBlock is the block comment written inside an expression: the syntax's last block —
// the ts example lists JSX's `{/* */}` first and the plain `/* */` after it.
func plainBlock(cs *config.Comments) config.Delims {
	return cs.Block[len(cs.Block)-1]
}

// navCallEnd is the index right after the closing parenthesis of the navigation call on a
// line, or -1: from the call's match, the parentheses are counted outside the strings.
func navCallEnd(line string, re *regexp.Regexp) int {
	if re == nil {
		return -1
	}
	m := re.FindStringIndex(line)
	if m == nil {
		return -1
	}
	open := strings.IndexByte(line[m[0]:], '(')
	if open < 0 {
		return -1
	}
	depth := 0
	var quote byte
	for i := m[0] + open; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"', '`':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}
