// @anchors
//   code: CMGCN
//   ref: CNMDC

package gate

import (
	"bytes"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/shell"
)

// contract-generated: an artifact another source rules is the one its command prints.
//
// In `code` mode the project's command prints the contract from the code (`generate:`, the file
// as `$1`), and the file is committed: what the clients read is reviewed in the diff. A file that
// differs from what the command prints today is a contract the code no longer has. A data model
// is the same comparison either way: in `migrations` mode the command prints the schema the
// migrations produce and the DBML is its committed view; in `dbml` mode the DBML rules and the
// same command confronts the migrations with it.
func checkContractGenerated(content string, n mapx.Node, root string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	var l config.Layer
	if cfg != nil {
		l = cfg.Layers[n.Layer]
	}
	if l.Mode != "code" && l.Mode != "dbml" && l.Mode != "migrations" {
		mode := l.Mode
		if mode == "" {
			mode = "contract"
		}
		return Skip, i18n.T("gate.contract_generated.skip_mode", n.Layer, mode)
	}
	c, err := shell.Command(l.Generate, "generate", n.ID)
	if err != nil {
		return Pending, err.Error()
	}
	c.Dir = root
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return Pending, i18n.T("gate.contract_generated.command_failed", l.Generate, strings.TrimSpace(err.Error()+" "+stderr.String()))
	}
	if strings.TrimRight(string(out), "\n") != strings.TrimRight(content, "\n") {
		return Fail, i18n.T("gate.contract_generated.differs", n.ID, l.Generate)
	}
	return Pass, i18n.T("gate.contract_generated.ok", l.Generate)
}

// table-specified: every table of a data model names a spec.
//
// A table's code (its note or setting, read through the layer's selector) is the spec of the
// model it stores; the twin of its schema in the contract is twins-agree's.
func checkTableSpecified(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var tables []string
	for key := range n.Items {
		if strings.HasPrefix(key, "table:") {
			tables = append(tables, key)
		}
	}
	if len(tables) == 0 {
		return Skip, i18n.T("gate.table_specified.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	sort.Strings(tables)
	var unspecified []string
	for _, key := range tables {
		code := n.Items[key].Code
		if code == "" || specByCode(g, code) == nil {
			unspecified = append(unspecified, strings.TrimPrefix(key, "table:")+" ("+code+")")
		}
	}
	if len(unspecified) > 0 {
		return Fail, i18n.T("gate.table_specified.unspecified", strings.Join(unspecified, ", "))
	}
	return Pass, i18n.T("gate.table_specified.ok", len(tables))
}

// twins-agree: an item another artifact holds as a twin of a contract's agrees with it.
//
// A GraphQL type and the contract's schema of the same name, a table and the schema stored in it,
// describe one thing twice. A layer's selector says its items are twins of the contract's of a
// kind (`twin: schema`); each twin has the same fields as its namesake — the names, read from
// both files; their types are the contract tests'.
func checkTwinsAgree(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var twins []string
	for key, it := range n.Items {
		if it.Twin != "" {
			twins = append(twins, key)
		}
	}
	if len(twins) == 0 {
		return Skip, i18n.T("gate.twins_agree.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	sort.Strings(twins)
	var problems, unmatched []string
	for _, key := range twins {
		it := n.Items[key]
		_, name, _ := strings.Cut(key, ":")
		var other *mapx.Node
		for i := range g.Nodes {
			if g.Nodes[i].ID == n.ID {
				continue
			}
			if _, ok := g.Nodes[i].Items[it.Twin+":"+name]; ok {
				other = &g.Nodes[i]
				break
			}
		}
		if other == nil {
			unmatched = append(unmatched, name)
			continue
		}
		missing, extra := difference(other.Items[it.Twin+":"+name].Fields, it.Fields)
		if len(missing) > 0 || len(extra) > 0 {
			problems = append(problems, i18n.T("gate.twins_agree.differs", name, other.ID, strings.Join(missing, ", "), strings.Join(extra, ", ")))
		}
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	if len(unmatched) > 0 {
		return Diverge, i18n.T("gate.twins_agree.unmatched", strings.Join(unmatched, ", "))
	}
	return Pass, i18n.T("gate.twins_agree.ok", len(twins))
}

// difference is what want has and got lacks, and what got has and want lacks.
func difference(want, got []string) (missing, extra []string) {
	in := func(list []string, s string) bool {
		for _, x := range list {
			if x == s {
				return true
			}
		}
		return false
	}
	for _, w := range want {
		if !in(got, w) {
			missing = append(missing, w)
		}
	}
	for _, x := range got {
		if !in(want, x) {
			extra = append(extra, x)
		}
	}
	return missing, extra
}
