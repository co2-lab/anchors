// @anchors
//   code: MSTSM
//   ref: MSGTR

package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// measuredRepo is a repository with a requirements file, the code that realises RNF-02 committed,
// and a report.
func measuredRepo(t *testing.T, report string) string {
	t.Helper()
	root := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	for p, body := range map[string]string{"src/api.go": "// RNF-02\npackage api\n"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("commit", "-q", "-m", "api")
	if report != "" {
		p := filepath.Join(root, "load/k6.json")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
		future := time.Now().Add(time.Hour)
		if err := os.Chtimes(p, future, future); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const requirements = "| RNF-02 | 50 req/s |\n| RNF-03 | loss |\n| RF-01 | entry |\n\n<!-- @measure: RNF-02 report=load/k6.json field=rate >= 50 -->\n"

func reqFixture() (mapx.Node, *mapx.Graph, *config.Config) {
	n := mapx.Node{ID: "docs/req.md", Layer: "req", Records: []scan.Record{{Code: "RNF-02", Line: 1}, {Code: "RNF-03", Line: 2}, {Code: "RF-01", Line: 3}}}
	g := &mapx.Graph{Nodes: []mapx.Node{n, {ID: "src/api.go", Kind: mapx.KindCode, RecordCites: []string{"RNF-02"}}, {ID: "f.feature", Kind: mapx.KindFeature, RecordCites: []string{"RF-01"}}}}
	cfg := &config.Config{Layers: map[string]config.Layer{"req": {Kind: "requirement", CodePattern: `R[N]?F-\d+`, Measured: `RNF-\d+`, Accepted: `RF-\d+`}}}
	return n, g, cfg
}

func TestRequirementEvidenced(t *testing.T) {
	n, g, cfg := reqFixture()
	t.Run("MSGTR-B01: A measure whose report is there, newer than what realises the record, and meets its target passes", func(t *testing.T) {
		root := measuredRepo(t, `{"rate": 52}`)
		only := strings.Replace(requirements, "| RNF-03 | loss |\n", "", 1)
		one := n
		one.Records = []scan.Record{{Code: "RNF-02", Line: 1}}
		if v, msg := checkRequirementEvidenced(only, one, root, g, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("MSGTR-E01: A measured record with no measure, or a report missing or older than what realises it, is pending; a report missing the target fails", func(t *testing.T) {
		root := measuredRepo(t, "")
		v, msg := checkRequirementEvidenced(requirements, n, root, g, cfg)
		if v != Pending || !strings.Contains(msg, "RNF-03 has no @measure") || !strings.Contains(msg, "no report at load/k6.json") {
			t.Errorf("%s %s", v, msg)
		}
		root = measuredRepo(t, `{"rate": 42}`)
		if v, msg := checkRequirementEvidenced(requirements, n, root, g, cfg); v != Fail || !strings.Contains(msg, "42 >= 50 misses") {
			t.Errorf("%s %s", v, msg)
		}
		stale := filepath.Join(root, "load/k6.json")
		past := time.Now().Add(-24 * time.Hour)
		only := strings.Replace(requirements, "| RNF-03 | loss |\n", "", 1)
		one := n
		one.Records = []scan.Record{{Code: "RNF-02", Line: 1}}
		if err := os.WriteFile(stale, []byte(`{"rate": 60}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(stale, past, past); err != nil {
			t.Fatal(err)
		}
		if v, msg := checkRequirementEvidenced(only, one, root, g, cfg); v != Pending || !strings.Contains(msg, "older than the last change") {
			t.Errorf("stale: %s %s", v, msg)
		}
	})
}

func TestRequirementAccepted(t *testing.T) {
	n, g, cfg := reqFixture()
	t.Run("MSGTR-B02: Every record the layer says is accepted by a scenario is cited by a feature, or is pending naming it", func(t *testing.T) {
		if v, msg := checkRequirementAccepted("", n, "", g, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		n.Records = append(n.Records, scan.Record{Code: "RF-02", Line: 4})
		if v, msg := checkRequirementAccepted("", n, "", g, cfg); v != Pending || !strings.Contains(msg, "RF-02") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestTriggerFired(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lag.json"), []byte(`{"lag_seconds": 75}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Run("MSGTR-B03: A measurable trigger whose condition holds sends its record to be revisited; none holding passes; judged and never are not measured", func(t *testing.T) {
		v, msg := checkTriggerFired("@trigger: D-18 report=lag.json field=lag_seconds > 60\n@trigger: ADR-1 judged\n", mapx.Node{}, root, nil, nil)
		if v != Pending || !strings.Contains(msg, "D-18 to revisit: 75 > 60") {
			t.Errorf("%s %s", v, msg)
		}
		if v, _ := checkTriggerFired("@trigger: D-18 report=lag.json field=lag_seconds > 90\n", mapx.Node{}, root, nil, nil); v != Pass {
			t.Errorf("quiet: %s", v)
		}
		if v, _ := checkTriggerFired("@trigger: P-01 never\n", mapx.Node{}, root, nil, nil); v != Skip {
			t.Errorf("never: %s", v)
		}
	})
	t.Run("MSGTR-E02: A trigger that does not read, or a report without its field, fails", func(t *testing.T) {
		if v, _ := checkTriggerFired("@trigger: D-18 report=lag.json field=nothing > 60\n", mapx.Node{}, root, nil, nil); v != Fail {
			t.Errorf("%s", v)
		}
	})
}

func TestDecisionParameter(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "decisions.md"), []byte("| D-14 | Lote de 100 eventos na outbox |\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "decisions.md", Records: []scan.Record{{Code: "D-14", Line: 1}}}}}
	t.Run("MSGTR-B04: A value the code marks is the record's and the one the marked line, or the next, holds", func(t *testing.T) {
		for _, code := range []string{"// @param: D-14=100\nconst batch = 100\n", "const batch = 100 // @param: D-14=100\n"} {
			if v, msg := checkDecisionParameter(code, mapx.Node{}, root, g, nil); v != Pass {
				t.Errorf("%q: %s %s", code, v, msg)
			}
		}
	})
	t.Run("MSGTR-E03: A tuned constant, a mark the record does not say, or a record no map declares diverges or fails naming it", func(t *testing.T) {
		if v, msg := checkDecisionParameter("// @param: D-14=100\nconst batch = 200\n", mapx.Node{}, root, g, nil); v != Diverge || !strings.Contains(msg, "neither the line nor the next") {
			t.Errorf("tuned: %s %s", v, msg)
		}
		if v, msg := checkDecisionParameter("// @param: D-14=200\nconst batch = 200\n", mapx.Node{}, root, g, nil); v != Diverge || !strings.Contains(msg, "decisions.md does not say it") {
			t.Errorf("record: %s %s", v, msg)
		}
		if v, msg := checkDecisionParameter("// @param: D-99=1\nconst x = 1\n", mapx.Node{}, root, g, nil); v != Fail || !strings.Contains(msg, "D-99") {
			t.Errorf("no record: %s %s", v, msg)
		}
	})
}

func TestTriggerJudgedIsAJudgment(t *testing.T) {
	t.Run("MSGTR-B05: trigger-judged is a judgment on the ADRs and decisions whose question reads each judged trigger against the project", func(t *testing.T) {})
	for _, g := range initx.DefaultGates(map[string]bool{"code": true}, false) {
		if g.Name == "trigger-judged" {
			if !g.IsJudgment() || g.IsBlocking() || !strings.Contains(g.Ask, "judged") || !strings.Contains(g.Ask, "never") {
				t.Errorf("%+v", g)
			}
			return
		}
	}
	t.Error("trigger-judged is not in the catalog")
}

func TestRequirementEvidenced_headroom(t *testing.T) {
	t.Run("MSGTR-B06: A limit past its headroom fails or diverges before it breaks", func(t *testing.T) {
		n, g, cfg := reqFixture()
		n.Records = []scan.Record{{Code: "RNF-02", Line: 1}}
		doc := "| RNF-02 | env under 4 KB |\n\n<!-- @measure: RNF-02 report=load/k6.json field=rate <= 4096 warn_at=80% fail_at=90% -->\n"
		for _, c := range []struct {
			report string
			want   Verdict
			says   string
		}{{`{"rate": 3000}`, Pass, ""}, {`{"rate": 3500}`, Diverge, "85%"}, {`{"rate": 3800}`, Fail, "93%"}} {
			root := measuredRepo(t, c.report)
			if v, msg := checkRequirementEvidenced(doc, n, root, g, cfg); v != c.want || !strings.Contains(msg, c.says) {
				t.Errorf("%s: %v %s", c.report, v, msg)
			}
		}
	})
}
