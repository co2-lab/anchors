// @anchors
//   code: DSTSE
//   ref: DSWTD

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func loadDisk(t *testing.T, block string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultFile)
	if err := os.WriteFile(p, []byte("version: 1\nlayers: {}\ndisk:\n"+block), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestDiskWatch_declared(t *testing.T) {
	t.Run("DSWTD-B01: The project declares its outputs and its worktrees", func(t *testing.T) {})
	c, err := loadDisk(t, "  warn_free: 50GB\n  watch:\n    - name: deps\n      paths: ['**/node_modules']\n      level: build\n      regenerate: pnpm install\n      max: 10GB\n      idle: 2d\n  worktrees:\n    paths: ['../wt/*']\n    stale: 12h\n    max_count: 20\n")
	if err != nil {
		t.Fatal(err)
	}
	d := c.Disk
	it := d.Watch[0]
	if d.WarnFreeBytes(Machine{}, 0) != 50<<30 || it.Name != "deps" || it.DiskLevel() != "build" || it.Regenerate != "pnpm install" ||
		it.MaxBytes(Machine{}, 0) != 10<<30 || it.IdleFor() != 48*time.Hour || d.Worktrees.StaleFor() != 12*time.Hour || d.Worktrees.MaxCount != 20 {
		t.Errorf("read as written: %+v %+v", d, it)
	}
}

func TestDiskWatch_ruler(t *testing.T) {
	t.Run("DSWTD-B02: The ruler orders the levels, and an unclassified item is a record", func(t *testing.T) {})
	if (DiskItem{}).DiskLevel() != "record" {
		t.Error("an item with no level is a record")
	}
	if !(DiskLevelRank("cache") < DiskLevelRank("build") && DiskLevelRank("build") < DiskLevelRank("record") &&
		DiskLevelRank("record") < DiskLevelRank("work")) || DiskLevelRank("other") != -1 {
		t.Error("cache < build < record < work, and nothing else is on the ruler")
	}
}

func TestDiskWatch_defaults(t *testing.T) {
	t.Run("DSWTD-B03: What the project leaves unsaid takes the default", func(t *testing.T) {})
	var d *DiskWatch
	var w *DiskWorktrees
	if d.WarnFreeBytes(Machine{}, 0) != 20<<30 || (DiskItem{}).IdleFor() != 72*time.Hour || w.StaleFor() != 72*time.Hour {
		t.Errorf("20 GB and 3 days by default")
	}
}

func TestDiskWatch_refused(t *testing.T) {
	t.Run("DSWTD-E01: A declaration the domain does not accept refuses the configuration", func(t *testing.T) {})
	for _, block := range []string{
		"  warn_free: 20\n",
		"  watch:\n    - name: x\n      paths: [a]\n      level: precious\n",
		"  watch:\n    - name: x\n      paths: [a]\n    - name: x\n      paths: [b]\n",
		"  watch:\n    - name: x\n",
		"  watch:\n    - name: x\n      paths: ['../other']\n",
		"  watch:\n    - name: x\n      paths: [a]\n      idle: soon\n",
		"  worktrees:\n    max_count: -1\n",
	} {
		if _, err := loadDisk(t, block); err == nil || !strings.Contains(err.Error(), "disk.") {
			t.Errorf("%q must be refused naming the key, got %v", block, err)
		}
	}
}

func TestDiskWatch_clearing(t *testing.T) {
	t.Run("DSWTD-B04: A cache or build allows the clearing, with a threshold to start it", func(t *testing.T) {})
	c, err := loadDisk(t, "  warn_free: 20GB\n  clear_below: 10GB\n  watch:\n    - name: deps\n      paths: [node_modules]\n      level: build\n      clear: auto\n")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Disk.Watch[0].AutoClear() || c.Disk.ClearBelowBytes(Machine{}, 0) != 10<<30 || !Clearable("cache") || Clearable("record") {
		t.Errorf("the build allows the clearing below 10 GB: %+v", c.Disk)
	}
	for _, block := range []string{
		"  clear_below: 30GB\n  watch:\n    - name: deps\n      paths: [node_modules]\n      level: build\n      clear: auto\n",
		"  watch:\n    - name: deps\n      paths: [node_modules]\n      level: build\n      clear: auto\n",
		"  clear_below: 5GB\n  watch:\n    - name: logs\n      paths: [logs]\n      level: record\n      clear: auto\n",
		"  watch:\n    - name: deps\n      paths: [node_modules]\n      level: build\n      clear: sometimes\n",
	} {
		if _, err := loadDisk(t, block); err == nil || !strings.Contains(err.Error(), "disk.") {
			t.Errorf("%q must be refused naming the key, got %v", block, err)
		}
	}
}

func TestDiskWatch_limitsByMachine(t *testing.T) {
	t.Run("DSWTD-B05: The disk limits read against the machine and the volume", func(t *testing.T) {})
	c, err := loadDisk(t, "  warn_free: 10%\n  watch:\n    - name: deps\n      paths: [node_modules]\n      max:\n        - when: {memory: \">=32GB\"}\n          value: 50GB\n        - value: 10GB\n")
	if err != nil {
		t.Fatal(err)
	}
	vol := int64(1000) << 30
	if got := c.Disk.WarnFreeBytes(Machine{}, vol); got != 100<<30 {
		t.Errorf("10%% of the volume: %d", got)
	}
	if small, big := c.Disk.Watch[0].MaxBytes(Machine{Memory: 16 << 30}, vol), c.Disk.Watch[0].MaxBytes(Machine{Memory: 64 << 30}, vol); small != 10<<30 || big != 50<<30 {
		t.Errorf("each machine its tier: %d %d", small, big)
	}
}
