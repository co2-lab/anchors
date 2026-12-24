// @anchors
//   code: FLPSC
//   ref: FLPSS

// Package fileops reads and writes a project's files with a hash in between: a write names
// the content it was made against, and one made against content someone else changed since is
// refused or rebased, never laid over it. It is what the `read`, `write` and `edit` tools run.
//
// A hash is a token the read gave back: the whole file's (`<hex>`), or a range of lines'
// (`L<from>-<to>:<hex>`). It carries what it covers, so no state is kept between a read and
// an edit: an edit with no token from a read has none to give.
package fileops

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultMaxWrite caps the bytes one call writes, when anchors.yaml says none.
const DefaultMaxWrite = 1 << 20

// Refusal is a call refused before anything is written.
type Refusal struct{ Reason string }

func (r Refusal) Error() string { return r.Reason }

func refuse(format string, a ...any) error { return Refusal{fmt.Sprintf(format, a...)} }

// Resolve gives the path relative to the root, from one relative to it or absolute inside it.
// A path that leaves the root — by `..`, by being absolute elsewhere, by a link — is refused:
// the path a permission rule checked is the path written.
func Resolve(root, p string) (rel, abs string, err error) {
	if strings.TrimSpace(p) == "" {
		return "", "", refuse("no path given")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", err
	}
	realRoot, _ = filepath.Abs(realRoot)
	if filepath.IsAbs(p) {
		absP := filepath.Clean(p)
		r, err := filepath.Rel(root, absP)
		if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			if r2, err2 := filepath.Rel(realRoot, absP); err2 == nil && r2 != ".." && !strings.HasPrefix(r2, ".."+string(filepath.Separator)) {
				r = r2
			} else {
				return "", "", refuse("%s is outside the project root", p)
			}
		}
		p = r
	}
	clean := filepath.Clean(filepath.FromSlash(p))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", refuse("%s is outside the project root", p)
	}
	abs = filepath.Join(realRoot, clean)
	// The longest part of the path that exists, with its links followed, must stay inside.
	probe := abs
	for {
		if _, err := os.Lstat(probe); err == nil {
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	real, err := filepath.EvalSymlinks(probe)
	if err != nil {
		return "", "", err
	}
	if r, err := filepath.Rel(realRoot, real); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", "", refuse("%s leads outside the project root through a link", p)
	}
	if real != probe { // a link inside the root: the file written is where it leads
		tail, _ := filepath.Rel(probe, abs)
		abs = filepath.Join(real, tail)
	}
	rel, _ = filepath.Rel(realRoot, abs)
	return filepath.ToSlash(rel), abs, nil
}

func hashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])[:16]
}

// Hash is the token of the whole content.
func Hash(b []byte) string { return hashBytes(b) }

// lines splits content into its lines, each without its newline.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// RangeHash is the token of the lines from..to (1-based, inclusive) of the content.
func RangeHash(content string, from, to int) string {
	ls := lines(content)
	if from < 1 {
		from = 1
	}
	if to > len(ls) {
		to = len(ls)
	}
	var part string
	if from <= to {
		part = strings.Join(ls[from-1:to], "\n")
	}
	return fmt.Sprintf("L%d-%d:%s", from, to, hashBytes([]byte(part)))
}

// token is a parsed hash: the whole file's, or a range's.
type token struct {
	whole    bool
	from, to int
	hex      string
}

func parseToken(t string) (token, error) {
	t = strings.TrimSpace(t)
	if !strings.HasPrefix(t, "L") {
		if len(t) != 16 {
			return token{}, refuse("%q is not a hash a read gave", t)
		}
		return token{whole: true, hex: t}, nil
	}
	head, hx, ok := strings.Cut(t[1:], ":")
	a, b, ok2 := strings.Cut(head, "-")
	from, e1 := strconv.Atoi(a)
	to, e2 := strconv.Atoi(b)
	if !ok || !ok2 || e1 != nil || e2 != nil || len(hx) != 16 {
		return token{}, refuse("%q is not a hash a read gave", t)
	}
	return token{from: from, to: to, hex: hx}, nil
}

// holds says whether the token still matches the content.
func (k token) holds(content []byte) bool {
	if k.whole {
		return hashBytes(content) == k.hex
	}
	return RangeHash(string(content), k.from, k.to) == fmt.Sprintf("L%d-%d:%s", k.from, k.to, k.hex)
}

// ReadResult is what a read gives back.
type ReadResult struct {
	Path       string `json:"path"`
	Kind       string `json:"kind"` // text, image, notebook
	Hash       string `json:"hash"`
	From       int    `json:"from,omitempty"`
	To         int    `json:"to,omitempty"`
	RangeHash  string `json:"range_hash,omitempty"`
	LinesTotal int    `json:"lines_total"`
	Text       string `json:"-"`
	Mime       string `json:"-"`
	Data       []byte `json:"-"`
}

var imageMime = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp"}

// Read reads the file, or the lines offset..offset+limit-1 of it (offset 1-based; 0 is from the
// start, limit 0 is to the end). An image comes whole; a notebook as its cells.
func Read(root, file string, offset, limit int) (ReadResult, error) {
	rel, abs, err := Resolve(root, file)
	if err != nil {
		return ReadResult{}, err
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ReadResult{}, refuse("%s does not exist", rel)
		}
		return ReadResult{}, err
	}
	r := ReadResult{Path: rel, Kind: "text", Hash: hashBytes(b)}
	ext := strings.ToLower(filepath.Ext(rel))
	if m, ok := imageMime[ext]; ok {
		r.Kind, r.Mime, r.Data = "image", m, b
		return r, nil
	}
	text := string(b)
	if ext == ".ipynb" {
		r.Kind = "notebook"
		if cells, err := notebookText(b); err == nil {
			text = cells
		}
	}
	ls := lines(text)
	r.LinesTotal = len(ls)
	from, to := 1, len(ls)
	if offset > 0 {
		from = offset
	}
	if limit > 0 && from+limit-1 < to {
		to = from + limit - 1
	}
	if offset > 0 || limit > 0 {
		r.From, r.To = from, to
		if r.Kind == "text" {
			r.RangeHash = RangeHash(text, from, to)
		}
	}
	var sb strings.Builder
	for i := from; i <= to && i <= len(ls); i++ {
		fmt.Fprintf(&sb, "%d\t%s\n", i, ls[i-1])
	}
	r.Text = sb.String()
	return r, nil
}
