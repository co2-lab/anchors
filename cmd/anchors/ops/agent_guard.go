// @anchors
//   code: AGGRC
//   ref: AGGRG

package ops

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/cmd/anchors/flow"
	"github.com/co2-lab/anchors/internal/snapshot"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/spf13/cobra"
)

// THE AGENT'S GUARD. An agent's harness (Claude Code's plugin) runs it at the session's start
// and around each shell command, with the hook's JSON on stdin. It answers in the hook's JSON:
// context the agent reads, or a refusal of a commit whose message the commit-msg hook would
// refuse after minutes of gates. Outside a project, or for a command it does not speak of, it
// prints nothing and exits 0: it never stands in the agent's way by mistake.

// guardInput is what the hook receives, the fields the guard reads.
type guardInput struct {
	Event     string `json:"hook_event_name"`
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Tool      string `json:"tool_name"`
	Input     struct {
		FilePath   string `json:"file_path"`
		Command    string `json:"command"`
		Timeout    int    `json:"timeout"`
		Background bool   `json:"run_in_background"`
	} `json:"tool_input"`
}

// guardOutput is the hook's answer.
type guardOutput struct {
	Specific guardSpecific `json:"hookSpecificOutput"`
}

type guardSpecific struct {
	Event    string `json:"hookEventName"`
	Context  string `json:"additionalContext,omitempty"`
	Decision string `json:"permissionDecision,omitempty"`
	Reason   string `json:"permissionDecisionReason,omitempty"`
}

// guardRoot is the project the hook runs in: the nearest folder up from cwd with an
// anchors.yaml, "" outside a project.
func guardRoot(cwd string) string {
	dir := cwd
	for dir != "" {
		if _, err := os.Stat(filepath.Join(dir, config.DefaultFile)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
	return ""
}

// pushTimeout is the shortest timeout, in milliseconds, a push is let through with.
const pushTimeout = 600000

// guard answers one hook call; nil is no answer. A command is judged in the project of the
// folder it runs in — the one a leading `cd` or git's `-C` takes it to —, not the session's:
// a commit in a worktree had its codes judged by the main tree's map (reported from a project).
func guard(in guardInput, brief func(root string) string) *guardOutput {
	switch in.Event {
	case "SessionStart":
		root := guardRoot(in.Cwd)
		if root == "" {
			return nil
		}
		nameSession(in.SessionID)
		return &guardOutput{guardSpecific{Event: in.Event, Context: sessionContext(brief(root), offeredTools(root))}}
	case "PreToolUse":
		// A COPY BEFORE A DISCARD. A checkout, a reset, a clean, a cp over a changed file loses
		// work no edit check sees (reported from a project): the files it would discard are
		// kept first, and the command does not run when they cannot be.
		var notes []string
		for _, git := range gitCommands(in.Input.Command, in.Cwd) {
			root := guardRoot(git.dir)
			if root == "" {
				continue
			}
			switch git.sub {
			case "commit":
				msg, ok := commitMessage(git.args, git.dir)
				if !ok {
					continue
				}
				if probs := messageProblems(msg, root); len(probs) > 0 {
					return &guardOutput{guardSpecific{Event: in.Event, Decision: "deny",
						Reason: "the commit-msg hook would refuse this message after the gates ran — fix it first:\n  " + strings.Join(probs, "\n  ")}}
				}
			case "push":
				// A context reaches the agent with the command's result, too late for its timeout:
				// a push that would time out is refused, and the reason says how to send it again.
				if !in.Input.Background && in.Input.Timeout < pushTimeout {
					return &guardOutput{guardSpecific{Event: in.Event, Decision: "deny",
						Reason: fmt.Sprintf("the pre-push hook runs the project's gates and can take minutes: run this same push again with timeout %d, or in the background — with the default timeout the call ends while the push still runs", pushTimeout)}}
				}
			case "stash":
				if len(git.args) == 0 || git.args[0] == "push" || strings.HasPrefix(git.args[0], "-") {
					notes = append(notes, "The stash ran. With the changes stashed, a check now judges the tree without them: run `git stash pop` before checking the work.")
				}
			}
		}
		// Checked after the git commands, which may refuse the line: nothing is kept for a
		// command that does not run.
		if out := snapshotBefore(in); out != nil {
			if out.Specific.Decision != "" {
				return out
			}
			notes = append(notes, out.Specific.Context)
		}
		if len(notes) > 0 {
			return &guardOutput{guardSpecific{Event: in.Event, Context: strings.Join(notes, "\n")}}
		}
	case "PostToolUse":
		for _, d := range discardCommands(in.Input.Command, in.Cwd) {
			if root := guardRoot(d.dir); root != "" {
				snapshot.Settle(root, d.text)
			}
		}
		// AN EDIT KEEPS ITS HEADER'S DATE. Agents spent edits only to bump `updated_at` (87 in
		// a project's sessions): after an edit of a file with an Anchors header, the date is
		// set to today — once a day per file, as `anchors touch` decides —, and the agent is
		// told the file changed on disk.
		// A READ OF WHAT ANCHORS WRITES. The progress, the board and the map change while the
		// agent works, and each change of a file it read came back as a notice of the file
		// changed on disk (reported from a project): the command answers the same, as output.
		if in.Tool == "Read" && in.Input.FilePath != "" {
			root, rel, ok := relInProject(in.Input.FilePath, in.Cwd)
			if !ok {
				return nil
			}
			if flow.WrittenByAnchors(rel) || strings.HasPrefix(rel, ".anchors/") {
				return &guardOutput{guardSpecific{Event: in.Event, Context: fmt.Sprintf(readHint, rel)}}
			}
			// A file another tool keeps (`managed:`): the same notices, and its tool answers.
			if cfg, err := config.Load(filepath.Join(root, config.DefaultFile)); err == nil {
				if m := cfg.ManagedBy(rel); m != nil {
					return &guardOutput{guardSpecific{Event: in.Event, Context: managedHint(rel, m)}}
				}
			}
			return nil
		}
		if editTools[in.Tool] && in.Input.FilePath != "" {
			file := in.Input.FilePath
			if !filepath.IsAbs(file) {
				file = filepath.Join(in.Cwd, file)
			}
			root := guardRoot(filepath.Dir(file))
			if root == "" {
				return nil
			}
			rel, err := filepath.Rel(root, file)
			if err != nil {
				return nil
			}
			if date, ok := touchFile(root, filepath.ToSlash(rel)); ok {
				return &guardOutput{guardSpecific{Event: in.Event, Context: fmt.Sprintf("The edit went through. Anchors then set updated_at to %s in %s's header, so the file changed on disk: read it again before the next edit of its header. Do not edit updated_at by hand.", date, filepath.ToSlash(rel))}}
			}
			return nil
		}
		for _, git := range gitCommands(in.Input.Command, in.Cwd) {
			if (git.sub == "merge" || git.sub == "pull") && guardRoot(git.dir) != "" {
				return &guardOutput{guardSpecific{Event: in.Event, Context: "The command ran. The merge brought files the map may not hold yet: run `anchors map build` and commit the map if it changed. Do not edit anchors.graph.yaml or the signals by hand; `anchors guide merge` explains a conflict in them."}}
			}
		}
	}
	return nil
}

// readHint is what a read of a file Anchors writes is told: it passed, and the command that
// answers without the notices.
const readHint = "The read went through. %s is a file Anchors writes while you work: each change to it comes back as a notice that a file you read changed on disk. Ask Anchors instead, whose answer is output and changes nothing you read: `anchors progress` (the progress), `anchors position` and `anchors board` (the work), `anchors queue list` (the queue), and the MCP tools where, unit_show, refs and check (the map). Never edit it by hand."

// managedHint is what a read of a file another tool keeps is told.
func managedHint(rel string, m *config.ManagedFiles) string {
	ask := ""
	if m.Ask != "" {
		ask = " Ask " + m.By + " instead: `" + m.Ask + "`, whose answer is output and short."
	}
	return "The read went through. " + rel + " is written and kept by " + m.By + " (`managed:` in anchors.yaml): it changes when the tool runs, and each change to a file you read comes back as a notice that it changed on disk." + ask + " Never edit it by hand; " + m.By + " rewrites it."
}

// relInProject is a file's project and its path there, with "/": ok false outside a project.
func relInProject(file, cwd string) (root, rel string, ok bool) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(cwd, file)
	}
	root = guardRoot(filepath.Dir(file))
	if root == "" {
		return "", "", false
	}
	r, err := filepath.Rel(root, file)
	if err != nil {
		return "", "", false
	}
	return root, filepath.ToSlash(r), true
}

// discardCall is one command of a shell line, with the folder it runs in.
type discardCall struct {
	words      []string
	dir, text  string
	noSnapshot bool // ANCHORS_NO_SNAPSHOT=1 before it
}

// discardCommands are the commands of a shell line, each with the folder a leading `cd` takes it to.
func discardCommands(line, cwd string) []discardCall {
	var out []discardCall
	dir := cwd
	for _, sc := range shellCommands(line) {
		words := shellWords(sc.text)
		no := false
		for len(words) > 0 && strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "-") {
			if words[0] == "ANCHORS_NO_SNAPSHOT=1" {
				no = true
			}
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		if words[0] == "cd" {
			if len(words) > 1 && words[1] != "-" {
				dir = within(dir, words[1])
			}
			continue
		}
		out = append(out, discardCall{words: words, dir: dir, text: strings.TrimSpace(sc.text), noSnapshot: no})
	}
	return out
}

// snapshotBefore keeps the files the line's commands would discard; nil when none does. A
// snapshot that cannot be taken refuses the command, with the ways out.
func snapshotBefore(in guardInput) *guardOutput {
	var kept []string
	for _, d := range discardCommands(in.Input.Command, in.Cwd) {
		root := guardRoot(d.dir)
		if root == "" || d.noSnapshot {
			continue
		}
		files, stashes, covered := snapshot.Discards(root, d.dir, d.words)
		if !covered || (len(files) == 0 && len(stashes) == 0) {
			continue
		}
		m, err := snapshot.Take(root, d.text, files, stashes, snapshot.DefaultLimits, time.Now())
		if err != nil {
			return &guardOutput{guardSpecific{Event: in.Event, Decision: "deny",
				Reason: fmt.Sprintf("this command would discard uncommitted work (%d file(s)), and Anchors could not keep a copy first: %v. Free room with `anchors snapshot prune`, commit or copy the files, or run it again as `ANCHORS_NO_SNAPSHOT=1 %s` to discard them with no copy", len(files)+len(stashes), err, d.text)}}
		}
		if m.ID != "" {
			kept = append(kept, fmt.Sprintf("%s (%d file(s), %d stash(es) of `%s`)", m.ID, len(m.Files), len(m.Stashes), d.text))
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return &guardOutput{guardSpecific{Event: in.Event, Context: "The command runs. Before it, Anchors kept what it discards: snapshot " + strings.Join(kept, "; ") + ". `anchors snapshot restore <id>` brings it back."}}
}

// editTools are the harness's tools that write a file.
var editTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

// touchFile sets the file's updated_at to today when `anchors touch` would, answering the date
// and whether it wrote; a variable so tests stand in for it.
var touchFile = func(root, rel string) (string, bool) {
	self, err := os.Executable()
	if err != nil {
		return "", false
	}
	c := exec.Command(self, "touch", rel, "--root", root)
	c.Dir = root
	out, err := c.Output()
	if err != nil {
		return "", false
	}
	m := touchedRE.FindStringSubmatch(string(out))
	if m == nil {
		return "", false
	}
	return m[1], true
}

var touchedRE = regexp.MustCompile(`(?m)^  bumped \S.*→ (\d{4}-\d{2}-\d{2})\)$`)

// nameSession gives the session an Anchors identity of its own when it has none: two agents
// with the same identity take each other's cards. The harness names the file (CLAUDE_ENV_FILE)
// whose exports the session's commands inherit; the brief run next sees the name too.
func nameSession(id string) {
	file := os.Getenv("CLAUDE_ENV_FILE")
	if file == "" || os.Getenv("ANCHORS_SESSION") != "" {
		return
	}
	id = idOnly.ReplaceAllString(id, "")
	if len(id) > 8 {
		id = id[:8]
	}
	if id == "" {
		return
	}
	name := "claude-" + id
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "export ANCHORS_SESSION=%s\n", name); err == nil {
		_ = os.Setenv("ANCHORS_SESSION", name)
	}
}

// idOnly drops from a session id what a shell export would have to quote.
var idOnly = regexp.MustCompile(`[^A-Za-z0-9]`)

// sessionContext is what the agent reads at the start: the brief, and where the answers are.
func sessionContext(brief string, tools []string) string {
	return strings.TrimSpace(brief) + "\n\n" +
		"Anchors' MCP tools answer from the map in one call — use them INSTEAD of grep, Read or a chain of commands: " +
		strings.Join(tools, ", ") + " (the groups `mcp.toolsets` in anchors.yaml offers). " +
		"The guides are its resources, anchors://guide/<topic>; the `tools` skill says when each tool fits.\n" +
		"Anchors: before merging, `anchors ready` checks the branch with the target's gates. " +
		"Check a commit message and its waivers first with `anchors commit-msg -m \"<message>\"`. " +
		"`anchors guide waivers | evidence | codes | merge | units` answer the usual questions; " +
		"`anchors check --summary` counts the findings, `--gate <name>` lists one gate's."
}

// offeredTools are the names of the MCP tools the project's groups offer.
func offeredTools(root string) []string {
	sets, _ := offeredToolsets(root, nil, io.Discard)
	var out []string
	for _, t := range toolsFor(sets) {
		out = append(out, t.Name)
	}
	return out
}

// gitCall is one git command found in a shell line: its subcommand, the words after it, and
// the folder it runs in.
type gitCall struct {
	sub  string
	args []string
	dir  string
}

// shellCommand is one command of a shell line: its text, and the heredoc that feeds it.
type shellCommand struct {
	text, heredoc string
}

// shellCommands cuts a shell line into its commands at the operators that chain them —
// `&&`, `||`, `;`, `|`, a new line — outside quotes: a `git commit` written inside an echo's
// string is text, not a command. A heredoc's opening ends the cut: what follows is its body,
// kept whole for the command it feeds.
func shellCommands(line string) []shellCommand {
	var out []shellCommand
	var cur strings.Builder
	var quote byte
	flush := func(heredoc string) {
		if t := strings.TrimSpace(cur.String()); t != "" || heredoc != "" {
			out = append(out, shellCommand{t, heredoc})
		}
		cur.Reset()
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else if c == '\\' && quote == '"' && i+1 < len(line) {
				cur.WriteByte(c)
				i++
				c = line[i]
			}
			cur.WriteByte(c)
		case c == '\'' || c == '"':
			quote = c
			cur.WriteByte(c)
		case c == '\\' && i+1 < len(line):
			cur.WriteByte(c)
			cur.WriteByte(line[i+1])
			i++
		case c == '<' && heredocAt(line, i):
			flush(line[i:])
			return out
		case strings.HasPrefix(line[i:], "&&") || strings.HasPrefix(line[i:], "||"):
			flush("")
			i++
		case c == ';' || c == '|' || c == '\n':
			flush("")
		default:
			cur.WriteByte(c)
		}
	}
	flush("")
	return out
}

// heredocAt says a heredoc opens at line[i].
func heredocAt(line string, i int) bool {
	loc := heredocRE.FindStringIndex(line[i:])
	return loc != nil && loc[0] == 0
}

// gitCommands are the git commands a shell line runs, read loosely: `git [-C dir] [-c k=v]
// <sub> args…` at the start of a chained command, each with the folder it runs in — the
// session's, the one an earlier `cd` of the line moved to, or its own `-C`. A heredoc's body
// is kept whole, so a commit message written with one is read with its lines.
func gitCommands(line, cwd string) []gitCall {
	var out []gitCall
	dir := cwd
	for _, sc := range shellCommands(line) {
		words := shellWords(sc.text)
		for len(words) > 0 && strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "-") {
			words = words[1:] // VAR=value before the command
		}
		if len(words) == 0 {
			continue
		}
		if words[0] == "cd" {
			if len(words) > 1 && words[1] != "-" {
				dir = within(dir, words[1])
			}
			continue
		}
		if len(words) < 2 || words[0] != "git" {
			continue
		}
		at := dir
		i := 1
		for i+1 < len(words) && (words[i] == "-C" || words[i] == "-c") {
			if words[i] == "-C" {
				at = within(at, words[i+1])
			}
			i += 2
		}
		if i >= len(words) {
			continue
		}
		c := gitCall{sub: words[i], args: words[i+1:], dir: at}
		if c.sub == "commit" && sc.heredoc != "" {
			c.args = append(append([]string(nil), c.args...), "\x00heredoc", sc.heredoc)
		}
		out = append(out, c)
	}
	return out
}

// within is a folder named from another: as it is when absolute, else joined to it; `~` is
// the home folder.
func within(from, p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(from, p)
}

// shellWords splits a command into words, honouring single and double quotes.
func shellWords(s string) []string {
	var words []string
	var cur strings.Builder
	var quote rune
	inWord := false
	for _, r := range s {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words
}

// heredocRE finds a heredoc's opening: <<EOF, <<'EOF', <<"EOF", <<-EOF.
var heredocRE = regexp.MustCompile(`<<-?\s*['"]?([A-Za-z_][A-Za-z0-9_]*)['"]?`)

// commitMessage is the message a `git commit` writes: its -m parts joined by a blank line, the
// file of -F, or a heredoc's body. Not ok when the message is not on the command line —
// an editor, --amend with no message, a message built by the shell.
func commitMessage(args []string, cwd string) (string, bool) {
	var parts []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "\x00heredoc" && i+1 < len(args):
			body := args[i+1]
			m := heredocRE.FindStringSubmatch(body)
			lines := strings.Split(body, "\n")
			var msg []string
			for _, l := range lines[1:] {
				if strings.TrimSpace(l) == m[1] {
					break
				}
				msg = append(msg, l)
			}
			parts = append(parts, strings.Join(msg, "\n"))
			i++
		case (a == "-m" || a == "--message") && i+1 < len(args):
			if strings.Contains(args[i+1], "$(") {
				continue // built by the shell: not on the line; a heredoc is read apart
			}
			parts = append(parts, args[i+1])
			i++
		case strings.HasPrefix(a, "--message="):
			parts = append(parts, strings.TrimPrefix(a, "--message="))
		case strings.HasPrefix(a, "-m") && len(a) > 2 && !strings.HasPrefix(a, "--"):
			parts = append(parts, a[2:])
		case (a == "-F" || a == "--file") && i+1 < len(args):
			p := args[i+1]
			if p == "-" {
				i++ // stdin: the heredoc's body, read apart, or nothing on the line
				continue
			}
			if !filepath.IsAbs(p) {
				p = filepath.Join(cwd, p)
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return "", false
			}
			parts = append(parts, string(b))
			i++
		}
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, "\n\n"), true
}

// messageProblems are what the commit-msg hook would refuse in a message: its subject, its
// Bug footer, its waivers.
func messageProblems(msg, root string) []string {
	var out []string
	if skipOpenRE.MatchString(msg) {
		out = append(out, waiverProblems(msg, loadedConfig(root), loadedMap(root))...)
	}
	subject := firstUsefulLine(msg)
	if subject == "" || generatedByGit(subject) {
		return out
	}
	if p := subjectProblem(subject); p != "" {
		out = append(out, "the subject "+p)
	} else if p := bugFooterProblem(msg, subject); p != "" {
		out = append(out, p)
	}
	return out
}

// runBrief is `anchors brief` of the root, run by this same binary.
func runBrief(root string) string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	out, _ := exec.Command(self, "brief", "--root", root).Output()
	return string(out)
}

func newAgentGuardCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "agent-guard",
		Short: "Answer an agent harness's hook: the session's brief, a commit message checked before the gates (called by the plugin)",
		Long: `Called by an agent harness's hook — Claude Code's Anchors plugin — with the hook's JSON on
stdin, it answers in the hook's JSON:

  SessionStart        the brief (anchors brief) and where the usual answers are; a session
                      with no ANCHORS_SESSION gets one (claude-<id>) through CLAUDE_ENV_FILE
  before git commit   refuses a message the commit-msg hook would refuse after the gates ran:
                      its subject, its Bug footer, its waivers
  before git push     refuses a push with a short timeout and not in the background: the
                      pre-push runs the gates, and the call would end before the push
  before git stash    a check then judges the tree without the stashed changes
  after merge, pull   anchors map build, and the map committed if it changed
  after an edit       a file with an Anchors header gets today's updated_at (anchors touch),
                      and the agent is told the file changed on disk

Outside a project, or for any other command, it prints nothing and exits 0.`,
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			b, _ := io.ReadAll(bufio.NewReader(cmd.InOrStdin()))
			var in guardInput
			if err := json.Unmarshal(b, &in); err != nil {
				// AGGRG-E01: no answer, and the hook still passes; the harness keeps stderr in its log.
				fmt.Fprintf(os.Stderr, "anchors agent-guard: the hook's input is not JSON (%v) — no answer\n", err)
				return nil
			}
			out := guard(in, runBrief)
			if out == nil {
				return nil
			}
			enc, err := json.Marshal(out)
			if err != nil {
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), string(enc))
			return nil
		},
	}
}

// newSnapshotCmd lists, restores and prunes the copies the guard keeps before a discard.
func newSnapshotCmd() *cobra.Command {
	var root string
	var force bool
	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "The copies Anchors keeps of uncommitted work before a command discards it",
		Long: `Before an agent runs a command that discards uncommitted work, the plugin's hook keeps a
copy of what it would lose:
  - git checkout -- <paths>, git checkout <ref> -- <paths>, git checkout -f;
  - git restore, git reset --hard, git switch --discard-changes or -f;
  - git stash (with -u or -a, the untracked files too), git stash drop and clear;
  - git clean (what its dry run lists), git apply -R, git rm;
  - rm, and mv or cp over a tracked file with changes of its own.

The copies live in the git dir (` + "`git rev-parse --git-path anchors/snapshots`" + `), one set per
worktree, so a ` + "`git clean -fdx`" + ` cannot remove them. They are capped at 1 GB and kept 14 days.
When the copy cannot be taken, the command is refused; ` + "`ANCHORS_NO_SNAPSHOT=1 <command>`" + `
runs it with no copy.

  anchors snapshot list                 the snapshots, the latest first
  anchors snapshot restore <id>         writes the files back and stores the stashes back
  anchors snapshot restore <id> --force overwrites files changed after the command
  anchors snapshot prune                drops the snapshots past the caps`,
	}
	list := &cobra.Command{
		Use: "list", Short: "The snapshots, the latest first", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			ms, err := snapshot.List(abs)
			if err != nil {
				return err
			}
			if len(ms) == 0 {
				fmt.Println("no snapshot")
				return nil
			}
			for _, m := range ms {
				fmt.Printf("%s  %s  %d file(s), %d stash(es)  `%s`\n", m.ID, m.At, len(m.Files), len(m.Stashes), m.Command)
			}
			return nil
		},
	}
	restore := &cobra.Command{
		Use: "restore <id>", Short: "Write back what a snapshot kept", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			done, conflicts, err := snapshot.Restore(abs, args[0], force)
			for _, f := range done {
				fmt.Println("✓ restored " + f)
			}
			for _, c := range conflicts {
				fmt.Printf("✗ %s changed after the command (now %s) — not overwritten; `--force` writes the kept copy over it\n", c.Path, orNone(c.Now))
				if kept, kerr := snapshot.Kept(abs, args[0], c.Path); kerr == nil {
					cur, _ := os.ReadFile(filepath.Join(abs, filepath.FromSlash(c.Path)))
					fmt.Print(indentDiff(string(kept), string(cur)))
				}
			}
			if err != nil {
				return err
			}
			if len(conflicts) > 0 {
				return common.ExitCode{Code: 1}
			}
			return nil
		},
	}
	restore.Flags().BoolVar(&force, "force", false, "overwrite files changed after the command")
	prune := &cobra.Command{
		Use: "prune", Short: "Drop the snapshots past the caps", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			abs, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			n, err := snapshot.Prune(abs, snapshot.DefaultLimits, time.Now(), 0)
			fmt.Printf("%d snapshot(s) removed\n", n)
			return err
		},
	}
	cmd.PersistentFlags().StringVar(&root, "root", ".", "project root")
	cmd.AddCommand(list, restore, prune)
	return cmd
}

func orNone(h string) string {
	if h == "" {
		return "removed"
	}
	return h
}

// indentDiff is the lines that differ between the kept copy and the file now, marked - and +.
func indentDiff(kept, now string) string {
	a, b := strings.Split(kept, "\n"), strings.Split(now, "\n")
	var out strings.Builder
	n := max(len(a), len(b))
	shown := 0
	for i := 0; i < n && shown < 40; i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			fmt.Fprintf(&out, "    %d - %s\n    %d + %s\n", i+1, x, i+1, y)
			shown++
		}
	}
	return out.String()
}
