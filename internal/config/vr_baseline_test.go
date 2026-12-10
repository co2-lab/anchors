// @anchors
//   code: VBTVA
//   ref: VRBSN

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadVRBaseline(t *testing.T, name string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultFile)
	if err := os.WriteFile(p, []byte("version: 1\nlayers: {}\nderived:\n  anchor: spec\n  vr_baseline: '"+name+"'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestVRBaseline_default(t *testing.T) {
	t.Run("VRBSN-B01: With no name declared, the baseline keeps the dotted form", func(t *testing.T) {})
	var c *Config
	if got := c.BaselineStem("src/ui/Button", "BUTTN", "S01"); got != "src/ui/Button.BUTTN-VR-S01" {
		t.Errorf("the default form, got %q", got)
	}
	if got := (&Config{}).BaselineStem("Button", "BUTTN", ""); got != "Button.BUTTN-VR" {
		t.Errorf("the prefix every state shares, got %q", got)
	}
}

func TestVRBaseline_declared(t *testing.T) {
	t.Run("VRBSN-B02: A declared name is the one the baselines take", func(t *testing.T) {})
	c, err := loadVRBaseline(t, "{unit}-{code}-VR-{state}")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.BaselineStem("apps/portal/OrgDomains", "ORDMB", "S03"); got != "apps/portal/OrgDomains-ORDMB-VR-S03" {
		t.Errorf("the declared form, got %q", got)
	}
	if got := c.BaselineStem("apps/portal/OrgDomains", "ORDMB", ""); got != "apps/portal/OrgDomains-ORDMB-VR" {
		t.Errorf("the prefix every state shares, got %q", got)
	}
}

func TestVRBaseline_refused(t *testing.T) {
	t.Run("VRBSN-E01: A baseline name the gates cannot read refuses the configuration", func(t *testing.T) {})
	for _, name := range []string{"{unit}-VR-{state}", "{unit}.{code}-{state}-{state}", "{unit}.{state}.{code}", "shots/{unit}.{code}-VR-{state}", "{unit}*{code}-VR-{state}"} {
		if _, err := loadVRBaseline(t, name); err == nil || !strings.Contains(err.Error(), "derived.vr_baseline") {
			t.Errorf("%q must be refused naming the key, got %v", name, err)
		}
	}
}
