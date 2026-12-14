// @anchors
//   code: OTINA
//   ref: OBHLT

package health

import (
	"path/filepath"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
)

// checkOutbox warns of card events the hook did not take: they wait in .anchors/outbox/ and are
// handed again before the next event, and while they wait the system behind the hook has not
// seen them.
func checkOutbox(cfg *config.Config, root string) []Finding {
	if root == "" || !cfg.EventsTo("hook") {
		return nil
	}
	waiting, _ := filepath.Glob(filepath.Join(root, ".anchors", "outbox", "*.json"))
	if len(waiting) == 0 {
		return nil
	}
	return []Finding{{"events-waiting", Warn, "workflow.events.hook", i18n.T("health.events_waiting", len(waiting))}}
}
