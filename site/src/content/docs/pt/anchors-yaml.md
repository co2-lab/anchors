---
title: O anchors.yaml
description: "A referência completa do arquivo de configuração — o que cada bloco decide, e por quê."
---

O `anchors.yaml` é onde o projeto declara **as suas próprias regras**. O Anchors
não traz um padrão embutido de como o seu código deve ser organizado — ele traz
o mecanismo, e este arquivo diz como aplicá-lo aqui.

Você não escreve este arquivo do zero: `anchors init` o gera por perguntas e
respostas, lendo as pastas do próprio projeto como camadas e a linguagem como dialeto — sem propor estrutura.

> **Chave desconhecida é ERRO, não silêncio.** O Anchors recusa carregar um
> `anchors.yaml` com uma chave que não conhece, dizendo o nome e a linha.
>
> O motivo veio de uma medição: um bloco escrito com `guide:`/`tags:` em vez de
> `from:`/`governs:` foi silenciosamente descartado, o `map build` respondeu
> "222 nós, 0 arestas" e o trabalho seguiu por um dia achando que o projeto não
> tinha relações. Um erro com a linha custa um minuto; um mapa vazio sem
> explicação custa uma sessão.

## O esqueleto

```yaml
version: 9

layers:      # QUAIS arquivos o Anchors rege, e o que cada um é
derived:     # como achar o código/feature/teste de uma spec
governs:     # quais guias regem quais arquivos
boundaries:  # quem pode importar quem
gates:       # o que é confrontado, e o que barra
workflow:    # onde o trabalho vive (local ou GitHub)
```

Só `version` e `layers` são obrigatórios. O resto entra conforme o projeto
precisa.

`min_version: 0.2.71` — o Anchors mais antigo que lê este arquivo. Cada versão pode
trazer uma chave nova, e um binário mais velho recusa o arquivo que a usa ("field … not
found"). Com o piso declarado, o binário mais velho pede para ser atualizado. Suba o piso
quando começar a usar uma chave que as notas de versão introduzem.

---

## `layers` — o que o Anchors rege

É o bloco mais importante, e o único sem o qual nada funciona. Ele responde:
**quais arquivos deste repositório são regidos, e o que cada um é.**

```yaml
layers:
    spec:
        pattern: '**/*.spec.md'
        kind: spec
        tags: [spec]
    shared:
        pattern: 'packages/shared/**/*.ts'
        kind: code
        tags: [shared, contrato]
    test:
        pattern: '**/*.test.*'
        kind: test
```

| campo | o que decide |
| --- | --- |
| `pattern` | o glob que reconhece os arquivos da camada |
| `kind` | `spec` · `feature` · `test` · `code` · `doc` · `guide` · `plan` |
| `tags` | rótulos livres, usados por `governs` para mirar grupos |
| `exclude` | globs a excluir (derivados que casam o glob amplo) |
| `regime` | `comportamental` · `declarativo` · `misto` — o que se espera daquela camada |
| `priority` | desempate declarado quando dois patterns casam o mesmo arquivo |
| `code_prefix` | prefixo de módulo no código de identidade |

**Um arquivo fora de toda camada é invisível ao Anchors.** Nenhum gate o
confronta, ele não entra no mapa, e o pipeline certifica trabalho que ninguém
verificou. Se você criar um arquivo de configuração novo (um `stryker.config.js`,
por exemplo) e o `check` reclamar que ele "não é regido", é este bloco que
precisa aprendê-lo.

### `priority`, e quando você vai precisar dele

Quando dois patterns casam o mesmo arquivo, o Anchors desempata pelo comprimento
do pattern — uma heurística que mede verbosidade, não precisão. Ela já
classificou errado: um pattern com muitas alternativas venceu outro que apontava
para um subconjunto seu.

Declare `priority` quando ela errar. O `check` avisa onde decidiu sozinho.


### `support` — arquivos de uma camada de teste que não são testes

O pattern de uma camada de teste costuma pegar arquivos que servem aos testes sem ser
testes: sub-flows que outros flows chamam (`runFlow`), agregadores de suíte, arquivos de
helper. Liste-os:

```yaml
layers:
  e2e-flow:
    pattern: "apps/mobile/.maestro/**/*.yaml"
    kind: test
    support: ["apps/mobile/.maestro/utils/**", "apps/mobile/.maestro/suites/**"]
```

Eles continuam no mapa, então mudar um helper ainda alcança todo teste que o usa. Os gates
que julgam um teste como teste ([`tests-pass`](/pt/docs/gates///tests-pass/), `test-feature-match`, [`test-traceable`](/pt/docs/gates///test-traceable/))
os pulam, e eles não contam como teste que nomeia um cenário.

---

## `derived` — como achar as peças de uma unidade

A doutrina diz que da spec nascem o código, a feature e o teste. Este bloco diz
**onde procurá-los**.

```yaml
derived:
    anchor: spec
    files:
        code: '{{dir}}/{{name}}.ts'
        feature: '{{dir}}/{{name}}.feature'
        test: '{{dir}}/{{name}}.test.ts'
```

É por convenção de nome: a spec `AreaStatus.spec.md` procura um `AreaStatus.ts`
ao lado. É o que faz a unidade ser conferida sem ninguém declarar aresta à mão.

Cada peça pode nomear vários padrões, e todo arquivo que eles acham é ligado. Uma unidade
provada por um teste unitário e por um teste no navegador declara os dois, e a feature dela é
testada por cada um — um cenário provado no navegador é procurado também no teste do navegador:

```yaml
derived:
    files:
        test: ['{{dir}}/{{name}}.test.{{ext}}', '{{dir}}/{{name}}.vr.test.{{ext}}']
```

### `overrides` — quando a convenção não serve

Arquivos de configuração quebram a convenção: uma spec chamada
`TypeScriptConfig.spec.md` governa `tsconfig.json`, `tsconfig.base.json` e os
`tsconfig.json` de cada pacote — nenhum deles se chama `TypeScriptConfig`.

```yaml
derived:
    overrides:
        - code: TSCTY
          files:
              patterns:
                  - 'tsconfig.base.json'
                  - 'tsconfig.json'
                  - 'packages/*/tsconfig.json'
```

Sem isto, a spec fica eternamente "sem código ligado" e o gate [`unit-complete`](/pt/docs/gates/unit-complete/)
reprova com razão — o arquivo existe, mas nada os liga.

### `vr_baseline` — o nome da imagem de referência visual

As imagens de referência de uma unidade visual ficam ao lado dela, com o nome
`<Unidade>.<CODE>-VR-<estado>` por padrão (`Button.BUTTN-VR-S01.png`, uma variante opcional
depois do estado). Quem decide o nome gravado é o runner de teste: um deles troca o ponto por
hífen, a menos que o nome seja passado como array. Declare a forma que o seu runner grava:

```yaml
derived:
    vr_baseline: '{unit}-{code}-VR-{state}'
```

`{unit}`, `{code}` e `{state}` aparecem uma vez cada, e `{state}` vem por último; sem pasta e sem
caractere de glob. Os gates visuais e as arestas de captura do mapa acham as imagens por esse
nome, e uma imagem que falta é nomeada nessa forma. Um nome fora dessas regras não carrega.


### `mock_member_detect` — dublês sobre um membro de um import

O `mock_detect` acha o dublê escrito sobre o caminho de um módulo (`jest.mock('x')`). Um teste
também dubla um membro de algo que importou, como um spy ou uma propriedade trocada. É um dublê
do módulo de onde o nome veio:

```yaml
derived:
    mock_member_detect: "(?:jest|vi)\\.(?:spyOn|replaceProperty)\\(\\s*(?P<binding>[\\p{L}_$][\\p{L}\\p{N}_$]*)\\s*,\\s*['\"](?P<member>[^'\"]+)"
```

`binding` é o nome que o teste dubla, e `member`, opcional, o membro que ele troca. O binding é
resolvido pelos imports do próprio arquivo, como o dialeto os declara: `imports` para o
caminho, `import_names` para os nomes que cada um traz. Um nome que nenhum import do arquivo
traz (um global como `console` ou `Date`, ou um local) não é dublê de módulo e fica de fora. Os
dublês do mapa, o `mock-stamped` e o `anchors stamp` o leem ao lado do `mock_detect`. O carimbo
de um dublê de membro cobre o membro que ele nomeia.

---

## `aliases` — nomes curtos para caminhos longos

Um caminho escrito no `anchors.yaml` pode ser longo, e o mesmo prefixo se
repete em camadas, guias, templates de derivados e exceções de gates. O
`aliases` o nomeia uma vez, como o `paths` do tsconfig ou o
`moduleNameMapper` do Jest:

```yaml
aliases:
    "@app": apps/mobile/src
    "@guias": docs/engenharia/guias
layers:
    ui:
        pattern: "@app/screens/**/*.tsx"
        kind: code
governs:
    - from: "@guias/TELA.md"
      governs: [ui]
```

Um alias se chama `@` e uma palavra, e vale por um caminho relativo à raiz.
Ele é traduzido só como o **primeiro segmento** de um caminho, em todo campo
que guarda um — camadas, guias, `derived`, `frozen_paths`, suítes, exceções de
gates. Um caminho que cita um alias não declarado recusa a configuração,
nomeando o campo; uma pasta real com `@` no nome (`@scope/pkg`) fica como
escrita.

### Arquivos externos

Um campo que **lê** um arquivo — `governs[].from`, o `guide` de um gate de
julgamento, `changelog.template`, `packs` — pode nomear uma URL, direto ou por
um alias. Um guia compartilhado por vários repositórios mora num lugar só:

```yaml
aliases:
    "@std": https://raw.githubusercontent.com/acme/padroes/{{branch|develop}}
governs:
    - from: "@std/TELA.md"
      governs: [ui]
```

`{{branch}}` é a branch atual do projeto (o head do pull request no CI): um
projeto em `develop` lê a `develop` do repositório de padrões;
`{{branch|develop}}` lê `develop` quando a espelhada não existe. Uma URL que
não responde — nem a da branch nem a do default — faz falhar todo comando que a
lê. Cada URL fica guardada em `.anchors/cache/`, e sem rede a última cópia
responde. Um repositório privado do GitHub é lido com `GH_TOKEN` ou
`GITHUB_TOKEN`.

Um glob (`layers`, `frozen_paths`, …) ou um arquivo gravado (`derived`,
`changelog.path`, os relatórios das suítes) não pode ser URL: a configuração o
recusa.

---

## `governs` — quais guias regem quais arquivos

Um **guia** é um documento de régua transversal: o padrão de acessibilidade, a
política de segredos, a convenção de nomes. Ele não descreve uma unidade — ele
atravessa muitas.

```yaml
governs:
    - from: guides/seguranca.md
      governs: [lambdas, infra]
```

O `governs` aponta **tags** das camadas, não caminhos. É o que permite dizer "a
régua de segurança vale para toda lambda" sem listar arquivo por arquivo.

---

## `boundaries` — quem pode importar quem

```yaml
boundaries:
    - layer: shared
      forbid: "from ['\"](\\.\\./)*(lambdas|infra)/"
      because: 'o contrato não conhece quem o consome'
    - layer: screen
      forbid: "<Text[^>]*>\\{[^}]*\\.(kind|category|action|status)\\}"
      because: 'um valor que o backend grava é chave, não rótulo: mapeie para o texto'
```

Cada fronteira nomeia uma camada (vazia: todo o código), um padrão que os arquivos dela não
podem conter — um import, ou qualquer outra construção, como um enum do backend exibido cru na
tela —, e o porquê. O `because` não é enfeite: é o texto que aparece quando o gate [`layer-boundary`](/pt/docs/gates///layer-boundary/)
reprova. Uma fronteira sem razão escrita vira "regra que alguém pôs", e a
primeira reação de quem esbarra nela é removê-la.

O padrão casa o código, com os comentários da linguagem do arquivo apagados: uma cor num
JSDoc não é cor no código. Uma fronteira que mira comentário — `@ts-ignore`,
`eslint-disable` — declara `in_comments: true`.

---

## `coverage_directives` — os comentários que comandam a ferramenta de cobertura

```yaml
coverage_directives: ["istanbul\\s+ignore", "c8\\s+ignore"]
```

Uma edição que só mexe em comentários mantém o código, e as linhas se deslocam: a
cobertura medida antes é levada aos novos números de linha e continua fresca, e um
comentário não custa uma rodada inteira com cobertura. Um comentário que comanda a
ferramenta de cobertura muda o que ela conta, e aí nada é levado. Sem a chave valem as
diretivas das ferramentas comuns — istanbul, c8, v8, coverage.py (`pragma: no cover`),
gcov/lcov (`LCOV_EXCL`), tarpaulin —; com ela, a lista substitui. O placar de mutação
nunca é levado: ele é medido de novo.

---

## `external_systems` — os sistemas reais com que o código fala

```yaml
external_systems:
  - name: appsync
    calls: "\\bclient\\.graphql\\("        # como uma chamada a ele é reconhecida no código
    proven_by: [integration, live]           # as camadas de suíte que alcançam o sistema real
  - name: stripe
    calls: "\\bstripe\\.[a-z]+\\.(create|update)\\("
    proven_by: [live]
    version: 2025-09-30.dahlia               # a versão da API que o projeto fala
    max_age: 90d                             # quanto tempo uma resposta gravada vale
  - name: cognito
    calls: "\\b(PreSignUp|PostConfirmation)TriggerHandler\\b"   # sobre o texto inteiro do arquivo
    proven_by: [integration]
    blocking: false                          # a prova que falta só informa, por enquanto
```

Um teste de unidade prova o arquivo contra dublês, e um dublê aceita a forma que receber.
[`external-proven`](/pt/docs/gates/external-proven/) pede, a cada arquivo que chama um sistema
declarado, um teste dele que passou numa das camadas de `proven_by` (`tests[].layer`); o arquivo
dispensa com `@no-external-proof: <motivo>`. Um sistema declarado `blocking: false` só informa — o
gate diverge quando ele é o único sem prova —, e a prova de um sistema novo entra primeiro como aviso. [`recording-current`](/pt/docs/gates/recording-current/)
lê a marca de cada resposta gravada, `@recorded: stripe 2025-09-30.dahlia 2026-10-02`, e reprova a
de outra versão, divergindo na mais velha que `max_age`.

---

## `required_states` — os estados que toda spec de uma camada registra

```yaml
required_states:
  screen: [loading, error, empty, offline]
```

Uma spec registra os estados em que o autor pensou.
[`states-required`](/pt/docs/gates/states-required/) pede, a cada spec da camada (o `layer:` do
header), um estado com cada nome — uma linha com o código do estado e o nome — ou
`@no-state: <nome> — <motivo>`. Os nomes são seus.

Uma camada com a tag `screen` (`mobile-screen: {tags: [code, screen]}`) é camada de tela: sem
estados próprios aqui, ela recebe os de `screen`, e todo gate de tela — rota, navegação — lê
as specs dela como telas.

---

## `navigation` — por onde cada app é aberto

```yaml
navigation:
  entry: [Splash, Home]          # as rotas em que o app abre
  entry_layers: [site-page]      # as camadas cujas páginas abrem pelo endereço
```

O [`nav-reachable`](/pt/docs/gates/nav-reachable/) pede a cada tela um caminho a partir de uma
raiz, pelas tabelas de Saída e pela navegação do código. As raízes de um app são as rotas em que
ele abre. A página de um site não tem navegação que leve a ela: abre pela URL, então nomeie a
camada dela em `entry_layers`. Cada tela dessa camada vira raiz, e as telas a que ela leva são
alcançadas a partir dela. Um nome ali que não é camada de `layers:` impede a configuração de
carregar.

---

## `concerns` — os assuntos que todo plano responde

```yaml
concerns:
  - name: security
    ask: quem pode fazer o quê, que dado fica exposto, e que ameaças se aplicam
  - name: performance
    ask: o orçamento de tempo, memória e volume, e o que acontece além dele
```

Um plano que nunca pesou segurança ou desempenho fecha tão bem quanto um que pesou.
O [`plan-concerns`](/pt/docs/gates/plan-concerns/) pede a todo plano aberto que responda cada
critério na sua linha — onde ele é carregado, ou por que não se aplica:

```markdown
@concern security: features/auth/Login.spec.md — AUTH-B03 decide quem pode entrar
@concern performance: não se aplica — um lote que roda uma vez por dia
```

A lista é sua: o `anchors init` oferece segurança, desempenho, privacidade, observabilidade e
acessibilidade, e o `anchors new plan` escreve uma linha TODO por critério, com a pergunta. Um
plano fechado (trabalho concluído, ou congelado) não é cobrado. O `anchors doctor` avisa o
projeto que escreve planos e não declara nenhum.

---

## `judgment_batch` — quantos julgamentos pedidos de novo um check enfileira

```yaml
judgment_batch: 20   # por gate, por check; 0 sem limite
```

Todo julgamento grava a revisão do que o juiz leu: o guia do gate, a pergunta e os guias do
Anchors que ela cita. Mude o guia e todo alvo que ele julgou volta a aguardar julgamento. Um
check enfileira esses julgamentos `judgment_batch` por gate (20 por padrão) e diz quantos
esperam; cada check seguinte pega o próximo lote.

---

## `progress` — a unidade dos pesos, e o que cada mudança precisa levar

```yaml
progress:
  unit: hours                     # o que o peso de uma tarefa mede; padrão points
  require:                        # opcional: o que cada mudança do `anchors progress` leva
    add_task: [weight, group]     # um --weight de verdade (não --estimate); --group <G-nn>
    done: [spent]                 # --spent <n>, o esforço que levou, na unidade
    add_demand: [plan_dates]      # um --plan cujo cabeçalho declara @start: e @target:
  weights:                        # opcional: o peso de um item que o progresso conta sem listar
    judgment: 0.5                 # cada julgamento que um gate pede; sem declarar, 0: contado, sem peso
    finding: 1                    # cada achado em issues/; sem declarar, 0
```

`unit` diz o que os pesos medem: a estimativa (`--weight`) e o esforço gasto (`done --spent`)
ficam nela, numa régua só. `require` é para o projeto cujo progresso alimenta o roadmap e o
board: a mudança que não traz o que ele lista é recusada, dizendo o que falta. Itens mais
antigos que a exigência não são recusados: o `anchors doctor` avisa deles
(`progress-required-missing`) e o `anchors progress missing` lista cada um com o comando que o
preenche; o `anchors progress weigh --from-file <csv>` (`task,weight[,spent]`) preenche muitos
de uma vez. Um grupo é entregue numa versão do `roadmap.releases` com `anchors progress add
group <título> --release <nome>` ou `anchors progress release <grupo> <nome>`.

`weights` pesa o que o progresso conta sem uma linha para cada: `judgment`, cada julgamento que
um gate pede. O arquivo os conta numa linha por demanda — `judgments · 0.5 each · 3 open · 12
answered` —, mantida pelo `anchors check` e pelo `anchors judge`: um julgamento conta na demanda
da tarefa em andamento quando foi pedido pela primeira vez, senão na demanda cujo plano semeia a
sua unidade, senão na demanda `Unplanned work` (um arquivo da v0.2.151 a guarda como `Unplanned
judgments`). Os respondidos estão feitos. `finding` pesa cada achado registrado em `issues/`,
contado do mesmo jeito pelo seu alvo numa linha de achados (`findings · 1 each · 2 open · 5
answered`): a fazer e em andamento estão abertos, feitos estão respondidos, e `future/` espera
até vencer; sem declarar, um achado pesa 0 e o `anchors doctor` avisa uma vez
(`findings-unweighed`). Sem declarar,
um julgamento pesa 0: a linha aparece e não move o percentual, e o `anchors doctor` avisa uma
vez (`judgments-unweighed`). O board e o roadmap trazem a mesma linha, com as contagens no
`tally` da tarefa.

---

## `query` — a pasta das consultas nomeadas

```yaml
query:
  dir: queries          # um <nome>.sql por consulta; padrão queries
```

`anchors query <nome>` roda `<dir>/<nome>.sql`, antes de uma receita que o Anchors traz com o
mesmo nome; `anchors query --list` nomeia todas. Uma consulta é SQL no dialeto do SQLite sobre o
mapa, as regras, o último check, as issues, o progresso e o `grep()` dos arquivos — veja
[Perguntar ao projeto em SQL](/pt/docs/queries/). Um `query.dir` que não é uma pasta do projeto
é avisado pelo `anchors doctor` (`query-dir-missing`).

---

## `roadmap` — versões, marcos e o calendário de trabalho

```yaml
roadmap:
  releases:
    - name: v2
      target: 2027-Q1
      shipped: 2027-03-20     # quando saiu
  milestones:
    - name: beta
      date: 2027-02-01
      release: v2
  calendar:
    workdays: [mon, tue, wed, thu, fri]
    blocked:
      - { from: 2026-12-24, to: 2027-01-02, label: festas }
  forecast_weeks: 6
```

O `anchors roadmap` (e o `--json`, o documento `anchors.roadmap/v1`) desenha os planos com
as datas planejadas (`@start:`, `@target:`, `@release:` no plano), a linha de base lida do
git e o desvio em dias, as datas realizadas do progresso, as versões e marcos, e uma
previsão linear pela velocidade das últimas `forecast_weeks` semanas, contada nos dias úteis
e contornando as janelas bloqueadas. Uma data é um dia, um mês (2027-03), um trimestre
(2027-Q1), um semestre (2027-H1) ou um ano. Todo campo é opcional. Uma versão que um grupo
do progresso entrega (`progress`, acima) lê o seu trabalho pelo grupo: o peso feito, o
esforço gasto contra o estimado, e o início e o fim reais.

---

## `publish` — o resultado de cada gate como status do commit

```yaml
publish:                          # todo campo é opcional: um job de CI os dá
  forge: gitea                    # github | gitea (o Forgejo fala a API do gitea)
  api: https://forge.example/api/v1
  repo: acme/app
  token_env: FORGE_TOKEN          # padrão GITHUB_TOKEN, senão GITEA_TOKEN no gitea
  context: "anchors/{gate}"
  notes: true                     # o resultado inteiro numa nota git também (padrão true)
  note_findings: 200              # achados guardados por gate na nota (padrão 200)
```

`anchors check --publish [--sha <commit>]` publica o resultado de cada gate, e o do check inteiro
(`anchors/check`), como um status de commit próprio: failure quando um gate bloqueante falhou,
pending enquanto um alvo aguarda julgamento, success nos demais — warning no Gitea para o que só
informa. Uma proteção de branch ou um check obrigatório passa a apontar para um gate pelo nome, e
os gates pesados saem da máquina de quem desenvolve: declare-os `when: [ci]`, e o pipeline de
gates semeado os publica. `anchors check --last --ci` lê de volta o resultado do CI do commit atual
como o último check.

Os status levam só contagens. Com `notes` ligado, o check também guarda o resultado inteiro como
uma nota git do commit, em `refs/notes/anchors`: as contagens de cada gate e seus achados —
falhas, divergências, pendências —, no máximo `note_findings` por gate, e o resto contado em
`findingsOmitted`. A nota é enviada para o origin. O `--last --ci` busca as notas e lê primeiro a
do commit, no mesmo JSON de um `--last` local; sem nota, volta para os status. O job precisa de
`permissions: contents: write` para enviar a nota, e o pipeline de gates semeado já tem. O PR de
um fork recebe um token só de leitura: a nota não é enviada, o check avisa, e os status continuam.

---

## `ledger` — um repositório à parte para os resultados do CI

```yaml
ledger:
  remote: https://github.com/acme/app-ledger.git   # uma URL git ou um caminho
  token_env: ANCHORS_LEDGER_TOKEN                  # um token que pode enviar para lá, por https
  keep: 90d                                        # dias que uma nota fica; sem isso, para sempre
```

As notas do CI — o resultado inteiro de cada commit — vão para este repositório em vez do origin
do projeto, e o `anchors check --last --ci` e o `anchors history` as leem de lá. As notas nomeiam
commits pelo hash, então o ledger não guarda código, e o repositório do projeto não cresce com
elas. Crie um repositório vazio para ele. O token do próprio CI só alcança o repositório do
projeto: dê ao job um token que possa enviar para o ledger — de um GitHub App ou pessoal — na
variável que `token_env` nomeia: o workflow que o `anchors init` escreve passa o secret
`ANCHORS_LEDGER_TOKEN` nessa variável. Quem lê precisa de acesso de leitura a ele.

Com `keep`, quando o histórico das notas passa de 50 gravações, o CI tira as notas de commits
mais antigos que o prazo, ou que o repositório já não tem, e reescreve o histórico das notas para
que saiam de vez — senão o git guarda a nota removida nesse histórico. A reescrita é enviada com
lease, então uma nota que outro job enviou no meio do caminho nunca se perde.

O `anchors history` lê as notas ao longo de uma branch: o resultado de cada commit, ou as
contagens de um gate commit a commit (`--gate`), com os achados (`--findings`), ou em JSON
(`anchors.history/v1`). O histórico não precisa de merge: um merge traz os commits da outra
branch, e as notas deles junto.

---

## `test_bypass` — o que o código pula enquanto um teste roda

```yaml
test_bypass:
  patterns:
    - "process\\.env\\.EXPO_PUBLIC_E2E === 'true'\\)\\s*return"
  proven_by: [integration]              # as camadas de suíte que rodam o caminho pulado
```

Um efeito pulado enquanto um teste roda não é provado por nenhum teste que o pula.
[`bypass-proven`](/pt/docs/gates/bypass-proven/) pede, a cada arquivo de código com um desvio, um
teste dele que passou numa camada de `proven_by`; `@no-bypass-proof: <motivo>` na linha do desvio,
ou na de cima, dispensa.

---

## `gates` — o que é confrontado

Este bloco tem [página própria](/pt/docs/gates///), porque é o mais extenso. O
formato mínimo:

```yaml
gates:
    - name: unit-complete
      on: [spec]
      check: unit-complete
      blocking: true
      measures: 'a spec tem as peças da sua unidade: código, feature e teste'
```

Um gate canônico precisa só do nome — `- name: unit-complete` — e herda o resto. Campos que uma entrada de gate também pode declarar:

| Campo | O que faz |
| --- | --- |
| `when: [pre-push, ci]` | as fases que cobram o gate (`pre-commit`, `pre-push`, `ci`, `manual`); cada hook pede a sua fase, e um check sem `--phase` roda todo gate menos os só manuais — o CI pede a sua com `--phase ci` |
| `verify: {fail_fast: true}` (no topo) | as fases dos hooks rodam os checks do próprio Anchors, depois as ferramentas rápidas, depois as lentas, e param no primeiro grupo que barra (`check --fail-fast`); o commit-msg repete o veredito do pre-commit enquanto o índice é o mesmo e a mensagem não dispensa nada |
| `cost: slow` | `--skip-slow` deixa o gate fora de um loop rápido |
| `judges: mentions` | (num gate `measures: judgment`) o julgamento responde por cada aresta desse tipo que sai do alvo, medida nas revisões da própria aresta — para `mentions`, os parágrafos que citam e as regras citadas — e não no arquivo inteiro: o gate só se aplica aos arquivos com essa aresta, e só pergunta de novo o que mudou. Em outro gate impede a configuração de carregar |
| `skip_on: [change]` | o gate se abstém do check incremental (`change`) ou do `--all` (`all`) |
| `cache:` | a ferramenta de um gate `run:` não roda de novo sobre as mesmas entradas. `inputs:` os arquivos que ela lê além dos alvos (globs); o veredito fica em `.anchors/cache/tools` sob uma chave do gate, do conteúdo dos alvos e do conteúdo das entradas. `inputs_only: true` (só escopo `project`) tira os alvos da chave, para uma ferramenta que lê só as entradas — um inventário ou uma lista de licenças a partir dos lockfiles. `per_file: true` (só escopo `batch`) guarda cada arquivo que a ferramenta aprovou por si e entrega a ela só os arquivos sem aprovação guardada — para uma ferramenta que julga cada arquivo sozinho (um formatador, um linter), nunca uma que lê os arquivos juntos (um typecheck); uma falha não guarda arquivo nenhum. `failures: true` repete também a falha, `ci: true` usa o cache no CI. Ferramenta que depende de algo fora do projeto (uma base de vulnerabilidades) não declara cache. `check --no-cache` roda toda ferramenta. Uma ferramenta de escopo project tem a chave sobre todo arquivo a que o gate se aplica. Uma ferramenta que não mediu nada sai com 77: pulado, nunca aprovado |
| `when: [manual]` | o gate roda só com `anchors check --phase manual`; um check sem fase o deixa de fora |
| `severity:` | o que cada nível de veredito faz (`fail`, `divergence`, `pending`, `awaiting` → `block`, `inform`, `ignore`); sem ele, um gate bloqueante barra as falhas e as decisões aguardadas (`awaiting`, ⏸: uma escolha registrada de propósito que uma pessoa decide — a decisão em aberto de uma spec) e informa o resto. Um `severity:` no topo é o padrão do projeto |
| `legacy:` | a severidade dos alvos alterados pela última vez antes de uma data: `before:` a data, `severity:` o que os vereditos deles fazem (nunca mais forte que o do gate), `until:` o prazo a partir do qual o legado acaba e todo alvo responde com a severidade do gate — um gate novo barra o código novo já e o antigo a partir de uma data |
| `presupposes:` | os campos de configuração que o gate dá como declarados (`derived.mock_detect`); faltando um, o gate fica pendente e não pergunta nada, e com ele em `dialect.opt_out` é pulado |
| `review:` | os alvos do gate também ficam marcados para revisão, à parte do veredito (`review: {ask: "..."}`) — veja [julgamento e review](/pt/docs/concepts/ai-judgment/) |
| `min_coverage:` | para o `line-coverage`: o piso, 70 quando não declarado |
| `coverage_floors:` | para o `line-coverage`: um piso por glob, cada um com o seu `why` — `{"cmd/**": {min: 40, why: "..."}}` |
| `no_signal:` | alvos sem nada a medir, cada um com o motivo |
| `enabled: false` | desliga o gate: ele não roda, e nenhuma sugestão volta a citá-lo |

O `anchors doctor` lista todo gate do catálogo que cobre suas camadas e não está declarado, e o `anchors check --all` diz quantos numa linha.

**Gates implícitos.** Dois gates rodam em todo projeto sem ser declarados. O primeiro é o `code-conforms`, que confronta cada código com as regras do próprio Anchors — o código próprio de um arquivo é o que o gerador dá para o nome dele, e o código de uma regra ou de um cenário segue a gramática (`CODE-B01` até `CODE-B999`, `CODE-B01#02`, `CODE-R0001`). Ele barra: uma falha para o commit. Declare-o para só informar (`- name: code-conforms` com `blocking: false`), ou desligue-o com `enabled: false`. Um código escolhido à mão diz o porquê no cabeçalho, `@code-chosen: <por quê>`; o `anchors code fix` reescreve os outros (`--dry` só lista).

O segundo é o [`mentions-current`](/pt/docs/gates/mentions-current/), informativo: um julgamento de cada lugar que um arquivo marca com `@mentions: <CÓDIGO>` (um parágrafo) ou `mentions:` no cabeçalho (o arquivo inteiro), perguntado de novo quando a regra citada muda na spec — ou o arquivo da unidade citada, ou o próprio lugar — e só então. Ele só se aplica aos arquivos que mencionam algo; o `anchors judge --pending` nomeia os lugares a reler. O `anchors guide header` explica como escrever uma menção.

---

## `workflow` — onde o trabalho vive

```yaml
workflow:
    mode: github
    repo: 'org/projeto'
    labels: [anchors]
    integration_branch: develop
    required_approvals: 1
```

| campo | o que decide |
| --- | --- |
| `mode` | `local` (tasks em `.anchors/`) ou `github` (cards como issues) |
| `repo` | `owner/nome` — **obrigatório** no modo github |
| `labels` | o que marca uma issue como trabalho do Anchors |
| `integration_branch` | o branch para onde o trabalho vai |
| `stale_pipeline_blocks` | um pipeline desatualizado BARRA o CI, em vez de só avisar |
| `manual_ingest_blocks` | `anchors ingest` chamado à mão é RECUSADO, em vez de só avisar |

O `repo` é obrigatório e não é inferido do remote do git de propósito: inferir
faria o Anchors escrever em outro repositório quando alguém trabalha num fork, e
escrita em lugar errado é o erro que não se desfaz com um revert.


### `flows` — as colunas do board e as transições entre elas

```yaml
workflow:
  flows:
    - id: feature
      name: Funcionalidade
      default: true
      branches: { only: ["feat/*", "fix/*"], never: [main] }
      columns:
        - { id: to-do, name: A fazer, category: todo, initial: true }
        - { id: doing, name: Em andamento, category: doing, active: true, claims: true, wip: 3, branch: "feat/{card}-*" }
        - { id: review, name: Em revisão, category: doing, active: true, claims: true, review: true }
        - { id: done, name: Concluído, category: done, final: true, resolution: done }
      transitions:
        - { id: start, name: Começar, from: to-do, to: doing, who: [agent, human] }
        - { id: submit, name: Enviar, from: doing, to: review, requires: [pr-open] }
        - id: ship
          name: Entregar
          from: review
          to: done
          requires: [pr-approved, { gate: "vr-*", clean: diverge, scope: card }]
```

Cada coluna e transição tem um `id` — a label `anchors:<id>`, o protocolo, os comandos — e um
`name`, o que a pessoa lê. Os papéis da coluna (`initial`, `final` com a `resolution`, `active`,
`claims`, `needs_person`, `review`, `backlog`, `wip`, `branch`) são o que o Anchors usa; o
`requires` de uma transição é uma verificação (`pr-open`, `pr-approved`, `pr-merged`, `ci-green`,
`blocking-gates-pass`, `comment`, `judged`), um gate limpo até um nível num escopo, ou a branch de
onde ela é feita. Sem nada declarado vale o fluxo do próprio Anchors: `anchors workflow --yaml` o
escreve como o bloco a colar. O [`anchors guide workflow`](/pt/docs/cli/comandos/guide/) explica tudo.


### `events` — para onde vão os eventos dos cards

```yaml
workflow:
  events:
    store: [files, hook]          # files: anchors.events.jsonl, versionado; hook: entregue
    hook: { url: https://… }      # ou { command: "…" }, o evento em JSON na entrada padrão
    trail: 20                     # as passagens por coluna que o estado guarda por card
```

Fora do modo github, o estado atual do board é o `anchors.board.yaml`, mantido pelo Anchors e
lido antes de mover um card. Cada mudança de um card é um evento (`anchors.event/v1`): anexado ao
`anchors.events.jsonl`, entregue ao hook, ou os dois. Um hook que não responde não perde nada —
o evento espera em `.anchors/outbox` e o `anchors doctor` diz quantos esperam.

---

## `process` — os seus passos antes do plano

O Anchors traz no binário o processo que todo projeto segue, em flows: adoção, plano, o ciclo
do worker, revisão, entrega e pipeline (`anchors guide process`, `anchors process show lifecycle`).
Entre a adoção e o plano, cada projeto tem passos que o Anchors não conhece — um protótipo,
uma validação com quem vai usar. Escreva cada um como um flow seu em `process/` e diga onde
entram:

```yaml
process:
  before_plan: [PROTO, VALID]   # os códigos no cabeçalho dos seus flows, em ordem
```

O processo leva da adoção ao primeiro, do fim de cada um ao seguinte, e do fim do último ao
plano. Sem este bloco, vai direto da adoção ao plano. Um código que nenhum flow declara é
pulado, e o `anchors doctor` avisa.

Para mudar um flow do próprio Anchors, escreva em `process/` um arquivo com o mesmo código no
cabeçalho: o seu o substitui.

## `journal` — um evento para cada execução de comando

Cada comando do Anchors rodado aqui deixa um evento no journal do projeto: o comando, os passos do
processo de que ele é o trabalho, os arquivos que recebeu, as flags pelo nome, a branch e o commit,
o resultado, o que cada gate achou, as dispensas, a duração e a sessão. Só resumos — nada de conteúdo
de arquivo, mensagem ou valor de flag. O journal fica na pasta comum do git, fora da árvore, e quem
mostra o trabalho o lê com `anchors journal --json --since <cursor>` (`anchors guide journal`). Ele
existe sem configuração; o bloco só o ajusta:

```yaml
journal:
  session_env: HOST_SESSION_ID   # a variável com o id da sessão que hospeda o agente
  keep: 2000                     # as execuções mais novas mantidas
  max_age: 720h                  # uma execução mais velha que isso sai
  # enabled: false               # não mantém journal
```

O `anchors doctor` avisa quando `session_env` cita uma variável que o ambiente não tem. Sem `session_env`, ou com a variável vazia, o id vem de `ANCHORS_EXTERNAL_SESSION`: quem abre a sessão do agente a define, e o repositório não precisa mudar.

## `mcp` — as ferramentas que os seus agentes recebem

O `anchors mcp` é o servidor MCP que o plugin do Claude Code sobe, e que qualquer host MCP pode
subir. As ferramentas dele vêm em grupos. Um host que lista as ferramentas de antemão carrega
cada descrição em toda sessão, então o projeto oferece os grupos que os agentes dele usam:

```yaml
mcp:
  toolsets: [find, work, units, progress, review, files]   # padrão: find, work
```

| Grupo | Ferramentas | Para |
| --- | --- | --- |
| `find` | `where`, `refs`, `unit_show` | onde um código mora, quem usa um nome, o que uma unidade tem |
| `work` | `test_changed`, `check`, `close` | os testes que uma mudança pode quebrar, os gates, o commit |
| `units` | `rule_add`, `unit_move`, `unit_rename` | uma regra acrescentada; uma unidade movida ou renomeada |
| `progress` | `progress` | o arquivo de progresso lido, uma tarefa marcada |
| `review` | `ready`, `judge_pending`, `judge` | se a branch passa no merge; os julgamentos aguardados |
| `files` | `read`, `write`, `edit` | um arquivo lido com seu hash, e escrito ou editado contra ele: recusado ou rebaseado quando alguém o mudou depois (opcional, ver abaixo) |

Um grupo desconhecido faz o arquivo ser recusado. Os guias não ocupam ferramenta: são recursos
do servidor (`anchors://guide/<tópico>`), lidos quando preciso. O `anchors mcp --list` marca as
ferramentas oferecidas aqui, e `anchors mcp --toolsets a,b` troca os grupos para um único host.

O grupo `files` é para projetos em que várias sessões dividem uma árvore. `read` devolve um hash: o do arquivo inteiro, ou com `offset`/`limit` o das linhas lidas. `edit` e `write` o informam:
- Com o hash do arquivo inteiro, o arquivo precisa estar como foi lido.
- Com o de um trecho, só as linhas lidas precisam: mudanças em outro lugar passam, linhas acrescentadas acima as deslocam (`rebased`), e a edição só muda texto dentro delas.
- Fora disso é `conflict`, respondido com o que o arquivo tem ali agora. Nada é escrito por cima da mudança de outra sessão.

Vários arquivos num `edit` são escritos todos ou nenhum. Os arquivos do próprio Anchors e os do `managed:` são recusados, e o `updated_at` do cabeçalho é posto na mesma escrita. Cada chamada deixa uma linha JSON por arquivo em `.anchors/edits.jsonl` (`session` vem de `ANCHORS_SESSION`). A CLI é a mesma: `anchors read | write | edit`, com os textos entre aspas simples ou num arquivo.

---

## `branch_flow` — qual branch entra em qual

```yaml
branch_flow:
  merges:                      # base: as heads que um pull request pode mergear nela
    review:     [develop, "hotfix/*"]
    production: [review, "hotfix/*"]
    develop:    [review, production, "hotfix/*"]
  protected: [review, production]   # não recebem commit próprio, só merge
  transitions:                 # opcional: o rótulo do projeto para um merge
    - {from: develop, to: review, label: promocao}
    - {from: production, to: develop, label: retorno}
    - {from: "hotfix/*", to: production, label: hotfix}
  propagate:                   # opcional: todo commit de uma branch chega a estas
    production: [review, develop]                 # required: recusado passado o prazo
    review: {to: [develop], mode: warn}           # avisado até voltar, nunca recusado
    "hotfix/*": {to: [develop], mode: required, within: 3d}
  propagate_within: 1d         # opcional: quanto um commit pode esperar antes de o trabalho ser recusado
```

Uma branch é um glob cujo `*` não cruza `/` (`hotfix/*`), ou uma expressão regular depois de
`re:`. Uma base que nenhuma entrada nomeia recebe merge de qualquer branch, a menos que seja
protegida.

`transitions` rotulam o merge de uma branch em outra com as palavras do projeto — promoção,
retorno, hotfix, trabalho. O Anchors não dá sentido ao rótulo: a primeira transição cujo `from`
casa a head e cujo `to` casa a base nomeia o merge, e o rótulo sai em `anchors branch flow
--json` e `anchors branch check --json`, para quem o transforma no rótulo do pull request.

`propagate` diz o que precisa voltar: todo commit da `production` — um hotfix — chega à
`review` e à `develop`. Uma entrada é a lista de destinos, ou `{to, mode, within}`:

| Chave | Significado |
| --- | --- |
| `to` | as branches a que a origem chega — cada uma pelo seu nome |
| `mode` | `required` (o sentido da forma de lista): recusado passado o prazo. `warn`: nunca recusado, avisado até voltar — no push, no pull request, em todo `anchors check` fora do hook de commit e no `anchors doctor` (`propagation-pending`) |
| `within` | o prazo próprio da entrada, no lugar do `propagate_within` |

A origem pode ser um padrão (`hotfix/*`, `re:…`), que precisa dizer o seu `mode`. Ele nomeia cada
branch do remoto que casa, deixando de fora as branches que uma entrada nomeia. Uma branch casada
volta pelos seus commits, ou pelo seu conteúdo quando entrou por squash ou cherry-pick: o merge
dela no destino, em memória, não muda nada (git 2.38 ou mais novo). Uma branch que o destino
reescreveu depois conflita nesse merge e é dada como não voltada — prefira `warn` para padrões, e
apague a branch depois do merge: antes de um push ser confrontado, as branches do padrão são
buscadas com as apagadas podadas. Dentro do `propagate_within`
(`2d`, `12h`) um commit que falta só informa; passado o prazo — ou na hora, sem prazo — o trabalho
que sobe sem os commits vencidos é recusado: o hook de pre-push recusa o push, e o `anchors branch
check` recusa o pull request ou o push no CI, cada um dizendo o que trazer para qual branch,
quantos commits e quais pull requests (`bring origin/production into review: 12 commit(s),
#64–#76`). O merge que leva a origem passa, e também o trabalho feito sobre uma branch que já a
recebeu. O `anchors branch propagation [--json]` lista o que falta em cada par
(`anchors.propagation/v1`), e com `--conflicts` os arquivos que cada merge deixaria em conflito;
uma branch que a cópia não tem deixa o seu par sem confronto, dizendo isso. Toda etapa do
pipeline relata a distância da sua branch para as branches com que a propagação a liga — os
commits que faltam de cada lado e os conflitos previstos, pelo merge em memória do git (2.38 ou
mais novo) — no log e no resumo do job no CI, para a liberação saber a distância antes de o
merge chegar.

`anchors branch flow` mostra o fluxo e onde cada branch que a cópia conhece fica nele; com
`--json` escreve `anchors.branchflow/v1`. `anchors branch check --head X --base Y --json`
escreve o veredito do fluxo sobre o par (`anchors.branchcheck/v1`) e sai com 0 nos dois casos.
O sentido de um padrão faz parte dos dois contratos.

- **No remoto**, `anchors branch check` num job do evento de pull request recusa um par que o
  fluxo não permite. No evento de push, recusa um push numa branch guardada que não seja o merge
  de um pull request permitido: um repositório sem proteção no servidor ainda aceita push direto.
  A consulta ao GitHub é pelo `gh` (`GH_TOKEN`).
- **Na máquina**, os hooks pre-commit e pre-merge-commit recusam commit numa branch protegida
  (`anchors branch guard`). Merge não é confrontado ali: ele chega ao remoto como pull request. O
  hook de pre-push recusa um push sem uma propagação vencida (`anchors install-hooks --force` leva
  o passo a um hook instalado antes dele).
- O `anchors doctor` avisa quando o fluxo está declarado e nenhum arquivo de CI roda `anchors
  branch check`: o hook de pre-push sozinho é pulado pelo `--no-verify`.

```yaml
# .github/workflows/branch-flow.yml
on:
  pull_request:
  push:
    branches: [review, production]
jobs:
  flow:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0   # a propagação conta commits: um clone raso não os tem
      - run: anchors branch check
        env:
          GH_TOKEN: ${{ github.token }}
```

---

## `pipeline` — o que cada etapa do pipeline pergunta antes de rodar

```yaml
pipeline:
  unguarded:                       # workflows que não chamam etapa, com o motivo
    build-android.yml: só gera um artefato
  stages:
    review-release:
      branches: [review]
      requires: [flow, { gates: ci }]
      verify: node scripts/smoke-review.mjs
    production-release:
      branches: [production]
      requires:
        - flow
        - any:
            - passed: review-release
            - from: "hotfix/*"
      verify: node scripts/smoke-prod.mjs
```

Um requisito é um destes:

- `flow`: o sha é o merge de um pull request que o `branch_flow` permite.
- `gates: <fase>`: os gates da fase passam.
- `passed: <etapa>`: o sha, ou então a head de onde ele foi mergeado, passou por aquela etapa.
- `from: <branch>`: o sha foi mergeado daquela head.
- `version: { product, fresh, listed, same_as_passed, expected }`: o que a versão que o sha carrega
  precisa ser (veja [`versioning`](#versioning--como-cada-produto-avança-a-versão)).
- `contains: <branch>`: a head daquela branch no `origin` está no sha, então as correções feitas
  lá voltaram.
- `any:`: vale um de vários. Um item que é uma lista é um caminho: vale quando todos os requisitos
  dele valem, e assim cada caminho pede os seus —
  `any: [[{ passed: review-release }, { version: { same_as_passed: review-release } }], [{ from: "hotfix/*" }, { version: { fresh: true } }]]`.

Uma etapa precisa de `verify:`, de `run:`, ou dos dois. Etapa que a configuração não declara não
roda.

```yaml
jobs:
  guard:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: anchors pipeline can-run review-release
        env: { GH_TOKEN: "${{ github.token }}" }
  deploy:
    needs: guard
    # … os passos da própria etapa
  done:
    needs: [deploy]
    permissions: { statuses: write }
    steps:
      - uses: actions/checkout@v4
      - run: anchors pipeline record review-release
        env: { GH_TOKEN: "${{ github.token }}" }
```

O `record` (apelido `done`) roda o `verify:` e registra o resultado no commit status `anchors/pipeline/<etapa>`. É esse
registro que o `passed:` lê. `anchors pipeline run <etapa>` faz can-run, `run:`, `verify:` e o
registro num passo só. O gate `pipeline-wired` lê os workflows. Ele reprova chamada a etapa não
declarada, etapa declarada que nenhum workflow chama, etapa nunca registrada, e workflow que não
chama etapa e não está em `unguarded`.

---

## `versioning` — como cada produto avança a versão

```yaml
versioning:
  app:                                   # um produto; um repositório com vários nomeia cada um
    scheme: semver                       # semver | calver (format:) | number | pattern (pattern:)
    source:                              # os arquivos que guardam a versão; precisam concordar
      - file: app/manifest.json
        path: version                    # caminho em JSON ou YAML, ou regex: com um grupo
    tag: "app-v{version}"                # o registro do release; v{version} quando omitido
    released:                            # releases feitos antes de o projeto gravar tags
      file: release-policy.json
      keys: versions                     # o mapa cujas chaves são versões
      where: { target: production }      # as entradas que contam
      skip: [default]                    # chaves do mapa que não são versões
    next: semantic                       # manual (padrão) | increment (part:) | semantic | none
    branches:                            # só as branches que diferem; vale a primeira que casa
      "hotfix/*":
        next: { strategy: increment, part: patch }
        range: from_base                 # só versões do release de onde saiu; ou 1.0.x
      "feat/*":
        next: none
      production:
        release: true                    # o changelog dela lista releases; as outras, o candidato
        changelog: true                  # onde o `anchors changelog --write` grava
    changelog:
      outputs:                           # cada uma gravada pelo --write e conferida pelo changelog-valid
        - path: CHANGELOG.md
          format: { heading: "^## {version} — {date}$", required_sections: [Features] }
        - path: notes
          mode: per_version
          template: notes.tmpl
          format: { file: "{version}.md", max_chars: 500, required: changed }
```

Produto sem `source` guarda a versão só na tag. Commit com rodapé `Version:` força a próxima
versão, que continua sendo conferida. `anchors version` mostra onde o produto está, e
`anchors version bump` grava a próxima versão em todas as fontes. O gate `version-forward` recusa
commit que faz a versão voltar.

O resto, a etapa pergunta ao seu sha, com `version:` no `requires`:

- `fresh`: nenhum release tem a versão, nem tag do produto nem o que o `released:` lista. Versão
  ainda em review não está lançada, então reenviá-la passa.
- `listed: { where: {...} }`: um arquivo dá à versão uma entrada com esses campos. Por padrão lê o
  arquivo e o mapa do `released:`; `file:` e `keys:` apontam outros.
- `same_as_passed: <etapa>`: a versão é a que o commit que passou por aquela etapa carregava.
- `expected`: a versão é a que a estratégia da branch calcula; `manual` pede que seja nova.

O `range:` da branch limita a versão, seja o que for perguntado. As tags precisam estar no
checkout (`fetch-depth: 0`). `anchors branch check` pergunta o mesmo à head de um pull request,
para as etapas da base, e a recusa aparece no pull request.

Uma etapa com `release: <produto>` grava, ao passar, a tag do produto no seu sha com a versão que
o sha carrega, e o GitHub Release da tag com o changelog; o workflow concede `contents: write`. Tag
que já está em outro sha reprova o registro: a versão foi lançada duas vezes.

As estratégias também aceitam `intents` (o maior bump entre as intenções de mudança à espera),
`{ strategy: promote, from: <branch> }` (a versão que aquela branch carrega) e
`{ strategy: script, run: <comando> }` (o comando imprime a versão, lendo o estado do produto na
entrada padrão). O `label: { name: rc, in: tag | source | both }` de uma regra de branch faz das
versões dela pré-releases (`1.1.0-rc.3`). Uma fonte que um caminho ou uma regex não cobrem declara
`updater: <comando>`, que recebe `get <arquivo>` e `set <arquivo> <versão>`. O
`after_bump: <comando>` roda depois de um bump. O `apply:` diz como a versão que a branch pede entra
no repositório, pelo `anchors version apply`: `release_pr` (o padrão) abre o pull request
`anchors/release/<produto>` com o bump, o changelog e as intenções consumidas; `commit` confirma um
bump feito à mão; `build` grava a versão no workspace do CI, e só a tag a registra.

Uma intenção de mudança é um arquivo em `changelog.intents.path` (`.anchors/changes/` por padrão):

```markdown
---
product: app
bump: minor          # uma parte do esquema do produto, ou none
type: feat           # um dos changelog.intents.types (feat e fix por padrão)
---
Recibos agora podem ser compartilhados pela lista.
```

Uma saída com `source: intents` é escrita a partir delas; o release as consome, apagando-as ou, com
`consume: archive`, movendo-as para `released/<versão>/`.

O `anchors changelog` lê os releases de um produto entre as tags dele. O gate `changelog-valid`
confere cada saída: marcadores que se leem como versões, a mais nova primeiro, um bloco para cada
tag e uma tag para cada bloco, o bloco de um release sem mudar, e o `format:` da saída.

---

## `load` — quanto cada execução custa, para as pesadas esperarem umas pelas outras

```yaml
load:
  levels:                            # opcional: light, medium e heavy têm padrão
    heavy: { cpu: 6, memory: 8GB }
  wait_limit: 5m
  ci: false                          # o CI pula a fila, a não ser com true
  tasks:
    mutation:
      default: medium
      wait_limit: 20m
      scopes:                        # vale o primeiro padrão que os arquivos da execução casam
        "packages/backend/**": heavy
        "apps/mobile/**": medium
    test: { default: medium }
    gate: { default: light }
```

As execuções pesadas — as suítes de teste e de mutação, as ferramentas sobre o projeto inteiro ou
um lote — esperam numa fila compartilhada por todos os worktrees e projetos da máquina. Cada uma diz
quanto custa, em CPUs e memória, o mesmo em qualquer máquina, e começa quando isso cabe no que a
máquina tem livre: as CPUs e a memória dela, menos uma folga deixada para quem usa a máquina. Uma
execução leve passa enquanto uma pesada ocupa a maior parte da máquina; uma execução que esperou
além do limite segura as novas até caber. O hook de commit fura a fila. `anchors load` mostra quem
ocupa a máquina e quem espera.

Os custos padrão são light 1 CPU / 512 MB, medium 2 CPU / 2 GB, heavy 4 CPU / 6 GB.
`$ANCHORS_LOAD_CAPACITY=cpu=8,memory=16GB` define a capacidade de uma máquina, e
`$ANCHORS_LOAD=off` desliga a fila.

### A fila da máquina — definida na máquina, não no anchors.yaml

`load:` pesa as execuções de um projeto. Quando muitos agentes e sessões rodam vários projetos
numa máquina só, a própria máquina espaça os comandos pesados por classe, seja qual for o
projeto. As regras ficam em `~/.anchors/machine.yaml`, gravado por `anchors machine queue set`:

```yaml
queue:
  classes:
    check:     {mode: auto, after: 2m, cpu: 400%, memory: 4GB}   # pesado ao passar de qualquer um
    map-build: {mode: always, slots: 1}                         # sempre ocupa uma vaga
    test:      {mode: always, slots: 2}
```

As classes são `check`, `map-build`, `test`, `mutation`, `verify`, `board` (`anchors board`,
`anchors panel`) e `tool` (a ferramenta externa de um gate, dentro de um check). No modo
`never`, o padrão, a classe não entra na fila. No modo `always`, o comando ocupa uma vaga antes
de começar e espera enquanto elas estão ocupadas, dizendo a cada 30 segundos quem as ocupa. No
modo `auto`, o comando começa na hora e ocupa a vaga quando fica pesado: passa de `after`, ou a
árvore de processos dele passa de `cpu` (percentual de um núcleo) ou de `memory`. Os próximos
comandos da classe esperam atrás dele.

`--queue` (ou `$ANCHORS_LOAD`) diz como um comando encontra uma classe cheia:
- `wait` é o padrão.
- `try` sai na hora com código 75 e uma linha JSON no stderr (`anchors:queue: full`, a classe,
  quem a ocupa, quantos esperam). Serve para um laço que tenta de novo depois.
- `off` roda na hora, ocupando a vaga mesmo assim.

Os comandos do hook de commit rodam como `off`: um commit nunca espera, e os outros esperam por
ele. Um comando cujo pai já ocupa a classe (`close` rodando `test`) não espera por ele.
`anchors machine queue [--json]` mostra cada classe, quem a ocupa e quem espera.

---

## `disk` — o que o projeto grava no disco, e quanto disso pode sair

Um projeto grava mais que o código: dependências, builds, caches, worktrees. Quem decide o que
são é a stack, então o Anchors não conhece nenhum por conta própria — o projeto nomeia, e o
Anchors mede, guarda a medição e avisa. O bloco fica fora de `load:`, cuja presença liga a fila
de execuções.

```yaml
disk:
  warn_free: 20GB                 # avisa quando o volume tem menos que isso livre (padrão 20GB)
  watch:
    - name: dependências
      paths: ['**/node_modules']  # globs dentro do projeto e de cada worktree
      level: build                # cache < build < record < work
      regenerate: pnpm install
      max: 10GB                   # opcional
      idle: 3d                    # parado por esse tempo conta como ocioso (padrão 3d)
  worktrees:
    paths: ['../wt/*']            # além do `git worktree list`
    stale: 3d
    max_count: 20                 # opcional
```

O nível diz quanto o item importa: um `cache` se refaz sozinho, um `build` se refaz com um
comando, um `record` é evidência que alguém pode querer ler, e `work` pode ter o que não existe
em nenhum outro lugar. Um item sem nível é `record`. Um worktree com mudança não commitada,
commit não enviado ou merge aberto nunca recebe sugestão de remoção.

`anchors load --disk --measure` percorre o projeto e os worktrees e grava a medição;
`anchors load --disk` mostra, e o `anchors doctor` avisa o que passou de um limite, com um
comando para cada lugar que pode sair. O `anchors monitor` diz o espaço livre no heartbeat e um
limite ultrapassado uma vez, e mede de novo quando a medição tem mais que o `disk_every` do bloco
dele (padrão 6h, `off` nunca).

`anchors load --disk --clear --dry-run` diz o que a limpeza removeria — só os lugares ociosos de
um item `cache` ou `build`, nunca num worktree com trabalho pendente, nunca onde um processo
trabalha ou o git rastreia um arquivo — e sem `--dry-run` remove e registra. Um item com
`clear: auto` é limpo pelo monitor sozinho quando o volume cai abaixo de `clear_below`, até voltar
acima de `warn_free`:

```yaml
disk:
  warn_free: 20GB
  clear_below: 10GB
  watch:
    - name: dependências
      paths: ['**/node_modules']
      level: build
      regenerate: pnpm install
      clear: auto
```

O `anchors init` oferece este bloco e o `processes:` a partir da stack que encontra — dependências,
builds, workers de teste — como exemplo para editar. O `anchors guide disk` tem tudo.

---

## `processes` — o que o projeto inicia, e o que esquece rodando

Um projeto inicia processos que sobrevivem ao propósito: workers de teste que nunca saem, um
servidor de desenvolvimento de ontem, um watcher que um agente deixou para trás. O projeto os nomeia
por um padrão da linha de comando, com os limites a partir dos quais um está preso ou descontrolado;
o monitor fecha o que passar de um limite, a menos que diga `clear: never`.

```yaml
processes:
  watch:
    - name: workers de teste
      pattern: '^\S*node( -\S+)* \S*/jest-worker/'
      max_age: 2h
      max_memory: 25%           # da memória da máquina, ou um tamanho
      max_cpu:                  # pela máquina onde roda
        - when: {cpus: "<=2"}
          value: 1
        - when: {cpus: ">6"}
          value: 4
        - value: 2
      sustained: 5m             # acima de um limite de memória ou CPU por esse tempo para contar
  machine:
    warn_free_memory: 10%
    warn_load: 100%             # das CPUs da máquina
```

A memória é a que o processo responde por, contando a comprimida e a que foi para o swap (o
physical footprint no macOS, residente mais swap no Linux). Ancore o padrão no programa: o que ele
casa é fechado, e um `jest-worker` solto casa também com um comando que só cita o nome. O texto que
um shell recebe depois de `-c` nunca é lido; o `anchors doctor` observa um padrão solto.

Todo limite — aqui e no `disk:` — é um valor, uma proporção (`50%` da máquina, ou do volume num
limite de disco) ou faixas pelas `cpus` e `memory` da máquina, vencendo a primeira que vale. Um
processo só é fechado quando é do projeto — pasta sob a raiz ou um dos worktrees —, nunca o monitor
ou o que está acima dele; onde o sistema não diz as pastas dos processos, como no Windows, ele só é
avisado. Cada fechamento é registrado em `.anchors/procs-closed.jsonl`. O `anchors load --procs` diz
os limites como valem nesta máquina; o `anchors guide processes` tem tudo.

---

## `enabled` — o botão de pânico

```yaml
enabled: false
freeze_reason: 'o plano 0002 aponta para uma spec que não existe — ver #42'
```

Congela o projeto inteiro. Ver [Congelar o projeto](/pt/docs/freeze/).

**A ausência do campo significa HABILITADO.** Só o `false` explícito congela —
senão todo projeto que nunca declarou o campo nasceria parado.

---

## `dialect.comments` — o que é comentário nos seus arquivos

Os gates leem o código sem os comentários, então uma flag ou um nome dentro de comentário não
conta como código. Cada entrada diz, para um glob de arquivos, o que abre um comentário e o que
abre uma string:

```yaml
dialect:
  comments:
    - files: '**/*.rs'
      line: [//]
      block: [[/*, '*/']]
      strings: ['"']          # dentro de uma string, o marcador é texto
      multiline: ['"']        # os delimitadores de string que podem ocupar várias linhas
```

Declare sempre o `strings:`. Sem ele, um marcador dentro de string — o glob `"**/*.pem"` tem
`/*` — abre um comentário que não existe, e o código depois dele some para todos os gates: um
parâmetro que uma regra usa é lido como ausente. O `anchors doctor` avisa dessa entrada
(`comments-without-strings`). Acrescente `'` só onde a aspa simples abre string, não lifetime
(`&'a str`) nem caractere. O `anchors init` e o `anchors doctor` oferecem as entradas das
famílias conhecidas.

---

## `dialect.tests` — como os seus testes são escritos

Os gates que leem o título de um teste ([`feature-test-match`](/pt/docs/gates///feature-test-match/), [`test-traceable`](/pt/docs/gates///test-traceable/),
[`scenario-coverage`](/pt/docs/gates///scenario-coverage/), [`flag-covered`](/pt/docs/gates///flag-covered/)) precisam saber como um teste abre na sua biblioteca de
teste. Esse conhecimento é do projeto, não do Anchors, então você o declara — com um padrão
fixo ou com um script, o que servir melhor:

```yaml
dialect:
  tests:
    pattern: '\b(?:it|test)(?:\.only|\.skip)?\s*\('   # a chamada que abre um teste
    # ou
    script: "node scripts/anchors-tests.mjs"            # um listador que você fornece
```

- **`pattern`** — a chamada que abre um teste, até o parêntese. O título é o literal de string
  logo depois. Um teste escrito sobre uma tabela de casos (`it.each([['ABCDX-B01', …]])('%s …')`)
  nomeia os códigos dos casos na tabela: quando o padrão casa a tabela também, um código no que
  ele casou conta como citado pelo teste, como um no título.
- **`script`** — um comando que o Anchors roda na raiz do projeto, uma vez por varredura. Ele
  pode perguntar à própria biblioteca de teste (`jest --listTests`, `pytest --collect-only`,
  `go/ast`), então quando a biblioteca muda, a resposta muda junto. Ele imprime um objeto JSON:

  ```json
  {"version": 1, "tests": [{"file": "src/a.test.ts", "line": 12, "title": "ABCDX-B01: …"}]}
  ```

  `file` relativo à raiz, `line` a partir de 1, `title` como escrito. Opcionais: `end`, a
  última linha do teste, e `name`, o nome com que o runner reporta o teste. Com `name`, o
  `anchors ingest` liga um caso do JUnit com esse nome ao teste e lê os códigos do título dele,
  para um runner cujos nomes não podem levar o código (uma função Rust). Qualquer outra coisa —
  outro campo, outra versão, um script que falha — é acusada pelos gates, nomeando o problema.

- **`case_template`** — a moldura de um caso de teste novo na sua biblioteca, que o
  [`anchors rule add`](/pt/docs/cli/comandos/rule/) escreve no fim do arquivo de teste da unidade.
  `{{code}}` é o código da regra nova, `{{title}}` o texto dela, e `{{ident}}` o código sem o
  hífen, para a linguagem que quer o nome como identificador:

  ```yaml
  dialect:
    tests:
      pattern: '\bit\('
      case_template: |
        it("{{code}}: {{title}}", () => {
          // TODO
        });
  ```

  Sem ele, o `rule add` escreve a linha da spec e o cenário e diz que o caso de teste fica por
  escrever. O `anchors doctor` anota um dialeto com `tests:` e sem `case_template`
  (`case-template-missing`).

Declare `pattern` ou `script`, nunca os dois. Sem nenhum, os gates voltam a procurar o código em qualquer ponto
do arquivo de teste. O Anchors não conhece linguagem: todo padrão que um gate lê é declarado
pelo projeto, e um gate a que falta um diz o campo (`anchors doctor`, `premissa-ausente`).

---

## `dialects` — um projeto em várias linguagens

Um repositório pode ter apps numa linguagem e serviços em outra, para que os gates continuem
confrontando a spec, o contrato e o código entre elas. Declare o léxico de cada linguagem uma
vez, por nome, em `dialects:`, e faça cada camada nomear aquele em que seus arquivos são
escritos:

```yaml
dialect:
  gherkin_language: pt        # o que não é de linguagem nenhuma fica aqui
dialects:
  ts:
    exported_func: '...'
    tests: { pattern: '...' }
  go:
    exported_func: '...'
    tests: { pattern: '...' }
layers:
  screen:  { pattern: "apps/**/*.tsx",          kind: code, dialect: ts }
  handler: { pattern: "services/**/handler.go", kind: code, dialect: go }
  go-test: { pattern: "services/**/*_test.go",  kind: test, dialect: go }
```

- **Um arquivo é lido só com o dialeto da sua camada.** Um arquivo já pertence a uma camada
  (`priority` desempata dois padrões que casam), e essa camada diz em que ele é escrito.
- **Ao lado de `dialects:`, `dialect:` guarda só `gherkin_language`, `set_promise` e
  `set_slice`**: toda feature é escrita num idioma, e um nome promete o conjunto inteiro com as
  mesmas palavras em qualquer arquivo.
- **Com vários dialetos, toda camada `code` e `test` nomeia um**, ou a configuração não
  carrega: um padrão leria Go com o léxico de TS e o aprovaria sem ler. Camadas de spec, feature
  e doc não nomeiam nenhum.
- Um projeto de uma linguagem só mantém o seu bloco `dialect:`, sem nada a mudar.
- O `anchors init` propõe um dialeto por linguagem que encontra, com o jeito como os arquivos
  dela comentam — a única coisa de uma linguagem que o Anchors conhece, para achar o próprio
  cabeçalho. O resto de cada léxico o projeto declara.

---

## `changelog` — como o `anchors changelog --write` escreve

```yaml
changelog:
  mode: incremental          # ou per_version
  path: CHANGELOG.md         # o arquivo; per_version: o diretório (padrão changelog/)
  template: doct/changelog.md.tmpl   # opcional: o seu template para uma versão
```

- **`incremental`** (o padrão) — um arquivo só; as versões que ele ainda não tem entram no
  topo, abaixo de um título `# ` inicial, cada uma depois de um marcador
  `<!-- anchors:changelog vX -->`. O que está sob um marcador é seu para editar: nunca é
  reescrito. A exceção é o bloco do que não foi lançado — ele é substituído a cada escrita,
  porque cresce até a próxima tag.
- **`per_version`** — um arquivo por versão, `<path>/<versão>.md`; o arquivo de uma versão que
  já existe é mantido, e o `unreleased.md` é reescrito.
- **`template`** — um `text/template` do Go que renderiza uma versão, como os templates da
  documentação. Recebe `.Version`, `.Date` e as listas `.Breaking`, `.Features`, `.Bugs`,
  `.Fixes`, cada entrada com `.Type`, `.Scope`, `.Subject`, `.Hash` e `.Bug`;
  `{{t "changelog.features"}}` e as outras chaves `changelog.*` traduzem os títulos para o
  `lang`.

Este é o changelog técnico; o de produto está em `anchors guide changelog`.

---

## `push_review` — a evidência que cada push carrega

```yaml
push_review:
  required: true          # cada commit do push é coberto por um review com veredito ok
  file: REVIEWS.md        # onde os reviews são gravados (o padrão)
  # dir: reviews/         # ou um arquivo por review nesta pasta, no lugar de file:
  retention: 30d          # gravar um review descarta os mais antigos; vazio guarda todos
  require_judgment: true  # cada gate de julgamento que os commits alcançam tem veredito
  require_gates: true     # os gates bloqueantes passam sobre o que o push envia, sem dispensa
```

Desligado se não for declarado. O hook pre-push roda `anchors push-review verify` com as refs que
o push envia (`anchors install-hooks --force` atualiza o hook):

- **`required`** — quem faz o push revisa os commits que envia (`anchors guide review` é a régua)
  e registra o veredito: `anchors push-review --ok "<o que foi validado, e como>" --by <quem>`, ou
  `--fail "<o que falhou>"`, com `--note` para cada observação. O review entra no topo de `file` e
  é commitado sozinho. Com `dir:` no lugar de `file:`, cada review é um arquivo próprio nessa
  pasta, e PRs revisados em paralelo não conflitam por causa dos reviews. Um commit que nenhum review cobre barra o push, e também um cujo review
  mais recente falhou. Um review cobre o commit pelo hash, ou pelo patch id depois de um rebase;
  um commit que só muda o arquivo de reviews e o mapa não deve review.
- **`require_judgment`** — cada gate de julgamento que os commits do push alcançam tem veredito
  (`anchors judge`) no mapa que o push envia; um review ok não é registrado sobre um que ainda
  aguarda. Vale com ou sem `required`.
- **`require_gates`** — os gates bloqueantes que o commit ou o push cobram rodam sobre o que os
  commits do push alcançam, cada arquivo lido como o último commit do push o tem, e nenhuma
  dispensa de mensagem de commit (`[skip-<gate>@<CÓDIGO>: motivo]`) vale: ela libera o commit no
  meio do trabalho, e é resolvida antes do push. Uma reprovação recusa o push nomeando o gate, o
  alvo e o commit que a dispensou. Dispensa que deve chegar ao remoto vai no artefato (`@no-*`).
- **`retention`** — dias que um review fica no arquivo; os mais antigos saem quando um novo é
  gravado.

---

## Blocos avançados

Você provavelmente não vai precisar destes no começo.

| bloco | para quê |
| --- | --- |
| `comments` | os marcadores de comentário por linguagem, quando o projeto usa um dialeto que o Anchors não conhece |
| `rule_types` | o vocabulário de letras do código de identidade (`B` de regra, `I` de invariante…) |
| `code_lengths` | quantas letras tem um código de identidade (default: 5) |
| `codes` | `unique_stem: true` — um código cujo radical outra unidade também usa é divergência do `code-conforms`, e o `anchors code fix` o reescreve (default: desligado) |
| `managed` | arquivos que outra ferramenta mantém (`- files: [pnpm-lock.yaml]`, `by: pnpm`, `ask: "pnpm why <pacote>"`): o plugin aponta um Read deles para o `ask`, `edit`/`write` os recusam, `anchors doctor` nomeia lockfiles não declarados (`managed-undeclared`) |
| `files` | `max_write: 1048576` — os bytes que uma chamada de `write` ou `edit` pode escrever (padrão: 1 MB) |
| `obligations` | deveres regulatórios (LGPD, retenção) e quais nós estão sujeitos a eles |
| `contracts` | contratos externos cujo status precisa ser declarado |
| `regimes` | o que se espera de cada regime de camada |
| `tools` | ferramentas externas que o `anchors verify` roda por fase |
