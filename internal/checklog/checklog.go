// @anchors
//   code: CHINB
//   ref: CHLGC

// Package checklog espelha a saída do `anchors check` num arquivo, para que ela
// possa ser RELIDA sem re-executar.
//
// O `check --all` custa minutos. Sem o espelho, toda pergunta sobre o resultado
// ("o que reprovou?", "quais gates passaram?") obriga a rodar tudo de novo só
// para reler o que já havia saído na tela — e a tela, num terminal com scroll
// limitado ou numa sessão de agente, some.
//
// O arquivo é separado por ESCOPO. O `--all` é a foto completa e cara; o
// `--changed` roda a cada commit sobre um ou dois arquivos. Num arquivo só, o
// pre-commit apagaria a foto completa no commit seguinte, que é justamente
// quando ela seria mais útil.
//
// O cabeçalho carrega o instante, o HEAD e o estado da árvore. Sem isso o
// arquivo mente por omissão: uma leitura de ontem parece a de agora, e a
// diferença entre "o gate passou" e "o gate passava antes daquela mudança" é
// exatamente o que se quer saber.
package checklog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Dir é a pasta de estado, a mesma do daemon (efêmero, não versionável).
const Dir = ".anchors"

// ScopeName devolve o arquivo onde a saída deste escopo é espelhada.
func ScopeName(all bool) string {
	if all {
		return "check-all.txt"
	}
	return "check-changed.txt"
}

// Mirror duplica tudo que for escrito para o stdout no arquivo.
type Mirror struct {
	arq      *os.File
	original *os.File
	pipeR    *os.File
	pipeW    *os.File
	pronto   chan struct{}
	// tail is written to the file alone, after everything the command printed: the full
	// listing a short screen left out.
	tail   string
	closed bool
}

// Keep sets what the file gets after the command's output, and the screen does not: the full
// listing when the screen showed the short one. Safe with nil.
func (e *Mirror) Keep(tail string) {
	if e != nil {
		e.tail = tail
	}
}

// Open começa a espelhar o stdout no arquivo do escopo. O `cabecalho` é escrito
// antes de qualquer saída do comando.
//
// Falha ao abrir o arquivo NÃO é erro do check: o espelho é conveniência, e
// impedir a varredura porque o disco está cheio seria trocar o essencial pelo
// acessório. Devolve nil e o check segue escrevendo só na tela.
func Open(root string, all bool, cabecalho string) *Mirror {
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil
	}
	arq, err := os.Create(filepath.Join(dir, ScopeName(all)))
	if err != nil {
		return nil
	}
	if _, err := io.WriteString(arq, cabecalho); err != nil {
		arq.Close()
		return nil
	}

	r, w, err := os.Pipe()
	if err != nil {
		arq.Close()
		return nil
	}
	e := &Mirror{arq: arq, original: os.Stdout, pipeR: r, pipeW: w, pronto: make(chan struct{})}
	os.Stdout = w

	// A cópia roda em goroutine: o pipe tem buffer finito, e sem alguém drenando
	// do outro lado uma saída longa (o `--all` passa de 60KB) travaria o próprio
	// comando que a produz.
	go func() {
		defer close(e.pronto)
		io.Copy(io.MultiWriter(e.original, arq), r)
	}()
	return e
}

// Close devolve o stdout ao lugar e espera a cópia terminar. Seguro com nil,
// para que o chamador possa usar `defer` sem checar.
func (e *Mirror) Close() {
	if e == nil {
		return
	}
	if e.closed {
		return
	}
	e.closed = true
	os.Stdout = e.original
	e.pipeW.Close()
	<-e.pronto
	e.pipeR.Close()
	if e.tail != "" {
		_, _ = io.WriteString(e.arq, e.tail)
	}
	e.arq.Close()
}

// Path é o arquivo escrito, para o comando poder dizer onde ficou.
func (e *Mirror) Path() string {
	if e == nil {
		return ""
	}
	return e.arq.Name()
}

// Header monta as linhas de contexto do topo do arquivo: quando rodou, sobre
// qual commit, com quantas mudanças pendentes e com que argumentos.
//
// O estado da árvore importa tanto quanto o commit: um check rodado com 40
// arquivos modificados descreve algo que não está em lugar nenhum do histórico,
// e quem relê precisa saber disso.
func Header(comando, head, assunto string, sujos int, quando time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", comando)
	fmt.Fprintf(&b, "# when: %s\n", quando.Format("2006-01-02 15:04:05 -0700"))
	if head != "" {
		fmt.Fprintf(&b, "# HEAD:   %s %s\n", head, assunto)
	}
	switch {
	case sujos < 0:
		// `sujos` negativo é "não deu para contar" (sem git/sem repo), NÃO "limpa".
		// Um relatório que afirma limpeza sem ter conseguido olhar carimba uma foto que
		// nunca existiu — e quem relê não tem como saber disso.
		b.WriteString("# tree: unknown (no git repository — could not check)\n")
	case sujos == 1:
		b.WriteString("# tree: 1 modified file (uncommitted)\n")
	case sujos > 1:
		fmt.Fprintf(&b, "# tree: %d modified file(s) (uncommitted)\n", sujos)
	default:
		b.WriteString("# tree: clean\n")
	}
	b.WriteString("#\n")
	b.WriteString("# Mirror of the check output — reread from here instead of re-running.\n")
	b.WriteString("# If HEAD or the tree changed since `when`, this snapshot has aged.\n\n")
	return b.String()
}

// LastName is the file the result of the last check of this scope is kept in, as JSON: read by
// a tool that shows a project's gates without running them again (reported from a project: a
// dashboard ran the whole check, minutes of linters, to show what the last run had already said).
func LastName(all bool) string {
	if all {
		return "check-last-all.json"
	}
	return "check-last-changed.json"
}

// LastPath is where the last result of the scope lives.
func LastPath(root string, all bool) string {
	return filepath.Join(root, Dir, LastName(all))
}

// WriteLast keeps the result of the check as the last one of its scope, whole or not at all: it
// is written beside the file and moved over it, so a reader never sees half of it. A failure to
// write is not the check's: the result was already on the screen.
func WriteLast(root string, all bool, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, Dir), 0o755); err != nil {
		return err
	}
	tmp := LastPath(root, all) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, LastPath(root, all))
}

// ReadLast is the last result of the scope as it was written; os.ErrNotExist when no check of
// the scope wrote one.
func ReadLast(root string, all bool) ([]byte, error) {
	return os.ReadFile(LastPath(root, all))
}
