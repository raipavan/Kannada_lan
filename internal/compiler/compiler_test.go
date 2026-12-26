package compiler

import (
	"strings"
	"testing"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/parser"
)

func compileSource(t *testing.T, src string) (*Bytecode, string) {
	t.Helper()
	toks, lerr := lexer.Tokenize(src)
	if lerr != nil {
		t.Fatalf("lex error: %v", lerr)
	}
	prog, perr := parser.Parse(toks, src)
	if perr != nil {
		t.Fatalf("parse error: %v", perr)
	}
	comp := New()
	if cerr := comp.Compile(prog, src); cerr != nil {
		return nil, string(cerr.Kind) + ":" + cerr.EnMessage
	}
	return comp.Bytecode(), ""
}

func TestCompileAndDisassemble(t *testing.T) {
	src := `kelsa double(n):
    vapas n * 2

idu x = double(21)
helu(x)
`
	bc, errStr := compileSource(t, src)
	if errStr != "" {
		t.Fatalf("unexpected compile error: %s", errStr)
	}
	mainDis := bytecode.Disassemble(bc.Instructions, bc.Constants)
	if !strings.Contains(mainDis, "OpClosure") || !strings.Contains(mainDis, "OpCall") {
		t.Fatalf("expected OpClosure and OpCall in disassembly:\n%s", mainDis)
	}
	foundFn := false
	for _, c := range bc.Constants {
		if fn, ok := c.(*object.CompiledFunction); ok && fn.Name == "double" {
			foundFn = true
			fnDis := bytecode.Disassemble(fn.Instructions, bc.Constants)
			if !strings.Contains(fnDis, "OpMul") || !strings.Contains(fnDis, "OpReturnValue") {
				t.Fatalf("expected OpMul and OpReturnValue in double():\n%s", fnDis)
			}
		}
	}
	if !foundFn {
		t.Fatalf("compiled function 'double' not found in constants")
	}
}

func TestCompileForLoopAndClosures(t *testing.T) {
	src := `kelsa make_adder(a):
    kelsa add(b):
        vapas a + b
    vapas add

prati i olage shreni(3):
    helu(i)
`
	bc, errStr := compileSource(t, src)
	if errStr != "" {
		t.Fatalf("unexpected compile error: %s", errStr)
	}
	mainDis := bytecode.Disassemble(bc.Instructions, bc.Constants)
	if !strings.Contains(mainDis, "OpMakeIter") || !strings.Contains(mainDis, "OpIterNext") {
		t.Fatalf("expected OpMakeIter and OpIterNext:\n%s", mainDis)
	}
}

func TestCompileErrorsOutsideValidScope(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"break outside loop", "nillisu\n", "CompileError"},
		{"continue outside loop", "munduvari\n", "CompileError"},
		{"return outside function", "vapas 5\n", "CompileError"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errStr := compileSource(t, tc.src)
			if !strings.HasPrefix(errStr, tc.want+":") {
				t.Fatalf("got %q, want prefix %q", errStr, tc.want)
			}
		})
	}
}
