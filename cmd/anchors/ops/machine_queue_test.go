// @anchors
//   code: MCQUT
//   ref: MCQUM

package ops

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/load"
)

func runMachine(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newMachineCmd()
	cmd.SetArgs(args)
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := cmd.Execute()
	w.Close()
	os.Stdout = old
	var b bytes.Buffer
	_, _ = io.Copy(&b, r)
	return b.String(), err
}

func TestMachineQueueShow(t *testing.T) {
	t.Run("MCQUM-B01: The queue shows each class, who holds it and who waits", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	var mc load.MachineConfig
	mc.Queue.Classes = map[string]load.ClassRule{"check": {Mode: load.ModeAlways}}
	if err := load.SaveMachine(mc); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	st := load.State{
		Leases:  []load.Lease{{ID: "a", PID: os.Getpid(), Project: "/p/shop", Task: "check --all", Class: "check", Heavy: true, Since: now}},
		Waiters: []load.Lease{{ID: "b", PID: os.Getpid(), Project: "/p/blog", Task: "check", Class: "check", Since: now}},
	}
	b, _ := json.Marshal(st)
	_ = os.MkdirAll(load.Dir(), 0o755)
	if err := os.WriteFile(filepath.Join(load.Dir(), "leases.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runMachine(t, "queue")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"check      always, 1 slot(s) · 1 of 1 slot(s) held", "shop `check --all` · holds a slot", "blog `check` waits"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	out, _ = runMachine(t, "queue", "--json")
	var doc queueDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil || doc.Protocol != "anchors.queue/v1" {
		t.Fatalf("anchors.queue/v1: %v\n%s", err, out)
	}
	if c := doc.Classes[0]; c.Class != "check" || len(c.Holders) != 1 || len(c.Waiting) != 1 || c.Holders[0].Command != "check --all" {
		t.Errorf("the check class: %+v", c)
	}
}

func TestMachineQueueSet(t *testing.T) {
	t.Run("MCQUM-B02: A class's rule is set and cleared", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	if _, err := runMachine(t, "queue", "set", "check", "--mode", "auto", "--after", "2m"); err != nil {
		t.Fatal(err)
	}
	if _, err := runMachine(t, "queue", "set", "check", "--slots", "2"); err != nil {
		t.Fatal(err)
	}
	mc, _ := load.LoadMachine()
	if r := mc.Rule("check"); r.Mode != load.ModeAuto || r.After != "2m" || r.Slots != 2 {
		t.Errorf("only the flags given change: %+v", r)
	}
	if _, err := runMachine(t, "queue", "set", "check", "--mode", "soon"); err == nil {
		t.Error("a bad mode is refused")
	}
	if mc, _ := load.LoadMachine(); mc.Rule("check").Mode != load.ModeAuto {
		t.Error("nothing written")
	}
	if _, err := runMachine(t, "queue", "clear", "check"); err != nil {
		t.Fatal(err)
	}
	if mc, _ := load.LoadMachine(); mc.Rule("check").Mode != load.ModeNever {
		t.Error("cleared: never")
	}
}

func TestMachineQueueUnread(t *testing.T) {
	t.Run("MCQUM-E02: A machine file that does not read fails the command", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	_ = os.MkdirAll(filepath.Dir(load.MachineFile()), 0o755)
	_ = os.WriteFile(load.MachineFile(), []byte("queue:\n  slots: 3\n"), 0o644)
	if _, err := runMachine(t, "queue"); err == nil || !strings.Contains(err.Error(), "machine.yaml") {
		t.Errorf("names the file: %v", err)
	}
}
