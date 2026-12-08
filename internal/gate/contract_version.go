// @anchors
//   code: CVCCN
//   ref: CNVRC

package gate

import (
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// contract-version-bumped: a change to the contract carries the version jump its rule asks.
//
// Each operation and each schema has a version of its own, and the rule is stricter than semver
// and simpler: patch — the handler changed and the payload did not; minor — any change of the
// payload, a field added or removed, a name, a type, a format; major — the payload reformulated,
// always allowed, as the author judges. An operation's payload changes with the schemas it
// carries. The contract is confronted with itself at the base: HEAD for a commit, the merge base
// of the pull request's base in CI.
func checkContractVersionBumped(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if len(n.Items) == 0 || cfg == nil {
		return Skip, i18n.T("gate.contract_version.skip_none")
	}
	base := contractBase(root)
	before, ok := gitmeta.AtCommit(root, base, n.ID)
	if !ok {
		return Skip, i18n.T("gate.contract_version.skip_new", base)
	}
	old, why := scan.ItemsOf(root, n.ID, before, cfg.Layers[n.Layer])
	if why != "" {
		return Pending, i18n.T("gate.contract_version.base_unread", base, why)
	}
	now := n.Items
	if fresh, why := scan.ItemsOf(root, n.ID, []byte(content), cfg.Layers[n.Layer]); why == "" {
		now = fresh
	}
	payloadMoved := func(items map[string]scan.Item, prev map[string]scan.Item, key string) bool {
		it, was := items[key], prev[key]
		if it.Payload != was.Payload {
			return true
		}
		for _, r := range it.Refs {
			if items["schema:"+r].Payload != prev["schema:"+r].Payload {
				return true
			}
		}
		return false
	}
	keys := make([]string, 0, len(now))
	for k := range now {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var problems, unversioned []string
	for _, key := range keys {
		was, existed := old[key]
		if !existed {
			continue
		}
		it := now[key]
		moved := payloadMoved(now, old, key)
		if it.Version == "" {
			if moved {
				unversioned = append(unversioned, key)
			}
			continue
		}
		jump := versionJump(was.Version, it.Version)
		switch {
		case jump == jumpDown:
			problems = append(problems, i18n.T("gate.contract_version.down", key, was.Version, it.Version))
		case moved && (jump == jumpNone || jump == jumpPatch):
			problems = append(problems, i18n.T("gate.contract_version.payload_needs_minor", key, was.Version, it.Version))
		case !moved && jump == jumpNone && strings.HasPrefix(key, "operation:") && handlerMoved(root, base, g, cfg, strings.TrimPrefix(key, "operation:")):
			problems = append(problems, i18n.T("gate.contract_version.handler_needs_patch", key, it.Version))
		}
	}
	if len(problems) > 0 {
		detail := strings.Join(problems, "; ")
		// A waiver names a target by its code; a contract with none could not be waived, and
		// nothing said how to give it one (reported from a project).
		if n.Code == "" && n.FileCode == "" {
			detail += "\n" + i18n.T("gate.contract_version.no_code", n.ID)
		}
		return Fail, detail
	}
	if len(unversioned) > 0 {
		return Diverge, i18n.T("gate.contract_version.unversioned", strings.Join(unversioned, ", "))
	}
	return Pass, i18n.T("gate.contract_version.ok", base)
}

// client-version-current: a call that consumes an operation declares the operation's version.
//
// The client says the version it accepts (`@operationId: id@1.1.0`); compatibility is equality.
// A version the operation no longer has is one the backend still answers only when the
// contract lists it among those it serves; otherwise the client is behind, and for the project
// that raised this, the app must be updated.
func checkClientVersionCurrent(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	cs := cfg.CommentsFor(n.ID)
	if cs == nil {
		return Skip, i18n.T("gate.client_version.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	ops := map[string]scan.Item{}
	for _, node := range g.Nodes {
		for key, it := range node.Items {
			if id, ok := strings.CutPrefix(key, "operation:"); ok {
				ops[id] = it
			}
		}
	}
	var behind, served []string
	calls := 0
	for _, m := range scan.ExtractContractMarks([]byte(content), cs) {
		if m.Kind != "operation" || m.Version == "" {
			continue
		}
		calls++
		op, ok := ops[m.Name]
		if !ok || op.Version == "" || op.Version == m.Version {
			continue // an operation that is gone is operation-implemented's
		}
		if contains(op.Serves, m.Version) {
			served = append(served, i18n.T("gate.client_version.served_item", m.Name, m.Version, op.Version))
			continue
		}
		behind = append(behind, i18n.T("gate.client_version.behind_item", m.Line, m.Name, m.Version, op.Version))
	}
	if calls == 0 {
		return Skip, i18n.T("gate.client_version.skip_none")
	}
	if len(behind) > 0 {
		return Diverge, i18n.T("gate.client_version.behind", strings.Join(behind, "; "))
	}
	if len(served) > 0 {
		return Pass, i18n.T("gate.client_version.served", strings.Join(served, "; "))
	}
	return Pass, i18n.T("gate.client_version.ok", calls)
}

type jumpKind int

const (
	jumpNone jumpKind = iota
	jumpPatch
	jumpMinor
	jumpMajor
	jumpDown
)

// versionJump is the jump from one version to another, read as major.minor.patch; a version
// that does not read as one counts as none moved.
func versionJump(from, to string) jumpKind {
	a, okA := parseVersion(from)
	b, okB := parseVersion(to)
	if !okA || !okB {
		if from == to {
			return jumpNone
		}
		return jumpMajor
	}
	for i, kind := range []jumpKind{jumpMajor, jumpMinor, jumpPatch} {
		switch {
		case b[i] > a[i]:
			return kind
		case b[i] < a[i]:
			return jumpDown
		}
	}
	return jumpNone
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// handlerMoved says whether a handler of the operation changed its evidence since the base.
func handlerMoved(root, base string, g *mapx.Graph, cfg *config.Config, id string) bool {
	for _, h := range handlersOf(g)[id] {
		before, ok := gitmeta.AtCommit(root, base, h)
		if !ok {
			return true
		}
		now, err := readFile(root, h)
		if err != nil {
			continue
		}
		kind := "code"
		if node := g.Node(h); node != nil {
			kind = string(node.Kind)
		}
		cs := cfg.CommentsFor(h)
		now, before = handlerRegion(now, cs, id), handlerRegion(before, cs, id)
		if scan.EvidenceOf(kind, h, now, cfg).Rev != scan.EvidenceOf(kind, h, before, cfg).Rev {
			return true
		}
	}
	return false
}

// handlerRegion is the part of a handler's file that answers for one operation: what comes
// before the file's first operation marker — imports, helpers, shared by every handler of the
// file —, and the lines from the operation's marker to the next operation marker. A file with
// several handlers was measured whole: changing one asked a patch of every operation in it
// (reported from a project). The region knows no language: a helper written between two
// handlers counts for the one above it. A file where the marker is not found is measured whole.
func handlerRegion(content []byte, cs *config.Comments, id string) []byte {
	var ops []scan.ContractMark
	for _, m := range scan.ExtractContractMarks(content, cs) {
		if m.Kind == "operation" {
			ops = append(ops, m)
		}
	}
	at := -1
	for i, m := range ops {
		if m.Name == id {
			at = i
			break
		}
	}
	if at < 0 {
		return content
	}
	lines := strings.Split(string(content), "\n")
	end := len(lines)
	if at+1 < len(ops) {
		end = ops[at+1].Line - 1
	}
	region := append(append([]string(nil), lines[:ops[0].Line-1]...), lines[ops[at].Line-1:end]...)
	return []byte(strings.Join(region, "\n"))
}

// contractBase is the commit a contract is confronted with: in CI, the merge base of the pull
// request's base; else HEAD.
func contractBase(root string) string {
	if b := strings.TrimSpace(os.Getenv("GITHUB_BASE_REF")); b != "" {
		out, err := exec.Command("git", "-C", root, "merge-base", "HEAD", "origin/"+b).Output()
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return "HEAD"
}
