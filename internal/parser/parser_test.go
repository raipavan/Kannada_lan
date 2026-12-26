package parser

import (
	"testing"

	"github.com/namma-kannada/namma/internal/ast"
	"github.com/namma-kannada/namma/internal/lexer"
)

func TestPrecedenceAndControlFlow(t *testing.T) {
	src := `idu x = 1 + 2 * 3
ondvele x == 7 mattu sari:
    helu(x)
athava_ondvele x == 8:
    helu("eight")
illandre:
    helu("other")
`
	toks, lerr := lexer.Tokenize(src)
	if lerr != nil {
		t.Fatalf("lex error: %v", lerr)
	}
	prog, perr := Parse(toks, src)
	if perr != nil {
		t.Fatalf("parse error: %v", perr)
	}
	if len(prog.Statements) != 2 {
		t.Fatalf("statements = %d, want 2", len(prog.Statements))
	}
	vd, ok := prog.Statements[0].(*ast.VarDeclStmt)
	if !ok {
		t.Fatalf("expected VarDeclStmt, got %T", prog.Statements[0])
	}
	bin, ok := vd.Value.(*ast.BinaryExpr)
	if !ok || bin.Operator != "+" {
		t.Fatalf("expected top-level '+' binary expr, got %#v", vd.Value)
	}
	ifs, ok := prog.Statements[1].(*ast.IfStmt)
	if !ok || len(ifs.ElifBranches) != 1 || len(ifs.ElseBody) != 1 {
		t.Fatalf("unexpected IfStmt structure: %#v", ifs)
	}
}

func TestMissingColonGivesBilingualParseError(t *testing.T) {
	src := "ondvele sari\n    helu(1)\n"
	toks, _ := lexer.Tokenize(src)
	_, err := Parse(toks, src)
	if err == nil {
		t.Fatalf("expected parse error for missing ':'")
	}
	if err.Kind != "ParseError" {
		t.Fatalf("expected ParseError, got %s", err.Kind)
	}
}
