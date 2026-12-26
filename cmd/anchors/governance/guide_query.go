// @anchors
//   code: GQRYG
//   ref: GVGDG

package governance

import "github.com/co2-lab/anchors/internal/query"

// queryGuideText says how to ask the project in SQL instead of chaining searches; the tables
// follow it, written from the schema itself.
const queryGuideText = `# Query guide (asking the project in SQL)

## The problem

An agent that wants "the rules no test proves, with their spec line" or "the files with a TODO,
by unit" runs a search, reads the hits, runs another, and writes a script to join and count
them. Each step is a tool call, often a permission prompt, and the script is thrown away.
Anchors already holds most of the answer: the map knows every unit, rule, edge, judgment and
test result. ` + "`anchors query`" + ` asks it in one call.

## The language

SQL, in SQLite's dialect: an open, documented language every agent knows. Nothing is invented.
The tables are built in memory from the map (rebuild it after editing: ` + "`anchors map build`" + `),
the last check, ` + "`issues/`" + `, the progress file and anchors.yaml. A statement reads only:
it opens with SELECT, WITH, VALUES or EXPLAIN; anything else is refused.

` + "```" + `
anchors query "SELECT code, spec, line FROM rules WHERE proof <> 'proven'"
anchors query -f queries/report.sql
anchors query unproven-rules
anchors query --schema
anchors query --list
` + "```" + `

` + "`--json`" + ` prints ` + "`anchors.query/v1`" + `: ` + "`{protocol, columns, rows}`" + `. The MCP tool
` + "`query`" + ` takes a ` + "`name`" + ` and its ` + "`params`" + ` — or a ` + "`sql`" + ` statement — and answers the same.

## The cache, saved answers and the last answer

An answer is kept in ` + "`.anchors/query-cache/`" + ` and given again — without loading the map, in a
second where the first asking took many — while its inputs stand: the map, anchors.yaml, the
progress file, the last checks, ` + "`issues/`" + `, the saved answers it reads and Anchors itself.
A statement that calls ` + "`grep()`" + ` is asked each time, since it reads any file. ` + "`--fresh`" + `
asks again.

` + "`--save <name>`" + ` keeps an answer as the table ` + "`saved_<name>`" + `: a costly question asked once,
then joined by the next ones. The last answer is also written to ` + "`.anchors/query-last.txt`" + `:
read it again instead of asking again.

` + "```" + `
anchors query "SELECT code, unit FROM rules WHERE tests = 0" --save untested
anchors query "SELECT unit, count(*) FROM saved_untested GROUP BY unit"
` + "```" + `

## Named queries and parameters

A query the project asks often is a file: ` + "`queries/<name>.sql`" + ` (the folder is
` + "`query.dir`" + ` in anchors.yaml), run as ` + "`anchors query <name>`" + `. A parameter is ` + "`:name`" + ` in
the statement, given as ` + "`--param name=value`" + `. Versioned with the project, the query is
reviewed like code and an agent calls it by name instead of writing it again.

Anchors ships recipes under the same names (` + "`anchors query --list`" + `): unproven-rules,
rules-without-tests, blocking-findings, findings-by-gate, stale-judgments, open-tasks,
failing-tests, units-without-tests and grep. A project's query of the same name wins.

## The files' text: grep()

` + "`grep(pattern, glob)`" + ` reads the project's files (` + "`.git`" + `, ` + "`node_modules`" + `, ` + "`.anchors`" + `,
` + "`vendor`" + ` and hidden folders left out). The pattern is a regular expression (RE2); the glob
takes ` + "`*`" + ` within a folder, ` + "`**`" + ` across folders and ` + "`{a,b}`" + `. It answers a JSON array of
` + "`{file, line, text}`" + ` plus one field per named group of the pattern; read it with json_each:

` + "```sql" + `
-- the TODOs by unit
SELECT n.code, count(*) AS todos
FROM json_each(grep('TODO', '**/*.go')) j
JOIN nodes n ON n.id = j.value->>'file'
GROUP BY n.code ORDER BY todos DESC;

-- the versions the release notes name
SELECT j.value->>'file' AS file, j.value->>'v' AS version
FROM json_each(grep('^# v(?P<v>[0-9.]+)', 'release-notes/*.md')) j;
` + "```" + `

## More examples

` + "```sql" + `
-- the units with a rule no test carries
SELECT unit, count(*) AS rules FROM rules WHERE tests = 0 GROUP BY unit;

-- the code files no test reaches through the map
SELECT id FROM nodes WHERE kind = 'code'
  AND code NOT IN (SELECT code FROM nodes WHERE kind = 'test' AND code <> '');

-- the gates that barred in the last check, by layer
SELECT f.gate, n.layer, count(*) FROM findings f JOIN nodes n ON n.id = f.target
WHERE f.blocks = 1 GROUP BY f.gate, n.layer;

-- the open work of each demand, judgments and findings included
SELECT demand, sum(weight) FROM tasks WHERE state IN ('todo','doing') GROUP BY demand;
` + "```" + `

## The tables

`

// queryGuide is the guide with every table and column, as `anchors query --schema` prints them.
var queryGuide = queryGuideText + "```\n" + query.SchemaText() + "```\n"
