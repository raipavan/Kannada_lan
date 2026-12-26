package vm

import (
	"strings"
	"testing"

	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/parser"
)

func runProgram(t *testing.T, src string, inputs ...string) (string, *diag.NammaError) {
	t.Helper()
	toks, lerr := lexer.Tokenize(src)
	if lerr != nil {
		return "", lerr
	}
	prog, perr := parser.Parse(toks, src)
	if perr != nil {
		return "", perr
	}
	comp := compiler.New()
	if cerr := comp.Compile(prog, src); cerr != nil {
		return "", cerr
	}
	var out []string
	inIdx := 0
	host := Host{
		OnPrint: func(text string) {
			out = append(out, text)
		},
		OnInput: func(prompt string) (string, error) {
			out = append(out, prompt)
			if inIdx < len(inputs) {
				v := inputs[inIdx]
				inIdx++
				return v, nil
			}
			return "", nil
		},
	}
	machine := New(comp.Bytecode(), src, host)
	rerr := machine.Run()
	return strings.Join(out, "\n"), rerr
}

func TestPairedFactorialParity(t *testing.T) {
	kanglish := `kelsa factorial(n):
    ondvele n <= 1:
        vapas 1
    illandre:
        vapas n * factorial(n - 1)

helu(factorial(5))
`
	kannada := `ಕಾರ್ಯ factorial(n):
    ಒಂದುವೇಳೆ n <= ೧:
        ವಾಪಸ್ ೧
    ಇಲ್ಲದಿದ್ದರೆ:
        ವಾಪಸ್ n * factorial(n - ೧)

ಹೇಳು(factorial(೫))
`
	out1, err1 := runProgram(t, kanglish)
	if err1 != nil {
		t.Fatalf("kanglish error: %v", err1)
	}
	out2, err2 := runProgram(t, kannada)
	if err2 != nil {
		t.Fatalf("kannada error: %v", err2)
	}
	if out1 != "120" || out2 != "120" {
		t.Fatalf("got kanglish=%q, kannada=%q; want 120", out1, out2)
	}
}

func TestClosuresAndMutation(t *testing.T) {
	src := `kelsa make_counter(start):
    idu count = start
    kelsa inc():
        count += 1
        vapas count
    vapas inc

c = make_counter(10)
helu(c())
helu(c())
helu(c())
`
	out, err := runProgram(t, src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "11\n12\n13"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestListsDictsGraphemesAndLoops(t *testing.T) {
	src := `idu hesaru = "ಕನ್ನಡ"
helu(udda(hesaru))
helu(hesaru[-1])

idu patti = [10, 20, 30]
serisu(patti, 40)
helu(motta(patti))
helu(patti[-1])

idu jaga = {"ooru": "Bengaluru", "rajya": "Karnataka"}
helu(jaga["ooru"])

idu total = 0
prati i olage shreni(1, 10):
    ondvele i == 6:
        nillisu
    ondvele i % 2 == 0:
        munduvari
    total += i
helu(total)
`
	out, err := runProgram(t, src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "3\nಡ\n100\n40\nBengaluru\n9"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestKeluInputAndKannadaDigits(t *testing.T) {
	src := `idu vayassu = sankhye(kelu("Age:"))
helu(vayassu + 5)
`
	out, err := runProgram(t, src, "೨೦")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "Age:\n25"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestDivisionByZeroAndInfiniteLoopGuard(t *testing.T) {
	_, err := runProgram(t, "helu(10 / 0)\n")
	if err == nil || err.Kind != "RuntimeError" {
		t.Fatalf("expected RuntimeError for div by zero, got %v", err)
	}
	formatted := diag.FormatError(err, diag.LangBoth)
	if !strings.Contains(formatted, "ಸೊನ್ನೆ") || !strings.Contains(formatted, "zero") {
		t.Fatalf("expected bilingual message, got:\n%s", formatted)
	}

	_, loopErr := runProgram(t, "iruvavaregu sari:\n    idu x = 1\n")
	if loopErr == nil || !strings.Contains(loopErr.EnMessage, "infinite loop") {
		t.Fatalf("expected infinite loop step guard error, got %v", loopErr)
	}
}

func TestUndefinedVariableError(t *testing.T) {
	_, err := runProgram(t, "helu(missing_var)\n")
	if err == nil || err.Kind != "CompileError" {
		t.Fatalf("expected CompileError for undefined variable, got %v", err)
	}
}

func TestVibhajisuJodisuBadalisu(t *testing.T) {
	kanglish := `idu words = vibhajisu("  namaskara   bengaluru  ")
helu(words)
helu(jodisu(words, "-"))
helu(jodisu([1, 2, 3]))
idu csv = vibhajisu("a,b,c", ",")
helu(jodisu(csv, " | "))
helu(badalisu("namma ooru mysuru mysuru", "mysuru", "bengaluru"))
`
	kannada := `ಇದು ಪದಗಳು = ವಿಭಜಿಸು("  ನಮಸ್ಕಾರ   ಬೆಂಗಳೂರು  ")
ಹೇಳು(ಪದಗಳು)
ಹೇಳು(ಜೋಡಿಸು(ಪದಗಳು, "-"))
ಹೇಳು(ಜೋಡಿಸು([೧, ೨, ೩]))
ಇದು ಸಿಎಸ್ವಿ = ವಿಭಜಿಸು("ಕ,ಖ,ಗ", ",")
ಹೇಳು(ಜೋಡಿಸು(ಸಿಎಸ್ವಿ, " | "))
ಹೇಳು(ಬದಲಿಸು("ನಮ್ಮ ಊರು ಮೈಸೂರು ಮೈಸೂರು", "ಮೈಸೂರು", "ಬೆಂಗಳೂರು"))
`
	out1, err1 := runProgram(t, kanglish)
	if err1 != nil {
		t.Fatalf("kanglish error: %v", err1)
	}
	want1 := "[\"namaskara\", \"bengaluru\"]\nnamaskara-bengaluru\n123\na | b | c\nnamma ooru bengaluru bengaluru"
	if out1 != want1 {
		t.Fatalf("kanglish got %q, want %q", out1, want1)
	}

	out2, err2 := runProgram(t, kannada)
	if err2 != nil {
		t.Fatalf("kannada error: %v", err2)
	}
	want2 := "[\"ನಮಸ್ಕಾರ\", \"ಬೆಂಗಳೂರು\"]\nನಮಸ್ಕಾರ-ಬೆಂಗಳೂರು\n123\nಕ | ಖ | ಗ\nನಮ್ಮ ಊರು ಬೆಂಗಳೂರು ಬೆಂಗಳೂರು"
	if out2 != want2 {
		t.Fatalf("kannada got %q, want %q", out2, want2)
	}
}

func TestUlthaGraphemeAndList(t *testing.T) {
	kanglish := `helu(ultha("ಕನ್ನಡ"))
helu(ultha("namma"))
idu orig = [1, 2, 3]
idu rev = ultha(orig)
helu(rev)
helu(orig)
`
	kannada := `ಹೇಳು(ಉಲ್ಟಾ("ಕನ್ನಡ"))
ಹೇಳು(ಉಲ್ಟಾ("ನಮಸ್ಕಾರ"))
ಇದು ಮೂಲ = [೧, ೨, ೩]
ಇದು ತಿರುಗು = ಉಲ್ಟಾ(ಮೂಲ)
ಹೇಳು(ತಿರುಗು)
ಹೇಳು(ಮೂಲ)
`
	out1, err1 := runProgram(t, kanglish)
	if err1 != nil {
		t.Fatalf("kanglish error: %v", err1)
	}
	want1 := "ಡನ್ನಕ\namman\n[3, 2, 1]\n[1, 2, 3]"
	if out1 != want1 {
		t.Fatalf("kanglish got %q, want %q", out1, want1)
	}

	out2, err2 := runProgram(t, kannada)
	if err2 != nil {
		t.Fatalf("kannada error: %v", err2)
	}
	want2 := "ಡನ್ನಕ\nರಸ್ಕಾಮನ\n[3, 2, 1]\n[1, 2, 3]"
	if out2 != want2 {
		t.Fatalf("kannada got %q, want %q", out2, want2)
	}
}

func TestKramabaddhaAndErrors(t *testing.T) {
	kanglish := `idu nums = [30, 5, 10, 2]
idu sortedNums = kramabaddha(nums)
helu(sortedNums)
helu(nums)
idu strs = ["mysuru", "bengaluru", "hubballi"]
helu(kramabaddha(strs))
helu(kramabaddha([]))
`
	kannada := `ಇದು ಸಂಖ್ಯೆಗಳು = [೩೦, ೫, ೧೦, ೨]
ಇದು ಕ್ರಮ = ಕ್ರಮಬದ್ಧ(ಸಂಖ್ಯೆಗಳು)
ಹೇಳು(ಕ್ರಮ)
ಹೇಳು(ಸಂಖ್ಯೆಗಳು)
ಇದು ಪದಗಳು = ["ಮೈಸೂರು", "ಬೆಂಗಳೂರು", "ಹುಬ್ಬಳ್ಳಿ"]
ಹೇಳು(ಕ್ರಮಬದ್ಧ(ಪದಗಳು))
ಹೇಳು(ಕ್ರಮಬದ್ಧ([]))
`
	out1, err1 := runProgram(t, kanglish)
	if err1 != nil {
		t.Fatalf("kanglish error: %v", err1)
	}
	want1 := "[2, 5, 10, 30]\n[30, 5, 10, 2]\n[\"bengaluru\", \"hubballi\", \"mysuru\"]\n[]"
	if out1 != want1 {
		t.Fatalf("kanglish got %q, want %q", out1, want1)
	}

	out2, err2 := runProgram(t, kannada)
	if err2 != nil {
		t.Fatalf("kannada error: %v", err2)
	}
	want2 := "[2, 5, 10, 30]\n[30, 5, 10, 2]\n[\"ಬೆಂಗಳೂರು\", \"ಮೈಸೂರು\", \"ಹುಬ್ಬಳ್ಳಿ\"]\n[]"
	if out2 != want2 {
		t.Fatalf("kannada got %q, want %q", out2, want2)
	}

	// Mixed types must fail with bilingual RuntimeError.
	_, mixedErr := runProgram(t, `helu(kramabaddha([1, "two", 3]))`+"\n")
	if mixedErr == nil || mixedErr.Kind != "RuntimeError" {
		t.Fatalf("expected RuntimeError for mixed-type kramabaddha, got %v", mixedErr)
	}
	if !strings.Contains(mixedErr.KnMessage, "ಕ್ರಮಬದ್ಧ") || !strings.Contains(mixedErr.EnMessage, "kramabaddha") {
		t.Fatalf("expected bilingual error for mixed-type kramabaddha, got kn=%q en=%q", mixedErr.KnMessage, mixedErr.EnMessage)
	}
}

func TestYadrichhikaBoundsAndErrors(t *testing.T) {
	kanglish := `idu ok = sari
prati i olage shreni(100):
    idu r = yadrichhika(1, 10)
    ondvele r < 1 athava r > 10 athava purnanka(r) != r:
        ok = tappu
helu(ok)
helu(yadrichhika(7, 7))
`
	kannada := `ಇದು ಸರಿ_ಆಗಿದೆಯೇ = ಸರಿ
ಪ್ರತಿ i ಒಳಗೆ ಶ್ರೇಣಿ(೧೦೦):
    ಇದು r = ಯಾದೃಚ್ಛಿಕ(೧, ೧೦)
    ಒಂದುವೇಳೆ r < ೧ ಅಥವಾ r > ೧೦ ಅಥವಾ ಪೂರ್ಣಾಂಕ(r) != r:
        ಸರಿ_ಆಗಿದೆಯೇ = ತಪ್ಪು
ಹೇಳು(ಸರಿ_ಆಗಿದೆಯೇ)
ಹೇಳು(ಯಾದೃಚ್ಛಿಕ(೭, ೭))
`
	out1, err1 := runProgram(t, kanglish)
	if err1 != nil {
		t.Fatalf("kanglish error: %v", err1)
	}
	if out1 != "sari\n7" {
		t.Fatalf("kanglish got %q, want %q", out1, "sari\n7")
	}

	out2, err2 := runProgram(t, kannada)
	if err2 != nil {
		t.Fatalf("kannada error: %v", err2)
	}
	if out2 != "sari\n7" {
		t.Fatalf("kannada got %q, want %q", out2, "sari\n7")
	}

	// Ensure both bounds (1 and 3) are actually reachable over many draws.
	reach := `idu seen = [0, 0, 0]
prati i olage shreni(200):
    idu r = yadrichhika(1, 3)
    seen[r - 1] = 1
helu(motta(seen))
`
	reachOut, reachErr := runProgram(t, reach)
	if reachErr != nil {
		t.Fatalf("reachability test error: %v", reachErr)
	}
	if reachOut != "3" {
		t.Fatalf("expected all 3 values in [1,3] to be hit in 200 draws, got motta=%q", reachOut)
	}

	// Invalid cases: min > max, non-integer, wrong arg type/count.
	invalidCases := []string{
		`helu(yadrichhika(10, 5))` + "\n",
		`helu(yadrichhika(1.5, 5))` + "\n",
		`helu(yadrichhika("1", 5))` + "\n",
		`helu(yadrichhika(1))` + "\n",
	}
	for _, tc := range invalidCases {
		_, err := runProgram(t, tc)
		if err == nil || err.Kind != "RuntimeError" {
			t.Fatalf("expected RuntimeError for %q, got %v", tc, err)
		}
	}
}

func TestNewStdlibErrorCases(t *testing.T) {
	cases := []string{
		`helu(vibhajisu())` + "\n",
		`helu(vibhajisu(123))` + "\n",
		`helu(vibhajisu("a,b", 1))` + "\n",
		`helu(jodisu("not-list"))` + "\n",
		`helu(jodisu([1, 2], 5))` + "\n",
		`helu(badalisu("a", "b"))` + "\n",
		`helu(badalisu("a", 1, "c"))` + "\n",
		`helu(ultha(123))` + "\n",
		`helu(ultha())` + "\n",
		`helu(kramabaddha("not-list"))` + "\n",
		`helu(kramabaddha([sari, tappu]))` + "\n",
	}
	for _, tc := range cases {
		_, err := runProgram(t, tc)
		if err == nil || err.Kind != "RuntimeError" {
			t.Fatalf("expected RuntimeError for %q, got %v", tc, err)
		}
		if err.KnMessage == "" || err.EnMessage == "" {
			t.Fatalf("expected bilingual error for %q, got kn=%q en=%q", tc, err.KnMessage, err.EnMessage)
		}
	}
}
