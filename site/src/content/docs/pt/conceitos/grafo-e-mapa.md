---
title: O Grafo e o Mapa de Dependências
description: "Como o Anchors constrói o mapa de relacionamentos do seu software e calcula o caminho mínimo de impacto quando algo muda."
---

Em um projeto com centenas de arquivos, se você alterar uma regra na especificação de autenticação, quais outros arquivos do sistema serão impactados?
- A tela de login precisa mudar?
- A API de checkout é afetada?
- Quais testes específicos precisam ser reexecutados?

Se você não souber a resposta exata, tem apenas duas escolhas ruins: ou roda a suíte inteira de testes e checagens (o que pode levar dezenas de minutos), ou não roda nada e reza para que nada tenha quebrado em produção.

O Anchors resolve isso mantendo um **Mapa de Dependências (Grafo)** materializado no arquivo `anchors.graph.yaml`.

---

## 1. O que é o Grafo?

O Grafo do Anchors é uma rede de **nós** (arquivos do seu projeto) conectados por **arestas** (relacionamentos intencionais entre eles):

```
┌─────────────────────┐               ┌─────────────────────┐
│   Login.spec.md     │──governs─────▶│      Login.go       │
│      (Nó Spec)      │               │     (Nó Código)     │
└──────────┬──────────┘               └─────────────────────┘
           │
      covered-by
           │
           ▼
┌─────────────────────┐               ┌─────────────────────┐
│    Login.feature    │──tested-by───▶│    Login_test.go    │
│    (Nó Feature)     │               │     (Nó Teste)      │
└─────────────────────┘               └─────────────────────┘
```

### O que são os Nós?
Cada arquivo registrado no projeto vira um **Nó** no grafo, classificado por seu `kind`:
- `spec`, `feature`, `test`, `code`, `doc`, `guide`, `plan`, `product`, `flag`.

### O que são as Arestas?
As arestas são as ligações entre os arquivos, indicando qual papel um tem em relação ao outro:
- **`governs`**: A spec governa o arquivo de código.
- **`covered-by`**: A spec é coberta pela feature.
- **`tested-by`**: A feature é testada pelo arquivo de teste.
- **`depends-on`**: Um módulo de código importa ou depende de outro.
- **`realizes`**: Uma spec realiza uma [Doutrina de Produto](/pt/docs/concepts/doutrina-de-produto/).
- **`gated-by`**: Uma regra de negócio é condicionada por uma [Feature Flag](/pt/docs/concepts/feature-flags/).

---

## 2. Grafo Virtual vs Grafo Material

Esta é uma das ideias mais elegantes do Anchors:

| Tipo | Onde vive | Como funciona |
| --- | --- | --- |
| **Grafo Virtual** | Na declaração de [Camadas](/pt/docs/layers/) do `anchors.yaml` | É a **planta da casa**: diz como os arquivos *deveriam* se relacionar, antes mesmo de você escrever a primeira linha de código. |
| **Grafo Material** | No arquivo `anchors.graph.yaml` | É a **realidade no disco**: o mapa gerado pelo CLI que reflete exatamente quais arquivos existem agora e como estão conectados por código. |

O grafo virtual resolve o "paradoxo do projeto novo": quando você inicia um projeto do zero, o mapa está vazio, mas o Anchors já sabe o que esperar em cada pasta porque a planta das camadas já dita o formato esperado.

---

## 3. O Caminho Mínimo de Impacto

Quando você executa o comando:

```sh
anchors check
```

O Anchors não perde tempo inspecionando todos os milhares de arquivos do repositório a esmo. Ele consulta o grafo e o Git para identificar:

1. **Quais arquivos foram alterados** desde o último commit.
2. **Quem depende desses arquivos** (caminhando pelas arestas do grafo).
3. **Quais nós ficaram desatualizados ([stale](/pt/docs/concepts/propagacao-e-impacto/))**.

Se você alterou apenas a regra de formatação de telefone na spec de cadastro, o Anchors saberá exatamente que apenas o validador de telefone e o seu teste correspondente precisam ser verificados. Todo o restante do sistema permanece verde sem custo computacional.

---

## 4. Como o Mapa é Gerado e Atualizado

O mapa é construído de forma transparente pelo comando:

```sh
anchors map
```

Esse comando lê os arquivos do disco, extrai os cabeçalhos `@anchors`, localiza os códigos de cenário e reconstrói o arquivo `anchors.graph.yaml`.

No dia a dia, quando você roda `anchors check`, o CLI atualiza o mapa em milissegundos antes de rodar os [gates](/pt/docs/concepts/gates-e-vereditos/).

### Onde o grafo fica

O grafo é versionado em dois arquivos e uma pasta de deltas na raiz do projeto, todos escritos pelo Anchors e commitados pelo time:

| Arquivo | Guarda | Muda quando |
| --- | --- | --- |
| `anchors.graph.yaml` | a estrutura: nós, camadas, arestas, carimbos e julgamentos | o código, as specs ou a configuração mudam |
| `anchors.signals.jsonl` | a evidência medida nos nós: provas, cobertura, mutação, tempos, provas guardadas — a base | `anchors map compact-signals` junta os deltas nela |
| `anchors.signals.d/` | os deltas: o que cada commit mediu, só os nós que mudaram | uma execução de teste é ingerida (`anchors test`, `anchors ingest`) |

A evidência muda a cada ingestão sem nenhuma linha de código alterada, por isso fica à parte: o diff do mapa continua falando de estrutura, e nenhum dos dois arquivos passa do que um host de git aceita. O arquivo de sinais tem uma linha de JSON compacto por nó medido, então merge e diff tratam só dos nós que mudaram. Nenhum dos dois é comprimido: o git guarda texto como diferenças, e um arquivo comprimido mudaria inteiro a cada escrita.

Dentro dos dois arquivos um nó é nomeado por uma **chave** — os doze primeiros dígitos hex do sha256 do seu caminho —, e o caminho aparece uma vez, como o `id:` do nó. As pontas das arestas e os arquivos que o fechamento de um teste leu levam a chave. `anchors map show <arquivo>` os lê de volta como caminhos.

**Sinais em camadas.** Um commit que mediu grava um delta próprio em `anchors.signals.d/`: as linhas dos nós que mudaram, e `{"n": <chave>, "gone": true}` para um nó cuja evidência saiu. O nome começa pela hora UTC, para que os deltas fiquem em ordem de criação, e termina num sufixo aleatório. Enquanto o delta não é commitado, as gravações seguintes o reescrevem, então um commit leva um só. Duas branches nunca gravam o mesmo arquivo, então PRs que ingerem ao mesmo tempo não conflitam, nem num host que faz o merge sem merge driver. Cada carga aplica os deltas sobre a base em ordem de nome.

Um delta leva só o que a evidência mudou. Um nó medido de novo com o mesmo resultado mantém a linha, com a hora em que foi ingerido antes, então o `ingested_at` diz quando a evidência do nó mudou pela última vez. O tempo de execução de um arquivo de teste só conta como mudança quando dobra ou cai pela metade: uma máquina ocupada leva várias vezes mais que uma ociosa, e o tempo só ordena os testes pelo custo. A exceção é o teste de captura: o `ingested_at` dele continua sendo a última execução, porque a captura de um componente que falhou pede de novo as capturas que rodaram antes dela.

Junte-os de volta com `anchors map compact-signals` na branch padrão, à mão ou num job de CI depois do merge, e commite a base com os deltas removidos. Nunca compacte numa branch de feature: isso reescreve a base que todas as outras branches leem. O `anchors doctor` sugere compactar quando passam de 50 deltas, e avisa de um delta que o git não versiona.

O `anchors install-hooks` registra um merge driver para cada arquivo: o do mapa une os carimbos dos dois lados, e o dos sinais fica, para cada nó, com o lado que ingeriu por último. Commite os dois juntos; um mapa escrito por um Anchors anterior ao formato 9 é convertido pelo `anchors migrate`.

Um relatório que nenhuma suíte de `tests:` declara — uma execução de poucos testes com nome próprio — fica guardado pelo seu caminho até uma execução completa da suíte declarada medir os mesmos cenários ou arquivos de novo, e então sai. Ingira uma execução parcial pelo caminho do relatório da suíte declarada, ou dê o nome com `--suite`, para que ela substitua em vez de acumular.

---

## 5. Próximos Passos

- [A Unidade](/pt/docs/concepts/unidade/): Veja as arestas fundamentais que ligam a spec ao teste.
- [Propagação e Impacto](/pt/docs/concepts/propagacao-e-impacto/): Como as alterações viajam pelo grafo.
- [Gate layer-boundary](/pt/docs/gates//layer-boundary/): Como o grafo impede importações proibidas entre camadas.
