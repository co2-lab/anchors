// @anchors
//   code: F9AFR
//   ref: MGSTM

package migra

// FORMAT 9 — the evidence beside the map, the nodes by key.
//
// The measured evidence — proofs, coverage, mutation, times, the proofs set aside — leaves
// `anchors.graph.yaml` for `anchors.signals.jsonl`, and the edges' ends and the files a
// signal's closure read are named by the node's short key. The two files carry nothing
// renamed by this step: crossing it, the command reads the map and writes it back in the
// new form (`migrateToSplitMap`), and keys each suite's evidence by the declared suite of
// `tests:` instead of the report's path. A binary of format 8 refuses the new map, saying
// to update: it would read every edge as pointing nowhere.
func init() {
	Register(Step{
		To:  9,
		Why: "the evidence moves to anchors.signals.jsonl and the map names its nodes by key; suites are keyed by their declared name",
	})
}
