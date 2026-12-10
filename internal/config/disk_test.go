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
	if d.WarnFreeBytes() != 50<<30 || it.Name != "deps" || it.DiskLevel() != "build" || it.Regenerate != "pnpm install" ||
		it.MaxBytes() != 10<<30 || it.IdleFor() != 48*time.Hour || d.Worktrees.StaleFor() != 12*time.Hour || d.Worktrees.MaxCount != 20 {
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
	if d.WarnFreeBytes() != 20<<30 || (DiskItem{}).IdleFor() != 72*time.Hour || w.StaleFor() != 72*time.Hour {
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
