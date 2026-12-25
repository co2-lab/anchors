// @anchors
//   code: MNSCM
//   ref: RPSCR

package scan

import (
	"regexp"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// Mention is a place in a file that cites a unit or one of its rules, and must be looked at
// again when what it cites changes: a help article that tells what a rule does, a comment
// that repeats a decision of a spec (`@mentions:`, or `mentions:` in the header).
type Mention struct {
	Code string // the unit's code (`HELPX`) or a rule's (`HELPX-B02`)
	Line int    // 1-based, the flag's; 0 for the header's, which is about the whole file
	// Rev is the revision of the place the flag stands for: the paragraph it is in, or the
	// one right below a flag alone on its line — the lines that are only flags left out.
	// Empty for the header's: the whole file is the place, and its revision is the file's.
	Rev string
}

// mentionCodes is a code a mention may cite: a unit's, or a rule's.
func mentionCodes() string {
	return `[A-Z0-9]` + config.CodeLengthPattern() + `(?:-[A-Z]{1,2}` + config.RuleNumber + `)?`
}

func mentionsFlagRE() *regexp.Regexp {
	c := mentionCodes()
	return regexp.MustCompile(`@mentions:\s*(` + c + `(?:\s*,\s*` + c + `)*)`)
}

func headerMentionsRE() *regexp.Regexp {
	c := mentionCodes()
	return regexp.MustCompile(`(?m)` + config.HeaderLinePrefix + `mentions:\s*(` + c + `(?:\s*,\s*` + c + `)*)`)
}

// extractMentions reads the file's mentions: the header's `mentions:`, which is about the whole
// file, and each `@mentions:` flag, about its paragraph. A flag inside a fenced block of a
// Markdown file is an example, and cites nothing.
func extractMentions(rel string, content []byte, cs *config.Comments) []Mention {
	src := string(content)
	if !strings.Contains(src, "mentions:") {
		return nil
	}
	var out []Mention
	if m := headerMentionsRE().FindStringSubmatch(string(AnchorsHeader(content, cs))); m != nil {
		for _, c := range splitCodes(m[1]) {
			out = append(out, Mention{Code: c})
		}
	}
	lines := strings.Split(src, "\n")
	flagRE := mentionsFlagRE()
	header := headerLines(content, cs)
	md := strings.HasSuffix(strings.ToLower(rel), ".md") || strings.HasSuffix(strings.ToLower(rel), ".mdx")
	fenced := false
	for i, line := range lines {
		if md && isFence(line) {
			fenced = !fenced
			continue
		}
		if fenced || header[i] {
			continue
		}
		m := flagRE.FindStringSubmatchIndex(flagText(line, cs))
		if m == nil {
			continue
		}
		rev := mentionPlaceRev(lines, i, flagRE)
		for _, c := range splitCodes(line[m[2]:m[3]]) {
			out = append(out, Mention{Code: c, Line: i + 1, Rev: rev})
		}
	}
	return out
}

// isFence says whether a Markdown line opens or closes a fenced block.
func isFence(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

// headerLines are the lines of the `@anchors` header, by 0-based index: a header's
// `mentions:` is read as the header's, not as a flag.
func headerLines(content []byte, cs *config.Comments) map[int]bool {
	h := AnchorsHeader(content, cs)
	if len(h) == 0 {
		return nil
	}
	at := strings.Index(string(content), string(h))
	if at < 0 {
		return nil
	}
	first := strings.Count(string(content[:at]), "\n")
	out := map[int]bool{}
	for k := 0; k <= strings.Count(string(h), "\n"); k++ {
		out[first+k] = true
	}
	return out
}

// mentionPlaceRev is the revision of the place a flag at line i stands for: the paragraph —
// the run of non-blank lines — it is in or, when the line holds nothing but the flag and its
// paragraph nothing but flags, the paragraph below. The lines that hold only a flag are left
// out, so citing one more code beside it asks nothing of what was already cited.
func mentionPlaceRev(lines []string, i int, flagRE *regexp.Regexp) string {
	onlyFlag := func(l string) bool {
		if !flagRE.MatchString(l) {
			return false
		}
		return strings.TrimSpace(stripComment(stripMentionsFlag(l, flagRE))) == ""
	}
	start, end := i, i
	for start > 0 && strings.TrimSpace(lines[start-1]) != "" {
		start--
	}
	for end+1 < len(lines) && strings.TrimSpace(lines[end+1]) != "" {
		end++
	}
	var body []string
	for _, l := range lines[start : end+1] {
		if !onlyFlag(l) {
			body = append(body, l)
		}
	}
	if len(body) == 0 {
		k := end + 1
		for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
			k++
		}
		for ; k < len(lines) && strings.TrimSpace(lines[k]) != ""; k++ {
			if !onlyFlag(lines[k]) {
				body = append(body, lines[k])
			}
		}
	}
	for k := range body {
		body[k] = stripMentionsFlag(body[k], flagRE)
	}
	return shortHash([]byte(strings.Join(body, "\n")))
}

// stripMentionsFlag is the line without its `@mentions:` flag.
func stripMentionsFlag(l string, flagRE *regexp.Regexp) string {
	return flagRE.ReplaceAllString(l, "")
}

// stripComment is a line without the comment marks a flag stands in when the project declares
// no syntax for the file: `<!-- -->`, `//`, `#`, `/* */`.
func stripComment(l string) string {
	for _, m := range []string{"<!--", "-->", "/*", "*/", "//", "#", "--"} {
		l = strings.ReplaceAll(l, m, "")
	}
	return l
}

// WithoutMentions is a text without its `@mentions:` flags: a mention cites a rule to be
// looked at again, and implements, covers or proves nothing — whatever reads the codes a file
// names reads it without them.
func WithoutMentions(text string) string {
	if !strings.Contains(text, "@mentions:") {
		return text
	}
	return mentionsFlagRE().ReplaceAllString(text, "")
}
