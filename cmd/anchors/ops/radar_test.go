// @anchors
//   code: RDTSR
//   ref: RDRAX

package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

const radarADR = "# ADR-0003\n\n```radar\nscale: { min: 1, max: 5 }\ncriteria:\n  - { name: A, weight: 3 }\n  - { name: B, weight: 2 }\n  - { name: C, weight: 1 }\noptions:\n  - { name: X, scores: { A: 4, B: 3, C: 4 }, evidence: { A: e, B: e, C: e } }\n  - { name: Y, scores: { A: 2, B: 2, C: 5 }, evidence: { A: e, B: e, C: e } }\nchosen: X\n```\n\n<!-- radar:start -->\n<!-- radar:end -->\n"

func TestRadarCmd(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("anchors.yaml", "version: 8\n")
	write("docs/adr/0003.md", radarADR)
	write("docs/adr/0004.md", strings.Replace(radarADR, "<!-- radar:start -->\n<!-- radar:end -->\n", "", 1))
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "docs/adr/0003.md", Kind: "adr"}, {ID: "docs/adr/0004.md", Kind: "adr"}}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	run := func() string {
		cmd := newRadarCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"--root", root})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	t.Run("RDRAX-B01: radar writes each ADR's table from its data between its markers, says the ADR with no markers, and writes nothing twice", func(t *testing.T) {
		out := run()
		b, _ := os.ReadFile(filepath.Join(root, "docs/adr/0003.md"))
		if !strings.Contains(out, "✓ docs/adr/0003.md: winner X, chosen X") || !strings.Contains(out, "⚠ docs/adr/0004.md: no <!-- radar:start -->") || !strings.Contains(string(b), "| A | 3 | 4 | 2 |") || !strings.Contains(string(b), "| **X** | Y |") {
			t.Errorf("%s\n%s", out, b)
		}
		if again := run(); !strings.Contains(again, "0 radar(s) written") {
			t.Errorf("a table already written is left: %s", again)
		}
	})
}

func TestRadarCmd_noMap(t *testing.T) {
	t.Run("RDRAX-E01: A map that cannot be read fails the command", func(t *testing.T) {})
	root := t.TempDir()
	cmd := newRadarCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--root", root})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "load the map") {
		t.Errorf("%v", err)
	}
}

func TestRadarCmd_chartAndRecalc(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("anchors.yaml", "version: 8\n")
	write("docs/adr/0003.md", strings.Replace(radarADR, "chosen: X", "chosen: X\nsvg: radar/ADR-0003.svg\ndecisive: A", 1))
	moved := strings.Replace(radarADR, "chosen: X", "chosen: Y", 1)
	write("docs/adr/0005.md", strings.Replace(moved, "# ADR-0003", "# ADR-0005", 1))
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "docs/adr/0003.md", Kind: "adr", Records: []scan.Record{{Code: "ADR-0003"}}},
		{ID: "docs/adr/0005.md", Kind: "adr", Records: []scan.Record{{Code: "ADR-0005"}}},
		{ID: "src/queue.go", Kind: mapx.KindCode, RecordCites: []string{"ADR-0005"}},
	}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := newRadarCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"--root", root}, args...))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	t.Run("RDRAX-B02: radar writes the chart a radar names with its svg, beside the table", func(t *testing.T) {
		run()
		b, err := os.ReadFile(filepath.Join(root, "docs/adr/radar/ADR-0003.svg"))
		if err != nil || !strings.HasPrefix(string(b), "<svg") || !strings.Contains(string(b), "<title>ADR-0003: ADR-0003</title>") {
			t.Errorf("%v %s", err, b)
		}
	})
	t.Run("RDRAX-B03: With --recalc it writes nothing, says each radar's winner, choice and sensitivity, and the decisions to revisit with the files that cite them", func(t *testing.T) {
		before, _ := os.ReadFile(filepath.Join(root, "docs/adr/0005.md"))
		out := run("--recalc")
		after, _ := os.ReadFile(filepath.Join(root, "docs/adr/0005.md"))
		for _, want := range []string{"docs/adr/0003.md: chosen X — keeps · equal weights: X · without A: X", "docs/adr/0005.md: chosen Y — MOVES to X", "cited by:\n    src/queue.go", "1 decision(s) to revisit"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in\n%s", want, out)
			}
		}
		if string(before) != string(after) {
			t.Error("--recalc writes nothing")
		}
	})
}
