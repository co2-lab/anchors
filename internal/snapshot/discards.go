// @anchors
//   code: DSRIN
//   ref: SNPSH

package snapshot

import (
	"os"
	"path/filepath"
	"strings"
)

// Discards says which uncommitted files a command would discard, and the stashes it would
// drop: covered false when the command discards nothing a commit does not hold. The words are
// the command's, after any VAR=value; dir is the folder it runs in, root the project's.
func Discards(root, dir string, words []string) (files, stashes []string, covered bool) {
	if len(words) == 0 {
		return nil, nil, false
	}
	if !mayDiscard(words) {
		return nil, nil, false
	}
	st := dirtyFiles(root)
	under := func(args []string) []string { return st.under(root, dir, args, false) }
	switch words[0] {
	case "git":
		i := 1
		for i+1 < len(words) && (words[i] == "-C" || words[i] == "-c") {
			if words[i] == "-C" {
				dir = joinDir(dir, words[i+1])
			}
			i += 2
		}
		if i >= len(words) {
			return nil, nil, false
		}
		sub, args := words[i], words[i+1:]
		flags, paths, afterDash := split(args)
		switch sub {
		case "checkout":
			if afterDash != nil {
				return st.under(root, dir, afterDash, false), nil, true
			}
			if has(flags, "-f", "--force") {
				return st.tracked(), nil, true
			}
			var existing []string
			for _, p := range paths {
				if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
					existing = append(existing, p)
				}
			}
			if len(existing) > 0 {
				return under(existing), nil, true
			}
		case "restore":
			if has(flags, "--staged", "-S") && !has(flags, "--worktree", "-W") {
				return nil, nil, false
			}
			return under(append(paths, afterDash...)), nil, true
		case "reset":
			if has(flags, "--hard") {
				return st.tracked(), nil, true
			}
		case "switch":
			if has(flags, "--discard-changes", "-f", "--force") {
				return st.tracked(), nil, true
			}
		case "stash":
			action := "push"
			if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
				action = args[0]
			}
			switch action {
			case "push", "save":
				out := st.tracked()
				if has(flags, "-u", "--include-untracked", "-a", "--all") {
					out = append(out, st.untracked...)
				}
				return out, nil, true
			case "drop":
				ref := "stash@{0}"
				if len(paths) > 1 {
					ref = paths[1]
				}
				if sha, err := git(dir, "rev-parse", ref); err == nil {
					return nil, []string{strings.TrimSpace(sha)}, true
				}
				return nil, nil, true
			case "clear":
				out, _ := git(dir, "stash", "list", "--format=%H")
				return nil, strings.Fields(out), true
			}
		case "clean":
			if has(flags, "-n", "--dry-run") {
				return nil, nil, false
			}
			// The same clean, as a dry run: -f and -i dropped from the flags (-fdx → -dx).
			var dry []string
			for _, a := range args {
				switch {
				case a == "--force" || a == "--interactive":
				case len(a) > 1 && a[0] == '-' && a[1] != '-':
					if c := "-" + strings.NewReplacer("f", "", "i", "").Replace(a[1:]); c != "-" {
						dry = append(dry, c)
					}
				default:
					dry = append(dry, a)
				}
			}
			out, err := git(dir, append([]string{"clean", "-n"}, dry...)...)
			if err != nil {
				return nil, nil, true
			}
			var files []string
			for _, l := range strings.Split(out, "\n") {
				p := strings.TrimPrefix(l, "Would remove ")
				if p == l || p == "" {
					continue
				}
				files = append(files, expand(root, dir, p)...)
			}
			return files, nil, true
		case "apply":
			if !has(flags, "-R", "--reverse") {
				return nil, nil, false
			}
			var touched []string
			for _, patch := range paths {
				out, err := git(dir, "apply", "--numstat", "-R", patch)
				if err != nil {
					continue
				}
				for _, l := range strings.Split(out, "\n") {
					if f := strings.Fields(l); len(f) == 3 {
						touched = append(touched, f[2])
					}
				}
			}
			return st.under(root, root, touched, false), nil, true
		case "rm":
			if has(flags, "--cached") {
				return nil, nil, false
			}
			return under(append(paths, afterDash...)), nil, true
		}
	case "rm":
		_, paths, after := split(words[1:])
		return under(append(paths, after...)), nil, true
	case "mv", "cp":
		_, paths, after := split(words[1:])
		paths = append(paths, after...)
		if len(paths) < 2 {
			return nil, nil, false
		}
		dest, srcs := paths[len(paths)-1], paths[:len(paths)-1]
		targets := []string{dest}
		if fi, err := os.Stat(filepath.Join(dir, dest)); err == nil && fi.IsDir() {
			targets = nil
			for _, s := range srcs {
				targets = append(targets, filepath.Join(dest, filepath.Base(s)))
			}
		}
		return st.exact(root, dir, targets), nil, true
	}
	return nil, nil, false
}

// mayDiscard says whether the command is one Discards looks into, before it asks git anything:
// it runs before every command an agent sends.
func mayDiscard(words []string) bool {
	switch words[0] {
	case "rm", "mv", "cp":
		return true
	case "git":
		for _, w := range words[1:] {
			switch w {
			case "checkout", "restore", "reset", "switch", "stash", "clean", "apply", "rm":
				return true
			}
		}
	}
	return false
}

func has(flags []string, names ...string) bool {
	for _, f := range flags {
		for _, n := range names {
			if f == n || (len(n) == 2 && n[0] == '-' && len(f) > 2 && f[0] == '-' && f[1] != '-' && strings.ContainsRune(f[1:], rune(n[1]))) {
				return true
			}
		}
	}
	return false
}

// split separates flags, the other words, and the words after `--` (nil without one).
func split(args []string) (flags, words, afterDash []string) {
	for i, a := range args {
		if a == "--" {
			return flags, words, append([]string{}, args[i+1:]...)
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
		} else {
			words = append(words, a)
		}
	}
	return flags, words, nil
}

func joinDir(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}

// expand is a path `git clean -n` names, relative to dir: a folder is every file under it.
func expand(root, dir, p string) []string {
	abs := filepath.Join(dir, p)
	var out []string
	_ = filepath.Walk(abs, func(f string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			if rel, err := filepath.Rel(root, f); err == nil {
				out = append(out, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	return out
}

// status are the uncommitted files of the tree: tracked with changes, and untracked.
type status struct {
	changed   []string
	untracked []string
}

func dirtyFiles(root string) status {
	var st status
	out, err := git(root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return st
	}
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts); i++ {
		e := parts[i]
		if len(e) < 4 {
			continue
		}
		xy, p := e[:2], e[3:]
		if xy[0] == 'R' || xy[0] == 'C' {
			i++ // the origin of a rename follows
		}
		if xy == "??" {
			st.untracked = append(st.untracked, p)
		} else if xy != "!!" {
			st.changed = append(st.changed, p)
		}
	}
	return st
}

func (s status) tracked() []string { return append([]string{}, s.changed...) }

// under are the changed tracked files the pathspecs cover, the pathspecs relative to dir.
func (s status) under(root, dir string, specs []string, _ bool) []string {
	var out []string
	for _, f := range s.changed {
		for _, sp := range specs {
			rel := relTo(root, dir, sp)
			if rel == "." || rel == f || strings.HasPrefix(f, strings.TrimSuffix(rel, "/")+"/") {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

// exact are the changed tracked files among the paths, relative to dir.
func (s status) exact(root, dir string, paths []string) []string {
	var out []string
	for _, p := range paths {
		rel := relTo(root, dir, p)
		for _, f := range s.changed {
			if f == rel {
				out = append(out, f)
			}
		}
	}
	return out
}

func relTo(root, dir, p string) string {
	abs := joinDir(dir, p)
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return p
	}
	return filepath.ToSlash(rel)
}
