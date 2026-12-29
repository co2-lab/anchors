// @anchors
//   code: WTINW
//   ref: WTSGW

package initx

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/co2-lab/anchors/internal/config"
)

// WatchSuggestion is what init offers the project to watch, from the stack it finds at the
// root: the outputs its package managers and compilers write, the test workers its runners
// leave, the worktrees and the machine. It is an example the project edits in its own
// anchors.yaml, never a rule of Anchors: what a stack writes is the project's to name.
//
// Nothing is offered to be cleared or closed by itself beyond the default of each block: the
// outputs only warn (`clear` unset) and the processes close past their limits (the default of
// `processes:`), so the project reads what it accepts before it accepts it.
func WatchSuggestion(root string) (*config.DiskWatch, *config.Processes) {
	has := func(name string) bool {
		_, err := os.Stat(filepath.Join(root, name))
		return err == nil
	}
	d := &config.DiskWatch{Worktrees: &config.DiskWorktrees{Stale: config.DefaultWorktreeStale}}
	p := &config.Processes{Machine: &config.MachineLimits{WarnFreeMemory: config.Single("10%")}}
	if has("package.json") {
		install := "npm install"
		switch {
		case has("pnpm-lock.yaml"):
			install = "pnpm install"
		case has("yarn.lock"):
			install = "yarn install"
		case has("bun.lockb"), has("bun.lock"):
			install = "bun install"
		}
		d.Watch = append(d.Watch, config.DiskItem{Name: "dependencies", Paths: []string{"**/node_modules"},
			Level: "build", Regenerate: install})
		for _, runner := range jsTestRunners(filepath.Join(root, "package.json")) {
			p.Watch = append(p.Watch, runner)
		}
	}
	if has("Cargo.toml") {
		d.Watch = append(d.Watch, config.DiskItem{Name: "rust build", Paths: []string{"target"},
			Level: "build", Regenerate: "cargo build"})
	}
	if has("pyproject.toml") || has("requirements.txt") {
		d.Watch = append(d.Watch,
			config.DiskItem{Name: "python environment", Paths: []string{".venv"}, Level: "build", Regenerate: "pip install -r requirements.txt"},
			config.DiskItem{Name: "python cache", Paths: []string{"**/__pycache__", ".pytest_cache"}, Level: "cache"})
	}
	if has("coverage") || has("package.json") {
		d.Watch = append(d.Watch, config.DiskItem{Name: "coverage", Paths: []string{"coverage"}, Level: "cache"})
	}
	return d, p
}

// jsTestRunners are the workers of the test runners a package.json declares, each with limits
// that fit a laptop and a server alike. The patterns are anchored at the program: a command that
// only cites the runner's name — an agent's prompt, a log being followed — is no worker.
func jsTestRunners(pkg string) []config.ProcessWatch {
	b, err := os.ReadFile(pkg)
	if err != nil {
		return nil
	}
	var m struct {
		Deps    map[string]string `json:"dependencies"`
		DevDeps map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	uses := func(name string) bool {
		_, a := m.Deps[name]
		_, b := m.DevDeps[name]
		return a || b
	}
	cpu := config.Limit{Tiers: []config.LimitTier{
		{When: &config.LimitWhen{CPUs: "<=4"}, Value: "1"},
		{Value: "2"},
	}}
	var out []config.ProcessWatch
	if uses("jest") {
		out = append(out, config.ProcessWatch{Name: "jest workers", Pattern: `^\S*node( -\S+)* \S*/(jest-worker|jest/build)/`,
			MaxAge: "2h", MaxMemory: config.Single("25%"), MaxCPU: cpu})
	}
	if uses("vitest") {
		out = append(out, config.ProcessWatch{Name: "vitest workers", Pattern: `^\S*node( \(vitest|( -\S+)* \S*/vitest(/|\s|$))`,
			MaxAge: "2h", MaxMemory: config.Single("25%"), MaxCPU: cpu})
	}
	return out
}
