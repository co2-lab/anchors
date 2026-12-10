// @anchors
//   code: LDTSL
//   ref: LDCMS

package ops

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/load"
)

func TestLoadCmd(t *testing.T) {
	t.Run("LDCMS-B01: anchors load shows the capacity, what is in use, the runs holding the machine and the runs waiting, and which waited past their limit", func(t *testing.T) {
		now := time.Now()
		st := load.State{
			Leases:  []load.Lease{{Project: "/p/app", Task: "test unit", Level: "heavy", PID: os.Getpid(), Cost: load.Cost{CPU: 4, Memory: 6 << 30}, Since: now.Add(-90 * time.Second)}},
			Waiters: []load.Lease{{Project: "/p/web", Task: "mutation unit", Level: "medium", PID: 7, Cost: load.Cost{CPU: 2, Memory: 2 << 30}, Since: now.Add(-10 * time.Minute), Limit: 300}},
		}
		var b bytes.Buffer
		printLoad(&b, st, load.Capacity{CPU: 5, Memory: 8 << 30}, now)
		out := b.String()
		for _, want := range []string{
			"capacity   5 CPU, 8GB",
			"in use     4 CPU, 6GB",
			"running    app test unit (heavy: 4 CPU, 6GB), for 1m30s",
			"waiting    web mutation unit (medium: 2 CPU, 2GB), for 10m0s, pid 7 — past its limit",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in\n%s", want, out)
			}
		}
		var empty bytes.Buffer
		printLoad(&empty, load.State{}, load.Capacity{CPU: 5}, now)
		if !strings.Contains(empty.String(), "running    —") || !strings.Contains(empty.String(), "waiting    —") {
			t.Errorf("an idle machine: %s", empty.String())
		}
	})
}

func TestLoadJSON(t *testing.T) {
	t.Run("LDCMS-B02: With --json the capacity and what the runs hold are printed as JSON, what another machine reads to place a run", func(t *testing.T) {})
	st := load.State{Leases: []load.Lease{{Cost: load.Cost{CPU: 3}}}, Waiters: []load.Lease{{}}}
	var b bytes.Buffer
	if err := printLoadJSON(&b, st, load.Capacity{CPU: 8}); err != nil {
		t.Fatal(err)
	}
	var got map[string]float64
	if err := json.Unmarshal(b.Bytes(), &got); err != nil || got["cpu"] != 8 || got["used_cpu"] != 3 || got["running"] != 1 || got["waiting"] != 1 {
		t.Errorf("%v %s", err, b.String())
	}
}

func TestLoadDisk(t *testing.T) {
	t.Run("LDCMS-B03: The disk the project holds, measured and said", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(root+"/anchors.yaml", []byte("version: 1\nlayers: {}\ndisk:\n  watch:\n    - name: deps\n      paths: ['node_modules']\n      level: build\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root+"/node_modules/x", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/node_modules/x/i.js", make([]byte, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := newLoadCmd()
		cmd.Flags().String("root", root, "")
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	first := run("--disk", "--measure")
	if !strings.Contains(first, "volume") || !strings.Contains(first, "deps (build): 2 KB") {
		t.Errorf("the volume and the output:\n%s", first)
	}
	if second := run("--disk"); !strings.Contains(second, "deps (build): 2 KB") || !strings.Contains(second, "measured") {
		t.Errorf("the saved measure read back:\n%s", second)
	}
}
