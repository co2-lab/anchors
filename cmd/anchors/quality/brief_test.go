// @anchors
//   code: BRFIT
//   ref: BRFIE

package quality

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/journal"
)

func TestBrief(t *testing.T) {
	t.Run("BRFIE-B01: The brief says the branch and how many gates run there", func(t *testing.T) {})
	t.Run("BRFIE-B02: The brief names where the branch merges and how to check it as the merge will", func(t *testing.T) {})
	t.Run("BRFIE-B03: The brief says the versions and warns when they differ", func(t *testing.T) {})
	t.Run("BRFIE-B04: The brief asks to name the session", func(t *testing.T) {})
	t.Run("BRFIE-B05: The brief in JSON", func(t *testing.T) {})
	dir := asRepo(t)
	t.Setenv("ANCHORS_SESSION", "")
	prev := common.Version
	common.Version = "0.2.101"
	t.Cleanup(func() { common.Version = prev })
	mapPath := filepath.Join(dir, "anchors.graph.yaml")
	b, err := os.ReadFile(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mapPath, append([]byte("generated_by: 0.2.100\n"), b...), 0o644); err != nil {
		t.Fatal(err)
	}
	sha := gitHead(dir)
	if err := cistatus.WriteNote(dir, sha, []byte(`{"protocol":"anchors.check/v1","anchorsVersion":"0.2.90"}`)); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(dir, config.DefaultFile))
	if err != nil {
		t.Fatal(err)
	}
	cfg.MinVersion = "0.2.80"
	br := briefOf(dir, cfg)
	if br.Branch != "hotfix/x" || br.Override != "hotfix/*" || br.GatesRun != 1 || br.GatesOf != 2 {
		t.Errorf("the branch and its gates: %+v", br)
	}
	if strings.Join(br.MergesTo, ",") != "production,develop" && strings.Join(br.MergesTo, ",") != "develop,production" {
		t.Errorf("where it merges: %v", br.MergesTo)
	}
	v := br.Versions
	if v.Binary != "0.2.101" || v.Map != "0.2.100" || v.MinVersion != "0.2.80" || v.CI != "0.2.90" || v.CICommit == "" {
		t.Errorf("the versions: %+v", v)
	}
	out := captureProfile(t, func() { printBrief(br) })
	for _, want := range []string{"hotfix/x", `"hotfix/*"`, "1 of 2 gates", "anchors ready", "map written by 0.2.100", "CI ran 0.2.90", "the versions differ", "ANCHORS_SESSION is not set"} {
		if !strings.Contains(out, want) {
			t.Errorf("the brief lacks %q:\n%s", want, out)
		}
	}
	if versionsDiffer(versions{Binary: "dev", Map: "0.2.100", CI: "0.2.100"}) {
		t.Error("a dev build alone does not differ")
	}
	js, err := runQ(t, newBriefCmd(), "--root", dir, "--json")
	if err != nil || !strings.Contains(js, `"protocol": "anchors.brief/v1"`) || !strings.Contains(js, `"branch": "hotfix/x"`) {
		t.Errorf("the JSON: %v\n%s", err, js)
	}
}

func TestBriefSaysWhereTheWorkWas(t *testing.T) {
	t.Run("BRFIE-B06: The brief says where the work was", func(t *testing.T) {})
	root := t.TempDir()
	dir := t.TempDir()
	t.Setenv(journal.DirEnv, dir)
	for i, r := range []journal.Run{
		{Command: "anchors test", Steps: []string{"WORKR-T05"}},
		{Command: "anchors check", Steps: []string{"ENTRG-T02", "WORKR-T07"}, Result: "failed"},
	} {
		r.Protocol, r.Worktree = journal.Protocol, root
		r.ID = fmt.Sprintf("20261222T10000%d.000000000Z-0000000%d", i, i)
		if err := journal.Write(dir, &r); err != nil {
			t.Fatal(err)
		}
	}
	b := briefOf(root, &config.Config{})
	if b.Step == nil || len(b.Step.Candidates) != 1 || b.Step.Candidates[0].Code != "WORKR-T07" || b.Step.Command != "anchors check" {
		t.Fatalf("the check's step in the worker flow: %+v", b.Step)
	}
	out := captureStdout(t, func() { printBrief(b) })
	if !strings.Contains(out, "WORKR-T07") || !strings.Contains(out, "anchors check") {
		t.Errorf("the brief names it:\n%s", out)
	}
}
