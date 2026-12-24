// @anchors
//   code: DTEIF
//   ref: FLPSS

package fileops

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/mapx"
)

// Outcome of a file in a write or an edit.
const (
	Applied  = "applied"
	Rebased  = "rebased"
	Refused  = "refused"
	Conflict = "conflict"
)

// Change is one replacement: old_text by new_text, once (it must be found once) or everywhere.
type Change struct {
	File       string `json:"file,omitempty"`
	OldText    string `json:"old_text"`
	NewText    string `json:"new_text"`
	ReplaceAll bool   `json:"replace_all,omitempty"`
}

// FileResult is what a write or an edit did to one file.
type FileResult struct {
	Path       string `json:"path"`
	HashBefore string `json:"hash_before,omitempty"`
	HashAfter  string `json:"hash_after,omitempty"`
	Outcome    string `json:"outcome"`
	Reason     string `json:"reason,omitempty"`
	Added      int    `json:"added"`
	Removed    int    `json:"removed"`
	Diff       string `json:"-"`
	Touched    string `json:"-"` // the touched lines, numbered, with context
	Hunks      string `json:"-"` // on a conflict: what the file holds where the change was
}

// Policy is what the caller decides about a call: the files never written by these tools (the
// reason, or ""), the bytes one call may write, and what runs on a content before it is written
// (the updated_at of its header).
type Policy struct {
	Forbidden func(rel string) string
	MaxWrite  int
	Finish    func(rel string, content []byte) []byte
}

func (p Policy) max() int {
	if p.MaxWrite > 0 {
		return p.MaxWrite
	}
	return DefaultMaxWrite
}

type planned struct {
	res     FileResult
	abs     string
	content []byte
	exists  bool
}

// Write creates the file (hash empty: it must not exist) or overwrites it (hash: the whole
// file's, as a read gave it).
func Write(root, file string, content []byte, hash string, pol Policy) FileResult {
	unlock, err := lock(root)
	if err != nil {
		return FileResult{Path: file, Outcome: Refused, Reason: err.Error()}
	}
	defer unlock()
	rel, abs, err := Resolve(root, file)
	if err != nil {
		return FileResult{Path: file, Outcome: Refused, Reason: err.Error()}
	}
	res := FileResult{Path: rel}
	if why := forbidden(pol, rel); why != "" {
		res.Outcome, res.Reason = Refused, why
		return res
	}
	if len(content) > pol.max() {
		res.Outcome, res.Reason = Refused, fmt.Sprintf("%d bytes to write, over the cap of %d (files.max_write)", len(content), pol.max())
		return res
	}
	cur, err := os.ReadFile(abs)
	exists := err == nil
	switch {
	case hash == "" && exists:
		res.HashBefore = hashBytes(cur)
		res.Outcome, res.Reason = Refused, "the file exists: overwriting it needs the whole-file hash a read gave"
		return res
	case hash != "" && !exists:
		res.Outcome, res.Reason = Refused, "the file does not exist: create it with no hash"
		return res
	case hash != "":
		res.HashBefore = hashBytes(cur)
		k, err := parseToken(hash)
		if err == nil && !k.whole {
			err = refuse("overwriting a file needs the whole-file hash, not a range's")
		}
		if err != nil {
			res.Outcome, res.Reason = Refused, err.Error()
			return res
		}
		if !k.holds(cur) {
			res.Outcome, res.Reason = Conflict, "the file changed since it was read: read it again"
			res.Hunks = Diff(string(cur), string(content), 3)
			return res
		}
	}
	if pol.Finish != nil {
		content = pol.Finish(rel, content)
	}
	if err := writeAtomic(abs, content); err != nil {
		res.Outcome, res.Reason = Refused, err.Error()
		return res
	}
	res.Outcome, res.HashAfter = Applied, hashBytes(content)
	res.Diff = Diff(string(cur), string(content), 3)
	res.Added, res.Removed = countDiff(res.Diff)
	res.Touched = touched(string(content), res.Diff)
	return res
}

// Edit applies the changes, each to its file, with the hash a read gave of each: all of them
// or none. A file whose hash no longer holds is rebased when every change of it still finds its
// old text once; otherwise it is a conflict.
func Edit(root string, hashes map[string]string, changes []Change, pol Policy) []FileResult {
	unlock, err := lock(root)
	if err != nil {
		return []FileResult{{Outcome: Refused, Reason: err.Error()}}
	}
	defer unlock()
	var order []string
	byFile := map[string][]Change{}
	resolved := map[string]string{}
	var plans []*planned
	total := 0
	for _, c := range changes {
		total += len(c.NewText)
	}
	fail := func(reason string) []FileResult {
		var out []FileResult
		for _, f := range order {
			out = append(out, FileResult{Path: resolved[f], Outcome: Refused, Reason: reason})
		}
		if len(out) == 0 {
			out = append(out, FileResult{Outcome: Refused, Reason: reason})
		}
		return out
	}
	for _, c := range changes {
		if _, ok := byFile[c.File]; !ok {
			order = append(order, c.File)
		}
		byFile[c.File] = append(byFile[c.File], c)
	}
	if len(changes) == 0 {
		return fail("no change given")
	}
	if total > pol.max() {
		return fail(fmt.Sprintf("%d bytes of new text, over the cap of %d (files.max_write)", total, pol.max()))
	}
	bad := false
	for _, f := range order {
		rel, abs, err := Resolve(root, f)
		resolved[f] = rel
		p := &planned{res: FileResult{Path: rel}, abs: abs}
		plans = append(plans, p)
		if err != nil {
			p.res.Path, p.res.Outcome, p.res.Reason = f, Refused, err.Error()
			bad = true
			continue
		}
		if why := forbidden(pol, rel); why != "" {
			p.res.Outcome, p.res.Reason = Refused, why
			bad = true
			continue
		}
		cur, err := os.ReadFile(abs)
		if err != nil {
			p.res.Outcome, p.res.Reason = Refused, "the file does not exist: create it with write"
			bad = true
			continue
		}
		p.exists = true
		p.res.HashBefore = hashBytes(cur)
		h, ok := hashes[f]
		if !ok {
			h, ok = hashes[rel]
		}
		if !ok || h == "" {
			p.res.Outcome, p.res.Reason = Refused, "no hash for the file: read it first (a read with hash_only gives the hash alone)"
			bad = true
			continue
		}
		k, err := parseToken(h)
		if err != nil {
			p.res.Outcome, p.res.Reason = Refused, err.Error()
			bad = true
			continue
		}
		outcome, next, reason, hunks := decide(string(cur), k, byFile[f])
		switch outcome {
		case Applied, Rebased:
			p.content, p.res.Outcome = []byte(next), outcome
		default:
			p.res.Outcome, p.res.Reason, p.res.Hunks = outcome, reason, hunks
			bad = true
		}
	}
	if bad {
		for _, p := range plans {
			if p.res.Outcome == Applied || p.res.Outcome == Rebased {
				p.res.Outcome, p.res.Reason, p.content = Refused, "another file of the call was refused: nothing was written", nil
			}
		}
		return results(plans)
	}
	for _, p := range plans {
		before, _ := os.ReadFile(p.abs)
		if pol.Finish != nil {
			p.content = pol.Finish(p.res.Path, p.content)
		}
		if err := writeAtomic(p.abs, p.content); err != nil {
			p.res.Outcome, p.res.Reason = Refused, err.Error()
			continue
		}
		p.res.HashAfter = hashBytes(p.content)
		p.res.Diff = Diff(string(before), string(p.content), 3)
		p.res.Added, p.res.Removed = countDiff(p.res.Diff)
		p.res.Touched = touched(string(p.content), p.res.Diff)
	}
	return results(plans)
}

func results(plans []*planned) []FileResult {
	out := make([]FileResult, 0, len(plans))
	for _, p := range plans {
		out = append(out, p.res)
	}
	return out
}

func forbidden(pol Policy, rel string) string {
	if pol.Forbidden == nil {
		return ""
	}
	return pol.Forbidden(rel)
}

// decide is what an edit does to a file, given the hash a read gave of it:
//   - the whole file's: the file must be as read, or it is a conflict;
//   - a range's: the lines read are found by their hash wherever they are now (lines added
//     above move them: rebased), and the changes are made inside them only. Lines read that
//     changed are a conflict; a text outside them was not read, and is refused.
//
// Looking for the old text anywhere in a file that changed is not enough: it may be inside
// what the other change wrote (`return 1` inside its `return 12`).
func decide(content string, k token, changes []Change) (outcome, next, reason, hunks string) {
	if k.whole {
		if !k.holds([]byte(content)) {
			return Conflict, "", "the file changed since it was read: read it again (a range read lets an edit pass changes elsewhere in the file)", ""
		}
		next, reason, hunks = apply(content, changes)
		if reason != "" {
			return Refused, "", reason, hunks
		}
		return Applied, next, "", ""
	}
	n := k.to - k.from + 1
	start, ok := findWindow(content, n, k)
	if !ok {
		return Conflict, "", fmt.Sprintf("lines %d-%d changed since they were read", k.from, k.to), numbered(content, k.from-3, k.to+3)
	}
	lo, hi := lineOffsets(content, start, n)
	inner, reason, _ := apply(content[lo:hi], changes)
	if reason != "" {
		return Refused, "", reason + fmt.Sprintf(" (the lines read, %d-%d: an edit changes only what was read)", start, start+n-1), ""
	}
	next = content[:lo] + inner + content[hi:]
	if start != k.from {
		return Rebased, next, "", ""
	}
	return Applied, next, "", ""
}

// findWindow is the first line of the n lines whose hash is the token's: where it was read, or
// else the one place it is now. Two places hold it: not found, for it cannot be told which.
func findWindow(content string, n int, k token) (int, bool) {
	ls := lines(content)
	want := fmt.Sprintf(":%s", k.hex)
	at := func(i int) bool {
		return i+n-1 <= len(ls) && strings.HasSuffix(RangeHash(content, i, i+n-1), want)
	}
	if k.from >= 1 && at(k.from) {
		return k.from, true
	}
	found := -1
	for i := 1; i+n-1 <= len(ls); i++ {
		if at(i) {
			if found > 0 {
				return 0, false
			}
			found = i
		}
	}
	return found, found > 0
}

// lineOffsets are the byte offsets where line `from` (1-based) begins and where the n lines
// from it end, before their last newline.
func lineOffsets(content string, from, n int) (lo, hi int) {
	body := strings.TrimSuffix(content, "\n")
	line, lo := 1, -1
	for i := 0; i < len(body); i++ {
		if line == from && lo < 0 {
			lo = i
		}
		if body[i] == '\n' {
			if line == from+n-1 {
				return lo, i
			}
			line++
		}
	}
	if lo < 0 {
		lo = len(body)
	}
	return lo, len(body) // the window reaches the last line
}

// apply makes the changes on the content in order; reason says why one could not be made, and
// hunks what the content holds where its text was expected.
func apply(content string, changes []Change) (next, reason, hunks string) {
	next = content
	for i, c := range changes {
		if c.OldText == "" {
			return "", fmt.Sprintf("change %d has no old_text", i+1), ""
		}
		n := strings.Count(next, c.OldText)
		switch {
		case n == 0:
			return "", fmt.Sprintf("the old_text of change %d is not in the file", i+1), nearest(next, c.OldText)
		case n > 1 && !c.ReplaceAll:
			return "", fmt.Sprintf("the old_text of change %d is in the file %d times: give more of the text around it, or replace_all", i+1, n), ""
		}
		if c.ReplaceAll {
			next = strings.ReplaceAll(next, c.OldText, c.NewText)
		} else {
			next = strings.Replace(next, c.OldText, c.NewText, 1)
		}
	}
	return next, "", ""
}

// nearest is the lines of the content where the first line of the expected text shows, with
// context — what the change would have met, for the agent to read instead of the whole file.
func nearest(content, old string) string {
	first := strings.TrimSpace(strings.SplitN(old, "\n", 2)[0])
	ls := lines(content)
	var sb strings.Builder
	shown := 0
	for i, l := range ls {
		if first == "" || !strings.Contains(l, first) {
			continue
		}
		from, to := max(0, i-3), min(len(ls), i+len(strings.Split(old, "\n"))+3)
		for j := from; j < to; j++ {
			fmt.Fprintf(&sb, "%d\t%s\n", j+1, ls[j])
		}
		sb.WriteString("…\n")
		if shown++; shown == 3 {
			break
		}
	}
	return sb.String()
}

// numbered is the lines from..to of the content, with their numbers.
func numbered(content string, from, to int) string {
	ls := lines(content)
	var sb strings.Builder
	for i := max(from, 1); i <= to && i <= len(ls); i++ {
		fmt.Fprintf(&sb, "%d\t%s\n", i, ls[i-1])
	}
	return sb.String()
}

// lock serializes the writes and edits of a project: the check of a hash and the write it
// lets through are one step, or two calls with the same hash would both pass it.
func lock(root string) (func(), error) {
	target := filepath.Join(root, ".anchors", "edits")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return nil, err
	}
	return mapx.LockNamed(target, "the file edits")
}

func writeAtomic(abs string, b []byte) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(abs); err == nil {
		mode = fi.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(abs), ".anchors-write-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), abs); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}
