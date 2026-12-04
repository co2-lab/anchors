<!-- @anchors
  code: USDCS
  layer: doc
-->

# Usando o Anchors

> Documentação de USO. O `README.md` e os 11 documentos de pilar (`SPEC.md`,
> `QUALITY.md`, `TRACEABILITY.md`…) explicam o CONCEITO — por que o framework existe e
> como ele pensa. Este arquivo explica o que você faz na prática: que arquivos o projeto
> precisa ter, o que cada um contém, e o que cada gate cobra.
>
> Ele nasceu de uma falha concreta: uma sessão de trabalho travou por não saber o formato
> de uma spec. A informação existia — em `anchors new spec --list-sections` e na mensagem
> de erro de um gate — mas nada apontava para lá, e o guide embutido chegava a instruir a
> descobrir errando ("rode `anchors check`; se reprovar, a mensagem diz o formato").
> Documentação atrás de subcomando só é achada por quem já sabe que ela existe.

## 1. Os arquivos que o projeto precisa ter

| arquivo | quem escreve | serve para |
| --- | --- | --- |
| `PROJECT.md` | o agente, entrevistando você (`anchors guide project`) | o resumo TÉCNICO do projeto: stack, paradigma, estrutura macro, extensões, indentação, ferramental. Lido antes de escrever cada arquivo |
| `INSIGHTS.md` | o mesmo, na mesma passada | a transcrição da entrevista: cada pergunta, cada resposta, e o que foi DESCARTADO e por quê |
| `anchors.yaml` | `anchors init` (e você refina) | declara as CAMADAS (que arquivo é o quê), os GATES ligados, e o dialeto do projeto |
| `anchors.graph.yaml` | `anchors map build` | o mapa: quem depende de quem. Gerado, versionado, nunca editado à mão |
| `guides/*.md` | você | a régua de cada artefato. O `init` semeia `HEADER_GUIDE.md` e `SPEC_GUIDE.md` |
| `<Unidade>.spec.md` | você (via `anchors new spec`) | o que a unidade faz, com cada regra catalogada e identificada |
| `<Unidade>.feature` | você (via `anchors new feature`) | os cenários de comportamento, cada um citando o código da regra |
| `<Unidade>.test.*` | você | a prova executável, citando o código no nome do caso |
| `.anchors/` | o CLI | fila de trabalho, espelho da última verificação, issues. Não versionado |

A UNIDADE é `spec` + `feature` + `test` amarradas pelo mesmo código de identidade. É o que
permite perguntar "esta regra tem cenário? tem teste? o teste passou?" sem ler o código.

## 2. Começando num projeto

**Projeto que ainda NÃO existe** (diretório vazio): antes de tudo, há a fase DESCOBRIR.
O `anchors init` INFERE a Estrutura do que está no disco — num diretório vazio não há o
que inferir. Então o agente que opera o Anchors lê `anchors guide project` e entrevista
você em cinco etapas (propósito e forma → linguagem → arquitetura e paradigma → estrutura
macro e convenções → ferramental e formatação), uma pergunta por vez. No fim ele escreve
`PROJECT.md` (as decisões) e `INSIGHTS.md` (a transcrição, com o que foi descartado).
Só então o `init` tem o que perguntar — e você responde com o que está no PROJECT.md.

```sh
anchors init          # perguntas → anchors.yaml + guides semeados (precisa de terminal)
anchors map build     # constrói o mapa; TODO arquivo novo só existe para os gates depois disto
anchors check --all   # roda os gates sobre tudo
anchors doctor        # saúde sistêmica: órfãos, camadas frouxas, arestas mortas
```

Num projeto que JÁ EXISTE, não tente conformar tudo de uma vez. Ligue os gates de
ESTRUTURA primeiro (eles medem o código como está, sem exigir spec), deixe os de unidade
informativos, e promova conforme as specs nascem. Ligar tudo de uma vez produz centenas de
issues no primeiro dia e ninguém lê a lista.

## 3. Escrevendo uma spec

Não escreva do zero — o CLI emite o esqueleto já conforme:

```sh
anchors new spec <Nome> --out <caminho>/<Nome>.spec.md
anchors new spec --list-sections     # as 25 seções, com QUANDO usar cada uma
```

Uma regra é **catalogada** quando tem código E lugar estruturado. Menção solta em prosa
não conta:

```md
### LOGIX-B01 — descrição da regra        <- cabeçalho (preferido)
| `LOGIX-B02` | descrição |               <- linha de tabela
- **LOGIX-B03** descrição                 <- bullet-negrito
```

A LETRA diz a natureza da regra (`S` estado, `A` ação, `V` validação, `R` permissão, `X`
restrição…). O projeto declara as suas em `rule_types`; sem declaração valem as canônicas.
O COMPRIMENTO do código é do projeto (`code_lengths`) — 4, 5, ou os dois durante uma
migração.

## 4. Os gates

Um gate CONFRONTA dois artefatos e devolve um veredito. **Bloqueante** barra a promoção;
**informativo** registra e não barra (é a maturação: liga-se informativo, promove-se depois).

Quatro vereditos, e a diferença importa:

- **✓ passou** — confrontou e está conforme.
- **✗ reprovou** — vira issue. Bloqueante: barra.
- **⚠ divergiu** — olhou, algo não bate, mas não barra.
- **~ indeterminado** — o gate rodou e NÃO TEVE O QUE MEDIR. Não é aprovação: é
  cobertura que não existe. Um projeto sem specs tem quase tudo aqui.

### Referência

| `cenario-identidade` | dois cenários da MESMA feature não podem ter o mesmo código |
| `cenario-letra-declarada` | a letra do código de cenário existe no vocabulário |
| `cenario-tipo-alinhado` | a tag de natureza do cenário concorda com a letra do código |
| `code-reference-valid` | um código citado por uma spec precisa EXISTIR |
| `codigo-catalogado` | o que o código EXPORTA precisa estar na spec — ou dispensado nele |
| `contract-status-declared` | a tabela "Contrato de Saída" de uma spec de INTERFACE |
| `count-honored` | um NÚMERO que a spec afirma sobre o código precisa bater com o código |
| `coverage-delta` | a cobertura de linha deste nó de código CAIU desde a ingestão |
| `domain-declared` | a seção `## Domínio` declara o que a unidade ACEITA — e quem garante |
| `evidence-fresh` | o placar deste teste vale contra o código de HOJE |
| `guide-has-checklist` | um GUIDE de governança deve destilar suas regras em PONTOS DE |
| `has-code` | o arquivo carrega um código de cenário (a identidade). Sem código, a |
| `header-conforme` | o arquivo tem o BLOCO DE CABEÇALHO do Anchors (`@anchors`) com o |
| `layer-boundary` | uma camada não alcança o que não é dela |
| `line-coverage` | a cobertura de linha do nó de código está >= 70%? (limiar fixo por |
| `mock-carimbado` | o dublê carrega a marca do trecho que ele substitui, e o gate |
| `mock-tipado` | todo dublê de teste precisa DERIVAR do módulo que substitui |
| `mutation-score` | dos mutantes que rodaram neste arquivo, o teste matou o suficiente? |
| `non-empty` | o arquivo não é vazio nem só espaço. Trivial, mas pega placeholders |
| `obligation-honored` | confronta as OBRIGAÇÕES TRANSVERSAIS declaradas (`obligations:` |
| `open-questions-resolved` | uma spec com pergunta em aberto NÃO está pronta para implementar |
| `pagination-honored` | uma função que promete devolver um CONJUNTO ("liste todos", "os |
| `placeholder-preenchido` | o esqueleto que o `anchors new` emite tem de ser PREENCHIDO |
| `plan-seeds-valid` | um PLANO semeia artefatos (as specs que vão nascer). Este gate |
| `prova-cruza-fronteira` | quando uma REGRA afirma relação com outra unidade — "espelha |
| `ref-resolves` | o `ref:` de um artefato aponta para a spec que REALMENTE o descreve |
| `region-pair-honored` | toda região aberta fecha, e fecha com o próprio código |
| `regra-implementada` | a spec cataloga regras; o código tem de mostrar que as realizou |
| `route-declared` | uma spec de TELA (layer: screen) declara COMO se chega até ela — a |
| `route-exists` | a rota que a spec DECLARA tem de existir no app |
| `scenario-asserts` | o passo de RESULTADO de um cenário precisa afirmar um resultado |
| `scenario-coverage` | cada código de cenário que a spec DECLARA tem um teste que |
| `sibling-guard` | funções IRMÃS (exportadas do mesmo módulo, recebendo o mesmo |
| `spec-feature-match` | todo REQUISITO declarado na spec tem ao menos um CENÁRIO na feature |
| `spec-sections` | uma spec deve CATALOGAR ao menos uma regra/estado com código — o |
| `teste-rastreavel` | um teste ligado a uma feature precisa DIZER o que prova |
| `tests-pass` | o nó de teste tem 0 falhas (do resultado de execução ingerido)? |
| `trigger-declared` | um gatilho de obrigação CITADO tem de existir |
| `no-duplication` | nenhum arquivo de código tem bloco copiado de outro lugar — lê o relatório do jscpd e dá um veredito por arquivo, nomeando o outro lado de cada clone; a calibragem é o `.jscpd.json` (`minLines`, `ignore`, `threshold`) |
| `header-valid` | o header `@anchors` da spec e da feature carrega a identidade do artefato |
| `unit-complete` | uma spec de camada REGIDA precisa das três peças que a realizam — |
| `updated-at-atual` | o `updated_at` do header bate com a data do ÚLTIMO COMMIT que |
| `vr-baseline` | o cenário de regressão VISUAL prometido tem imagem de referência |
| `test-level-codes` | cada cenário referencia só códigos que o seu nível de teste aceita (`levels` do próprio gate: `allow`/`exclude`) |

Gates externos (`run:`) chamam a ferramenta do seu stack (`tsc`, `eslint`, `go vet`) — o
Anchors não reimplementa o que a ferramenta já faz, só lê o veredito. O `scope:` decide se
o comando roda por arquivo (`node`), com os arquivos como argumento (`batch`) ou uma vez
sobre o projeto (`project`).

### Gates GENÉRICOS (você declara quantos quiser)

Os da tabela acima são canônicos: perguntam a mesma coisa em todo projeto. Alguns gates,
porém, **só existem depois que você diz o que confrontar** — e por isso não têm entrada
fixa no catálogo. Você declara um por assunto, cada um com o seu `id`.

#### `marker-parity` — a mesma regra nas duas pontas

A classe de defeito é o **de-para que se desfaz de um lado só**. Uma regra que vive em
dois lugares — a promessa na interface e o cumprimento no servidor — não tem como ser
conferida por nenhum gate de arquivo: cada lado, olhado sozinho, está impecável. O que
falha é a **relação**, e ela some sem deixar erro.

O caso real que o originou: uma página pública lista o que será apagado quando o titular
pede exclusão de dados, e o backend apaga. As duas listas nasceram juntas e nada as ligava.
Se um escopo passasse a apagar mais (ou menos), a página seguiria exibindo a versão antiga
— e o titular consentiria com base nela.

```yaml
gates:
  - name: paridade-exclusao-de-dados
    id: data-purge-parity           # ÚNICO — é por ele que se cita e se dispensa
    check: marker-parity
    scope: project
    blocking: true
    marker_prefix: data-purge-rule  # o prefixo das marcações
    marker_count: 2                 # quantas ocorrências cada regra precisa ter
    marker_scopes:                  # e ONDE elas têm de estar (uma por escopo)
      - apps/site/**
      - packages/backend/**
```

E no código, dos dois lados:

```ts
// @data-purge-rule-conta-completa: o que a página promete apagar
```

```ts
// @data-purge-rule-conta-completa: o que o handler de fato apaga
```

O que vem **depois do prefixo** é o nome da regra, e é ele que emparelha as pontas. O
sufixo é livre (letras, dígitos, `-`, `_`) e a marcação pode ser seguida de `:` e da prosa
que explica.

Três cuidados que o gate já toma por você:

- **`marker_scopes` não é enfeite.** Sem ele o gate só conta, e duas marcações do
  **mesmo lado** somariam 2 — exatamente o caso que ele existe para pegar. Com escopos,
  a pergunta passa a ser "cada lado tem a sua?", e o laudo **nomeia** o lado que faltou.
- **Ausência total não aprova.** Um prefixo que não aparece em lugar nenhum devolve
  indeterminado, não ✓ — é quase sempre erro de digitação na declaração, e aprovar ali
  faria o gate parecer vigilante sem vigiar nada.
- **Regra órfã também reprova.** Se a regra foi apagada de um lado e esquecida no outro,
  o gate acusa — some tanto o que falta quanto o que sobra.

Declare **um gate por assunto**: `data-purge-parity`, `pricing-parity`,
`consent-parity`. Cada um com o seu prefixo e o seu `id`, porque é pelo `id` que o
relatório os distingue e que uma dispensa atinge um sem derrubar os outros.

### Contratos (OpenAPI, GraphQL, banco)

O contrato é uma camada cujo arquivo o Anchors lê como YAML/JSON — ou pelo JSON que um
`converter` imprime — e cujos itens (operações, schemas, tabelas) ganham código, versão e
revisão próprios. O código se liga a ele por anotações em comentário, com os nomes do OpenAPI;
o Anchors não lê sintaxe de linguagem nenhuma.

```yaml
layers:
  api-contract:
    kind: contract
    pattern: "contracts/*.openapi.yaml"
    headless: true
    mode: contract                       # spec | contract | code (com generate:) | none
    items:
      - { kind: operation, select: "paths.*.*", name: operationId, code: x-anchors-code,
          version: x-anchors-version, serves: x-anchors-serves }
      - { kind: schema, select: "components.schemas.*", name: $key, code: x-anchors-code,
          version: x-anchors-version, fields: properties }
  graphql:
    kind: contract
    pattern: "amplify/schema.graphql"
    headless: true
    converter: "node scripts/graphql-to-json.mjs"   # o SDL no stdin, JSON no stdout
    items:
      - { kind: type, select: "types.*", name: name, fields: fields, twin: schema }
```

```ts
// @schema: OrgCredits properties=2
export interface OrgCredits {
  orgId: string        // @property: orgId
  balance: number      // @property: balance
}
// @schema-end: OrgCredits

// @operationId: getOrgCredits            ← o handler
// @operationId: getOrgCredits@1.1.0      ← a chamada do cliente, na versão que aceita
```

Os gates: `schema-bound`, `operation-implemented`, `contract-version-bumped` (patch = só o
handler; minor = qualquer mudança de payload; major = reformulação), `client-version-current`,
`version-tested`, `contract-generated`, `twins-agree`, `workflow-of-scenario`. Para adotar aos
poucos, a camada aceita `severity: { fail: inform }`.

### Arquitetura (C4) e decisões (ADRs)

A spec de arquitetura é uma spec como as outras, com o nível C4 no cabeçalho e as tabelas de
onde o diagrama sai. Uma só ou várias — cada filha diz o que detalha:

```markdown
<!-- @anchors
  code: ARQSY
  c4-level: 1-2
  c4-element: software-system
-->
## Containers
| Container | Tecnologia | Camadas | Dados que possui |
| app | React Native | screen | — |
| backend | Lambda | handler | dynamodb:Credits |

## Relações
| De | Para | Protocolo | Operação |
| app | backend | HTTPS | getCredits |
```

Com `architecture_mode: spec`, as páginas C4 e o DSL do Structurizr (`{{ c4dsl "Sistema" }}` num
template) saem das specs; `none` e `dsl` confrontam as specs com `containers:` ou com um workspace.

ADRs e decisões são registros numa camada do seu tipo, com o padrão dos códigos do projeto:

```yaml
layers:
  adrs:      { kind: adr,      pattern: "docs/adr/[0-9]*.md", code_pattern: 'ADR-\d{4}' }
  decisions: { kind: decision, pattern: "docs/decisoes.md",   code_pattern: 'D-\d+', statuses: { aceita: accepted } }
```

O código cita a decisão que realiza escrevendo o código dela (`// D-14: lote de 100`). Os gates:
`architecture-tree`, `layer-in-container`, `relationship-honored`, `component-specified`,
`api-on-relationship`, `data-ownership`, `containers-agree`, `record-code-unique`,
`record-shape`, `record-cited-exists`, `record-cited-superseded`, `record-history-kept`,
`decision-realised`.

Uma decisão comparada por critérios guarda a matriz no próprio ADR, num bloco ` ```radar `
(escala, critérios com peso, opções com nota e evidência, veto, escolha, ajustes, `decisive:`,
`svg:` e `revisions:`). `anchors radar` escreve a tabela entre `<!-- radar:start -->` e
`<!-- radar:end -->` e o gráfico em `svg:`, nas palavras do `lang` do projeto; `anchors radar
--recalc` diz, sem escrever nada, quais decisões tiveram o vencedor mudado e quem as cita. Os
gates: `matrix-floor`, `radar-rendered`, `matrix-fragile`, `matrix-history`,
`matrix-honours-guide` (julgamento contra o guia de método do módulo) e `matrix-guide-shape`.

Um registro diz como é medido e quando é revisitado, e o código marca onde mora o valor que uma
decisão fixou — sempre por anotação com o código do registro:

```markdown
| RNF-02 | 50 req/s | <!-- @measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50 --> |
| D-18 | Espera de 1 a 60 s | <!-- @trigger: D-18 report=load/lag.json field=lag_seconds > 60 --> |
| ADR-0003 | … | <!-- @trigger: ADR-0003 judged --> |
```

```go
// @param: D-14=100
const batchSize = 100
```

A camada de requisitos diz quais códigos precisam de medida e quais um cenário aceita:
`measured: 'RNF-\d+'`, `accepted: 'RF-\d+'`. Os gates: `requirement-evidenced` (relatório
presente, mais novo que a última mudança de quem cita o requisito, e dentro da meta),
`requirement-accepted` (uma feature cita o RF), `trigger-fired` (o gatilho mensurável que vale
manda revisitar), `trigger-judged` (julgamento) e `decision-parameter` (o valor do `@param` é o
do registro e o da linha marcada: ajustar o número e esquecer o registro diverge). Um ADR que
governa uma camada (`governs`) é conferido pelo julgamento que já existe para guias.

### Módulo de risco

Riscos, ameaças e vulnerabilidades são registros em tabelas no formato do projeto. A camada diz o
cabeçalho de cada campo (`columns:`) e, conforme o tipo, a escala em palavras (`scale:`), a
exposição a partir da qual um risco aberto precisa de resposta (`respond_at:`), os papéis que
podem ser donos (`owners:`), as severidades (`severities:`) e o prazo de cada uma em dias
(`deadlines: { critical: 7d, high: 30d }`). Os gates: `risk-exposure-computed`, `risk-owned`,
`risk-responded`, `risk-accepted-decided`, `threat-controlled`, `vulnerability-deadline` e
`data-class-honoured` (julgamento sobre a tabela de classes de dado, `kind: data-class`).
`anchors module show risk` imprime o bloco que adota o módulo.

## 5. O ciclo de trabalho

```
(descobrir) → plano → spec → código+feature → teste → confronto
```

O `descobrir` entre parênteses roda UMA vez, só em projeto novo: é o que fixa a linguagem,
o paradigma e as convenções antes de o primeiro plano decidir quais specs nascem.

Cada passo produz o artefato que o próximo confronta. O `anchors watch` enfileira o
próximo passo a cada arquivo salvo; `anchors next` puxa da fila e `anchors done` fecha.
Com `workflow.mode: github`, a fila são as issues do repositório (ver `WORKFLOW.md`).

Para confrontar tudo o que o ramo mudou desde que saiu da base, rode `anchors check --base auto`.
A base é a que o pull request nomeia, ou senão a que o `branch_flow:` dá ao ramo; se forem várias, vale a
de onde o ramo saiu, que é a com menos commits desde o merge base. A CI, o hook e um disparo
avulso medem assim o mesmo recorte. A base é lida de `origin/`, e por isso o checkout da CI precisa do
histórico (`fetch-depth: 0`).

### Medições em JSON

`anchors check --json` e `anchors doctor --json` escrevem o resultado num documento versionado
(`anchors.check/v1`, `anchors.doctor/v1`), no mesmo envelope do board: nome e versão do contrato e a
hora. O check traz o escopo, se os gates bloqueantes passaram, as contagens de cada gate e cada
veredito que não é passe; o doctor, o tamanho do mapa e cada achado com a severidade. O texto vai para
o stderr, e o código de saída do check continua 1 quando um gate bloqueante falha.

### Pedir uma atividade

`anchors next --prefer <card>` diz qual trabalho o agente prefere: no modo github, o número do card
(`#12`) ou o código da unidade; na fila local, o id da tarefa ou o arquivo dela. Quem decide continua
sendo o pipeline de claim (ou a fila): ele entrega o card pedido quando pode ser entregue — livre, sem
bloqueio, sem esperar uma pessoa, com o `needs:` cumprido — e, se não puder, o próximo pela ordem de
sempre, dizendo por quê. O card que o agente já tem continua vindo antes. Um pipeline semeado antes
desta versão não aceita a preferência: o `next` pede sem ela e avisa; `anchors doctor --fix` o
atualiza.

Para pedir só aquela atividade, `anchors next --only <card>`: ela é entregue ou o pedido é recusado,
sem reservar outra no lugar, e o JSON traz o motivo em `refusal` (outro agente tem, está bloqueada,
não está disponível, ou o agente já tem outro card).

### O board em um formato só

`anchors board --json` escreve o trabalho do projeto no protocolo `anchors.board/v1`, igual em
qualquer `workflow.mode`. Os tickets vêm da fila local e das pastas de issues, ou dos cards do
repositório no modo github. Junto vêm os planos do mapa, as fases de cada um com as dependências, e
o progresso ponderado. Os termos de ticket são os do ForgeFed (`assignedTo`, `isResolved`,
`dependsOn`), e a execução de um agente usa os estados de tarefa do A2A (`submitted`, `working`,
`input-required`, `completed`). O que é do Anchors (coluna, tipo, código, fase, gate) leva o prefixo
`anchors:`.

As ações respondem no mesmo protocolo com `--json`: `anchors next --json` (o claim: o ticket
entregue, ou nenhum, e se a preferência foi atendida), `anchors release <tarefa|#card> --reason …
--json` (devolve o trabalho que o agente tem: na fila local a tarefa volta a pendente; no github o
card recebe o `anchors-owner: (liberado)`) e `anchors deliver … --json` (onde a entrega foi
registrada). O texto para quem lê vai para o stderr.


## 6. Quando algo não bate

| sintoma | o que é |
| --- | --- |
| `não é regido pela Estrutura` | o arquivo não casa nenhuma camada do `layers:` — declare a camada ou é arquivo que não deveria estar ali |
| gate `~` em tudo | falta o artefato do outro lado da relação (spec sem feature, feature sem teste) |
| `X gate(s) declarado(s) sem nada para medir` | o `on:` do gate não casa nenhum nó — crie o artefato ou remova o gate |
| `evidência VENCIDA` | o teste passou contra código que já mudou. Rode de novo |
| mapa DESATUALIZADO | `anchors map build` — os gates leem o mapa, não o disco |

Nunca "conserte" fazendo a âncora mentir sobre o código. Se o código diverge da spec, ou o
código está errado (corrija), ou a spec envelheceu (atualize — e isso pode gerar trabalho
novo, que é informação, não obstáculo).
