---
title: Rastreabilidade e Códigos de Identidade
description: "Por que o Anchors usa códigos de identidade (ex: LGNOI-B01) para ligar a spec ao código, em vez de depender de caminhos de arquivo."
---

Se você já tentou rastrear requisitos em projetos de software antigos, provavelmente viu planilhas que diziam coisas como: *"O requisito 12 está implementado no arquivo `src/services/auth_helper.js` na linha 45"*.

O que acontece quando alguém renomeia esse arquivo para `authenticationService.ts` ou move funções para outro módulo? **Toda a rastreabilidade é destruída.** O link quebra, a planilha fica desatualizada e ninguém mais sabe se o requisito continua existindo.

No Anchors, aprendemos uma lição fundamental:

> [!IMPORTANT]
> **O código de identidade é a chave de conexão, NUNCA o caminho do arquivo.**

---

## 1. A Anatomia de um Código de Identidade

Toda unidade recebe um código curto, e cada regra, cenário e revisão dela é numerada a partir dele:

```
            LGNOI  -  B  01
              │       │   │
              │       │   └── o número da regra: dois dígitos até 99, três a partir de 100 (01 … 999)
              │       └────── a letra da regra: a categoria dela (B comportamento, E erro, I invariante…)
              └────────────── o código da unidade: o que `anchors code Login` dá para o nome da unidade
```

- **O código da unidade** tem o comprimento que o projeto declara (`code_lengths`, 5 por padrão) e é o que o gerador dá para o nome da unidade: `anchors code <nome>`. Um código escolhido à mão diz o porquê no cabeçalho, `@code-chosen: <por quê>`. A sugestão fica reservada por 7 dias, em todas as worktrees do repositório, para que dois agentes perguntando ao mesmo tempo recebam códigos diferentes; `--dry-run` sugere sem reservar, e `anchors code release <CÓDIGO>` solta uma reserva que não será usada.
- **A letra** é a categoria da regra, do vocabulário que o projeto declara (`rule_types`); sem ele, as letras canônicas são `S R V A X B N M D E I Q W G P F J`. O gate [`rule-types`](/pt/docs/gates/rule-types/) recusa uma letra fora dele.
- **O número** tem dois dígitos até 99 e três a partir de 100: `LGNOI-B01` … `LGNOI-B999`. `LGNOI-B1` e `LGNOI-B001` não são códigos, e nenhum gate os leria.
- **Um cenário** de uma regra é `LGNOI-B01`, ou `LGNOI-B01#02` quando a regra tem vários. **Uma revisão** é `LGNOI-R0001`.
- Além das regras, uma unidade tem códigos de outras formas: estados de dados (`LGNOI-DS-empty`) e regressão visual (`LGNOI-VR`).

O gate [`code-conforms`](/pt/docs/gates/code-conforms/) confronta cada código com essas regras, e barra por padrão. O `anchors code fix --dry` lista cada código fora delas com o que o substitui; sem `--dry`, ele os reescreve no projeto inteiro.

---

## 2. Como o Código Conecta as Quatro Peças da Unidade

O mesmo código acompanha a regra em todas as peças da unidade:

```
1. NA SPEC (login.spec.md) — a regra é definida sob o código da própria unidade
   | `LGNOI-B01` | três senhas erradas seguidas bloqueiam a conta |

2. NA FEATURE (login.feature) — a tag do cenário
   @LGNOI-B01
   Cenário: Três senhas erradas bloqueiam a conta

3. NO TESTE (login_test.go) — o título do teste
   t.Run("LGNOI-B01: três senhas erradas bloqueiam a conta", func(t *testing.T) { … })

4. NO CÓDIGO (login.go) — opcional, a região que a realiza
   // #region LGNOI-B01
   …
   // #endregion LGNOI-B01
```


Se o desenvolvedor renomear o arquivo `Login.go` para `AuthService.go`, ou mover o teste para outra pasta, **a rastreabilidade continua 100% intacta**, porque os gates procuram pelo identificador `LGNOI-B01`, e não pelo nome do arquivo no disco.

---

## 3. As Vantagens Práticas para o seu Dia a Dia

1. **Busca instantânea no repositório**: Quer saber onde uma regra está implementada? Basta dar um `grep` ou busca global no VSCode por `LGNOI-B01`. Você achará a spec, o cenário em Gherkin, o teste e a linha exata do código fonte em 1 segundo.
2. **Sem testes órfãos**: O gate [`test-traceable`](/pt/docs/gates//test-traceable/) acusa testes que não citam o código do cenário que estão provando.
3. **Sem regras esquecidas**: O gate [`spec-feature-match`](/pt/docs/gates//spec-feature-match/) garante que nenhuma regra da spec fique sem cenário na feature.
4. **Alinhamento entre cenário e teste**: O gate [`feature-test-match`](/pt/docs/gates//feature-test-match/) verifica se o teste ligado realmente exercita o que o cenário promete.

---

## 4. Próximos Passos

- [A Unidade](/pt/docs/concepts/unidade/): Veja como o código de identidade une a spec ao teste.
- [Propagação e Impacto](/pt/docs/concepts/propagacao-e-impacto/): O que acontece quando você altera o código de uma regra.
- [Gate code-cataloged](/pt/docs/gates//code-cataloged/): Como garantir que todo export do código esteja catalogado na spec.
