// @anchors
//   code: GTING
//   ref: GTMTG

// Package gitmeta lê metadados do git de um arquivo — hoje, a data do último commit
// que o tocou. É a fonte de verdade para o carimbo de alteração (updated_at): mais
// confiável que uma data mantida à mão, que sempre desatualiza.
package gitmeta

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Today devolve a data do sistema (AAAA-MM-DD). Usada como desempate quando o arquivo
// tem alterações não-commitadas: a "última alteração" é hoje, não o último commit. Um
// gate de data legitimamente precisa saber que dia é — é da natureza dele.
func Today() string { return time.Now().Format("2006-01-02") }

// LastCommitDate devolve a data (AAAA-MM-DD) do ÚLTIMO commit que modificou `rel`
// (caminho relativo à raiz). Só a data — nunca a hora: um arquivo pode ser editado
// num horário e commitado em outro do MESMO dia, e isso é irrelevante; só a mudança
// de DIA importa. Devolve ok=false se não é repo git, o arquivo nunca foi commitado,
// ou o git não está disponível.
func LastCommitDate(root, rel string) (date string, ok bool) {
	cmd := exec.Command("git", "-C", root, "log", "-1", "--format=%ad", "--date=short", "--", rel)
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	d := strings.TrimSpace(string(out))
	if d == "" {
		return "", false // arquivo sem commit (novo/untracked)
	}
	return d, true
}

// AllCommitDates devolve, num só `git log`, a data (AAAA-MM-DD) do último commit que
// tocou CADA arquivo do repo — o carimbo de alteração de todos, sem 1 chamada git por
// arquivo. Percorre o log com --name-only e associa a data de cada commit ao primeiro
// aparecimento de cada arquivo (o mais recente, pois o log vem do mais novo ao antigo).
// Mapa vazio se não for repo git.
// AllCommitDatesUnder is AllCommitDates with each path relative to root, where root may be a
// folder inside the repository.
func AllCommitDatesUnder(root string) map[string]string {
	all := AllCommitDates(root)
	prefix := ""
	if p, err := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output(); err == nil {
		prefix = strings.TrimSpace(string(p))
	}
	if prefix == "" {
		return all
	}
	out := map[string]string{}
	for f, d := range all {
		if strings.HasPrefix(f, prefix) {
			out[strings.TrimPrefix(f, prefix)] = d
		}
	}
	return out
}

// AllCommitDates reads the dates once per HEAD: the answer only changes with a new commit,
// and the whole history's log cost seconds on every check of a project with a long history
// (4.7 s of a pre-commit, reported). The answer is kept in the repository's common git
// folder, so every worktree at the same HEAD reads it; a handful of HEADs are kept.
func AllCommitDates(root string) map[string]string {
	head, okHead := Commit(root, "HEAD")
	common, okCommon := CommonDir(root)
	// A shallow clone's history deepens under the same HEAD (`git fetch --unshallow`): its
	// answer is not kept.
	shallow, _ := exec.Command("git", "-C", root, "rev-parse", "--is-shallow-repository").Output()
	if !okHead || !okCommon || strings.TrimSpace(string(shallow)) == "true" {
		return allCommitDates(root)
	}
	top := ""
	if out, err := exec.Command("git", "-C", root, "rev-parse", "--show-toplevel").Output(); err == nil {
		top = strings.TrimSpace(string(out))
	}
	// `commit-dates-3`: the answers kept before each file walked its own history are not read again.
	dir := filepath.Join(common, "anchors", "commit-dates-3")
	file := filepath.Join(dir, head+".json")
	if b, err := os.ReadFile(file); err == nil {
		var dates map[string]string
		if json.Unmarshal(b, &dates) == nil {
			return dates
		}
	}
	dates := allCommitDates(top)
	if top == "" {
		return dates
	}
	if b, err := json.Marshal(dates); err == nil && os.MkdirAll(dir, 0o755) == nil {
		tmp := file + ".tmp"
		if os.WriteFile(tmp, b, 0o644) == nil {
			_ = os.Rename(tmp, file)
		}
		pruneCommitDates(dir, 8)
	}
	return dates
}

// pruneCommitDates keeps the newest `keep` answers of the folder.
func pruneCommitDates(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) <= keep {
		return
	}
	type aged struct {
		name string
		at   time.Time
	}
	var all []aged
	for _, e := range entries {
		if info, err := e.Info(); err == nil {
			all = append(all, aged{e.Name(), info.ModTime()})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at.After(all[j].at) })
	for _, a := range all[keep:] {
		_ = os.Remove(filepath.Join(dir, a.name))
	}
}

func allCommitDates(root string) map[string]string {
	commits, ok := readCommits(root)
	if !ok {
		return map[string]string{}
	}
	return datesByFile(commits)
}

// THE DAY EACH FILE LAST CHANGED, AS `git log -1 -- <file>` HAS IT, FOR EVERY FILE AT ONCE.
// One log of the whole history reads each commit, its parents and the files it changed; a
// merge's files are read against each parent apart. Then each file walks the history git's
// way for that one file: at a merge that kept the file as one parent had it, it follows that
// parent alone; a merge that matches no parent changed the file itself — a conflict resolved,
// a header dated in it. The first commit that changed it, in the log's order, gives its day.
//
// One log for the whole tree simplified by the TREE: a merge that kept develop's copy of a
// file, among other changes from production, still walked production's side, and the file
// took the day of production's commit — a day `git log -- <file>` does not give, that the
// `updated-at-atual` gate charged and that `anchors touch` rightly refused to write: only
// the date would have differed from HEAD (reported from a project). A merge-back that keeps
// the branch's tree is the case where every file follows the first parent.

// commitRow is one commit of the log: its day, its parents (indexes into the rows) and the
// files it changed — against its parent; for a merge, against each parent in order.
type commitRow struct {
	date    string
	parents []int
	files   []int   // a commit with at most one parent
	against [][]int // a merge: the files that differ from each parent
}

type commitLog struct {
	rows  []commitRow
	names []string // file index → path relative to the top
}

// readCommits reads the history from HEAD: one `git log` in date order (no parent before its
// children), and one `git diff-tree` for every merge against each of its parents.
func readCommits(root string) (commitLog, bool) {
	var lg commitLog
	ids := map[string]int{}
	file := map[string]int{}
	fileOf := func(p string) int {
		i, ok := file[p]
		if !ok {
			i = len(lg.names)
			file[p] = i
			lg.names = append(lg.names, p)
		}
		return i
	}
	out, err := exec.Command("git", "-C", root, "log", "--date-order", "--no-renames", "--format=C %H %ad %P", "--date=short", "--name-only").Output()
	if err != nil {
		return lg, false
	}
	type parsed struct {
		hash    string
		parents []string
	}
	var pending []parsed
	cur := -1
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "C ") {
			f := strings.Fields(line[2:])
			if len(f) < 2 {
				cur = -1
				continue
			}
			cur = len(lg.rows)
			ids[f[0]] = cur
			lg.rows = append(lg.rows, commitRow{date: f[1]})
			pending = append(pending, parsed{f[0], f[2:]})
			continue
		}
		p := strings.TrimSpace(line)
		if p == "" || cur < 0 || len(pending[cur].parents) > 1 {
			continue // a merge's names, if the log printed any, are read against each parent below
		}
		lg.rows[cur].files = append(lg.rows[cur].files, fileOf(p))
	}
	var pairs strings.Builder
	for i, pr := range pending {
		for _, h := range pr.parents {
			if j, ok := ids[h]; ok {
				lg.rows[i].parents = append(lg.rows[i].parents, j)
			} else {
				lg.rows[i].parents = append(lg.rows[i].parents, -1) // beyond a shallow clone's edge
			}
		}
		if len(pr.parents) > 1 {
			lg.rows[i].against = make([][]int, len(pr.parents))
			for k, h := range pr.parents {
				// A marker line is echoed by diff-tree as it is: an empty diff prints nothing else.
				fmt.Fprintf(&pairs, "@ %d %d\n%s %s\n", i, k, h, pr.hash)
			}
		}
	}
	if pairs.Len() == 0 {
		return lg, true
	}
	cmd := exec.Command("git", "-C", root, "diff-tree", "--stdin", "-r", "--no-renames", "--name-only")
	cmd.Stdin = strings.NewReader(pairs.String())
	dt, err := cmd.Output()
	if err != nil {
		return lg, false
	}
	row, k, header := -1, -1, false
	for _, line := range strings.Split(string(dt), "\n") {
		if strings.HasPrefix(line, "@ ") {
			f := strings.Fields(line[2:])
			row, k, header = -1, -1, true
			if len(f) == 2 {
				row, _ = strconv.Atoi(f[0])
				k, _ = strconv.Atoi(f[1])
			}
			continue
		}
		if header { // the first line after a marker names the pair's first tree
			header = false
			continue
		}
		p := strings.TrimSpace(line)
		if p == "" || row < 0 || row >= len(lg.rows) || k < 0 || k >= len(lg.rows[row].against) {
			continue
		}
		lg.rows[row].against[k] = append(lg.rows[row].against[k], fileOf(p))
	}
	return lg, true
}

// datesByFile walks the history once, every file at a time: `live[c]` holds the files whose
// own history reaches commit c without having met a change. The rows are in date order, no
// parent before its children, so a commit's set is whole when it is read.
func datesByFile(lg commitLog) map[string]string {
	n := len(lg.names)
	dates := map[string]string{}
	if len(lg.rows) == 0 || n == 0 {
		return dates
	}
	words := (n + 63) / 64
	set := func(b []uint64, i int) { b[i/64] |= 1 << (uint(i) % 64) }
	has := func(b []uint64, i int) bool { return b[i/64]&(1<<(uint(i)%64)) != 0 }
	live := make([][]uint64, len(lg.rows))
	all := make([]uint64, words)
	for i := 0; i < n; i++ {
		set(all, i)
	}
	live[0] = all
	found := func(b []uint64, row int) {
		for w, v := range b {
			for v != 0 {
				bit := v & -v
				i := w*64 + bits.TrailingZeros64(v)
				if _, seen := dates[lg.names[i]]; !seen {
					dates[lg.names[i]] = lg.rows[row].date
				}
				v ^= bit
			}
		}
	}
	give := func(p int, b []uint64) {
		if p < 0 || p >= len(live) {
			return
		}
		if live[p] == nil {
			live[p] = make([]uint64, words)
		}
		for w, v := range b {
			live[p][w] |= v
		}
	}
	for c, r := range lg.rows {
		l := live[c]
		live[c] = nil
		if l == nil {
			continue
		}
		if r.against == nil { // a commit with one parent, or none
			changed := make([]uint64, words)
			for _, f := range r.files {
				if has(l, f) {
					set(changed, f)
				}
			}
			found(changed, c)
			for w := range l {
				l[w] &^= changed[w]
			}
			for _, p := range r.parents {
				give(p, l)
			}
			continue
		}
		// A merge: each file follows the first parent it is the same as, and only it.
		for k, p := range r.parents {
			differs := make([]uint64, words)
			for _, f := range r.against[k] {
				set(differs, f)
			}
			same := make([]uint64, words)
			for w := range l {
				same[w] = l[w] &^ differs[w]
				l[w] &^= same[w]
			}
			give(p, same)
		}
		found(l, c) // the same as no parent: the merge changed it
	}
	return dates
}

// HasUncommittedChanges diz se `rel` tem alterações não-commitadas no working tree.
// Útil para não reclamar de um arquivo em edição ativa (a "última alteração" é hoje,
// não o último commit).
//
// ATENÇÃO ao `false`: ele significa "sem alteração pendente" E TAMBÉM "não deu para
// perguntar" (sem git, sem repo). Quem toma DECISÃO a partir disso deve usar
// `UncommittedChanges`, que separa os dois — confundi-los faz o Anchors afirmar sobre
// um estado que ele não conseguiu ler.
func HasUncommittedChanges(root, rel string) bool {
	mudou, _ := UncommittedChanges(root, rel)
	return mudou
}

// UncommittedChanges é o `HasUncommittedChanges` que não esconde a ignorância: o
// segundo retorno diz se a pergunta pôde ser FEITA. Sem ele, "o arquivo está limpo" e
// "não há repositório para consultar" chegam ao chamador como o mesmo `false`, e a
// diferença entre os dois é justamente o que decide se há um veredito a dar.
func UncommittedChanges(root, rel string) (mudou, sabido bool) {
	cmd := exec.Command("git", "-C", root, "status", "--porcelain", "--", rel)
	out, err := cmd.Output()
	if err != nil {
		return false, false
	}
	return strings.TrimSpace(string(out)) != "", true
}

// StagedChanges is UncommittedChanges over the INDEX: whether the commit being made
// changes the file — staged against HEAD, or added. An unstaged edit does not count: it is
// not in the commit. known=false outside git.
func StagedChanges(root, rel string) (changed, known bool) {
	out, err := exec.Command("git", "-C", root, "diff", "--cached", "--name-only", "--", rel).Output()
	if err != nil {
		return false, false
	}
	return strings.TrimSpace(string(out)) != "", true
}

// StagedChangesOnce is StagedChanges for a whole run: one `git diff --cached` lists every
// staged file, and each question is answered from the list. Asked a file at a time, the commit
// hook ran one git process per target — 853 of them for a project's commit of 8 files.
func StagedChangesOnce() func(root, rel string) (changed, known bool) {
	var mu sync.Mutex
	lists := map[string]map[string]bool{}
	return func(root, rel string) (bool, bool) {
		mu.Lock()
		defer mu.Unlock()
		staged, ok := lists[root]
		if !ok {
			out, err := exec.Command("git", "-C", root, "diff", "--cached", "--name-only", "--relative", "-z").Output()
			if err != nil {
				lists[root] = nil
				return false, false
			}
			staged = map[string]bool{}
			for _, f := range strings.Split(string(out), "\x00") {
				if f != "" {
					staged[f] = true
				}
			}
			lists[root] = staged
		}
		if staged == nil {
			return false, false
		}
		return staged[filepath.ToSlash(rel)], true
	}
}

// UnstagedChangesOnce says, for a whole run, whether a file has changes the index does not:
// one `git diff` (the tree against the index) lists them. In the commit hook the gates judge
// the staged version, while a test run measured the tree: a file changed in both disagrees.
func UnstagedChangesOnce() func(root, rel string) (changed, known bool) {
	var mu sync.Mutex
	lists := map[string]map[string]bool{}
	return func(root, rel string) (bool, bool) {
		mu.Lock()
		defer mu.Unlock()
		changed, ok := lists[root]
		if !ok {
			out, err := exec.Command("git", "-C", root, "diff", "--name-only", "--relative", "-z").Output()
			if err != nil {
				lists[root] = nil
				return false, false
			}
			changed = map[string]bool{}
			for _, f := range strings.Split(string(out), "\x00") {
				if f != "" {
					changed[f] = true
				}
			}
			lists[root] = changed
		}
		if changed == nil {
			return false, false
		}
		return changed[filepath.ToSlash(rel)], true
	}
}

// Head devolve o hash curto do HEAD e o assunto do commit. Serve para carimbar um
// relatório com a versão do código que ele descreve: sem isso, uma leitura salva
// não diz sobre QUE código ela fala, e envelhece sem avisar.
//
// ok=false quando não é repo git, o git não está disponível, ou o repo ainda não
// tem commit nenhum.
func Head(root string) (short, subject string, ok bool) {
	out, err := exec.Command("git", "-C", root, "log", "-1", "--format=%h%x00%s").Output()
	if err != nil {
		return "", "", false
	}
	partes := strings.SplitN(strings.TrimRight(string(out), "\n"), "\x00", 2)
	if len(partes) != 2 || partes[0] == "" {
		return "", "", false
	}
	return partes[0], partes[1], true
}

// DirtyCount conta os arquivos com alteração não-commitada na árvore inteira.
// Um relatório rodado sobre árvore suja descreve um estado que não está em commit
// nenhum — quem relê precisa saber que não vai reencontrá-lo pelo hash.
//
// Devolve -1 quando não deu para contar (sem git, sem repo). NÃO é 0: zero afirma
// "árvore limpa", e carimbar um relatório com essa afirmação sem tê-la verificado é
// exatamente o silêncio que tranquiliza — o pior tipo.
func DirtyCount(root string) int {
	out, err := exec.Command("git", "-C", root, "status", "--porcelain").Output()
	if err != nil {
		return -1
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return 0
	}
	return len(strings.Split(s, "\n"))
}

// AtHead returns a file's content as the last commit has it. ok=false when there is no
// repository, no commit, or the file is not in HEAD (a new file): there is no earlier
// version to compare with.
func AtHead(root, rel string) (content string, ok bool) {
	out, err := exec.Command("git", "-C", root, "show", "HEAD:./"+rel).Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// CommitAt is the commit a run at that moment measured: the last commit of HEAD made at or
// before it. ok=false outside git, or when no commit is that old.
func CommitAt(root string, at time.Time) (sha string, ok bool) {
	out, err := exec.Command("git", "-C", root, "rev-list", "-1", "--before="+at.Format(time.RFC3339), "HEAD").Output()
	sha = strings.TrimSpace(string(out))
	return sha, err == nil && sha != ""
}

// Commit is the commit a reference names (a hash, a tag, a branch), in full; ok=false when it
// names none.
func Commit(root, ref string) (sha string, ok bool) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", ref+"^{commit}").Output()
	sha = strings.TrimSpace(string(out))
	return sha, err == nil && sha != ""
}

// CommitTime is when a commit was made; ok=false when git cannot say.
func CommitTime(root, sha string) (time.Time, bool) {
	out, err := exec.Command("git", "-C", root, "show", "-s", "--format=%cI", sha).Output()
	if err != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
	return t, err == nil
}

// AtCommit returns a file's content as a commit has it; ok=false when the file is not in it.
func AtCommit(root, sha, rel string) (content []byte, ok bool) {
	out, err := exec.Command("git", "-C", root, "show", sha+":./"+rel).Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

// CommitReader reads many files as one commit has them through a single `git cat-file
// --batch`: a check over a large change reads the base of every changed file, and a `git show`
// for each one cost a process per file.
type CommitReader struct {
	root, sha string
	cmd       *exec.Cmd
	in        io.WriteCloser
	out       *bufio.Reader
	broken    bool
}

// NewCommitReader is a reader of the commit sha; the process starts on the first read.
func NewCommitReader(root, sha string) *CommitReader { return &CommitReader{root: root, sha: sha} }

// Read is the file's content at the commit, as AtCommit; ok=false when the commit has no such
// file. A reader whose process failed falls back to AtCommit.
func (r *CommitReader) Read(rel string) (content []byte, ok bool) {
	if r.broken || strings.ContainsAny(rel, "\n\r") {
		return AtCommit(r.root, r.sha, rel)
	}
	if r.cmd == nil && !r.start() {
		return AtCommit(r.root, r.sha, rel)
	}
	if _, err := io.WriteString(r.in, r.sha+":./"+rel+"\n"); err != nil {
		r.fail()
		return AtCommit(r.root, r.sha, rel)
	}
	header, err := r.out.ReadString('\n')
	if err != nil {
		r.fail()
		return AtCommit(r.root, r.sha, rel)
	}
	fields := strings.Fields(header)
	if len(fields) != 3 || fields[1] != "blob" {
		return nil, false // "<name> missing", or not a file
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		r.fail()
		return AtCommit(r.root, r.sha, rel)
	}
	buf := make([]byte, size+1) // the content and its closing newline
	if _, err := io.ReadFull(r.out, buf); err != nil {
		r.fail()
		return AtCommit(r.root, r.sha, rel)
	}
	return buf[:size], true
}

func (r *CommitReader) start() bool {
	cmd := exec.Command("git", "-C", r.root, "cat-file", "--batch")
	in, err := cmd.StdinPipe()
	if err != nil {
		r.broken = true
		return false
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		r.broken = true
		return false
	}
	if err := cmd.Start(); err != nil {
		r.broken = true
		return false
	}
	r.cmd, r.in, r.out = cmd, in, bufio.NewReader(out)
	return true
}

func (r *CommitReader) fail() {
	r.broken = true
	r.Close()
}

// Close ends the reader's process.
func (r *CommitReader) Close() {
	if r.cmd == nil {
		return
	}
	_ = r.in.Close()
	_ = r.cmd.Wait()
	r.cmd = nil
}

// ProjectFiles are the project's files as git sees them — tracked, and new ones it does not
// ignore —, by their path relative to the root; known=false outside git.
func ProjectFiles(root string) (files []string, known bool) {
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, false
	}
	seen := map[string]bool{}
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" && !seen[f] {
			seen[f] = true
			files = append(files, f)
		}
	}
	return files, true
}

// DirtyFiles are, in one `git status`, the files with uncommitted changes — modified,
// staged, added or untracked —, by their path relative to the root; known=false outside
// git. It answers for a whole run what UncommittedChanges answers for one file, without a
// git process per file (thousands in a large repository).
func DirtyFiles(root string) (dirty map[string]bool, known bool) {
	out, err := exec.Command("git", "-C", root, "status", "--porcelain", "-z", "--untracked-files=all").Output()
	if err != nil {
		return nil, false
	}
	prefix := ""
	if p, err := exec.Command("git", "-C", root, "rev-parse", "--show-prefix").Output(); err == nil {
		prefix = strings.TrimSpace(string(p))
	}
	dirty = map[string]bool{}
	entries := strings.Split(string(out), "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		status, path := e[:2], e[3:]
		if status[0] == 'R' || status[0] == 'C' {
			i++ // a rename or a copy carries its origin in the next entry
		}
		if prefix != "" {
			if !strings.HasPrefix(path, prefix) {
				continue
			}
			path = strings.TrimPrefix(path, prefix)
		}
		dirty[path] = true
	}
	return dirty, true
}

// Worktrees are the folders of every worktree of the repository root belongs to, each at the
// same place inside it as root is in its own: agents working in parallel run in worktrees of
// their own, and what they do there is the project's too (reported from a project). Without git, or
// outside a repository, it is root alone.
func Worktrees(root string) []string {
	top, err := exec.Command("git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return []string{root}
	}
	rel, err := filepath.Rel(strings.TrimSpace(string(top)), root)
	if err != nil {
		rel = "."
	}
	if r, err := filepath.EvalSymlinks(root); err == nil {
		if t, err := filepath.EvalSymlinks(strings.TrimSpace(string(top))); err == nil {
			if x, err := filepath.Rel(t, r); err == nil {
				rel = x
			}
		}
	}
	out, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return []string{root}
	}
	var dirs []string
	for _, line := range strings.Split(string(out), "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			dirs = append(dirs, filepath.Join(filepath.FromSlash(p), rel))
		}
	}
	if len(dirs) == 0 {
		return []string{root}
	}
	return dirs
}

// CommonDir is the folder git shares between every worktree of the repository root belongs
// to — the main `.git` —, absolute; false outside a repository, or with no git.
func CommonDir(root string) (string, bool) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--git-common-dir").Output()
	if err != nil {
		return "", false
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return "", false
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir, true
}

// HooksDir is the folder git runs the repository's hooks from — `core.hooksPath` when set,
// the common `.git/hooks` otherwise —, absolute; false outside a repository, or with no git.
func HooksDir(root string) (string, bool) {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--git-path", "hooks").Output()
	if err != nil {
		return "", false
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return "", false
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir, true
}

// Renames are the files git reads as moved since HEAD — staged or in the tree —, from their
// old path to their new one, both relative to root; nil outside git, before the first commit,
// or with nothing moved. git decides a move by content, as `git mv` and `git status` say it.
func Renames(root string) map[string]string {
	out, err := exec.Command("git", "-C", root, "diff", "HEAD", "--relative", "-M", "--name-status", "-z").Output()
	if err != nil {
		return nil // @resilient: no git, or no HEAD yet: nothing was moved since a commit
	}
	var moves map[string]string
	entries := strings.Split(string(out), "\x00")
	for i := 0; i+2 < len(entries); i++ {
		if !strings.HasPrefix(entries[i], "R") {
			continue
		}
		if moves == nil {
			moves = map[string]string{}
		}
		moves[entries[i+1]] = entries[i+2]
		i += 2
	}
	return moves
}

// pastPaths caches PastPaths per root and HEAD: the history read once serves every file a
// run confronts.
var pastPaths sync.Map // root + "\x00" + HEAD → map[string][]string

// PastPaths are, for each path a file has now, the paths it had before — every rename git
// reads in the history of HEAD, followed back to the first, and the moves since HEAD —,
// relative to root and newest first. Nil outside git or with no rename.
func PastPaths(root string) map[string][]string {
	head, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return nil // @resilient: no git, or no commit yet: no history to follow
	}
	key := root + "\x00" + strings.TrimSpace(string(head))
	if v, ok := pastPaths.Load(key); ok {
		return v.(map[string][]string)
	}
	prev := map[string]string{} // new path → the path it had just before
	if out, err := exec.Command("git", "-C", root, "log", "-M", "--diff-filter=R", "--name-status", "--format=", "-z", "--relative", "HEAD").Output(); err == nil {
		// Newest first: a path renamed twice keeps the latest move into it.
		entries := strings.Split(string(out), "\x00")
		for i := 0; i+2 < len(entries); i++ {
			e := strings.TrimLeft(entries[i], "\n")
			if !strings.HasPrefix(e, "R") {
				continue
			}
			if _, seen := prev[entries[i+2]]; !seen {
				prev[entries[i+2]] = entries[i+1]
			}
			i += 2
		}
	}
	for from, to := range Renames(root) {
		prev[to] = from
	}
	var out map[string][]string
	for now := range prev {
		var chain []string
		seen := map[string]bool{now: true}
		for p, ok := prev[now]; ok && !seen[p]; p, ok = prev[p] {
			seen[p] = true
			chain = append(chain, p)
		}
		if len(chain) > 0 {
			if out == nil {
				out = map[string][]string{}
			}
			out[now] = chain
		}
	}
	pastPaths.Store(key, out)
	return out
}
