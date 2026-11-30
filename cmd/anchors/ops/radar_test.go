// @anchors
//   code: RCTRD
//   ref: RDCMR

package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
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
	t.Run("RDCMR-B01: radar writes each ADR's table from its data between its markers, says the ADR with no markers, and writes nothing twice", func(t *testing.T) {
		out := run()
		b, _ := os.ReadFile(filepath.Join(root, "docs/adr/0003.md"))
		if !strings.Contains(out, "✓ docs/adr/0003.md: winner X, chosen X") || !strings.Contains(out, "⚠ docs/adr/0004.md: no <!-- radar:start -->") || !strings.Contains(string(b), "| A | 3 | 4 | 2 |") {
			t.Errorf("%s\n%s", out, b)
		}
		if again := run(); !strings.Contains(again, "0 radar table(s) written") {
			t.Errorf("a table already written is left: %s", again)
		}
	})
}

func TestRadarCmd_noMap(t *testing.T) {
	t.Run("RDCMR-E01: A map that cannot be read fails the command", func(t *testing.T) {})
	root := t.TempDir()
	cmd := newRadarCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"--root", root})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "load the map") {
		t.Errorf("%v", err)
	}
}
