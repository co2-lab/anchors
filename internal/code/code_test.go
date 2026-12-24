// @anchors
//   code: CDTSA
//   ref: CDGNC

package code

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

// withSlots runs the test at a fixed generated length and restores it afterwards.
func withSlots(t *testing.T, n int) {
	t.Helper()
	prev := Slots
	Slots = n
	t.Cleanup(func() { Slots = prev })
}

func TestGenerateShape(t *testing.T) {
	t.Run("CDGNC-B05: A single word takes consonants before vowels", func(t *testing.T) {})
	withSlots(t, 5)
	// I do not demand the reference app's EXACT code for every name; I demand the SHAPE:
	// Slots chars, upper case, deterministic.
	for _, name := range []string{"Spacer", "Divider", "HomeScreen", "Button", "LoginScreen"} {
		c := Generate(name)
		if len(c) != Slots {
			t.Errorf("%s → %q: want %d chars", name, c, Slots)
		}
		for i := 0; i < len(c); i++ {
			if !(c[i] >= 'A' && c[i] <= 'Z') && !(c[i] >= '0' && c[i] <= '9') {
				t.Errorf("%s → %q: a char that is not upper case or a digit", name, c)
			}
		}
	}
	for name, want := range map[string]string{
		"Spacer": "SPCRA", "Login": "LGNOI", "AlertsScreen": "LRTSA",
		// z and Z are consonants, 0 and 9 are digits: the ends of each range count.
		"Buzz": "BZZUX", "BUZZ": "BZZUX", "X0": "X0XXX", "X9": "X9XXX",
		// a vowel repeated in another case is taken once: "Anna" has one A, not two.
		"Anna": "NNAXX",
	} {
		if got := Generate(name); got != want {
			t.Errorf("%s → %q, want %q", name, got, want)
		}
	}
}

func TestStripGeneric(t *testing.T) {
	t.Run("CDGNC-B01: Generic suffixes are dropped unless they are the whole name", func(t *testing.T) {})
	cases := map[string]string{
		"LoginScreen": "Login", "AlertSheet": "Alert", "ScrollableLayout": "Scrollable",
		"Button": "Button", "Screen": "Screen", // only the generic → kept
	}
	for in, want := range cases {
		if got := StripGeneric(in); got != want {
			t.Errorf("StripGeneric(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenerate_wordSplitting(t *testing.T) {
	t.Run("CDGNC-B02: Words are split at separators, camel case and acronyms", func(t *testing.T) {})
	withSlots(t, 5)
	for name, want := range map[string]string{"user_profile-edit": "UPESR", "ABCParser": "ABPRB"} {
		if got := Generate(name); got != want {
			t.Errorf("%s → %q, want %q", name, got, want)
		}
	}
	// The ends of each letter range decide a boundary as much as the middle does.
	for name, want := range map[string][]string{
		"fooAbc":    {"foo", "Abc"},
		"fooZed":    {"foo", "Zed"},
		"dataBase":  {"data", "Base"},
		"fizzBuzz":  {"fizz", "Buzz"},
		"fooB":      {"foo", "B"},
		"AParser":   {"A", "Parser"},
		"XYZParser": {"XYZ", "Parser"},
		"XMLTzar":   {"XML", "Tzar"},
		"ABC":       {"ABC"},
		// only a lowercase ASCII letter after the capital closes an acronym; é is not one
		"ABCé": {"ABCé"},
	} {
		if got := tokenize(name); !reflect.DeepEqual(got, want) {
			t.Errorf("tokenize(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestGenerate_longNameTakesInitials(t *testing.T) {
	t.Run("CDGNC-B03: A long name takes the initials", func(t *testing.T) {})
	withSlots(t, 5)
	if got := Generate("UserProfileEditFormDraft"); got != "UPEFD" {
		t.Errorf("UserProfileEditFormDraft → %q, want UPEFD", got)
	}
}

func TestGenerateMultiWordUsesEachWord(t *testing.T) {
	t.Run("CDGNC-B04: A two-word name takes letters from each word", func(t *testing.T) {})
	withSlots(t, 5)
	// TransactionDetail (2 words) → must draw from both: T...D...
	c := Generate("TransactionDetail")
	if c != "TRDTT" {
		t.Errorf("TransactionDetail → %q, want TRDTT", c)
	}
	if c[0] != 'T' || !contains([]byte(c), 'D') {
		t.Errorf("TransactionDetail → %q: must start with T and hold the D of the 2nd word", c)
	}
	// A word short of consonants completes its share with vowels, and never takes more than
	// its share: the next word keeps its own.
	withSlots(t, 6)
	if got := Generate("AudioPlayer"); got != "ADUPLY" {
		t.Errorf("AudioPlayer at 6 → %q, want ADUPLY", got)
	}
}

func TestGenerateUniqueResolvesCollision(t *testing.T) {
	t.Run("CDGNC-I01: Generation is deterministic and a resolved code is free", func(t *testing.T) {})
	base := Generate("Spacer")
	taken := map[string]bool{base: true}
	got := GenerateUnique("Spacer", taken)
	if got == base {
		t.Fatalf("collision not resolved: %q == %q", got, base)
	}
	if taken[got] {
		t.Fatalf("the resolved code %q is still taken", got)
	}
	if len(got) != Slots {
		t.Fatalf("the resolved code %q does not have %d chars", got, Slots)
	}
	if again := GenerateUnique("Spacer", taken); again != got {
		t.Fatalf("not deterministic: %q then %q", got, again)
	}
}

func TestGenerateUnique_prefixAndCanonical(t *testing.T) {
	t.Run("CDGNC-B08: A collision varies the last position and keeps the prefix", func(t *testing.T) {})
	withSlots(t, 5)
	if got := GenerateUnique("Divider", map[string]bool{}); got != Generate("Divider") {
		t.Errorf("without a collision it should return the generated code, got %q", got)
	}
	taken := map[string]bool{"AULGN": true}
	if got := GenerateUniqueWithPrefix("Login", "AU", taken); got != "AULGA" {
		t.Errorf("collision on AULGN → %q, want AULGA (last position varied, prefix kept)", got)
	}
	// With the whole last position taken, the one before varies — but never the prefix.
	for c := byte('A'); c <= 'Z'; c++ {
		taken["AULG"+string(c)] = true
	}
	if got := GenerateUniqueWithPrefix("Login", "AU", taken); got[:2] != "AU" || got == "AULGN" || taken[got] {
		t.Errorf("a full last position → %q, want a free code that keeps the AU prefix", got)
	}
	// Every position outside the prefix full: the prefix is still never varied.
	for pos := 2; pos < 5; pos++ {
		for c := byte('A'); c <= 'Z'; c++ {
			v := []byte("AULGN")
			v[pos] = c
			taken[string(v)] = true
		}
	}
	if got := GenerateUniqueWithPrefix("Login", "AU", taken); got != "AULGN" {
		t.Errorf("only the prefix positions left → %q, want AULGN: the prefix is never varied", got)
	}
	// Z is tried too: with A..Y taken in the last position, the last position becomes Z.
	upToY := map[string]bool{}
	for c := byte('A'); c < 'Z'; c++ {
		upToY["AULG"+string(c)] = true
	}
	if got := GenerateUniqueWithPrefix("Login", "AU", upToY); got != "AULGZ" {
		t.Errorf("A..Y taken in the last position → %q, want AULGZ", got)
	}
	// The first position after the prefix is varied too, when every later one is full.
	laterFull := map[string]bool{}
	for pos := 3; pos < 5; pos++ {
		for c := byte('A'); c <= 'Z'; c++ {
			v := []byte("AULGN")
			v[pos] = c
			laterFull[string(v)] = true
		}
	}
	if got := GenerateUniqueWithPrefix("Login", "AU", laterFull); got != "AUAGN" {
		t.Errorf("positions after the third full → %q, want AUAGN", got)
	}
}

func TestGenerateUnique_saturatedNamespaceReturnsTheGeneratedCode(t *testing.T) {
	t.Run("CDGNC-X01: A saturated namespace returns the generated code", func(t *testing.T) {})
	base := Generate("Spacer")
	taken := map[string]bool{base: true}
	for pos := 0; pos < len(base); pos++ {
		for c := byte('A'); c <= 'Z'; c++ {
			v := []byte(base)
			v[pos] = c
			taken[string(v)] = true
		}
	}
	if got := GenerateUnique("Spacer", taken); got != base {
		t.Errorf("saturated namespace → %q, want the generated %q", got, base)
	}
}

func TestShortNamePadsWithX(t *testing.T) {
	t.Run("CDGNC-B06: Short codes are padded with X and existing codes are completed the same way", func(t *testing.T) {})
	withSlots(t, 5)
	// a short name → completed with X ("Ok" has few letters)
	if c := Generate("Ok"); c != "KOXXX" {
		t.Fatalf("Ok → %q, want KOXXX", c)
	}
	if got := Pad("mtvr"); got != "MTVRX" {
		t.Errorf("Pad(mtvr) = %q, want MTVRX", got)
	}
	if got := Pad("ABCDEFG"); got != "ABCDE" {
		t.Errorf("Pad(ABCDEFG) = %q, want ABCDE", got)
	}
}

func TestGenerateWithPrefix(t *testing.T) {
	t.Run("CDGNC-B07: A module prefix starts the code", func(t *testing.T) {})
	withSlots(t, 5)
	if got := GenerateWithPrefix("Login", "au"); got != "AULGN" {
		t.Errorf("Login with prefix au → %q, want AULGN", got)
	}
	if got := GenerateWithPrefix("Login", "abcdefg"); got != "ABCDE" {
		t.Errorf("Login with prefix abcdefg → %q, want ABCDE", got)
	}
}

func TestModulePrefix(t *testing.T) {
	t.Run("CDGNC-B09: The module prefix is the initial and the first consonant", func(t *testing.T) {})
	for in, want := range map[string]string{"auth": "AT", "family": "FM", "i": "IX"} {
		if got := ModulePrefix(in); got != want {
			t.Errorf("ModulePrefix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSlots_followTheProjectsSmallestLength(t *testing.T) {
	t.Run("CDGNC-B10: The generated length follows the smallest declared length", func(t *testing.T) {})
	withSlots(t, 5)
	prevLengths := config.CodeLengths
	t.Cleanup(func() { config.SetCodeLengths(prevLengths) })

	p := filepath.Join(t.TempDir(), "anchors.yaml")
	if err := os.WriteFile(p, []byte("code_lengths: [5, 4]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(p); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if Slots != 4 || Generate("Login") != "LGNO" {
		t.Fatalf("after loading code_lengths [5, 4]: Slots=%d, Login → %q; want 4, LGNO", Slots, Generate("Login"))
	}
	SetSlots([]int{1})
	SetSlots(nil)
	if Slots != 4 {
		t.Errorf("lengths below 2 or none must leave the length unchanged, got %d", Slots)
	}
	SetSlots([]int{2})
	if Slots != 2 {
		t.Errorf("a declared length of 2 is the smallest accepted, got %d", Slots)
	}
}

func TestGenerate_accentedNames(t *testing.T) {
	t.Run("CDGNC-B11: A name's letters are taken without their accents, and any other character outside A–Z and 0–9 ends a word: the code is always of letters and digits", func(t *testing.T) {})
	for name, want := range map[string]string{
		"Resposta à proposta": Generate("Resposta a proposta"),
		"Ação de cobrança":    Generate("Acao de cobranca"),
		"Configuração":        Generate("Configuracao"),
	} {
		got := Generate(name)
		if got != want {
			t.Errorf("%q: %q, want %q (its letters without accents)", name, got, want)
		}
	}
	for _, name := range []string{"Straße", "Ελληνικά Login", "Résumé"} {
		for _, r := range Generate(name) {
			if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
				t.Errorf("%q gave %q: a code is letters and digits", name, Generate(name))
				break
			}
		}
	}
}

func TestGenerateAtAndDerivable(t *testing.T) {
	t.Run("CDGNC-B12: A code is generated at a given length without changing the generated one", func(t *testing.T) {
		before := Slots
		if c := GenerateAt("MonitorRuns", "", 4); len(c) != 4 {
			t.Errorf("four slots: %q", c)
		}
		if c := GenerateAt("MonitorRuns", "", 6); len(c) != 6 {
			t.Errorf("six slots: %q", c)
		}
		if Slots != before || GenerateAt("MonitorRuns", "", Slots) != Generate("MonitorRuns") {
			t.Error("generating at a length must not change the generated one")
		}
	})
	t.Run("CDGNC-B13: A code is derivable from names when the generator gives it, or a collision's variation of it", func(t *testing.T) {
		gen := GenerateAt("MonitorRuns", "", 5)
		last := byte('A')
		if gen[4] == 'A' {
			last = 'B'
		}
		varied := gen[:4] + string(last)
		for _, c := range []string{gen, varied} {
			if ok, _ := Derivable(c, []string{"other", "MonitorRuns"}, "", []int{5}); !ok {
				t.Errorf("%s must be derivable", c)
			}
		}
		pre := GenerateAt("MonitorRuns", "AU", 5)
		if ok, _ := Derivable(pre, []string{"MonitorRuns"}, "AU", []int{5}); !ok {
			t.Errorf("the prefixed code %s must be derivable", pre)
		}
		if ok, want := Derivable("ZZQQK", []string{"MonitorRuns"}, "", []int{5}); ok || len(want) != 1 || want[0] != gen {
			t.Errorf("a code by hand is not derivable and returns the generated one: %v %v", ok, want)
		}
		if ok, _ := Derivable(GenerateAt("MonitorRuns", "", 4), []string{"MonitorRuns"}, "", []int{5}); ok {
			t.Error("a code of an undeclared length is derivable from nothing")
		}
	})
}

func TestStripOrdinal(t *testing.T) {
	t.Run("CDGNC-B14: A name's ordinal prefix is dropped before compressing", func(t *testing.T) {
		if Generate("02-identidade") != Generate("identidade") || Generate("001_init") != Generate("init") {
			t.Errorf("the ordinal is dropped: %s %s", Generate("02-identidade"), Generate("001_init"))
		}
		for _, whole := range []string{"2fa", "07"} {
			if StripOrdinal(whole) != whole {
				t.Errorf("%q is kept whole: %q", whole, StripOrdinal(whole))
			}
		}
		old := generateAt("02-identidade", "", 5)
		if old == Generate("identidade") {
			t.Fatalf("the old code must differ to prove anything: %s", old)
		}
		if ok, _ := Derivable(old, []string{"02-identidade"}, "", []int{5}); !ok {
			t.Errorf("the code with the ordinal's digits, %s, is still derivable", old)
		}
	})
}

func TestNumberedWordWhole(t *testing.T) {
	t.Run("CDGNC-B15: A numbered word enters the code whole", func(t *testing.T) {
		for name, want := range map[string]string{"V10 feature": "V10FT", "V12 video": "V12VD", "V10.script": "V10SC", "Login": legacyAt("Login", "", 5)} {
			if got := GenerateAt(name, "", 5); got != want {
				t.Errorf("%q gives %s, want %s", name, got, want)
			}
		}
		old := legacyAt("V10 feature", "", 5)
		if old != "V1FTV" {
			t.Fatalf("the old code is the one reported, V1FTV: %s", old)
		}
		if ok, _ := Derivable(old, []string{"V10 feature"}, "", []int{5}); !ok {
			t.Errorf("the code with the number cut, %s, is still derivable", old)
		}
		if ok, _ := Derivable(legacyAt("V10.script", "", 5), []string{"V10.script"}, "", []int{5}); !ok {
			t.Errorf("the dotted name compressed whole, %s, is still derivable", legacyAt("V10.script", "", 5))
		}
	})
}

func TestCodeHoldsOnlyLettersAndDigits(t *testing.T) {
	t.Run("CDGNC-B16: A code holds only letters and digits", func(t *testing.T) {
		valid := regexp.MustCompile(`^[A-Z0-9]+$`)
		if c, _ := FilledFromPath("page", "apps/site/src/app/selo/[slug]/page.tsx", "", 5); c != "PGAES" {
			t.Errorf("page under [slug] gives %s, want PGAES", c)
		}
		for _, p := range []string{"selo/[slug]/page.tsx", "app/(group)/page.tsx", "app/@slot/page.tsx", "app/[...all]/page.tsx", "docs/[[...rest]]/page.tsx"} {
			c, _ := FilledFromPath("page", p, "", 5)
			codes := append([]string{c}, GenericCandidates(p, "", 5)...)
			for _, c := range codes {
				if !valid.MatchString(c) {
					t.Errorf("%s gives %q, a character outside A–Z and 0–9", p, c)
				}
			}
		}
		for _, n := range []string{"[slug]", "(group)", "@slot", "[...all]", "selo [slug] page"} {
			if c := GenerateAt(n, "", 5); !valid.MatchString(c) {
				t.Errorf("%q gives %q", n, c)
			}
		}
	})
}

func TestStems(t *testing.T) {
	t.Run("CDGNC-B17: A unit's stems and a type's letters", func(t *testing.T) {
		if c := StemCandidates("useAdminCommand", 3); len(c) < 2 || c[0] != "UAC" || c[1] != "UCM" {
			t.Errorf("useAdminCommand: %v", c)
		}
		if c := StemCandidates("useFeed", 3); len(c) == 0 || c[0] != "UFD" {
			t.Errorf("useFeed: %v", c)
		}
		if TypeLetters("admin-hook", 2) != "HK" || TypeLetters("feature", 2) != "FT" {
			t.Errorf("a type's letters come from its last word: %s %s", TypeLetters("admin-hook", 2), TypeLetters("feature", 2))
		}
		if c := TypeLetterCandidates(2, "test", "vr.test.tsx"); !reflect.DeepEqual(c, []string{"TS", "VR"}) {
			t.Errorf("the suffix tells two files of one layer apart: %v", c)
		}
		if !InStemForm("UCMFT", "useAdminCommand", "feature") || InStemForm("SIDFT", "useAdminCommand", "feature") {
			t.Error("UCMFT is in stem form, SIDFT is not")
		}
	})
}
