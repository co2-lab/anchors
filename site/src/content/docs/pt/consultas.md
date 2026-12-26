---
title: Perguntar ao projeto em SQL
description: "anchors query — uma instrução SQL sobre o mapa, as regras, o último check, as issues, o progresso e o texto dos arquivos."
---

Um agente que quer saber "quais regras nenhum teste prova", "quais arquivos têm um TODO, por
unidade" ou "quanto trabalho aberto cada demanda ainda tem" costuma encadear buscas, ler cada
resultado e escrever um script para juntar e contar o que achou. Cada passo é uma chamada de
ferramenta, muitas vezes um pedido de permissão, e o script vai fora. O Anchors já guarda quase
toda a resposta. O `anchors query` a pergunta numa instrução só.

A linguagem é **SQL, no dialeto do SQLite**: aberta, documentada, conhecida de todo agente. Nada
é inventado.

```bash
anchors query "SELECT code, spec, line FROM rules WHERE proof <> 'proven'"
anchors query unproven-rules                 # uma consulta nomeada
anchors query -f queries/report.sql          # uma instrução num arquivo
anchors query --schema                       # cada tabela e coluna
anchors query --list                         # as consultas nomeadas e as receitas
```

Uma instrução só lê: começa com `SELECT`, `WITH`, `VALUES` ou `EXPLAIN`, e qualquer outra é
recusada. `--json` imprime `anchors.query/v1`, `{protocol, columns, rows}`.

## As tabelas

| Tabela | Uma linha por |
| --- | --- |
| `nodes` | arquivo que o mapa governa: `id`, `kind`, `code`, `layer`, `rev`, `frozen`, `work_task`… |
| `edges` | relação do mapa: `from_id`, `to_id`, `type`, `origin` |
| `rules` | regra que uma spec escreve: `code`, `unit`, `spec`, `line`, `text`, `proof`, `scenarios`, `tests` |
| `judgments` | veredito que um gate de julgamento deu: `node`, `gate`, `verdict`, `current` |
| `evidence` | arquivo de teste com resultados: `passed`, `failed`, `skipped`, `line_coverage` |
| `findings` | achado do último check: `gate`, `target`, `verdict`, `blocks`, `detail` |
| `issues` | arquivo em `issues/`: `state`, `kind`, `gate`, `target`, `owner` |
| `tasks` | tarefa do arquivo de progresso: `demand`, `stage`, `weight`, `state`, `tally`… |
| `gates` | gate do anchors.yaml: `name`, `check`, `measures`, `blocking`, `on` |

`anchors query --schema` e `anchors guide query` descrevem cada coluna. O mapa é lido como está:
reconstrua depois de editar (`anchors map build`). As regras só são montadas quando a instrução
nomeia a tabela, porque leem os arquivos de cada unidade.

## O texto dos arquivos: `grep()`

`grep(pattern, glob)` lê os arquivos do projeto (fora `.git`, `node_modules`, `.anchors`, `vendor`
e pastas ocultas) e responde um array JSON de `{file, line, text}`, mais um campo por grupo
nomeado do padrão. O padrão é RE2; o glob aceita `*` dentro de uma pasta, `**` entre pastas e
`{a,b}`. Leia com `json_each`:

```sql
-- os TODOs por unidade
SELECT n.code, count(*) AS todos
FROM json_each(grep('TODO', '**/*.go')) j
JOIN nodes n ON n.id = j.value->>'file'
GROUP BY n.code ORDER BY todos DESC;
```

## O cache, as respostas salvas e a última resposta

Uma resposta fica em `.anchors/query-cache/` e é dada de novo, sem carregar o mapa, enquanto as
entradas não mudam: o mapa, o anchors.yaml, o arquivo de progresso, os últimos checks, `issues/`,
as respostas salvas que ela lê e o próprio Anchors. Uma instrução que chama `grep()` é perguntada
toda vez. `--fresh` pergunta de novo. `--save <nome>` guarda a resposta como a tabela
`saved_<nome>`, que consultas seguintes juntam, e a última resposta fica em
`.anchors/query-last.txt` para ser lida de novo.

```bash
anchors query "SELECT code, unit FROM rules WHERE tests = 0" --save untested
anchors query "SELECT unit, count(*) FROM saved_untested GROUP BY unit"
```

## Consultas nomeadas e parâmetros

Uma consulta que o projeto faz sempre é um arquivo, `queries/<nome>.sql` (a pasta é `query.dir`
no [anchors.yaml](/pt/docs/anchors-yaml/)), rodada como `anchors query <nome>`. Um parâmetro é
`:nome` na instrução, dado como `--param nome=valor`. Versionada com o projeto, a consulta é
revisada como código, e um agente a chama pelo nome em vez de escrevê-la de novo. A ferramenta
MCP `query` recebe um `name` e seus `params`.

O Anchors traz receitas com estes nomes; uma consulta do projeto com o mesmo nome vence:

| Receita | Responde |
| --- | --- |
| `unproven-rules` | as regras que nenhum teste aprovado prova na sua revisão |
| `rules-without-tests` | as regras que nenhum teste carrega |
| `blocking-findings` | os achados do último check que barram |
| `findings-by-gate` | quantos achados cada gate deu no último check |
| `stale-judgments` | os vereditos dados numa revisão que o arquivo deixou |
| `open-tasks` | as tarefas do arquivo de progresso a fazer ou em andamento |
| `failing-tests` | os arquivos de teste com um caso falhando |
| `units-without-tests` | as unidades cujos arquivos não incluem teste |
| `grep` | as linhas sob `:glob` que casam com `:pattern` |

## Mais exemplos

```sql
-- as unidades com uma regra que nenhum teste carrega
SELECT unit, count(*) AS rules FROM rules WHERE tests = 0 GROUP BY unit;

-- os gates que barraram no último check, por camada
SELECT f.gate, n.layer, count(*) FROM findings f JOIN nodes n ON n.id = f.target
WHERE f.blocks = 1 GROUP BY f.gate, n.layer;

-- o trabalho aberto de cada demanda, julgamentos e achados incluídos
SELECT demand, sum(weight) FROM tasks WHERE state IN ('todo', 'doing') GROUP BY demand;
```
