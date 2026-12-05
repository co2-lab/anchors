// @anchors
//   code: JPTJR
//   ref: JRPLJ

package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const planDoctrine = "<!-- @anchors\n  code: INVTJ\n-->\n# Invites\n\n## Journey: acceptance\n\n" +
	"Entries: link, login\nDimensions:\n- account: none, confirmed\n- seat: individual, family\n\n" +
	"| Code | When | Decided by |\n| --- | --- | --- |\n" +
	"| `INVTJ-J01` | account=confirmed, seat=family | `SEATS-B04` |\n" +
	"| `INVTJ-J02` | entry=login, account=none | impossible: login asks an account |\n"

func TestJourneyPlan(t *testing.T) {
	t.Run("JRPLJ-B01: Open combinations are proposed as rows to decide", func(t *testing.T) {
		out := journeyPlanText(planDoctrine)
		if !strings.Contains(out, "combination(s) open") || !strings.Contains(out, "`INVTJ-J03`") || strings.Contains(out, "`INVTJ-J01`") ||
			!strings.Contains(out, "<the rules that decide it, or impossible: why>") {
			t.Errorf("%s", out)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "| `INVTJ-J") && (!strings.Contains(line, "entry=") || !strings.Contains(line, "account=") || !strings.Contains(line, "seat=")) {
				t.Errorf("a row fixes every dimension: %s", line)
			}
		}
	})
	t.Run("JRPLJ-B02: A journey with nothing open says so", func(t *testing.T) {
		all := planDoctrine + "| `INVTJ-J03` | seat=individual | `SEATS-B05` |\n| `INVTJ-J04` | account=none | `SEATS-B06` |\n"
		if out := journeyPlanText(all); !strings.Contains(out, "every combination is decided") {
			t.Errorf("%s", out)
		}
	})
	t.Run("JRPLJ-B03: A document with no journey says so", func(t *testing.T) {
		if out := journeyPlanText("# Nothing\n"); !strings.Contains(out, "no journey") || !strings.Contains(out, "anchors guide journey") {
			t.Errorf("%s", out)
		}
	})
	t.Run("JRPLJ-E01: A doctrine that cannot be read fails", func(t *testing.T) {
		root := t.TempDir()
		os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\n"), 0o644)
		if err, _ := runCmd(t, newJourneyPlanCmd(), "--root", root, "product/none.doctrine.md"); err == nil {
			t.Error("a doctrine that cannot be read fails")
		}
		os.MkdirAll(filepath.Join(root, "product"), 0o755)
		os.WriteFile(filepath.Join(root, "product", "invites.doctrine.md"), []byte(planDoctrine), 0o644)
		if err, out := runCmd(t, newJourneyPlanCmd(), "--root", root, "product/invites.doctrine.md"); err != nil || !strings.Contains(out, "INVTJ-J03") {
			t.Errorf("%v %s", err, out)
		}
	})
}
