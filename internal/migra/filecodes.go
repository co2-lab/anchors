// @anchors
//   code: FLAPF
//   ref: FLCDS

package migra

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/scan"
)

// FORMAT 7 — every file has a code of its own, of five characters.
//
// A code always named a file: the spec carried its `code:`, and the code, the feature and
// the test only `ref:`d it — so a file could be named only through its unit, and a unit
// with more than one file could not name one of them. The dependency chain (`dep:` on the
// importer, `@used-by` on what it exports) needs every file to be addressable, so every
// governed file gets a `code:`, generated from its name and its type, beside the `ref:` it
// keeps. And the codes of four characters a project kept from before the default became
// five are widened, so every project that updates speaks the same length.
//
// The rewriting of the project is the command's (`anchors migrate`), which knows the disk
// and the map; this file holds the pure part: what a code becomes, what a file's code is,
// and where in a header the line goes.

// WidenedCode is the five-character code a four-character one becomes: the old code kept as
// the prefix, and one letter of the unit's name after it — `ARNA` of ArenaScreen becomes
// `ARNAS` —, so whoever knew the old code still reads it in the new one. The taken codes
// are never reused.
func WidenedCode(old, name string, taken map[string]bool) string {
	prev := code.Slots
	code.Slots = 5
	defer func() { code.Slots = prev }()
	return code.GenerateUniqueWithPrefix(name, old, taken)
}

// FileCodeName is what a file's code is generated from: its name without the artifact
// suffixes, and its type — the layer it belongs to, or its kind —, so the files of one unit
// (`ArenaScreen.tsx`, `ArenaScreen.feature`, `ArenaScreen.test.tsx`) get different codes.
func FileCodeName(f scan.File) string {
	b := path.Base(f.Path)
	for _, suf := range []string{".spec.md", ".feature", ".test", "_test", ".spec"} {
		if i := strings.Index(b, suf); i > 0 {
			b = b[:i]
		}
	}
	if i := strings.Index(b, "."); i > 0 {
		b = b[:i]
	}
	kind := f.Layer
	if kind == "" {
		kind = f.Kind
	}
	return b + " " + kind
}

// FileCode is a new five-character code for the file, unique among the taken ones.
func FileCode(f scan.File, taken map[string]bool) string {
	prev := code.Slots
	code.Slots = 5
	defer func() { code.Slots = prev }()
	return code.GenerateUnique(FileCodeName(f), taken)
}

// FileCodeFor is the file's own code as the project gives it: from its name and type, with its
// layer's module prefix, and — when its name is one the project calls generic (`handler`) —
// from its folders, climbing while their codes are taken (`code.GenericCandidates`). ok is
// false when every code it could take is taken: the code is then one in use, and is not to be
// written — a person chooses one.
func FileCodeFor(f scan.File, cfg *config.Config, taken map[string]bool) (c string, ok bool) {
	prev := code.Slots
	code.Slots = 5
	defer func() { code.Slots = prev }()
	prefix, generic := "", false
	if cfg != nil {
		if l, found := cfg.Layers[f.Layer]; found {
			prefix = l.CodePrefix
		}
		generic = cfg.DialectAt(f.Path).IsGenericBasename(cfg.UnitName(f.Path))
	}
	c = code.GenerateFromPathWithPrefix(f.Path, FileCodeName(f), prefix, generic, taken)
	return c, !taken[c]
}

// CanCarryCode says whether a file can be given a `code:` line: a text file whose comments
// the project declares (`dialect.comments`), or one of Anchors' own formats. A JSON, an image
// or a file of a type nobody declared would be broken by a comment.
func CanCarryCode(content []byte, cs *config.Comments) bool {
	return strings.IndexByte(string(content), 0) < 0 && cs != nil
}

// WithHeaderCode is the content with `code: <c>` written in its `@anchors` header — right
// below the opener, so nothing someone wrote moves —, or with a header carrying it at the
// top when the file has none (after a shebang, which stays first).
func WithHeaderCode(content, c string, cs *config.Comments) string {
	marker := cs.LineMarker()
	if marker == "" {
		return content
	}
	field := "code: " + c
	if block := scan.AnchorsHeader([]byte(content), cs); block != nil {
		at := strings.Index(content, string(block))
		nl := strings.Index(string(block), "\n")
		if at < 0 || nl < 0 {
			return content
		}
		opener := at + nl
		line := marker + "   " + field
		if cs.CloseFor(marker) != "" {
			line = "  " + field // a block comment: its fields are indented, with no marker
		}
		return content[:opener] + "\n" + line + content[opener:]
	}
	header := marker + " @anchors\n" + marker + "   " + field + "\n\n"
	if closer := cs.CloseFor(marker); closer != "" {
		header = marker + " @anchors\n  " + field + "\n" + strings.TrimSpace(closer) + "\n\n"
	}
	if strings.HasPrefix(content, "#!") {
		if i := strings.Index(content, "\n"); i >= 0 {
			return content[:i+1] + header + content[i+1:]
		}
	}
	return header + content
}

// AsRefWithOwnCode is the content with the header's `code: <unit>` turned into `ref: <unit>`
// and a code of its own above it: the file that carried its spec's code — a feature, a code
// file written before the code was the file's — keeps naming its unit, and gets an address.
func AsRefWithOwnCode(content, unit, own string, cs *config.Comments) string {
	block := scan.AnchorsHeader([]byte(content), cs)
	if block == nil {
		return content
	}
	b := string(block)
	re := regexp.MustCompile(`(?m)^(.*?)code:(\s*)` + regexp.QuoteMeta(unit) + `\b`)
	m := re.FindStringSubmatchIndex(b)
	if m == nil {
		return content
	}
	prefix := b[m[2]:m[3]]
	nb := b[:m[0]] + prefix + "code: " + own + "\n" + prefix + "ref: " + unit + b[m[1]:]
	at := strings.Index(content, b)
	return content[:at] + nb + content[at+len(b):]
}

// RenamesFile is where the migration records each code it renamed: outside the repository —
// the issues, the pull requests, the old commit messages — and in the contracts the project
// keeps with tools that are not its own (a testID an E2E runner selects by), the old code
// stays, and whoever meets it needs the way to the new one.
const RenamesFile = "anchors.renames.yaml"

var renameLineRE = regexp.MustCompile(`^\s+([A-Z0-9]+):\s*([A-Z0-9]+)\s*$`)

// Renames reads the project's renamed codes, old → current: a code renamed twice resolves
// to the last one. A missing or unreadable file is no rename.
func Renames(root string) map[string]string {
	b, err := os.ReadFile(filepath.Join(root, RenamesFile))
	if err != nil {
		return nil
	}
	next := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if m := renameLineRE.FindStringSubmatch(line); m != nil {
			next[m[1]] = m[2]
		}
	}
	out := map[string]string{}
	for old := range next {
		cur, seen := old, map[string]bool{}
		for {
			n, ok := next[cur]
			if !ok || seen[n] {
				break
			}
			seen[cur] = true
			cur = n
		}
		out[old] = cur
	}
	return out
}

var headerDateRE = regexp.MustCompile(`(updated_at:[ \t]*)\d{4}-\d{2}-\d{2}`)

// WithHeaderDate is the content with the `updated_at` of its `@anchors` header set to the
// day given — the date `anchors touch` writes on a file that changed —; a header without
// one, or no header, is left as it was.
func WithHeaderDate(content, day string, cs *config.Comments) string {
	block := scan.AnchorsHeader([]byte(content), cs)
	if block == nil {
		return content
	}
	b := string(block)
	nb := headerDateRE.ReplaceAllString(b, "${1}"+day)
	if nb == b {
		return content
	}
	at := strings.Index(content, b)
	return content[:at] + nb + content[at+len(b):]
}
