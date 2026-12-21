---
title: Plugin do Claude Code
description: "O resumo da branch no início da sessão, a mensagem de commit ruim recusada antes de os gates rodarem, e skills para as perguntas de sempre."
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

Os hooks chamam `anchors agent-guard`. Fora de um projeto com `anchors.yaml`, ele não diz nada.

## Skills

| Skill | Para |
| --- | --- |
| `/anchors:ready` | Esta branch passaria no merge? `anchors ready`, e cada gate bloqueante por inteiro. |
| `/anchors:why` | Por que um gate falhou, e as saídas. |
| `/anchors:msg` | Uma mensagem de commit que o hook commit-msg aceita, com as dispensas. |
| `/anchors:retest` | Os testes que uma mudança pode quebrar, rodados de novo e ingeridos. |
| `/anchors:evidence` | Evidência vencida posta em dia, na ordem. |
| `/anchors:next` | Onde o projeto está e o próximo passo. |
| `/anchors:unit` | Uma unidade nova com códigos que não colidem. |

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
