// @anchors
//   code: KECKP
//   ref: KPEVD

package quality

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// KEEP THE EVIDENCE OF A CHANGE THAT PROVES NOTHING NEW.
//
// A file's evidence — the tests that proved it, the stamps of its edges — is tied to the
// revision it was measured at, and any edit ages it. Most of the time that is right. But
// an edit may touch only what Anchors itself reads: a `@realizes` added to a rule line, a
// `#region` around a block, a comment citing a code. Anchors cannot tell that from a
// behaviour change in every language, and rerunning every suite for it is waste. The one
// who made the change can tell, and this is how they say it: the evidence moves to the
// current revision, with the reason recorded on the node.
//
// It also refreshes the `@contract` stamps of the doubles pointing at the file, and lists
// them: a stamp hashes the block it covers as written, comments included, so the same edit
// ages it, and the same declaration covers it.
func newKeepEvidenceCmd() *cobra.Command {
	var root, reason string
	var lines bool
	cmd := &cobra.Command{
		Use:   "keep-evidence <file>...",
		Short: "Declare that a change proves nothing new, keeping the files' evidence fresh",
		Long: `Moves the evidence of each file to its current content — the tests that proved it, the
stamps and judgments of its edges, what other tests recorded of it — because the change
does not touch what was proven. Anchors cannot tell a trace annotation, a region marker or
a comment from a behaviour change in every language; whoever made the change can, and says
why. The reason is required, and recorded on the file's node.

  anchors keep-evidence a.spec.md b.spec.md --reason "only @realizes added to the rule lines"
  anchors keep-evidence src/Screen.tsx --reason "#region markers around the scenarios" 
  anchors keep-evidence src/pay.ts --lines --reason "a comment on a line of its own was reworded"

Coverage and mutation name lines by number, and an edit that added or removed lines moved
them: they are kept only with --lines, when no line moved. When the map was rebuilt after
the change and no longer holds the evidence, it is taken from the map at HEAD.

The ` + "`@contract`" + ` stamps of the doubles pointing at the file are refreshed too, and listed.

What proves nothing by itself needs no declaration: the map carries the evidence across a
header's date, a spec's navigation or change history, and the chain's flags (` + "`@dep`" + `,
` + "`@used-by`" + `, ` + "`@navigates`" + `). A spec whose rule changed and nothing else keeps its other
proofs, with that rule's scenarios stale; this command keeps those too.

Do not use it for a change in behaviour: the evidence is what stops that change from passing
unproven.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason = strings.TrimSpace(reason)
			if reason == "" {
				return fmt.Errorf("--reason is required: say why the change proves nothing new")
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			mapPath := filepath.Join(absRoot, mapx.DefaultPath)
			if _, err := os.Stat(mapPath); err != nil {
				return fmt.Errorf("no map at %s: run `anchors map build` first", mapx.DefaultPath)
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return err
			}
			head := headMap(absRoot)
			if g, err := mapx.Load(mapPath); err == nil && head != nil {
				// A file git moved is found in HEAD's map at its old path.
				mapx.FollowMoves(g, head, gitmeta.Renames(absRoot))
			}
			today := gitmeta.Today()
			var files []string
			err = mapx.Update(mapPath, func(g *mapx.Graph) error {
				for _, a := range common.ExpandFolders(absRoot, args, g) {
					rel := filepath.ToSlash(common.RelTo(absRoot, a))
					b, err := os.ReadFile(filepath.Join(absRoot, rel))
					if err != nil {
						return fmt.Errorf("%s: %w", rel, err)
					}
					n := g.Node(rel)
					if n == nil {
						return fmt.Errorf("%s is not in the map: run `anchors map build` first", rel)
					}
					if head != nil {
						if h := head.Node(rel); h != nil && h.Signal != nil {
							if n.Signal == nil {
								n.Signal = h.Signal
							} else {
								// A suite run since at the new content stays; the ones it did
								// not replace come back from HEAD, to be carried with the rest.
								n.Signal.AdoptMissingSuites(h.Signal, n.Rev)
								n.Signal.AdoptMissingMutation(h.Signal)
							}
						}
					}
					// The scenarios of a rule that changed, marked stale by the rebuild, are what
					// the author vouches for too.
					cleared := n.Signal.ClearStale()
					carried := g.KeepEvidence(rel, scan.ShortHash(b), reason, today, lines)
					// The evidence revisions follow: left those of the previous content, the
					// next rebuild found the evidence changed and dropped what was kept.
					g.TakeContent(rel, b, cfg)
					if len(carried) == 0 && len(cleared) == 0 {
						fmt.Printf("  %s — nothing to keep: its evidence is already at this content, or it has none\n", rel)
						continue
					}
					if len(carried) > 0 {
						fmt.Printf("  %s — evidence kept: %s → %s\n", rel, strings.Join(carried, ", "), scan.ShortHash(b))
					}
					if len(cleared) > 0 {
						fmt.Printf("  %s — scenarios of a changed rule kept: %s\n", rel, strings.Join(cleared, ", "))
					}
					files = append(files, rel)
				}
				return nil
			})
			if err != nil {
				return err
			}
			if len(files) > 0 {
				g, err := mapx.Load(mapPath)
				if err != nil {
					return err
				}
				fmt.Println("\n· @contract stamps pointing at these files, refreshed under the same declaration (if the change did alter behaviour, the doubles listed need adjusting):")
				if err := refreshStamps(absRoot, g, files, false); err != nil {
					return err
				}
			}
			fmt.Printf("\n%d file(s) kept their evidence. Reason recorded: %q\n", len(files), reason)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&reason, "reason", "", "why the change proves nothing new (required)")
	cmd.Flags().BoolVar(&lines, "lines", false, "also keep coverage and mutation: no line moved")
	return common.TakesFiles(cmd)
}

// headMap is the map as HEAD has it, or nil when git has none.
func headMap(absRoot string) *mapx.Graph {
	return mapAtGit(absRoot, "HEAD:")
}

// mapAtGit is the map, with its signals, as git holds them at `at` — `HEAD:`, `<sha>:`, or
// `:` for the index —, or nil when git holds no map there or this binary cannot read it.
func mapAtGit(absRoot, at string) *mapx.Graph {
	out, err := exec.Command("git", "-C", absRoot, "show", at+"./"+mapx.DefaultPath).Output()
	if err != nil {
		return nil // @resilient: no commit or no committed map — there is no earlier evidence to recover
	}
	base, deltas := signalLayersAtGit(absRoot, at, mapx.DefaultPath)
	g, err := mapx.LoadBytesWithSignals(out, mapx.OverlaySignals(base, deltas), at+mapx.DefaultPath)
	if err != nil {
		return nil // @resilient: a committed map this binary cannot read has no evidence to offer
	}
	return g
}

// signalLayersAtGit is a map's signals as git holds them at `at` — `HEAD:`, `<sha>:`, or `:`
// for the index —: the base file and each delta, in order. What git does not hold is empty:
// a map with no signals measured nothing.
func signalLayersAtGit(absRoot, at, mapRel string) (base []byte, deltas []mapx.SignalLayer) {
	show := func(rel string) []byte {
		b, _ := exec.Command("git", "-C", absRoot, "show", at+"./"+filepath.ToSlash(rel)).Output() // @resilient: a file git does not hold there is empty
		return b
	}
	base = show(mapx.SignalsFileFor(mapRel))
	dir := filepath.ToSlash(mapx.SignalsDirFor(mapRel))
	var list []byte
	if at == ":" {
		list, _ = exec.Command("git", "-C", absRoot, "ls-files", "--", "./"+dir+"/").Output() // @resilient: no deltas staged
	} else {
		list, _ = exec.Command("git", "-C", absRoot, "ls-tree", "-r", "--name-only", "--full-name", strings.TrimSuffix(at, ":"), "--", "./"+dir+"/").Output() // @resilient: no deltas committed
	}
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		name := path.Base(strings.TrimSpace(line))
		if line == "" || !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		deltas = append(deltas, mapx.SignalLayer{Name: name, Content: show(path.Join(dir, name))})
	}
	mapx.SortSignalLayers(deltas)
	return base, deltas
}
