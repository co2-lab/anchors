// @anchors
//   code: QUINQ
//   ref: TSQUT

// Package queue é a fila de tarefas do Anchors: o mecanismo que desacopla "algo
// mudou" de "alguém trabalha nisso". O watcher ENFILEIRA (Enqueue) quando classifica
// uma mudança; um worker PUXA (Claim) o próximo item, executa um passo, e marca DONE.
//
// A fila é materializada em .anchors/tasks/ — arquivos YAML inspecionáveis, um por
// task. O claim é ATÔMICO via rename (atômico no POSIX), então dois workers em
// terminais diferentes nunca pegam a mesma task. Isso é o que permite paralelismo
// manual em QUALQUER cliente de IA (dois terminais, dois `anchors next`), sem
// depender de subagente em background.
package queue

import (
	"errors"
	"fmt"
	"github.com/co2-lab/anchors/internal/runs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/co2-lab/anchors/internal/i18n"
)

// Dir é a subpasta (sob .anchors/) onde as tasks VIVAS vivem (pending + claimed).
// DoneDir é para onde vão as concluídas — o histórico, fora da fila de trabalho.
const (
	Dir     = ".anchors/tasks"
	DoneDir = ".anchors/done"
)

// State é o ciclo de vida de uma task. Refletido no NOME do arquivo (não só no
// conteúdo) para que o claim seja um rename atômico e a listagem seja barata.
type State string

const (
	Pending State = "pending" // enfileirada, ninguém pegou
	Claimed State = "claimed" // um worker reivindicou; está trabalhando
	Done    State = "done"    // concluída
)

// Task é uma unidade de trabalho: uma mudança que pede um passo do ciclo de vida.
// KindJudgment is the kind of a task the check enqueues for a judgment gate: one task per
// gate and target, told apart by its ID.
const KindJudgment = "judgment"

type Task struct {
	ID string `yaml:"id"` // estável: <seq>-<kind>-<slug>

	// O fato observado.
	Changed string `yaml:"changed"` // arquivo (relativo) que mudou
	Kind    string `yaml:"kind"`    // kind do arquivo (spec|feature|code|test|plan|...)
	Origin  string `yaml:"origin"`  // "watch" | "manual" — quem enfileirou

	// A SUGESTÃO (não ordem): o watcher deriva o próximo passo do kind/estrutura,
	// mas o worker (a IA) tem autonomia para divergir. Ver o playbook.
	// SuggestedNext é o VERBO da próxima etapa, e ele tem de ser um artefato que o
	// `anchors work` aceita — senão quem puxa a task não consegue compor o prompt.
	//
	// Medido num E2E real: a fila emitia `specify`/`implement`/`verify`, que o `work`
	// recusa ("artefato desconhecido"). O orquestrador teve de traduzir os três verbos
	// por conta própria, todas as vezes — o único ponto onde o ciclo não se auto-roteia.
	// Dois vocabulários para a mesma coisa, no mesmo binário.
	SuggestedNext string `yaml:"suggested_next"` // ex: "spec", "code", "test", "review"
	Reason        string `yaml:"reason"`         // por que este é o próximo passo

	State     State  `yaml:"state"`
	CreatedAt string `yaml:"created_at"`           // RFC3339; carimbado por quem enfileira
	ClaimedBy string `yaml:"claimed_by,omitempty"` // identificador do worker
	// ClaimedAt é QUANDO a task foi reivindicada. É o que permite ao `reclaim` respeitar
	// quem está trabalhando: o worker do Anchors não é um processo observável (o `anchors
	// next` morre ao imprimir a task; quem trabalha depois é o agente), então a única
	// evidência disponível é há quanto tempo alguém a pegou.
	ClaimedAt string `yaml:"claimed_at,omitempty"`
}

// ArtefatosDeTrabalho são os verbos que o `anchors work` sabe compor. A fila só pode
// sugerir um destes: quem puxa a task usa o verbo para montar o prompt, e um verbo que o
// `work` recusa deixa o ciclo sem roteamento — quem estiver executando tem de adivinhar a
// tradução, todas as vezes.
//
// A lista vive AQUI, e não só no comando, porque é aqui que ela é honrada: `work` valida
// contra ela e um teste confronta as duas pontas. Já divergiram em silêncio uma vez.
var ArtefatosDeTrabalho = []string{
	"spec", "code", "feature", "test", "review", "review-plan", "review-plan-draft",
}

// ValidWorkArtifact diz se o verbo é composível pelo `anchors work`.
func ValidWorkArtifact(v string) bool {
	for _, a := range ArtefatosDeTrabalho {
		if a == v {
			return true
		}
	}
	return false
}

// SuggestNext mapeia o kind de um arquivo que mudou para o próximo passo do ciclo de
// vida. É uma SUGESTÃO determinística (spec→implementar, feature→testar, …); a IA
// pode divergir. Deriva só do kind — a estrutura fina (via impact) fica com o worker.
func SuggestNext(kind string) (next, reason string) {
	switch kind {
	case "plan-draft":
		// Um plano em REVISÃO (`plans/review/`) ainda não é roteiro de ninguém: vai para o
		// revisor, não para o executor.
		//
		// O ESTADO É A PASTA — a mesma mecânica das issues (`todo/doing/done`) e da fila
		// (`pending__`/`claimed__`): mover é mudar de estado, e o estado é visível sem
		// abrir o arquivo.
		//
		// Por que o estado precisa existir: o watcher vê "um arquivo mudou" e nada mais.
		// Sem separar os dois, ele não distingue "o plano nasceu" de "o plano foi editado
		// durante a execução" — e marcar um item como feito dispararia review de novo a
		// cada vez, até o passo virar ruído e alguém desligá-lo.
		//
		// Promover (mover de `plans/review/` para `plans/`) é o gesto que diz "revisei e
		// aprovo". Um gesto, não um campo a manter.
		return "review-plan-draft", "a DRAFT plan changed — REVIEW IT before promoting it " +
			"(`anchors work review-plan-draft --for <plan>`): an item whose EXISTENCE depends on " +
			"an undecided question makes whoever executes decide alone or stall the flow. Once approved, " +
			"rename it dropping `.draft` — then it seeds work"
	case "plan":
		// Plano PROMOVIDO (já revisado) semeia trabalho. O custo de não revisar antes é
		// assimétrico: um defeito na spec afeta uma unidade; um no plano se espalha por
		// todas as que ele semeia — medido, um item "nasce SE …" fez o executor decidir
		// sozinho, e uma fase inteira nasceu sobre premissa que ninguém aprovou.
		return "spec", "a plan was seeded — generate the specs it lists, one per target " +
			"(`anchors work spec --for <target>`)"
	case "spec":
		return "code", "a spec changed — create/update the code and the feature " +
			"(`anchors work code --for <target>`)"
	case "feature":
		return "test", "a feature changed — write/update the tests"
	case "code":
		// Depois do código vem a FEATURE: é ela que descreve o comportamento em cenários, e
		// é dela que os testes nascem (`feature` → `test` logo acima). Confrontar com
		// `anchors check` é parte de toda etapa, não uma etapa — sugerir "check" aqui
		// mandava o executor para um comando que o `work` não sabe compor.
		return "feature", "the code changed — describe the behaviour in scenarios " +
			"(`anchors work feature --for <target>`), which is where the tests are born"
	case "test":
		// O teste é a ÚLTIMA peça da unidade a nascer: quando ele muda, a unidade está
		// completa e é exatamente aí que o trabalho PARECE pronto. Por isso a cadeia não
		// termina em `verify-tests` — ela chama o REVIEW.
		//
		// Medido em três rodadas de um E2E real: 7 defeitos graves (perda silenciosa de
		// dado do usuário, tabela inexistente na infra, regra sem teste que a prove,
		// contradição entre duas regras da mesma spec) passaram com TODOS os gates verdes.
		// Nenhum foi achado por gate; os 7 saíram de revisão adversarial. O gate confronta
		// o que é DECLARÁVEL; o que sobra precisa de alguém atacando de fora.
		return "review", "the unit closed — run the suite, `anchors ingest` the signals, and then " +
			"REVIEW the whole unit (`anchors work review --for <target>`): green gates " +
			"do not prove it is right"
	case "guide":
		// `review`, not `review-governed`: that verb was never one `anchors work` composes,
		// so a guide's task left whoever pulled it with a step it could not run. A ruler has
		// no unit of its own; the review is of each unit it governs.
		return "review", "a ruler changed — find what it governs (`anchors impact <guide>`) and " +
			"REVIEW each of those units against it (`anchors work review --for <unit>`)"
	default:
		return "triage", "change of an unmapped kind — decide the next step"
	}
}

// --- persistência ---

func dirFor(root string) string     { return filepath.Join(root, Dir) }
func doneDirFor(root string) string { return filepath.Join(root, DoneDir) }

// fileName codifica o estado no nome: <state>__<id>.yaml. Claim = rename entre
// prefixos de estado (atômico). done idem.
func fileName(state State, id string) string {
	return fmt.Sprintf("%s__%s.yaml", state, id)
}

func parseFileName(name string) (state State, id string, ok bool) {
	if !strings.HasSuffix(name, ".yaml") {
		return "", "", false
	}
	base := strings.TrimSuffix(name, ".yaml")
	st, id, found := strings.Cut(base, "__")
	if !found {
		return "", "", false
	}
	return State(st), id, true
}

// Enqueue grava uma nova task no estado pending. Idempotent by (changed, suggested_next),
// not by ID: while a live task holds the same target and step, nothing is created — this
// avoids a flood when a file is saved many times. An ID a live task already holds for
// another target or step is refused (see below).
func Enqueue(root string, t Task) (created bool, err error) {
	d := dirFor(root)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return false, err
	}
	// dedup: já há task viva (pending|claimed) para o mesmo alvo+passo?
	existing, err := List(root)
	if err != nil {
		return false, err
	}
	for _, e := range existing {
		// The SAME work is the same file, verb and kind — and, for a judgment, the same
		// gate, which its ID carries. Comparing file and verb alone made two judgment
		// gates on one spec collapse into one task, and a judgment vanish behind a
		// watcher's review of the same file once both said `review`.
		if e.State != Done && e.Changed == t.Changed && e.SuggestedNext == t.SuggestedNext &&
			e.Kind == t.Kind && (t.Kind != KindJudgment || e.ID == t.ID) {
			return false, nil // já enfileirada; não duplica
		}
	}
	// The ID is the file name, so a live task already holding it for another target or
	// step would be overwritten: the write replaced its file and that task vanished from
	// the queue with no trace. The claimed file counts too — a pending file beside it would
	// be taken for the residue of a dead claim and deleted by the next Claim.
	for _, e := range existing {
		if e.ID == t.ID && (e.State == Pending || e.State == Claimed) {
			return false, fmt.Errorf("%s", i18n.T("queue.enqueue.id_taken", t.ID))
		}
	}
	t.State = Pending
	data, err := yaml.Marshal(t)
	if err != nil {
		return false, err
	}
	path := filepath.Join(d, fileName(Pending, t.ID))
	// O_EXCL closes the window between the check above and this write.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return false, fmt.Errorf("%s", i18n.T("queue.enqueue.id_taken", t.ID))
		}
		return false, err
	}
	_, werr := f.Write(data)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(path)
		return false, werr
	}
	return true, nil
}

// List devolve todas as tasks (qualquer estado), ordenadas por ID (estável).
func List(root string) ([]Task, error) {
	d := dirFor(root)
	entries, err := os.ReadDir(d)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Task
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		state, id, ok := parseFileName(e.Name())
		if !ok {
			continue
		}
		data, err := os.ReadFile(filepath.Join(d, e.Name()))
		if err != nil {
			continue
		}
		var t Task
		if uerr := yaml.Unmarshal(data, &t); uerr != nil {
			// A task file that is not valid YAML used to be skipped: never listed, never
			// claimed, never cleaned — a task lost in plain sight, with the queue saying
			// nothing. It is listed instead as a triage task named by its file, so `anchors
			// queue` shows it and it can be claimed, done or dropped by its ID.
			t = Task{
				ID: id, SuggestedNext: "triage",
				Reason: i18n.T("queue.corrupt_task.reason", e.Name(), uerr, id),
			}
		}
		t.State = state // o nome do arquivo é a fonte da verdade do estado
		// Task cujo ALVO não existe mais é ruído: o arquivo foi apagado (uma sonda de
		// revisor, um rascunho, um rename) e a task ficou. O watcher enfileira na
		// mudança e nunca desenfileira na deleção.
		//
		// Medido em quatro execuções seguidas: sempre sobravam tasks-fantasma que o
		// orquestrador tinha de descartar à mão — e uma fila que exige triagem manual
		// deixa de ser fila. Remover aqui (e não só filtrar) evita que ela reapareça no
		// `list` seguinte.
		if t.Changed != "" && !existsAtRoot(root, t.Changed) {
			_ = os.Remove(filepath.Join(d, e.Name()))
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Claim reivindica a próxima task pending, atomicamente. Percorre as pending em ordem e
// tenta CRIAR claimed__X com O_EXCL; a criação exclusiva é o que elege um só dono, e o
// pending__X só é removido depois. Devolve a task reivindicada, ou (nil, nil) se a fila
// está vazia.
//
// Antes isto era um rename pending__X → claimed__X, apoiado em "o rename é atômico, só
// um vence". É verdade no POSIX e FALSO no Windows: medido com 8 goroutines disputando o
// mesmo arquivo, 167 de 200 rodadas tiveram mais de um vencedor — uma delas, os 8. Dois
// terminais rodando `anchors next` pegavam a MESMA task e trabalhavam em cima um do
// outro. O_EXCL (CREATE_NEW no Windows) é atômico nos dois sistemas.
//
// A ordem — criar o claimed, depois apagar o pending — deixa como pior caso um pending
// resíduo se o processo morrer no meio, nunca uma task reivindicada duas vezes. Esse
// resíduo se limpa sozinho: quem o encontrar vai achar o claimed já criado e o apaga.
func Claim(root, worker, now string) (*Task, error) {
	return ClaimSkipping(root, worker, now, nil)
}

// ClaimSkipping is Claim passing over the pending tasks skip says to leave: they stay pending,
// for whoever may take them later — the work of a frozen part waits there for the thaw.
func ClaimSkipping(root, worker, now string, skip func(Task) bool) (*Task, error) {
	return ClaimPreferring(root, worker, now, skip, nil)
}

// ClaimPreferring is ClaimSkipping trying first the pending tasks prefer names — the task an
// agent asked for —, then the others in their order. The preference never takes a task skip
// leaves, nor one another worker holds: it only moves the asked one ahead.
func ClaimPreferring(root, worker, now string, skip, prefer func(Task) bool) (*Task, error) {
	d := dirFor(root)
	tasks, err := List(root)
	if err != nil {
		return nil, err
	}
	if prefer != nil {
		sort.SliceStable(tasks, func(i, j int) bool { return prefer(tasks[i]) && !prefer(tasks[j]) })
	}
	for _, t := range tasks {
		if t.State != Pending || (skip != nil && skip(t)) {
			continue
		}
		from := filepath.Join(d, fileName(Pending, t.ID))
		to := filepath.Join(d, fileName(Claimed, t.ID))
		// A criação exclusiva é a disputa: quem cria o claimed__X é o dono.
		f, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			// Já existe claimed__X: outro worker pegou. O pending que sobrou é resíduo
			// da morte de alguém entre criar e apagar — apagar aqui é o que o dono faria.
			if os.IsExist(err) {
				_ = os.Remove(from)
			}
			continue
		}
		t.State = Claimed
		t.ClaimedBy, t.ClaimedAt = worker, now
		data, _ := yaml.Marshal(t)
		_, werr := f.Write(data)
		cerr := f.Close()
		if werr != nil || cerr != nil {
			// Sem registrar a posse a task ficaria presa em claimed vazio, invisível para
			// a fila e sem dono. Desfaz e deixa o pending para o próximo.
			_ = os.Remove(to)
			continue
		}
		_ = os.Remove(from)
		return &t, nil
	}
	return nil, nil // fila vazia
}

// MarkDone tira uma task da fila viva (.anchors/tasks/) e a move para o histórico
// (.anchors/done/). Assim `queue`/`next` só enxergam trabalho vivo; o done fica
// arquivado, inspecionável, fora do caminho. Procura em claimed e (raro) pending.
func MarkDone(root, id string) error {
	d := dirFor(root)
	done := doneDirFor(root)
	if err := os.MkdirAll(done, 0o755); err != nil {
		return err
	}
	for _, from := range []string{fileName(Claimed, id), fileName(Pending, id)} {
		src := filepath.Join(d, from)
		if _, err := os.Stat(src); err == nil {
			return os.Rename(src, filepath.Join(done, fileName(Done, id)))
		}
	}
	if _, err := os.Stat(filepath.Join(done, fileName(Done, id))); err == nil {
		return ErrAlreadyDone
	}
	return fmt.Errorf("task not found (pending/claimed): %s", id)
}

// ErrAlreadyDone is MarkDone on a task already closed: `anchors judge` closes the judgment task
// it answers, and the `done` the guide asked for after it answered "task not found".
var ErrAlreadyDone = errors.New("task already done")

// Drop descarta uma task da fila viva SEM concluí-la — remove o arquivo (pending ou
// claimed). Para lixo: planos-doc que viraram triage, tasks obsoletas, duplicatas.
// Diferente de MarkDone (que arquiva em done/): Drop apaga, não é histórico de
// trabalho feito.
func Drop(root, id string) error {
	d := dirFor(root)
	for _, name := range []string{fileName(Pending, id), fileName(Claimed, id)} {
		src := filepath.Join(d, name)
		if _, err := os.Stat(src); err == nil {
			return os.Remove(src)
		}
	}
	return fmt.Errorf("task not found (pending/claimed): %s", id)
}

// Reclaim devolve à fila (claimed → pending) as tasks presas em claimed — tipicamente
// órfãs de um worker que morreu sem chamar done. Devolve quantas recuperou. O usuário
// roda isto após um crash para o trabalho não ficar preso indefinidamente.
// Reclaim devolve à fila as tasks presas em `claimed` por um worker que MORREU.
//
// A checagem de vida não é detalhe: sem ela, `reclaim` devolve tudo — inclusive o que um
// worker ATIVO está fazendo agora — e dois agentes passam a trabalhar no mesmo arquivo
// sem saber. Aconteceu, medido: um worker parecia travado (45 min sem escrever, porque
// um subagente longo estava rodando), alguém deu `reclaim`, e o trabalho foi duplicado.
// Deu certo por sorte.
//
// O ID do worker é `pid@hostname`. Só se decide sobre worker da MESMA máquina: de outra,
// não há como saber, e roubar por suposição é pior que deixar preso (o `--force` existe
// para quem sabe o que está fazendo).
func Reclaim(root string) (int, error) { return reclaim(root, false) }

// ReclaimForce devolve à fila TODA task claimed, viva ou não. É a saída para quando o
// worker está noutra máquina, ou travado de verdade — e por isso é explícita.
func ReclaimForce(root string) (int, error) { return reclaim(root, true) }

// RecentlyHeld conta as tasks claimed que o `Reclaim` NÃO devolveu por serem recentes.
//
// Existe para a mensagem do comando poder explicar o zero. Medido: `anchors reclaim`
// respondia "0 task(s) devolvida(s)" com uma task visivelmente `claimed` na fila — o
// número está certo (ela foi reivindicada há minutos, dentro da JanelaDeTrabalho), e o
// zero sozinho parece defeito. Dois comandos para descartar.
func RecentlyHeld(root string) int {
	tasks, err := List(root)
	if err != nil {
		return 0
	}
	n := 0
	for _, t := range tasks {
		if t.State == Claimed && t.ClaimedBy != "" && !staleClaim(t) {
			n++
		}
	}
	return n
}

func reclaim(root string, force bool) (int, error) {
	d := dirFor(root)
	tasks, err := List(root)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tasks {
		if t.State != Claimed {
			continue
		}
		if !force && t.ClaimedBy != "" && !staleClaim(t) {
			continue // reivindicado há pouco: provavelmente alguém está nisto agora
		}
		from := filepath.Join(d, fileName(Claimed, t.ID))
		to := filepath.Join(d, fileName(Pending, t.ID))
		if os.Rename(from, to) == nil {
			// limpa o claimed_by no conteúdo (voltou a ser de ninguém)
			t.State, t.ClaimedBy, t.ClaimedAt = Pending, "", ""
			data, _ := yaml.Marshal(t)
			_ = os.WriteFile(to, data, 0o644)
			n++
		}
	}
	return n, nil
}

// Release hands a claimed task back to the queue: it becomes pending, of no one, for whoever
// claims next. Only its holder releases it — a worker given, and another holds it, is refused —
// unless the holder is a process of this machine that no longer exists: the default holder is
// the pid of the `anchors next` that claimed, which ends as soon as it prints, and a holder
// nobody can be would keep the task until its claim grows old. A task that is not claimed is an
// error naming it.
func Release(root, id, worker string) (*Task, error) {
	tasks, err := List(root)
	if err != nil {
		return nil, err
	}
	for _, t := range tasks {
		if t.ID != id {
			continue
		}
		if t.State != Claimed {
			return nil, fmt.Errorf("%s", i18n.T("queue.release.not_claimed", id))
		}
		if worker != "" && t.ClaimedBy != "" && t.ClaimedBy != worker && !holderGone(t.ClaimedBy) {
			return nil, fmt.Errorf("%s", i18n.T("queue.release.not_yours", id, t.ClaimedBy))
		}
		d := dirFor(root)
		to := filepath.Join(d, fileName(Pending, t.ID))
		if err := os.Rename(filepath.Join(d, fileName(Claimed, t.ID)), to); err != nil {
			return nil, err
		}
		t.State, t.ClaimedBy, t.ClaimedAt = Pending, "", ""
		data, _ := yaml.Marshal(t)
		if err := os.WriteFile(to, data, 0o644); err != nil {
			return nil, err
		}
		return &t, nil
	}
	return nil, fmt.Errorf("%s", i18n.T("queue.release.unknown", id))
}

// holderGone says whether a holder written as pid@host names a process of this machine that
// no longer exists. A holder of another machine, or not in that form, is never gone: nothing
// here can tell.
func holderGone(holder string) bool {
	pid, host, ok := strings.Cut(holder, "@")
	if !ok {
		return false
	}
	n, err := strconv.Atoi(pid)
	if err != nil || n <= 0 {
		return false
	}
	here, _ := os.Hostname()
	if here == "" {
		here = "local"
	}
	return host == here && !runs.Alive(n)
}

// PendingCount conta as tasks ainda não concluídas (pending + claimed).
func PendingCount(root string) (int, error) {
	tasks, err := List(root)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tasks {
		if t.State != Done {
			n++
		}
	}
	return n, nil
}

// claimAntigo diz se o claim já passou da janela em que se presume que alguém trabalha.
//
// Por que TEMPO e não "o processo está vivo": o worker do Anchors não é um processo. O
// `anchors next` imprime a task e MORRE; quem trabalha depois é o agente (ou a pessoa),
// que o CLI não tem como observar. Checar o PID do `next` é checar um processo que já
// terminou — mediria sempre "morto", e o reclaim voltaria a roubar trabalho ativo.
//
// A janela é generosa de propósito. Medido: um subagente rodou 90 minutos numa única
// etapa (e pareceu travado a quem observava de fora, o que levou alguém a dar reclaim e
// duplicar o trabalho). Devolver cedo demais é o erro caro; devolver tarde só custa
// espera, e o `--force` resolve para quem tem certeza.
const JanelaDeTrabalho = 4 * time.Hour

func staleClaim(t Task) bool {
	if t.ClaimedAt == "" {
		return true // sem carimbo: não há o que respeitar
	}
	quando, err := time.Parse(time.RFC3339, t.ClaimedAt)
	if err != nil {
		return true
	}
	return time.Since(quando) > JanelaDeTrabalho
}

// existsAtRoot diz se o alvo de uma task ainda está no disco.
//
// An absolute target is looked up as it is: joined under the root it named a path that
// never exists, and a live task was deleted as a ghost by the next List.
func existsAtRoot(root, rel string) bool {
	p := rel
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, rel)
	}
	_, err := os.Stat(p)
	return err == nil
}

// ClaimIsOld says whether a claimed task is past the window in which someone is presumed
// to be working on it — the same test `reclaim` uses.
func ClaimIsOld(t Task) bool { return staleClaim(t) }
