// @anchors
//   code: CDINC
//   ref: CDGNC

// Package code gera e valida o código de identidade de uma unidade (TRACEABILITY
// §3). Implementa a doutrina universal do SPEC_GUIDE do app de referência:
//
//	Camada 2 — compressão do nome em N chars (iniciais / consoantes 2+2 / consoantes
//	           + vogais / X-padding). É a régua agnóstica.
//	Camada 3 — resolução de colisão determinística contra os códigos já tomados.
//
// A Camada 1 (prefixos de módulo tipo AU/IR/FM) é DIALETO de projeto — não entra
// aqui; um projeto que a queira passa um prefixo explícito. A nota do guide manda:
// "o importante é a unicidade no namespace global, não a estética".
package code

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/co2-lab/anchors/internal/config"
)

// Slots é o comprimento do código que o `anchors code` GERA. Default 5 (o canônico do
// framework), reconfigurado por `SetSlots` a partir do `code_lengths` do projeto.
//
// Era `const 5`, e a constante estava errada de duas formas ao mesmo tempo: sugeria código
// de 5 num projeto que declara 4 (o `anchors code Login` respondia `LGNOI` para um mundo de
// `LOGI`), e tornava impossível checar identidade contra a régua — comparar um código
// declarado de 4 com um gerado de 5 acusa TODOS como errados.
//
// Medido no app de referência: dos 8 primeiros nomes de tela, zero batiam com 5 slots; com 4, três
// batiam exatamente. Os cinco que ainda divergem são escolha humana legítima (`ARSC` para
// AlertsScreen é mais legível que `LRTS`), e é por isso que o gerado é SUGESTÃO — a
// doutrina diz "o importante é a unicidade no namespace global, não a estética".
//
// Continua distinto de `config.CodeLengths`: aquele é o que o engine RECONHECE ao ler (pode
// aceitar 4 e 5 durante uma migração), este é o comprimento ÚNICO que a geração emite.
var Slots = 5

// SetSlots ajusta o comprimento gerado ao que o projeto declara.
//
// Recebe a lista de `code_lengths` e usa o MENOR: durante uma migração o projeto aceita 4 e
// 5 ao mesmo tempo, e gerar no menor mantém o código novo compatível com o vocabulário
// antigo — o contrário (gerar 5 num projeto que ainda lê 4) criaria código que metade das
// ferramentas do próprio projeto não reconhece.
func SetSlots(lengths []int) {
	menor := 0
	for _, l := range lengths {
		if l >= 2 && (menor == 0 || l < menor) {
			menor = l
		}
	}
	// Written only when it changes, as config.SetCodeLengths: a load inside a gate of a
	// parallel run sets what another gate reads.
	if menor > 0 && Slots != menor {
		Slots = menor
	}
}

// sufixos genéricos que não agregam identidade — removidos antes de comprimir.
var genericSuffixes = []string{"Screen", "Component", "Modal", "Sheet", "Layout", "Overlay", "View", "Page"}

func isVowel(c byte) bool     { return strings.IndexByte("AEIOUaeiou", c) >= 0 }
func isLetter(c byte) bool    { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isConsonant(c byte) bool { return isLetter(c) && !isVowel(c) }
func isDigit(c byte) bool     { return c >= '0' && c <= '9' }

// StripGeneric remove um sufixo genérico do nome (LoginScreen → Login), preservando
// o nome se ele FOR só o genérico.
func StripGeneric(name string) string {
	for _, s := range genericSuffixes {
		if len(name) > len(s) && strings.HasSuffix(name, s) {
			return name[:len(name)-len(s)]
		}
	}
	return name
}

// tokenize quebra um nome em palavras: separadores, camelCase e ACRÔNIMOSeguido.
func tokenize(name string) []string {
	var b strings.Builder
	runes := []byte(name)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '-' || c == '_' || c == ' ' {
			b.WriteByte(' ')
			continue
		}
		// fronteira camelCase: minúscula/dígito seguida de Maiúscula
		if i > 0 && c >= 'A' && c <= 'Z' {
			prev := runes[i-1]
			if (prev >= 'a' && prev <= 'z') || isDigit(prev) {
				b.WriteByte(' ')
			} else if prev >= 'A' && prev <= 'Z' && i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z' {
				// ACR + Onym → ACR | Onym
				b.WriteByte(' ')
			}
		}
		b.WriteByte(c)
	}
	return strings.Fields(b.String())
}

// asciiName is the name as the code's letters can take it: each letter without its accent
// (`à` → `a`, `ç` → `c`), and any other character not of A–Z or 0–9 a word's end. The code is
// read byte by byte; a name in Portuguese gave `R` and half an `à` (reported from a project).
func asciiName(name string) string {
	folded, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), name)
	if err != nil {
		folded = name // @resilient: an untransformable name keeps its characters, each a word's end below
	}
	var b strings.Builder
	for _, r := range folded {
		if r < 0x80 {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// wordsOnly is the name with every character that is not a letter or a digit a word's end:
// a dot (`V10.script`), and the brackets, parentheses and at sign of a route folder (`[slug]`,
// `[...all]`, `(group)`, `@slot`). A bracket kept was read as a letter, and `page.tsx` under
// `[slug]` got the code `PGAE[` (reported from a project).
func wordsOnly(name string) string {
	b := []byte(name)
	for i, c := range b {
		if !isLetter(c) && !isDigit(c) && c != '-' && c != '_' {
			b[i] = ' '
		}
	}
	return strings.TrimSpace(string(b))
}

// isCodeChar is a character a code may hold: A–Z or 0–9.
func isCodeChar(c byte) bool { return (c >= 'A' && c <= 'Z') || isDigit(c) }

// codeChars is s upper-cased with every character a code may not hold dropped.
func codeChars(s string) string {
	s = strings.ToUpper(s)
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if isCodeChar(s[i]) {
			b = append(b, s[i])
		}
	}
	return string(b)
}

// Generate produz o código canônico de um nome, SEM resolução de colisão (Camada 2).
func Generate(name string) string { return GenerateWithPrefix(name, "") }

// GenerateWithPrefix aplica a Camada 1 quando `prefix` não é vazio: o código começa
// pelo prefixo do MÓDULO (2 chars, vindo da Estrutura) + chars distintivos do nome
// preenchendo o resto dos slots. Sem prefixo, é a Camada 2 pura (compressão do nome).
// Espelha o SPEC_GUIDE: ≥4 palavras → iniciais; 2-3 → consoantes 2+2; 1 → consoantes
// e depois vogais. Sempre padronizado para Slots com X-padding.
func GenerateWithPrefix(name, prefix string) string { return GenerateAt(name, prefix, Slots) }

// GenerateAt is GenerateWithPrefix at a given code length, apart from the generated one
// (`Slots`): a reader that asks which codes the generator gives at every length the project
// declares asks it without changing what the generator emits.
func GenerateAt(name, prefix string, slots int) string {
	return generateAt(StripOrdinal(name), prefix, slots)
}

// ordinalRE is a name's ordinal prefix: digits and a separator, `02-` in `02-identidade`.
var ordinalRE = regexp.MustCompile(`^\d+[-_. ]+`)

// StripOrdinal drops a name's ordinal prefix — the number a plan or a migration takes for its
// order (`02-identidade`, `001_init`) —: it says where the unit stands, not what it is, and
// compressed it put the order's digits in the code (`00IDD`). A name that is only the number,
// or whose number is joined to a word (`2fa`), is kept whole.
func StripOrdinal(name string) string {
	if loc := ordinalRE.FindStringIndex(name); loc != nil && loc[1] < len(name) {
		return name[loc[1]:]
	}
	return name
}

// generateAt is the compression itself, of the name as given.
func generateAt(name, prefix string, slots int) string {
	return padTo(rawAt(name, prefix, slots), slots)
}

// rawAt is the letters the generator takes from a name, before the X padding: fewer than the
// slots for a name too short to fill them.
func rawAt(name, prefix string, slots int) string { return rawWith(name, prefix, slots, true) }

// legacyAt is the code the generator gave up to 0.2.131, before a numbered word was kept whole
// and a dot ended a word: a code written then is still the generator's.
func legacyAt(name, prefix string, slots int) string {
	return padTo(rawWith(name, prefix, slots, false), slots)
}

// numberedRE is a word that is letters and a number (`V10`, `S01`): the number is its identity.
var numberedRE = regexp.MustCompile(`^[A-Za-z]+[0-9]+$`)

// numberedPick is the letters of a name of two or more words when one is numbered: that word
// whole — its initial and every digit —, the slots left shared by the others. Cut to two
// letters, `V10 feature` gave V1FTV, a code read as the V1's (reported from a project). ok is
// false when no word is numbered.
func numberedPick(words []string, slots int) ([]byte, bool) {
	whole, others := 0, 0
	for _, w := range words {
		if numberedRE.MatchString(w) {
			whole += 1 + len(strings.TrimLeft(w, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"))
		} else {
			others++
		}
	}
	if whole == 0 {
		return nil, false
	}
	per := 0
	if rest := slots - whole; others > 0 && rest > 0 {
		per = rest / others
		if per < 1 {
			per = 1
		}
	}
	var out []byte
	for _, w := range words {
		if numberedRE.MatchString(w) {
			out = append(out, upper(w[0]))
			out = append(out, strings.TrimLeft(w, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")...)
		} else {
			out = append(out, lettersFrom(w, per, true)...)
		}
	}
	if len(out) < slots {
		out = append(out, lettersFrom(strings.Join(words, ""), slots-len(out), false)...)
	}
	return out, true
}

// rawWith is rawAt, or with whole false the generator as it was up to 0.2.131 (legacyAt).
func rawWith(name, prefix string, slots int, whole bool) string {
	pad := func(s string) string { return cut(s, slots) }
	name = asciiName(name)
	if whole {
		// A dot ends a word: `V10.script`, the unit a layer names with a suffix it does not
		// declare, compressed whole gave VSCRP, without its number.
		name = wordsOnly(name)
	}
	if prefix != "" {
		p := strings.ToUpper(prefix)
		if len(p) > slots {
			p = p[:slots]
		}
		// distintivo: comprime o nome nos slots restantes
		rest := slots - len(p)
		distinct := lettersFrom(StripGeneric(name), rest, true)
		return pad(p + string(distinct))
	}
	base := StripGeneric(name)
	words := tokenize(base)
	if len(words) == 0 {
		words = tokenize(name) // o nome era só genérico — usa-o inteiro
		if len(words) == 0 {
			return pad("")
		}
	}

	if whole && len(words) >= 2 && len(words) < slots {
		if p, ok := numberedPick(words, slots); ok {
			return pad(string(p))
		}
	}
	var picked []byte
	switch {
	case len(words) >= slots:
		// iniciais das primeiras slots palavras
		for _, w := range words {
			if len(picked) >= slots {
				break
			}
			picked = append(picked, upper(w[0]))
		}
	case len(words) >= 2:
		// distribui os slots entre as palavras: consoantes de cada, 2+2 típico
		per := slots / len(words)
		if per < 1 {
			per = 1
		}
		for _, w := range words {
			picked = append(picked, lettersFrom(w, per, true)...)
		}
		// se faltou (poucas consoantes), completa com a estratégia de 1-palavra
		if len(picked) < slots {
			picked = append(picked, lettersFrom(strings.Join(words, ""), slots-len(picked), false)...)
		}
	default:
		// 1 palavra: consoantes primeiro, depois vogais
		picked = lettersFrom(words[0], slots, false)
	}
	return pad(string(picked))
}

// lettersFrom colhe até n letras de w. Se consonantsOnly, mira consoantes primeiro
// (mantendo a 1ª letra mesmo se vogal, como o guide: "aLRTS"→ mantém a inicial);
// senão colhe consoantes e depois vogais na ordem do nome.
func lettersFrom(w string, n int, preferInitial bool) []byte {
	var out []byte
	if n <= 0 || w == "" {
		return out
	}
	// sempre tenta a 1ª letra como âncora (inicial da palavra) — the first letter or digit,
	// never a bracket or a sign before it (`[slug]` gives S)
	start := 0
	if preferInitial {
		for start < len(w) && !isLetter(w[start]) && !isDigit(w[start]) {
			start++
		}
		if start == len(w) {
			return out
		}
		out = append(out, upper(w[start]))
		start++
	}
	// consoantes
	for i := start; i < len(w) && len(out) < n; i++ {
		if isConsonant(w[i]) {
			out = append(out, upper(w[i]))
		}
	}
	// vogais/dígitos, se ainda faltar
	for i := 0; i < len(w) && len(out) < n; i++ {
		if isVowel(w[i]) || isDigit(w[i]) {
			c := upper(w[i])
			if !contains(out, c) || isDigit(w[i]) {
				out = append(out, c)
			}
		}
	}
	return out
}

// GenerateUnique resolve colisão (Camada 3): parte do código canônico e, se já
// tomado, varia deterministicamente até achar um livre. `taken` são os códigos já em
// uso no namespace. Determinístico dado (name, taken).
func GenerateUnique(name string, taken map[string]bool) string {
	return GenerateUniqueWithPrefix(name, "", taken)
}

// GenerateUniqueWithPrefix é GenerateUnique honrando o prefixo de módulo (Camada 1).
func GenerateUniqueWithPrefix(name, prefix string, taken map[string]bool) string {
	return varyUnique(GenerateWithPrefix(name, prefix), prefix, taken)
}

// varyUnique is the code, or, when taken, the first free one the blind tiebreak gives: the last
// letter tried from A to Z, then the one before it, the prefix's positions kept.
func varyUnique(code, prefix string, taken map[string]bool) string {
	if !taken[code] {
		return code
	}
	// colisão: troca a última letra por A..Z, depois a penúltima — busca
	// determinística por um código livre (Camada 3 do SPEC_GUIDE, forma agnóstica).
	// Preserva o prefixo (as primeiras len(prefix) posições não mudam).
	fixed := len(prefix)
	if fixed > Slots {
		fixed = Slots
	}
	runes := []byte(code)
	for pos := len(runes) - 1; pos >= fixed; pos-- { // não mexe nas posições do prefixo
		orig := runes[pos]
		for c := byte('A'); c <= 'Z'; c++ {
			if c == orig {
				continue
			}
			runes[pos] = c
			if cand := string(runes); !taken[cand] {
				return cand
			}
		}
		runes[pos] = orig
	}
	return code // desistiu (namespace saturado) — devolve o canônico
}

// ModulePrefix deriva um prefixo de 2 chars de um nome de módulo (auth→AU,
// family→FM, inventory→IV...) — o mesmo espírito do gerador, comprimido a 2 slots.
// Usado pelo init para DEDUZIR os prefixos de módulo a partir da Estrutura, em vez
// de uma tabela hardcoded.
func ModulePrefix(module string) string {
	letters := lettersFrom(module, 2, true)
	return pad2(string(letters))
}

func pad2(s string) string {
	s = strings.ToUpper(s)
	for len(s) < 2 {
		s += "X"
	}
	return s[:2]
}

func pad(s string) string { return padTo(s, Slots) }

// cut is the letters upper-cased and cut to the slots, without padding.
func cut(s string, slots int) string {
	s = codeChars(s)
	if len(s) > slots {
		return s[:slots]
	}
	return s
}

func padTo(s string, slots int) string {
	s = codeChars(s)
	for len(s) < slots {
		s += "X"
	}
	return s[:slots]
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

func contains(bs []byte, c byte) bool {
	for _, b := range bs {
		if b == c {
			return true
		}
	}
	return false
}

// Liga o gerador ao `code_lengths` do projeto na carga da config.
//
// `init` no pacote do GERADOR, e não no `config`, pela mesma razão que o
// SetCanonicalGateResolver mora no `initx`: quem tem a dependência é quem se registra, e
// assim `config` continua sem importar ninguém — é a base da pilha.
func init() { config.SetSlotsHook(SetSlots) }

// Pad completa um código existente até `Slots` com X — a MESMA regra do gerador.
//
// Exportado para o `anchors code list --check`: quando um código está com o comprimento
// errado, o conserto é completá-lo, não gerar outro. `MTVR` → `MTVRX` preserva a escolha de
// quem nomeou; `MTVR` → `LRTS` (regenerar do nome) a descartaria — e testado no app de referência, o
// gerado divergia do declarado em 5 de 5 casos sem nenhum deles estar errado.
func Pad(s string) string { return pad(s) }

// Derivable says whether c is a code the generator gives for one of the names: the code it
// generates for the name at c's length — one the project declares —, with the layer's module
// prefix when there is one, or that code with one letter after the prefix changed, as a
// collision is resolved (`GenerateUniqueWithPrefix`). It returns, when it is not, the codes
// generated for the names at c's length, the closest reading of what was expected.
func Derivable(c string, names []string, prefix string, lengths []int) (bool, []string) {
	declared := false
	for _, l := range lengths {
		if l == len(c) {
			declared = true
		}
	}
	if !declared {
		return false, nil
	}
	fixed := len(prefix)
	var want []string
	seen := map[string]bool{}
	for _, n := range names {
		if strings.TrimSpace(n) == "" {
			continue
		}
		g := GenerateAt(n, prefix, len(c))
		// A code generated before the ordinal prefix was dropped, with its digits, or before a
		// numbered word was kept whole (legacyAt), is still the generator's.
		if oneLetterApart(c, g, fixed) || oneLetterApart(c, generateAt(n, prefix, len(c)), fixed) ||
			oneLetterApart(c, legacyAt(StripOrdinal(n), prefix, len(c)), fixed) || oneLetterApart(c, legacyAt(n, prefix, len(c)), fixed) {
			return true, nil
		}
		if !seen[g] {
			seen[g] = true
			want = append(want, g)
		}
	}
	return false, want
}

// oneLetterApart: equal, or different in exactly one position at or after fixed.
func oneLetterApart(c, g string, fixed int) bool {
	if len(c) != len(g) {
		return false
	}
	diff := 0
	for i := 0; i < len(c); i++ {
		if c[i] != g[i] {
			if i < fixed {
				return false
			}
			diff++
		}
	}
	return diff <= 1
}
