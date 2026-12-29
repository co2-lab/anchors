// @anchors
//   code: PRTSH
//   ref: PRCSS

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func loadProcs(t *testing.T, block string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultFile)
	if err := os.WriteFile(p, []byte("version: 1\nlayers: {}\nprocesses:\n"+block), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestProcesses_declared(t *testing.T) {
	t.Run("PRCSS-B01: The project names its processes and the machine's limits", func(t *testing.T) {})
	c, err := loadProcs(t, "  watch:\n    - name: workers\n      pattern: 'jest-worker'\n      max_age: 2h\n      max_memory: 25%\n      max_cpu: 2\n  machine:\n    warn_free_memory: 10%\n    warn_load: 100%\n")
	if err != nil {
		t.Fatal(err)
	}
	w := c.Processes.Watch[0]
	if w.MaxAgeFor() != 2*time.Hour || w.SustainedFor() != DefaultSustained || !w.Regexp().MatchString("node jest-worker/processChild.js") ||
		!w.MaxMemory.IsSet() || !c.Processes.Machine.WarnLoad.IsSet() {
		t.Errorf("read as written: %+v %+v", w, c.Processes.Machine)
	}
}

func TestProcesses_clear(t *testing.T) {
	t.Run("PRCSS-B02: A process past a limit is closed unless the project says never", func(t *testing.T) {})
	if !(ProcessWatch{}).AutoClose() || (ProcessWatch{Clear: "never"}).AutoClose() {
		t.Error("closed by default, never only says")
	}
}

func TestProcesses_refused(t *testing.T) {
	t.Run("PRCSS-E01: A kind that cannot be watched refuses the configuration", func(t *testing.T) {})
	for _, block := range []string{
		"  watch:\n    - pattern: x\n      max_age: 1h\n",
		"  watch:\n    - name: a\n      pattern: x\n      max_age: 1h\n    - name: a\n      pattern: y\n      max_age: 1h\n",
		"  watch:\n    - name: a\n      max_age: 1h\n",
		"  watch:\n    - name: a\n      pattern: '('\n      max_age: 1h\n",
		"  watch:\n    - name: a\n      pattern: x\n",
		"  watch:\n    - name: a\n      pattern: x\n      max_age: soon\n",
		"  watch:\n    - name: a\n      pattern: x\n      max_age: 1h\n      clear: maybe\n",
	} {
		if _, err := loadProcs(t, block); err == nil || !strings.Contains(err.Error(), "processes.") {
			t.Errorf("%q must be refused naming the field, got %v", block, err)
		}
	}
}

func TestProcessWatch_anchored(t *testing.T) {
	t.Run("PRCSS-B03: A pattern is anchored when every way it matches starts the command line", func(t *testing.T) {})
	for p, want := range map[string]bool{
		`^node x`: true, `(^node|^bun) x`: true, `^a|^b`: true, `^\S*node( -\S+)* \S*/jest-worker/`: true,
		`node x`: false, `^a|b`: false, `.*^a`: false, `(`: false, ``: false,
	} {
		if got := (ProcessWatch{Pattern: p}).Anchored(); got != want {
			t.Errorf("%q anchored = %v, want %v", p, got, want)
		}
	}
}
