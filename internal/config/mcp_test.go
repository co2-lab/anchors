// @anchors
//   code: MBTSM
//   ref: MCPXX

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadMCP(t *testing.T, yaml string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "anchors.yaml")
	if err := os.WriteFile(p, []byte("version: 2\n"+yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestMCPToolsets(t *testing.T) {
	t.Run("MCPXX-B01: The project names its groups, else find and work", func(t *testing.T) {})
	cfg, err := loadMCP(t, "")
	if err != nil || strings.Join(cfg.MCPToolsetsOn(), ",") != "find,work" {
		t.Errorf("the default: %v %v", err, cfg.MCPToolsetsOn())
	}
	cfg, err = loadMCP(t, "mcp:\n  toolsets: [units, review]\n")
	if err != nil || strings.Join(cfg.MCPToolsetsOn(), ",") != "units,review" {
		t.Errorf("the project's: %v %v", err, cfg.MCPToolsetsOn())
	}
	if (*Config)(nil).MCPToolsetsOn() == nil {
		t.Error("no configuration: the default")
	}
}

func TestMCPToolsets_refused(t *testing.T) {
	t.Run("MCPXX-E01: An unknown or repeated group refuses the file", func(t *testing.T) {})
	if _, err := loadMCP(t, "mcp:\n  toolsets: [find, nope]\n"); err == nil || !strings.Contains(err.Error(), `"nope"`) || !strings.Contains(err.Error(), "find, work, units, progress, review, files") {
		t.Errorf("an unknown group: %v", err)
	}
	if _, err := loadMCP(t, "mcp:\n  toolsets: [find, find]\n"); err == nil || !strings.Contains(err.Error(), "named twice") {
		t.Errorf("a repeated group: %v", err)
	}
}
