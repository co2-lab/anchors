// @anchors
//   code: HKVRD
//   ref: VPFVR

package quality

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
)

// --- the commit's verdict is measured once ---
//
// A commit runs `verify` twice: the pre-commit reports early, and the commit-msg judges with
// the message in hand, since only the message can waive a failure. Both confronted the same
// index, so every commit paid its impact radius twice (reported from a project: a change to
// two files the whole backend imports took forty minutes a run). The pre-commit now keeps its
// verdict under a key of what it judged — the index's tree, the commit it is measured from,
// the arguments, the waivers from the environment, the version of Anchors —, and the
// commit-msg replays it while the key holds and the message waives nothing. A message with a
// waiver marker is judged again: the waiver may change the verdict.

// hookVerdict is the pre-commit's verdict, kept for the commit-msg.
type hookVerdict struct {
	Key  string `json:"key"`
	Code int    `json:"code"` // 0 passed, 1 failed, 3 nothing governed
}

// hookVerdictPath is where the verdict is kept: inside the repository's git dir, the
// worktree's own, never in the project's files.
func hookVerdictPath(root string) (string, bool) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--git-path", "anchors/pre-commit-verdict.json").Output()
	if err != nil {
		return "", false
	}
	p := strings.TrimSpace(string(out))
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return p, true
}

// hookVerdictKey is the hash of what the verdict depends on; false when git cannot say it.
func hookVerdictKey(root string, args []string) (string, bool) {
	tree, err := exec.Command("git", "-C", root, "write-tree").Output()
	if err != nil {
		return "", false
	}
	head, _ := exec.Command("git", "-C", root, "rev-parse", "--verify", "-q", "HEAD").Output()
	h := sha256.New()
	for _, p := range append([]string{common.Version, strings.TrimSpace(string(tree)), strings.TrimSpace(string(head)),
		os.Getenv("ANCHORS_SKIP_RULES")}, args...) {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

// exitOf is the exit code a run's error stands for.
func exitOf(err error) int {
	if err == nil {
		return 0
	}
	var ec common.ExitCode
	if errors.As(err, &ec) {
		return ec.Code
	}
	return 1
}

// keepHookVerdict records the pre-commit's verdict; a verdict that cannot be kept only costs
// the commit-msg a run.
func keepHookVerdict(root string, args []string, err error) {
	key, ok := hookVerdictKey(root, args)
	p, okp := hookVerdictPath(root)
	if !ok || !okp {
		return
	}
	b, _ := json.Marshal(hookVerdict{Key: key, Code: exitOf(err)})
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		_ = os.WriteFile(p, b, 0o644) // @resilient: a verdict not kept is measured again by the commit-msg
	}
}

// keptHookVerdict is the pre-commit's verdict when it still holds for this commit-msg run:
// the message waives nothing and the key is the same. It is read once: a second commit-msg
// over the same index measures again.
func keptHookVerdict(root string, args []string, msgPath string) (hookVerdict, bool) {
	p, ok := hookVerdictPath(root)
	if !ok {
		return hookVerdict{}, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return hookVerdict{}, false
	}
	_ = os.Remove(p)
	msg, err := os.ReadFile(msgPath)
	if err != nil || strings.Contains(string(msg), "[skip-") {
		return hookVerdict{}, false
	}
	var v hookVerdict
	if json.Unmarshal(b, &v) != nil {
		return hookVerdict{}, false
	}
	key, ok := hookVerdictKey(root, args)
	if !ok || key != v.Key {
		return hookVerdict{}, false
	}
	return v, true
}
