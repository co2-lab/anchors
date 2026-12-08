// @anchors
//   code: BFTBR
//   ref: BFSBR

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// releaseFlow is the flow of a project with a work branch, a review branch, a production branch
// and hotfixes taken from production.
func releaseFlow() *BranchFlow {
	return &BranchFlow{
		Merges: map[string][]string{
			"review":     {"develop", "hotfix/*"},
			"production": {"review", "hotfix/*"},
			"develop":    {"review", "production", "hotfix/*"},
		},
		Protected: []string{"review", "production"},
	}
}

func TestBranchFlow_aMergeIsAllowedByItsPair(t *testing.T) {
	t.Run("BFSBR-B01: A merge is allowed when the base's entry names its head", func(t *testing.T) {})
	t.Run("BFSBR-B02: A base no entry names takes any head, unless it is protected", func(t *testing.T) {})
	f := releaseFlow()
	for _, c := range []struct {
		head, base string
		ok         bool
	}{
		{"develop", "review", true}, {"hotfix/login", "review", true}, {"review", "production", true},
		{"hotfix/login", "production", true}, {"production", "develop", true},
		{"develop", "production", false}, {"production", "review", false}, {"feat/x", "review", false},
		{"hotfix/a/b", "production", false},
		{"feat/x", "feat/y", true},
	} {
		if ok, _ := f.MergeAllowed(c.head, c.base); ok != c.ok {
			t.Errorf("%s → %s: allowed %v, want %v", c.head, c.base, ok, c.ok)
		}
	}
	if _, heads := f.MergeAllowed("develop", "production"); strings.Join(heads, ",") != "review,hotfix/*" {
		t.Errorf("a refusal names what the base takes: %v", heads)
	}
	guarded := &BranchFlow{Protected: []string{"production"}}
	if ok, _ := guarded.MergeAllowed("review", "production"); ok {
		t.Error("a protected base no entry names takes nothing")
	}
	var none *BranchFlow
	if ok, _ := none.MergeAllowed("develop", "production"); !ok || none.IsProtected("production") {
		t.Error("no flow declared guards nothing")
	}
}

func TestBranchFlow_patterns(t *testing.T) {
	t.Run("BFSBR-B03: A branch pattern is a glob whose * does not cross /, or a regular expression after re:", func(t *testing.T) {})
	for _, c := range []struct {
		pat, branch string
		ok          bool
	}{
		{"hotfix/*", "hotfix/login", true}, {"hotfix/*", "hotfix/a/b", false}, {"review", "review", true},
		{"review", "review-2", false}, {"re:release/v[0-9]+", "release/v12", true}, {"re:release/v[0-9]+", "xrelease/v1", false},
	} {
		if BranchMatches(c.pat, c.branch) != c.ok {
			t.Errorf("%q ~ %q: want %v", c.pat, c.branch, c.ok)
		}
	}
	f := &BranchFlow{Merges: map[string][]string{"release/*": {"develop"}, "release/hot": {"hotfix/*"}}}
	if ok, _ := f.MergeAllowed("hotfix/x", "release/hot"); !ok {
		t.Error("the entry naming the base exactly wins over a pattern matching it")
	}
	if ok, _ := f.MergeAllowed("develop", "release/1"); !ok {
		t.Error("a pattern entry rules the bases it matches")
	}
	if !releaseFlow().IsProtected("production") || releaseFlow().IsProtected("develop") {
		t.Error("the protected branches are those named")
	}
}

func TestBranchFlow_aBadPatternDoesNotLoad(t *testing.T) {
	t.Run("BFSBR-E01: A branch pattern that is neither a glob nor a regular expression refuses the configuration", func(t *testing.T) {})
	dir := t.TempDir()
	for _, bad := range []string{"  merges:\n    review: [\"re:(\"]\n", "  protected: [\"[\"]\n",
		"  transitions:\n    - {from: \"re:(\", to: review, label: x}\n", "  transitions:\n    - {from: develop, to: review}\n"} {
		p := filepath.Join(dir, "anchors.yaml")
		if err := os.WriteFile(p, []byte("version: 8\nbranch_flow:\n"+bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "branch_flow") {
			t.Errorf("a bad pattern refuses the configuration, naming branch_flow: %v", err)
		}
	}
	p := filepath.Join(dir, "anchors.yaml")
	if err := os.WriteFile(p, []byte("version: 8\nbranch_flow:\n  merges:\n    review: [develop]\n  protected: [review]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil || c.BranchFlow == nil || !c.BranchFlow.IsProtected("review") {
		t.Errorf("the flow loads: %v %+v", err, c)
	}
}

func TestBranchFlow_basesOfAHead(t *testing.T) {
	t.Run("BFSBR-B04: The bases a head merges into are the named bases whose entry takes it", func(t *testing.T) {})
	f := &BranchFlow{Merges: map[string][]string{
		"production": {"hotfix/*", "review"},
		"develop":    {"feat/*", "hotfix/*"},
		"review":     {"develop"},
		"release/*":  {"hotfix/*"},
	}}
	for head, want := range map[string]string{"hotfix/login": "develop,production", "develop": "review", "feat/x": "develop", "chore/y": ""} {
		if got := strings.Join(f.BasesOf(head), ","); got != want {
			t.Errorf("BasesOf(%q) = %q, want %q", head, got, want)
		}
	}
	var none *BranchFlow
	if none.BasesOf("feat/x") != nil {
		t.Error("a nil flow names no base")
	}
}

func TestBranchFlow_transitions(t *testing.T) {
	t.Run("BFSBR-B05: A merge's label is the first transition whose from and to match it", func(t *testing.T) {})
	f := &BranchFlow{Transitions: []BranchTransition{
		{From: "hotfix/*", To: "production", Label: "hotfix"},
		{From: "re:.+", To: "production", Label: "promotion"},
		{From: "production", To: "develop", Label: "back-merge"},
	}}
	cases := map[[2]string]string{
		{"hotfix/login", "production"}: "hotfix",
		{"develop", "production"}:      "promotion",
		{"production", "develop"}:      "back-merge",
		{"develop", "review"}:          "",
	}
	for pair, want := range cases {
		if got := f.TransitionOf(pair[0], pair[1]); got != want {
			t.Errorf("%s → %s: %q, want %q", pair[0], pair[1], got, want)
		}
	}
	var none *BranchFlow
	if none.TransitionOf("a", "b") != "" {
		t.Error("no flow labels nothing")
	}
}

func TestBranchFlow_entries(t *testing.T) {
	t.Run("BFSBR-B06: The entry ruling a base, and the entries taking a head, patterns included", func(t *testing.T) {})
	f := &BranchFlow{Merges: map[string][]string{
		"production": {"develop"},
		"release/*":  {"develop", "hotfix/*"},
	}}
	if k, heads, ok := f.EntryOf("release/1"); !ok || k != "release/*" || len(heads) != 2 {
		t.Errorf("a pattern entry rules release/1: %q %v %v", k, heads, ok)
	}
	if k, _, ok := f.EntryOf("production"); !ok || k != "production" {
		t.Errorf("the exact entry: %q %v", k, ok)
	}
	if _, _, ok := f.EntryOf("main"); ok {
		t.Error("no entry rules main")
	}
	if got := strings.Join(f.EntriesTaking("develop"), ","); got != "production,release/*" {
		t.Errorf("the entries taking develop: %s", got)
	}
	var none *BranchFlow
	if _, _, ok := none.EntryOf("x"); ok || none.EntriesTaking("x") != nil {
		t.Error("no flow rules nothing")
	}
}

func TestBranchFlowPropagate(t *testing.T) {
	load := func(t *testing.T, body string) (*Config, error) {
		p := filepath.Join(t.TempDir(), "anchors.yaml")
		if err := os.WriteFile(p, []byte("version: 8\nbranch_flow:\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
		return Load(p)
	}
	t.Run("BFSBR-B07: A flow declares what must propagate, and how long it may wait", func(t *testing.T) {
		for within, want := range map[string]time.Duration{"2d": 48 * time.Hour, "12h": 12 * time.Hour, "": 0} {
			body := "  propagate:\n    production: [review, develop]\n"
			if within != "" {
				body += "  propagate_within: " + within + "\n"
			}
			c, err := load(t, body)
			if err != nil || len(c.BranchFlow.Propagate["production"].To) != 2 || c.BranchFlow.PropagateWindow() != want {
				t.Errorf("%q: %v %+v", within, err, c)
			}
		}
		if (*BranchFlow)(nil).PropagateWindow() != 0 {
			t.Error("no flow, no window")
		}
	})
	t.Run("BFSBR-B08: An entry says its mode and its own window; the list form is required with the flow's window", func(t *testing.T) {
		c, err := load(t, "  propagate_within: 1d\n  propagate:\n    production: [develop]\n    review: {to: [develop], mode: warn}\n    \"hotfix/*\": {to: [develop], mode: required, within: 3d}\n")
		if err != nil {
			t.Fatal(err)
		}
		f := c.BranchFlow
		if f.PropagateModeOf("production") != PropagateRequired || f.PropagateModeOf("review") != PropagateWarn || f.PropagateModeOf("hotfix/*") != PropagateRequired {
			t.Errorf("modes: %+v", f.Propagate)
		}
		if d, w := f.PropagateWindowOf("hotfix/*"); d != 72*time.Hour || w != "3d" {
			t.Errorf("its own window: %v %q", d, w)
		}
		if d, w := f.PropagateWindowOf("production"); d != 24*time.Hour || w != "1d" {
			t.Errorf("the flow's window: %v %q", d, w)
		}
		if got := f.PropagateKeys(); strings.Join(got, ",") != "hotfix/*,production,review" {
			t.Errorf("keys: %v", got)
		}
		if !IsBranchPattern("hotfix/*") || !IsBranchPattern("re:rel-.*") || IsBranchPattern("develop") {
			t.Error("a pattern is a glob or re:")
		}
		out, err := yaml.Marshal(f.Propagate)
		if err != nil || !strings.Contains(string(out), "production:\n    - develop") || !strings.Contains(string(out), "mode: warn") {
			t.Errorf("written back: %v\n%s", err, out)
		}
	})
	t.Run("BFSBR-E02: A propagation of a pattern, to itself, or with an unreadable window is refused", func(t *testing.T) {
		for _, bad := range []string{"  propagate:\n    production: [\"hotfix/*\"]\n", "  propagate:\n    production: [production]\n",
			"  propagate:\n    production: [review]\n  propagate_within: soon\n",
			"  propagate:\n    \"hotfix/*\": [develop]\n",
			"  propagate:\n    review: {to: [develop], mode: sometimes}\n",
			"  propagate:\n    review: {to: [develop], when: always}\n",
			"  propagate:\n    review: {to: [develop], within: soon}\n",
			"  propagate:\n    review: {mode: warn}\n"} {
			if _, err := load(t, bad); err == nil || !strings.Contains(err.Error(), "branch_flow") {
				t.Errorf("%q: %v", bad, err)
			}
		}
	})
}
