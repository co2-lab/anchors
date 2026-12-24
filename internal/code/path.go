// @anchors
//   code: PTINP
//   ref: CFPCD

package code

import (
	"path/filepath"
	"strings"
)

// GenerateFromPath é a porta de alto nível: dado o CAMINHO de uma unidade, o NOME dela — o
// basename sem o que as layers acrescentam, que o projeto diz (`config.UnitName`) — e os
// códigos já tomados, devolve um código único e o MAIS SEMÂNTICO possível, sem prefixo de
// módulo declarado. A régua:
//
//   - basename GENÉRICO (handler/index/…) → o dir-pai É a identidade: comprime o
//     dir-pai (manage-metadata → MNMT). É DETERMINÍSTICO: independe de ordem, pois o
//     nome real (o dir) é o mesmo sempre.
//   - basename normal → algoritmo canônico (Camada 2), com o desempate cego de colisão
//     (GenerateUnique). NOTA: o desempate cego é determinístico DADO O MAPA, mas quem
//     leva o código "limpo" depende da ordem de criação (o primeiro fica com o
//     canônico, o segundo recebe a variação). Um desempate SIMÉTRICO (ambos
//     prefixados) exigiria reescrever o código do primeiro — uma operação de RENAME
//     (recode) que propaga por toda a unidade. Isso é uma feature própria (planejada à
//     parte), não um efeito colateral da geração. Aqui ficamos no cego determinístico.
//
// Quando a layer TEM code_prefix declarado, o chamador passa o prefixo e NÃO usa esta
// função (Camada 1 tem precedência — é dialeto curado do projeto).
// Whether the name is GENERIC — a role in its folder, not the unit (`handler`, `index`) — is
// the project's to say (`dialect.generic_basenames`); the caller asks it and passes it.
func GenerateFromPath(path, base string, generic bool, taken map[string]bool) string {
	return GenerateFromPathWithPrefix(path, base, "", generic, taken)
}

// GenerateFromPathWithPrefix is GenerateFromPath honouring the layer's module prefix.
//
// A generic name takes the first free code of GenericCandidates; when every one is taken,
// the parent folder's code with the blind collision tiebreak.
func GenerateFromPathWithPrefix(path, base, prefix string, generic bool, taken map[string]bool) string {
	if generic && parentDir(path) != "" {
		if c, ok := FilledFromPath(parentDir(path), filepath.ToSlash(filepath.Dir(path)), prefix, Slots); ok && !taken[c] {
			return c
		}
		for _, c := range GenericCandidates(path, prefix, Slots) {
			if !taken[c] {
				return c
			}
		}
		return GenerateUniqueWithPrefix(parentDir(path), prefix, taken)
	}
	// A name too short to fill the slots takes the letters of its folders, not X.
	if c, ok := FilledFromPath(base, path, prefix, Slots); ok {
		return varyUnique(c, prefix, taken)
	}
	return GenerateUniqueWithPrefix(base, prefix, taken)
}

// GenericCandidates are the codes a file whose name is generic — a role in its folder, not
// the unit (`handler`, `index`) — may take, in the order the generator tries them:
//
//  1. the parent folder's code (`functions/job-status/handler.ts` → the code of `job-status`);
//  2. for the folder above it — the grandparent —, its first letter and the parent's code
//     filling the rest; then its first two letters and less of the parent's; and so on while
//     the parent keeps at least one letter;
//  3. the same with the folder above that, and so on up to the root.
//
// Seventeen `handler.feature` files of one project, each in its function's folder, met in one
// name and exhausted the tiebreak: the folders tell them apart, and climbing them keeps the
// code read from where the file is. The letters of a folder are the ones the generator
// compresses its name to.
func GenericCandidates(p, prefix string, slots int) []string {
	dirs := strings.Split(filepath.ToSlash(filepath.Dir(p)), "/")
	clean := dirs[:0]
	for _, d := range dirs {
		if d != "" && d != "." && d != ".." {
			clean = append(clean, d)
		}
	}
	if len(clean) == 0 {
		return nil
	}
	parent := clean[len(clean)-1]
	pre := strings.ToUpper(prefix)
	if len(pre) > slots {
		pre = pre[:slots]
	}
	rest := slots - len(pre)
	seen := map[string]bool{}
	var out []string
	add := func(c string) {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	add(GenerateAt(parent, prefix, slots))
	if rest < 2 {
		return out
	}
	parentLetters := GenerateAt(parent, "", rest)
	for i := len(clean) - 2; i >= 0; i-- {
		ancestor := GenerateAt(clean[i], "", rest)
		for n := 1; n < rest; n++ {
			add(pre + ancestor[:n] + parentLetters[:rest-n])
		}
	}
	return out
}

// parentDir devolve o nome da pasta imediatamente acima do arquivo ("" se na raiz).
func parentDir(path string) string {
	d := filepath.Dir(path)
	if d == "." || d == "/" || d == "" {
		return ""
	}
	return filepath.Base(d)
}

// FilledFromPath is the code of a name too short to fill the slots (`V0`, `src`), completed
// with the letters of the folders above the path, nearest first — a folder named as the name
// itself skipped —, the X padding only for what they do not fill. A short name padded with X
// says nothing of the unit (V0XXX, V1XXX, SRCXX, reported from a project); its folders do.
// ok is false for a name that fills the slots.
func FilledFromPath(name, p, prefix string, slots int) (string, bool) {
	raw := cut(rawAt(StripOrdinal(name), prefix, slots), slots)
	if len(raw) >= slots {
		return "", false
	}
	self := strings.ToUpper(asciiName(StripOrdinal(name)))
	dirs := strings.Split(strings.ReplaceAll(p, "\\", "/"), "/")
	for i := len(dirs) - 2; i >= 0 && len(raw) < slots; i-- {
		d := dirs[i]
		if d == "" || d == "." || d == ".." || strings.ToUpper(asciiName(d)) == self {
			continue
		}
		raw += cut(string(lettersFrom(wordsOnly(asciiName(d)), slots-len(raw), true)), slots-len(raw))
	}
	return padTo(raw, slots), true
}

// DerivableFromPath says the code is the one FilledFromPath gives one of the names at the path,
// or one letter apart from it, the collision tiebreak; want are the filled codes to offer.
func DerivableFromPath(c string, names []string, p, prefix string) (bool, []string) {
	var want []string
	for _, n := range names {
		f, ok := FilledFromPath(n, p, prefix, len(c))
		if !ok {
			continue
		}
		if oneLetterApart(c, f, len(prefix)) {
			return true, nil
		}
		want = append(want, f)
	}
	return false, want
}
