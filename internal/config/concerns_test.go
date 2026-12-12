// @anchors
//   code: CNTSG
//   ref: CNCRN

package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func loadConcerns(t *testing.T, body string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultFile)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestConcerns_declared(t *testing.T) {
	t.Run("CNCRN-B01: A concern declares its name and an optional question", func(t *testing.T) {})
	c, err := loadConcerns(t, "concerns:\n  - name: security\n    ask: who may do what\n  - name: performance\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.ConcernNames(); !slices.Equal(got, []string{"security", "performance"}) {
		t.Errorf("names in declared order: %v", got)
	}
	if c.ConcernAsk("security") != "who may do what" || c.ConcernAsk("performance") != "" || c.ConcernAsk("cost") != "" {
		t.Errorf("questions by name: %q %q %q", c.ConcernAsk("security"), c.ConcernAsk("performance"), c.ConcernAsk("cost"))
	}
	var none *Config
	if none.ConcernNames() != nil || none.ConcernAsk("security") != "" {
		t.Error("no config declares no concern")
	}
}

func TestConcerns_refused(t *testing.T) {
	t.Run("CNCRN-B02: A malformed or repeated name refuses the file", func(t *testing.T) {})
	for body, want := range map[string]string{
		"concerns:\n  - name: Security\n":                   `"Security"`,
		"concerns:\n  - name: privacy\n  - name: privacy\n": `"privacy" is declared twice`,
	} {
		if _, err := loadConcerns(t, body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q is refused naming %s: %v", body, want, err)
		}
	}
}
