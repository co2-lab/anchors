// @anchors
//   code: LDTSL
//   ref: LDCMS

package ops

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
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

func TestLoadDiskClear(t *testing.T) {
	t.Run("LDCMS-B04: The disk is cleared, dry first", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(root+"/anchors.yaml", []byte("version: 1\nlayers: {}\ndisk:\n  watch:\n    - name: deps\n      paths: ['build-out']\n      level: build\n      regenerate: make\n      idle: 1h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root+"/build-out", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/build-out/a.o", make([]byte, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(root+"/build-out/a.o", old, old); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		cmd := newLoadCmd()
		cmd.Flags().String("root", root, "")
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}
	if _, err := run("--disk", "--clear"); err == nil || !strings.Contains(err.Error(), "--measure") {
		t.Errorf("no measure yet: refused, saying how: %v", err)
	}
	if _, err := run("--disk", "--measure"); err != nil {
		t.Fatal(err)
	}
	dry, err := run("--disk", "--clear", "--dry-run")
	if err != nil || !strings.Contains(dry, "would remove  build-out") || !strings.Contains(dry, "`make`") {
		t.Errorf("the dry run says it would remove the folder: %s %v", dry, err)
	}
	if _, err := os.Stat(root + "/build-out"); err != nil {
		t.Fatal("the dry run removes nothing")
	}
	out, err := run("--disk", "--clear")
	if runtime.GOOS == "windows" {
		// The processes' folders cannot be read there: every place is taken as in use.
		if !strings.Contains(out, "kept     build-out") {
			t.Errorf("on Windows the folder is kept, saying why: %s", out)
		}
		return
	}
	if err != nil || !strings.Contains(out, "removed  build-out") {
		t.Errorf("the clearing removes it: %s %v", out, err)
	}
	if _, err := os.Stat(root + "/build-out"); !os.IsNotExist(err) {
		t.Error("the folder is gone")
	}
	if b, _ := os.ReadFile(root + "/.anchors/disk-cleared.jsonl"); !strings.Contains(string(b), "build-out") {
		t.Error("recorded")
	}
}

func TestLoadProcs(t *testing.T) {
	t.Run("LDCMS-B05: The project's processes and the machine, with their limits", func(t *testing.T) {})
	run := func(yamlBody string) string {
		root := t.TempDir()
		if err := os.WriteFile(root+"/anchors.yaml", []byte("version: 1\nlayers: {}\n"+yamlBody), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := newLoadCmd()
		cmd.Flags().String("root", root, "")
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"--procs"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	declared := run("processes:\n  watch:\n    - name: workers\n      pattern: 'never-running-xyz'\n      max_cpu:\n        - when: {cpus: \">=1\"}\n          value: 3\n")
	if !strings.Contains(declared, "machine ") || !strings.Contains(declared, "workers /never-running-xyz/ — max_cpu 3.0 (cpus >=1)") {
		t.Errorf("the machine and the kind's limits for it:\n%s", declared)
	}
	if none := run(""); !strings.Contains(none, "guide processes") {
		t.Errorf("how to declare:\n%s", none)
	}
}

func TestDiskGuard_throughALink(t *testing.T) {
	t.Run("LDCMS-B06: A place reached through a link is in use when a process works in it", func(t *testing.T) {})
	if runtime.GOOS == "windows" {
		t.Skip("the processes' folders are not read on Windows: every place is in use there")
	}
	base := t.TempDir()
	real := base + "/real/node_modules"
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(base+"/real", base+"/link"); err != nil {
		t.Skip(err)
	}
	c := exec.Command("sleep", "60")
	c.Dir = real
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	time.Sleep(200 * time.Millisecond)
	if busy, why := diskGuard().InUse(base + "/link/node_modules"); !busy {
		t.Errorf("the process works there, reached through the link: %v %q", busy, why)
	}
}
