---
title: "Módulo de Arquitetura"
description: "Como o Anchors confronta as decisões de arquitetura de um projeto — ADRs, registros de decisão, requisitos — com o código, os relatórios e entre si."
---

Um **módulo** é um pacote de gates para uma área de conformidade. O módulo de **arquitetura**
confronta as decisões de que o código do projeto depende com o código que as realiza, com os
relatórios que as medem e entre si. O Anchors não decide: ele calcula, compara e reporta, e quem
escolhe é o arquiteto.

```sh
anchors module list                 # os módulos que o Anchors tem
anchors module show architecture    # os gates, o guia de método e o bloco que adota o módulo
```

## Registros são camadas

ADRs, registros de decisão, requisitos, princípios e premissas são **registros**: itens com um
código no esquema do próprio projeto (`ADR-0003`, `D-17`, `RNF-02`). Eles ficam em camadas do seu
tipo, e cada camada declara o padrão dos seus códigos. O Anchors não propõe pastas nem nomes de
arquivo.

```yaml
layers:
  adrs:       { kind: adr,         pattern: "docs/adr/*.md",  code_pattern: 'ADR-\d{4}' }
  decisoes:   { kind: decision,    pattern: "docs/log.md",    code_pattern: 'D-\d+', statuses: { aceita: accepted } }
  requisitos: { kind: requirement, pattern: "docs/req.md",    code_pattern: 'R[N]?F-\d+',
                measured: 'RNF-\d+', accepted: 'RF-\d+' }
```

Um registro é um documento, como um ADR com o código no título, ou uma linha de uma tabela cuja
primeira célula é o código. O código cita a decisão que realiza escrevendo o código dela no
trecho que decide (`// D-14: lote de 100`).

## A matriz de decisão (radar)

Uma decisão comparada por critérios guarda os dados no ADR, num bloco `radar`:

````markdown
```radar
scale: { min: 1, max: 5 }
decisive: Alinhamento com o negócio
svg: radar/ADR-0003.svg
criteria:
  - { name: Alinhamento com o negócio, weight: 4 }
  - { name: Operabilidade, weight: 3 }
  - { name: Economia, weight: 2 }
options:
  - name: Pub/Sub
    scores: { Alinhamento com o negócio: 5, Operabilidade: 4, Economia: 4 }
    evidence: { Alinhamento com o negócio: "…", Operabilidade: "…", Economia: "…" }
  - name: Kafka
    scores: { Alinhamento com o negócio: 3, Operabilidade: 2, Economia: 2 }
    evidence: { … }
chosen: Pub/Sub
```

<!-- radar:start -->
<!-- radar:end -->
````

`anchors radar` escreve a tabela entre os marcadores e o gráfico em `svg:`, no `lang` do projeto.
`anchors radar --recalc` não escreve nada: diz cada decisão cujo vencedor calculado deixou de ser
a escolha, e os arquivos que a citam.

| Gate | O que confronta |
| --- | --- |
| `matrix-floor` | Pelo menos 3 critérios e 2 opções, todo peso, toda nota dentro da escala com evidência, uma escolha sem veto, e uma escolha diferente do vencedor explicada |
| `radar-rendered` | A tabela e o gráfico são os que os dados calculam |
| `matrix-fragile` | O vencedor se mantém com pesos iguais e sem o critério decisivo (informativo) |
| `matrix-history` | Uma decisão aceita que mudou peso ou nota tem uma linha nova em `revisions:` |
| `matrix-honours-guide` | Julgamento: os pesos, os critérios e as evidências seguem o guia de método |
| `matrix-guide-shape` | O guia de método mantém escala, critérios, pesos e vetos |

O guia de método é do projeto (`modules.architecture.method`). Quando o projeto não declara um,
o julgamento lê o [guia padrão que o Anchors publica](https://github.com/co2-lab/anchors/blob/main/modules/architecture/RADAR_GUIDE.md).

## Medidas, gatilhos e valores

Um registro diz como é medido e quando é revisitado, e o código marca onde mora o valor que uma
decisão fixou. Cada um é uma anotação com o código do registro:

```markdown
| RNF-02 | 50 req/s | <!-- @measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50 --> |
| D-18 | Espera de 1 a 60 s | <!-- @trigger: D-18 report=load/lag.json field=lag_seconds > 60 --> |
| RNF-07 | Env abaixo de 4 KB | <!-- @measure: RNF-07 report=build/budget.json field=env.largest <= 4096 warn_at=80% fail_at=90% --> |
| ADR-0003 | … | <!-- @trigger: ADR-0003 judged --> |
```

Um limite (`<=`, `<`) aceita sua folga em percentual do alvo: passado o `warn_at=` ele informa, passado o `fail_at=` ele falha, sem o limite ainda atingido — um orçamento medido no artefato como será implantado vê a soma de muitas mudanças pequenas antes de estourar. O `anchors guide measure` explica.

```go
// @param: D-14=100
const batchSize = 100
```

| Gate | O que confronta |
| --- | --- |
| `requirement-evidenced` | O relatório de cada registro medido existe, é mais novo que a última mudança dos arquivos que o citam, e está na meta |
| `requirement-accepted` | Cada registro aceito é citado por um cenário de feature |
| `trigger-fired` | Um gatilho mensurável que vale manda revisitar o registro |
| `trigger-judged` | Julgamento: a condição de um gatilho julgado vale |
| `decision-parameter` | Um valor marcado é o do registro e o da linha marcada |

O módulo também reúne os gates de registros (`record-code-unique`, `record-shape`,
`record-cited-exists`, `record-cited-superseded`, `record-history-kept`, `decision-realised`) e os
gates C4 das specs de arquitetura (`architecture-tree`, `layer-in-container`,
`relationship-honored`, `component-specified`, `api-on-relationship`, `data-ownership`,
`containers-agree`).

## Como adotar

`anchors module show architecture` imprime o bloco que adota o módulo com a severidade rebaixada,
para os gates informarem onde barrariam:

```yaml
modules:
  architecture:
    severity: { fail: inform, pending: inform }
```

Declare as camadas de registros e cole os gates que o projeto ainda não declara. Um gate citado
só pelo nome herda o resto do catálogo. Quando os gates do módulo estiverem verdes, tire a
severidade e eles passam a barrar.
