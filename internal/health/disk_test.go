// @anchors
//   code: DSTSC
//   ref: DSHLD

package health

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
)

func diskChecks(fs []Finding) map[string]Finding {
	out := map[string]Finding{}
	for _, f := range fs {
		out[f.Check] = f
	}
	return out
}

func TestDisk_undeclared(t *testing.T) {
	t.Run("DSHLD-B01: A project that declares nothing is told how to", func(t *testing.T) {})
	f, ok := diskChecks(diskFindings(&config.Config{}, t.TempDir(), time.Now()))["disk-undeclared"]
	if !ok || f.Severity != Info || !strings.Contains(f.Detail, "guide disk") {
		t.Errorf("an observation naming the guide: %+v", f)
	}
}

func TestDisk_unmeasured(t *testing.T) {
	t.Run("DSHLD-B02: A declared project with no measure is told how to measure", func(t *testing.T) {})
	cfg := &config.Config{Disk: &config.DiskWatch{}}
	f, ok := diskChecks(diskFindings(cfg, t.TempDir(), time.Now()))["disk-unmeasured"]
	if !ok || !strings.Contains(f.Detail, "--measure") {
		t.Errorf("says how to measure: %+v", f)
	}
}

func TestDisk_overLimit(t *testing.T) {
	t.Run("DSHLD-B03: A limit past is a warning with its commands and the measure's age", func(t *testing.T) {})
	root := t.TempDir()
	now := time.Now()
	if err := disk.Save(root, disk.Snapshot{MeasuredAt: now.Add(-2 * time.Hour), Root: root,
		Items: []disk.Item{{Name: "deps", Level: "build", Regenerate: "pnpm install", Max: 10, Bytes: 100,
			Places: []disk.Place{{Path: "node_modules", Bytes: 100}}}}}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Disk: &config.DiskWatch{Watch: []config.DiskItem{{Name: "deps"}}}}
	f, ok := diskChecks(diskFindings(cfg, root, now))["disk-item-over"]
	if !ok || f.Severity != Warn || !strings.Contains(f.Detail, "rm -rf node_modules") || !strings.Contains(f.Detail, "pnpm install") || !strings.Contains(f.Detail, "2h") {
		t.Errorf("a warning with the command and the age: %+v", f)
	}
}

func TestDisk_brokenInputs(t *testing.T) {
	t.Run("DSHLD-E01: A volume that cannot be read, and a measure that does not parse", func(t *testing.T) {})
	gone := diskChecks(diskFindings(&config.Config{}, t.TempDir()+"/absent", time.Now()))
	if _, ok := gone["disk-undeclared"]; !ok || len(gone) != 1 {
		t.Errorf("only whether disk is declared: %+v", gone)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(disk.File(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(disk.File(root), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := diskChecks(diskFindings(&config.Config{Disk: &config.DiskWatch{}}, root, time.Now()))["disk-unmeasured"]; !ok {
		t.Error("a measure that does not parse reads as none, and says how to measure")
	}
}
