// @anchors
//   code: CRINC
//   ref: CRDEN

// Package cardevents records what happens to the board's cards — created, moved, claimed,
// released, worked on, flagged, asked, answered — where the project says (`workflow.events`):
// appended to anchors.events.jsonl (`files`), handed to a command or a URL (`hook`), or both.
// The board's current state is kept apart, in anchors.board.yaml (cardstate); an event is the
// record of a change, the history a timeline, a cycle time or a flow diagram is read from.
//
// A hook that does not answer loses nothing: the event waits in .anchors/outbox/ and is handed
// again, in order, before the next one.
package cardevents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
)

// Protocol names the shape of an event.
const Protocol = "anchors.event/v1"

// The kinds of event.
const (
	Created   = "card.created"
	Moved     = "card.moved"
	Claimed   = "card.claimed"
	Released  = "card.released"
	Activity  = "card.activity"
	Flagged   = "card.flagged"
	Unflagged = "card.unflagged"
	Asked     = "card.question"
	Answered  = "card.answered"
)

// Event is one change to a card.
type Event struct {
	Protocol   string   `json:"protocol"`
	Type       string   `json:"type"`
	At         string   `json:"at"`
	Card       string   `json:"card"`
	Flow       string   `json:"flow,omitempty"`
	From       string   `json:"from,omitempty"`
	To         string   `json:"to,omitempty"`
	Transition string   `json:"transition,omitempty"`
	By         string   `json:"by,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Text       string   `json:"text,omitempty"`
	Framing    string   `json:"framing,omitempty"`
	Options    []string `json:"options,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	// Project is where it happened: the repository's remote and the branch.
	Project Project `json:"project"`
}

// Project is the repository an event happened in.
type Project struct {
	Remote string `json:"remote,omitempty"`
	Branch string `json:"branch,omitempty"`
}

// Path is the events file of a project.
func Path(root string) string { return filepath.Join(root, scan.EventsFile) }

func outbox(root string) string { return filepath.Join(root, ".anchors", "outbox") }

// projectOf is the repository's remote and branch.
func projectOf(root string) Project {
	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	return Project{Remote: git("remote", "get-url", "origin"), Branch: git("rev-parse", "--abbrev-ref", "HEAD")}
}

// Emit records the events where the project says. A failure to record is returned to be said,
// never to undo the change the event records: the state was already written.
func Emit(root string, cfg *config.Config, now time.Time, events ...Event) error {
	if len(events) == 0 || (!cfg.EventsTo("files") && !cfg.EventsTo("hook")) {
		return nil
	}
	proj := projectOf(root)
	for i := range events {
		events[i].Protocol = Protocol
		if events[i].At == "" {
			events[i].At = now.UTC().Format(time.RFC3339)
		}
		events[i].Project = proj
	}
	var errs []string
	if cfg.EventsTo("files") {
		if err := appendFile(root, events); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if cfg.EventsTo("hook") {
		if err := handOver(root, cfg.Workflow.Events.Hook, events); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("card events: %s", strings.Join(errs, "; "))
	}
	return nil
}

func appendFile(root string, events []Event) error {
	f, err := os.OpenFile(Path(root), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, e := range events {
		b, _ := json.Marshal(e)
		if _, err := f.Write(append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// handOver gives the hook what waits in the outbox, then the new events; what it does not take
// stays in the outbox, in order.
func handOver(root string, hook *config.FlowEventsHook, events []Event) error {
	dir := outbox(root)
	waiting, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(waiting)
	for _, p := range waiting {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if err := send(hook, b); err != nil {
			return keep(root, events, err)
		}
		_ = os.Remove(p)
	}
	for i, e := range events {
		b, _ := json.Marshal(e)
		if err := send(hook, b); err != nil {
			return keep(root, events[i:], err)
		}
	}
	return nil
}

// keep puts events in the outbox for the next hand-over.
func keep(root string, events []Event, cause error) error {
	dir := outbox(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, e := range events {
		b, _ := json.Marshal(e)
		name := fmt.Sprintf("%s-%03d.json", time.Now().UTC().Format("20060102T150405.000000000"), i)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return err
		}
	}
	return fmt.Errorf("the hook did not take %d event(s), kept in .anchors/outbox for the next one: %v", len(events), cause)
}

var client = &http.Client{Timeout: 10 * time.Second}

func send(hook *config.FlowEventsHook, body []byte) error {
	if hook.URL != "" {
		resp, err := client.Post(hook.URL, "application/json", bytes.NewReader(body))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s answered %s", hook.URL, resp.Status)
		}
		return nil
	}
	cmd, err := shell.Command(hook.Command)
	if err != nil {
		return err
	}
	cmd.Stdin = bytes.NewReader(body)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v %s", hook.Command, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Read is the events of the file, oldest first; a project with none has none.
func Read(root string) ([]Event, error) {
	b, err := os.ReadFile(Path(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Event
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		var e Event
		if json.Unmarshal([]byte(l), &e) == nil {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At < out[j].At })
	return out, nil
}
