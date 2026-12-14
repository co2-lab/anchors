// @anchors
//   code: OTTSA
//   ref: OBHLT

package health

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func TestCheckOutbox(t *testing.T) {
	t.Run("OBHLT-B01: Events waiting for the hook are warned", func(t *testing.T) {})
	hook := &config.Config{Workflow: &config.Workflow{Events: &config.FlowEvents{Store: []string{"hook"}, Hook: &config.FlowEventsHook{URL: "http://x"}}}}
	root := t.TempDir()
	dir := filepath.Join(root, ".anchors", "outbox")
	_ = os.MkdirAll(dir, 0o755)
	for _, n := range []string{"a.json", "b.json"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("{}"), 0o644)
	}
	got := checkOutbox(hook, root)
	if len(got) != 1 || got[0].Check != "events-waiting" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "2 card event") {
		t.Fatalf("two wait: %+v", got)
	}
	if len(checkOutbox(hook, t.TempDir())) != 0 || len(checkOutbox(&config.Config{}, root)) != 0 {
		t.Error("nothing waiting, or no hook, says nothing")
	}
}
