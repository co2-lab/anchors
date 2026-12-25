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

// nativeEditTools are Claude Code's own tools that write a file; nativeReadTool reads one.
var (
	nativeEditTools = []string{"Edit", "Write", "MultiEdit", "NotebookEdit"}
	nativeReadTool  = "Read"
)

// NativeDenyModes are what `install-hooks --plugin --deny-native` takes: edit denies the native
// tools that write, read denies Read as well (an edit is then the MCP tools' alone, read with
// their hash), and off takes back the entries this command wrote.
var NativeDenyModes = []string{"edit", "read", "off"}

// nativeDenied are the tools a mode denies.
func nativeDenied(mode string) []string {
	switch mode {
	case "edit":
		return nativeEditTools
	case "read":
		return append(append([]string(nil), nativeEditTools...), nativeReadTool)
	}
	return nil
}

// denyNative writes into the Claude Code settings at path the deny of the native tools a mode
// names — permissions.deny, the rest of the settings kept —, or with off takes back the ones
// a mode denies. filesOn says whether the project offers the MCP `files` tools: without them,
// denying the native ones would leave the agent no way to write, and it is refused.
func denyNative(path, mode string, filesOn bool) (string, error) {
	known := false
	for _, m := range NativeDenyModes {
		known = known || m == mode
	}
	if !known {
		return "", fmt.Errorf("--deny-native takes %s, not %q", strings.Join(NativeDenyModes, ", "), mode)
	}
	if mode != "off" && !filesOn {
		return "", fmt.Errorf("the project offers no `files` tools: add `files` to mcp.toolsets in anchors.yaml first — denied the native tools, the agent would have no way to write")
	}
	settings := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &settings); err != nil {
			return "", fmt.Errorf("%s is not valid JSON (%v) — fix it, then install again", path, err)
		}
	}
	perms, _ := settings["permissions"].(map[string]any)
	if perms == nil {
		perms = map[string]any{}
	}
	deny, _ := perms["deny"].([]any)
	has := func(x string) bool {
		for _, d := range deny {
			if s, _ := d.(string); s == x {
				return true
			}
		}
		return false
	}
	var changed []string
	if mode == "off" {
		all := nativeDenied("read")
		var kept []any
		for _, d := range deny {
			s, _ := d.(string)
			drop := false
			for _, t := range all {
				drop = drop || s == t
			}
			if drop {
				changed = append(changed, s)
				continue
			}
			kept = append(kept, d)
		}
		deny = kept
	} else {
		for _, t := range nativeDenied(mode) {
			if !has(t) {
				deny = append(deny, t)
				changed = append(changed, t)
			}
		}
	}
	where := filepath.ToSlash(path)
	if len(changed) == 0 {
		if mode == "off" {
			return fmt.Sprintf("✓ no native tool is denied in %s", where), nil
		}
		return fmt.Sprintf("✓ the native tools are already denied in %s", where), nil
	}
	if len(deny) == 0 {
		delete(perms, "deny")
	} else {
		perms["deny"] = deny
	}
	if len(perms) == 0 {
		delete(settings, "permissions")
	} else {
		settings["permissions"] = perms
	}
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
	if mode == "off" {
		return fmt.Sprintf("✓ the native tools are allowed again in %s (%s taken off permissions.deny)", where, strings.Join(changed, ", ")), nil
	}
	tools := "the MCP read, write and edit tools"
	return fmt.Sprintf("✓ %s denied in %s — files are now %s, against the hash they were read with; the shell is not covered. Commit it; `--deny-native off` takes it back", strings.Join(changed, ", "), where, tools), nil
}
