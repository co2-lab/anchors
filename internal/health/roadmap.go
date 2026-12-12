// @anchors
//   code: RDINR
//   ref: RDHLT

package health

import (
	"os"
	"path/filepath"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/roadmap"
)

// checkRoadmapDates warns of a plan date that is no date: `anchors roadmap` leaves it out, and
// the plan is drawn with no target its author thinks it has.
func checkRoadmapDates(g *mapx.Graph, root string) []Finding {
	if g == nil || root == "" {
		return nil
	}
	var out []Finding
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindPlan {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil {
			continue
		}
		pm, phm := roadmap.PlanMarks(string(body))
		marks := map[string]roadmap.Marks{"": pm}
		for code, m := range phm {
			marks[code] = m
		}
		for where, m := range marks {
			for name, v := range map[string]string{"start": m.Start, "target": m.Target} {
				if v != "" && config.DatePrecision(v) == "" {
					subject := n.ID
					if where != "" {
						subject += " " + where
					}
					out = append(out, Finding{"roadmap-date-invalid", Warn, subject, i18n.T("health.roadmap_date_invalid", name, v)})
				}
			}
		}
	}
	return out
}
