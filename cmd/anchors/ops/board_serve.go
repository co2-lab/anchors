// @anchors
//   code: BSCBR
//   ref: BRSRB

package ops

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/itchyny/gojq"
	"github.com/spf13/cobra"
)

// `anchors board serve` — o board que NÃO é foto.
//
// O board publicado no GitHub Pages é gerado por pipeline: ele roda, produz o
// `board.json`, publica. Entre uma execução e outra, o que se vê é passado — e num
// projeto com nove agentes entregando, minutos bastam para a foto mentir sobre quem tem
// qual card.
//
// ESTE COMANDO SERVE O MESMO HTML. O "mesmo" não é economia de trabalho: duas
// renderizações do board divergiriam com o tempo, e a local passaria a mentir de outro
// jeito — que é pior que atrasar, porque ninguém sabe qual das duas está certa.
//
// A ESTRATÉGIA É INCREMENTAL, com FALLBACK para varredura completa:
//
//	incremental  pergunta "o que mudou desde X?" — o custo acompanha a MUDANÇA
//	completa     relê tudo — o custo acompanha o TEMPO
//
// O incremental existe porque o rate limit é real: 5000 chamadas/hora compartilhadas
// entre todos os agentes, e uma varredura completa custa ~15. Com refresh de 30s seriam
// 1800/hora só do board — e este projeto já estourou o limite hoje, com seis agentes.
//
// O FALLBACK existe porque o incremental pode não estar disponível: sem permissão de
// leitura de eventos, API recusando, ou a primeira carga (que não tem "desde quando").
// Sem ele o comando falharia onde a varredura funcionaria — e um board que não sobe é
// pior que um board com alguns segundos de atraso.
func newBoardCmd() *cobra.Command {
	var root, from, resolvedSince string
	var asJSON, open bool
	var limit int
	cmd := &cobra.Command{
		Use:   "board",
		Short: "The project board — published by the pipeline, or served live",
		Long: `The project board.

  anchors board --json     the board in the protocol anchors.board/v1, in any workflow.mode
  anchors board serve      the GitHub board, served live

--json writes the work as one document whatever backend holds it — the local queue and issue
folders, or the GitHub repository's issues —: its tickets (ForgeFed terms; an agent's execution
in A2A's task states), the plans and their phases, and the weighted progress.

A panel that shows the work in hand asks for it alone:

  anchors board --json --open --resolved-since 7d --limit 500

--open keeps the tickets not resolved; --resolved-since adds those resolved in that window
(a duration: 7d, 48h); --limit caps how many: the resolved go first, the longest resolved
first, and an open ticket only when the open ones alone pass the limit — then shared among the
kinds as their numbers are, so no kind is emptied. The board says how many it left out
(anchors:omitted).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !asJSON {
				return cmd.Help()
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			now := time.Now()
			b, err := buildBoardFrom(absRoot, from, now)
			if err != nil {
				return err
			}
			f := boardproto.TicketFilter{Open: open, Limit: limit}
			if resolvedSince != "" {
				d, err := config.ParseWindow(resolvedSince)
				if err != nil {
					return fmt.Errorf("--resolved-since: %w", err)
				}
				f.ResolvedSince = now.Add(-d)
			}
			b.Filter(f)
			return b.Write(os.Stdout)
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the board in the protocol anchors.board/v1")
	cmd.Flags().BoolVar(&open, "open", false, "keep only the tickets not resolved")
	cmd.Flags().StringVar(&resolvedSince, "resolved-since", "", "keep too the tickets resolved within this duration (7d, 48h)")
	cmd.Flags().IntVar(&limit, "limit", 0, "keep at most this many tickets (0: all)")
	cmd.Flags().StringVar(&from, "from", "", "github mode: read the cards from a board.json the collection already wrote (the pipeline's), instead of collecting them again")
	cmd.AddCommand(newBoardServeCmd())
	return cmd
}

func newBoardServeCmd() *cobra.Command {
	var porta int
	var intervalo time.Duration
	var repo string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Bring up the local board, with LIVE state instead of the pipeline snapshot",
		Long: `Brings the board up on a local server, reading the current state from GitHub.

The published board is a SNAPSHOT: the pipeline runs, generates the board.json, publishes. Between one
run and the next what you see is the past — and in a project with many agents delivering,
minutes are enough for the snapshot to lie about who has which card.

  anchors board serve                 # http://localhost:7777
  anchors board serve --port 8080
  anchors board serve --interval 15s  # the floor between two reads

HOW IT STAYS FRESH. The read is INCREMENTAL: it asks GitHub what changed
since the last time, and the cost follows the CHANGE instead of the time. When the incremental
is not available — on the first load, without permission, or with the API refusing — it
FALLS BACK to the full sweep (fallback), which re-reads everything.

The difference matters because of the rate limit: it is 5000 calls/hour shared among all
the project's agents, and a full sweep costs ~15. Reloading every 30s without
incremental would be 1800/hour from the board alone.

The --interval is the FLOOR between two reads, not the frequency: if nothing changed, it does not
re-read. It serves to keep the board from overloading the API when a lot happens at once.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if repo == "" {
				r, err := repoAtual()
				if err != nil {
					return fmt.Errorf("discover the repository: %w\n\n"+
						"declare it with --repo <owner/name> if this directory is not a clone", err)
				}
				repo = r
			}

			html, err := initx.BoardHTML()
			if err != nil {
				return fmt.Errorf("read the board HTML: %w", err)
			}

			f := &boardSource{repo: repo, piso: intervalo}

			mux := http.NewServeMux()
			mux.HandleFunc("/board.json", func(w http.ResponseWriter, r *http.Request) {
				dados, err := f.leia()
				if err != nil {
					// O ERRO VAI PARA O CLIENTE, e não para um log que ninguém lê. Um
					// board que mostra dado velho sem dizer que falhou é a foto de novo,
					// agora sem ninguém saber.
					http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadGateway)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				w.Write(dados)
			})
			// The same live read, in the protocol anchors.board/v1 (BRJSB-B04).
			mux.HandleFunc("/board.v1.json", boardV1Handler(".", f.leia))
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write([]byte(html))
			})

			addr := fmt.Sprintf("localhost:%d", porta)
			fmt.Printf("live board at http://%s\n", addr)
			fmt.Printf("  repository: %s\n", repo)
			fmt.Printf("  floor between reads: %s\n\n", intervalo)
			fmt.Println("Ctrl-C to stop.")
			return http.ListenAndServe(addr, mux)
		},
	}

	cmd.Flags().IntVar(&porta, "port", 7777, "local server port")
	cmd.Flags().DurationVar(&intervalo, "interval", 15*time.Second,
		"floor between two GitHub reads (not the frequency: with no change, it does not re-read)")
	cmd.Flags().StringVar(&repo, "repo", "", "owner/name (default: that of the current clone)")
	return cmd
}

// boardSource guarda a última leitura e decide quando reler.
//
// O estado aqui não é cache por otimização — é o que torna o incremental possível: sem
// guardar "desde quando", não há o que perguntar ao GitHub.
type boardSource struct {
	repo string
	piso time.Duration

	mu      sync.Mutex
	ultimo  []byte
	lidoEm  time.Time
	desdeAt string // o `updatedAt` mais recente que já vimos
}

func (f *boardSource) leia() ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	// O PISO. Sem ele, cada aba aberta do board vira uma leitura — e o rate limit é
	// compartilhado com os agentes que estão trabalhando.
	if f.ultimo != nil && time.Since(f.lidoEm) < f.piso {
		return f.ultimo, nil
	}

	// INCREMENTAL primeiro: só vale a pena se já temos uma base e um "desde quando".
	if f.ultimo != nil && f.desdeAt != "" {
		mudou, err := f.algoMudou()
		if err == nil && !mudou {
			// Nada mudou: devolve o que temos e nem relê. É aqui que o custo deixa de
			// acompanhar o tempo.
			f.lidoEm = time.Now()
			return f.ultimo, nil
		}
		// Erro no incremental NÃO é erro do comando: recua para a varredura completa.
		// É o fallback, e o silêncio aqui é deliberado — quem usa o board quer o board,
		// não um diagnóstico da estratégia de leitura.
	}

	dados, err := coletaCompleta(f.repo)
	if err != nil {
		if f.ultimo != nil {
			// Falhou, mas temos leitura anterior. Devolver o velho calado seria a foto
			// de novo; devolver erro derrubaria um board que estava funcionando. O meio
			// é devolver o velho E dizer que é velho — o HTML mostra o `generated`.
			return f.ultimo, nil
		}
		return nil, err
	}

	f.ultimo = dados
	f.lidoEm = time.Now()
	f.desdeAt = maisRecente(dados)
	return dados, nil
}

// algoMudou pergunta ao GitHub se há issue tocada depois do que já vimos.
//
// Uma chamada, um campo. É a diferença entre custo por MUDANÇA e custo por TEMPO.
//
// PELO REST, COM ORDENAÇÃO EXPLÍCITA, e os dois detalhes são o conserto de um defeito
// medido: o `gh issue list --limit 1` devolve a issue de maior NÚMERO, não a tocada por
// último. Onze cards foram fechados e o board não releu, porque o mais recente por
// número (`#683`, 19:22) era mais velho que o tocado de fato (`#630`, 19:29).
//
// O REST também escapa do limite SECUNDÁRIO do GraphQL, que derruba o `gh issue list`
// enquanto `gh api rate_limit` ainda reporta a cota cheia — medido neste projeto com
// nove agentes, e o motivo de o board ter ficado sem dado antes.
func (f *boardSource) algoMudou() (bool, error) {
	out, err := exec.Command("gh", "api",
		"/repos/"+f.repo+"/issues?state=all&labels=anchors&sort=updated&direction=desc&per_page=1",
		"--jq", ".[0].updated_at // \"\"").Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) > f.desdeAt, nil
}

// maisRecente extrai o `updated` mais novo do board, que vira o "desde quando" seguinte.
func maisRecente(dados []byte) string {
	var b struct {
		Items []struct {
			Updated string `json:"updated"`
		} `json:"items"`
	}
	if json.Unmarshal(dados, &b) != nil {
		return ""
	}
	maior := ""
	for _, i := range b.Items {
		if i.Updated > maior {
			maior = i.Updated
		}
	}
	return maior
}

// repoAtual descobre `dono/nome` pelo clone, para o comando funcionar sem flag.
func repoAtual() (string, error) {
	out, err := exec.Command("gh", "repo", "view", "--json", "nameWithOwner",
		"--jq", ".nameWithOwner").Output()
	if err != nil {
		return "", err
	}
	r := strings.TrimSpace(string(out))
	if r == "" {
		return "", fmt.Errorf("`gh` did not return the repository")
	}
	return r, nil
}

// coletaCompleta monta o board inteiro — a varredura que o fallback usa.
//
// Ela chama o MESMO `gh issue list` do pipeline, com o mesmo `--jq`: o contrato do
// `board.json` é único, e duas implementações dele divergiriam no primeiro campo novo.
func coletaCompleta(repo string) ([]byte, error) {
	jq, err := initx.BoardCollectJQ()
	if err != nil {
		return nil, err
	}

	// PELO REST, e não pelo `gh issue list`.
	//
	// O porcelain vai por GraphQL, cujo limite SECUNDÁRIO derruba a consulta enquanto o
	// `gh api rate_limit` ainda reporta cota cheia. Medido neste projeto com nove agentes:
	// o board ficou sem dado nenhum, servindo só o erro, enquanto o REST respondia
	// normalmente a tudo.
	//
	// O REST nomeia os campos em snake_case (`updated_at`, `created_at`, `closed_at`) e
	// não traz `comments` embutido — o jq do pipeline espera camelCase e a lista de
	// comentários. A ponte abaixo renomeia e injeta `comments: []` para o contrato
	// continuar o mesmo.
	//
	// OS COMENTÁRIOS DOS ABERTOS VÊM POR GRAPHQL, em lote.
	//
	// Isto injetava `comments: []` fixo, e o custo era o `owner`/`ownership` — que saem do
	// comentário `anchors-owner:`. Sem eles o board não mostrava de quem é o card, e a
	// modal (que também lê comentário) abria vazia.
	//
	// A razão original era boa: buscar comentário por REST é uma chamada POR CARD, e com
	// centenas de cards isso é lento e bate no limite. Mas o GraphQL traz issue COM
	// comentários numa chamada só — medido: 3 issues com os últimos comentários de cada
	// numa requisição.
	//
	// SÓ OS ABERTOS, e é o que torna o custo aceitável: o `owner` de um card fechado não
	// interessa a ninguém, e os abertos são uma fração do total (medido: 87 de 421).
	//
	// FALHA AQUI NÃO DERRUBA O BOARD. Se o GraphQL recusar — é o limite secundário que
	// motivou o REST —, os comentários ficam vazios e o board serve o resto. Um board sem
	// o dono continua sendo melhor que um board sem nada.
	// O MAPA DOS COMENTÁRIOS entra como a variável `$coment` da expressão, no mesmo
	// formato que o `--slurpfile` do jq entregava: um array com o objeto dentro, daí o
	// `[0]` na expressão.
	comentarios := []any{map[string]any{}}
	if m := commentsOfOpenCards(repo); m != "" && m != "{}" {
		var v any
		if json.Unmarshal([]byte(m), &v) == nil {
			comentarios = []any{v}
		}
	}
	ponte := `[.[] | select(.pull_request == null) | {
	    number, title, url, body, labels, author: .user,
	    updatedAt: .updated_at, createdAt: .created_at, closedAt: .closed_at,
	    comments: ($coment[0][.number|tostring] // [])
	  }] | ` + jq

	// O `--paginate` sem `--jq` devolve os arrays de cada página concatenados
	// (`[...][...]`), que não é JSON válido. O `--slurp` os juntaria, mas o `gh` recusa
	// combiná-lo com `--jq`. A saída é pedir o cru e costurar aqui.
	cru, err := exec.Command("gh", "api", "--paginate",
		"/repos/"+repo+"/issues?state=all&labels=anchors&per_page=100").Output()
	if err == nil {
		// A MESMA expressão do pipeline, executada aqui dentro (gojq, o jq em Go que o
		// próprio `gh` usa). Chamava o binário `jq`, e ele não vem com o git nem com o
		// `gh`: sem ele instalado o board caía com "exec: jq not found", em qualquer
		// sistema. O contrato do `board.json` continua sendo um só.
		var itens []byte
		itens, err = runBoardJQ("add | "+ponte, "["+strings.ReplaceAll(string(cru), "][", ",")+"]", comentarios)
		if err == nil {
			items := strings.TrimSpace(string(itens))
			if items == "" || items == "null" {
				items = "[]"
			}
			return montaBoard(items, time.Now()), nil
		}
		return nil, fmt.Errorf("filter the board: %w", err)
	}
	var out []byte
	if err != nil {
		var stderr string
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = strings.TrimSpace(string(ee.Stderr))
		}
		return nil, fmt.Errorf("collect from GitHub: %w%s", err, func() string {
			if stderr != "" {
				return "\n  " + stderr
			}
			return ""
		}())
	}

	items := strings.TrimSpace(string(out))
	if items == "" {
		items = "[]"
	}
	return montaBoard(items, time.Now()), nil
}

// montaBoard wraps the items in the `board.json` envelope.
//
// `takenAt` IS THE PIPELINE'S FIELD. Only `generated` was here, and the page reads
// `takenAt`: the local board's header said "foto de Invalid Date". `generated` stays for
// whoever already read it.
//
// `live: true` tells the page this data is LIVE. The agent filter measures "active in the
// last 30 min" from the snapshot, because the published one can be hours old. Here that
// would be wrong: the floor and the incremental hand back the same read for minutes while
// nothing changes, and its stamp would age without the data aging. Counting from the stamp
// would drop agents who are still working; the page counts from now instead.
func montaBoard(items string, agora time.Time) []byte {
	t := agora.UTC().Format(time.RFC3339)
	return []byte(fmt.Sprintf(`{"generated":%q,"takenAt":%q,"live":true,"items":%s}`, t, t, items))
}

var _ = os.Getenv // mantém o import quando o corpo muda

func commentsOfOpenCards(repo string) string {
	partes := strings.SplitN(repo, "/", 2)
	if len(partes) != 2 {
		return "{}"
	}
	q := `query($owner:String!,$name:String!,$cursor:String){
	  repository(owner:$owner,name:$name){
	    issues(first:100,states:OPEN,labels:["anchors"],after:$cursor){
	      pageInfo{hasNextPage endCursor}
	      nodes{number comments(last:30){nodes{body}}}
	    }
	  }
	}`
	acc := map[string][]map[string]string{}
	cursor := ""
	for i := 0; i < 10; i++ { // teto: 1000 cards abertos é muito além do real
		argv := []string{"api", "graphql", "-f", "query=" + q,
			"-F", "owner=" + partes[0], "-F", "name=" + partes[1]}
		if cursor != "" {
			argv = append(argv, "-F", "cursor="+cursor)
		}
		out, err := exec.Command("gh", argv...).Output()
		if err != nil {
			// PARCIAL VALE MAIS QUE NADA: se a segunda página falhar, o board mostra o
			// dono dos cards da primeira em vez de nenhum.
			break
		}
		var resp struct {
			Data struct {
				Repository struct {
					Issues struct {
						PageInfo struct {
							HasNextPage bool   `json:"hasNextPage"`
							EndCursor   string `json:"endCursor"`
						} `json:"pageInfo"`
						Nodes []struct {
							Number   int `json:"number"`
							Comments struct {
								Nodes []struct {
									Body string `json:"body"`
								} `json:"nodes"`
							} `json:"comments"`
						} `json:"nodes"`
					} `json:"issues"`
				} `json:"repository"`
			} `json:"data"`
		}
		if json.Unmarshal(out, &resp) != nil {
			break
		}
		for _, n := range resp.Data.Repository.Issues.Nodes {
			lista := make([]map[string]string, 0, len(n.Comments.Nodes))
			for _, c := range n.Comments.Nodes {
				lista = append(lista, map[string]string{"body": c.Body})
			}
			acc[fmt.Sprintf("%d", n.Number)] = lista
		}
		if !resp.Data.Repository.Issues.PageInfo.HasNextPage {
			break
		}
		cursor = resp.Data.Repository.Issues.PageInfo.EndCursor
	}
	if len(acc) == 0 {
		return "{}"
	}
	b, err := json.Marshal(acc)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// runBoardJQ runs a jq expression over a JSON document, with `$coment` bound, and returns
// its single result as JSON.
func runBoardJQ(expr, input string, coment any) ([]byte, error) {
	q, err := gojq.Parse(expr)
	if err != nil {
		return nil, err
	}
	code, err := gojq.Compile(q, gojq.WithVariables([]string{"$coment"}))
	if err != nil {
		return nil, err
	}
	var doc any
	if err := json.Unmarshal([]byte(input), &doc); err != nil {
		return nil, fmt.Errorf("the pages from GitHub are not JSON: %w", err)
	}
	v, ok := code.Run(doc, coment).Next()
	if !ok {
		return nil, nil
	}
	if e, isErr := v.(error); isErr {
		return nil, e
	}
	return json.Marshal(v)
}

// boardV1Handler serves the live read in the protocol anchors.board/v1: the cards read is
// converted with the plans, phases and progress of the project at root. A read that fails is
// the error, given to the client.
func boardV1Handler(root string, read func() ([]byte, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dados, err := read()
		var b *boardproto.Board
		if err == nil {
			b, err = buildBoardWith(root, func(string) ([]byte, error) { return dados, nil }, time.Now())
		}
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = b.Write(w)
	}
}
