---
title: "Módulo de Risco"
description: "Como o Anchors confronta os riscos, ameaças e vulnerabilidades de um projeto com os próprios números, donos, decisões, código e prazos."
---

O módulo de **risco** confronta os registros de risco de um projeto com o que eles dizem e com o
resto do projeto. O Anchors calcula, compara e reporta. O projeto mantém as tabelas no formato e
na língua dele.

```sh
anchors module show risk    # os gates e o bloco que adota o módulo
```

## Tabelas no formato do projeto

Riscos, ameaças e vulnerabilidades são registros: linhas de uma tabela cuja primeira célula é um
código no esquema do projeto (`R01`, `T-3`, `V-07`). Cada camada diz o cabeçalho de cada campo
(`columns:`), e os gates leem a célula embaixo dele. O Anchors não propõe formato de tabela.

```yaml
layers:
  riscos:
    kind: risk
    pattern: "docs/riscos.md"
    code_pattern: 'R\d{2}'
    columns: { probability: "Prob.", impact: Impacto, exposure: "Exposição", response: Resposta, owner: Dono }
    scale: { baixa: 1, média: 2, alta: 3 }   # quando a tabela gradua em palavras
    respond_at: 6                            # a exposição a partir da qual um risco aberto precisa de resposta
    owners: [SRE, Arquiteto, Segurança]
  vulnerabilidades:
    kind: vulnerability
    pattern: "docs/vulnerabilidades.md"
    code_pattern: 'V-\d{2}'
    columns: { severity: Severidade, status: "Situação", found: Achada }
    statuses: { aberta: open, planejada: open, parcial: open, corrigida: fixed, aceita: accepted }
    severities: { crítica: critical, alta: high, média: medium, baixa: low }
    deadlines: { critical: 7d, high: 30d, medium: 90d }
  dados:
    kind: data-class
    pattern: "docs/classes-de-dados.md"
```

Um risco é `open`, `mitigated`, `accepted` ou `closed`; sem status, está aberto. O controle de uma
ameaça é `planned`, `implemented`, `tested` ou `accepted`. Uma vulnerabilidade é `open`, `fixed`
ou `accepted`. A camada mapeia as palavras do projeto para esses nomes com `statuses:`.

## Gates

| Gate | O que confronta |
| --- | --- |
| `risk-exposure-computed` | A exposição de cada risco é a probabilidade vezes o impacto, em números ou palavras da escala |
| `risk-owned` | Cada risco nomeia um dono entre os papéis de `owners:`. Sem papéis declarados, fica pendente |
| `risk-responded` | Cada risco aberto com exposição a partir de `respond_at` nomeia a resposta: um registro que existe ou um arquivo para o qual aponta |
| `risk-accepted-decided` | Cada risco ou vulnerabilidade aceito cita a decisão aceita (ADR ou registro de decisões) que o aceita |
| `threat-controlled` | Cada ameaça com controle implementado ou testado é citada pelo código ou por um teste que o realiza (divergência) |
| `vulnerability-deadline` | Nenhuma vulnerabilidade aberta passou do prazo da severidade. Crítica ou alta reprova; as outras ficam pendentes |
| `data-class-honoured` | Julgamento: nenhum dado secreto ou confidencial chega a um log ou evento que a linha dele não permite |

O prazo de uma vulnerabilidade conta a partir da coluna `found` ou, sem ela, do commit que
escreveu o código dela no arquivo. É o único gate cujo veredito muda com a data.

O módulo reaproveita os gates de registros do [módulo de arquitetura](/pt/docs/concepts/architecture-module/):
`record-code-unique`, `record-shape` e `record-history-kept` também leem riscos, ameaças e
vulnerabilidades. A condição de revisão de um risco é um [gatilho](/pt/docs/concepts/architecture-module/#medidas-gatilhos-e-valores)
(`@trigger: R04 report=… field=connections_used_pct > 80`).

## Como adotar

```yaml
modules:
  risk:
    severity: { fail: inform, pending: inform }
```

Declare as camadas, cole os gates que `anchors module show risk` lista e tire a severidade quando
eles estiverem verdes.
