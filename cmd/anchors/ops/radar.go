// @anchors
//   code: RCCRD
//   ref: RDCMR

package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// The radar's table is derived: computed from the ADR's data, never typed (MTGTM). `anchors
// radar` writes it between each ADR's markers, so the weighted means and the winner a reader sees
// are the ones the data gives.

func newRadarCmd() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "radar",
		Short: "Write each ADR's radar table from its data (between <!-- radar:start --> and <!-- radar:end -->)",
		Long: "Each ADR of the map that holds a radar — a ```radar block with its scale, criteria, options, chosen\n" +
			"option and adjustments — gets its table written between its markers: a row per criterion with its\n" +
			"weight and each option's score, each option's weighted mean, the vetoes, the winner and the choice.\n" +
			"An ADR with no markers is said, and left as it is. radar-rendered confronts the tables with the data.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load the map: %w", err)
			}
			var ids []string
			for _, n := range g.Nodes {
				if n.Kind == "adr" {
					ids = append(ids, n.ID)
				}
			}
			sort.Strings(ids)
			out := cmd.OutOrStdout()
			written := 0
			for _, id := range ids {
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
				updated := scan.WithRadarTable(content, r.Table())
				if string(updated) == string(content) {
					continue
				}
				if err := os.WriteFile(path, updated, 0o644); err != nil {
					return err
				}
				written++
				fmt.Fprintf(out, "✓ %s: winner %s, chosen %s\n", id, r.Winner(), r.Chosen)
			}
			fmt.Fprintf(out, "%d radar table(s) written\n", written)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	return cmd
}
