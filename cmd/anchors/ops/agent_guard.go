// @anchors
//   code: AGGRC
//   ref: AGGRG

package ops

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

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
	Input     struct {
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

// guard answers one hook call; nil is no answer.
func guard(in guardInput, brief func(root string) string) *guardOutput {
	root := guardRoot(in.Cwd)
	if root == "" {
		return nil
	}
	switch in.Event {
	case "SessionStart":
		nameSession(in.SessionID)
		return &guardOutput{guardSpecific{Event: in.Event, Context: sessionContext(brief(root))}}
	case "PreToolUse":
		for _, git := range gitCommands(in.Input.Command) {
			switch git.sub {
			case "commit":
				msg, ok := commitMessage(git.args, in.Cwd)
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
					return &guardOutput{guardSpecific{Event: in.Event, Context: "The stash ran. With the changes stashed, a check now judges the tree without them: run `git stash pop` before checking the work."}}
				}
			}
		}
	case "PostToolUse":
		for _, git := range gitCommands(in.Input.Command) {
			if git.sub == "merge" || git.sub == "pull" {
				return &guardOutput{guardSpecific{Event: in.Event, Context: "The command ran. The merge brought files the map may not hold yet: run `anchors map build` and commit the map if it changed. Do not edit anchors.graph.yaml or the signals by hand; `anchors guide merge` explains a conflict in them."}}
			}
		}
	}
	return nil
}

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
func sessionContext(brief string) string {
	return strings.TrimSpace(brief) + "\n\n" +
		"Anchors: before merging, `anchors ready` checks the branch with the target's gates. " +
		"Check a commit message and its waivers first with `anchors commit-msg -m \"<message>\"`. " +
		"`anchors guide waivers | evidence | codes | merge | units` answer the usual questions; " +
		"`anchors check --summary` counts the findings, `--gate <name>` lists one gate's."
}

// gitCall is one git command found in a shell line: its subcommand and the words after it.
type gitCall struct {
	sub  string
	args []string
}

// shellSplitRE cuts a shell line into its commands, at the operators that chain them.
var shellSplitRE = regexp.MustCompile(`&&|\|\||;|\n|\|`)

// gitCommands are the git commands a shell line runs, read loosely: `git [-C dir] [-c k=v]
// <sub> args…` at the start of a chained command. A heredoc's body is kept whole, so a commit
// message written with one is read with its lines.
func gitCommands(line string) []gitCall {
	var out []gitCall
	if hd := heredocRE.FindStringIndex(line); hd != nil {
		// What follows the heredoc's opening is its body: split only what precedes it.
		head := line[:hd[0]]
		for _, c := range gitCallsIn(head) {
			if c.sub == "commit" {
				c.args = append(c.args, "\x00heredoc", line[hd[0]:])
			}
			out = append(out, c)
		}
		return out
	}
	return gitCallsIn(line)
}

func gitCallsIn(line string) []gitCall {
	var out []gitCall
	for _, part := range shellSplitRE.Split(line, -1) {
		words := shellWords(strings.TrimSpace(part))
		for len(words) > 0 && strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "-") {
			words = words[1:] // VAR=value before the command
		}
		if len(words) < 2 || words[0] != "git" {
			continue
		}
		i := 1
		for i < len(words) && (words[i] == "-C" || words[i] == "-c") {
			i += 2
		}
		if i >= len(words) {
			continue
		}
		out = append(out, gitCall{sub: words[i], args: words[i+1:]})
	}
	return out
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
