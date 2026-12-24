// @anchors
//   code: DFFIF
//   ref: FLPSS

package fileops

import (
	"fmt"
	"strconv"
	"strings"
)

// Diff is the unified diff of a into b, with ctx lines of context around each hunk. The
// common head and tail are set aside first: an edit changes a few lines of a long file.
func Diff(a, b string, ctx int) string {
	if a == b {
		return ""
	}
	x, y := lines(a), lines(b)
	head := 0
	for head < len(x) && head < len(y) && x[head] == y[head] {
		head++
	}
	tail := 0
	for tail < len(x)-head && tail < len(y)-head && x[len(x)-1-tail] == y[len(y)-1-tail] {
		tail++
	}
	mx, my := x[head:len(x)-tail], y[head:len(y)-tail]
	type op struct {
		kind byte // ' ', '-', '+'
		a, b int  // 0-based line in x / y
	}
	var ops []op
	for i := 0; i < head; i++ {
		ops = append(ops, op{' ', i, i})
	}
	if len(mx)*len(my) > 4_000_000 { // too big for the table: one replacement
		for i := range mx {
			ops = append(ops, op{'-', head + i, -1})
		}
		for j := range my {
			ops = append(ops, op{'+', -1, head + j})
		}
	} else {
		// longest common subsequence, from the end
		n, m := len(mx), len(my)
		t := make([][]int32, n+1)
		for i := range t {
			t[i] = make([]int32, m+1)
		}
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				if mx[i] == my[j] {
					t[i][j] = t[i+1][j+1] + 1
				} else {
					t[i][j] = max(t[i+1][j], t[i][j+1])
				}
			}
		}
		i, j := 0, 0
		for i < n || j < m {
			switch {
			case i < n && j < m && mx[i] == my[j]:
				ops = append(ops, op{' ', head + i, head + j})
				i, j = i+1, j+1
			case i < n && (j == m || t[i+1][j] >= t[i][j+1]): // a removal before an addition
				ops = append(ops, op{'-', head + i, -1})
				i++
			default:
				ops = append(ops, op{'+', -1, head + j})
				j++
			}
		}
	}
	for k := 0; k < tail; k++ {
		ops = append(ops, op{' ', len(x) - tail + k, len(y) - tail + k})
	}
	// group the changes into hunks with their context
	var sb strings.Builder
	for k := 0; k < len(ops); {
		if ops[k].kind == ' ' {
			k++
			continue
		}
		start := max(0, k-ctx)
		end := k
		for end < len(ops) {
			if ops[end].kind != ' ' {
				end++
				continue
			}
			run := end
			for run < len(ops) && ops[run].kind == ' ' {
				run++
			}
			if run == len(ops) || run-end > 2*ctx {
				end = min(len(ops), end+ctx)
				break
			}
			end = run
		}
		aStart, bStart, aLen, bLen := -1, -1, 0, 0
		var body strings.Builder
		for _, o := range ops[start:end] {
			switch o.kind {
			case ' ':
				if aStart < 0 {
					aStart = o.a
				}
				if bStart < 0 {
					bStart = o.b
				}
				aLen++
				bLen++
				body.WriteString(" " + x[o.a] + "\n")
			case '-':
				if aStart < 0 {
					aStart = o.a
				}
				aLen++
				body.WriteString("-" + x[o.a] + "\n")
			case '+':
				if bStart < 0 {
					bStart = o.b
				}
				bLen++
				body.WriteString("+" + y[o.b] + "\n")
			}
		}
		fmt.Fprintf(&sb, "@@ -%s +%s @@\n%s", span(aStart, aLen), span(bStart, bLen), body.String())
		k = end
	}
	return sb.String()
}

func span(start, n int) string {
	if start < 0 {
		start = 0
	} else {
		start++
	}
	if n == 1 {
		return strconv.Itoa(start)
	}
	return fmt.Sprintf("%d,%d", start, n)
}

// countDiff is the lines a diff adds and removes.
func countDiff(d string) (added, removed int) {
	for l := range strings.SplitSeq(d, "\n") {
		switch {
		case strings.HasPrefix(l, "@@"):
		case strings.HasPrefix(l, "+"):
			added++
		case strings.HasPrefix(l, "-"):
			removed++
		}
	}
	return
}

// touched is the lines of the new content each hunk covers, numbered: what the agent reads to
// see its edit landed, instead of reading the file again.
func touched(content, d string) string {
	ls := lines(content)
	var sb strings.Builder
	for l := range strings.SplitSeq(d, "\n") {
		if !strings.HasPrefix(l, "@@") {
			continue
		}
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		a, b, _ := strings.Cut(strings.TrimPrefix(f[2], "+"), ",")
		from, _ := strconv.Atoi(a)
		n := 1
		if b != "" {
			n, _ = strconv.Atoi(b)
		}
		if n == 0 {
			continue
		}
		for i := max(from, 1); i < from+n && i <= len(ls); i++ {
			fmt.Fprintf(&sb, "%d\t%s\n", i, ls[i-1])
		}
		sb.WriteString("…\n")
	}
	return strings.TrimSuffix(sb.String(), "…\n")
}
