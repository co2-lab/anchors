// @anchors
//   code: WTTSA
//   ref: WTSGW

package initx

import (
	"os"
	"path/filepath"
	"testing"
)

func writeAt(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWatchSuggestion_base(t *testing.T) {
	t.Run("WTSGW-B01: Every suggestion watches the worktrees and the machine", func(t *testing.T) {})
	d, p := WatchSuggestion(t.TempDir())
	if d.Worktrees == nil || d.Worktrees.Stale != "3d" || len(d.Watch) != 0 || !p.Machine.WarnFreeMemory.IsSet() || len(p.Watch) != 0 {
		t.Errorf("the worktrees and the machine, no output: %+v %+v", d, p)
	}
}

func TestWatchSuggestion_javascript(t *testing.T) {
	t.Run("WTSGW-B02: A JavaScript project is suggested its dependencies and its test workers", func(t *testing.T) {})
	root := t.TempDir()
	writeAt(t, root, "package.json", `{"devDependencies":{"jest":"29"}}`)
	writeAt(t, root, "pnpm-lock.yaml", "")
	d, p := WatchSuggestion(root)
	names := map[string]string{}
	for _, it := range d.Watch {
		names[it.Name] = it.Level + " " + it.Regenerate
	}
	if names["dependencies"] != "build pnpm install" || names["coverage"] != "cache " {
		t.Errorf("node_modules by pnpm install, coverage a cache: %v", names)
	}
	if len(p.Watch) != 1 || p.Watch[0].Name != "jest workers" || len(p.Watch[0].MaxCPU.Tiers) != 2 {
		t.Errorf("the jest workers with tiers: %+v", p.Watch)
	}
	writeAt(t, root, "package.json", `{"devDependencies":{"jest":"29","vitest":"4"}}`)
	_, p = WatchSuggestion(root)
	for cmd, want := range map[string]string{
		"/opt/node-22/bin/node --max-old-space-size=4096 /p/node_modules/jest-worker/build/workers/processChild.js": "jest workers",
		"node /p/node_modules/vitest/dist/workers/forks.js":                                                         "vitest workers",
		"node /p/node_modules/.bin/vitest run":                                                                      "vitest workers",
		"node (vitest 3)":                                                                                           "vitest workers",
		"claude -p fix the jest-worker/ and node /p/vitest/ leaks":                                                  "",
		"tail -f vitest.log":                                                                                        "",
	} {
		got := ""
		for _, w := range p.Watch {
			if w.Regexp().MatchString(cmd) {
				got = w.Name
			}
		}
		if got != want {
			t.Errorf("%q is %q, want %q", cmd, got, want)
		}
	}
	for _, w := range p.Watch {
		if !w.Anchored() {
			t.Errorf("a suggested pattern is anchored: %s", w.Pattern)
		}
	}
}

func TestWatchSuggestion_rustPython(t *testing.T) {
	t.Run("WTSGW-B03: A Rust and a Python project are suggested their builds", func(t *testing.T) {})
	root := t.TempDir()
	writeAt(t, root, "Cargo.toml", "[package]\n")
	writeAt(t, root, "requirements.txt", "")
	d, _ := WatchSuggestion(root)
	names := map[string]string{}
	for _, it := range d.Watch {
		names[it.Name] = it.Level
	}
	if names["rust build"] != "build" || names["python environment"] != "build" || names["python cache"] != "cache" {
		t.Errorf("target, the environment and the caches: %v", names)
	}
}

func TestWatchSuggestion_brokenManifest(t *testing.T) {
	t.Run("WTSGW-E01: A package.json that does not read suggests no workers", func(t *testing.T) {})
	root := t.TempDir()
	writeAt(t, root, "package.json", "{not json")
	d, p := WatchSuggestion(root)
	if len(d.Watch) == 0 || len(p.Watch) != 0 {
		t.Errorf("the dependencies, no workers: %+v %+v", d.Watch, p.Watch)
	}
}
