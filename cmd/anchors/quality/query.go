// @anchors
//   code: QRYCM
//   ref: QRYUE

package quality

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/query"
)

// Recipe is a query Anchors ships, run by its name.
type Recipe struct {
	Name string
	Doc  string
	SQL  string
}

// Recipes are the queries every project can run by name; a project's own query of the same
// name wins.
var Recipes = []Recipe{
	{"unproven-rules", "the rules no passing test proves at their revision", `SELECT code, spec, line, proof FROM rules WHERE proof <> 'proven' ORDER BY code`},
	{"rules-without-tests", "the rules no test carries", `SELECT code, spec, line FROM rules WHERE tests = 0 ORDER BY code`},
	{"blocking-findings", "the last check's findings that bar", `SELECT gate, target, detail FROM findings WHERE blocks = 1 ORDER BY gate, target`},
	{"findings-by-gate", "how many findings each gate gave in the last check", `SELECT gate, count(*) AS findings, sum(blocks) AS barring FROM findings GROUP BY gate ORDER BY findings DESC`},
	{"stale-judgments", "the verdicts given at a revision the file left", `SELECT node, gate, verdict, changed_at FROM judgments WHERE current = 0 ORDER BY node, gate`},
	{"open-tasks", "the progress file's tasks to do or in progress", `SELECT id, title, weight, state, by FROM tasks WHERE state IN ('todo', 'doing') AND tally = '' ORDER BY id`},
	{"failing-tests", "the test files with a failing case in the last results", `SELECT node, failed, passed FROM evidence WHERE failed > 0 ORDER BY failed DESC`},
	{"units-without-tests", "the units whose files include no test", `SELECT DISTINCT code FROM nodes WHERE code <> '' AND code NOT IN (SELECT code FROM nodes WHERE kind = 'test' AND code <> '') ORDER BY code`},
	{"grep", "the lines of the files under :glob that match :pattern", `SELECT j.value->>'file' AS file, j.value->>'line' AS line, j.value->>'text' AS text FROM json_each(grep(:pattern, :glob)) j`},
}

var queryName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// namedQuery is the SQL of a named query: the project's `<dir>/<name>.sql`, else a recipe.
func namedQuery(absRoot, dir, name string) (string, bool) {
	if b, err := os.ReadFile(filepath.Join(absRoot, dir, name+".sql")); err == nil {
		return string(b), true
	}
	for _, r := range Recipes {
		if r.Name == name {
			return r.SQL, true
		}
	}
	return "", false
}

// queryNames are the project's named queries and the recipes, each once.
func queryNames(absRoot, dir string) []string {
	seen := map[string]bool{}
	var out []string
	entries, _ := os.ReadDir(filepath.Join(absRoot, dir))
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".sql"); ok && !e.IsDir() && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, r := range Recipes {
		if !seen[r.Name] {
			seen[r.Name] = true
			out = append(out, r.Name)
		}
	}
	sort.Strings(out)
	return out
}

// parseParams reads each `name=value` of --param.
func parseParams(pairs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("--param %q: write name=value", p)
		}
		out[strings.TrimPrefix(strings.TrimSpace(k), ":")] = v
	}
	return out, nil
}

// RunQuery answers a statement over the project at root: the map, the last check, the issues,
// the progress file and the gates, read once.
func RunQuery(root, sql string, params map[string]string) (query.Result, error) {
	in, err := lookupInputs(root)
	if err != nil {
		return query.Result{}, err
	}
	qi := query.Inputs{Lookup: in, Need: query.Needs(sql)}
	if f, err := progress.Load(in.Root); err == nil {
		qi.Progress = f
	}
	db, err := query.Open(qi)
	if err != nil {
		return query.Result{}, err
	}
	defer db.Close()
	return query.Run(db, sql, params)
}

// ResolveQuery is the SQL a query names: the text itself, a file (-f), or a named query of the
// project or a recipe.
func ResolveQuery(root, arg, file string) (string, error) {
	in, err := lookupInputs(root)
	if err != nil {
		return "", err
	}
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	if queryName.MatchString(arg) {
		sql, ok := namedQuery(in.Root, in.Config.QueryDir(), arg)
		if !ok {
			return "", fmt.Errorf("no query named %q — `anchors query --list` names them, or write %s/%s.sql", arg, in.Config.QueryDir(), arg)
		}
		return sql, nil
	}
	return arg, nil
}

// printTable writes the rows as aligned columns, with the count.
func printTable(w io.Writer, r query.Result) {
	widths := make([]int, len(r.Columns))
	cells := make([][]string, len(r.Rows))
	for i, c := range r.Columns {
		widths[i] = len(c)
	}
	for i, row := range r.Rows {
		cells[i] = make([]string, len(row))
		for j, v := range row {
			s := "NULL"
			if v != nil {
				s = strings.ReplaceAll(fmt.Sprint(v), "\n", " ")
			}
			if len(s) > 120 {
				s = s[:119] + "…"
			}
			cells[i][j] = s
			if len(s) > widths[j] {
				widths[j] = len(s)
			}
		}
	}
	line := func(vals []string) {
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = fmt.Sprintf("%-*s", widths[i], v)
		}
		fmt.Fprintln(w, strings.TrimRight(strings.Join(parts, "  "), " "))
	}
	line(r.Columns)
	for _, c := range cells {
		line(c)
	}
	fmt.Fprintf(w, "(%d row(s))\n", len(r.Rows))
}

func newQueryCmd() *cobra.Command {
	var root, file string
	var asJSON, schema, list bool
	var params []string
	cmd := &cobra.Command{
		Use:   "query [<sql>|<name>]",
		Short: "Ask the project in SQL: the map, the rules, the last check, the issues, the progress and the files' text",
		Long: `Answers a SQL statement (SQLite's dialect) over tables built from what Anchors keeps:
the map's nodes and edges, the units' rules and their proof, the judgments, the test evidence,
the last check's findings, issues/, the progress file's tasks and the gates. grep(pattern, glob)
reads the files' text. One call does what a chain of searches and a script would.

  anchors query "SELECT code, proof FROM rules WHERE proof <> 'proven'"
  anchors query -f queries/report.sql              a statement in a file
  anchors query unproven-rules                     a named query: queries/<name>.sql, or a recipe
  anchors query grep --param pattern=TODO --param glob='**/*.go'
  anchors query --list                             the named queries and the recipes
  anchors query --schema                           every table and column, and grep()

A statement reads only: SELECT, WITH, VALUES or EXPLAIN. Parameters are :name in the
statement, given as --param name=value. Named queries live in query.dir of anchors.yaml
(queries/ when not declared), one <name>.sql each; a project's query wins over a recipe of
the same name. grep(pattern, glob) gives a JSON array of {file, line, text, and each named
group}: read it with json_each —
  SELECT j.value->>'file', j.value->>'n' FROM json_each(grep('v(?P<n>\d+)', '**/*.md')) j

The map is read as it stands: rebuild it (anchors map build) after editing. 'anchors guide
query' explains each table with examples.

  --json   anchors.query/v1: {protocol, columns, rows}`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if schema {
				if asJSON {
					return printJSON(out, map[string]any{"protocol": query.Protocol, "tables": query.Schema, "functions": query.Functions})
				}
				fmt.Fprint(out, query.SchemaText())
				return nil
			}
			if list {
				in, err := lookupInputs(root)
				if err != nil {
					return err
				}
				docs := map[string]string{}
				for _, r := range Recipes {
					docs[r.Name] = r.Doc + " (recipe)"
				}
				for _, n := range queryNames(in.Root, in.Config.QueryDir()) {
					d := docs[n]
					if _, err := os.Stat(filepath.Join(in.Root, in.Config.QueryDir(), n+".sql")); err == nil {
						d = "the project's — " + filepath.ToSlash(filepath.Join(in.Config.QueryDir(), n+".sql"))
					}
					fmt.Fprintf(out, "  %-22s %s\n", n, d)
				}
				return nil
			}
			if len(args) == 0 && file == "" {
				return fmt.Errorf("give a statement, a named query or -f <file> — `anchors query --list` names the queries, `--schema` the tables")
			}
			arg := ""
			if len(args) == 1 {
				arg = args[0]
			}
			sql, err := ResolveQuery(root, arg, file)
			if err != nil {
				return err
			}
			ps, err := parseParams(params)
			if err != nil {
				return err
			}
			res, err := RunQuery(root, sql, ps)
			if err != nil {
				return fmt.Errorf("query: %w", err)
			}
			if asJSON {
				b, err := json.Marshal(res)
				if err != nil {
					return err
				}
				fmt.Fprintln(out, string(b))
				return nil
			}
			printTable(out, res)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "the project's root")
	cmd.Flags().StringVarP(&file, "file", "f", "", "read the statement from a file")
	cmd.Flags().StringArrayVar(&params, "param", nil, "a parameter of the statement, name=value (repeatable)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors.query/v1")
	cmd.Flags().BoolVar(&schema, "schema", false, "print every table, column and function")
	cmd.Flags().BoolVar(&list, "list", false, "list the named queries and the recipes")
	return cmd
}
