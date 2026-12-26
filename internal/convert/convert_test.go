package convert

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/parser"
	"github.com/namma-kannada/namma/internal/textutil"
	"github.com/namma-kannada/namma/internal/vm"
)

func runProgram(t *testing.T, src string) (string, *diag.NammaError) {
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
	host := vm.Host{
		OnPrint: func(text string) {
			out = append(out, text)
		},
	}
	machine := vm.New(comp.Bytecode(), src, host)
	rerr := machine.Run()
	return strings.Join(out, "\n"), rerr
}

func TestRoundTripKannadaExamples(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "kannada")
	files, err := filepath.Glob(filepath.Join(dir, "*.nk"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(files) != 7 {
		t.Fatalf("expected 7 kannada examples, got %d", len(files))
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			rawBytes, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read failed: %v", err)
			}
			orig := textutil.NormalizeKannadaNFC(string(rawBytes))

			toKanglish, cerr := Convert(orig, TargetKanglish, DigitsKeep)
			if cerr != nil {
				t.Fatalf("kn -> kanglish failed: %v", cerr)
			}
			backToKn, cerr := Convert(toKanglish, TargetKannada, DigitsKeep)
			if cerr != nil {
				t.Fatalf("kanglish -> kn failed: %v", cerr)
			}
			if backToKn != orig {
				t.Fatalf("round-trip mismatch for %s:\n--- orig ---\n%s\n--- back ---\n%s", filepath.Base(file), orig, backToKn)
			}
		})
	}
}

func TestRoundTripKanglishExamples(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "kanglish")
	files, err := filepath.Glob(filepath.Join(dir, "*.nk"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(files) != 7 {
		t.Fatalf("expected 7 kanglish examples, got %d", len(files))
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			rawBytes, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read failed: %v", err)
			}
			orig := textutil.NormalizeKannadaNFC(string(rawBytes))

			toKn, cerr := Convert(orig, TargetKannada, DigitsKeep)
			if cerr != nil {
				t.Fatalf("kanglish -> kn failed: %v", cerr)
			}
			backToKanglish, cerr := Convert(toKn, TargetKanglish, DigitsKeep)
			if cerr != nil {
				t.Fatalf("kn -> kanglish failed: %v", cerr)
			}
			if backToKanglish != orig {
				t.Fatalf("round-trip mismatch for %s:\n--- orig ---\n%s\n--- back ---\n%s", filepath.Base(file), orig, backToKanglish)
			}
		})
	}
}

func TestConvertedExamplesExecuteIdentically(t *testing.T) {
	examples := []string{
		"01_namaskara.nk",
		"02_sama_besa.nk",
		"03_maggi.nk",
		"04_factorial.nk",
		"05_patti.nk",
	}

	for _, name := range examples {
		for _, pair := range []struct {
			srcDir string
			target Target
		}{
			{srcDir: "kannada", target: TargetKanglish},
			{srcDir: "kanglish", target: TargetKannada},
		} {
			t.Run(pair.srcDir+"/"+name, func(t *testing.T) {
				path := filepath.Join("..", "..", "examples", pair.srcDir, name)
				rawBytes, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read failed: %v", err)
				}
				orig := string(rawBytes)

				converted, cerr := Convert(orig, pair.target, DigitsKeep)
				if cerr != nil {
					t.Fatalf("convert failed: %v", cerr)
				}

				origOut, oerr := runProgram(t, orig)
				if oerr != nil {
					t.Fatalf("original run failed: %v", oerr)
				}
				convOut, rerr := runProgram(t, converted)
				if rerr != nil {
					t.Fatalf("converted run failed: %v\n--- converted ---\n%s", rerr, converted)
				}
				if convOut != origOut {
					t.Fatalf("output mismatch:\norig=%q\nconv=%q", origOut, convOut)
				}
			})
		}
	}
}

func TestCommentsAndStringsUntouched(t *testing.T) {
	src := `# helu ondvele ಇರುವವರೆಗೆ kelsa
idu msg = "helu ಇರುವವರೆಗೆ ondvele" # trailing comment: vapas ಪ್ರತಿಯು
helu('karya ಇಲ್ಲದಿದ್ದರೆ nija 123 ೪೫೬')
# final comment without newline: sari tappu`

	wantKn := `# helu ondvele ಇರುವವರೆಗೆ kelsa
ಇದು msg = "helu ಇರುವವರೆಗೆ ondvele" # trailing comment: vapas ಪ್ರತಿಯು
ಹೇಳು('karya ಇಲ್ಲದಿದ್ದರೆ nija 123 ೪೫೬')
# final comment without newline: sari tappu`

	gotKn, err := Convert(src, TargetKannada, DigitsKannada)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKn != wantKn {
		t.Fatalf("to kannada mismatch:\ngot:\n%s\nwant:\n%s", gotKn, wantKn)
	}

	gotBack, err := Convert(gotKn, TargetKanglish, DigitsASCII)
	if err != nil {
		t.Fatalf("unexpected error converting back: %v", err)
	}
	if gotBack != src {
		t.Fatalf("back to kanglish mismatch:\ngot:\n%s\nwant:\n%s", gotBack, src)
	}
}

func TestDigitConversions(t *testing.T) {
	src := "idu a = 123\nidu b = 45.67\nidu c = ೮೯\nidu d = ೧.೨೫\n"

	gotKn, err := Convert(src, TargetKannada, DigitsKannada)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantKn := "ಇದು a = ೧೨೩\nಇದು b = ೪೫.೬೭\nಇದು c = ೮೯\nಇದು d = ೧.೨೫\n"
	if gotKn != wantKn {
		t.Fatalf("DigitsKannada mismatch:\ngot:  %q\nwant: %q", gotKn, wantKn)
	}

	gotASCII, err := Convert(src, TargetKanglish, DigitsASCII)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantASCII := "idu a = 123\nidu b = 45.67\nidu c = 89\nidu d = 1.25\n"
	if gotASCII != wantASCII {
		t.Fatalf("DigitsASCII mismatch:\ngot:  %q\nwant: %q", gotASCII, wantASCII)
	}
}
