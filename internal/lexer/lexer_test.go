package lexer

import (
	"testing"

	"github.com/namma-kannada/namma/internal/token"
)

func TestDualScriptKeywordsAndKannadaIdentifiers(t *testing.T) {
	src := `ಇದು ಸಂಖ್ಯೆ = ೧೨೩
idu ವಿದ್ಯಾರ್ಥಿ = ೩.೧೪
ಒಂದುವೇಳೆ ಸಂಖ್ಯೆ > ೧೦:
    ಹೇಳು("ಸರಿ")
ಇಲ್ಲದಿದ್ದರೆ:
    ಹೇಳು("ತಪ್ಪು")
`
	toks, err := Tokenize(src)
	if err != nil {
		t.Fatalf("unexpected lex error: %v", err)
	}

	wantTypes := []token.TokenType{
		token.IDU, token.IDENTIFIER, token.EQUAL, token.NUMBER, token.NEWLINE,
		token.IDU, token.IDENTIFIER, token.EQUAL, token.NUMBER, token.NEWLINE,
		token.ONDVELE, token.IDENTIFIER, token.GREATER, token.NUMBER, token.COLON, token.NEWLINE,
		token.INDENT, token.IDENTIFIER, token.LPAREN, token.STRING, token.RPAREN, token.NEWLINE,
		token.DEDENT, token.ILLANDRE, token.COLON, token.NEWLINE,
		token.INDENT, token.IDENTIFIER, token.LPAREN, token.STRING, token.RPAREN, token.NEWLINE,
		token.DEDENT, token.EOF,
	}

	if len(toks) != len(wantTypes) {
		t.Fatalf("token count = %d, want %d\n%+v", len(toks), len(wantTypes), toks)
	}
	for i, wt := range wantTypes {
		if toks[i].Type != wt {
			t.Errorf("tok[%d] type = %s (%q), want %s", i, toks[i].Type, toks[i].Lexeme, wt)
		}
	}
	if toks[3].NumVal != 123 {
		t.Errorf("Kannada integer = %v, want 123", toks[3].NumVal)
	}
	if toks[8].NumVal != 3.14 {
		t.Errorf("Kannada decimal = %v, want 3.14", toks[8].NumVal)
	}
}

func TestMultilineBracketsSuppressIndent(t *testing.T) {
	src := "patti = [\n    1,\n    2,\n    3\n]\n"
	toks, err := Tokenize(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, tk := range toks {
		if tk.Type == token.INDENT || tk.Type == token.DEDENT {
			t.Fatalf("unexpected indent/dedent inside brackets: %+v", tk)
		}
	}
}

func TestTabIndentationRejected(t *testing.T) {
	src := "ondvele sari:\n\thelu(1)\n"
	_, err := Tokenize(src)
	if err == nil {
		t.Fatalf("expected tab indentation error, got nil")
	}
	if err.Kind != "LexError" {
		t.Fatalf("expected LexError, got %s", err.Kind)
	}
}

func TestTokenRuneOffsets(t *testing.T) {
	src := "# leading comment\nಇದು x = ೧೨ + \"ಹಲೋ\"\n\nಒಂದುವೇಳೆ x >= 10:\n    ಹೇಳು(x)\n"
	toks, err := Tokenize(src)
	if err != nil {
		t.Fatalf("unexpected lex error: %v", err)
	}
	runes := []rune(src)
	for _, tk := range toks {
		switch tk.Type {
		case token.NEWLINE, token.INDENT, token.DEDENT, token.EOF:
			if tk.RuneStart != 0 || tk.RuneEnd != 0 {
				t.Errorf("synthetic token %s should have 0..0 offsets, got %d..%d", tk.Type, tk.RuneStart, tk.RuneEnd)
			}
			continue
		}
		if tk.RuneStart < 0 || tk.RuneEnd <= tk.RuneStart || tk.RuneEnd > len(runes) {
			t.Fatalf("invalid offsets for token %+v (len=%d)", tk, len(runes))
		}
		got := string(runes[tk.RuneStart:tk.RuneEnd])
		if tk.Type == token.STRING {
			want := `"` + tk.Lexeme + `"`
			if got != want {
				t.Errorf("STRING slice = %q, want %q", got, want)
			}
			continue
		}
		if got != tk.Lexeme {
			t.Errorf("token %s slice = %q, want lexeme %q", tk.Type, got, tk.Lexeme)
		}
	}
}
