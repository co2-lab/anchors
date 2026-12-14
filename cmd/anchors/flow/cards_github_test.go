// @anchors
//   code: CGTCR
//   ref: CRGTC

package flow

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/flowmove"
	"github.com/co2-lab/anchors/internal/testkit"
)

// fakeGH answers `issue view` from a map of issue JSON and records every other call.
func fakeGH(t *testing.T, issues map[string]string) *[]string {
	t.Helper()
	var calls []string
	oldGH, oldAPI := gh, ghAPI
	gh = func(repo string, args ...string) ([]byte, error) {
		c := strings.Join(args, " ")
		if len(args) > 2 && args[0] == "issue" && args[1] == "view" {
			if b, ok := issues[args[2]]; ok {
				return []byte(b), nil
			}
			return []byte("could not resolve to an issue"), errors.New("exit 1")
		}
		if len(args) > 1 && args[0] == "issue" && args[1] == "list" {
			return []byte("[]"), nil
		}
		calls = append(calls, c)
		return nil, nil
	}
	ghAPI = func(string) ([]byte, error) { return []byte("[]"), nil }
	t.Cleanup(func() { gh, ghAPI = oldGH, oldAPI })
	return &calls
}

func issueJSON(n int, state string, labels ...string) string {
	var ls []string
	for _, l := range labels {
		ls = append(ls, fmt.Sprintf(`{"name":%q}`, l))
	}
	return fmt.Sprintf(`{"number":%d,"state":%q,"labels":[%s]}`, n, state, strings.Join(ls, ","))
}

func githubCfg(t *testing.T, flows bool) (string, *config.Config) {
	t.Helper()
	root := t.TempDir()
	yaml := "version: 6\nworkflow:\n  mode: github\n  repo: acme/app\n  labels: [anchors]\n"
	if flows {
		yaml += "  flows:\n" + indentFlow()
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return root, cfg
}

// indentFlow is Anchors' own flow as a declared block under `workflow.flows`.
func indentFlow() string {
	return `    - id: work
      name: Work
      default: true
      columns:
        - { id: to-do, name: To do, category: todo, initial: true }
        - { id: in-progress, name: In progress, category: doing, active: true, claims: true }
        - { id: ready-to-release, name: Ready to release, category: waiting }
        - { id: done, name: Done, category: done, final: true, resolution: done }
      transitions:
        - { id: start, name: Start, from: to-do, to: in-progress }
        - { id: finish, name: Finish, from: in-progress, to: ready-to-release }
        - { id: ship, name: Ship, from: ready-to-release, to: done }
`
}

func TestIssueColumn(t *testing.T) {
	t.Run("CRGTC-B01: An issue's column comes from its labels", func(t *testing.T) {})
	f := config.DefaultFlow()
	var is ghIssue
	for raw, want := range map[string]string{
		issueJSON(1, "OPEN", "anchors", "anchors:in-review"): "in-review",
		issueJSON(2, "CLOSED", "anchors"):                    "done",
		issueJSON(3, "OPEN", "anchors"):                      "to-do",
	} {
		is = ghIssue{}
		if err := jsonUnmarshal(raw, &is); err != nil {
			t.Fatal(err)
		}
		if got := issueColumn(f, is); got != want {
			t.Errorf("%s: %s, want %s", raw, got, want)
		}
	}
}

func TestMoveOnGitHub(t *testing.T) {
	t.Run("CRGTC-B02: A move changes the issue's labels", func(t *testing.T) {})
	calls := fakeGH(t, map[string]string{"7": issueJSON(7, "OPEN", "anchors", "anchors:to-do"), "8": issueJSON(8, "OPEN", "anchors", "anchors:production")})
	root, cfg := githubCfg(t, false)
	if _, err := transitionOnGitHub(root, cfg, "7", "in-progress", flowmove.Actor{ID: "a", Kind: "agent"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := transitionOnGitHub(root, cfg, "#8", "done", flowmove.Actor{ID: "a", Kind: "agent"}, ""); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(*calls, "\n")
	if !strings.Contains(got, "issue edit 7 --remove-label anchors:to-do --add-label anchors:in-progress") ||
		!strings.Contains(got, "issue edit 8 --remove-label anchors:production") || !strings.Contains(got, "issue close 8") {
		t.Errorf("labels changed and the issue closed:\n%s", got)
	}
}

func TestMoveOnGitHub_refused(t *testing.T) {
	t.Run("CRGTC-B03: A refused move changes nothing", func(t *testing.T) {})
	calls := fakeGH(t, map[string]string{"7": issueJSON(7, "OPEN", "anchors", "anchors:in-progress")})
	root, cfg := githubCfg(t, false)
	if _, err := transitionOnGitHub(root, cfg, "7", "done", flowmove.Actor{ID: "a", Kind: "agent"}, ""); err == nil {
		t.Error("refused")
	}
	if len(*calls) != 0 {
		t.Errorf("no label changes: %v", *calls)
	}
}

func TestGuardLabel(t *testing.T) {
	t.Run("CRGTC-B04: The guard undoes a column label the flow has no move to", func(t *testing.T) {})
	calls := fakeGH(t, map[string]string{
		"1": issueJSON(1, "OPEN", "anchors", "anchors:to-do", "anchors:ready-to-release"),
		"2": issueJSON(2, "OPEN", "anchors", "anchors:to-do", "anchors:in-progress"),
		"3": issueJSON(3, "OPEN", "anchors", "anchors:to-do", "bug"),
	})
	_, cfg := githubCfg(t, true)
	ok, why, err := guardLabel(cfg, "1", "anchors:ready-to-release")
	if err != nil || ok || !strings.Contains(why, "`start` → in-progress") {
		t.Fatalf("undone and told why: %v %v %s", err, ok, why)
	}
	if got := strings.Join(*calls, "\n"); !strings.Contains(got, "issue edit 1 --remove-label anchors:ready-to-release --add-label anchors:to-do") || !strings.Contains(got, "issue comment 1") {
		t.Errorf("the label comes off and the issue is told:\n%s", got)
	}
	for n, l := range map[string]string{"2": "anchors:in-progress", "3": "bug"} {
		if ok, _, err := guardLabel(cfg, n, l); err != nil || !ok {
			t.Errorf("%s %s is left as it is: %v %v", n, l, ok, err)
		}
	}
	_, bare := githubCfg(t, false)
	if ok, _, _ := guardLabel(bare, "1", "anchors:ready-to-release"); !ok {
		t.Error("with no declared flow the guard leaves the label")
	}
}

func TestCardsOnGitHub_errors(t *testing.T) {
	t.Run("CRGTC-E01: An issue that cannot be read fails the command", func(t *testing.T) {})
	fakeGH(t, map[string]string{})
	root, cfg := githubCfg(t, false)
	if _, err := transitionOnGitHub(root, cfg, "99", "in-progress", flowmove.Actor{Kind: "agent"}, ""); err == nil || !strings.Contains(err.Error(), "could not resolve") {
		t.Errorf("names what gh answered: %v", err)
	}
	local := cardsProject(t)
	cmd := newWorkflowGuardCmd()
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs([]string{"--root", local, "--issue", "1", "--label", "anchors:x"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "github mode") {
		t.Errorf("the guard runs in github mode: %v", err)
	}
}

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }

func TestGuardLabel_fromEvents(t *testing.T) {
	t.Run("CRGHB-B04: The guard undoes a column label the flow has no move to", func(t *testing.T) {})
	calls := fakeGH(t, map[string]string{"4": issueJSON(4, "OPEN", "anchors", "anchors:ready-to-release")})
	ghAPI = func(string) ([]byte, error) {
		return []byte(`[{"event":"labeled","label":{"name":"anchors:to-do"}},{"event":"unlabeled","label":{"name":"anchors:to-do"}}]`), nil
	}
	root, _ := githubCfg(t, true)
	cmd := newWorkflowGuardCmd()
	cmd.SetArgs([]string{"--root", root, "--issue", "#4", "--label", "anchors:ready-to-release"})
	out := testkit.CaptureStdout(t, func() {
		if err := cmd.Execute(); err != nil {
			t.Error(err)
		}
	})
	if !strings.Contains(out, "anchors:ready-to-release") || !strings.Contains(strings.Join(*calls, "\n"), "--add-label anchors:to-do") {
		t.Errorf("the column its events took off goes back: %s %v", out, *calls)
	}
}

func TestTransitionCmd_github(t *testing.T) {
	t.Run("CRGHB-B02: A move changes the issue's labels", func(t *testing.T) {})
	t.Run("CRGHB-B03: A refused move changes nothing", func(t *testing.T) {})
	fakeGH(t, map[string]string{"7": issueJSON(7, "OPEN", "anchors", "anchors:to-do"), "9": issueJSON(9, "OPEN", "anchors", "anchors:in-progress")})
	old := flowmove.PRInfo
	flowmove.PRInfo = func(string, string) (flowmove.PR, error) { return flowmove.PR{}, errors.New("no pull request") }
	t.Cleanup(func() { flowmove.PRInfo = old })
	root, _ := githubCfg(t, false)
	out, err := runCards(t, newTransitionCmd(), "7", "in-progress", "--root", root)
	if err != nil || !strings.Contains(out, "to-do → in-progress") {
		t.Errorf("moved: %v %s", err, out)
	}
	_, err = runCards(t, newTransitionCmd(), "9", "ready-to-review", "--root", root, "--json")
	var ec common.ExitCode
	if !errors.As(err, &ec) || ec.Code != ExitTransitionRefused {
		t.Errorf("refused, exit 5: %v", err)
	}
}
