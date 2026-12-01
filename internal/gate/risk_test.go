// @anchors
//   code: RKTTS
//   ref: RSKGT

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// riskNode is a risks file whose records hold the given fields.
func riskNode(records ...scan.Record) mapx.Node {
	for i := range records {
		records[i].Kind = "risk"
	}
	return mapx.Node{ID: "docs/risks.md", Layer: "risks", Records: records}
}

func riskConfig(l config.Layer) *config.Config {
	l.Kind = "risk"
	if l.Columns == nil {
		l.Columns = map[string]string{"probability": "P", "impact": "I", "exposure": "E", "response": "Response", "owner": "Owner"}
	}
	return &config.Config{Layers: map[string]config.Layer{"risks": l, "decisions": {Kind: "decision", CodePattern: `D-\d+`}}}
}

func fields(kv ...string) map[string]string {
	out := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

func TestRiskExposureComputed(t *testing.T) {
	cfg := riskConfig(config.Layer{Scale: map[string]float64{"Baixa": 1, "alta": 3}})
	t.Run("RSKGT-B01: A risk's exposure is its probability times its impact, in numbers or words of the scale", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01", Fields: fields("probability", "2", "impact", "3", "exposure", "6")},
			scan.Record{Code: "R02", Fields: fields("probability", "baixa", "impact", "**Alta**", "exposure", "3")})
		if v, d := checkRiskExposureComputed("", n, "", nil, cfg); v != Pass {
			t.Errorf("%s %s", v, d)
		}
		if v, _ := checkRiskExposureComputed("", n, "", nil, riskConfig(config.Layer{Columns: map[string]string{"owner": "Owner"}})); v != Skip {
			t.Errorf("a layer naming no exposure column is skipped: %s", v)
		}
	})
	t.Run("RSKGT-E01: An exposure that is not the product, or a number that does not read, fails", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01", Fields: fields("probability", "2", "impact", "2", "exposure", "5")},
			scan.Record{Code: "R02", Fields: fields("probability", "often", "impact", "2", "exposure", "4")})
		v, d := checkRiskExposureComputed("", n, "", nil, cfg)
		if v != Fail || !strings.Contains(d, "R01") || !strings.Contains(d, "4") || !strings.Contains(d, "R02") {
			t.Errorf("%s %s", v, d)
		}
	})
}

func TestRiskOwned(t *testing.T) {
	t.Run("RSKGT-B02: Each risk is owned by a declared role; with no roles declared it is pending", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01", Fields: fields("owner", "sre")})
		if v, d := checkRiskOwned("", n, "", nil, riskConfig(config.Layer{Owners: []string{"SRE"}})); v != Pass {
			t.Errorf("%s %s", v, d)
		}
		if v, d := checkRiskOwned("", n, "", nil, riskConfig(config.Layer{})); v != Pending {
			t.Errorf("no roles declared: %s %s", v, d)
		}
	})
	t.Run("RSKGT-E02: A risk with no owner, or an undeclared one, fails", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01"}, scan.Record{Code: "R02", Fields: fields("owner", "Nobody")})
		v, d := checkRiskOwned("", n, "", nil, riskConfig(config.Layer{Owners: []string{"SRE"}}))
		if v != Fail || !strings.Contains(d, "R01") || !strings.Contains(d, "R02 (Nobody)") {
			t.Errorf("%s %s", v, d)
		}
	})
}

func TestRiskResponded(t *testing.T) {
	six := 6.0
	cfg := riskConfig(config.Layer{RespondAt: &six})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs/runbooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs/runbooks/dlq.md"), []byte("# DLQ\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "docs/decisions.md", Records: []scan.Record{{Code: "D-03", Kind: "decision", Status: "accepted"}}}}}
	t.Run("RSKGT-B03: An open risk at the threshold names its response, a record or a file it links to", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01", Fields: fields("exposure", "6", "response", "as D-03 says")},
			scan.Record{Code: "R02", Fields: fields("exposure", "6", "response", "the [runbook](runbooks/dlq.md)")},
			scan.Record{Code: "R03", Fields: fields("exposure", "4", "response", "prose")},
			scan.Record{Code: "R04", Status: "closed", Fields: fields("exposure", "9", "response", "prose")})
		if v, d := checkRiskResponded("", n, root, g, cfg); v != Pass || !strings.Contains(d, "2") {
			t.Errorf("%s %s", v, d)
		}
	})
	t.Run("RSKGT-E03: An open risk at the threshold whose response is prose alone fails", func(t *testing.T) {
		n := riskNode(scan.Record{Code: "R01", Fields: fields("exposure", "9", "response", "the [runbook](runbooks/none.md), see https://x")})
		if v, d := checkRiskResponded("", n, root, g, cfg); v != Fail || !strings.Contains(d, "R01") {
			t.Errorf("%s %s", v, d)
		}
	})
}

func TestRiskAcceptedDecided(t *testing.T) {
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "docs/decisions.md", Records: []scan.Record{
		{Code: "D-03", Kind: "decision", Status: "accepted"}, {Code: "D-04", Kind: "decision", Status: "proposed"}}}}}
	t.Run("RSKGT-B04: An accepted risk cites the accepted decision that accepts it", func(t *testing.T) {
		n := mapx.Node{ID: "docs/vulns.md", Records: []scan.Record{{Code: "V-17", Kind: "vulnerability", Status: "accepted", Cites: []string{"D-03"}}, {Code: "V-01", Status: "fixed"}}}
		if v, d := checkRiskAcceptedDecided("", n, "", g, nil); v != Pass {
			t.Errorf("%s %s", v, d)
		}
	})
	t.Run("RSKGT-E04: An accepted risk with no accepted decision fails", func(t *testing.T) {
		n := mapx.Node{ID: "docs/vulns.md", Records: []scan.Record{{Code: "V-17", Status: "accepted"}, {Code: "V-18", Status: "accepted", Cites: []string{"D-04"}}}}
		if v, d := checkRiskAcceptedDecided("", n, "", g, nil); v != Fail || !strings.Contains(d, "V-17, V-18") {
			t.Errorf("%s %s", v, d)
		}
	})
}

func TestThreatControlled(t *testing.T) {
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/auth.go", Kind: mapx.KindCode, RecordCites: []string{"T-1"}},
		{ID: "docs/security.md", Kind: "doc", RecordCites: []string{"T-2"}}}}
	t.Run("RSKGT-B05: A threat whose control is implemented is cited by the code", func(t *testing.T) {
		n := mapx.Node{ID: "docs/threats.md", Records: []scan.Record{{Code: "T-1", Status: "implemented"}, {Code: "T-3", Status: "planned"}}}
		if v, d := checkThreatControlled("", n, "", g, nil); v != Pass {
			t.Errorf("%s %s", v, d)
		}
	})
	t.Run("RSKGT-E05: A threat said implemented that no code cites diverges", func(t *testing.T) {
		n := mapx.Node{ID: "docs/threats.md", Records: []scan.Record{{Code: "T-2", Status: "tested"}}}
		if v, d := checkThreatControlled("", n, "", g, nil); v != Diverge || !strings.Contains(d, "T-2") {
			t.Errorf("%s %s", v, d)
		}
	})
}

func TestVulnerabilityDeadline(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	defer func(prev func() time.Time) { riskNow = prev }(riskNow)
	riskNow = func() time.Time { return now }
	days := func(n int) string { return now.AddDate(0, 0, -n).Format("2006-01-02") }
	cfg := &config.Config{Layers: map[string]config.Layer{"vulns": {Kind: "vulnerability",
		Columns:    map[string]string{"severity": "Severity", "found": "Found"},
		Severities: map[string]string{"Alta": "high", "média": "medium"},
		Deadlines:  map[string]string{"high": "30d", "medium": "90d"}}}}
	node := func(rs ...scan.Record) mapx.Node { return mapx.Node{ID: "docs/vulns.md", Layer: "vulns", Records: rs} }
	t.Run("RSKGT-B06: An open vulnerability inside its deadline passes", func(t *testing.T) {
		n := node(scan.Record{Code: "V-07", Fields: fields("severity", "alta", "found", days(10))},
			scan.Record{Code: "V-08", Fields: fields("severity", "low", "found", days(400))},
			scan.Record{Code: "V-01", Status: "fixed", Fields: fields("severity", "alta", "found", days(400))})
		if v, d := checkVulnerabilityDeadline("", n, t.TempDir(), nil, cfg); v != Pass {
			t.Errorf("%s %s", v, d)
		}
	})
	t.Run("RSKGT-E06: A vulnerability past its deadline fails when severe, and is pending otherwise or with no date", func(t *testing.T) {
		n := node(scan.Record{Code: "V-07", Fields: fields("severity", "Alta", "found", days(40))})
		if v, d := checkVulnerabilityDeadline("", n, t.TempDir(), nil, cfg); v != Fail || !strings.Contains(d, "V-07") || !strings.Contains(d, days(10)) {
			t.Errorf("%s %s", v, d)
		}
		n = node(scan.Record{Code: "V-09", Fields: fields("severity", "Média", "found", days(100))})
		if v, d := checkVulnerabilityDeadline("", n, t.TempDir(), nil, cfg); v != Pending || !strings.Contains(d, "V-09") {
			t.Errorf("%s %s", v, d)
		}
		n = node(scan.Record{Code: "V-10", Fields: fields("severity", "alta")})
		if v, d := checkVulnerabilityDeadline("", n, t.TempDir(), nil, cfg); v != Pending || !strings.Contains(d, "V-10") {
			t.Errorf("no date to count from: %s %s", v, d)
		}
	})
}

func TestDataClassHonouredIsAJudgment(t *testing.T) {
	t.Run("RSKGT-B07: data-class-honoured is a judgment on the data-class layers asking whether classified data leaks", func(t *testing.T) {})
	for _, g := range initx.DefaultGates(map[string]bool{"code": true}, false) {
		if g.Name == "data-class-honoured" {
			if !g.IsJudgment() || g.IsBlocking() || g.On[0] != "data-class" || !strings.Contains(g.Ask, "log") || !strings.Contains(g.Ask, "event") {
				t.Errorf("%+v", g)
			}
			return
		}
	}
	t.Error("data-class-honoured is not in the catalog")
}
