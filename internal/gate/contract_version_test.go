// @anchors
//   code: CVTCN
//   ref: CNVRC

package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testkit"
)

const versionedContract = `paths:
  /credits:
    get:
      operationId: getCredits
      x-anchors-version: 1.1.0
      responses: { "200": { content: { application/json: { schema: { $ref: "#/components/schemas/Credits" } } } } }
components:
  schemas:
    Credits:
      x-anchors-version: 1.0.0
      properties: { balance: { type: number } }
`

func versionCfg() *config.Config {
	cfg := testkit.WithComments(nil)
	cfg.Layers = map[string]config.Layer{"contract": {Kind: "contract", Pattern: "*.openapi.yaml", Items: []config.ItemSelector{
		{Kind: "operation", Select: "paths.*.*", Name: "operationId", Version: "x-anchors-version", Serves: "x-anchors-serves"},
		{Kind: "schema", Select: "components.schemas.*", Name: "$key", Version: "x-anchors-version", Fields: "properties"},
	}}}
	return cfg
}

// contractRepo commits the contract and a handler, and returns the root.
func contractRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("api.openapi.yaml", versionedContract)
	write("handler.ts", "// @operationId: getCredits\nexport const handler = () => 1\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "base"}} {
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	return root
}

func detailOf(_ Verdict, m string) string { return m }

// commitAll commits the repository's tree as the new base.
func commitAll(t *testing.T, root string) {
	t.Helper()
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "next"}} {
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git: %v %s", err, out)
		}
	}
}

func confrontVersion(t *testing.T, root, contract string) (Verdict, string) {
	t.Helper()
	cfg := versionCfg()
	items, _ := scan.ItemsOf(root, "api.openapi.yaml", []byte(contract), cfg.Layers["contract"])
	n := mapx.Node{ID: "api.openapi.yaml", Kind: "contract", Layer: "contract", Items: items}
	g := &mapx.Graph{Nodes: []mapx.Node{n, {ID: "handler.ts", Kind: mapx.KindCode, ContractUses: []string{"operation:getCredits"}}}}
	t.Setenv("GITHUB_BASE_REF", "")
	return checkContractVersionBumped(contract, n, root, g, cfg)
}

func TestContractVersionBumped(t *testing.T) {
	t.Run("CNVRC-B01: A payload change carries a minor or a major — its own, or of a schema it carries —, and a version bumped with no change passes", func(t *testing.T) {
		root := contractRepo(t)
		minor := strings.Replace(strings.Replace(versionedContract, "type: number", "type: string", 1), "x-anchors-version: 1.0.0", "x-anchors-version: 1.1.0", 1)
		minor = strings.Replace(minor, "x-anchors-version: 1.1.0\n      responses", "x-anchors-version: 1.2.0\n      responses", 1)
		if v, msg := confrontVersion(t, root, minor); v != Pass {
			t.Errorf("the schema and the operation carrying it both took a minor: %s %s", v, msg)
		}
		if v, msg := confrontVersion(t, root, strings.Replace(versionedContract, "1.0.0", "2.0.0", 1)); v != Pass {
			t.Errorf("a jump with no change: %s %s", v, msg)
		}
	})
	t.Run("CNVRC-E01: A payload change with no jump or a patch, an operation whose carried schema changed, and a version going down fail naming each", func(t *testing.T) {
		root := contractRepo(t)
		changed := strings.Replace(versionedContract, "type: number", "type: string", 1)
		v, msg := confrontVersion(t, root, strings.Replace(changed, "x-anchors-version: 1.0.0", "x-anchors-version: 1.0.1", 1))
		if v != Fail || !strings.Contains(msg, "schema:Credits changed its payload and went from 1.0.0 to 1.0.1") || !strings.Contains(msg, "operation:getCredits changed its payload and went from 1.1.0 to 1.1.0") {
			t.Errorf("a patch for a payload change, and the operation carrying the schema: %s %s", v, msg)
		}
		if v, msg := confrontVersion(t, root, strings.Replace(versionedContract, "x-anchors-version: 1.0.0", "x-anchors-version: 0.9.0", 1)); v != Fail || !strings.Contains(msg, "went down from 1.0.0 to 0.9.0") {
			t.Errorf("down: %s %s", v, msg)
		}
	})
	t.Run("CNVRC-B02: A handler whose evidence changed with no jump of its operation needs a patch; a comment alone does not", func(t *testing.T) {
		root := contractRepo(t)
		if err := os.WriteFile(filepath.Join(root, "handler.ts"), []byte("// @operationId: getCredits\n// serves the credits\nexport const handler = () => 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if v, msg := confrontVersion(t, root, versionedContract); v != Pass {
			t.Errorf("a comment: %s %s", v, msg)
		}
		if err := os.WriteFile(filepath.Join(root, "handler.ts"), []byte("// @operationId: getCredits\nexport const handler = () => 2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if v, msg := confrontVersion(t, root, versionedContract); v != Fail || !strings.Contains(msg, "its handler changed and its version stayed 1.1.0") {
			t.Errorf("a handler changed: %s %s", v, msg)
		}
		if v, msg := confrontVersion(t, root, strings.Replace(versionedContract, "1.1.0", "1.1.1", 1)); v != Pass {
			t.Errorf("the patch it takes: %s %s", v, msg)
		}
		if !strings.Contains(detailOf(confrontVersion(t, root, versionedContract)), "has no code, so no waiver can name it") {
			t.Errorf("a contract with no code is told how to get one")
		}
		// Another handler of the same file changed; getCredits' own region did not.
		shared := "import x from 'x'\n// @operationId: getCredits\nexport const handler = () => 1\n// @operationId: getOther\nexport const other = () => 1\n"
		if err := os.WriteFile(filepath.Join(root, "handler.ts"), []byte(shared), 0o644); err != nil {
			t.Fatal(err)
		}
		commitAll(t, root)
		if err := os.WriteFile(filepath.Join(root, "handler.ts"), []byte(strings.Replace(shared, "other = () => 1", "other = () => 2", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if v, msg := confrontVersion(t, root, versionedContract); v != Pass {
			t.Errorf("another handler of the file changed: %s %s", v, msg)
		}
		if err := os.WriteFile(filepath.Join(root, "handler.ts"), []byte(strings.Replace(shared, "import x from 'x'", "import y from 'y'", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if v, _ := confrontVersion(t, root, versionedContract); v != Fail {
			t.Errorf("what comes before the first marker answers for every handler: %s", v)
		}
	})
}

func TestClientVersionCurrent(t *testing.T) {
	cfg := testkit.WithComments(nil)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "api.openapi.yaml", Kind: "contract", Items: map[string]scan.Item{
		"operation:getCredits": {Version: "1.2.0", Serves: []string{"1.1.0"}},
	}}}}
	n := mapx.Node{ID: "app/credits.ts", Kind: mapx.KindCode}
	t.Run("CNVRC-B03: A call at the operation's version, or at one the contract still serves, passes", func(t *testing.T) {
		if v, msg := checkClientVersionCurrent("// @operationId: getCredits@1.2.0\n", n, "", g, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		if v, msg := checkClientVersionCurrent("// @operationId: getCredits@1.1.0\n", n, "", g, cfg); v != Pass || !strings.Contains(msg, "still served beside 1.2.0") {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("CNVRC-B04: A call at a version the contract neither has nor serves diverges, naming it and the contract's", func(t *testing.T) {
		if v, msg := checkClientVersionCurrent("// @operationId: getCredits@1.0.0\n", n, "", g, cfg); v != Diverge || !strings.Contains(msg, "getCredits accepted at 1.0.0, and the contract is at 1.2.0") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
