// @anchors
//   code: FLPCC
//   ref: FLPCS

package quality

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/cmd/anchors/flow"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/fileops"
	"github.com/co2-lab/anchors/internal/gitmeta"
)

// fileopsNote is what the three commands' help says about the shell and the files they read.
const fileopsNote = `
Paths are relative to the root, or absolute inside it; any other is refused, and so is one
that leaves the root through ` + "`..`" + ` or a link. The files ` + "`--content-file`" + `,
` + "`--hashes-file`" + ` and ` + "`--edits-file`" + ` name are read by the command: keep them inside
the project (a permission rule counts them as reads). On the shell, put texts in single quotes
or in a file: ` + "`$`" + ` or backticks inside double quotes are expanded.

Each call leaves one JSON line per file in .anchors/edits.jsonl, refused ones too:
{at, session (ANCHORS_SESSION, or null), tool, path, outcome, reason, hash_before, hash_after,
added, removed}.`

// fileopsPolicy is what a project says about the writes: Anchors' own files and the managed
// ones are never written here, the cap, and the updated_at of the header.
func fileopsPolicy(root string, cfg *config.Config) fileops.Policy {
	return fileops.Policy{
		Forbidden: func(rel string) string {
			if flow.WrittenByAnchors(rel) || strings.HasPrefix(rel, ".anchors/") {
				return rel + " is a file Anchors writes: change it through its commands (`anchors progress`, `anchors board`, `anchors map build`…), never by hand"
			}
			if m := cfg.ManagedBy(rel); m != nil {
				msg := rel + " is kept by " + m.By + ": change it through " + m.By
				if m.Ask != "" {
					msg += " (`" + m.Ask + "` answers about it)"
				}
				return msg + ", never by hand"
			}
			return ""
		},
		MaxWrite: cfg.MaxWrite(),
		Finish: func(rel string, content []byte) []byte {
			base, hasBase := gitShow(root, "HEAD:"+rel)
			d := decideTouch(rel, string(content), base, hasBase, gitmeta.Today(), cfg.CommentsFor(rel))
			if d.Bump {
				return []byte(d.Content)
			}
			return content
		},
	}
}

func fileopsSetup(root string) (string, *config.Config, error) {
	abs, err := config.AbsRoot(root)
	if err != nil {
		return "", nil, err
	}
	cfg, err := common.LoadConfig(abs)
	if err != nil {
		return "", nil, err
	}
	return abs, cfg, nil
}

// mcpAnswer is a tool result, as `--json` prints it: the MCP server passes it on as it is.
type mcpAnswer struct {
	Content    []map[string]any `json:"content"`
	Structured any              `json:"structuredContent"`
	IsError    bool             `json:"isError"`
}

func printAnswer(asJSON bool, a mcpAnswer) error {
	if asJSON {
		b, err := json.Marshal(a)
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	} else {
		for _, c := range a.Content {
			if t, ok := c["text"].(string); ok {
				fmt.Println(strings.TrimRight(t, "\n"))
			}
		}
	}
	if a.IsError {
		return common.ExitCode{Code: 1}
	}
	return nil
}

func newReadCmd() *cobra.Command {
	var root string
	var offset, limit int
	var hashOnly, asJSON bool
	cmd := &cobra.Command{
		Use:   "read <file>",
		Short: "Read a file with its hash: the token a write or an edit of it names",
		Long: `Prints the file's lines numbered, and its hash: the whole file's, and with --offset or
--limit the hash of the lines read too (` + "`L<from>-<to>:<hex>`" + `). An edit names one of them;
when the file changed since, the edit is rebased or refused, never laid over the change.
--hash-only prints the hashes alone. An image comes whole; a notebook as its cells.
` + fileopsNote,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, _, err := fileopsSetup(root)
			if err != nil {
				return err
			}
			r, err := fileops.Read(abs, args[0], offset, limit)
			if err != nil {
				return printAnswer(asJSON, mcpAnswer{Content: []map[string]any{{"type": "text", "text": err.Error()}},
					Structured: map[string]any{"protocol": "anchors.read/v1", "path": args[0], "error": err.Error()}, IsError: true})
			}
			st := map[string]any{"protocol": "anchors.read/v1", "path": r.Path, "kind": r.Kind, "hash": r.Hash, "lines_total": r.LinesTotal, "range": nil, "range_hash": nil}
			if r.From > 0 {
				st["range"] = map[string]int{"from": r.From, "to": r.To}
				if r.RangeHash != "" {
					st["range_hash"] = r.RangeHash
				}
			}
			head := fmt.Sprintf("%s — hash %s", r.Path, r.Hash)
			if r.RangeHash != "" {
				head += fmt.Sprintf(", lines %d-%d of %d: %s", r.From, r.To, r.LinesTotal, r.RangeHash)
			}
			content := []map[string]any{{"type": "text", "text": head}}
			switch {
			case hashOnly:
			case r.Kind == "image":
				content = append(content, map[string]any{"type": "image", "mimeType": r.Mime, "data": base64.StdEncoding.EncodeToString(r.Data)})
			default:
				content = append(content, map[string]any{"type": "text", "text": r.Text})
			}
			return printAnswer(asJSON, mcpAnswer{Content: content, Structured: st})
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().IntVar(&offset, "offset", 0, "the first line to read (1-based)")
	cmd.Flags().IntVar(&limit, "limit", 0, "how many lines to read")
	cmd.Flags().BoolVar(&hashOnly, "hash-only", false, "print the hashes, not the content")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as the MCP tool gives it")
	return cmd
}

// answerOf is the result of a write or an edit: a line per file, the lines it touched, its
// diff or, on a conflict, what the file holds where the change was.
func answerOf(rs []fileops.FileResult) mcpAnswer {
	var sb strings.Builder
	isErr := false
	for _, r := range rs {
		switch r.Outcome {
		case fileops.Applied, fileops.Rebased:
			fmt.Fprintf(&sb, "✓ %s %s: +%d −%d, hash %s\n", r.Outcome, r.Path, r.Added, r.Removed, r.HashAfter)
			if r.Outcome == fileops.Rebased {
				sb.WriteString("  the lines read moved (lines were added or removed above them); the change was made where they are now\n")
			}
			if r.Touched != "" {
				sb.WriteString(r.Touched)
			}
		default:
			isErr = true
			fmt.Fprintf(&sb, "✗ %s %s: %s\n", r.Outcome, r.Path, r.Reason)
			if r.Hunks != "" {
				sb.WriteString("  the file holds now:\n" + r.Hunks)
			}
		}
	}
	content := []map[string]any{{"type": "text", "text": sb.String()}}
	var diff strings.Builder
	for _, r := range rs {
		if r.Diff != "" {
			fmt.Fprintf(&diff, "--- a/%s\n+++ b/%s\n%s", r.Path, r.Path, r.Diff)
		}
	}
	if diff.Len() > 0 {
		content = append(content, map[string]any{"type": "text", "text": diff.String()})
	}
	return mcpAnswer{Content: content, Structured: map[string]any{"protocol": "anchors.edit/v1", "results": rs}, IsError: isErr}
}

func readInput(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return b, nil
}

func newWriteCmd() *cobra.Command {
	var root, hash, contentFile, content string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "write <file>",
		Short: "Create a file, or overwrite one with the whole-file hash a read gave",
		Long: `With no --hash, creates the file and refuses one that exists. With --hash (the whole
file's, from ` + "`anchors read`" + `), overwrites it, and refuses when the file changed since.
The content comes from --content-file, or --content.
` + fileopsNote,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, cfg, err := fileopsSetup(root)
			if err != nil {
				return err
			}
			data := []byte(content)
			if contentFile != "" {
				if data, err = readInput(contentFile); err != nil {
					return err
				}
			} else if !cmd.Flags().Changed("content") {
				return fmt.Errorf("give the content: --content-file <file> or --content '<text>'")
			}
			r := fileops.Write(abs, args[0], data, hash, fileopsPolicy(abs, cfg))
			_ = fileops.Log(abs, "write", []fileops.FileResult{r}, time.Now())
			return printAnswer(asJSON, answerOf([]fileops.FileResult{r}))
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&hash, "hash", "", "the whole-file hash a read gave (overwrite)")
	cmd.Flags().StringVar(&contentFile, "content-file", "", "the file holding the content")
	cmd.Flags().StringVar(&content, "content", "", "the content")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as the MCP tool gives it")
	return cmd
}

func newEditCmd() *cobra.Command {
	var root, hash, hashesFile, editsFile, requestFile string
	var files, olds, news []string
	var replaceAll, asJSON bool
	cmd := &cobra.Command{
		Use:   "edit [<file>]",
		Short: "Replace texts in files, against the hash a read gave: all of the changes or none",
		Long: `One file: ` + "`anchors edit <file> --hash <hash> --old '<text>' --new '<text>'`" + `; --old and
--new repeat, in pairs, applied in order. Each old text must be found once (--replace-all:
everywhere). The hash is the whole file's or a range's, from ` + "`anchors read`" + `.

Several files at once: ` + "`anchors edit --file a --file b --hashes-file H --edits-file E`" + `. H is a
JSON object {path: hash}; E a JSON list [{file, old_text, new_text, replace_all}]. Every file of
E must be one --file names, or nothing runs: the command line says every file it may write.

With the whole file's hash, the file must be as it was read. With a range's (a read with
--offset/--limit), only the lines read must be: changes elsewhere in the file pass, lines added
above move them (rebased), and the edit changes only text inside them. Lines read that changed
are a conflict, answered with what the file holds there now.
One file refused or in conflict, and no file is written. The header's updated_at is set in the
same write. Anchors' own files and those ` + "`managed:`" + ` declares are refused. One call writes at most
files.max_write bytes (1 MB unless anchors.yaml says otherwise).
` + fileopsNote,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, cfg, err := fileopsSetup(root)
			if err != nil {
				return err
			}
			hashes := map[string]string{}
			var changes []fileops.Change
			switch {
			case len(args) == 1 && len(files) > 0:
				return fmt.Errorf("one file as the argument, or several with --file — not both")
			case len(args) == 1:
				if editsFile != "" || hashesFile != "" {
					return fmt.Errorf("--edits-file and --hashes-file go with --file; one file takes --hash, --old and --new")
				}
				if len(olds) == 0 || len(olds) != len(news) {
					return fmt.Errorf("give --old and --new in pairs (%d --old, %d --new)", len(olds), len(news))
				}
				hashes[args[0]] = hash
				for i := range olds {
					changes = append(changes, fileops.Change{File: args[0], OldText: olds[i], NewText: news[i], ReplaceAll: replaceAll})
				}
			case len(files) > 0 && requestFile != "":
				rb, err := readInput(requestFile)
				if err != nil {
					return err
				}
				var req struct {
					Hashes map[string]string `json:"hashes"`
					Edits  []fileops.Change  `json:"edits"`
				}
				if err := json.Unmarshal(rb, &req); err != nil {
					return fmt.Errorf("%s is not a JSON object {hashes, edits}: %w", requestFile, err)
				}
				if req.Hashes != nil {
					hashes = req.Hashes
				}
				changes = req.Edits
			case len(files) > 0:
				if editsFile == "" || hashesFile == "" {
					return fmt.Errorf("several files take --hashes-file and --edits-file")
				}
				hb, err := readInput(hashesFile)
				if err != nil {
					return err
				}
				if err := json.Unmarshal(hb, &hashes); err != nil {
					return fmt.Errorf("%s is not a JSON object {path: hash}: %w", hashesFile, err)
				}
				eb, err := readInput(editsFile)
				if err != nil {
					return err
				}
				if err := json.Unmarshal(eb, &changes); err != nil {
					return fmt.Errorf("%s is not a JSON list of {file, old_text, new_text, replace_all}: %w", editsFile, err)
				}
			default:
				return fmt.Errorf("name the file to edit, or several with --file")
			}
			if len(files) > 0 {
				named := map[string]bool{}
				for _, f := range files {
					named[f] = true
				}
				for _, c := range changes {
					if !named[c.File] {
						r := fileops.FileResult{Path: c.File, Outcome: fileops.Refused, Reason: c.File + " is not one --file names: the command line says every file the call may write"}
						_ = fileops.Log(abs, "edit", []fileops.FileResult{r}, time.Now())
						return printAnswer(asJSON, answerOf([]fileops.FileResult{r}))
					}
				}
			}
			rs := fileops.Edit(abs, hashes, changes, fileopsPolicy(abs, cfg))
			_ = fileops.Log(abs, "edit", rs, time.Now())
			return printAnswer(asJSON, answerOf(rs))
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&hash, "hash", "", "the hash a read gave of the file, or of the lines read")
	cmd.Flags().StringArrayVar(&olds, "old", nil, "a text to replace (repeat, paired with --new)")
	cmd.Flags().StringArrayVar(&news, "new", nil, "its replacement")
	cmd.Flags().BoolVar(&replaceAll, "replace-all", false, "replace every occurrence of each old text")
	cmd.Flags().StringArrayVar(&files, "file", nil, "a file the call may write (repeat)")
	cmd.Flags().StringVar(&hashesFile, "hashes-file", "", "JSON {path: hash}, with --file")
	cmd.Flags().StringVar(&editsFile, "edits-file", "", "JSON [{file, old_text, new_text, replace_all}], with --file")
	cmd.Flags().StringVar(&requestFile, "request-file", "", "JSON {hashes, edits} in one file, with --file (what the MCP tool passes)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as the MCP tool gives it")
	return cmd
}
