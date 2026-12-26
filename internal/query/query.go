// @anchors
//   code: QRYIN
//   ref: QRYUA

// Package query answers SQL over the project: the map's nodes, edges, rules, judgments and
// evidence, the last check's findings, the issues, the progress file's tasks, the gates, and
// the files' text through grep(). It is read only: the tables live in memory, built from what
// Anchors already keeps, and a statement that would write is refused.
package query

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"

	sqlite "modernc.org/sqlite"

	"github.com/co2-lab/anchors/internal/issue"
	"github.com/co2-lab/anchors/internal/lookup"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// Protocol names the answer `anchors query --json` prints.
const Protocol = "anchors.query/v1"

// Column is one column of a table: its name, its SQL type and what it holds.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Doc  string `json:"doc"`
}

// Table is one table the query reads, with what each row is and its columns.
type Table struct {
	Name    string   `json:"name"`
	Doc     string   `json:"doc"`
	Columns []Column `json:"columns"`
}

// Schema is every table a query reads, in the order the guide gives them.
var Schema = []Table{
	{"nodes", "one row per file the map governs", []Column{
		{"id", "TEXT", "the file's path from the project root"},
		{"kind", "TEXT", "spec, feature, test, code, plan, doc…"},
		{"code", "TEXT", "the unit's code the file belongs to (empty outside a unit)"},
		{"file_code", "TEXT", "the file's own code, when it declares one"},
		{"layer", "TEXT", "the layer of anchors.yaml the file falls in"},
		{"rev", "TEXT", "the revision of its content"},
		{"updated_at", "TEXT", "the date its header carries"},
		{"parent", "TEXT", "the file it is a part of, when it is one"},
		{"frozen", "TEXT", "the freeze that covers it, empty when none"},
		{"work_task", "TEXT", "the progress task its judgments count in"},
		{"tags", "TEXT", "its layer's tags, comma-separated"},
	}},
	{"edges", "one row per relation the map records", []Column{
		{"from_id", "TEXT", "the node the edge leaves"},
		{"to_id", "TEXT", "the node it reaches"},
		{"type", "TEXT", "realizes, tests, seeds, cites, mentions…"},
		{"origin", "TEXT", "how the map learned it: declared, inferred…"},
	}},
	{"rules", "one row per rule a unit's spec writes", []Column{
		{"code", "TEXT", "the rule's code (UNITX-B01)"},
		{"unit", "TEXT", "the unit's code"},
		{"spec", "TEXT", "the spec file that writes it"},
		{"line", "INTEGER", "the line of the spec it is on"},
		{"text", "TEXT", "the rule's row as written"},
		{"proof", "TEXT", "proven, unproven, stale or frozen"},
		{"scenarios", "INTEGER", "how many scenarios carry its code"},
		{"tests", "INTEGER", "how many tests carry its code"},
	}},
	{"judgments", "one row per verdict a judgment gate gave, kept in the map", []Column{
		{"node", "TEXT", "the node judged"},
		{"gate", "TEXT", "the judgment gate"},
		{"verdict", "TEXT", "pass, issue…"},
		{"from_rev", "TEXT", "the node's revision it was given at"},
		{"changed_at", "TEXT", "when it was given"},
		{"current", "INTEGER", "1 when it still holds at the node's revision"},
	}},
	{"evidence", "one row per test file with results the map ingested", []Column{
		{"node", "TEXT", "the test file"},
		{"passed", "INTEGER", "cases that passed"},
		{"failed", "INTEGER", "cases that failed"},
		{"skipped", "INTEGER", "cases skipped"},
		{"line_coverage", "REAL", "covered lines, 0 to 100 (0 when not measured)"},
	}},
	{"findings", "one row per finding of the last check (`anchors check`)", []Column{
		{"gate", "TEXT", "the gate"},
		{"target", "TEXT", "what it confronted"},
		{"verdict", "TEXT", "fail, diverge, pending…"},
		{"blocks", "INTEGER", "1 when it bars"},
		{"detail", "TEXT", "the first line of what it said"},
	}},
	{"issues", "one row per file in issues/", []Column{
		{"state", "TEXT", "future, todo, doing or done"},
		{"file", "TEXT", "the issue's file name"},
		{"kind", "TEXT", "violation, stale, conflict or decision"},
		{"gate", "TEXT", "the gate that raised it, when one did"},
		{"target", "TEXT", "what it is about"},
		{"owner", "TEXT", "agent or user"},
	}},
	{"tasks", "one row per task of the progress file", []Column{
		{"id", "TEXT", "the task's code (CHKOP-K03)"},
		{"demand", "TEXT", "its demand's code"},
		{"stage", "TEXT", "its stage's code, empty outside one"},
		{"title", "TEXT", "what it says"},
		{"weight", "REAL", "its weight, in the progress unit"},
		{"state", "TEXT", "todo, doing, done or cancelled"},
		{"by", "TEXT", "who started or did it"},
		{"at", "TEXT", "when"},
		{"spent", "REAL", "the effort recorded on it"},
		{"unplanned", "INTEGER", "1 when the plan did not list it"},
		{"tally", "TEXT", "judgment or finding for a counting line, empty otherwise"},
	}},
	{"gates", "one row per gate the project declares", []Column{
		{"name", "TEXT", "the gate's name"},
		{"check", "TEXT", "the built-in check it runs, empty for an external one"},
		{"measures", "TEXT", "what it measures: judgment for one an AI answers"},
		{"blocking", "INTEGER", "1 when it bars"},
		{"on", "TEXT", "the node kinds it confronts, comma-separated"},
	}},
}

// Functions are the functions a query calls beyond SQLite's own.
var Functions = []Column{
	{"grep(pattern, glob)", "TEXT", "a JSON array of {file, line, text, and each named group of the pattern} for every line of the project's files matching glob (** for any depth) that matches the regular expression pattern (RE2); read its rows with json_each: SELECT j.value->>'file' FROM json_each(grep('TODO', '**/*.go')) j"},
}

// Result is a query's answer: its columns and its rows, each value as SQLite gave it.
type Result struct {
	Protocol string   `json:"protocol"`
	Columns  []string `json:"columns"`
	Rows     [][]any  `json:"rows"`
}

// Inputs are what the tables are built from.
type Inputs struct {
	Lookup   lookup.Inputs
	Progress *progress.File
	// Saved are the saved answers the statement reads, each as the table saved_<name>.
	Saved []string
	// Need names the tables the statement reads; nil fills every one. The rules are the costly
	// table: a statement that does not name it does not build it.
	Need map[string]bool
}

// Needs are the tables a statement names, as whole words.
func Needs(q string) map[string]bool {
	out := map[string]bool{}
	words := regexp.MustCompile(`[A-Za-z_]+`).FindAllString(strings.ToLower(stripComments(q)), -1)
	seen := map[string]bool{}
	for _, w := range words {
		seen[w] = true
	}
	for _, t := range Schema {
		if seen[t.Name] {
			out[t.Name] = true
		}
	}
	return out
}

func (in Inputs) needs(table string) bool { return in.Need == nil || in.Need[table] }

// ErrWrite is a statement that would change something: a query reads only.
var ErrWrite = errors.New("a query reads only: write SELECT or WITH")

var registered atomic.Bool

// register adds grep() to every connection, once per process.
func register() {
	if registered.Swap(true) {
		return
	}
	sqlite.MustRegisterScalarFunction("grep", 2, func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		pattern, _ := args[0].(string)
		glob, _ := args[1].(string)
		root, _ := grepRoot.Load().(string)
		return grep(root, pattern, glob)
	})
}

var grepRoot atomic.Value

// Open builds the tables in a database of its own, in memory.
func Open(in Inputs) (*sql.DB, error) {
	register()
	grepRoot.Store(in.Lookup.Root)
	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, t := range Schema {
		cols := make([]string, len(t.Columns))
		for i, c := range t.Columns {
			cols[i] = fmt.Sprintf("%q %s", c.Name, c.Type)
		}
		if _, err := db.Exec(fmt.Sprintf("CREATE TABLE %s (%s)", t.Name, strings.Join(cols, ", "))); err != nil {
			db.Close()
			return nil, err
		}
	}
	if err := fill(db, in); err != nil {
		db.Close()
		return nil, err
	}
	if err := loadSaved(db, in.Lookup.Root, in.Saved); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// readOnly says whether the statement only reads: it opens with SELECT, WITH, VALUES or
// EXPLAIN, past comments.
func readOnly(q string) bool {
	q = strings.TrimSpace(stripComments(q))
	word := strings.ToUpper(strings.SplitN(strings.TrimLeft(q, "("), " ", 2)[0])
	word = strings.TrimSpace(strings.SplitN(word, "\n", 2)[0])
	switch word {
	case "SELECT", "WITH", "VALUES", "EXPLAIN":
		return true
	}
	return false
}

var lineComment = regexp.MustCompile(`(?m)--[^\n]*$`)
var blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripComments(q string) string {
	return lineComment.ReplaceAllString(blockComment.ReplaceAllString(q, " "), " ")
}

// Run answers the statement with its named parameters (`:name`), read only.
func Run(db *sql.DB, q string, params map[string]string) (Result, error) {
	if !readOnly(q) {
		return Result{}, ErrWrite
	}
	var args []any
	names := make([]string, 0, len(params))
	for k := range params {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		args = append(args, sql.Named(k, params[k]))
	}
	rows, err := db.Query(q, args...)
	if err != nil {
		return Result{}, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return Result{}, err
	}
	out := Result{Protocol: Protocol, Columns: cols, Rows: [][]any{}}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return Result{}, err
		}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				vals[i] = string(b)
			}
		}
		out.Rows = append(out.Rows, vals)
	}
	return out, rows.Err()
}

// fill writes every table's rows.
func fill(db *sql.DB, in Inputs) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ins := func(table string, vals ...any) error {
		marks := strings.TrimSuffix(strings.Repeat("?,", len(vals)), ",")
		_, err := tx.Exec(fmt.Sprintf("INSERT INTO %s VALUES (%s)", table, marks), vals...)
		return err
	}
	g := in.Lookup.Graph
	units := map[string]bool{}
	if g != nil {
		for _, n := range g.Nodes {
			if err := ins("nodes", n.ID, string(n.Kind), n.Code, n.FileCode, n.Layer, n.Rev, n.UpdatedAt, n.Parent, n.Frozen, n.WorkTask, strings.Join(n.Tags, ",")); err != nil {
				return err
			}
			if n.Kind == mapx.KindSpec && n.Code != "" {
				units[n.Code] = true
			}
			for _, j := range n.Judgments {
				current := 0
				if j.ValidatedFromRev == n.Rev {
					current = 1
				}
				if err := ins("judgments", n.ID, j.Gate, j.Verdict, j.ValidatedFromRev, j.ChangedAt, current); err != nil {
					return err
				}
			}
			if s := n.Signal; s != nil && (s.Passed+s.Failed+s.Skipped > 0) {
				if err := ins("evidence", n.ID, s.Passed, s.Failed, s.Skipped, s.LineCoverage); err != nil {
					return err
				}
			}
		}
		for _, e := range g.Edges {
			if err := ins("edges", e.From, e.To, string(e.Type), string(e.Origin)); err != nil {
				return err
			}
		}
		if !in.needs("rules") {
			units = nil
		}
		codes := make([]string, 0, len(units))
		for c := range units {
			codes = append(codes, c)
		}
		sort.Strings(codes)
		for _, c := range codes {
			for _, r := range lookup.RulesOf(in.Lookup, c) {
				file, line, text := "", 0, ""
				if r.Spec != nil {
					file, line, text = r.Spec.File, r.Spec.Line, r.Spec.Text
				}
				if err := ins("rules", r.Code, c, file, line, text, r.Proof.State, len(r.Scenarios), len(r.Tests)); err != nil {
					return err
				}
			}
		}
	}
	for _, f := range in.Lookup.Findings {
		if err := ins("findings", f.Gate, f.Target, f.Verdict, boolInt(f.Blocks), f.Detail); err != nil {
			return err
		}
	}
	for _, st := range issue.States {
		names, _ := issue.List(in.Lookup.Root, st)
		for _, name := range names {
			b, _ := os.ReadFile(filepath.Join(in.Lookup.Root, issue.Dir, string(st), name))
			h := issueHead(string(b))
			if err := ins("issues", string(st), name, h["kind"], h["gate"], h["target (ruled)"], h["owner"]); err != nil {
				return err
			}
		}
	}
	if f := in.Progress; f != nil {
		task := func(d, s string, t *progress.Task) error {
			tally := ""
			if t.Tally != nil {
				tally = t.Tally.Kind
			}
			return ins("tasks", t.ID, d, s, t.Title, t.Weight, string(t.State), t.By, t.At, t.Spent, boolInt(t.Unplanned), tally)
		}
		for _, d := range f.Demands {
			for _, t := range d.Tasks {
				if err := task(d.ID, "", t); err != nil {
					return err
				}
			}
			for _, s := range d.Stages {
				for _, t := range s.Tasks {
					if err := task(d.ID, s.ID, t); err != nil {
						return err
					}
				}
			}
		}
	}
	if cfg := in.Lookup.Config; cfg != nil {
		for _, gt := range cfg.Gates {
			if err := ins("gates", gt.Name, gt.Check, gt.Measures, boolInt(gt.IsBlocking()), strings.Join(gt.On, ",")); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// issueHead reads an issue file's header lines (`- **kind:** violation`) by their label.
func issueHead(body string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(body, "\n") {
		rest, ok := strings.CutPrefix(line, "- **")
		if !ok {
			continue
		}
		label, value, ok := strings.Cut(rest, ":** ")
		if ok {
			out[label] = strings.TrimSpace(value)
		}
	}
	return out
}

// skipDirs are the folders grep never walks into.
var skipDirs = map[string]bool{".git": true, "node_modules": true, ".anchors": true, "vendor": true}

// grep is grep(pattern, glob): the matching lines of the files under root that glob takes.
func grep(root, pattern, glob string) (string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("grep: %w", err)
	}
	match, err := globRE(glob)
	if err != nil {
		return "", err
	}
	names := re.SubexpNames()
	var out []map[string]any
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if !match.MatchString(rel) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil || isBinary(b) {
			return nil
		}
		for i, line := range strings.Split(string(b), "\n") {
			m := re.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			row := map[string]any{"file": rel, "line": i + 1, "text": strings.TrimRight(line, "\r")}
			for k, n := range names {
				if n != "" {
					row[n] = m[k]
				}
			}
			out = append(out, row)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if out == nil {
		out = []map[string]any{}
	}
	b, err := json.Marshal(out)
	return string(b), err
}

func isBinary(b []byte) bool {
	n := len(b)
	if n > 8000 {
		n = 8000
	}
	for _, c := range b[:n] {
		if c == 0 {
			return true
		}
	}
	return false
}

// globRE turns a glob — `*` within a folder, `**` across folders, `?` one character, `{a,b}`
// either — into the expression that matches a path from the root.
func globRE(glob string) (*regexp.Regexp, error) {
	if glob == "" {
		glob = "**"
	}
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); i++ {
		c := glob[i]
		switch {
		case c == '*' && i+1 < len(glob) && glob[i+1] == '*':
			i++
			if i+1 < len(glob) && glob[i+1] == '/' {
				i++
				b.WriteString("(?:.*/)?")
			} else {
				b.WriteString(".*")
			}
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		case c == '{':
			b.WriteString("(?:")
		case c == '}':
			b.WriteString(")")
		case c == ',':
			b.WriteString("|")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, fmt.Errorf("grep: glob %q: %w", glob, err)
	}
	return re, nil
}

// SchemaText is the schema as the guide and `--schema` print it.
func SchemaText() string {
	var b strings.Builder
	for _, t := range Schema {
		fmt.Fprintf(&b, "%s — %s\n", t.Name, t.Doc)
		for _, c := range t.Columns {
			fmt.Fprintf(&b, "  %-14s %-8s %s\n", c.Name, c.Type, c.Doc)
		}
		b.WriteString("\n")
	}
	b.WriteString("functions\n")
	for _, f := range Functions {
		fmt.Fprintf(&b, "  %s\n    %s\n", f.Name, f.Doc)
	}
	return b.String()
}
