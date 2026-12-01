// @anchors
//   code: DRTDA
//   ref: DCRCD

package scan

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func TestExtractRecords(t *testing.T) {
	log := config.Layer{Kind: "decision", CodePattern: `D-\d+`, Statuses: map[string]string{"aceita": "accepted", "substituída": "superseded"}}
	adr := config.Layer{Kind: "adr", CodePattern: `ADR-\d{4}`}
	t.Run("DCRCD-B01: A log's rows whose first cell is a code are records, with the status in the project's words, the successor of a superseded one and why one is realised by no code", func(t *testing.T) {
		text := "# Decisões\n\n| Código | Decisão | Status |\n| --- | --- | --- |\n| D-14 | lote de 100 | aceita |\n| D-15 | espera de 200 ms | substituída por D-21 |\n| D-16 | revisão semanal @no-code: processo do time | aceita |\n| x | not a code | aceita |\n"
		rs := extractRecords([]byte(text), log)
		if len(rs) != 3 || rs[0].Code != "D-14" || rs[0].Status != "accepted" || rs[0].Kind != "decision" || rs[0].Line != 5 {
			t.Fatalf("%+v", rs)
		}
		if rs[1].Status != "superseded" || rs[1].Successor != "D-21" || rs[2].NoCode != "processo do time" {
			t.Errorf("successor and no-code: %+v", rs)
		}
	})
	t.Run("DCRCD-B02: A document whose title names a code is one record, its status and successor read from its text", func(t *testing.T) {
		text := "# ADR-0011: tenant isolation by row-level security\n\n**Status:** Superseded by ADR-0015\n\nWe chose…\n"
		rs := extractRecords([]byte(text), adr)
		if len(rs) != 1 || rs[0].Code != "ADR-0011" || rs[0].Status != "superseded" || rs[0].Successor != "ADR-0015" {
			t.Errorf("%+v", rs)
		}
		if extractRecords([]byte(text), config.Layer{Kind: "doc"}) != nil {
			t.Error("a layer with no code pattern has no records")
		}
	})
	t.Run("DCRCD-B03: The record codes a file names, by every record layer's pattern, are its citations; a record file's own codes are not", func(t *testing.T) {
		cfg := &config.Config{Layers: map[string]config.Layer{"decisions": log, "adrs": adr}}
		cites := recordCites([]byte("// D-14: batch of 100, as ADR-0011 says; D-14 again\n"), nil, cfg)
		if strings.Join(cites, ",") != "ADR-0011,D-14" {
			t.Errorf("%v", cites)
		}
		own := []Record{{Code: "ADR-0011"}}
		if c := recordCites([]byte("# ADR-0011\nSupersedes ADR-0003\n"), own, cfg); strings.Join(c, ",") != "ADR-0003" {
			t.Errorf("the record's own code is not a citation: %v", c)
		}
	})
	t.Run("DCRCD-B04: A layer that names its columns reads each field under its header, its status from its column, and the row's citations", func(t *testing.T) {
		risks := config.Layer{Kind: "risk", CodePattern: `R\d{2}`, Statuses: map[string]string{"aberto": "open"},
			Columns: map[string]string{"probability": "Prob.", "impact": "Impacto", "exposure": "Exposição", "owner": "Dono", "status": "Situação"}}
		decisions := config.Layer{Kind: "decision", CodePattern: `D-\d+`}
		text := "| ID | Risco | **Prob.** | Impacto | Exposição | Resposta | Dono | Situação |\n|---|---|---:|---:|---:|---|---|---|\n| R01 | accepted risk | 2 | 3 | 6 | aceito pela D-03 | SRE | aberto |\n"
		rs := extractRecords([]byte(text), risks)
		if len(rs) != 1 || rs[0].Fields["probability"] != "2" || rs[0].Fields["exposure"] != "6" || rs[0].Fields["owner"] != "SRE" || rs[0].Status != "open" {
			t.Fatalf("%+v", rs)
		}
		rowCites([]byte(text), rs, &config.Config{Layers: map[string]config.Layer{"risks": risks, "decisions": decisions}})
		if strings.Join(rs[0].Cites, ",") != "D-03" {
			t.Errorf("the row's citations: %v", rs[0].Cites)
		}
	})
	t.Run("DCRCD-B05: Each kind of record has its own canonical statuses", func(t *testing.T) {
		vulns := config.Layer{Kind: "vulnerability", CodePattern: `V-\d{2}`, Statuses: map[string]string{"corrigida": "fixed", "aberta": "open"}}
		rs := extractRecords([]byte("| V-01 | x | Corrigida |\n| V-02 | y | Aberta |\n"), vulns)
		if len(rs) != 2 || rs[0].Status != "fixed" || rs[1].Status != "open" {
			t.Errorf("%+v", rs)
		}
		if strings.Join(StatusesOf("risk"), ",") != "open,mitigated,accepted,closed" || StatusesOf("decision")[0] != "proposed" {
			t.Errorf("%v %v", StatusesOf("risk"), StatusesOf("decision"))
		}
	})
}
