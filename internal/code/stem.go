// @anchors
//   code: STMEC
//   ref: CDGNC

package code

import (
	"sort"
	"strings"
)

// A file's code in STEM FORM is its unit's stem and its type's letters: `UCMFT` is
// useAdminCommand's stem UCM and the feature's FT. Every file of a unit shares the stem, and
// each unit has its own, so the code says whose file it is and which file of the unit. The
// name-and-type compression gave a unit with three words one letter each — useAdminCommand,
// useAdminConfig and useAwaitingCommands all UAC —, and the collision tiebreak the last
// letter, so the code no longer told the unit apart (reported from a project).

// nameLetter is a letter or digit of a name, where it stands and whether it begins a word.
type nameLetter struct {
	c       byte
	initial bool
	word    int
}

// lettersOfName are the name's letters and digits, upper-cased, each marked when it begins a
// word (camelCase, separators, a digit after a letter).
func lettersOfName(name string) []nameLetter {
	var out []nameLetter
	for wi, w := range tokenize(wordsOnly(asciiName(name))) {
		for i := 0; i < len(w); i++ {
			c := w[i]
			if !isLetter(c) && !isDigit(c) {
				continue
			}
			out = append(out, nameLetter{c: upper(c), initial: i == 0, word: wi})
		}
	}
	return out
}

// readFrom says whether the letters are read in order from the name, the first of them the
// name's first letter: `UCM` from useAdminCommand.
func readFrom(letters, name string) bool {
	ls := lettersOfName(name)
	if letters == "" || len(ls) == 0 || upper(letters[0]) != ls[0].c {
		return false
	}
	j := 1
	for i := 1; i < len(letters); i++ {
		c := upper(letters[i])
		for j < len(ls) && ls[j].c != c {
			j++
		}
		if j == len(ls) {
			return false
		}
		j++
	}
	return true
}

// readFromAWord says whether the letters are read in order from the name starting at the
// initial of one of its words: `HK` and `AH` from admin-hook, `F` from feature.
func readFromAWord(letters, name string) bool {
	ws := tokenize(wordsOnly(asciiName(name)))
	for i := range ws {
		if readFrom(letters, strings.Join(ws[i:], " ")) {
			return true
		}
	}
	return false
}

// InStemForm says whether a code is a stem read from the unit's name and one or two letters
// read from one of the file's types — its layer or kind, or the suffix its name carries after
// the unit's (`vr.test`): `UCMFT`, `UADCF`, `SISVR`. It does not say the stem is the unit's
// alone — that is what the fix reserves.
func InStemForm(c, unitName string, types ...string) bool {
	_, ok := StemOf(c, unitName, types...)
	return ok
}

// StemOf is the stem of a code in stem form for the unit and its types: ok false when the code
// is not in stem form.
func StemOf(c, unitName string, types ...string) (stem string, ok bool) {
	for k := 2; k >= 1; k-- {
		if k >= len(c) || !readFrom(c[:len(c)-k], unitName) {
			continue
		}
		for _, t := range types {
			if t != "" && readFromAWord(c[len(c)-k:], t) {
				return c[:len(c)-k], true
			}
		}
	}
	return "", false
}

// TypeLetters are the k letters a type gives a code: its last word's — the role, as `hook` of
// admin-hook —, initial first, then consonants (`feature` FT, `spec` SP, `test` TS).
func TypeLetters(typeName string, k int) string {
	ws := tokenize(wordsOnly(asciiName(typeName)))
	if len(ws) == 0 {
		return ""
	}
	return cut(string(lettersFrom(ws[len(ws)-1], k, true)), k)
}

// TypeLetterCandidates are the k letters the types give, in the order the fix tries them: each
// type in turn, its words from the last — the role — to the first. Two files of one unit and
// one layer (`X.test.tsx`, `X.vr.test.tsx`) are told apart by the suffix the second carries.
func TypeLetterCandidates(k int, types ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range types {
		ws := tokenize(wordsOnly(asciiName(t)))
		for i := len(ws) - 1; i >= 0; i-- {
			l := cut(string(lettersFrom(ws[i], k, true)), k)
			if len(l) == k && !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	return out
}

// StemCandidates are the stems of n letters a unit's name gives, in the order the fix tries
// them: read in order from the name, its first letter first; those with more word initials
// first — the letters a reader takes the name by —, then those with more letters from the
// later words — where names that begin alike differ (useAdminCommand UCM, useFeed UFD) —, then
// the earlier letters; a vowel inside a word only when the name has too few other letters.
func StemCandidates(name string, n int) []string {
	ls := lettersOfName(name)
	if n <= 0 || len(ls) < n {
		return nil
	}
	pick := func(vowels bool) []int {
		var idx []int
		for i := 1; i < len(ls); i++ {
			if vowels || ls[i].initial || !isVowel(ls[i].c) {
				idx = append(idx, i)
			}
		}
		return idx
	}
	pool := pick(false)
	if len(pool) < n-1 {
		pool = pick(true)
	}
	type cand struct {
		s        string
		initials int
		words    int
		pos      []int
	}
	var all []cand
	var rec func(start int, chosen []int)
	rec = func(start int, chosen []int) {
		if len(chosen) == n-1 {
			b := []byte{ls[0].c}
			in, words := 1, 0
			for _, i := range chosen {
				b = append(b, ls[i].c)
				words += ls[i].word
				if ls[i].initial {
					in++
				}
			}
			all = append(all, cand{s: string(b), initials: in, words: words, pos: append([]int{}, chosen...)})
			return
		}
		for k := start; k < len(pool); k++ {
			rec(k+1, append(chosen, pool[k]))
		}
	}
	rec(0, nil)
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].initials != all[j].initials {
			return all[i].initials > all[j].initials
		}
		if all[i].words != all[j].words {
			return all[i].words > all[j].words
		}
		for k := range all[i].pos {
			if all[i].pos[k] != all[j].pos[k] {
				return all[i].pos[k] < all[j].pos[k]
			}
		}
		return false
	})
	seen := map[string]bool{}
	var out []string
	for _, c := range all {
		if !seen[c.s] {
			seen[c.s] = true
			out = append(out, c.s)
		}
	}
	return out
}
