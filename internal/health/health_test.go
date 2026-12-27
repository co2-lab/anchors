// @anchors
//   code: HLTSA
//   ref: DCTRO

package health

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/co2-lab/anchors/internal/load"
	"github.com/co2-lab/anchors/internal/snapshot"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testkit"
)

func hasFinding(r Report, check, subject string) bool {
	for _, f := range r.Findings {
		if f.Check == check && f.Subject == subject {
			return true
		}
	}
	return false
}

// A toy project on disk + a graph consistent with it, except for the problems we want
// the doctor to catch.
func setup(t *testing.T) (string, *mapx.Graph, *config.Config) {
	t.Helper()
	root := t.TempDir()
	// files that EXIST
	write := func(rel string) {
		full := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		_ = os.WriteFile(full, []byte("x"), 0o644)
	}
	write("Login.spec.md")
	write("Login.tsx")
	write("Orphan.tsx") // code without a spec
	write("guides/G.md")

	g := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "Login.spec.md", Kind: mapx.KindSpec, Code: "LOGIX"},
			{ID: "Login.tsx", Kind: mapx.KindCode},
			{ID: "Orphan.tsx", Kind: mapx.KindCode},                   // code without a spec: acceptable, NOT reported
			{ID: "guides/G.md", Kind: mapx.KindGuide},                 // governs nothing → guide-sem-governo
			{ID: "Sumido.spec.md", Kind: mapx.KindSpec, Code: "SUMI"}, // in the map, no file → no-fantasma
		},
		Edges: []mapx.Edge{
			{From: "Login.spec.md", To: "Login.tsx", Type: mapx.EdgeSpecifies},
			{From: "Login.spec.md", To: "Sumido.spec.md", Type: mapx.EdgeGoverns},
		},
	}
	cfg := &config.Config{
		Layers: map[string]config.Layer{
			"spec":    {Kind: "spec"},
			"code":    {Kind: "code"},
			"guide":   {Kind: "guide"},
			"feature": {Kind: "feature"}, // declared but WITHOUT files → camada-vazia
		},
		Gates: []config.Gate{
			{Name: "spec-complete", On: []string{"spec"}, Check: "non-empty"},
		},
	}
	return root, g, cfg
}

func TestDiagnose_mapFidelity(t *testing.T) {
	t.Run("DCTRO-B03: A node whose file is gone is a ghost", func(t *testing.T) {})
	root, g, cfg := setup(t)
	r := Diagnose(g, cfg, root)
	if !hasFinding(r, "no-fantasma", "Sumido.spec.md") {
		t.Error("it should detect a ghost node (in the map, no file)")
	}
}

func TestDiagnose_deadEdge(t *testing.T) {
	t.Run("DCTRO-B04: An edge to an unknown node is dead", func(t *testing.T) {})
	root, g, cfg := setup(t)
	g.Edges = append(g.Edges, mapx.Edge{From: "Login.spec.md", To: "Nowhere.tsx", Type: mapx.EdgeSpecifies})
	r := Diagnose(g, cfg, root)
	if !hasFinding(r, "aresta-morta", "Login.spec.md → Nowhere.tsx") {
		t.Errorf("an edge to a node the map does not know is dead: %+v", r.Findings)
	}
	// Edges between known nodes are not dead, even when one node's file is gone.
	if hasFinding(r, "aresta-morta", "Login.spec.md → Sumido.spec.md") {
		t.Error("an edge between known nodes is not dead")
	}
}

func TestDiagnose_orphans(t *testing.T) {
	t.Run("DCTRO-X01: Code without a spec is not reported", func(t *testing.T) {})
	root, g, cfg := setup(t)
	r := Diagnose(g, cfg, root)
	// Code WITHOUT a spec is NOT an orphan — it is the normal case (utils, constants, hooks).
	for _, f := range r.Findings {
		if f.Subject == "Orphan.tsx" {
			t.Errorf("code without a spec is acceptable; it should not be reported: %+v", f)
		}
	}
	// Login.spec has code LOGIX → NOT identidade-ausente
	if hasFinding(r, "identidade-ausente", "Login.spec.md") {
		t.Error("Login.spec has a code; it should not be identidade-ausente")
	}
}

func TestDiagnose_specWithoutRealization(t *testing.T) {
	t.Run("DCTRO-B05: A spec that points at nothing has no realization", func(t *testing.T) {})
	root, g, cfg := setup(t)
	r := Diagnose(g, cfg, root)
	if !hasFinding(r, "spec-sem-realizacao", "Sumido.spec.md") {
		t.Errorf("a spec with no outgoing edge has no realization: %+v", r.Findings)
	}
	if hasFinding(r, "spec-sem-realizacao", "Login.spec.md") {
		t.Error("Login.spec specifies Login.tsx; it is realized")
	}
}

func TestDiagnose_looseLayers(t *testing.T) {
	t.Run("DCTRO-B12: A declared layer with no node of its kind is empty", func(t *testing.T) {})
	t.Run("DCTRO-B13: A guide that governs nothing is reported", func(t *testing.T) {})
	root, g, cfg := setup(t)
	r := Diagnose(g, cfg, root)
	if !hasFinding(r, "camada-vazia", "feature") {
		t.Error("it should detect the 'feature' layer declared but empty")
	}
	cfg.Layers["feature"] = config.Layer{Kind: "feature", MayBeEmpty: true}
	if hasFinding(Diagnose(g, cfg, root), "camada-vazia", "feature") {
		t.Error("a layer that may be empty is not reported")
	}
	if !hasFinding(r, "guide-sem-governo", "guides/G.md") {
		t.Error("it should detect a guide that governs nothing")
	}
}

func TestDiagnose_missingIdentity(t *testing.T) {
	t.Run("DCTRO-B06: A spec without a code has no identity", func(t *testing.T) {})
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "NoCode.spec.md"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "NoCode.tsx"), []byte("x"), 0o644)
	g := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "NoCode.spec.md", Kind: mapx.KindSpec, Code: ""}, // no code
			{ID: "NoCode.tsx", Kind: mapx.KindCode},
		},
		Edges: []mapx.Edge{{From: "NoCode.spec.md", To: "NoCode.tsx", Type: mapx.EdgeSpecifies}},
	}
	r := Diagnose(g, &config.Config{Layers: map[string]config.Layer{}}, root)
	if !hasFinding(r, "identidade-ausente", "NoCode.spec.md") {
		t.Error("a spec without a code should be identidade-ausente (the invisible orphan)")
	}
}

func findingSeverity(r Report, check, subject string) (Severity, bool) {
	for _, f := range r.Findings {
		if f.Check == check && f.Subject == subject {
			return f.Severity, true
		}
	}
	return "", false
}

func TestCheckDuplicateCodes(t *testing.T) {
	t.Run("DCTRO-B07: A code owned by units of different domains is a duplicate identity", func(t *testing.T) {})
	t.Run("DCTRO-B08: Units of the same domain may share a code", func(t *testing.T) {})
	t.Run("DCTRO-B09: Only specs, features, tests and code own a code", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		// a single unit with code UNIQ — no collision
		{ID: "features/a/screens/A.spec.md", Kind: mapx.KindSpec, Code: "UNIQ"},
		{ID: "features/a/screens/A.tsx", Kind: mapx.KindCode, Code: "UNIQ"},
		// intra-feature: lib + screens of the SAME feature 'b' with INTR
		{ID: "features/b/lib/x.ts", Kind: mapx.KindCode, Code: "INTR"},
		{ID: "features/b/screens/X.tsx", Kind: mapx.KindCode, Code: "INTR"},
		// cross-domain: distinct features with CROSS → Warn
		{ID: "features/auth/screens/S.tsx", Kind: mapx.KindCode, Code: "CROSS"},
		{ID: "features/dash/screens/H.tsx", Kind: mapx.KindCode, Code: "CROSS"},
		// a doc is NOT an owner: it only references CROSS
		{ID: "guides/report.md", Kind: mapx.KindDoc, Code: "CROSS"},
		// a doc in another domain referencing UNIQ does not make it a duplicate
		{ID: "docs/unique.md", Kind: mapx.KindDoc, Code: "UNIQ"},
	}}
	r := Diagnose(g, &config.Config{Layers: map[string]config.Layer{}}, t.TempDir())

	if hasFinding(r, "identidade-duplicada", "UNIQ") {
		t.Error("UNIQ has a single owner — it should not be a duplicate")
	}
	// intra-feature (lib+screen of the same feature) is legitimate sharing — NOT reported
	// (a finding that never demands action is noise).
	if hasFinding(r, "identidade-duplicada", "INTR") {
		t.Error("INTR (intra-feature) is legitimate; it should not give a finding")
	}
	// only the cross-domain collision is reported, as Warn, naming both owners.
	if sev, ok := findingSeverity(r, "identidade-duplicada", "CROSS"); !ok || sev != Warn {
		t.Errorf("CROSS (cross-domain) should be Warn, got sev=%v ok=%v", sev, ok)
	}
	for _, f := range r.Findings {
		if f.Subject == "CROSS" && (!strings.Contains(f.Detail, "features/auth/screens/S") ||
			!strings.Contains(f.Detail, "features/dash/screens/H") || strings.Contains(f.Detail, "guides/report")) {
			t.Errorf("the finding must name exactly the owning units: %s", f.Detail)
		}
	}
}

func TestCheckDuplicateCodes_unitAndOptOut(t *testing.T) {
	t.Run("DCTRO-B10: The files of one unit count as one owner", func(t *testing.T) {
		g := &mapx.Graph{Nodes: []mapx.Node{
			// At the root each path is its own top-level domain, so only the unit's
			// identity keeps the four files from colliding.
			{ID: "Login.spec.md", Kind: mapx.KindSpec, Code: "LOGIN"},
			{ID: "Login.feature", Kind: mapx.KindFeature, Code: "LOGIN"},
			{ID: "Login.test.tsx", Kind: mapx.KindTest, Code: "LOGIN"},
			{ID: "Login.tsx", Kind: mapx.KindCode, Code: "LOGIN"},
		}}
		cfg := &config.Config{Derived: &config.Derived{Files: map[string]config.Padroes{"test": {"{{dir}}/{{name}}.test.{{ext}}"}}}}
		if fs := checkDuplicateCodes(g, cfg); len(fs) != 0 {
			t.Fatalf("one unit's pieces are one owner: %+v", fs)
		}
		if fs := checkDuplicateCodes(g, &config.Config{}); len(fs) != 1 {
			t.Fatalf("with no template naming a test, its name is its own unit: %+v", fs)
		}
	})
	t.Run("DCTRO-B11: A file that declares a shared code is not an owner", func(t *testing.T) {
		g := &mapx.Graph{Nodes: []mapx.Node{
			{ID: "apps/Login.tsx", Kind: mapx.KindCode, Code: "LOGIN"},
			{ID: "packages/e2e/flow.test.ts", Kind: mapx.KindTest, Code: "LOGIN", SharedCode: true},
		}}
		if fs := checkDuplicateCodes(g, nil); len(fs) != 0 {
			t.Fatalf("a shared-code file does not collide: %+v", fs)
		}
		g.Nodes[1].SharedCode = false
		if fs := checkDuplicateCodes(g, nil); len(fs) != 1 {
			t.Fatalf("without the opt-out the two domains collide: %+v", fs)
		}
	})
}

func TestCheckGateCoverage(t *testing.T) {
	t.Run("DCTRO-B14: A spec, feature or test kind that no gate confronts is reported", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "a.spec.md", Kind: mapx.KindSpec}, {ID: "a.feature", Kind: mapx.KindFeature},
		{ID: "a_test.go", Kind: mapx.KindTest}, {ID: "a.go", Kind: mapx.KindCode},
		{ID: "README.md", Kind: mapx.KindDoc},
	}}
	cfg := &config.Config{Gates: []config.Gate{{Name: "g", On: []string{"feature"}}}}
	var got []string
	for _, f := range checkGateCoverage(g, cfg) {
		if f.Check != "kind-sem-gate" || f.Severity != Warn {
			t.Errorf("wrong finding: %+v", f)
		}
		got = append(got, f.Subject)
	}
	if strings.Join(got, ",") != "spec,test" {
		t.Fatalf("spec and test lack a gate (feature has one, code and doc need none), got %v", got)
	}
}

// A typo in `skip_on` is the most misleading error: it matches no perspective, the gate
// keeps running in both, and the author believes it switched it off in one. A silent
// failure on the dangerous side — whoever wrote it wanted LESS execution and got more.
func TestCheckSkipOnValid(t *testing.T) {
	t.Run("DCTRO-B15: An unknown perspective in skip_on names the gate and the value", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "with-typo", SkipOn: []string{"chnage"}},
		{Name: "right", SkipOn: []string{config.PerspectiveAll}},
		{Name: "undeclared"},
	}}

	fs := checkSkipOnValid(cfg)
	if len(fs) != 1 {
		t.Fatalf("only the typo should be accused, got %d: %+v", len(fs), fs)
	}
	if fs[0].Subject != "with-typo" {
		t.Errorf("the finding must name the gate: %+v", fs[0])
	}
	if !strings.Contains(fs[0].Detail, "chnage") {
		t.Errorf("the finding must quote the invalid value: %q", fs[0].Detail)
	}
}

// A gate skipped for a missing tool is indistinguishable from a gate that passed, for
// whoever only looks at the green of `check`. The doctor is where that difference must
// show — without this warning the project would be uncovered exactly as long as nobody
// noticed.
func TestDoctorWarnsMissingToolAsWarn(t *testing.T) {
	t.Run("DCTRO-B16: A gate whose tool is not on the PATH is reported with its install hint", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "no-secret-leaked", NeedsTool: "binario-inexistente-xyz", InstallHint: "brew install foo"},
		{Name: "gate-without-tool"},
		{Name: "gate-with-tool", NeedsTool: "sh"},
	}}

	fs := checkMissingTools(cfg)
	if len(fs) != 1 {
		t.Fatalf("only the gate with a MISSING tool should give a finding; got %d: %+v", len(fs), fs)
	}
	if fs[0].Severity != Warn {
		t.Errorf("the declared coverage is not the real one — that is Warn, got %q", fs[0].Severity)
	}
	if fs[0].Subject != "no-secret-leaked" {
		t.Errorf("the finding must point at the disabled GATE, got %q", fs[0].Subject)
	}
	// The warning must end in an action: without the hint the reader knows the problem
	// and not the fix.
	if !strings.Contains(fs[0].Detail, "brew install foo") {
		t.Errorf("the warning must carry the install_hint; got: %q", fs[0].Detail)
	}
}

// --- git ---

// rootOutsideRepo returns a directory under no `.git` — otherwise the test would be a
// false positive when run from inside Anchors' own repo.
func rootOutsideRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if hasRepo(dir) {
		t.Skipf("the temporary directory %s is inside a git repo", dir)
	}
	return dir
}

// The doctor exists to warn AHEAD. A missing git is the same class as
// `ferramenta-ausente`: nothing fails loudly, so the silence is what costs.
func TestDoctorWarnsProjectWithoutRepository(t *testing.T) {
	t.Run("DCTRO-B18: A project under no repository is told to initialize one", func(t *testing.T) {})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed — this test covers the 'git exists, repo does not' case")
	}
	dir := rootOutsideRepo(t)

	fs := checkGitMissing(&config.Config{}, dir)

	if len(fs) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(fs), fs)
	}
	if fs[0].Check != "git-ausente" || fs[0].Severity != Warn {
		t.Errorf("wrong finding: %+v", fs[0])
	}
	// The message must say the FIX — initialize, not install.
	if !strings.Contains(fs[0].Detail, "git init") {
		t.Errorf("the message should say to initialize the repo: %s", fs[0].Detail)
	}
	if strings.Contains(fs[0].Detail, "PATH") {
		t.Errorf("git IS installed here — pointing at the PATH sends the reader where the problem is not: %s", fs[0].Detail)
	}
}

// An existing repo is not a finding — an "alert" that never demands action is noise.
func TestDoctorDoesNotComplainWithRepository(t *testing.T) {
	t.Run("DCTRO-B19: A .git in the root or an ancestor, as a folder or a file, is a repository", func(t *testing.T) {})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := rootOutsideRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	if fs := checkGitMissing(&config.Config{}, dir); len(fs) != 0 {
		t.Errorf("a present repo should not give a finding: %+v", fs)
	}
}

// A subfolder of a repo IS already versioned: complaining there would ask for a nested repo.
func TestDoctorDoesNotComplainInRepoSubfolder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := rootOutsideRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "packages", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	if fs := checkGitMissing(&config.Config{}, sub); len(fs) != 0 {
		t.Errorf("a repo subfolder is already versioned: %+v", fs)
	}
}

// Worktrees and submodules have `.git` as a FILE (a `gitdir:` pointer). Treating it as
// "no repo" would ask to reinitialize on top of a valid worktree.
func TestDoctorAcceptsGitAsFile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := rootOutsideRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: /other/.git/worktrees/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if fs := checkGitMissing(&config.Config{}, dir); len(fs) != 0 {
		t.Errorf("`.git` as a file is a worktree/submodule — a real repo exists: %+v", fs)
	}
}

// In `github` mode the missing repository stops being debt and becomes a blocker: the
// work queue LIVES in a repository's issues. The message must say so.
func TestDoctorInGitHubModeSaysTheQueueHasNowhereToComeFrom(t *testing.T) {
	t.Run("DCTRO-B20: In GitHub mode a missing repository names the work queue", func(t *testing.T) {})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := rootOutsideRepo(t)
	cfg := &config.Config{Workflow: &config.Workflow{
		Mode:   config.ModeGitHub,
		Repo:   "acme/exemplo",
		Labels: []string{"anchors"},
	}}

	fs := checkGitMissing(cfg, dir)

	if len(fs) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(fs))
	}
	if !strings.Contains(fs[0].Detail, "fila de trabalho") && !strings.Contains(fs[0].Detail, "work queue") {
		t.Errorf("in github mode the message must name the real blocker: %s", fs[0].Detail)
	}
}

// The case the doctor covers and `init` cannot: git NOT INSTALLED. The fix is to install,
// not to initialize — asking for `git init` on a machine without git sends the user to
// the wrong place.
func TestDoctorWithoutBinaryAsksToInstallNotInitialize(t *testing.T) {
	t.Run("DCTRO-B17: A missing git binary is told to install, not to initialize", func(t *testing.T) {})
	// `installed=false` injected: without it this case would only run on a machine
	// without git, and stay SKIP forever.
	fs := gitMissing(&config.Config{}, t.TempDir(), false)

	if len(fs) != 1 || fs[0].Subject != "git" {
		t.Fatalf("expected a finding about the binary: %+v", fs)
	}
	if strings.Contains(fs[0].Detail, "git init") {
		t.Errorf("without the binary `git init` does not run — asking for it is the wrong place: %s", fs[0].Detail)
	}
}

// --- plan needs ---

func plans(ns ...mapx.Node) *mapx.Graph {
	g := &mapx.Graph{}
	for _, n := range ns {
		n.Kind = mapx.KindPlan
		g.Nodes = append(g.Nodes, n)
	}
	// the edges the build would create: only to an existing target
	exists := map[string]bool{}
	for _, n := range g.Nodes {
		exists[n.ID] = true
	}
	for _, n := range g.Nodes {
		for _, target := range n.Needs {
			if exists[target] {
				g.Edges = append(g.Edges, mapx.Edge{From: n.ID, To: target, Type: mapx.EdgeNeeds})
			}
		}
	}
	return g
}

// A `needs` to a missing plan is INVISIBLE in the graph — the build drops the edge. And
// the effect is the declared work order simply not holding.
func TestNeedsToMissingPlanIsReported(t *testing.T) {
	t.Run("DCTRO-B21: A needs to a plan that does not exist is broken", func(t *testing.T) {})
	g := plans(
		mapx.Node{ID: "plans/0001-base.md"},
		mapx.Node{ID: "plans/0002-feature.md", Needs: []string{"plans/0099-nao-existe.md"}},
	)

	fs := checkPlanNeeds(g)

	if len(fs) != 1 || fs[0].Check != "needs-quebrado" {
		t.Fatalf("expected needs-quebrado, got %+v", fs)
	}
	if !strings.Contains(fs[0].Detail, "0099-nao-existe") {
		t.Errorf("the message must name the missing target: %s", fs[0].Detail)
	}
}

// A cycle: none of the plans can ever start. Without this check the board holds cards
// nobody takes and nobody knows why.
func TestNeedsCycleIsReportedWithThePath(t *testing.T) {
	t.Run("DCTRO-B22: A cycle of needs gives one finding naming only the cycle, the same on every run", func(t *testing.T) {})
	g := plans(
		mapx.Node{ID: "plans/a.md", Needs: []string{"plans/b.md"}},
		mapx.Node{ID: "plans/b.md", Needs: []string{"plans/a.md"}},
	)

	fs := checkPlanNeeds(g)

	if len(fs) != 1 || fs[0].Check != "needs-ciclo" {
		t.Fatalf("expected needs-ciclo, got %+v", fs)
	}
	// The path is what makes the finding actionable.
	if !strings.Contains(fs[0].Detail, "→") {
		t.Errorf("the message must show the cycle's path: %s", fs[0].Detail)
	}
}

// A legitimate chain (A ← B ← C) is not a cycle, and a project that declares a correct
// order cannot get a finding.
func TestLegitimateChainIsNotAFinding(t *testing.T) {
	t.Run("DCTRO-B23: A chain in order, or no plan at all, gives nothing", func(t *testing.T) {})
	g := plans(
		mapx.Node{ID: "plans/0001-fundacao.md"},
		mapx.Node{ID: "plans/0002-backend.md", Needs: []string{"plans/0001-fundacao.md"}},
		mapx.Node{ID: "plans/0003-tela.md", Needs: []string{"plans/0002-backend.md"}},
	)

	if fs := checkPlanNeeds(g); len(fs) != 0 {
		t.Errorf("a chain in order is not a finding: %+v", fs)
	}
}

// A project without any plan: nothing to check.
func TestNoPlansReportsNothing(t *testing.T) {
	if fs := checkPlanNeeds(&mapx.Graph{}); len(fs) != 0 {
		t.Errorf("without plans there are no needs to check: %+v", fs)
	}
}

// --- signals ---

func TestCheckMissingSignals(t *testing.T) {
	code := func(id string, s *mapx.TestSignal) mapx.Node {
		return mapx.Node{ID: id, Kind: mapx.KindCode, Signal: s}
	}
	test := func(id string, s *mapx.TestSignal) mapx.Node {
		return mapx.Node{ID: id, Kind: mapx.KindTest, Signal: s}
	}
	find := func(fs []Finding, subject string) (Finding, bool) {
		for _, f := range fs {
			if f.Check == "sinal-ausente" && f.Subject == subject {
				return f, true
			}
		}
		return Finding{}, false
	}

	t.Run("DCTRO-B24: Tests without results and code without coverage are warnings", func(t *testing.T) {
		fs := checkMissingSignals(&mapx.Graph{Nodes: []mapx.Node{test("a_test.go", nil), code("a.go", nil)}})
		if f, ok := find(fs, "execução (JUnit)"); !ok || f.Severity != Warn {
			t.Errorf("tests without execution results are a warning: %+v", fs)
		}
		if f, ok := find(fs, "cobertura (lcov)"); !ok || f.Severity != Warn {
			t.Errorf("code without coverage is a warning: %+v", fs)
		}
		ran := &mapx.TestSignal{Passed: 1, TotalLines: 10}
		fs = checkMissingSignals(&mapx.Graph{Nodes: []mapx.Node{test("a_test.go", ran), code("a.go", ran)}})
		if _, ok := find(fs, "execução (JUnit)"); ok {
			t.Errorf("one test with results is enough: %+v", fs)
		}
		if _, ok := find(fs, "cobertura (lcov)"); ok {
			t.Errorf("one file with coverage is enough: %+v", fs)
		}
	})

	t.Run("DCTRO-B25: Missing or partial mutation is informational", func(t *testing.T) {
		fs := checkMissingSignals(&mapx.Graph{Nodes: []mapx.Node{code("a.go", nil), code("b.go", nil)}})
		if f, ok := find(fs, "mutação"); !ok || f.Severity != Info {
			t.Errorf("no mutation signal is informational: %+v", fs)
		}
		killed := &mapx.TestSignal{MutantsKilled: 3, TotalLines: 5}
		fs = checkMissingSignals(&mapx.Graph{Nodes: []mapx.Node{code("a.go", killed), code("b.go", nil)}})
		f, ok := find(fs, "mutação (parcial)")
		if !ok || f.Severity != Info || !strings.Contains(f.Detail, "1 of 2") && !strings.Contains(f.Detail, "1 de 2") {
			t.Errorf("partial mutation is informational with m of n: %+v", fs)
		}
		fs = checkMissingSignals(&mapx.Graph{Nodes: []mapx.Node{code("a.go", killed), code("b.go", killed)}})
		if len(fs) != 0 {
			t.Errorf("every file with coverage and mutation gives nothing: %+v", fs)
		}
	})
}

// --- the report ---

func TestDiagnose_sortsAndCounts(t *testing.T) {
	t.Run("DCTRO-B01: The report is sorted by check then subject, and counts the map", func(t *testing.T) {})
	root, g, cfg := setup(t)
	g.Nodes = append(g.Nodes, mapx.Node{ID: "A.spec.md", Kind: mapx.KindSpec, Code: "AAAA"})
	r := Diagnose(g, cfg, root)
	if r.Nodes != len(g.Nodes) || r.Edges != len(g.Edges) || r.Layers != len(cfg.Layers) {
		t.Fatalf("counts = %d/%d/%d, want %d/%d/%d", r.Nodes, r.Edges, r.Layers, len(g.Nodes), len(g.Edges), len(cfg.Layers))
	}
	if len(r.Findings) < 3 {
		t.Fatalf("setup: the toy project has several findings: %+v", r.Findings)
	}
	for i := 1; i < len(r.Findings); i++ {
		a, b := r.Findings[i-1], r.Findings[i]
		if a.Check > b.Check || a.Check == b.Check && a.Subject > b.Subject {
			t.Fatalf("findings out of order at %d: %+v then %+v", i, a, b)
		}
	}
}

func TestReport_Warnings(t *testing.T) {
	t.Run("DCTRO-B02: Warnings keeps only the warnings", func(t *testing.T) {})
	r := Report{Findings: []Finding{
		{"a", Warn, "x", ""}, {"b", Info, "y", ""}, {"c", Warn, "z", ""},
	}}
	w := r.Warnings()
	if len(w) != 2 || w[0].Check != "a" || w[1].Check != "c" {
		t.Fatalf("Warnings = %+v, want the two warnings in order", w)
	}
}

// A project with nothing wrong gives the doctor nothing to warn about: every check that
// finds nothing adds nothing.
func TestDiagnose_healthyProjectHasNoWarnings(t *testing.T) {
	t.Run("DCTRO-I01: A healthy project has no warnings", func(t *testing.T) {})
	root := rootOutsideRepo(t)
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	os.MkdirAll(filepath.Join(root, "pkg"), 0o755)
	for _, f := range []string{"pkg/a.spec.md", "pkg/a.go", "pkg/a_test.go", "guide.md"} {
		os.WriteFile(filepath.Join(root, f), []byte("# A\n"), 0o644)
	}
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".anchors/\nanchors.graph.yaml.lock*\n"), 0o644)
	full := &mapx.TestSignal{Passed: 1, TotalLines: 3, MutantsKilled: 1}
	g := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "pkg/a.spec.md", Kind: mapx.KindSpec, Code: "AAAA"},
			{ID: "pkg/a.go", Kind: mapx.KindCode, Code: "AAAA", Signal: full},
			{ID: "pkg/a_test.go", Kind: mapx.KindTest, Code: "AAAA", Signal: full},
			{ID: "guide.md", Kind: mapx.KindGuide},
		},
		Edges: []mapx.Edge{
			{From: "pkg/a.spec.md", To: "pkg/a.go", Type: mapx.EdgeSpecifies},
			{From: "guide.md", To: "pkg/a.spec.md", Type: mapx.EdgeGoverns},
		},
	}
	cfg := &config.Config{
		Layers: map[string]config.Layer{"spec": {Kind: "spec"}, "code": {Kind: "code"}, "test": {Kind: "test"}},
		Gates:  []config.Gate{{Name: "g", On: []string{"spec", "test"}}},
		// the free space measured is this machine's: a full disk here is not the project's
		Disk: &config.DiskWatch{WarnFree: config.Limit{Tiers: []config.LimitTier{{Value: "1B"}}}},
	}
	if w := Diagnose(g, cfg, root).Warnings(); len(w) != 0 {
		t.Fatalf("a healthy project has no warnings: %+v", w)
	}
}

// The DFS started from each plan in map order, and the reported path began at the plan
// the walk started from: with `x → a ⇄ b` the finding changed between runs and could read
// "x → a → b → a", naming a plan that is not in the cycle.
func TestNeedsCycleNamesOnlyTheCycleDeterministically(t *testing.T) {
	t.Run("DCTRO-B22: A cycle of needs gives one finding naming only the cycle, the same on every run", func(t *testing.T) {
		g := plans(
			mapx.Node{ID: "plans/c.md", Needs: []string{"plans/d.md"}},
			mapx.Node{ID: "plans/a.md", Needs: []string{"plans/b.md"}},
			mapx.Node{ID: "plans/0.md", Needs: []string{"plans/a.md"}}, // walked first: leads into the cycle
			mapx.Node{ID: "plans/b.md", Needs: []string{"plans/a.md"}},
			mapx.Node{ID: "plans/d.md", Needs: []string{"plans/c.md"}},
		)
		want := checkPlanNeeds(g)
		if len(want) != 1 || want[0].Subject != "plans/b.md" ||
			want[0].Detail != i18n.T("health.needs_cycle", "plans/a.md → plans/b.md → plans/a.md") {
			t.Fatalf("want the a⇄b cycle, found first in path order; got %+v", want)
		}
		for i := 0; i < 50; i++ {
			if got := checkPlanNeeds(g); len(got) != 1 || got[0] != want[0] {
				t.Fatalf("run %d gave %+v, want %+v", i, got, want[0])
			}
		}
	})
}

func TestMissingSignals_ingestedButUnmatched(t *testing.T) {
	t.Run("DCTRO-B26: An ingested report that reached no test is told apart from no report", func(t *testing.T) {})
	prev := i18n.Current()
	if err := i18n.Set("en"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i18n.Set(prev) })
	tests := mapx.Node{ID: "a_test.go", Kind: mapx.KindTest}
	spec := mapx.Node{ID: "a.spec.md", Kind: mapx.KindSpec, Signal: &mapx.TestSignal{ProvenBySuite: map[string][]string{"junit.xml": {"A-B01"}}}}
	detail := func(nodes ...mapx.Node) string {
		for _, f := range checkMissingSignals(&mapx.Graph{Nodes: nodes}) {
			if f.Subject == "execução (JUnit)" {
				return f.Detail
			}
		}
		return ""
	}
	if d := detail(tests, spec); !strings.Contains(d, "reached NONE") || !strings.Contains(d, "`file`") {
		t.Errorf("an ingested report that reached no test should say so: %q", d)
	}
	if d := detail(tests, mapx.Node{ID: "a.spec.md", Kind: mapx.KindSpec}); !strings.Contains(d, "anchors ingest --junit") {
		t.Errorf("with no report ingested the warning asks to ingest: %q", d)
	}
}

func TestPresupposedFieldsAreNamed(t *testing.T) {
	t.Run("DCTRO-B27: A gate declared over a field the project neither declares nor waives is a warning naming both", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "mock-stamped", Presupposes: []string{"derived.mock_detect"}},
		{Name: "mock-typed", Presupposes: []string{"derived.mock_contract"}},
		{Name: "plain"},
	}, Dialect: &config.Dialect{OptOut: []string{"mock_contract"}}}
	fs := checkPresupposedFields(cfg)
	if len(fs) != 1 || fs[0].Subject != "mock-stamped" || fs[0].Severity != Warn || !strings.Contains(fs[0].Detail, "derived.mock_detect") {
		t.Errorf("only the undeclared, unwaived field is named: %+v", fs)
	}
}

// Reported from a project: hooks installed before commit-msg existed; a waiver never worked.
func TestCheckCommitMsgHook(t *testing.T) {
	t.Run("DCTRO-B28: A pre-commit with no commit-msg beside it is reported", func(t *testing.T) {})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	hooks := filepath.Join(root, ".git", "hooks")
	_ = os.MkdirAll(hooks, 0o755)
	_ = os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\n# "+managedHook+"\n"), 0o755)
	if f := checkCommitMsgHook(root); len(f) != 1 || f[0].Check != "hooks-desatualizados" {
		t.Errorf("the missing commit-msg is reported: %+v", f)
	}
	_ = os.WriteFile(filepath.Join(hooks, "commit-msg"), []byte("#!/bin/sh\n# "+managedHook+"\n"), 0o755)
	if f := checkCommitMsgHook(root); len(f) != 0 {
		t.Errorf("with both, nothing: %+v", f)
	}
	if f := checkCommitMsgHook(t.TempDir()); len(f) != 0 {
		t.Errorf("outside git, nothing: %+v", f)
	}
}

// Reported from a project: a commit made with the hooks pointed at /dev/null went in unconfronted.
func TestCheckHooksPathAway(t *testing.T) {
	t.Run("DCTRO-B29: A core.hooksPath pointing away from the hooks Anchors installed is reported, naming where it points", func(t *testing.T) {
		if _, err := exec.LookPath("git"); err != nil {
			t.Skip("git is not installed")
		}
		root := t.TempDir()
		git := func(args ...string) {
			t.Helper()
			c := exec.Command("git", append([]string{"-C", root}, args...)...)
			c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_CONFIG_GLOBAL=/dev/null")
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
		git("init", "-q")
		hooks := filepath.Join(root, ".git", "hooks")
		_ = os.MkdirAll(hooks, 0o755)
		_ = os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\n# "+managedHook+"\n"), 0o755)
		if f := checkHooksPathAway(root); len(f) != 0 {
			t.Errorf("hooks where git runs them: %+v", f)
		}
		git("config", "core.hooksPath", "elsewhere")
		f := checkHooksPathAway(root)
		if len(f) != 1 || f[0].Check != "hooks-desviados" || f[0].Severity != Warn || !strings.Contains(f[0].Detail, "elsewhere") || !strings.Contains(f[0].Detail, "core.hooksPath") {
			t.Errorf("pointed away: %+v", f)
		}
		_ = os.MkdirAll(filepath.Join(root, "elsewhere"), 0o755)
		_ = os.WriteFile(filepath.Join(root, "elsewhere", "pre-commit"), []byte("#!/bin/sh\n# "+managedHook+"\n"), 0o755)
		if f := checkHooksPathAway(root); len(f) != 0 {
			t.Errorf("Anchors' hooks installed where it points: %+v", f)
		}
		_ = os.Remove(filepath.Join(hooks, "pre-commit"))
		_ = os.Remove(filepath.Join(root, "elsewhere", "pre-commit"))
		if f := checkHooksPathAway(root); len(f) != 0 {
			t.Errorf("no Anchors hook anywhere is not this finding: %+v", f)
		}
		if f := checkHooksPathAway(t.TempDir()); len(f) != 0 {
			t.Errorf("outside git: %+v", f)
		}
	})
}

func TestFamilyIgnored(t *testing.T) {
	t.Run("DCTRO-B30: A family a dialect declares is noted as having no effect, at its place", func(t *testing.T) {})
	cfg := &config.Config{Dialect: &config.Dialect{Family: "go"}, Dialects: map[string]*config.Dialect{"ts": {Family: "ts"}, "py": {}}}
	got := map[string]bool{}
	for _, f := range checkFamilyIgnored(cfg) {
		if f.Check == "familia-ignorada" && f.Severity == Info {
			got[f.Subject] = true
		}
	}
	if len(got) != 2 || !got["dialect.family"] || !got["dialects.ts.family"] {
		t.Errorf("each family declared, and only those: %v", got)
	}
	if checkFamilyIgnored(&config.Config{Dialect: &config.Dialect{}}) != nil || checkFamilyIgnored(nil) != nil {
		t.Error("no family, no note")
	}
}

// Reported from a project: demands born by mistake — a plan tracked twice, a plan deleted
// before its commit — stayed at 0/0 with nothing saying so.
func TestCheckLooseDemands(t *testing.T) {
	t.Run("DCTRO-B31: A demand whose plan does not hold is reported", func(t *testing.T) {})
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "plans"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "plans", "here.md"), []byte("# Here\n"), 0o644)
	f := &progress.File{Unit: progress.DefaultUnit}
	here, _ := f.AddDemand("Here", "plans/here.md")
	gone, _ := f.AddDemand("Gone", "plans/gone.md")
	twice, _ := f.AddDemand("Twice", "plans/here.md")
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkLooseDemands(root)
	if len(got) != 2 || got[0].Check != "demand-plan-missing" || got[0].Subject != gone || got[0].Severity != Warn ||
		got[1].Check != "demand-plan-shared" || got[1].Subject != twice || !strings.Contains(got[1].Detail, here) {
		t.Errorf("the gone plan and the shared one are warned on their demands: %+v", got)
	}
	if got := checkLooseDemands(t.TempDir()); len(got) != 0 {
		t.Errorf("no progress file, nothing: %+v", got)
	}
	_ = os.WriteFile(progress.Path(root), []byte("edited by hand\n"), 0o644)
	if got := checkLooseDemands(root); len(got) != 0 {
		t.Errorf("a file that does not read is progress-intact's, not the doctor's: %+v", got)
	}
}

func TestCheckPropagationPending(t *testing.T) {
	t.Run("DCTRO-B35: A source that has not come back is warned on every diagnosis", func(t *testing.T) {
		prev := PropagationPending
		defer func() { PropagationPending = prev }()
		cfg := &config.Config{BranchFlow: &config.BranchFlow{}}
		lines := []string{"develop lacks 2 commit(s) of review, the oldest from 2026-12-01 (mode warn): bring origin/review into develop"}
		PropagationPending = func(string, *config.BranchFlow) []string { return lines }
		got := checkPropagationPending(cfg, t.TempDir())
		if len(got) != 1 || got[0].Check != "propagation-pending" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "anchors branch propagation") || !strings.Contains(got[0].Detail, "mode warn") {
			t.Errorf("the pair is a warning: %+v", got)
		}
		lines = nil
		if got := checkPropagationPending(cfg, t.TempDir()); len(got) != 0 {
			t.Errorf("all came back, nothing: %+v", got)
		}
		PropagationPending = nil
		if got := checkPropagationPending(cfg, t.TempDir()); len(got) != 0 {
			t.Errorf("no confrontation set, nothing: %+v", got)
		}
	})
}

// Reported from a project: a commit took forty minutes, its hook running the slow gates.
func TestCheckSignalsUntracked(t *testing.T) {
	t.Run("DCTRO-B34: A map git tracks with its signals file untracked is a warning with the command", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	os.WriteFile(filepath.Join(root, mapx.DefaultPath), []byte("version: 9\n"), 0o644)
	if got := checkSignalsUntracked(root); len(got) != 0 {
		t.Errorf("no signals file, nothing: %+v", got)
	}
	os.WriteFile(filepath.Join(root, mapx.SignalsFile), []byte("{}\n"), 0o644)
	if got := checkSignalsUntracked(root); len(got) != 0 {
		t.Errorf("a map git does not track, nothing: %+v", got)
	}
	git("add", mapx.DefaultPath)
	got := checkSignalsUntracked(root)
	if len(got) != 1 || got[0].Check != "signals-untracked" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "git add anchors.signals.jsonl") {
		t.Errorf("the map tracked and its signals file not is a warning with the command: %+v", got)
	}
	git("add", mapx.SignalsFile)
	if got := checkSignalsUntracked(root); len(got) != 0 {
		t.Errorf("both tracked, nothing: %+v", got)
	}

	t.Run("DCTRO-B36: A signal delta git does not track is a warning, and deltas past the limit ask to be compacted", func(t *testing.T) {
		dir := filepath.Join(root, mapx.SignalsDir)
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "1-a.jsonl"), []byte("{}\n"), 0o644)
		got := checkSignalsUntracked(root)
		if len(got) != 1 || got[0].Severity != Warn || got[0].Subject != mapx.SignalsDir || !strings.Contains(got[0].Detail, "git add "+mapx.SignalsDir) {
			t.Errorf("an untracked delta is a warning with the command: %+v", got)
		}
		git("add", mapx.SignalsDir)
		for i := 0; i < SignalDeltasToCompact; i++ {
			os.WriteFile(filepath.Join(dir, fmt.Sprintf("2-%03d.jsonl", i)), []byte("{}\n"), 0o644)
		}
		git("add", mapx.SignalsDir)
		got = checkSignalsUntracked(root)
		if len(got) != 1 || got[0].Check != "signals-to-compact" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "anchors map compact-signals") {
			t.Errorf("past the limit, compaction is suggested: %+v", got)
		}
	})
}

func TestCheckMinVersion(t *testing.T) {
	t.Run("DCTRO-B33: A configuration with no version floor is noted, with the way to declare it", func(t *testing.T) {})
	got := checkMinVersion(&config.Config{})
	if len(got) != 1 || got[0].Check != "min-version-missing" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "min_version:") {
		t.Errorf("no floor is noted, with the key to declare: %+v", got)
	}
	if got := checkMinVersion(&config.Config{MinVersion: "0.2.71"}); len(got) != 0 {
		t.Errorf("a declared floor gives nothing: %+v", got)
	}
	if got := checkMinVersion(nil); len(got) != 0 {
		t.Errorf("no configuration, nothing: %+v", got)
	}
}

func TestCheckSlowOnCommit(t *testing.T) {
	t.Run("DCTRO-B32: A slow gate charged at every commit is noted, with the ways out", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "sbom", Run: "syft", Cost: config.CostSlow},
		{Name: "typecheck", Run: "tsc", Cost: config.CostSlow, When: []string{"pre-commit", "ci"}},
		{Name: "mutation", Run: "stryker", Cost: config.CostSlow, When: []string{"pre-push", "ci"}},
		{Name: "header", Check: "header-valid"},
	}}
	got := checkSlowOnCommit(cfg)
	if len(got) != 2 || got[0].Subject != "sbom" || got[1].Subject != "typecheck" || got[0].Severity != Info || got[0].Check != "slow-on-commit" ||
		!strings.Contains(got[0].Detail, "when: [pre-push, ci]") || !strings.Contains(got[0].Detail, "fail_fast") {
		t.Errorf("the slow gates charged at the commit are noted, with the ways out: %+v", got)
	}
	if got := checkSlowOnCommit(nil); len(got) != 0 {
		t.Errorf("no configuration, nothing: %+v", got)
	}
}

func TestCheckSpellcheckExcludes(t *testing.T) {
	t.Run("DCTRO-B37: A typos gate that reads the files Anchors writes is a warning with the line to run", func(t *testing.T) {})
	root := t.TempDir()
	cfg := &config.Config{Gates: []config.Gate{{Name: "spellcheck", ID: "spellcheck", Run: "typos"}, {Name: "lint", Run: "eslint ."}}}
	got := checkSpellcheckExcludes(cfg, root)
	if len(got) != 1 || got[0].Check != "spellcheck-reads-anchors" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, initx.TyposRun()) {
		t.Errorf("bare typos is a warning with the seeded line: %+v", got)
	}
	cfg.Gates[0].Run = initx.TyposRun()
	if got := checkSpellcheckExcludes(cfg, root); len(got) != 0 {
		t.Errorf("the excludes in the command, nothing: %+v", got)
	}
	cfg.Gates[0].Run = "typos"
	os.WriteFile(filepath.Join(root, "_typos.toml"), []byte("[files]\nextend-exclude = [\"anchors.signals.jsonl\", \"anchors.signals.d/\"]\n"), 0o644)
	if got := checkSpellcheckExcludes(cfg, root); len(got) != 0 {
		t.Errorf("the project's typos configuration names them, nothing: %+v", got)
	}
	if got := checkSpellcheckExcludes(nil, root); len(got) != 0 {
		t.Errorf("no configuration, nothing: %+v", got)
	}
}

func TestCheckLedger(t *testing.T) {
	t.Run("DCTRO-B38: Notes in the project's own repository suggest a ledger, and a ledger with no keep a keep", func(t *testing.T) {})
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "x")
	cfg := &config.Config{}
	if got := checkLedger(cfg, root); len(got) != 0 {
		t.Errorf("no notes, nothing: %+v", got)
	}
	run("notes", "--ref=anchors", "add", "-m", "{}", "HEAD")
	if got := checkLedger(cfg, root); len(got) != 1 || got[0].Check != "ledger-undeclared" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "ledger: {remote:") {
		t.Errorf("notes in the project suggest a ledger: %+v", got)
	}
	cfg.Ledger = &config.Ledger{Remote: "x"}
	if got := checkLedger(cfg, root); len(got) != 1 || got[0].Check != "ledger-keeps-forever" || !strings.Contains(got[0].Detail, "keep: 90d") {
		t.Errorf("a ledger with no keep suggests one: %+v", got)
	}
	cfg.Ledger.Keep = "90d"
	if got := checkLedger(cfg, root); len(got) != 0 {
		t.Errorf("a ledger that keeps 90 days, nothing: %+v", got)
	}
}

func TestCheckMCPOffered(t *testing.T) {
	t.Run("DCTRO-B48: An agents' setup with MCP servers and not Anchors' is noted", func(t *testing.T) {})
	root := t.TempDir()
	if checkMCPOffered(root) != nil {
		t.Error("no .mcp.json, nothing to say")
	}
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".mcp.json", `{"mcpServers":{"db":{"command":"db-mcp"}}}`)
	got := checkMCPOffered(root)
	if len(got) != 1 || got[0].Check != "mcp-not-offered" || got[0].Severity != Info || !strings.Contains(got[0].Detail, `"args": ["mcp"]`) {
		t.Errorf("another server only: %+v", got)
	}
	write(".mcp.json", `{"mcpServers":{"anchors":{"command":"/usr/local/bin/anchors","args":["mcp"]}}}`)
	if got := checkMCPOffered(root); got != nil {
		t.Errorf("anchors mcp declared: %+v", got)
	}
	write(".mcp.json", `{"mcpServers":{"db":{"command":"db-mcp"}}}`)
	write(".claude/settings.json", `{"enabledPlugins":{"anchors@anchors":true}}`)
	if got := checkMCPOffered(root); got != nil {
		t.Errorf("the plugin brings it: %+v", got)
	}
}

func TestCheckCaseTemplate(t *testing.T) {
	t.Run("DCTRO-B47: A dialect with tests and no case template is noted", func(t *testing.T) {})
	cfg := &config.Config{
		Dialect: &config.Dialect{Tests: &config.TestsSource{Pattern: `\bit\(`}},
		Dialects: map[string]*config.Dialect{
			"go":   {Tests: &config.TestsSource{Pattern: `t\.Run\(`, CaseTemplate: "t.Run(\"{{code}}\")"}},
			"none": {},
		},
	}
	got := checkCaseTemplate(cfg)
	if len(got) != 1 || got[0].Check != "case-template-missing" || got[0].Severity != Info || got[0].Subject != "dialect.tests" || !strings.Contains(got[0].Detail, "{{ident}}") {
		t.Errorf("only the dialect with no frame: %+v", got)
	}
	if checkCaseTemplate(nil) != nil {
		t.Error("no configuration, nothing to say")
	}
}

func TestCheckCommentsWithoutStrings(t *testing.T) {
	t.Run("DCTRO-B39: A comments entry with markers and no strings is warned of", func(t *testing.T) {})
	cfg := &config.Config{
		Dialect: &config.Dialect{Comments: []config.Comments{{Files: "**/*.rs", Line: []string{"//"}, Block: []config.Delims{{Open: "/*", Close: "*/"}}}}},
		Dialects: map[string]*config.Dialect{
			"ts":   {Comments: []config.Comments{{Files: "**/*.ts", Line: []string{"//"}, Strings: []string{`"`}}}},
			"none": {Comments: []config.Comments{{Files: "**/*.txt"}}},
		},
	}
	got := checkCommentsWithoutStrings(cfg)
	if len(got) != 1 || got[0].Check != "comments-without-strings" || got[0].Severity != Warn ||
		got[0].Subject != "dialect.comments[0]" || !strings.Contains(got[0].Detail, "strings:") || !strings.Contains(got[0].Detail, "**/*.rs") {
		t.Errorf("only the entry with markers and no strings, saying how: %+v", got)
	}
	if checkCommentsWithoutStrings(nil) != nil {
		t.Error("no configuration, nothing to say")
	}
}

func TestCheckPluginOffered(t *testing.T) {
	t.Run("DCTRO-B40: A project with Claude Code and no Anchors plugin recommended is informed", func(t *testing.T) {})
	root := t.TempDir()
	if got := checkPluginOffered(root); got != nil {
		t.Errorf("no sign of Claude Code, nothing: %+v", got)
	}
	_ = os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("x"), 0o644)
	got := checkPluginOffered(root)
	if len(got) != 1 || got[0].Check != "plugin-not-offered" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "install-hooks --plugin") {
		t.Errorf("CLAUDE.md and no plugin, informed: %+v", got)
	}
	_ = os.MkdirAll(filepath.Join(root, ".claude"), 0o755)
	_ = os.WriteFile(filepath.Join(root, ".claude", "settings.json"), []byte(`{"enabledPlugins":{"anchors@anchors":false}}`), 0o644)
	if got := checkPluginOffered(root); got != nil {
		t.Errorf("a plugin turned off is a decision: %+v", got)
	}
}

func TestCheckProcessFlows(t *testing.T) {
	t.Run("DCTRO-B41: A process flow no flow declares is warned", func(t *testing.T) {})
	root := t.TempDir()
	if got := checkProcessFlows(&config.Config{}, root); got != nil {
		t.Errorf("no process block, nothing said: %v", got)
	}
	if err := os.MkdirAll(filepath.Join(root, "process"), 0o755); err != nil {
		t.Fatal(err)
	}
	flow := "<!-- @anchors\n  code: PROTO\n-->\n# Prototype\n\n### PROTO-T01 — approved\n\n> @terminal\n"
	if err := os.WriteFile(filepath.Join(root, "process", "proto.process.md"), []byte(flow), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Process: &config.Process{BeforePlan: []string{"PROTO", "NOPEX"}}}
	got := checkProcessFlows(cfg, root)
	if len(got) != 1 || got[0].Check != "process-flow-unknown" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "NOPEX") {
		t.Errorf("only NOPEX is unknown, as a warning: %+v", got)
	}
}

func TestCheckJournalSession(t *testing.T) {
	t.Run("DCTRO-B42: A journal session variable the environment lacks is informed", func(t *testing.T) {})
	if checkJournalSession(&config.Config{}) != nil {
		t.Error("no journal block, nothing said")
	}
	cfg := &config.Config{Journal: &config.Journal{SessionEnv: "ANCHORS_TEST_HOST_SID"}}
	t.Setenv("ANCHORS_TEST_HOST_SID", "")
	got := checkJournalSession(cfg)
	if len(got) != 1 || got[0].Check != "journal-session-unset" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "ANCHORS_TEST_HOST_SID") {
		t.Errorf("the unset variable is informed: %+v", got)
	}
	t.Setenv("ANCHORS_TEST_HOST_SID", "h1")
	if checkJournalSession(cfg) != nil {
		t.Error("set, nothing said")
	}
}

func TestCheckMemberDoubles(t *testing.T) {
	t.Run("DCTRO-B43: A member double pattern with no imports to resolve it is warned", func(t *testing.T) {})
	if checkMemberDoubles(&config.Config{}) != nil {
		t.Error("no pattern, nothing said")
	}
	cfg := &config.Config{Derived: &config.Derived{MockMemberDetect: `spyOn\((?P<binding>\w+)`},
		Dialect: &config.Dialect{Imports: config.Patterns{{Re: `from '(?P<path>[^']+)'`}}}}
	if got := checkMemberDoubles(cfg); len(got) != 1 || got[0].Check != "mock-member-unresolvable" || got[0].Severity != Warn {
		t.Errorf("no import_names, warned: %+v", got)
	}
	cfg.Dialect.ImportNames = config.Patterns{{Re: `import (?P<default>\w+)`}}
	if checkMemberDoubles(cfg) != nil {
		t.Error("both declared, nothing said")
	}
}

func TestCheckSpecRefUnit(t *testing.T) {
	t.Run("DCTRO-B44: A spec whose ref takes its rules out of their unit is warned", func(t *testing.T) {})
	root := t.TempDir()
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.spec.md", "<!-- @anchors\n  code: IISMP\n  ref: IIFMP\n-->\n### IISMP-B01 — a rule\n")
	write("b.spec.md", "<!-- @anchors\n  code: OTHRB\n  ref: SPLTA\n-->\n### SPLTA-B01 — a rule of the unit it names\n")
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "a.spec.md", Kind: mapx.KindSpec, Code: "IIFMP", FileCode: "IISMP"},
		{ID: "b.spec.md", Kind: mapx.KindSpec, Code: "SPLTA", FileCode: "OTHRB"},
		{ID: "c.spec.md", Kind: mapx.KindSpec, Code: "OWNCD", FileCode: "OWNCD"},
	}}
	got := checkSpecRefUnit(g, root)
	if len(got) != 1 || got[0].Check != "spec-ref-not-unit" || got[0].Subject != "a.spec.md" || got[0].Severity != Warn {
		t.Fatalf("only the spec that numbers no rule of the ref is warned: %+v", got)
	}
	if !strings.Contains(got[0].Detail, "IIFMP") || !strings.Contains(got[0].Detail, "IISMP") {
		t.Errorf("the warning names both codes: %s", got[0].Detail)
	}
}

func TestCheckHeaderKeys(t *testing.T) {
	t.Run("DCTRO-B45: A header key Anchors does not read is warned", func(t *testing.T) {})
	root := t.TempDir()
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.ts", "// @anchors\n//   code: AAAAX\n//   code_file: amplify/backend.ts\n//   carries: pii\n//   @noPropagation\n// note: prose that goes on below the block\n")
	write("b.ts", "// @anchors\n//   code: BBBBX\n//   code_file: x.ts\n//\n// see: prose after a blank comment line\n")
	write("c.ts", "// @anchors\n//   code: CCCCX\n//   own_key: x\n//   mentions: AAAAX, BBBBX\n")
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.ts", Kind: mapx.KindCode}, {ID: "b.ts", Kind: mapx.KindCode}, {ID: "c.ts", Kind: mapx.KindCode}}}
	cfg := testkit.WithComments(&config.Config{Obligations: []config.Obligation{{Name: "o", When: "own_key: x"}}})
	got := checkHeaderKeys(g, cfg, root)
	if len(got) != 2 {
		t.Fatalf("code_file and note are unknown; carries, mentions, the flag, a project's obligation key and the prose after a blank line are not: %+v", got)
	}
	if got[0].Check != "header-key-unknown" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "`code_file:`") || !strings.Contains(got[0].Detail, "2 file") || got[0].Subject != "a.ts" {
		t.Errorf("one finding per key, counting its files: %+v", got[0])
	}
	if !strings.Contains(got[1].Detail, "`note:`") {
		t.Errorf("a key line right after the keys is read as one: %+v", got[1])
	}
}

func TestProgressFormatV1(t *testing.T) {
	t.Run("DCTRO-B46: A progress file of format v1 is warned", func(t *testing.T) {})
	root := t.TempDir()
	content := "<!-- anchors:progress v1 — written by `anchors progress`; never edit by hand -->\n# Progress — — (0/0 points)\n\n## D01 — Bugs — — (0/0)\n\n"
	h := sha256.Sum256([]byte(content))
	if err := os.WriteFile(progress.Path(root), []byte(content+"<!-- anchors:progress sum="+hex.EncodeToString(h[:])[:12]+" -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkLooseDemands(root)
	if len(got) != 1 || got[0].Check != "progress-format-v1" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "anchors migrate") {
		t.Errorf("warned with the way out: %+v", got)
	}
	f := &progress.File{}
	_, _ = f.AddDemand("Bugs", "")
	_ = os.WriteFile(progress.Path(root), []byte(progress.Render(f)), 0o644)
	if got := checkLooseDemands(root); len(got) != 0 {
		t.Errorf("a file of the codes: nothing: %+v", got)
	}
}

func TestCheckProgressRequired(t *testing.T) {
	t.Run("DCTRO-B49: Items older than progress.require that lack what it asks are reported", func(t *testing.T) {})
	root := t.TempDir()
	f := &progress.File{Unit: "hours"}
	d, _ := f.AddDemand("Loose", "")
	a, _ := f.AddTask(d, "a", 2, false)
	b, _ := f.AddTask(d, "b", 1, false)
	_ = f.Done(a, "x", "2026-12-23", 0)
	_ = f.Done(b, "x", "2026-12-23", 3)
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Progress: &config.ProgressConfig{Require: &config.ProgressRequire{Done: []string{"spent"}}}}
	got := checkProgressRequired(cfg, root)
	if len(got) != 1 || got[0].Check != "progress-required-missing" || got[0].Subject != "progress.require.done.spent" ||
		got[0].Severity != Warn || !strings.Contains(got[0].Detail, a) || strings.Contains(got[0].Detail, b) {
		t.Errorf("the done task without its effort is reported: %+v", got)
	}
	if got := checkProgressRequired(&config.Config{}, root); len(got) != 0 {
		t.Errorf("without progress.require, nothing: %+v", got)
	}
}

func TestCheckWorkingAreaIgnored(t *testing.T) {
	t.Run("DCTRO-B50: A .gitignore without Anchors' working area is warned", func(t *testing.T) {})
	root := t.TempDir()
	if f := checkWorkingAreaIgnored(root); f != nil {
		t.Errorf("no git, nothing to say: %+v", f)
	}
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	f := checkWorkingAreaIgnored(root)
	if len(f) != 1 || f[0].Check != "working-area-not-ignored" || f[0].Severity != Warn || !strings.Contains(f[0].Detail, ".anchors/") {
		t.Errorf("no .gitignore: warned with the lines: %+v", f)
	}
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".anchors/\nanchors.graph.yaml.lock*\n"), 0o644)
	if f := checkWorkingAreaIgnored(root); f != nil {
		t.Errorf("both lines held: %+v", f)
	}
}

func TestCheckFormattersOverAnchors(t *testing.T) {
	t.Run("DCTRO-B51: A formatter over Anchors' files is a warning", func(t *testing.T) {})
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "biome.json"), []byte(`{}`), 0o644)
	f := checkFormattersOverAnchors(root)
	if len(f) != 1 || f[0].Check != "formatter-over-anchors" || f[0].Severity != Warn || f[0].Subject != "biome" {
		t.Errorf("biome over the progress file warns: %+v", f)
	}
}

func TestCheckManagedUndeclared(t *testing.T) {
	t.Run("DCTRO-B52: A lockfile managed: does not declare is said", func(t *testing.T) {})
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "yarn.lock"), []byte("x"), 0o644)
	if f := checkManagedUndeclared(root, &config.Config{}); len(f) != 1 || f[0].Check != "managed-undeclared" || f[0].Severity != Info {
		t.Errorf("an undeclared lockfile is information: %+v", f)
	}
	cfg := &config.Config{Managed: []config.ManagedFiles{{Files: []string{"yarn.lock"}, By: "yarn"}}}
	if f := checkManagedUndeclared(root, cfg); len(f) != 0 {
		t.Errorf("declared, nothing: %+v", f)
	}
}

func TestCheckSnapshotsHeld(t *testing.T) {
	t.Run("DCTRO-B53: The snapshots of discarded work are said, with their room", func(t *testing.T) {})
	root := t.TempDir()
	if f := checkSnapshotsHeld(root); len(f) != 0 {
		t.Errorf("no git, nothing: %+v", f)
	}
	c := exec.Command("git", "-C", root, "init", "-q")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if f := checkSnapshotsHeld(root); len(f) != 0 {
		t.Errorf("no snapshot, nothing: %+v", f)
	}
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644)
	if _, err := snapshot.Take(root, "rm a.txt", []string{"a.txt"}, nil, snapshot.DefaultLimits, time.Now()); err != nil {
		t.Fatal(err)
	}
	if f := checkSnapshotsHeld(root); len(f) != 1 || f[0].Check != "snapshots-held" || f[0].Severity != Info {
		t.Errorf("one snapshot is information: %+v", f)
	}
}

func TestCheckNativeDenied(t *testing.T) {
	t.Run("DCTRO-B54: Native tools denied with no files tools are warned", func(t *testing.T) {})
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, ".claude"), 0o755)
	settings := filepath.Join(root, ".claude", "settings.json")
	_ = os.WriteFile(settings, []byte(`{"permissions":{"deny":["Edit","Write","Bash(rm:*)"]}}`), 0o644)
	f := checkNativeDenied(root, &config.Config{})
	if len(f) != 1 || f[0].Check != "native-denied-without-files" || f[0].Severity != Warn || !strings.Contains(f[0].Detail, "Edit, Write") {
		t.Errorf("denied with no files tools: %+v", f)
	}
	if f := checkNativeDenied(root, &config.Config{MCP: &config.MCP{Toolsets: []string{"find", "files"}}}); len(f) != 0 {
		t.Errorf("files offered, nothing: %+v", f)
	}
	_ = os.WriteFile(settings, []byte(`{"permissions":{"deny":["Bash(rm:*)"]}}`), 0o644)
	if f := checkNativeDenied(root, &config.Config{}); len(f) != 0 {
		t.Errorf("nothing denied, nothing: %+v", f)
	}
}

func TestCheckNavImportNames(t *testing.T) {
	t.Run("DCTRO-B55: A screen layer whose dialect reads imports but not their names is told of, when a navigation gate is declared", func(t *testing.T) {})
	imp := config.Patterns{{Re: `import\s+.*from\s+'(?P<path>[^']+)'`}}
	cfg := &config.Config{
		Layers:  map[string]config.Layer{"web-screen": {Kind: "code", Tags: []string{"screen"}}, "web-hook": {Kind: "code"}},
		Dialect: &config.Dialect{Imports: imp},
		Gates:   []config.Gate{{Name: "nav-matches-spec", Check: "nav-matches-spec"}},
	}
	f := checkNavImportNames(cfg)
	if len(f) != 1 || f[0].Check != "nav-imports-whole" || f[0].Severity != Info || !strings.Contains(f[0].Detail, "web-screen") || strings.Contains(f[0].Detail, "web-hook") {
		t.Errorf("the screen layer that imports whole: %+v", f)
	}
	cfg.Dialect.ImportNames = config.Patterns{{Re: `import\s+(?P<default>\w+)`}}
	if f := checkNavImportNames(cfg); len(f) != 0 {
		t.Errorf("names read, nothing: %+v", f)
	}
	cfg.Dialect.ImportNames = nil
	cfg.Gates = nil
	if f := checkNavImportNames(cfg); len(f) != 0 {
		t.Errorf("no navigation gate, nothing: %+v", f)
	}
}

func TestTheMapCacheOffIsToldOf(t *testing.T) {
	t.Run("DCTRO-B56: The map's cache turned off is told of", func(t *testing.T) {})
	f := checkMapCache(func(string) string { return "off" })
	if len(f) != 1 || f[0].Check != "map-cache-off" || f[0].Severity != Info {
		t.Errorf("off is told: %+v", f)
	}
	if f := checkMapCache(func(string) string { return "" }); len(f) != 0 {
		t.Errorf("on, nothing: %+v", f)
	}
}

func TestSeveralScreenLayersFromOneEntryAreToldOf(t *testing.T) {
	t.Run("DCTRO-B57: Several screen layers measured from the same entry routes are told of", func(t *testing.T) {})
	cfg := &config.Config{
		Layers:     map[string]config.Layer{"app-screen": {Kind: "code", Tags: []string{"screen"}}, "site-page": {Kind: "code", Tags: []string{"screen"}}},
		Navigation: &config.Navigation{Entry: []string{"Home"}},
		Gates:      []config.Gate{{Name: "nav-reachable", Check: "nav-reachable"}},
	}
	f := checkNavEntryLayers(cfg)
	if len(f) != 1 || f[0].Check != "nav-entry-layers" || f[0].Severity != Info || !strings.Contains(f[0].Detail, "app-screen, site-page") {
		t.Errorf("both layers named: %+v", f)
	}
	cfg.Navigation.EntryLayers = []string{"site-page"}
	if f := checkNavEntryLayers(cfg); len(f) != 0 {
		t.Errorf("declared, nothing: %+v", f)
	}
	cfg.Navigation.EntryLayers = nil
	cfg.Gates = nil
	if f := checkNavEntryLayers(cfg); len(f) != 0 {
		t.Errorf("no nav-reachable, nothing: %+v", f)
	}
}

func TestMentionsUnknownIsTold(t *testing.T) {
	t.Run("DCTRO-B58: A mention of nothing is told", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "docs/a.md", MentionsUnknown: []string{"HELPX-B09", "NOPEX"}}, {ID: "b.md"}}}
	f := checkMentionsUnknown(g)
	if len(f) != 1 || f[0].Check != "mentions-unknown" || f[0].Severity != Warn || f[0].Subject != "docs/a.md" || !strings.Contains(f[0].Detail, "HELPX-B09, NOPEX") {
		t.Errorf("the document, with both codes: %+v", f)
	}
}

func TestCheckJudgmentsUnweighed(t *testing.T) {
	t.Run("DCTRO-B59: The doctor says the judgments are counted but weigh nothing", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(&progress.File{Unit: "points"})), 0o644); err != nil {
		t.Fatal(err)
	}
	gates := []config.Gate{{Name: "spec-clear", Measures: config.MeasuresJudgment, On: []string{"spec"}}}
	if got := checkJudgmentsUnweighed(&config.Config{Gates: gates}, root); len(got) != 1 || got[0].Check != "judgments-unweighed" {
		t.Errorf("undeclared: %+v", got)
	}
	for _, w := range []float64{0.5, 0} {
		cfg := &config.Config{Gates: gates, Progress: &config.ProgressConfig{Weights: map[string]float64{"judgment": w}}}
		if got := checkJudgmentsUnweighed(cfg, root); len(got) != 0 {
			t.Errorf("declared %v: %+v", w, got)
		}
	}
	if got := checkJudgmentsUnweighed(&config.Config{Gates: gates}, t.TempDir()); len(got) != 0 {
		t.Errorf("no progress file: %+v", got)
	}
}

func TestCheckMachineQueue(t *testing.T) {
	t.Run("DCTRO-B60: The doctor warns of a machine queue that does not read", func(t *testing.T) {})
	t.Setenv("ANCHORS_LOAD_DIR", filepath.Join(t.TempDir(), "load"))
	if got := checkMachineQueue(); len(got) != 0 {
		t.Errorf("no file: %+v", got)
	}
	var mc load.MachineConfig
	mc.Queue.Classes = map[string]load.ClassRule{"check": {Mode: load.ModeAlways}}
	_ = load.SaveMachine(mc)
	if got := checkMachineQueue(); len(got) != 0 {
		t.Errorf("a file that reads: %+v", got)
	}
	_ = os.WriteFile(load.MachineFile(), []byte("queue:\n  slots: 1\n"), 0o644)
	if got := checkMachineQueue(); len(got) != 1 || got[0].Check != "machine-queue-invalid" || got[0].Subject != load.MachineFile() {
		t.Errorf("warned, naming the file: %+v", got)
	}
}

func TestCheckFindingsUnweighed(t *testing.T) {
	t.Run("DCTRO-B61: The doctor says the findings are counted but weigh nothing", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(&progress.File{Unit: "points"})), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkFindingsUnweighed(&config.Config{}, root); len(got) != 0 {
		t.Errorf("no issue: %+v", got)
	}
	dir := filepath.Join(root, "issues", "todo")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "2026-12-26--violation--x--a.md"), []byte("# x\n"), 0o644)
	if got := checkFindingsUnweighed(&config.Config{}, root); len(got) != 1 || got[0].Check != "findings-unweighed" {
		t.Errorf("undeclared: %+v", got)
	}
	for _, w := range []float64{1, 0} {
		cfg := &config.Config{Progress: &config.ProgressConfig{Weights: map[string]float64{"finding": w}}}
		if got := checkFindingsUnweighed(cfg, root); len(got) != 0 {
			t.Errorf("declared %v: %+v", w, got)
		}
	}
}

func TestCheckQueryDir(t *testing.T) {
	t.Run("DCTRO-B62: The doctor warns of a query.dir that is not a folder", func(t *testing.T) {})
	root := t.TempDir()
	cfg := &config.Config{Query: &config.QueryConfig{Dir: "sql"}}
	if got := checkQueryDir(cfg, root); len(got) != 1 || got[0].Check != "query-dir-missing" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "sql") {
		t.Errorf("missing: %+v", got)
	}
	_ = os.MkdirAll(filepath.Join(root, "sql"), 0o755)
	if got := checkQueryDir(cfg, root); len(got) != 0 {
		t.Errorf("there: %+v", got)
	}
	if got := checkQueryDir(&config.Config{}, t.TempDir()); len(got) != 0 {
		t.Errorf("not declared: %+v", got)
	}
}

func TestCheckProcessFlows_legacy(t *testing.T) {
	t.Run("DCTRO-B63: Process flows at the old place are warned", func(t *testing.T) {
		root := t.TempDir()
		os.MkdirAll(filepath.Join(root, "flows"), 0o755)
		os.WriteFile(filepath.Join(root, "flows", "login.yaml"), []byte("e2e"), 0o644)
		if got := checkProcessFlows(&config.Config{}, root); got != nil {
			t.Errorf("an end-to-end script is not a process flow: %v", got)
		}
		os.WriteFile(filepath.Join(root, "flows", "work.flow.md"), []byte("w"), 0o644)
		got := checkProcessFlows(&config.Config{}, root)
		if len(got) != 1 || got[0].Check != "process-flow-legacy" || got[0].Severity != Warn ||
			!strings.Contains(got[0].Detail, "process/work.process.md") || !strings.Contains(got[0].Detail, "anchors migrate") {
			t.Errorf("one file at the old place: %+v", got)
		}
	})
}

func TestCheckProductFlows(t *testing.T) {
	t.Run("DCTRO-B64: A doctrine with screens and no product flow is offered the draft", func(t *testing.T) {
		root := t.TempDir()
		os.MkdirAll(filepath.Join(root, "product"), 0o755)
		os.WriteFile(filepath.Join(root, "product", "goals.doctrine.md"), []byte("# Goals\n"), 0o644)
		os.WriteFile(filepath.Join(root, "Home.spec.md"), []byte("# Home\n\n### Out\n\n| Rule | Destination |\n"), 0o644)
		g := &mapx.Graph{Nodes: []mapx.Node{{ID: "product/goals.doctrine.md", Kind: mapx.KindProduct}, {ID: "Home.spec.md", Kind: mapx.KindSpec}}}
		if got := checkProductFlows(&mapx.Graph{}, &config.Config{}, root); got != nil {
			t.Errorf("no doctrine, nothing said: %v", got)
		}
		cfg := &config.Config{Navigation: &config.Navigation{Entry: []string{"Home"}}}
		got := checkProductFlows(g, cfg, root)
		if len(got) != 1 || got[0].Check != "product-flow-none" || got[0].Severity != Info || !strings.Contains(got[0].Detail, "anchors flow plan product/goals.doctrine.md --entry Home") {
			t.Errorf("the draft is offered: %+v", got)
		}
		os.WriteFile(filepath.Join(root, "product", "goals.doctrine.md"), []byte("## Flow: f\n\nEntry: Home\n\n| `GOALS-L01` | Home | taps | end: x | `HOMEH-B01` |\n"), 0o644)
		if got := checkProductFlows(g, cfg, root); got != nil {
			t.Errorf("a flow written, nothing said: %v", got)
		}
		cfg.RuleTypes = []config.RuleType{{Letter: "B"}}
		if got := checkProductFlows(g, cfg, root); len(got) != 1 || got[0].Check != "product-flow-letter" || got[0].Severity != Warn || !strings.Contains(got[0].Detail, "letter: L") {
			t.Errorf("legs with no L declared: %+v", got)
		}
	})
}
