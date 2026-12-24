// @anchors
//   code: CCTCA
//   ref: CDCNC

package gate

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testkit"
)

func goHeader(own, ref string) string {
	h := "// @anchors\n//   code: " + own + "\n"
	if ref != "" {
		h += "//   ref: " + ref + "\n"
	}
	return h + "\npackage src\n"
}

func TestCodeConforms_ownCode(t *testing.T) {
	cfg := testkit.WithComments(nil)
	node := mapx.Node{ID: "src/pay_flow.go", Kind: mapx.KindCode, Layer: "code"}
	gen := code.Generate("pay_flow code")
	t.Run("CDCNC-B01: An own code the generator gives for one of the file's names passes, and any other fails naming what it gives", func(t *testing.T) {
		if v, msg := checkCodeConforms(goHeader(gen, "PYFLW"), node, "", nil, cfg); v != Pass {
			t.Errorf("the generated code must pass: %v %s", v, msg)
		}
		varied := gen[:4] + string(rune('A'+(int(gen[4]-'A')+1)%26))
		if v, msg := checkCodeConforms(goHeader(varied, "PYFLW"), node, "", nil, cfg); v != Pass {
			t.Errorf("a collision's variation must pass: %s %v %s", varied, v, msg)
		}
		if v, msg := checkCodeConforms(goHeader(code.Generate("pay_flow"), "PYFLW"), node, "", nil, cfg); v != Pass {
			t.Errorf("the unit's name is a name too: %v %s", v, msg)
		}
		v, msg := checkCodeConforms(goHeader("ZZQQK", "PYFLW"), node, "", nil, cfg)
		if v != Fail || !strings.Contains(msg, "`ZZQQK`") || !strings.Contains(msg, "`"+gen+"`") || !strings.Contains(msg, "@code-chosen") {
			t.Errorf("a code by hand fails naming the generated one and the ways out: %v %s", v, msg)
		}
		spec := "<!-- @anchors\n  code: " + code.Generate("PaymentFlow") + "\n-->\n# PaymentFlow — pays\n"
		if v, msg := checkCodeConforms(spec, mapx.Node{ID: "src/pay_flow.spec.md", Kind: mapx.KindSpec, Layer: "spec"}, "", nil, cfg); v != Pass {
			t.Errorf("a markdown file's title is a name: %v %s", v, msg)
		}
		prefixed := testkit.WithComments(&config.Config{Layers: map[string]config.Layer{"code": {CodePrefix: "AU"}}})
		withPrefix := code.GenerateWithPrefix("pay_flow code", "AU")
		if v, msg := checkCodeConforms(goHeader(withPrefix, "PYFLW"), node, "", nil, prefixed); v != Pass {
			t.Errorf("a layer's module prefix is the generator's: %s %v %s", withPrefix, v, msg)
		}
	})
	t.Run("CDCNC-B02: A renamed file keeps the code it was born with", func(t *testing.T) {
		root := t.TempDir()
		git := func(args ...string) {
			cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
			cmd.Env = shell.WithoutRepoEnv(os.Environ())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		git("init", "-q")
		born := code.Generate("ledger code")
		content := goHeader(born, "LDGRL") + "\n// a body long enough for git to see the same file\nfunc Ledger() int { return 1 }\n"
		writeFile(t, root, "src/ledger.go", content)
		git("add", "-A")
		git("commit", "-qm", "born")
		git("mv", "src/ledger.go", "src/book.go")
		git("commit", "-qm", "renamed")
		n := mapx.Node{ID: "src/book.go", Kind: mapx.KindCode, Layer: "code"}
		if v, msg := checkCodeConforms(content, n, root, nil, cfg); v != Pass {
			t.Errorf("the name the file had is a name: %v %s", v, msg)
		}
		if v, _ := checkCodeConforms(content, n, "", nil, cfg); v != Fail {
			t.Error("without the history the code is not the new name's")
		}
	})
	t.Run("CDCNC-B03: @code-chosen with a reason waives the own code, and with none waives nothing", func(t *testing.T) {
		chosen := "// @anchors\n//   code: ZZQQK\n//   ref: PYFLW\n//   @code-chosen: reads as the product's name\n\npackage src\n"
		if v, msg := checkCodeConforms(chosen, node, "", nil, cfg); v != Pass {
			t.Errorf("a code chosen with a reason passes: %v %s", v, msg)
		}
		bare := "// @anchors\n//   code: ZZQQK\n//   ref: PYFLW\n//   @code-chosen\n\npackage src\n"
		if v, msg := checkCodeConforms(bare, node, "", nil, cfg); v != Fail || !strings.Contains(msg, "no reason") {
			t.Errorf("a bare waiver waives nothing, saying so: %v %s", v, msg)
		}
	})
	t.Run("CDCNC-B04: A code of no declared shape is header-valid's, and a file with no header still has its sub-codes read", func(t *testing.T) {
		if v, msg := checkCodeConforms(goHeader("foo-1", ""), node, "", nil, cfg); v != Pass {
			t.Errorf("a malformed own code is not charged twice: %v %s", v, msg)
		}
		g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/pay_flow.spec.md", Kind: mapx.KindSpec, Code: "PYFLW"}}}
		if v, _ := checkCodeConforms("package src\n// PYFLW-B1\n", node, "", g, cfg); v != Fail {
			t.Error("a file with no header still has its sub-codes read")
		}
	})
	t.Run("CDCNC-B07: A binary file leaves without a verdict", func(t *testing.T) {
		if v, _ := checkCodeConforms("\x89PNG\x00\x00", mapx.Node{ID: "a.png"}, "", nil, cfg); v != Skip {
			t.Errorf("a binary: %v", v)
		}
	})
}

func TestCodeConforms_subCodes(t *testing.T) {
	cfg := testkit.WithComments(nil)
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/widget.spec.md", Kind: mapx.KindSpec, Code: "WDGTX"},
		{ID: "src/other.spec.md", Kind: mapx.KindSpec, Code: "THRXX"},
	}}
	feature := mapx.Node{ID: "src/widget.feature", Kind: mapx.KindFeature, Code: "WDGTX"}
	t.Run("CDCNC-B05: A sub-code of a unit out of the grammar fails, naming it, its line and what leaves", func(t *testing.T) {
		text := "@WDGTX-B01 @WDGTX-B01#02 @WDGTX-R0001 @WDGTX-B100 @WDGTX-B999#03\n@WDGTX-B1\n@WDGTX-B01#2\nwdgtx-B01 WDGTX-b02 WDGTX-B003 WDGTX-ABC01 WDGTX-B1000\nSHA-B256 UTF-B8 NOTAU-B1\n"
		v, msg := checkCodeConforms(text, feature, "", g, cfg)
		if v != Fail {
			t.Fatalf("malformed sub-codes must fail: %v", v)
		}
		for _, want := range []string{"`WDGTX-B1` (line 2)", "not `1`", "`WDGTX-B01#2` (line 3)", "not `#2`", "`wdgtx-B01` (line 4)", "upper case",
			"`WDGTX-b02`", "one or two upper-case letters", "`WDGTX-B003`", "not `003`", "`WDGTX-ABC01`", "`WDGTX-B1000`"} {
			if !strings.Contains(msg, want) {
				t.Errorf("want %q in:\n%s", want, msg)
			}
		}
		for _, not := range []string{"`WDGTX-B01`", "`WDGTX-B01#02`", "`WDGTX-R0001`", "`WDGTX-B100`", "`WDGTX-B999#03`", "SHA-B256", "UTF-B8", "NOTAU-B1"} {
			if strings.Contains(msg, not) {
				t.Errorf("%s is no finding:\n%s", not, msg)
			}
		}
	})
	t.Run("CDCNC-B06: A spec defining a rule under another unit's code fails, naming it and its own unit", func(t *testing.T) {
		spec := "<!-- @anchors\n  code: WDGTX\n-->\n# Widget\n\n| `WDGTX-B01` | its own, citing THRXX-B01 |\n| `THRXX-B02` | defined here |\n"
		v, msg := checkCodeConforms(spec, mapx.Node{ID: "src/widget.spec.md", Kind: mapx.KindSpec, Code: "WDGTX"}, "", g, cfg)
		if v != Fail || !strings.Contains(msg, "`THRXX-B02` (line 7)") || !strings.Contains(msg, "`WDGTX`") || strings.Contains(msg, "THRXX-B01") {
			t.Errorf("only the rule defined under another unit is named: %v %s", v, msg)
		}
	})
}

func TestCodeConforms_onlyTheChanged(t *testing.T) {
	t.Run("CDCNC-B13: An incremental check judges only the files the change edited", func(t *testing.T) {})
	node := mapx.Node{ID: "src/pay_flow.go", Kind: mapx.KindCode, Layer: "code"}
	cfg := testkit.WithComments(nil)
	cfg.Alterados = []string{"src/other.go"}
	if v, msg := checkCodeConforms(goHeader("ZZQQK", "PYFLW"), node, "", nil, cfg); v != Skip || !strings.Contains(msg, "did not edit") {
		t.Errorf("a file of the radius the change did not edit is skipped: %v %s", v, msg)
	}
	cfg.Alterados = []string{"src/other.go", "src/pay_flow.go"}
	if v, _ := checkCodeConforms(goHeader("ZZQQK", "PYFLW"), node, "", nil, cfg); v != Fail {
		t.Errorf("a changed file is judged: %v", v)
	}
	cfg.Alterados = nil
	if v, _ := checkCodeConforms(goHeader("ZZQQK", "PYFLW"), node, "", nil, cfg); v != Fail {
		t.Errorf("with no file named (--all) every file is judged: %v", v)
	}
}

func TestCodeConforms_generatedAndLinks(t *testing.T) {
	cfg := testkit.WithComments(nil)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/widget.spec.md", Kind: mapx.KindSpec, Code: "WDGTX"}}}
	doc := mapx.Node{ID: "docs/rules.md", Kind: mapx.KindDoc}
	t.Run("CDCNC-B14: A file anchors docs build generated is not judged", func(t *testing.T) {
		text := "<!-- anchors:generated from doct/rules.md.tmpl — inputs:0123456789abcdef — DO NOT EDIT: run `anchors docs build` -->\n\nWDGTX-B1\n"
		if v, msg := checkCodeConforms(text, doc, "", g, cfg); v != Skip || !strings.Contains(msg, "docs build") {
			t.Errorf("a generated doc is skipped: %v %s", v, msg)
		}
		root := t.TempDir()
		writeFile(t, root, "docs/rules.md", text)
		writeFile(t, root, "docs/notes.md", "WDGTX-B1\n")
		pg := &mapx.Graph{Nodes: append(append([]mapx.Node{}, g.Nodes...), doc, mapx.Node{ID: "docs/notes.md", Kind: mapx.KindDoc})}
		for _, f := range PlanCodeFixes(root, cfg, pg) {
			if f.Path == "docs/rules.md" {
				t.Errorf("no fix is planned in a generated doc: %+v", f)
			}
		}
		if fs := PlanCodeFixes(root, cfg, pg); len(fs) == 0 {
			t.Error("a hand-written doc still gets its fix")
		}
	})
	t.Run("CDCNC-B15: A link's destination is not read for codes", func(t *testing.T) {
		text := "- [the rule](layers/widget.md#wdgtx-b0101--the-rule) `WDGTX-B01#01`\n[ref]: layers/widget.md#wdgtx-s01\n- [WDGTX-B1 typo](x.md#wdgtx-b1)\n"
		v, msg := checkCodeConforms(text, doc, "", g, cfg)
		if v != Fail || !strings.Contains(msg, "`WDGTX-B1` (line 3)") || strings.Contains(msg, "wdgtx-b0101") || strings.Contains(msg, "wdgtx-s01") || strings.Contains(msg, "`wdgtx-b1`") {
			t.Errorf("only the code in the link's text is named: %v %s", v, msg)
		}
	})
}

func TestCodeConforms_genericClimb(t *testing.T) {
	t.Run("CDCNC-B16: A generic file name passes with a code of the climb, and the fix climbs too", func(t *testing.T) {})
	cfg := testkit.WithComments(&config.Config{Dialect: &config.Dialect{GenericBasenames: []string{"handler"}}})
	p1, p2 := "functions/job-status/handler.feature", "functions/job-state/handler.feature"
	c1 := code.GenericCandidates(p1, "", code.Slots)
	node := mapx.Node{ID: p1, Kind: mapx.KindFeature, Layer: "feature"}
	feat := func(own string) string { return "# @anchors\n#   code: " + own + "\n#   ref: JBSTS\n" }
	if v, msg := checkCodeConforms(feat(c1[1]), node, "", nil, cfg); v != Pass {
		t.Errorf("a climbed code passes: %s %v %s", c1[1], v, msg)
	}
	root := t.TempDir()
	writeFile(t, root, p1, feat("ZZQQK"))
	writeFile(t, root, p2, feat("ZZQQW"))
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "functions/job-status/handler.spec.md", Kind: mapx.KindSpec, Code: c1[0], FileCode: c1[0], Layer: "spec"},
		node, {ID: p2, Kind: mapx.KindFeature, Layer: "feature"},
	}}
	got := map[string]string{}
	for _, f := range PlanCodeFixes(root, cfg, g) {
		if f.Kind == "own" {
			got[f.Path] = f.New
		}
	}
	if got[p1] == "" || got[p2] == "" || got[p1] == got[p2] || got[p1] == c1[0] {
		t.Errorf("each file gets a distinct free code of its climb: %v", got)
	}
}

func TestPlanCodeFixes_sharedOwnCode(t *testing.T) {
	t.Run("CDCNC-B11: What no rule can fix is given no code, with what a person decides", func(t *testing.T) {})
	cfg := testkit.WithComments(nil)
	root := t.TempDir()
	writeFile(t, root, "src/a.go", goHeader("ZZQQK", "PYFLW"))
	writeFile(t, root, "src/b.go", goHeader("ZZQQK", "PYFLW"))
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/a.go", Kind: mapx.KindCode, FileCode: "ZZQQK", Layer: "code"},
		{ID: "src/b.go", Kind: mapx.KindCode, FileCode: "ZZQQK", Layer: "code"},
	}}
	fixes := PlanCodeFixes(root, cfg, g)
	if len(fixes) != 2 {
		t.Fatalf("both files are listed: %+v", fixes)
	}
	for _, f := range fixes {
		other := "src/b.go"
		if f.Path == "src/b.go" {
			other = "src/a.go"
		}
		if f.New != "" || !strings.Contains(f.Why, other) {
			t.Errorf("a code more than one file holds is left to judgment, naming the others: %+v", f)
		}
	}
}

func TestCodeConforms_inherited(t *testing.T) {
	t.Run("CDCNC-B17: A changed file is charged only for the codes the change wrote", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		cmd.Env = shell.WithoutRepoEnv(os.Environ())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	old := goHeader("ZZQQK", "PYFLW") + "// cites PYFLW-B1 the old way\nfunc A() {}\n"
	writeFile(t, root, "src/pay_flow.go", old)
	git("add", "-A")
	git("commit", "-qm", "legacy")
	cfg := testkit.WithComments(nil)
	cfg.Alterados = []string{"src/pay_flow.go"}
	cfg.ChangedBase = "HEAD"
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/pay_flow.spec.md", Kind: mapx.KindSpec, Code: "PYFLW"}}}
	node := mapx.Node{ID: "src/pay_flow.go", Kind: mapx.KindCode, Layer: "code"}
	edited := strings.Replace(old, "the old way", "as it was", 1)
	if v, msg := checkCodeConforms(edited, node, root, g, cfg); v != Pass {
		t.Errorf("a word edited charges nothing inherited: %v %s", v, msg)
	}
	added := edited + "// and PYFLW-B2#1\n"
	if v, msg := checkCodeConforms(added, node, root, g, cfg); v != Fail || !strings.Contains(msg, "PYFLW-B2#1") || strings.Contains(msg, "PYFLW-B1") || strings.Contains(msg, "ZZQQK") {
		t.Errorf("only the added sub-code is charged: %v %s", v, msg)
	}
	recoded := strings.Replace(edited, "ZZQQK", "ZZQQW", 1)
	if v, msg := checkCodeConforms(recoded, node, root, g, cfg); v != Fail || !strings.Contains(msg, "ZZQQW") {
		t.Errorf("an own code the change wrote is charged: %v %s", v, msg)
	}
	cfg.ChangedBase = ""
	cfg.Alterados = nil
	if v, msg := checkCodeConforms(edited, node, root, g, cfg); v != Fail || !strings.Contains(msg, "ZZQQK") || !strings.Contains(msg, "PYFLW-B1") {
		t.Errorf("--all judges what the file holds: %v %s", v, msg)
	}
}

func TestCodeConforms_implicitInCatalog(t *testing.T) {
	t.Run("CDCNC-B08: The gate runs undeclared, from the catalog", func(t *testing.T) {
		found := false
		for _, n := range config.ImplicitGates {
			found = found || n == "code-conforms"
		}
		if !found {
			t.Error("code-conforms must be an implicit gate")
		}
		if _, ok := checkersWithGraph["code-conforms"]; !ok {
			t.Error("the check must be registered")
		}
	})
}

func TestPlanCodeFixes(t *testing.T) {
	cfg := testkit.WithComments(nil)
	root := t.TempDir()
	widgetSpec := "<!-- @anchors\n  code: PQRST\n-->\n# Widget\n\n| `PQRST-B01` | one |\n| `PQRST-B1` | another |\n| `PQRST-b02` | lower |\n| `PQRST-B1000` | past 999 |\n| `PQRST-B007` | a leading zero |\n| `THRXX-B02` | foreign |\n"
	writeFile(t, root, "src/widget.spec.md", widgetSpec)
	writeFile(t, root, "src/widget.feature", "# @anchors\n#   code: QQQQQ\n#   ref: PQRST\n@PQRST-B01#2\n@PQRST-B1\n")
	writeFile(t, root, "src/widget.go", "// @anchors\n//   code: PQRST\n//   ref: PQRST\n\npackage src\n")
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/widget.spec.md", Kind: mapx.KindSpec, Code: "PQRST", FileCode: "PQRST", Layer: "spec"},
		{ID: "src/widget.feature", Kind: mapx.KindFeature, Code: "PQRST", FileCode: "QQQQQ", Layer: "feature"},
		{ID: "src/widget.go", Kind: mapx.KindCode, Code: "PQRST", FileCode: "PQRST", Layer: "code"},
		{ID: "src/other.spec.md", Kind: mapx.KindSpec, Code: "THRXX", FileCode: "THRXX", Layer: "spec"},
	}}
	fixes := PlanCodeFixes(root, cfg, g)
	find := func(path, old string) *CodeFix {
		for i := range fixes {
			if fixes[i].Path == path && fixes[i].Old == old {
				return &fixes[i]
			}
		}
		return nil
	}
	t.Run("CDCNC-B09: An own code is given the generator's code for the file now, unique, and an owner's fix is the unit's", func(t *testing.T) {
		spec := find("src/widget.spec.md", "PQRST")
		if spec == nil || spec.New != code.Generate("widget") || !spec.Unit {
			t.Errorf("the spec's code comes from its unit's name and renames the unit: %+v", spec)
		}
		f := find("src/widget.feature", "QQQQQ")
		if f == nil || f.New == "" || f.Unit || spec != nil && f.New == spec.New {
			t.Errorf("the feature's own code comes from its name and type, unique: %+v", f)
		}
	})
	t.Run("CDCNC-B10: A malformed sub-code is given the code it stands for", func(t *testing.T) {
		if f := find("src/widget.spec.md", "PQRST-B007"); f == nil || f.New != "PQRST-B07" {
			t.Errorf("a leading zero is dropped: %+v", f)
		}
		for path, pair := range map[string][2]string{"src/widget.spec.md": {"PQRST-b02", "PQRST-B02"}, "src/widget.feature": {"PQRST-B01#2", "PQRST-B01#02"}} {
			if f := find(path, pair[0]); f == nil || f.New != pair[1] {
				t.Errorf("%s: %+v", pair[0], f)
			}
		}
	})
	t.Run("CDCNC-B11: What no rule can fix is given no code, with what a person decides", func(t *testing.T) {
		for _, c := range []struct{ path, old, why string }{
			{"src/widget.spec.md", "PQRST-B1000", "three digits"},
			{"src/widget.spec.md", "PQRST-B1", "merge two rules"},
			{"src/widget.feature", "PQRST-B1", "merge two rules"},
			{"src/widget.spec.md", "THRXX-B02", "another unit"},
			{"src/widget.go", "PQRST", "unit's code"},
		} {
			if f := find(c.path, c.old); f == nil || f.New != "" || !strings.Contains(f.Why, c.why) {
				t.Errorf("%s %s: want no fix saying %q, got %+v", c.path, c.old, c.why, f)
			}
		}
	})
	t.Run("CDCNC-B12: RewriteSubCodes rewrites only the tokens it is given", func(t *testing.T) {
		out, n := RewriteSubCodes("@PQRST-B01#2 @PQRST-B1 PQRST-b02", map[string]string{"PQRST-B01#2": "PQRST-B01#02", "PQRST-b02": "PQRST-B02"})
		if n != 2 || out != "@PQRST-B01#02 @PQRST-B1 PQRST-B02" {
			t.Errorf("%d %q", n, out)
		}
	})
}

func TestCodeConforms_offersFreeCodes(t *testing.T) {
	t.Run("CDCNC-B18: The codes offered are free: not another file's, and not the unit's to a file of a unit with a spec", func(t *testing.T) {})
	cfg := testkit.WithComments(nil)
	unitCode := code.Generate("pay_flow")
	node := mapx.Node{ID: "src/pay_flow.go", Kind: mapx.KindCode, Layer: "code", Code: "ZZQQX"}
	g := &mapx.Graph{Nodes: []mapx.Node{node,
		{ID: "src/pay_flow.spec.md", Kind: mapx.KindSpec, Layer: "spec", Code: "ZZQQX", FileCode: "ZZQQX"}}}
	_, msg := checkCodeConforms(goHeader("ZZQQK", "ZZQQX"), node, "", g, cfg)
	if strings.Contains(msg, "`"+unitCode+"`") || !strings.Contains(msg, "`"+code.Generate("pay_flow code")+"`") {
		t.Errorf("a code file of a unit with a spec is not offered the unit's code: %s", msg)
	}
	taken := code.Generate("pay_flow code")
	g.Nodes = append(g.Nodes, mapx.Node{ID: "src/other.go", Kind: mapx.KindCode, FileCode: taken})
	if _, msg := checkCodeConforms(goHeader("ZZQQK", "ZZQQX"), node, "", g, cfg); strings.Contains(msg, "`"+taken+"`") {
		t.Errorf("a code another file carries is not offered: %s", msg)
	}
	alone := mapx.Node{ID: "src/pay_flow.go", Kind: mapx.KindCode, Layer: "code"}
	if _, msg := checkCodeConforms(goHeader("ZZQQK", ""), alone, "", &mapx.Graph{Nodes: []mapx.Node{alone}}, cfg); !strings.Contains(msg, "`"+unitCode+"`") {
		t.Errorf("a unit with no spec is still offered its name's code: %s", msg)
	}
}

func TestCodeConforms_stemForm(t *testing.T) {
	t.Run("CDCNC-B19: A code in stem form conforms", func(t *testing.T) {
		cfg := testkit.WithComments(nil)
		hook := mapx.Node{ID: "src/hooks/useAdminCommand.ts", Kind: mapx.KindCode, Layer: "admin-hook"}
		for _, c := range []string{"UCMHK", "UADCH", "UCMAH"} {
			if v, msg := checkCodeConforms(goHeader(c, "UCMSP"), hook, "", nil, cfg); v != Pass {
				t.Errorf("%s — the unit's stem and the type's letters — conforms: %v %s", c, v, msg)
			}
		}
		vr := mapx.Node{ID: "src/screens/Audit.vr.test.go", Kind: mapx.KindTest, Layer: "test"}
		if v, msg := checkCodeConforms(goHeader("ADTVR", "ADTSP"), vr, "", nil, cfg); v != Pass {
			t.Errorf("the letters of the suffix the name carries conform: %v %s", v, msg)
		}
		for _, c := range []string{"SIDHK", "UCMZZ"} {
			if v, _ := checkCodeConforms(goHeader(c, "UCMSP"), hook, "", nil, cfg); v != Fail {
				t.Errorf("%s — a letter the name or the type does not have — fails", c)
			}
		}
	})
}

func TestPlanCodeFixes_aStemPerUnit(t *testing.T) {
	t.Run("CDCNC-B20: The fix gives each unit a stem of its own", func(t *testing.T) {})
	cfg := testkit.WithComments(nil)
	root := t.TempDir()
	var nodes []mapx.Node
	for _, u := range []string{"useAdminCommand", "useAdminConfig", "useAwaitingCommands"} {
		for _, f := range []struct{ ext, layer string }{{".go", "admin-hook"}, {".feature", "feature"}, {"_test.go", "test"}} {
			id := "src/hooks/" + u + f.ext
			kind := mapx.KindCode
			body := goHeader("ZQZQZ", "QZQZQ")
			if f.layer == "feature" {
				kind, body = mapx.KindFeature, "# @anchors\n#   code: ZQZQZ\n#   ref: QZQZQ\n"
			}
			if f.layer == "test" {
				kind = mapx.KindTest
			}
			own := fmt.Sprintf("ZQX%02d", len(nodes))
			writeFile(t, root, id, strings.Replace(body, "ZQZQZ", own, 1))
			nodes = append(nodes, mapx.Node{ID: id, Kind: kind, Layer: f.layer, Code: "QZQZQ", FileCode: own})
		}
	}
	// a unit elsewhere already holds the stem the first name gives
	nodes = append(nodes, mapx.Node{ID: "src/other/x.go", Kind: mapx.KindCode, Layer: "code", FileCode: "UACXX"})
	fixes := PlanCodeFixes(root, cfg, &mapx.Graph{Nodes: nodes})
	stemOf := map[string]string{}
	for _, f := range fixes {
		if f.Kind != "own" || f.New == "" {
			t.Errorf("each file is given a code: %+v", f)
			continue
		}
		u := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(path.Base(f.Path), ".go"), ".feature"), "_test")
		if s, ok := stemOf[u]; ok && s != f.New[:3] {
			t.Errorf("the files of %s share one stem: %s and %s", u, s, f.New)
		}
		stemOf[u] = f.New[:3]
	}
	seen := map[string]string{}
	for u, s := range stemOf {
		if s == "UAC" {
			t.Errorf("%s took the stem another unit's code begins with", u)
		}
		if o, dup := seen[s]; dup {
			t.Errorf("%s and %s share the stem %s", u, o, s)
		}
		seen[s] = u
	}
	if len(stemOf) != 3 {
		t.Fatalf("three units: %v (%+v)", stemOf, fixes)
	}
}

func TestUniqueStem(t *testing.T) {
	t.Run("CDCNC-B21: With codes.unique_stem, a stem another unit keeps diverges and the fix rewrites it", func(t *testing.T) {})
	root := t.TempDir()
	var nodes []mapx.Node
	for _, f := range []struct{ id, code string }{{"src/hooks/useAdminCommand.feature", "UACFT"}, {"src/hooks/useAdminConfig.feature", "UACFE"}} {
		body := "# @anchors\n#   code: " + f.code + "\n#   ref: QZQZQ\n"
		writeFile(t, root, f.id, body)
		nodes = append(nodes, mapx.Node{ID: f.id, Kind: mapx.KindFeature, Layer: "feature", Code: "QZQZQ", FileCode: f.code})
	}
	g := &mapx.Graph{Nodes: nodes}
	off := testkit.WithComments(nil)
	on := testkit.WithComments(nil)
	on.Codes = &config.CodesConfig{UniqueStem: true}
	content := "# @anchors\n#   code: UACFE\n#   ref: QZQZQ\n"
	if v, msg := checkCodeConforms(content, nodes[1], root, g, off); v != Pass {
		t.Errorf("off, a shared stem passes: %s %s", v, msg)
	}
	v, msg := checkCodeConforms(content, nodes[1], root, g, on)
	if v != Diverge || !strings.Contains(msg, "useAdminCommand") {
		t.Errorf("on, the second unit's code diverges, naming the unit that keeps the stem: %s %s", v, msg)
	}
	if v, _ := checkCodeConforms("# @anchors\n#   code: UACFT\n#   ref: QZQZQ\n", nodes[0], root, g, on); v != Pass {
		t.Errorf("the unit that keeps the stem passes: %s", v)
	}
	if len(PlanCodeFixes(root, off, g)) != 0 {
		t.Error("off, the fix rewrites nothing")
	}
	fixes := PlanCodeFixes(root, on, g)
	if len(fixes) != 1 || fixes[0].Path != nodes[1].ID || fixes[0].New == "" || strings.HasPrefix(fixes[0].New, "UAC") {
		t.Errorf("on, the fix gives the second unit a stem of its own: %+v", fixes)
	}
}
