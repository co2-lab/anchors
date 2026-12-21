// @anchors
//   code: AGHKG
//   ref: INHKN

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// agentHookCommand is what the agent's hook runs: it records the agent's long commands for
// `anchors monitor`.
const agentHookCommand = "anchors monitor hook"

// agentSettingsPath is where the hook goes: the project's Claude Code settings, shared with
// the team, or — with user — the user's own, which no project versions. A user-level hook
// runs in every folder, and records nothing outside a project with an anchors.yaml.
func agentSettingsPath(root string, user bool) (string, error) {
	if user {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no home folder to write the user's settings in: %w", err)
		}
		return filepath.Join(home, ".claude", "settings.json"), nil
	}
	return filepath.Join(root, ".claude", "settings.json"), nil
}

// installAgentHook adds, to the Claude Code settings at path, the hook that runs before and
// after each command of the agent and records the long ones, and the one that tells the
// agent, before an edit, that the file is frozen. Everything else in the settings
// is kept as it was, and a hook already there is not added twice. It says what it did.
func installAgentHook(path string) (string, error) {
	settings := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			return "", fmt.Errorf("%s is not valid JSON (%v) — fix it, then install again", path, err)
		}
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	added := 0
	for _, h := range agentHooks {
		list, _ := hooks[h.event].([]any)
		if hasHookCommand(list, h.command) {
			continue
		}
		list = append(list, map[string]any{
			"matcher": h.matcher,
			"hooks":   []any{map[string]any{"type": "command", "command": h.command, "timeout": 10}},
		})
		hooks[h.event] = list
		added++
	}
	if added == 0 {
		return fmt.Sprintf("✓ agent hook already in %s", filepath.ToSlash(path)), nil
	}
	settings["hooks"] = hooks
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("✓ agent hook written to %s — the agent's long commands are recorded for `anchors monitor`, and an edit of a frozen file is told", filepath.ToSlash(path)), nil
}

// The plugin's marketplace and its key in enabledPlugins (<plugin>@<marketplace>).
const (
	pluginMarketplace = "anchors"
	pluginRepo        = "co2-lab/anchors"
	pluginKey         = "anchors@anchors"
)

// installPlugin recommends the Anchors plugin in the Claude Code settings at path: the
// marketplace it comes from and the plugin enabled. Everything else in the settings is kept, and
// a plugin already there — enabled or turned off by the team — is left as it is.
func installPlugin(path string) (string, error) {
	settings := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			return "", fmt.Errorf("%s is not valid JSON (%v) — fix it, then install again", path, err)
		}
	}
	markets, _ := settings["extraKnownMarketplaces"].(map[string]any)
	if markets == nil {
		markets = map[string]any{}
	}
	enabled, _ := settings["enabledPlugins"].(map[string]any)
	if enabled == nil {
		enabled = map[string]any{}
	}
	_, hasMarket := markets[pluginMarketplace]
	_, hasPlugin := enabled[pluginKey]
	if hasMarket && hasPlugin {
		return fmt.Sprintf("✓ the Anchors plugin is already in %s", filepath.ToSlash(path)), nil
	}
	if !hasMarket {
		markets[pluginMarketplace] = map[string]any{"source": map[string]any{"source": "github", "repo": pluginRepo}}
	}
	if !hasPlugin {
		enabled[pluginKey] = true
	}
	settings["extraKnownMarketplaces"], settings["enabledPlugins"] = markets, enabled
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("✓ the Anchors plugin is recommended in %s — commit it; each collaborator is offered it when trusting the folder (it needs the anchors CLI on PATH)", filepath.ToSlash(path)), nil
}

// agentHooks are the hooks `install-hooks --agent` writes: the monitor's, before and after
// each command and when a subagent starts and stops, and the freeze's, before each edit — a file a freeze covers is told to the
// agent with the freeze's reason, and the edit goes on.
var agentHooks = []struct{ event, matcher, command string }{
	{"PreToolUse", "Bash", agentHookCommand},
	{"PostToolUse", "Bash", agentHookCommand},
	{"SubagentStart", "", agentHookCommand},
	{"SubagentStop", "", agentHookCommand},
	{"PreToolUse", "Edit|Write|MultiEdit|NotebookEdit", freezeHookCommand},
}

// hasHookCommand says whether a list of hook entries already runs the command.
func hasHookCommand(list []any, command string) bool {
	for _, e := range list {
		entry, _ := e.(map[string]any)
		inner, _ := entry["hooks"].([]any)
		for _, h := range inner {
			hm, _ := h.(map[string]any)
			if c, _ := hm["command"].(string); strings.Contains(c, command) {
				return true
			}
		}
	}
	return false
}
