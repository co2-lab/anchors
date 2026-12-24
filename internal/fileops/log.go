// @anchors
//   code: LGOFL
//   ref: FLPSS

package fileops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// LogFile is where each write and edit leaves one line per file, refused ones too.
const LogFile = ".anchors/edits.jsonl"

// LogLine is one line of the log.
type LogLine struct {
	At         string  `json:"at"`
	Session    *string `json:"session"`
	Tool       string  `json:"tool"`
	Path       string  `json:"path"`
	Outcome    string  `json:"outcome"`
	Reason     string  `json:"reason,omitempty"`
	HashBefore string  `json:"hash_before,omitempty"`
	HashAfter  string  `json:"hash_after,omitempty"`
	Added      int     `json:"added"`
	Removed    int     `json:"removed"`
}

// Log appends the results of a call: the session is ANCHORS_SESSION, or null when unset.
func Log(root, tool string, rs []FileResult, now time.Time) error {
	var session *string
	if s := os.Getenv("ANCHORS_SESSION"); s != "" {
		session = &s
	}
	p := filepath.Join(root, filepath.FromSlash(LogFile))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, r := range rs {
		if err := enc.Encode(LogLine{At: now.UTC().Format(time.RFC3339), Session: session, Tool: tool, Path: r.Path, Outcome: r.Outcome, Reason: r.Reason,
			HashBefore: r.HashBefore, HashAfter: r.HashAfter, Added: r.Added, Removed: r.Removed}); err != nil {
			return err
		}
	}
	return nil
}
