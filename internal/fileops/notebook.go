// @anchors
//   code: NTBKC
//   ref: FLPSS

package fileops

import (
	"encoding/json"
	"fmt"
	"strings"
)

// notebookText is a Jupyter notebook's cells, each headed by its number and kind, with its
// source and its text outputs.
func notebookText(b []byte) (string, error) {
	var nb struct {
		Cells []struct {
			Type    string          `json:"cell_type"`
			Source  json.RawMessage `json:"source"`
			Outputs []struct {
				Text json.RawMessage `json:"text"`
			} `json:"outputs"`
		} `json:"cells"`
	}
	if err := json.Unmarshal(b, &nb); err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, c := range nb.Cells {
		fmt.Fprintf(&sb, "# cell %d (%s)\n%s\n", i+1, c.Type, strings.TrimRight(joined(c.Source), "\n"))
		for _, o := range c.Outputs {
			if t := joined(o.Text); t != "" {
				fmt.Fprintf(&sb, "# output\n%s\n", strings.TrimRight(t, "\n"))
			}
		}
	}
	return sb.String(), nil
}

// joined is a notebook text field, a string or a list of strings.
func joined(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var l []string
	if json.Unmarshal(raw, &l) == nil {
		return strings.Join(l, "")
	}
	return ""
}
