// @anchors
//   code: RDCMA
//   ref: RDRAX

package ops

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// The radar's table is derived: computed from the ADR's data, never typed (MTGTM). `anchors
// radar` writes it between each ADR's markers, so the weighted means and the winner a reader sees
// are the ones the data gives.

func newRadarCmd() *cobra.Command {
	var root string
	var recalc bool
	cmd := &cobra.Command{
		Use:   "radar",
		Short: "Write each ADR's radar table and chart from its data, or recompute every radar and say the winners that moved",
		Long: "Each ADR of the map that holds a radar — a ```radar block with its scale, criteria, options, chosen\n" +
			"option and adjustments — gets its table written between its markers: a row per criterion with its\n" +
			"weight and each option's score, and each option's weighted mean, the chosen in bold. A radar that\n" +
			"names an `svg:` gets its chart written there. The words are in the project's lang. An ADR with no\n" +
			"markers is said, and left as it is. radar-rendered confronts the table and the chart with the data.\n\n" +
			"With --recalc nothing is written: every radar is recomputed, and each says its winner, its choice,\n" +
			"and the winner with equal weights and without its decisive criterion. A decision whose computed\n" +
			"winner is no longer its choice is a decision to revisit, said with the files that cite it —\n" +
			"reported, never applied: the architect decides.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			// Loading the config sets its lang, the words the table and the chart are written in.
			if _, err := config.Load(filepath.Join(absRoot, config.DefaultFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("load config: %w", err)
			}
			g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load the map: %w", err)
			}
			var adrs []mapx.Node
			for _, n := range g.Nodes {
				if n.Kind == "adr" {
					adrs = append(adrs, n)
				}
			}
			sort.Slice(adrs, func(i, j int) bool { return adrs[i].ID < adrs[j].ID })
			out := cmd.OutOrStdout()
			if recalc {
				return recalcRadars(out, absRoot, g, adrs)
			}
			labels := scan.Labels()
			written := 0
			for _, n := range adrs {
				id := n.ID
				path := filepath.Join(absRoot, filepath.FromSlash(id))
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				r, why := scan.ExtractRadar(content)
				if why != "" {
					fmt.Fprintf(out, "⚠ %s: %s\n", id, why)
					continue
				}
				if r == nil {
					continue
				}
				if _, ok := scan.RenderedRadar(content); !ok {
					fmt.Fprintf(out, "⚠ %s: no <!-- radar:start --> / <!-- radar:end --> to write the table between\n", id)
					continue
				}
				changed := false
				if updated := scan.WithRadarTable(content, r.Table(labels)); string(updated) != string(content) {
					if err := os.WriteFile(path, updated, 0o644); err != nil {
						return err
					}
					changed = true
				}
				if r.SVG != "" {
					code := gate.ADRCode(n)
					chart := r.SVGChart(code, scan.ADRTitle(content, code), labels)
					svgPath := filepath.Join(absRoot, filepath.FromSlash(gate.RadarSVGPath(id, r.SVG)))
					if old, err := os.ReadFile(svgPath); err != nil || string(old) != chart {
						if err := os.MkdirAll(filepath.Dir(svgPath), 0o755); err != nil {
							return err
						}
						if err := os.WriteFile(svgPath, []byte(chart), 0o644); err != nil {
							return err
						}
						changed = true
					}
				}
				if changed {
					written++
					fmt.Fprintf(out, "✓ %s: winner %s, chosen %s\n", id, r.Winner(), r.Chosen)
				}
			}
			fmt.Fprintf(out, "%d radar(s) written\n", written)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&recalc, "recalc", false, "write nothing: recompute every radar and say the winners that moved, with equal weights and without the decisive criterion")
	return cmd
}

// recalcRadars recomputes every radar: its winner, its choice, the winner with equal weights and
// without its decisive criterion; a choice the computed winner left is a decision to revisit,
// said with the files that cite it.
func recalcRadars(out io.Writer, root string, g *mapx.Graph, adrs []mapx.Node) error {
	revisit := 0
	for _, n := range adrs {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil {
			return err
		}
		r, why := scan.ExtractRadar(content)
		if why != "" {
			fmt.Fprintf(out, "⚠ %s: %s\n", n.ID, why)
			continue
		}
		if r == nil {
			continue
		}
		winner := r.Winner()
		state := "keeps"
		if winner != r.Chosen {
			state = "MOVES to " + winner
		}
		line := fmt.Sprintf("%s: chosen %s — %s · equal weights: %s", n.ID, r.Chosen, state, r.EqualWinner())
		if r.Decisive != "" {
			line += fmt.Sprintf(" · without %s: %s", r.Decisive, r.WinnerWithout(r.Decisive))
		}
		fmt.Fprintln(out, line)
		if winner == r.Chosen {
			continue
		}
		revisit++
		code := gate.ADRCode(n)
		var citers []string
		for _, m := range g.Nodes {
			for _, c := range m.RecordCites {
				if c == code && m.ID != n.ID {
					citers = append(citers, m.ID)
				}
			}
		}
		sort.Strings(citers)
		if len(citers) > 0 {
			fmt.Fprintf(out, "  decision to revisit — cited by:\n    %s\n", strings.Join(citers, "\n    "))
		} else {
			fmt.Fprintln(out, "  decision to revisit — no file cites it")
		}
	}
	fmt.Fprintf(out, "%d decision(s) to revisit\n", revisit)
	return nil
}
