// @anchors
//   code: WTCMW
//   ref: WTCHA

package flow

import (
	"fmt"
	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/progress"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/co2-lab/anchors/internal/change"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/daemon"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
)

func newWatchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "The background watcher: sees changes and QUEUES work",
		Long: `The watcher (PROPAGATION §6) observes the repo and, for each file that changes,
classifies the change and QUEUES a task in .anchors/tasks/ (with the suggested next
step). It does NOT execute nor call AI — whoever works pulls the task with 'anchors
next'. That is the inversion: the watcher only turns "it changed" into "there is work".

Runs in the BACKGROUND — the terminal stays free. Control it with the subcommands:
  anchors watch start    starts the watcher (daemonizes, returns the terminal)
  anchors watch status   is it running? since when? paused?
  anchors watch stop     shuts it down
  anchors watch pause    pauses (stops reacting, without shutting down)
  anchors watch resume   resumes
  anchors watch logs     shows what the watcher reported`,
	}
	cmd.AddCommand(newWatchStartCmd(), newWatchStatusCmd(), newWatchStopCmd(),
		newWatchPauseCmd(), newWatchResumeCmd(), newWatchLogsCmd(), newWatchRunCmd())
	return cmd
}

// rootFlag resolve a raiz absoluta a partir da flag --root de um subcomando.
func absRootFlag(cmd *cobra.Command) (string, error) {
	root, _ := cmd.Flags().GetString("root")
	return config.AbsRoot(root)
}

func addRootFlag(cmd *cobra.Command) {
	cmd.Flags().String("root", ".", "project root")
}

// --- start: daemoniza (re-exec desanexado) e retorna o terminal ---

func newWatchStartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start the watcher in the background",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := absRootFlag(cmd)
			if err != nil {
				return err
			}
			p := daemon.PathsFor(root)
			if pid := daemon.Running(p); pid != 0 {
				return fmt.Errorf("watcher is already running (pid %d)", pid)
			}
			if err := os.MkdirAll(p.Dir, 0o755); err != nil {
				return err
			}

			// re-executa a si mesmo no modo `run` (foreground), desanexado da
			// sessão (Setsid) e com stdout/stderr no log. O pai retorna já.
			logf, err := os.OpenFile(p.Log, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			defer logf.Close()

			self, err := os.Executable()
			if err != nil {
				return err
			}
			child := exec.Command(self, "watch", "run", "--root", root)
			child.Stdout = logf
			child.Stderr = logf
			detach(child) // desanexa da sessão do terminal (implementação por plataforma)
			if err := child.Start(); err != nil {
				return err
			}
			pid := child.Process.Pid
			if err := daemon.WritePID(p, pid); err != nil {
				return err
			}
			_ = daemon.WriteMeta(p, time.Now(), root)
			// não espera o filho — desanexa
			fmt.Printf("watcher started in the background (pid %d)\n", pid)
			fmt.Printf("  logs:   anchors watch logs\n  status: anchors watch status\n  stop:   anchors watch stop\n")
			return nil
		},
	}
	addRootFlag(cmd)
	return cmd
}

// --- run: o loop em foreground (usado pelo daemon; útil p/ debug direto) ---

func newWatchRunCmd() *cobra.Command {
	var debounceMs int
	cmd := &cobra.Command{
		Use:    "run",
		Short:  "Run the watcher loop in the foreground (daemon internal use)",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := absRootFlag(cmd)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			g, err := mapx.Load(filepath.Join(root, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load map: %w", err)
			}
			return runWatchLoop(root, cfg, g, time.Duration(debounceMs)*time.Millisecond)
		},
	}
	addRootFlag(cmd)
	cmd.Flags().IntVar(&debounceMs, "debounce", 300, "debounce window in ms")
	return cmd
}

// --- controles ---

func newWatchStatusCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "status", Short: "Watcher state",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _ := absRootFlag(cmd)
			p := daemon.PathsFor(root)
			pid := daemon.Running(p)
			if pid == 0 {
				fmt.Println("watcher: stopped")
				return nil
			}
			state := "running"
			if daemon.IsPaused(p) {
				state = "paused"
			}
			fmt.Printf("watcher: %s (pid %d)\n", state, pid)
			if meta := daemon.ReadMeta(p); meta != "" {
				fmt.Print(meta)
			}
			return nil
		}}
	addRootFlag(cmd)
	return cmd
}

func newWatchStopCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "stop", Short: "Shut down the watcher",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _ := absRootFlag(cmd)
			if err := daemon.Stop(daemon.PathsFor(root)); err != nil {
				return err
			}
			fmt.Println("watcher shut down")
			return nil
		}}
	addRootFlag(cmd)
	return cmd
}

func newWatchPauseCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "pause", Short: "Pause the watcher (without shutting it down)",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _ := absRootFlag(cmd)
			p := daemon.PathsFor(root)
			if daemon.Running(p) == 0 {
				return fmt.Errorf("watcher is not running")
			}
			if err := daemon.Pause(p); err != nil {
				return err
			}
			fmt.Println("watcher paused (resume to continue)")
			return nil
		}}
	addRootFlag(cmd)
	return cmd
}

func newWatchResumeCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "resume", Short: "Resume the paused watcher",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _ := absRootFlag(cmd)
			_ = daemon.Resume(daemon.PathsFor(root))
			fmt.Println("watcher resumed")
			return nil
		}}
	addRootFlag(cmd)
	return cmd
}

func newWatchLogsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "logs", Short: "Show the watcher log",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _ := absRootFlag(cmd)
			data, err := os.ReadFile(daemon.PathsFor(root).Log)
			if err != nil {
				return fmt.Errorf("no log (has the watcher ever run?): %w", err)
			}
			fmt.Print(string(data))
			return nil
		}}
	addRootFlag(cmd)
	return cmd
}

// --- o loop ---

// watchIgnore é carregado do `.gitignore` do projeto + a lista universal, uma vez ao
// iniciar o daemon. Ver internal/scan/ignore.go.
var watchIgnore *scan.Ignore

// onWatchReady runs once the loop is set up and about to wait for events. It does nothing
// in the CLI; a test replaces it to know when the loop is listening without polling
// `watchIgnore`, which the loop writes (a poll there is itself a data race).
var onWatchReady = func() {}

func runWatchLoop(root string, cfg *config.Config, g *mapx.Graph, debounce time.Duration) error {
	// Carregado uma vez: o `.gitignore` não muda no meio de uma sessão de trabalho, e
	// relê-lo a cada evento tornaria o watcher mais caro sem ganho.
	// `LoadIgnoreFor` e não `LoadIgnore`: a Estrutura pode DERROTAR a lista embutida (um
	// projeto onde `build/` é código-fonte), e o watcher precisa enxergar o mesmo que o
	// `check`. Havia aqui uma segunda cópia da lista universal, já divergente da viva —
	// código morto que ainda contradizia a régua.
	watchIgnore = scan.LoadIgnoreFor(root, cfg)
	p := daemon.PathsFor(root)
	defer daemon.Cleanup(p)

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()

	added := addTreeToWatcher(w, root)
	fmt.Printf("anchors watch — watching %d directories under %s\n", added, root)

	// SIGTERM/SIGINT → encerra limpo (o defer Cleanup roda).
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sigc)

	// The debounce timers do NOT call handleChange themselves: they only hand the path
	// back to this goroutine, which is the one that handles every change.
	//
	// Measured with `go test -race`: each `time.AfterFunc` ran handleChange in its own
	// goroutine — two timers at once wrote the map's nodes (updateNodeRev) and the queue
	// side by side, and a timer still pending when the signal arrived ran AFTER the loop
	// had returned, reading `watchIgnore` and the graph under whoever came next. Now the
	// loop is the only writer, and on the way out it handles what was still waiting (a
	// change seen before the signal is not lost) and stops the rest, so nothing runs after
	// it returns.
	pending := map[string]*time.Timer{}
	fired := make(chan string)
	stop := make(chan struct{})
	defer close(stop) // releases a timer that fired and is still waiting to be received
	flush := func() {
		for rel, t := range pending {
			if t.Stop() {
				handleChange(root, cfg, g, rel)
			}
			delete(pending, rel)
		}
	}
	onWatchReady()
	for {
		select {
		case sig := <-sigc:
			fmt.Printf("received %s — shutting down\n", sig)
			flush()
			return nil
		case rel := <-fired:
			delete(pending, rel)
			handleChange(root, cfg, g, rel)
		case ev, ok := <-w.Events:
			if !ok {
				flush()
				return nil
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
				continue
			}
			// Diretório NOVO: passa a observá-lo (recursivamente). Sem isto, um
			// arquivo criado numa pasta nascida após o start (ex.: plans/) nunca
			// gera evento — a fila silenciava para trabalho novo em pastas novas.
			if ev.Op&fsnotify.Create != 0 {
				if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
					addTreeToWatcher(w, ev.Name)
					// corrida: arquivos podem ter nascido na pasta ANTES do Add
					// efetivar (não gerariam evento). Varre e processa os que já
					// existem, para não perder trabalho na janela de registro.
					for _, f := range filesBornIn(ev.Name) {
						rel, _ := filepath.Rel(root, f)
						handleChange(root, cfg, g, filepath.ToSlash(rel))
					}
				}
			}
			if daemon.IsPaused(p) {
				continue // pausado: ignora eventos
			}
			// The map's IDs use `/` on every system: a native `a\b.ts` on Windows would never
			// match a node, and would name the same file's task differently than on Unix.
			rel, _ := filepath.Rel(root, ev.Name)
			rel = filepath.ToSlash(rel)
			if pending[rel] != nil {
				pending[rel].Stop()
			}
			relCopy := rel
			pending[relCopy] = time.AfterFunc(debounce, func() {
				select {
				case fired <- relCopy:
				case <-stop:
				}
			})
		case err, ok := <-w.Errors:
			if !ok {
				flush()
				return nil
			}
			fmt.Fprintln(os.Stderr, "watch error:", err)
		}
	}
}

// addTreeToWatcher registra `base` e todos os seus subdiretórios (fora os ignorados)
// no fsnotify, devolvendo quantos foram adicionados. Usado no start (a árvore toda) e
// quando um diretório NOVO nasce durante a execução (recursão para pegar netos).
func addTreeToWatcher(w *fsnotify.Watcher, base string) int {
	added := 0
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			rel, _ := filepath.Rel(base, path)
			if watchIgnore.SkipDir(d.Name(), rel) {
				return filepath.SkipDir
			}
			if w.Add(path) == nil {
				added++
			}
		}
		return nil
	})
	return added
}

// filesBornIn lista os arquivos (não-dirs) diretamente sob dir — usado para varrer
// uma pasta recém-criada e não perder arquivos nascidos na janela de corrida entre
// o Create do dir e o Add ao fsnotify. Só o primeiro nível (subdirs geram seu
// próprio evento Create quando o Add já está ativo).
func filesBornIn(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// handleChange: o watcher ENFILEIRA. Classifica a mudança, deriva o próximo passo
// do ciclo de vida (SuggestNext), e escreve uma task em .anchors/tasks/. Não executa
// check nem chama IA — isso é trabalho do WORKER, que puxa a task com `anchors next`.
// Essa é a inversão: o watcher só transforma "algo mudou" em "há trabalho na fila";
// quem trabalha (a IA, via subagente ou sessão bloqueante) puxa quando puder.
func handleChange(root string, cfg *config.Config, g *mapx.Graph, rel string) {
	// What Anchors itself writes is no one's work to triage: `anchors progress start` rewrote
	// the progress file and the watcher queued it as a change of an unmapped kind, to be
	// dropped by hand (reported from a project).
	if WrittenByAnchors(filepath.ToSlash(rel)) {
		return
	}
	// O que o projeto declara descartável no `.gitignore` não vira trabalho.
	//
	// Medido: um revisor criou sondas (`probe1.ts`) para atacar a unidade por execução, e
	// o watcher as enfileirou — cinco tasks descartadas à mão pelo orquestrador. Eram
	// instrumento de review, não entrega, e o `.gitignore` já dizia isso.
	if watchIgnore != nil && watchIgnore.SkipFile(rel) {
		return
	}
	// Um REGISTRO DE ENTREGA (`changes/*.md`) é o gatilho do review, e não depende da
	// Estrutura do projeto: é artefato do próprio Anchors, como as issues. Sem este
	// caminho, o ciclo terminava quando o código nascia e ninguém confrontava o que foi
	// entregue — medido: 7 defeitos graves atravessaram três rodadas de um E2E com todos
	// os gates verdes, e os 7 saíram de revisão adversarial que alguém teve de lembrar
	// de pedir.
	if unidade, ok := changeDelivered(root, rel); ok {
		// A entrega de um PLANO fecha o conjunto, e o review dela é de outra natureza.
		//
		// Medido na rodada 4 de um E2E real: dos 6 achados de um review adversarial, apenas
		// 2 cabiam no escopo de UMA unidade. Os outros 4 atravessavam — o DAO que trunca e
		// quebra o carry-forward da regra que o consome; o campo `owner` que a spec do
		// modelo manda plantar, o DAO não planta e o handler não preenche; a obrigação de
		// exclusão que passa estruturalmente e some na mutação. Em todos, CADA PEÇA está
		// correta sozinha, e é por isso que o review por unidade não os alcança.
		//
		// Os dois níveis são complementares, não redundantes: o de unidade garante a
		// parcial (e chega cedo, quando corrigir é barato); o de plano garante o conjunto
		// (e é o único que vê a costura entre as peças).
		if deliveryPlan(root, rel) {
			enqueueTask(root, rel, "change", "review-plan",
				"a PLAN was delivered — REVIEW THE WHOLE (`anchors work review-plan --for "+
					unidade+"`). The per-unit review already guaranteed each piece; this one guarantees the "+
					"SEAM: what one layer promises and another does not deliver, the rule that "+
					"contradicts the one above, the duty that passes structurally in each piece and "+
					"does not work as a whole. Measured: 4 of 6 findings of a real review "+
					"crossed units, with each piece correct on its own.")
			return
		}
		// O review de unidade ATACA por execução — mutar a regra, rodar com entrada de
		// borda, ver se o teste cai. Isso exige que exista código e teste. Disparado na
		// entrega da SPEC, o prompt manda mutar um arquivo que ainda não nasceu, e quem
		// recebe a task fica sem chão (medido: aconteceu na primeira rodada em que o ciclo
		// completo funcionou; o orquestrador teve de segurar o review na mão).
		//
		// Então a entrega de uma peça isolada REGISTRA e espera; o review entra quando a
		// unidade fecha. O sinal de que fechou é a peça que nasce por último: o TESTE.
		if missingPieceToReview(root, unidade, cfg) {
			fmt.Printf("● %s [change] — delivery recorded; the review waits for the unit to close "+
				"(code and/or test missing in `%s`)\n", rel, unidade)
			return
		}
		enqueueTask(root, rel, "change", "review",
			"a delivery was recorded and the UNIT CLOSED — REVIEW the unit `"+unidade+"`: "+
				"green gates do not prove it is right. Attack by execution (mutate the rule "+
				"and see if the test falls; run with edge input), not by reading.")
		return
	}

	// O que o projeto (ou o sistema) declara descartável não vira trabalho. O `Classify`
	// sozinho não basta: um `.!21662!resource.spec.md`, que o editor cria por
	// milissegundos durante um salvamento atômico, casa o glob de spec — e virava task.
	// Medido num E2E real: 3 tasks-fantasma descartadas à mão (o temporário do editor e
	// duas sondas de revisor já apagadas).
	if watchIgnore.SkipFile(rel) {
		return
	}
	layer, kind := scan.Classify(rel, cfg)
	if layer == "" {
		return // arquivo fora da Estrutura — ignora
	}
	// Arquivo que não existe mais não é trabalho: entre o evento e o processamento, o
	// temporário já foi renomeado e a sonda já foi apagada.
	if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
		return
	}
	addIfNew(g, root, filepath.ToSlash(rel), cfg)
	updateNodeRev(g, root, rel, cfg)

	next, reason := queue.SuggestNext(kind)
	// A camada pode DISPENSAR a peça que a fila sugere (`optional_unit_edges`). Enfileirá-la
	// é a fila contradizendo o `anchors work`, que para o mesmo alvo responde `PARE — NÃO
	// crie`. Medido em duas execuções: tasks de `feature` para camada `dao` e para
	// `schema-model`, descartadas à mão pelo orquestrador.
	//
	// Pular para a etapa seguinte preserva a cadeia — quem dispensa a feature ainda quer
	// o teste (ou o review), e parar a corrente na peça dispensada deixaria a unidade sem
	// próxima etapa nenhuma.
	if camada := pieceTargetLayer(root, rel, cfg); camada != "" {
		disp := waivedPieces(camada, cfg)
		// Pula a peça DISPENSADA pela camada e a que JÁ EXISTE no disco.
		//
		// A segunda foi relatada em três execuções: a fila mandava "descreva o
		// comportamento em cenários" para uma unidade cuja `.feature` estava escrita,
		// ligada e verde. Um worker obediente reescreve o que já estava pronto; um
		// atento descarta a task à mão — e nos dois casos a fila perdeu a confiança de
		// quem a puxa.
		//
		// O caso legítimo (a peça existe e PRECISA mudar porque a spec mudou) já é
		// coberto: quem enfileira ali é o `stale`, pela aresta com rev avançada, não
		// esta sugestão de cadeia.
		for i := 0; i < 3 && next != ""; i++ {
			if !disp[next] && !pieceExists(root, rel, next, cfg) {
				break
			}
			next, reason = queue.SuggestNext(next)
		}
	}
	if next == "" {
		return
	}
	enqueueTask(root, rel, kind, next, reason)
}

// pieceTargetLayer resolve a camada da UNIDADE a partir de qualquer peça dela.
//
// É preciso porque a dispensa é declarada na camada do CÓDIGO (`schema-model`, `dao`),
// enquanto o evento chega numa peça derivada — e um `.spec.md` casa a camada `spec`, que
// não declara dispensa nenhuma. Classificar o caminho recebido devolveria sempre a camada
// errada.
func pieceTargetLayer(root, rel string, cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	// A piece of a unit — a spec, a feature, a test, by its layer's kind — is resolved to the
	// unit's code; anything else is classified as it is.
	l, kind := scan.Classify(rel, cfg)
	if kind != "spec" && kind != "feature" && kind != "test" {
		return l
	}
	base := path.Join(path.Dir(rel), cfg.UnitName(rel))
	for _, ext := range cfg.CodeExtensions() {
		if _, err := os.Stat(filepath.Join(root, base+ext)); err != nil {
			continue
		}
		if l, _ := scan.Classify(base+ext, cfg); l != "" {
			return l
		}
	}
	return ""
}

// taskID gera um ID estável e determinístico (sem time/random, que o projeto evita):
// <slug-do-arquivo>-<passo>-<hash-curto>. O hash torna o ID único por conteúdo do
// caminho+passo; o dedup do Enqueue evita duplicatas vivas de todo modo.
func taskID(rel, next string) string {
	// Os dois separadores, como o slug das issues já fazia: o rel chega com barra normal
	// (é id de nó) e no Windows o filepath.Separator sozinho não trocaria nada, deixando
	// uma barra dentro de um id que vira nome de arquivo na fila.
	slug := strings.ReplaceAll(rel, "/", "-")
	slug = strings.ReplaceAll(slug, string(filepath.Separator), "-")
	slug = strings.TrimSuffix(slug, filepath.Ext(slug))
	h := scan.ShortHash([]byte(rel + "|" + next))
	return fmt.Sprintf("%s-%s-%s", slug, next, h)
}

// nowStamp: o daemon é processo normal (não script de workflow), então time.Now é
// permitido aqui — só o carimbo de criação, informativo.
func nowStamp() string { return time.Now().Format(time.RFC3339) }

func updateNodeRev(g *mapx.Graph, root, rel string, cfg *config.Config) {
	content, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return
	}
	g.AdvanceTo(filepath.ToSlash(rel), content, cfg)
}

// changeDelivered diz se o arquivo é um REGISTRO DE ENTREGA pendente de review, e devolve
// a unidade que ele descreve. Só conta o que está na raiz de `changes/` — o que já foi
// revisado vive em `changes/reviewed/` e não deve reabrir a fila.
func changeDelivered(root, rel string) (string, bool) {
	dir := filepath.ToSlash(filepath.Dir(rel))
	if dir != change.Dir || !strings.HasSuffix(rel, ".md") {
		return "", false
	}
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return "", false
	}
	if m := changeUnitRE.FindStringSubmatch(string(b)); m != nil {
		return m[1], true
	}
	return "", true // registro sem unidade legível: ainda assim é entrega, revise
}

var changeUnitRE = regexp.MustCompile(`(?m)^\s*unit:\s*(\S+)`)

// enqueueTask põe uma task na fila e reporta — o caminho comum de todo gatilho do watcher.
func enqueueTask(root, rel, kind, next, reason string) {
	t := queue.Task{
		ID:            taskID(rel, next),
		Changed:       rel,
		Kind:          kind,
		Origin:        "watch",
		SuggestedNext: next,
		Reason:        reason,
		CreatedAt:     nowStamp(),
	}
	created, err := queue.Enqueue(root, t)
	if err != nil {
		fmt.Printf("● %s [%s] — error while queueing: %v\n", rel, kind, err)
		return
	}
	if !created {
		fmt.Printf("● %s [%s] — already in the queue (%s)\n", rel, kind, next)
		return
	}
	fmt.Printf("● %s [%s] → task queued: %s (%s)\n", rel, kind, t.ID, next)
	if n, _ := queue.PendingCount(root); n > 0 {
		fmt.Printf("   queue: %d task(s) — a worker can pull with `anchors next`\n", n)
	}
}

// deliveryPlan diz se o registro é o fecho de um PLANO (não de uma unidade).
func deliveryPlan(root, rel string) bool {
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return false
	}
	return regexp.MustCompile(`(?m)^\s*stage:\s*plan\b`).Match(b)
}

// missingPieceToReview diz se a unidade ainda não tem o material que o review ATACA:
// código e teste. Sem eles, o procedimento do review (mutar a regra, rodar a suíte) não
// tem alvo — e mandar alguém mutar um arquivo inexistente é pior que não disparar.
//
// Não usa o mapa: o arquivo pode ter nascido depois do último `map build`, e o review
// atrasaria por um detalhe de sincronização. Olha o disco, que é a verdade.
func missingPieceToReview(root, unidade string, cfg *config.Config) bool {
	if unidade == "" {
		return false // sem unidade legível: não bloqueia o review, que decidirá o que fazer
	}
	if _, err := os.Stat(filepath.Join(root, unidade)); err != nil {
		return true // o código da unidade ainda não existe
	}
	// A camada pode DISPENSAR o teste (`optional_unit_edges: [tested-by]`). Ali a unidade
	// nunca fecha pelo sinal do teste — e esperar por ele significa que a unidade NUNCA é
	// revisada.
	//
	// Medido: numa camada de modelo com o teste dispensado, o review não foi enfileirado
	// nenhuma vez em duas execuções; a revisão manual dessa mesma unidade produziu 2
	// achados críticos e 6 sérios, todos invisíveis a 25 gates verdes. São exatamente as
	// camadas onde o gate tem menos a confrontar e o review mais a achar — e eram as
	// únicas que o ciclo não alcançava.
	if cfg != nil {
		if layer, _ := scan.Classify(unidade, cfg); layer != "" {
			for _, aresta := range cfg.Layers[layer].OptionalUnitEdges {
				if aresta == "tested-by" {
					return false // o código existe e o teste é dispensado: pode revisar
				}
			}
		}
	}
	// o teste é a peça que nasce por último — é o sinal de que a unidade fechou.
	if cfg == nil {
		return true
	}
	layer := scan.LayerOfUnit(root, unidade, cfg)
	for _, test := range cfg.PiecePaths(unidade, layer, "test") {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(test))); err == nil {
			return false
		}
	}
	return true
}

// pieceExists diz se a peça que a fila ia sugerir já está escrita. Resolve o caminho pelo
// `derived:` do projeto — a mesma fonte que o `anchors work` usa para dizer onde a peça
// nasce, para que fila e prompt não discordem sobre o mesmo arquivo.
func pieceExists(root, rel, peca string, cfg *config.Config) bool {
	if peca != "spec" && peca != "feature" && peca != "test" {
		return false // `code` e `review` não são peça derivada com caminho previsível
	}
	alvo := rel
	base := strings.TrimSuffix(rel, filepath.Ext(rel))
	for _, suf := range []string{".spec.md", ".feature", ".test", ".spec"} {
		base = strings.TrimSuffix(base, suf)
	}
	// o alvo da unidade é o arquivo de código; a peça deriva dele
	for _, ext := range []string{".ts", ".tsx", ".go", ".py", ".js"} {
		if _, err := os.Stat(filepath.Join(root, base+ext)); err == nil {
			alvo = base + ext
			break
		}
	}
	layer, _ := scan.Classify(alvo, cfg)
	files, _ := derivedPaths(alvo, layer, cfg)
	caminho := files[peca]
	if caminho == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(root, caminho))
	return err == nil
}

// addIfNew brings a file the map does not know into it, the moment the watcher sees it —
// the file and its unit read, not the tree (`mapx.AddFilesAt`) —, and reloads the copy the
// watcher keeps. Before, a file created while the watcher ran had no node until the next
// `map build`, and whatever reached the map for it was dropped.
func addIfNew(g *mapx.Graph, root, rel string, cfg *config.Config) {
	if g == nil {
		return
	}
	for _, n := range g.Nodes {
		if n.ID == rel {
			return
		}
	}
	mapPath := filepath.Join(root, mapx.DefaultPath)
	added, err := mapx.AddFilesAt(root, mapPath, []string{rel}, cfg)
	if err != nil || len(added) == 0 {
		return
	}
	if fresh, err := mapx.Load(mapPath); err == nil {
		*g = *fresh
	}
	fmt.Printf("● %s [map] — added to the map with its unit\n", rel)
}

// WrittenByAnchors says whether a path is one of the files Anchors writes on its own — the
// map, its signals and their deltas, the progress, the board's state and events, the renames,
// the declared marks, the map's write lock —, never a change for the queue.
func WrittenByAnchors(rel string) bool {
	switch {
	case rel == mapx.DefaultPath, rel == mapx.SignalsFile, scan.IsProgressFile(rel),
		rel == progress.RenamesFile, strings.HasPrefix(rel, mapx.DefaultPath+".lock"):
		return true
	}
	for _, dir := range []string{mapx.SignalsDir, declare.MarksDir} {
		if strings.HasPrefix(rel, dir+"/") {
			return true
		}
	}
	return false
}
