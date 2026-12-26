// @anchors
//   code: RTTSR
//   ref: CLRTC

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/load"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/cmd/anchors/governance"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/spf13/cobra"
)

// registeredNames collects the name of every command under the root.
func registeredNames() map[string]bool {
	registered := map[string]bool{}
	var collect func(*cobra.Command)
	collect = func(c *cobra.Command) {
		registered[c.Name()] = true
		for _, f := range c.Commands() {
			collect(f)
		}
	}
	collect(newRootCmd())
	return registered
}

func TestGuideCitesOnlyCommandsThatExist(t *testing.T) {
	t.Run("CLRTC-I01: Every command the work guide and the pipelines teach is registered", func(t *testing.T) {})
	registered := registeredNames()
	re := regexp.MustCompile(`anchors ([a-z][a-z-]*)`)
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(governance.WorkGuide, -1) {
		name := m[1]
		if seen[name] {
			continue
		}
		seen[name] = true
		if name == "guide" || registered[name] {
			continue
		}
		t.Errorf("the guide says to run `anchors %s`, and that command does not exist — whoever "+
			"follows it gets `unknown command` and stops", name)
	}
	if len(seen) == 0 {
		t.Fatal("no `anchors <command>` in the guide — the regex broke and the test would pass empty")
	}
}

func TestPipelineTeachesOnlyCommandsThatExist(t *testing.T) {
	t.Run("CLRTC-I01: Every command the work guide and the pipelines teach is registered", func(t *testing.T) {})
	registered := registeredNames()
	dir := filepath.Join("..", "..", "internal", "initx", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read the workflows: %v", err)
	}
	re := regexp.MustCompile(`anchors ([a-z][a-z-]*)`)
	total := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yml") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		seen := map[string]bool{}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			name := m[1]
			if seen[name] {
				continue
			}
			seen[name] = true
			total++
			if registered[name] {
				continue
			}
			t.Errorf("%s cites `anchors %s`, and that command does not exist -- whoever follows "+
				"the instruction gets `unknown command`", e.Name(), name)
		}
	}
	if total == 0 {
		t.Fatal("no `anchors <command>` in the workflows -- the regex broke and the test would pass empty")
	}
}

// --- the freeze and the language, applied before every command ---

// keepLang restores the process language after a test that changes it.
func keepLang(t *testing.T) {
	t.Helper()
	t.Setenv("ANCHORS_TELEMETRY", "off") // no notice, no event from a test
	prev := i18n.Current()
	t.Cleanup(func() { _ = i18n.Set(prev) })
}

func project(t *testing.T, cfg string) string {
	t.Helper()
	dir := t.TempDir()
	if cfg != "" {
		if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte(cfg), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const frozenCfg = "enabled: false\nfreeze_reason: \"rotate the key\"\nversion: 1\n"

// find returns the command at path under a fresh root, with --root set when it has one.
func find(t *testing.T, root string, path ...string) *cobra.Command {
	t.Helper()
	r := newRootCmd()
	r.InitDefaultHelpCmd() // cobra adds help and completion only when it executes
	r.InitDefaultCompletionCmd()
	c, _, err := r.Find(path)
	if err != nil || c == nil {
		t.Fatalf("find %v: %v", path, err)
	}
	if f := c.Flags().Lookup("root"); f != nil {
		if err := c.Flags().Set("root", root); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// A frozen project refuses every command that produces project state, and names the
// command and the reason.
func TestFrozenProjectRefusesTheCommand(t *testing.T) {
	t.Run("CLRTC-B01: A frozen project refuses the command, naming it and the reason", func(t *testing.T) {})
	t.Run("CLRTC-B05: The root flag decides which project is read", func(t *testing.T) {})
	keepLang(t)
	root := project(t, frozenCfg)
	err := refuseIfFrozen(find(t, root, "generated-paths"))
	if err == nil || !strings.Contains(err.Error(), "`generated-paths` will not run") ||
		!strings.Contains(err.Error(), "rotate the key") {
		t.Fatalf("want the freeze refusal naming the command and the reason, got %v", err)
	}
	// The same command pointed at a project that is not frozen runs.
	if err := refuseIfFrozen(find(t, project(t, "version: 1\n"), "generated-paths")); err != nil {
		t.Errorf("a project that is not frozen was refused: %v", err)
	}
}

// What only reads keeps working while frozen — including a SUBcommand of an allowed one,
// because the whole parent chain is checked.
func TestFrozenProjectKeepsTheReadingCommands(t *testing.T) {
	t.Run("CLRTC-B02: The commands that only read, and thaw, run while frozen", func(t *testing.T) {})
	t.Run("CLRTC-B03: A subcommand of an allowed command runs while frozen", func(t *testing.T) {})
	keepLang(t)
	root := project(t, frozenCfg)
	t.Chdir(root) // commands without --root read the working directory
	for _, path := range [][]string{{"thaw"}, {"freeze"}, {"status"}, {"doctor"}, {"guide"},
		{"guide", "work"}, {"help"}, {"completion"}, {"coverage"}, {"impact"}} {
		if err := refuseIfFrozen(find(t, root, path...)); err != nil {
			t.Errorf("`%s` was refused while frozen: %v", strings.Join(path, " "), err)
		}
	}
}

// No config, or a config that does not load, is not "frozen": the command proceeds, and
// whoever investigates is not sent the wrong way.
func TestMissingOrBrokenConfigIsNotFrozen(t *testing.T) {
	t.Run("CLRTC-B04: A missing or broken config is not frozen", func(t *testing.T) {})
	keepLang(t)
	for name, cfg := range map[string]string{"missing": "", "broken": "enabled: [\n", "unknown key": "enabled: false\nnope: 1\n"} {
		if err := refuseIfFrozen(find(t, project(t, cfg), "generated-paths")); err != nil {
			t.Errorf("%s config: refused with %v", name, err)
		}
	}
}

// The project's top-level `lang:` is applied before any output — read loosely, so a
// broken YAML never stops a command and an unknown language is simply ignored.
func TestProjectLangIsAppliedBeforeTheCommand(t *testing.T) {
	t.Run("CLRTC-B06: The project's top-level lang is applied before the command runs", func(t *testing.T) {})
	keepLang(t)
	apply := func(cfg string) string {
		t.Helper()
		_ = i18n.Set("en")
		applyProjectLang(find(t, project(t, cfg), "generated-paths"))
		return i18n.Current()
	}
	for cfg, want := range map[string]string{
		"version: 1\nlang: pt-BR\n":  "pt-BR",
		"lang: \"es\"\nlayers: [\n":  "es", // invalid YAML does not block
		"workflow:\n  lang: pt-BR\n": "en", // nested: not the project's language
		"lang: xx\n":                 "en", // unknown: ignored
		"":                           "en", // no config
	} {
		if got := apply(cfg); got != want {
			t.Errorf("config %q: language = %s, want %s", cfg, got, want)
		}
	}
}

// Through the real root: the language comes FIRST, so even the freeze refusal speaks the
// project's language, and the root prints neither the error nor the usage itself.
func TestTheFreezeRefusalSpeaksTheProjectLanguage(t *testing.T) {
	t.Run("CLRTC-B07: The root prints neither the error nor the usage", func(t *testing.T) {})
	t.Run("CLRTC-X01: The freeze refusal is written in the project language", func(t *testing.T) {})
	keepLang(t)
	_ = i18n.Set("en")
	root := project(t, "lang: pt-BR\n"+frozenCfg)
	c := newRootCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs([]string{"generated-paths", "--root", root})
	err := c.Execute()
	if err == nil || !strings.Contains(err.Error(), "o projeto está CONGELADO") {
		t.Fatalf("want the refusal in pt-BR, got %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("the root printed on its own (the error must come out once, from main):\n%s", out.String())
	}
}

func TestLangNoYAML_crlf(t *testing.T) {
	t.Run("CLRTC-B08: The language is read from a CRLF file", func(t *testing.T) {})
	for _, src := range []string{"version: 6\r\nlang: pt-BR\r\n", "lang: \"es\"  \r\n"} {
		m := langNoYAML.FindSubmatch([]byte(src))
		if m == nil || (string(m[1]) != "pt-BR" && string(m[1]) != "es") {
			t.Errorf("%q: the language is read, got %q", src, m)
		}
	}
}

func TestEveryCommandTakesFilesTheSameWay(t *testing.T) {
	t.Run("CLRTC-I02: Every command that takes several files reads them the same way", func(t *testing.T) {})
	// several files: a usage that names files and repeats them — `<file>...`, `[spec files...]`;
	// `[layers...]` or `<card>...` are other lists.
	takesFiles := regexp.MustCompile(`(?i)file[^.\]>]*[\]>]?\.\.\.|files?[^\]>]*\.\.\.`)
	var multi int
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if takesFiles.MatchString(c.Use) {
			multi++
			if c.Annotations[common.FilesAnnotation] != "true" {
				t.Errorf("`anchors %s` takes several files and does not read them through common.TakesFiles: "+
					"a list that works on another command fails on this one", c.CommandPath())
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(newRootCmd())
	if multi < 4 {
		t.Fatalf("found %d command(s) taking several files — keep-evidence, touch, stamp and renumber at least; the walk broke", multi)
	}
}

func TestHiddenCommandShowsNoNotice(t *testing.T) {
	t.Run("CLRTC-B09: A hidden command shows no telemetry notice", func(t *testing.T) {})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANCHORS_TELEMETRY", "on")
	t.Chdir(dir)
	root := newRootCmd()
	root.SetIn(strings.NewReader("{}"))
	root.SetArgs([]string{"monitor", "hook"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".anchors", "telemetry-noticed")); err == nil {
		t.Error("the hook showed the notice")
	}
}

func TestPluginCitesOnlyCommandsThatExist(t *testing.T) {
	t.Run("CLRTC-I03: The Claude Code plugin is whole and cites only commands that exist", func(t *testing.T) {})
	repo := filepath.Join("..", "..")
	var market struct {
		Name    string `json:"name"`
		Plugins []struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		} `json:"plugins"`
	}
	readJSON(t, filepath.Join(repo, ".claude-plugin", "marketplace.json"), &market)
	if market.Name != "anchors" || len(market.Plugins) != 1 || market.Plugins[0].Name != "anchors" || market.Plugins[0].Source != "./plugin" {
		t.Errorf("the marketplace names the plugin at ./plugin: %+v", market)
	}
	var manifest struct {
		Name       string `json:"name"`
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	readJSON(t, filepath.Join(repo, "plugin", ".claude-plugin", "plugin.json"), &manifest)
	if manifest.Name != "anchors" {
		t.Errorf("the plugin's name: %q", manifest.Name)
	}
	if s := manifest.MCPServers["anchors"]; s.Command != "anchors" || strings.Join(s.Args, " ") != "mcp" || !registeredNames()["mcp"] {
		t.Errorf("the plugin starts the MCP server as `anchors mcp`: %+v", manifest.MCPServers)
	}
	hooks, err := os.ReadFile(filepath.Join(repo, "plugin", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var anyHooks map[string]any
	if err := json.Unmarshal(hooks, &anyHooks); err != nil {
		t.Fatalf("hooks.json: %v", err)
	}
	if !strings.Contains(string(hooks), "anchors agent-guard") {
		t.Error("the hooks call anchors agent-guard")
	}
	registered := registeredNames()
	re := regexp.MustCompile("anchors ([a-z][a-z-]*)")
	texts := []string{string(hooks)}
	skills, _ := filepath.Glob(filepath.Join(repo, "plugin", "skills", "*", "SKILL.md"))
	if len(skills) == 0 {
		t.Fatal("no skill read: the glob broke and the test would pass empty")
	}
	for _, p := range skills {
		b, _ := os.ReadFile(p)
		s := string(b)
		if !strings.HasPrefix(s, "---\n") || !regexp.MustCompile(`(?m)^name: \S`).MatchString(s) || !regexp.MustCompile(`(?m)^description: \S`).MatchString(s) {
			t.Errorf("%s has no frontmatter with name and description", p)
		}
		texts = append(texts, s)
	}
	for _, s := range texts {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if !registered[m[1]] {
				t.Errorf("the plugin cites `anchors %s`, which is no command", m[1])
			}
		}
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestQueueClassOfCommand(t *testing.T) {
	t.Run("CLRTC-B10: Every heavy command takes its class's slot on the machine's queue before it runs", func(t *testing.T) {})
	root := newRootCmd()
	want := map[string]string{"check": "check", "map build": "map-build", "test": "test", "mutation": "mutation", "verify": "verify", "board": "board", "panel": "board", "status": "", "map": "", "progress": ""}
	for path, class := range want {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if got := classOfCommand(c); got != class {
			t.Errorf("%s: %q, want %q", path, got, class)
		}
	}
	dir := t.TempDir()
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(dir, "load"))
	t.Setenv("ANCHORS_LOAD", "")
	t.Setenv("ANCHORS_QUEUE_HELD", "")
	var mc load.MachineConfig
	mc.Queue.Classes = map[string]load.ClassRule{"map-build": {Mode: load.ModeAlways}}
	if err := load.SaveMachine(mc); err != nil {
		t.Fatal(err)
	}
	st := load.State{Leases: []load.Lease{{ID: "h", PID: os.Getpid(), Project: "/p/shop", Task: "map build", Class: "map-build", Heavy: true}}}
	b, _ := json.Marshal(st)
	_ = os.MkdirAll(load.Dir(), 0o755)
	_ = os.WriteFile(filepath.Join(load.Dir(), "leases.json"), b, 0o644)
	r := newRootCmd()
	r.SetArgs([]string{"map", "build", "--queue", "try", "--root", dir})
	err := r.Execute()
	var ec common.ExitCode
	if !errors.As(err, &ec) || ec.Code != 75 {
		t.Errorf("a full class under try leaves with 75: %v", err)
	}
	c, _, _ := newRootCmd().Find([]string{"check"})
	_ = c.Flags().Set("index", "true")
	if !inHook(c) {
		t.Error("a check of the index is the commit hook's")
	}
}
