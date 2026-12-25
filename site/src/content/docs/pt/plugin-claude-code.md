---
title: Plugin do Claude Code
description: "O resumo da branch no início da sessão, a mensagem de commit ruim recusada antes de os gates rodarem, ferramentas MCP que respondem do mapa numa chamada, e skills para as perguntas de sempre."
---

Um agente só aprende o que o projeto já sabe depois de pagar por isso: uma mensagem de commit
que o hook commit-msg recusa depois de minutos de gates, um push cuja chamada de shell expira
enquanto o pre-push ainda roda, um merge que deixa o mapa para trás. O plugin do Anchors para o
Claude Code responde a isso antes que custe alguma coisa.

Ele precisa da CLI `anchors` no `PATH`. Sem ela, o plugin não faz nada.

## O que ele faz

| Quando | O que o plugin faz |
| --- | --- |
| Uma sessão começa | Mostra o resumo da branch (`anchors brief`): quantos gates rodam ali, para onde ela faz merge, as versões; e dá à sessão sem `ANCHORS_SESSION` um nome próprio, que os subagentes compartilham. |
| Antes de `git commit` | Recusa uma mensagem que o hook commit-msg recusaria — o assunto, as dispensas — dizendo o que corrigir, antes de os gates rodarem. |
| Antes de `git push` | Recusa um push com timeout curto e fora do background, pedindo timeout 600000: o pre-push roda os gates. |
| Depois de `git merge` ou `git pull` | Lembra de rodar `anchors map build` e commitar o mapa. |
| Antes de um comando que descarta trabalho não commitado | Guarda uma cópia do que ele descartaria e deixa rodar: `git checkout --`, `restore`, `reset --hard`, `switch --discard-changes`, `stash`, `stash drop`/`clear`, `clean`, `apply -R`, `git rm`, e `rm`/`mv`/`cp` sobre um arquivo versionado com mudanças. As cópias ficam no diretório do git, então `git clean -fdx` não as apaga; `anchors snapshot restore <id>` traz uma de volta. Se a cópia não puder ser guardada, o comando é recusado; `ANCHORS_NO_SNAPSHOT=1 <comando>` roda sem cópia. |
| Depois de um Edit ou Write | Atualiza o `updated_at` do arquivo (`anchors touch`), no máximo uma vez por dia por arquivo, e avisa que o arquivo mudou no disco. |

Os hooks chamam `anchors agent-guard`. Fora de um projeto com `anchors.yaml`, ele não diz nada.

## Ferramentas MCP

O plugin sobe o `anchors mcp`, um servidor cujas ferramentas respondem do mapa do projeto numa
chamada — o que grep, Read ou uma cadeia de comandos levariam várias. No início da sessão o
plugin as nomeia; `anchors mcp --list` as lista com seus argumentos.

| Ferramenta | Em vez de |
| --- | --- |
| `where` | grep e Read por um código de unidade (LOGIN) ou de regra (LOGIN-B01) |
| `refs` | grep por uma função, tipo ou nome que o código define |
| `unit_show` | ler a spec, a feature, o teste e o código de uma unidade para se achar; `view: rules` para uma unidade grande caber na conversa, `view: judge` para a linha de cada regra com as linhas e o corpo dos seus testes |
| `test_changed` | impact, o runner e `anchors ingest` depois de uma edição |
| `check` | `anchors check` com lista de arquivos, e ler a saída guardada |
| `rule_add` | escolher o próximo código de regra e editar spec, feature e teste |
| `unit_move`, `unit_rename` | mover ou renomear os arquivos de uma unidade um a um |
| `progress` | ler ou editar o `anchors.progress.md` |
| `close` | conferir a mensagem, rodar os testes, o check e o `git commit` um a um |
| `ready` | `anchors ready`, com o andamento mostrado enquanto roda |
| `judge_pending`, `judge` | `anchors judge` com um relatório de várias linhas escapado para o shell |
| `read`, `write`, `edit` | o Read, Write e Edit do host quando sessões dividem uma árvore: o hash que `read` devolve faz uma edição sobre uma mudança feita depois ser rebaseada ou recusada (grupo `files`, opcional) |

O projeto escolhe quais grupos são oferecidos (`mcp.toolsets` no `anchors.yaml`; `find` e
`work` por padrão), já que cada descrição pesa em toda sessão. Cada descrição tem uma frase;
quando usar cada ferramenta é dito uma vez, nas instruções do servidor. As ferramentas longas
(`test_changed`, `check`, `close`, `ready`) informam o andamento enquanto rodam e param quando a
chamada é cancelada. Os guias são recursos, `anchors://guide/<tópico>`, lidos quando preciso.

Outro agente que lê `.mcp.json` ganha as mesmas ferramentas com
`"anchors": {"command": "anchors", "args": ["mcp"]}` nos `mcpServers`; o `anchors doctor` anota
um `.mcp.json` sem ele.

## Skills

| Skill | Para |
| --- | --- |
| `/anchors:ready` | Esta branch passaria no merge? `anchors ready`, e cada gate bloqueante por inteiro. |
| `/anchors:why` | Por que um gate falhou, e as saídas. |
| `/anchors:msg` | Uma mensagem de commit que o hook commit-msg aceita, com as dispensas. |
| `/anchors:retest` | Os testes que uma mudança pode quebrar, rodados de novo e ingeridos. |
| `/anchors:evidence` | Evidência vencida posta em dia, na ordem. |
| `/anchors:next` | Onde o projeto está e o próximo passo. |
| `/anchors:unit` | Uma unidade nova com códigos que não colidem; uma regra acrescentada, uma unidade movida, renomeada ou removida. |
| `/anchors:find` | Onde um código mora, quem usa um nome, o que uma unidade tem — pelo mapa. |
| `/anchors:tools` | Qual ferramenta usar em vez de grep, Read ou uma cadeia de comandos. |

## Instalar

Para você:

```sh
claude plugin marketplace add co2-lab/anchors
claude plugin install anchors@anchors
```

Para todos que trabalham num projeto:

```sh
anchors install-hooks --plugin
```

Ele grava o marketplace e o `enabledPlugins` no `.claude/settings.json`. Commite-o: cada
colaborador recebe a oferta do plugin ao confiar na pasta. O `anchors doctor` avisa um projeto
que tem `CLAUDE.md` ou `.claude/` sem o plugin recomendado, e o `anchors guide plugin` diz o
mesmo que esta página.

### Só as ferramentas do MCP escrevem

Quando sessões dividem a mesma árvore, o projeto pode deixar o agente sem outro jeito de escrever
um arquivo além das ferramentas `read`, `write` e `edit` do MCP, cujo hash recusa ou rebaseia uma
mudança feita por cima da de outra pessoa. Ligue o grupo `files` em `mcp.toolsets` do
`anchors.yaml` e rode:

```sh
anchors install-hooks --plugin --deny-native edit   # nega Edit, Write, MultiEdit, NotebookEdit
anchors install-hooks --plugin --deny-native read   # e o Read, para toda leitura trazer o hash
anchors install-hooks --plugin --deny-native off    # retira as entradas
```

As negações vão para o `permissions.deny` do `.claude/settings.json`; commite-o. O shell não é
coberto: um `sed -i` ou um `cat >` ainda escreve. O `anchors doctor` avisa quando as ferramentas
nativas estão negadas e o grupo `files` não está oferecido.
