// @anchors
//   code: CRTSA
//   ref: CRDEN

package cardevents

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

var now = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

func cfgWith(store []string, hook *config.FlowEventsHook) *config.Config {
	return &config.Config{Workflow: &config.Workflow{Events: &config.FlowEvents{Store: store, Hook: hook}}}
}

func TestEmit_files(t *testing.T) {
	t.Run("CRDEN-B01: Events appended to the file", func(t *testing.T) {})
	root := t.TempDir()
	if err := Emit(root, &config.Config{}, now, Event{Type: Moved, Card: "c1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Path(root)); err == nil {
		t.Error("no destination records nothing")
	}
	if err := Emit(root, cfgWith([]string{"files"}, nil), now, Event{Type: Moved, Card: "c1", To: "done"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(root))
	if !strings.Contains(string(b), `"protocol":"anchors.event/v1"`) || !strings.Contains(string(b), `"at":"2026-12-14T10:00:00Z"`) || !strings.Contains(string(b), `"project":`) {
		t.Errorf("a line with protocol, time and project: %s", b)
	}
}

func TestEmit_hook(t *testing.T) {
	t.Run("CRDEN-B02: Events handed to a hook", func(t *testing.T) {})
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.Method + " " + string(b)
	}))
	defer srv.Close()
	if err := Emit(t.TempDir(), cfgWith([]string{"hook"}, &config.FlowEventsHook{URL: srv.URL}), now, Event{Type: Moved, Card: "c1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "POST ") || !strings.Contains(got, `"card":"c1"`) {
		t.Errorf("POSTed to the URL: %s", got)
	}
	if runtime.GOOS == "windows" {
		return
	}
	root := t.TempDir()
	out := filepath.Join(root, "got.json")
	if err := Emit(root, cfgWith([]string{"hook"}, &config.FlowEventsHook{Command: "cat > " + out}), now, Event{Type: Moved, Card: "c2"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); !strings.Contains(string(b), `"card":"c2"`) {
		t.Errorf("the command read it on stdin: %s", b)
	}
}

func TestEmit_outbox(t *testing.T) {
	t.Run("CRDEN-B03: A hook that fails loses nothing", func(t *testing.T) {})
	fail := true
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			w.WriteHeader(500)
			return
		}
		b, _ := io.ReadAll(r.Body)
		got = append(got, string(b))
	}))
	defer srv.Close()
	root := t.TempDir()
	cfg := cfgWith([]string{"hook"}, &config.FlowEventsHook{URL: srv.URL})
	if err := Emit(root, cfg, now, Event{Type: Moved, Card: "first"}); err == nil || !strings.Contains(err.Error(), "outbox") {
		t.Fatalf("the failure is said: %v", err)
	}
	if w, _ := filepath.Glob(filepath.Join(root, ".anchors", "outbox", "*.json")); len(w) != 1 {
		t.Fatalf("the event waits: %v", w)
	}
	fail = false
	if err := Emit(root, cfg, now, Event{Type: Moved, Card: "second"}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !strings.Contains(got[0], "first") || !strings.Contains(got[1], "second") {
		t.Errorf("both handed, in order: %v", got)
	}
	if w, _ := filepath.Glob(filepath.Join(root, ".anchors", "outbox", "*.json")); len(w) != 0 {
		t.Errorf("the outbox is emptied: %v", w)
	}
}

func TestRead(t *testing.T) {
	t.Run("CRDEN-B04: The events file is read oldest first", func(t *testing.T) {})
	root := t.TempDir()
	if evs, err := Read(root); err != nil || evs != nil {
		t.Fatalf("none: %v %v", err, evs)
	}
	body := `{"type":"card.moved","at":"2026-12-14T11:00:00Z","card":"b"}` + "\nnot json\n" + `{"type":"card.moved","at":"2026-12-14T10:00:00Z","card":"a"}` + "\n"
	if err := os.WriteFile(Path(root), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	evs, err := Read(root)
	if err != nil || len(evs) != 2 || evs[0].Card != "a" {
		t.Errorf("oldest first, broken skipped: %v %+v", err, evs)
	}
}
