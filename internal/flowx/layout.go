// @anchors
//   code: LYTAO
//   ref: FLBLF

package flowx

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// THE OLD PLACE OF THE PROCESS FLOWS.
//
// The process flows lived under `flows/`, as `<name>.flow.md`, beside `flows/actions/`. The
// word "flow" also names a product's flow, written in its doctrine, so the process took a
// name of its own: `process/<name>.process.md` and `process/actions/<name>.action.md`. A
// project's own files are moved by `anchors migrate`; until then they are not read, and the
// doctor says where they are.

// LegacyDir is where the process flows lived before.
const LegacyDir = "flows"

// LegacyFlowSuffix is the extension a process flow had there.
const LegacyFlowSuffix = ".flow.md"

// Relocation is one file of the old place and where it goes.
type Relocation struct{ From, To string }

// LegacyFiles lists the process flows and actions still at the old place, with where each
// goes, sorted by path. Only those files: anything else under `flows/` is the project's
// (end-to-end scripts often live there) and stays.
func LegacyFiles(root string) []Relocation {
	var out []Relocation
	base := filepath.Join(root, LegacyDir)
	_ = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(base, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		switch {
		case strings.HasPrefix(rel, "actions/") && !strings.Contains(strings.TrimPrefix(rel, "actions/"), "/") && strings.HasSuffix(rel, ActionSuffix):
			out = append(out, Relocation{LegacyDir + "/" + rel, ActionsDir + "/" + strings.TrimPrefix(rel, "actions/")})
		case !strings.Contains(rel, "/") && strings.HasSuffix(rel, LegacyFlowSuffix):
			out = append(out, Relocation{LegacyDir + "/" + rel, Dir + "/" + strings.TrimSuffix(rel, LegacyFlowSuffix) + FlowSuffix})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
	return out
}

// RelocateLegacy moves the files LegacyFiles lists; with dryRun it only lists them. A file whose
// new place is taken is left where it is and reported with an empty To: the two are the
// project's to reconcile.
func RelocateLegacy(root string, dryRun bool) ([]Relocation, error) {
	moves := LegacyFiles(root)
	if dryRun {
		return moves, nil
	}
	for i, m := range moves {
		to := filepath.Join(root, filepath.FromSlash(m.To))
		if _, err := os.Stat(to); err == nil {
			moves[i].To = ""
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return nil, err
		}
		if err := os.Rename(filepath.Join(root, filepath.FromSlash(m.From)), to); err != nil {
			return nil, err
		}
	}
	// The old folders, if the move left them empty: an empty `flows/` would read as a place
	// still in use.
	for _, d := range []string{filepath.Join(root, LegacyDir, "actions"), filepath.Join(root, LegacyDir)} {
		if entries, err := os.ReadDir(d); err == nil && len(entries) == 0 {
			_ = os.Remove(d)
		}
	}
	return moves, nil
}
