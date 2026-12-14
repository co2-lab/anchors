// @anchors
//   code: WRTSB
//   ref: WRCMA

package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func runWorkflow(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	cmd := newWorkflowCmd()
	cmd.SetArgs(append([]string{"--root", root}, args...))
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	var err error
	out := captureStdout(t, func() { err = cmd.Execute() })
	return out, err
}

func bareProject(t *testing.T, yaml string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestWorkflowCmd_print(t *testing.T) {
	t.Run("WRCMA-B01: The flows as a person reads them", func(t *testing.T) {})
	out, err := runWorkflow(t, bareProject(t, "version: 6\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Anchors' own flow", "anchors workflow --yaml", "[in-review] In review — doing, active, claims, review", "requires: pr-approved", "who: reviewer"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
}

func TestWorkflowCmd_json(t *testing.T) {
	t.Run("WRCMA-B02: The flows as JSON", func(t *testing.T) {})
	out, err := runWorkflow(t, bareProject(t, "version: 6\n"), "--json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Protocol string        `json:"protocol"`
		Declared bool          `json:"declared"`
		Flows    []config.Flow `json:"flows"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || doc.Protocol != WorkflowProtocol || doc.Declared || len(doc.Flows) != 1 || doc.Flows[0].ID != "work" {
		t.Errorf("anchors.workflow/v1, not declared, Anchors' own: %v %+v", err, doc)
	}
}

func TestWorkflowCmd_yaml(t *testing.T) {
	t.Run("WRCMA-B03: The flows as the block to paste", func(t *testing.T) {})
	out, err := runWorkflow(t, bareProject(t, "version: 6\n"), "--yaml")
	if err != nil {
		t.Fatal(err)
	}
	var indented []string
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		indented = append(indented, "  "+l)
	}
	other := bareProject(t, "version: 6\nworkflow:\n"+strings.Join(indented, "\n")+"\n")
	cfg, err := config.Load(filepath.Join(other, "anchors.yaml"))
	if err != nil || !cfg.FlowsDeclared() || len(cfg.FlowsOf()[0].Columns) != 10 {
		t.Errorf("the pasted block loads as the project's flow: %v", err)
	}
}

func TestWorkflowCmd_badConfig(t *testing.T) {
	t.Run("WRCMA-E01: A configuration that does not load is refused", func(t *testing.T) {})
	if _, err := runWorkflow(t, bareProject(t, "workflow: [\n")); err == nil || !strings.Contains(err.Error(), "load config") {
		t.Errorf("refused naming the configuration: %v", err)
	}
}
