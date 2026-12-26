// @anchors
//   code: CCHIN
//   ref: QRYUA

package query

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// CacheDir is where a query's answers are kept, under the project's .anchors/.
const CacheDir = ".anchors/query-cache"

// SavedDir is where the answers kept with --save live, each read as the table saved_<name>.
const SavedDir = ".anchors/query-saved"

// LastFile is the last answer, as text, for a reader that reads it again instead of asking.
const LastFile = ".anchors/query-last.txt"

// Fingerprint says the state of the inputs a query reads without reading them: the path, size
// and time of change of each file, and of each file under each folder. A missing input counts
// too, so its appearing changes the fingerprint.
func Fingerprint(root string, files, dirs []string) string {
	h := sha256.New()
	stamp := func(rel string) {
		st, err := os.Stat(filepath.Join(root, rel))
		if err != nil {
			fmt.Fprintf(h, "%s:none\n", rel)
			return
		}
		fmt.Fprintf(h, "%s:%d:%d\n", rel, st.Size(), st.ModTime().UnixNano())
	}
	for _, f := range files {
		stamp(f)
	}
	for _, d := range dirs {
		var rels []string
		_ = filepath.WalkDir(filepath.Join(root, d), func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				rel, _ := filepath.Rel(root, p)
				rels = append(rels, filepath.ToSlash(rel))
			}
			return nil
		})
		sort.Strings(rels)
		fmt.Fprintf(h, "%s/:%d\n", d, len(rels))
		for _, r := range rels {
			stamp(r)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Cacheable says whether an answer may be kept: a statement that calls grep() reads files the
// fingerprint does not follow, so it is asked again each time.
func Cacheable(q string) bool {
	return !regexp.MustCompile(`(?i)\bgrep\s*\(`).MatchString(stripComments(q))
}

// CacheKey is the key of an answer: the statement, its parameters and the inputs' fingerprint.
func CacheKey(q string, params map[string]string, fingerprint string) string {
	names := make([]string, 0, len(params))
	for k := range params {
		names = append(names, k)
	}
	sort.Strings(names)
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00", strings.TrimSpace(q), fingerprint)
	for _, k := range names {
		fmt.Fprintf(h, "%s=%s\x00", k, params[k])
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// Cached is the answer kept under the key, when there is one.
func Cached(root, key string) (Result, bool) {
	b, err := os.ReadFile(filepath.Join(root, CacheDir, key+".json"))
	if err != nil {
		return Result{}, false
	}
	var r Result
	if json.Unmarshal(b, &r) != nil || r.Protocol != Protocol {
		return Result{}, false
	}
	return r, true
}

// keepCache is how many answers the cache holds; past it, the oldest go.
const keepCache = 200

// Keep writes the answer under the key, and drops the oldest past keepCache. A failure to
// write is not the query's: the answer is already given.
func Keep(root, key string, r Result) {
	dir := filepath.Join(root, CacheDir)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	b, err := json.Marshal(r)
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, key+".tmp")
	if os.WriteFile(tmp, b, 0o644) != nil || os.Rename(tmp, filepath.Join(dir, key+".json")) != nil {
		os.Remove(tmp)
		return
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) <= keepCache {
		return
	}
	type aged struct {
		name string
		at   int64
	}
	var all []aged
	for _, e := range entries {
		if info, err := e.Info(); err == nil {
			all = append(all, aged{e.Name(), info.ModTime().UnixNano()})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at < all[j].at })
	for _, a := range all[:len(all)-keepCache] {
		os.Remove(filepath.Join(dir, a.name))
	}
}

var savedName = regexp.MustCompile(`^[a-z0-9_]+$`)

// Save keeps the answer under the name, to be read as the table saved_<name>.
func Save(root, name string, r Result) error {
	if !savedName.MatchString(name) {
		return fmt.Errorf("--save %q: a name of lowercase letters, digits and _", name)
	}
	dir := filepath.Join(root, SavedDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name+".json"), b, 0o644)
}

// savedRef finds the saved tables a statement names.
var savedRef = regexp.MustCompile(`(?i)\bsaved_([a-z0-9_]+)\b`)

// SavedNames are the saved answers the statement reads.
func SavedNames(q string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range savedRef.FindAllStringSubmatch(stripComments(q), -1) {
		n := strings.ToLower(m[1])
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// loadSaved creates each saved table the statement names, with its rows; a name never saved
// is refused, saying how to save it.
func loadSaved(db *sql.DB, root string, names []string) error {
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(root, SavedDir, n+".json"))
		if err != nil {
			return fmt.Errorf("no saved answer %q: keep one with `anchors query <statement> --save %s`", n, n)
		}
		var r Result
		if err := json.Unmarshal(b, &r); err != nil {
			return fmt.Errorf("saved answer %q: %w", n, err)
		}
		cols := make([]string, len(r.Columns))
		for i, c := range r.Columns {
			cols[i] = fmt.Sprintf("%q", c)
		}
		if _, err := db.Exec(fmt.Sprintf("CREATE TABLE saved_%s (%s)", n, strings.Join(cols, ", "))); err != nil {
			return err
		}
		marks := strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",")
		for _, row := range r.Rows {
			if _, err := db.Exec(fmt.Sprintf("INSERT INTO saved_%s VALUES (%s)", n, marks), row...); err != nil {
				return err
			}
		}
	}
	return nil
}
