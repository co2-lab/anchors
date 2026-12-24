// @anchors
//   code: MCCNM
//   ref: MCPXX

package config

import (
	"fmt"
	"strings"
)

// MCP is what the project says of `anchors mcp`, the server its agents call: which groups of
// tools it offers. Each tool's description weighs on every session of a host that lists the
// tools up front, so a project offers the groups its agents use.
type MCP struct {
	// Toolsets are the groups of tools offered, by name (MCPToolsets). Empty → DefaultMCPToolsets.
	Toolsets []string `yaml:"toolsets,omitempty"`
}

// MCPToolsets are the groups of tools `anchors mcp` knows, each with what it is for. The
// tools of each group are the server's own; the names are what a project chooses from.
var MCPToolsets = []struct{ Name, About string }{
	{"find", "where a code lives, who uses a name, what a unit holds"},
	{"work", "the tests a change can break, the gates over it, the commit"},
	{"units", "a rule added to a unit; a unit moved or renamed"},
	{"progress", "the progress file read, a task marked"},
	{"review", "whether the branch passes its merge; the judgments awaited, and a verdict"},
	{"files", "a file read with its hash, and written or edited against it: refused or rebased when someone changed it since"},
}

// DefaultMCPToolsets are offered when the project names none: finding the way and closing the work.
var DefaultMCPToolsets = []string{"find", "work"}

// MCPToolsetsOn are the groups the project offers: its own, or the default.
func (c *Config) MCPToolsetsOn() []string {
	if c == nil || c.MCP == nil || len(c.MCP.Toolsets) == 0 {
		return DefaultMCPToolsets
	}
	return c.MCP.Toolsets
}

// validateMCP refuses a group the server does not know, and a group named twice.
func validateMCP(m *MCP) error {
	if m == nil {
		return nil
	}
	known := map[string]bool{}
	var names []string
	for _, t := range MCPToolsets {
		known[t.Name] = true
		names = append(names, t.Name)
	}
	seen := map[string]bool{}
	for _, t := range m.Toolsets {
		if !known[t] {
			return fmt.Errorf("mcp.toolsets: %q is no group of tools — the groups are %s", t, strings.Join(names, ", "))
		}
		if seen[t] {
			return fmt.Errorf("mcp.toolsets: %q is named twice", t)
		}
		seen[t] = true
	}
	return nil
}
