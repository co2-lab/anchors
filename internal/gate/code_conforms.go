// @anchors
//   code: CCGCA
//   ref: CDCNC

package gate

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/doct"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/migra"
	"github.com/co2-lab/anchors/internal/scan"
)

// code-conforms: are the file's codes the ones Anchors' rules give? `header-valid` asks that
// a code has the shape of one and that no other file holds it; a code written by hand passes
// both and still is not what the generator gives for the file, and a rule's or a scenario's
// code that leaves the grammar is read by no gate at all — `WDGTX-B1` is no rule, so no
// scenario is asked of it and no test proves it.
//
// It confronts three things: the header's own code against the generator, each sub-code
// whose prefix is a unit of the map against the grammar of a rule, a scenario and a revision,
// and, in a spec, each rule it defines against its own unit. `PlanCodeFixes` turns the same
// reading into the fixes `anchors code fix` writes.

// codeChosenRE is the waiver of a code chosen by hand, with its reason.
var codeChosenRE = regexp.MustCompile(`@code-chosen[^\S\n]*:[^\S\n]*\S`)

// codeChosenBareRE is the waiver written with no reason.
var codeChosenBareRE = regexp.MustCompile(`@code-chosen\b`)

// subCodeTokenRE is anything shaped like a rule's code, in any case: a prefix, a dash, letters,
// digits and a scenario's suffix. Whether it is one is read against the units of the map.
var subCodeTokenRE = regexp.MustCompile(`(?i)\b([a-z0-9]{2,8})-([a-z]{1,3})(\d{1,5})(#\d+)?\b`)

// subCodeRE is the grammar: a rule `CODE-B01`, a scenario of it `CODE-B01#02`, a revision
// `CODE-R0001`.
func subCodeRE() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Z0-9]` + config.CodeLengthPattern() + `-(?:[A-Z]{1,2}` + config.RuleNumber + `(?:#\d{2})?|R\d{4})$`)
}

// h1NameRE is a markdown title's name: what stands before ` — ` in `# CodeConforms — …`.
var h1NameRE = regexp.MustCompile(`(?m)^#[^\S\n]+(.+?)(?:[^\S\n]+[—–][^\S\n].*)?$`)

func checkCodeConforms(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if isBinary(content) {
		return Skip, i18n.T("gate.code_conforms.skip_binary")
	}
	// A file `anchors docs build` writes carries the codes of the specs it was built from, which
	// the gate judges at their source; the fix it would ask is forbidden in a generated file.
	if doct.IsGenerated([]byte(content)) {
		return Skip, i18n.T("gate.code_conforms.skip_generated")
	}
	// A change is charged for the codes it wrote. An incremental check hands the gate the
	// change's impact radius, and a file of the radius the change did not edit keeps the codes
	// it had: charging them barred a fix for 298 files it never touched. With the files that
	// changed known, only they are judged; `--all` names none, and judges every file.
	if cfg != nil && len(cfg.Alterados) > 0 && !actuallyChanged(n.ID, cfg.Alterados) {
		return Skip, i18n.T("gate.code_conforms.skip_not_changed")
	}
	var findings []string
	block := headerBlock(content, n, cfg)
	// What the change found is inherited: the file at the base the change is measured from.
	// Editing a file to swap a citation charged its own code, written long before, and one
	// project's four recodes became 92 files and five more codes to rename.
	before, inherited := contentAtBase(root, n.ID, cfg)
	beforeBlock := ""
	if inherited {
		beforeBlock = headerBlock(before, n, cfg)
	}
	if own, want, bare, bad := ownCodeOff(block, content, n, root, cfg); bad && !(inherited && headerCode(beforeBlock) == own) {
		want = freeCandidates(want, own, n, g, cfg)
		gives := "—"
		if len(want) > 0 {
			gives = "`" + strings.Join(want, "`, `") + "`"
		}
		if bare {
			findings = append(findings, i18n.T("gate.code_conforms.own_bare_waiver", own, gives))
		} else {
			findings = append(findings, i18n.T("gate.code_conforms.own_not_generated", own, gives))
		}
	}
	units, unit := unitsFor(block, n, g)
	had := map[string]int{}
	if inherited {
		for _, s := range malformedSubCodes(before, units) {
			had["sub\x00"+s.token]++
		}
	}
	for _, s := range malformedSubCodes(content, units) {
		if k := "sub\x00" + s.token; had[k] > 0 {
			had[k]--
			continue
		}
		findings = append(findings, i18n.T("gate.code_conforms.sub_malformed", s.token, strconv.Itoa(s.line), s.why))
	}
	if n.Kind == mapx.KindSpec && unit != "" {
		if inherited {
			for _, d := range foreignDefinitions(before, unit) {
				had["def\x00"+d.code]++
			}
		}
		for _, d := range foreignDefinitions(content, unit) {
			if k := "def\x00" + d.code; had[k] > 0 {
				had[k]--
				continue
			}
			findings = append(findings, i18n.T("gate.code_conforms.foreign_definition", d.code, strconv.Itoa(d.line), unit))
		}
	}
	if len(findings) == 0 {
		// A stem another unit's codes share is short of wrong: the code still conforms.
		if own := headerCode(block); own != "" && cfg.UniqueStem() && !(inherited && headerCode(beforeBlock) == own) {
			if others, stem := newStems(g, cfg).sharedBy(n, own); len(others) > 0 {
				suggest := "—"
				if c := newStems(g, cfg).freeCode(n, own, takenCodes(g)); c != "" {
					suggest = "`" + c + "`"
				}
				return Diverge, i18n.T("gate.code_conforms.stem_shared", own, stem, strings.Join(others, ", "), suggest)
			}
		}
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n")
}

// takenCodes are every code of the map: a unit's and a file's.
func takenCodes(g *mapx.Graph) map[string]bool {
	taken := map[string]bool{}
	if g == nil {
		return taken
	}
	for _, x := range g.Nodes {
		for _, c := range []string{x.Code, x.FileCode} {
			if c != "" {
				taken[c] = true
			}
		}
	}
	return taken
}

// contentAtBase is the file as it was at the base an incremental check measures the change
// from (`Config.ChangedBase`) — at its path, or a path git says it had —; not inherited with
// no base (`--all`), or a file new since it.
func contentAtBase(root, id string, cfg *config.Config) (string, bool) {
	if cfg == nil || cfg.ChangedBase == "" || root == "" {
		return "", false
	}
	for _, p := range append([]string{id}, gitmeta.PastPaths(root)[id]...) {
		if b, ok := gitmeta.AtCommit(root, cfg.ChangedBase, p); ok {
			return string(b), true
		}
	}
	return "", false
}

// headerBlock is the file's `@anchors` header, "" with none or no comments declared for it.
func headerBlock(content string, n mapx.Node, cfg *config.Config) string {
	if cs := cfg.CommentsFor(n.ID); cs != nil {
		if b := scan.AnchorsHeader([]byte(content), cs); b != nil {
			return string(b)
		}
	}
	return ""
}

// unitsFor are the units of the map with the file's own unit, and that unit: a spec's is the
// code its header owns.
func unitsFor(block string, n mapx.Node, g *mapx.Graph) (map[string]bool, string) {
	units := unitCodes(g)
	unit := n.Code
	if n.Kind == mapx.KindSpec {
		if own := headerCode(block); own != "" {
			unit = own
		}
	}
	if unit != "" {
		units[unit] = true
	}
	return units, unit
}

// ownCodeOff confronts the header's own code with the codes the generator gives for the
// file: bad when it is none of them and no `@code-chosen: <why>` waives it; want are the
// generated codes, bare says a waiver was written with no reason. A code of no declared
// shape is `header-valid`'s, and is not charged twice.
func ownCodeOff(block, content string, n mapx.Node, root string, cfg *config.Config) (own string, want []string, bare, bad bool) {
	m := headerOwnCodeRE().FindStringSubmatch(block)
	if m == nil || codeChosenRE.MatchString(block) {
		return "", nil, false, false
	}
	own = m[1]
	names := codeNames(n.ID, n, cfg)
	if strings.HasSuffix(n.ID, ".md") {
		if t := h1NameRE.FindStringSubmatch(stripHeader(content, block)); t != nil {
			names = append(names, strings.TrimSpace(strings.Trim(t[1], "`*")))
		}
	}
	prefix := layerPrefix(n, cfg)
	ok, want := code.Derivable(own, names, prefix, config.CodeLengths)
	if ok || genericCandidate(own, n.ID, prefix, cfg) {
		return own, nil, false, false
	}
	// The stem form: the unit's stem, read from its name, and the type's letters (`UCMFT`).
	if prefix == "" && code.InStemForm(own, stemName(n.ID, cfg), typesOf(n, cfg)...) {
		return own, nil, false, false
	}
	// A name too short to fill the code takes the letters of its folders (`code.FilledFromPath`):
	// that code is the generator's, and the one to offer before the X-padded one.
	if ok, filled := code.DerivableFromPath(own, names, n.ID, prefix); ok {
		return own, nil, false, false
	} else if len(filled) > 0 {
		want = append(filled, want...)
	}
	// The history is read only for a code the file's names now do not give: a renamed file
	// keeps the code it was born with, and asking git for every file would cost a process each.
	if root != "" {
		var past []string
		for _, p := range gitmeta.PastPaths(root)[n.ID] {
			past = append(past, codeNames(p, n, cfg)...)
		}
		if ok, _ := code.Derivable(own, past, prefix, config.CodeLengths); ok {
			return own, nil, false, false
		}
		for _, p := range gitmeta.PastPaths(root)[n.ID] {
			if genericCandidate(own, p, prefix, cfg) {
				return own, nil, false, false
			}
		}
	}
	return own, want, codeChosenBareRE.MatchString(block), true
}

// freeCandidates are the codes worth offering a file: not one another file of the map already
// carries, and, for a file of a unit that has a spec, not the unit's name — that code is the
// spec's. Each file of a unit was offered the unit's code, two of them took it, and the second
// header collided with the first (reported from a project).
func freeCandidates(want []string, own string, n mapx.Node, g *mapx.Graph, cfg *config.Config) []string {
	if g == nil {
		return want
	}
	taken := map[string]bool{}
	unitHasSpec := false
	for _, m := range g.Nodes {
		if m.ID == n.ID {
			continue
		}
		taken[m.FileCode] = true
		if m.Code != n.Code {
			taken[m.Code] = true
		}
		if m.Kind == mapx.KindSpec && n.Code != "" && m.Code == n.Code {
			unitHasSpec = true
		}
	}
	if n.Kind != mapx.KindSpec && unitHasSpec {
		taken[code.GenerateAt(cfg.UnitName(n.ID), layerPrefix(n, cfg), len(own))] = true
	}
	var out []string
	for _, w := range want {
		if !taken[w] {
			out = append(out, w)
		}
	}
	return out
}

// genericCandidate says the code is one the generator gives a file whose name is generic at
// that path — its parent folder's, or one climbing the folders above (`code.GenericCandidates`).
func genericCandidate(own, p, prefix string, cfg *config.Config) bool {
	if !cfg.DialectAt(p).IsGenericBasename(cfg.UnitName(p)) {
		return false
	}
	if d := path.Dir(p); d != "." && d != "/" {
		if c, ok := code.FilledFromPath(path.Base(d), d, prefix, len(own)); ok && c == own {
			return true
		}
	}
	for _, c := range code.GenericCandidates(p, prefix, len(own)) {
		if c == own {
			return true
		}
	}
	return false
}

// layerPrefix is the module prefix the file's layer declares (`code_prefix`), "" with none.
func layerPrefix(n mapx.Node, cfg *config.Config) string {
	if cfg != nil {
		if l, ok := cfg.Layers[n.Layer]; ok {
			return l.CodePrefix
		}
	}
	return ""
}

// typeOf is a file's type as its code reads it: its layer, or its kind.
func typeOf(n mapx.Node) string {
	if n.Layer != "" {
		return n.Layer
	}
	return string(n.Kind)
}

// stemName is the unit's name a file's stem is read from: the project's unit name, without
// the test or spec marker a layer the project did not declare leaves on it (`X_test`,
// `X.test`) — the name every file of the unit shares.
func stemName(id string, cfg *config.Config) string {
	name := cfg.UnitName(id)
	for _, suf := range []string{".test", "_test", ".spec"} {
		if i := strings.Index(name, suf); i > 0 {
			name = name[:i]
		}
	}
	if i := strings.Index(name, "."); i > 0 {
		name = name[:i]
	}
	return name
}

// typesOf are the types a file's code may read its letters from: its layer or kind, and the
// suffix its name carries after the unit's (`vr.test.tsx` of `X.vr.test.tsx`).
func typesOf(n mapx.Node, cfg *config.Config) []string {
	base := path.Base(n.ID)
	suffix := strings.TrimLeft(strings.TrimPrefix(base, stemName(n.ID, cfg)), ".-_")
	if suffix == base {
		suffix = ""
	}
	return []string{typeOf(n), suffix}
}

// unitKey names a file's unit for its stem: the folder and the unit's name, which every file
// of the unit shares.
func unitKey(id string, cfg *config.Config) string {
	return path.Dir(id) + "/" + stemName(id, cfg)
}

// stems reserves one stem per unit for the fix, unique among the units: a unit keeps the stem
// a file of it already holds in stem form, and a unit with none takes the first of its name's
// stems no other unit's code begins with and no unit took in this plan.
type stems struct {
	cfg     *config.Config
	held    map[string]map[string]bool // a stem → the units whose codes begin with it
	ofUnit  map[string]string          // a unit → its stem
	takenBy map[string]string          // a stem → the unit it was given in this plan
}

func newStems(g *mapx.Graph, cfg *config.Config) *stems {
	st := &stems{cfg: cfg, held: map[string]map[string]bool{}, ofUnit: map[string]string{}, takenBy: map[string]string{}}
	nodes := append([]mapx.Node{}, g.Nodes...)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	for _, x := range nodes {
		c := x.FileCode
		if c == "" {
			continue
		}
		key := unitKey(x.ID, cfg)
		for _, l := range []int{3, 4} {
			if len(c) > l {
				if st.held[c[:l]] == nil {
					st.held[c[:l]] = map[string]bool{}
				}
				st.held[c[:l]][key] = true
			}
		}
		if stem, ok := code.StemOf(c, stemName(x.ID, cfg), typesOf(x, cfg)...); ok {
			if _, has := st.ofUnit[key]; !has {
				st.ofUnit[key] = stem
				// The first unit to hold a stem keeps it: a later one sharing it is the one
				// `codes.unique_stem` asks to move.
				if _, kept := st.takenBy[stem]; !kept {
					st.takenBy[stem] = key
				}
			}
		}
	}
	return st
}

// stemOfCode is a code's stem: the stem it is read as from its unit's name, else its letters
// less the type's two. A code of four letters or fewer has no stem worth keeping one unit's.
func stemOfCode(x mapx.Node, c string, cfg *config.Config) string {
	if s, ok := code.StemOf(c, stemName(x.ID, cfg), typesOf(x, cfg)...); ok {
		return s
	}
	if len(c) < 5 {
		return ""
	}
	return c[:len(c)-2]
}

// keeperOf is the unit a shared stem stays with: the one that holds it in stem form, or, when
// none does, the first of its holders.
func (st *stems) keeperOf(stem string) string {
	if u, ok := st.takenBy[stem]; ok {
		return u
	}
	var us []string
	for u := range st.held[stem] {
		us = append(us, u)
	}
	sort.Strings(us)
	if len(us) == 0 {
		return ""
	}
	return us[0]
}

// sharedBy are the other units whose codes begin with the file's code's stem, when the stem is
// not the file's unit's to keep; nil when the stem is the unit's alone, or its to keep.
func (st *stems) sharedBy(x mapx.Node, c string) (others []string, stem string) {
	stem = stemOfCode(x, c, st.cfg)
	key := unitKey(x.ID, st.cfg)
	if stem == "" || len(st.held[stem]) < 2 || st.keeperOf(stem) == key {
		return nil, stem
	}
	for u := range st.held[stem] {
		if u != key {
			others = append(others, u)
		}
	}
	sort.Strings(others)
	return others, stem
}

// freeCode is the code the fix gives a file whose stem another unit keeps: its unit's stem is
// chosen again among those no other unit holds.
func (st *stems) freeCode(x mapx.Node, own string, taken map[string]bool) string {
	key := unitKey(x.ID, st.cfg)
	if s, ok := st.ofUnit[key]; ok && st.keeperOf(s) != key {
		delete(st.ofUnit, key)
		delete(st.takenBy, s)
	}
	free := map[string]bool{}
	for c := range taken {
		free[c] = c != own
	}
	return st.codeFor(x, len(own), free)
}

// codeFor is the stem-form code of a file of length n not among the taken codes, "" when its
// unit's name gives no free stem or its types no free letters. The unit's code comes first
// among the stems when it is read from the name: the files then begin as the unit's rules do.
func (st *stems) codeFor(x mapx.Node, n int, taken map[string]bool) string {
	key := unitKey(x.ID, st.cfg)
	name := stemName(x.ID, st.cfg)
	stem, ok := st.ofUnit[key]
	if !ok {
		cands := code.StemCandidates(name, n-2)
		if l := n - 2; len(x.Code) > l && code.InStemForm(x.Code[:l]+"X", name, "x") {
			cands = append([]string{x.Code[:l]}, cands...)
		}
		for _, s := range cands {
			if by, t := st.takenBy[s]; t && by != key {
				continue
			}
			other := false
			for u := range st.held[s] {
				if u != key {
					other = true
					break
				}
			}
			if other {
				continue
			}
			stem = s
			break
		}
		if stem == "" {
			return ""
		}
		st.ofUnit[key], st.takenBy[stem] = stem, key
	}
	for _, letters := range code.TypeLetterCandidates(n-len(stem), typesOf(x, st.cfg)...) {
		if c := stem + letters; !taken[c] {
			return c
		}
	}
	return ""
}

// codeNames are the names the generator is given for a file at a path: its name and type,
// as `check --fix` and `migrate` give a file its own code, the unit's name, as `new` and
// `code` give a unit its code, and the folder when the project says the file's name is a
// role in it (`dialect.generic_basenames`).
func codeNames(p string, n mapx.Node, cfg *config.Config) []string {
	unit := cfg.UnitName(p)
	names := []string{
		migra.FileCodeName(scan.File{Path: p, Layer: n.Layer, Kind: string(n.Kind)}),
		unit,
	}
	if cfg.DialectAt(p).IsGenericBasename(unit) {
		if d := path.Base(path.Dir(p)); d != "." && d != "/" {
			names = append(names, d)
		}
	}
	return names
}

// stripHeader is the content without its header block, so a title is read from the body.
func stripHeader(content, block string) string {
	if block == "" {
		return content
	}
	if i := strings.Index(content, block); i >= 0 {
		return content[i+len(block):]
	}
	return content
}

// unitCodes are the units of the map: the codes the specs own.
func unitCodes(g *mapx.Graph) map[string]bool {
	out := map[string]bool{}
	if g == nil {
		return out
	}
	for _, x := range g.Nodes {
		if x.Kind == mapx.KindSpec && x.Code != "" {
			out[x.Code] = true
		}
	}
	return out
}

// subCode is a token shaped like a rule's code whose prefix is a unit and that leaves the
// grammar: what of it leaves, and the code it stands for when that can be told (norm, "" when
// its number does not fit two digits).
type subCode struct {
	token, why, norm string
	line             int
}

// malformedSubCodes are the codes whose prefix is a unit of the map, in any case, and that
// leave the grammar: a gate reading rules and scenarios does not see them.
func malformedSubCodes(content string, units map[string]bool) []subCode {
	re := subCodeRE()
	var out []subCode
	for i, line := range strings.Split(content, "\n") {
		for _, m := range subCodeTokenRE.FindAllStringSubmatch(withoutLinkTargets(line), -1) {
			if !units[strings.ToUpper(m[1])] || re.MatchString(m[0]) {
				continue
			}
			out = append(out, subCode{token: m[0], why: shapeOf(m), norm: normalizeSubCode(m), line: i + 1})
		}
	}
	return out
}

// linkTargetRE are a markdown link's destination — `](target)` — and a reference definition's —
// `[label]: target` —: a URL, whose fragment is the slug markdown makes of a heading
// (`#wdgtx-b01--the-rule`), not a code anyone wrote.
var linkTargetRE = regexp.MustCompile(`\]\([^)\s]*\)|^\s*\[[^\]]+\]:\s*\S+`)

// withoutLinkTargets blanks a line's link destinations, keeping every other token where it is.
func withoutLinkTargets(line string) string {
	return linkTargetRE.ReplaceAllStringFunc(line, func(s string) string { return strings.Repeat(" ", len(s)) })
}

// revisionToken says a token is a revision's code: the letter R and four digits, no suffix.
func revisionToken(m []string) bool {
	return strings.EqualFold(m[2], "R") && m[4] == "" && len(m[3]) == 4
}

// shapeOf says what of a token leaves the grammar.
func shapeOf(m []string) string {
	var why []string
	if m[1] != strings.ToUpper(m[1]) {
		why = append(why, i18n.T("gate.code_conforms.why_prefix_case"))
	}
	if m[2] != strings.ToUpper(m[2]) || len(m[2]) > 2 {
		why = append(why, i18n.T("gate.code_conforms.why_letters"))
	}
	if !revisionToken(m) && !ruleNumberOK(m[3]) {
		why = append(why, i18n.T("gate.code_conforms.why_digits", m[3]))
	}
	if m[4] != "" && len(m[4]) != 3 {
		why = append(why, i18n.T("gate.code_conforms.why_suffix", m[4]))
	}
	return strings.Join(why, "; ")
}

// ruleNumberOK says a rule's number is written as the grammar asks: two digits up to 99,
// three from 100 (config.RuleNumber).
func ruleNumberOK(d string) bool {
	return len(d) == 2 || len(d) == 3 && d[0] != '0'
}

// normalizeSubCode is the code a malformed token stands for — the prefix and the letters in
// upper case, the number as the grammar writes it (two digits up to 99, three from 100) and
// the suffix in two digits —, "" when that cannot be told: three letters, or a number past
// 999, which only a free number of the spec can take.
func normalizeSubCode(m []string) string {
	if len(m[2]) > 2 {
		return ""
	}
	pad2 := func(d string) (string, bool) {
		v, err := strconv.Atoi(d)
		if err != nil || v > 99 {
			return "", false
		}
		return fmt.Sprintf("%02d", v), true
	}
	number := func(d string) (string, bool) {
		v, err := strconv.Atoi(d)
		if err != nil || v > 999 {
			return "", false
		}
		return fmt.Sprintf("%02d", v), true
	}
	head := strings.ToUpper(m[1]) + "-" + strings.ToUpper(m[2])
	if revisionToken(m) {
		return head + m[3]
	}
	num, ok := number(m[3])
	if !ok {
		return ""
	}
	out := head + num
	if m[4] != "" {
		sfx, ok := pad2(m[4][1:])
		if !ok {
			return ""
		}
		out += "#" + sfx
	}
	return out
}

// definition is a rule a spec defines, and its line.
type definition struct {
	code string
	line int
}

// foreignDefinitions are the rules a spec defines under another unit's code: a rule lives in
// its unit, and one defined elsewhere is charged to the wrong spec.
func foreignDefinitions(content, unit string) []definition {
	re := defineRuleCaptureRE()
	var out []definition
	for i, line := range strings.Split(content, "\n") {
		m := re.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[1], unit+"-") {
			continue
		}
		out = append(out, definition{code: m[1], line: i + 1})
	}
	return out
}

// CodeFix is a code that leaves Anchors' rules and the code that replaces it: an own code
// (Kind "own") renamed across the project as `recode` does, a sub-code (Kind "sub") rewritten
// where it is written, or, with New "", one no rule can fix (Why says what a person decides).
type CodeFix struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
	Line int    `json:"line"`
	Old  string `json:"old"`
	New  string `json:"new,omitempty"`
	Why  string `json:"why,omitempty"`
	// Unit says the own code is a unit's — a spec's —, so renaming it renames the unit.
	Unit bool `json:"unit,omitempty"`
}

// PlanCodeFixes reads every node of the map as `code-conforms` does and says the fix of each
// code that leaves the rules, ordered by kind, path and line.
//
// An own code is given the code the generator gives the file now, unique against every code
// of the map and every code this plan gives: a spec's from its unit's name, as `anchors new`
// gives it, another file's from its name and type, as `check --fix` does. A sub-code is given
// the code it stands for, unless that code is a rule the spec already defines while the token
// is defined too — then they are two rules, and renaming would merge them.
func PlanCodeFixes(root string, cfg *config.Config, g *mapx.Graph) []CodeFix {
	if g == nil {
		return nil
	}
	taken := map[string]bool{}
	holders := map[string][]string{} // own code → the files whose header holds it
	for _, x := range g.Nodes {
		for _, c := range []string{x.Code, x.FileCode} {
			if c != "" {
				taken[c] = true
			}
		}
		// A file holding its unit's code as its own is that case, not a code shared.
		if x.FileCode != "" && (x.Kind == mapx.KindSpec || x.FileCode != x.Code) {
			holders[x.FileCode] = append(holders[x.FileCode], x.ID)
		}
	}
	units := unitCodes(g)
	stemsOf := newStems(g, cfg)
	defined := map[string]bool{} // the well-formed rules the specs define
	tokenDefined := map[string]bool{}
	contents := map[string]string{}
	nodes := append([]mapx.Node{}, g.Nodes...)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	for _, n := range nodes {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil || isBinary(string(raw)) {
			continue
		}
		contents[n.ID] = string(raw)
		if n.Kind != mapx.KindSpec {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if m := defineRuleCaptureRE().FindStringSubmatch(line); m != nil {
				defined[m[1]] = true
			}
			if m := subCodeTokenRE.FindStringSubmatch(line); m != nil && definesAt(line, m[0]) {
				tokenDefined[m[0]] = true
			}
		}
	}
	var out []CodeFix
	for _, n := range nodes {
		content, ok := contents[n.ID]
		if !ok || doct.IsGenerated([]byte(content)) {
			continue
		}
		block := headerBlock(content, n, cfg)
		own, _, _, bad := ownCodeOff(block, content, n, root, cfg)
		// `codes.unique_stem`: a code whose stem another unit keeps is rewritten too.
		stemShared := false
		if !bad && cfg.UniqueStem() {
			if own = headerCode(block); own != "" && headerRefRE().MatchString(block) {
				others, _ := stemsOf.sharedBy(n, own)
				stemShared, bad = len(others) > 0, len(others) > 0
			}
		}
		if bad {
			// A file whose header refs no unit owns its code: it is the unit's, a spec's, a
			// flag's or a document's, and renaming it renames the unit.
			owner := !headerRefRE().MatchString(block)
			name := migra.FileCodeName(scan.File{Path: n.ID, Layer: n.Layer, Kind: string(n.Kind)})
			if owner {
				name = cfg.UnitName(n.ID)
			}
			free := map[string]bool{}
			for c := range taken {
				free[c] = c != own
			}
			// A generic name (`handler`) is a role in its folder: the folders tell the files
			// apart, climbing while the codes they give are taken (`code.GenericCandidates`).
			generic := cfg.DialectAt(n.ID).IsGenericBasename(cfg.UnitName(n.ID))
			nw := code.GenerateFromPathWithPrefix(n.ID, name, layerPrefix(n, cfg), generic, free)
			// A file of a unit takes the unit's stem and its type's letters, so every code says
			// whose file it is; the name-and-type compression stays for a generic name, a
			// layer with a prefix, and a unit with no free stem. The unit's own code — the
			// spec's, its rules' prefix — stays the one `anchors new` gives from the name.
			if !owner && !generic && layerPrefix(n, cfg) == "" {
				if stemShared {
					nw = stemsOf.freeCode(n, own, taken)
				} else if sc := stemsOf.codeFor(n, len(own), free); sc != "" {
					nw = sc
				}
			}
			fix := CodeFix{Kind: "own", Path: n.ID, Line: lineOf(content, "code:"), Old: own, Unit: owner}
			switch {
			case !owner && own == n.Code:
				// The unit's code, held as the file's own: renaming it renames the unit, which
				// is its spec's to do.
				fix.Why = i18n.T("gate.code_conforms.fix_unit_code")
			case len(holders[own]) > 1:
				// Which of the files keeps the code is a judgment no rule makes: the fix
				// leaves it to whoever knows the files.
				others := []string{}
				for _, h := range holders[own] {
					if h != n.ID {
						others = append(others, h)
					}
				}
				sort.Strings(others)
				fix.Why = i18n.T("gate.code_conforms.fix_shared", strings.Join(others, ", "))
			case taken[nw]:
				fix.Why = i18n.T("gate.code_conforms.fix_saturated")
			default:
				fix.New = nw
				taken[nw] = true
			}
			out = append(out, fix)
		}
		u, unit := unitsFor(block, n, g)
		for c := range units {
			u[c] = true
		}
		for _, s := range malformedSubCodes(content, u) {
			fix := CodeFix{Kind: "sub", Path: n.ID, Line: s.line, Old: s.token, New: s.norm}
			switch {
			case s.norm == "":
				fix.Why = i18n.T("gate.code_conforms.fix_no_number")
			case collides(s, defined, tokenDefined):
				fix.New, fix.Why = "", i18n.T("gate.code_conforms.fix_collides", s.norm)
			}
			out = append(out, fix)
		}
		if n.Kind == mapx.KindSpec && unit != "" {
			for _, d := range foreignDefinitions(content, unit) {
				out = append(out, CodeFix{Kind: "foreign", Path: n.ID, Line: d.line, Old: d.code,
					Why: i18n.T("gate.code_conforms.fix_foreign", unit)})
			}
		}
	}
	order := map[string]int{"own": 0, "sub": 1, "foreign": 2}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return order[out[i].Kind] < order[out[j].Kind]
		}
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// collides says renaming the token's rule to the code it stands for would merge two rules:
// the rule changes — not only a scenario's suffix —, the spec defines the token as a rule, and
// defines the code it stands for too.
func collides(s subCode, defined, tokenDefined map[string]bool) bool {
	normRule := strings.SplitN(s.norm, "#", 2)[0]
	tokenRule := strings.SplitN(s.token, "#", 2)[0]
	return normRule != tokenRule && defined[normRule] && tokenDefined[tokenRule]
}

// definesAt says the token stands where a spec defines a rule: at the start of a line, an
// item, a heading or a table's first cell.
func definesAt(line, token string) bool {
	rest := strings.TrimLeft(line, " \t#-*|`")
	return strings.HasPrefix(rest, token)
}

// lineOf is the 1-based line where s first appears, 0 when it does not.
func lineOf(content, s string) int {
	i := strings.Index(content, s)
	if i < 0 {
		return 0
	}
	return strings.Count(content[:i], "\n") + 1
}

// RewriteSubCodes writes, in content, the code each malformed token stands for, as fixes
// says (old token → new code); a token not in fixes is left as written. It returns the text
// and how many it rewrote.
func RewriteSubCodes(content string, fixes map[string]string) (string, int) {
	n := 0
	out := subCodeTokenRE.ReplaceAllStringFunc(content, func(t string) string {
		if nw, ok := fixes[t]; ok && nw != "" {
			n++
			return nw
		}
		return t
	})
	return out, n
}
