package compiler

import (
	"fmt"

	"github.com/namma-kannada/namma/internal/ast"
	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/object"
)

// BuiltinSpec defines the canonical index & dual-script names of every VM built-in.
type BuiltinSpec struct {
	Index    int
	Kanglish string
	Kannada  string
}

var BuiltinSpecs = []BuiltinSpec{
	{0, "helu", "ಹೇಳು"},
	{1, "kelu", "ಕೇಳು"},
	{2, "udda", "ಉದ್ದ"},
	{3, "shreni", "ಶ್ರೇಣಿ"},
	{4, "sankhye", "ಸಂಖ್ಯೆ"},
	{5, "pada", "ಪದ"},
	{6, "vidha", "ವಿಧ"},
	{7, "serisu", "ಸೇರಿಸು"},
	{8, "tege", "ತೆಗೆ"},
	{9, "purnanka", "ಪೂರ್ಣಾಂಕ"},
	{10, "dodda", "ದೊಡ್ಡ"},
	{11, "chikka", "ಚಿಕ್ಕ"},
	{12, "motta", "ಮೊತ್ತ"},
	{13, "vibhajisu", "ವಿಭಜಿಸು"},
	{14, "jodisu", "ಜೋಡಿಸು"},
	{15, "badalisu", "ಬದಲಿಸು"},
	{16, "ultha", "ಉಲ್ಟಾ"},
	{17, "kramabaddha", "ಕ್ರಮಬದ್ಧ"},
	{18, "yadrichhika", "ಯಾದೃಚ್ಛಿಕ"},
}

type Bytecode struct {
	Instructions bytecode.Instructions
	Constants    []object.Object
	Spans        []object.Span
}

type compilationScope struct {
	instructions bytecode.Instructions
	spans        []object.Span
}

type loopContext struct {
	continueTarget int
	continueJumps  []int
	breakJumps     []int
}

type Compiler struct {
	constants   []object.Object
	symbolTable *SymbolTable
	scopes      []compilationScope
	scopeIndex  int
	loops       []loopContext
	source      string
	iterCounter int
}

func New() *Compiler {
	symTable := NewSymbolTable()
	for _, spec := range BuiltinSpecs {
		symTable.DefineBuiltin(spec.Index, spec.Kanglish, spec.Kannada)
	}
	return NewWithState(symTable, nil)
}

func NewWithState(symTable *SymbolTable, constants []object.Object) *Compiler {
	return &Compiler{
		constants:   constants,
		symbolTable: symTable,
		scopes:      []compilationScope{{}},
		scopeIndex:  0,
	}
}

func (c *Compiler) SymbolTable() *SymbolTable { return c.symbolTable }
func (c *Compiler) Constants() []object.Object { return c.constants }

func (c *Compiler) Compile(prog *ast.Program, source string) *diag.NammaError {
	c.source = source
	c.scopes[c.scopeIndex] = compilationScope{}

	for _, stmt := range prog.Statements {
		if err := c.compileStmt(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (c *Compiler) Bytecode() *Bytecode {
	cur := c.scopes[c.scopeIndex]
	return &Bytecode{
		Instructions: cur.instructions,
		Constants:    c.constants,
		Spans:        cur.spans,
	}
}

func (c *Compiler) emit(op bytecode.Opcode, line, col int, operands ...int) int {
	ins := bytecode.Make(op, operands...)
	scope := &c.scopes[c.scopeIndex]
	pos := len(scope.instructions)
	scope.instructions = append(scope.instructions, ins...)
	scope.spans = append(scope.spans, object.Span{Offset: pos, Line: line, Col: col})
	return pos
}

func (c *Compiler) currentInstructions() bytecode.Instructions {
	return c.scopes[c.scopeIndex].instructions
}

func (c *Compiler) patchOperand(pos int, newOperand int) {
	ins := c.scopes[c.scopeIndex].instructions
	ins[pos+1] = byte(newOperand >> 8)
	ins[pos+2] = byte(newOperand)
}

func (c *Compiler) addConstant(obj object.Object) int {
	c.constants = append(c.constants, obj)
	return len(c.constants) - 1
}

func (c *Compiler) enterScope() {
	c.scopes = append(c.scopes, compilationScope{})
	c.scopeIndex++
	c.symbolTable = NewEnclosedSymbolTable(c.symbolTable)
}

func (c *Compiler) leaveScope() (bytecode.Instructions, []object.Span) {
	scope := c.scopes[c.scopeIndex]
	c.scopes = c.scopes[:c.scopeIndex]
	c.scopeIndex--
	c.symbolTable = c.symbolTable.Outer
	return scope.instructions, scope.spans
}

func (c *Compiler) emitLoadSymbol(sym Symbol, line, col int) {
	switch sym.Scope {
	case GlobalScope:
		c.emit(bytecode.OpGetGlobal, line, col, sym.Index)
	case LocalScope:
		c.emit(bytecode.OpGetLocal, line, col, sym.Index)
	case FreeScope:
		c.emit(bytecode.OpGetFree, line, col, sym.Index)
	case BuiltinScope:
		c.emit(bytecode.OpGetBuiltin, line, col, sym.Index)
	}
}

func (c *Compiler) emitStoreSymbol(sym Symbol, line, col int) {
	switch sym.Scope {
	case GlobalScope:
		c.emit(bytecode.OpSetGlobal, line, col, sym.Index)
	case LocalScope:
		c.emit(bytecode.OpSetLocal, line, col, sym.Index)
	case FreeScope:
		c.emit(bytecode.OpSetFree, line, col, sym.Index)
	}
}

func (c *Compiler) compileStmt(stmt ast.Stmt) *diag.NammaError {
	switch s := stmt.(type) {
	case *ast.VarDeclStmt:
		if err := c.compileExpr(s.Value); err != nil {
			return err
		}
		sym := c.symbolTable.Define(s.Name)
		c.emitStoreSymbol(sym, s.Line, s.Col)
		return nil

	case *ast.AssignStmt:
		if s.Operator == "=" {
			if err := c.compileExpr(s.Value); err != nil {
				return err
			}
			sym, ok := c.symbolTable.Resolve(s.Name)
			if !ok || sym.Scope == BuiltinScope {
				sym = c.symbolTable.Define(s.Name)
			}
			c.emitStoreSymbol(sym, s.Line, s.Col)
			return nil
		}
		sym, ok := c.symbolTable.Resolve(s.Name)
		if !ok || sym.Scope == BuiltinScope {
			return diag.New(
				diag.CompileError,
				fmt.Sprintf("'%s' ಎಂಬ ಹೆಸರು ಸಿಗಲಿಲ್ಲ. ಮೊದಲು ಅದನ್ನು ವ್ಯಾಖ್ಯಾನಿಸಿ.", s.Name),
				fmt.Sprintf("'%s' is not defined.", s.Name),
				s.Line,
				s.Col,
				c.source,
			)
		}
		c.emitLoadSymbol(sym, s.Line, s.Col)
		if err := c.compileExpr(s.Value); err != nil {
			return err
		}
		if s.Operator == "+=" {
			c.emit(bytecode.OpAdd, s.Line, s.Col)
		} else {
			c.emit(bytecode.OpSub, s.Line, s.Col)
		}
		c.emitStoreSymbol(sym, s.Line, s.Col)
		return nil

	case *ast.IndexAssignStmt:
		if s.Operator == "=" {
			if err := c.compileExpr(s.Target); err != nil {
				return err
			}
			if err := c.compileExpr(s.Index); err != nil {
				return err
			}
			if err := c.compileExpr(s.Value); err != nil {
				return err
			}
			c.emit(bytecode.OpSetIndex, s.Line, s.Col)
			return nil
		}
		// Compound index assignment: target[idx] = target[idx] op value
		if err := c.compileExpr(s.Target); err != nil {
			return err
		}
		if err := c.compileExpr(s.Index); err != nil {
			return err
		}
		if err := c.compileExpr(s.Target); err != nil {
			return err
		}
		if err := c.compileExpr(s.Index); err != nil {
			return err
		}
		c.emit(bytecode.OpGetIndex, s.Line, s.Col)
		if err := c.compileExpr(s.Value); err != nil {
			return err
		}
		if s.Operator == "+=" {
			c.emit(bytecode.OpAdd, s.Line, s.Col)
		} else {
			c.emit(bytecode.OpSub, s.Line, s.Col)
		}
		c.emit(bytecode.OpSetIndex, s.Line, s.Col)
		return nil

	case *ast.ExprStmt:
		if err := c.compileExpr(s.Expr); err != nil {
			return err
		}
		c.emit(bytecode.OpPop, s.Line, s.Col)
		return nil

	case *ast.IfStmt:
		var endJumps []int
		if err := c.compileExpr(s.Condition); err != nil {
			return err
		}
		jumpToNext := c.emit(bytecode.OpJumpIfFalse, s.Line, s.Col, 9999)
		for _, bs := range s.Body {
			if err := c.compileStmt(bs); err != nil {
				return err
			}
		}
		endJumps = append(endJumps, c.emit(bytecode.OpJump, s.Line, s.Col, 9999))
		c.patchOperand(jumpToNext, len(c.currentInstructions()))

		for _, branch := range s.ElifBranches {
			if err := c.compileExpr(branch.Condition); err != nil {
				return err
			}
			jNext := c.emit(bytecode.OpJumpIfFalse, branch.Line, branch.Col, 9999)
			for _, bs := range branch.Body {
				if err := c.compileStmt(bs); err != nil {
					return err
				}
			}
			endJumps = append(endJumps, c.emit(bytecode.OpJump, branch.Line, branch.Col, 9999))
			c.patchOperand(jNext, len(c.currentInstructions()))
		}

		for _, es := range s.ElseBody {
			if err := c.compileStmt(es); err != nil {
				return err
			}
		}
		afterAll := len(c.currentInstructions())
		for _, j := range endJumps {
			c.patchOperand(j, afterAll)
		}
		return nil

	case *ast.WhileStmt:
		loopStart := len(c.currentInstructions())
		if err := c.compileExpr(s.Condition); err != nil {
			return err
		}
		exitJump := c.emit(bytecode.OpJumpIfFalse, s.Line, s.Col, 9999)

		c.loops = append(c.loops, loopContext{continueTarget: loopStart})
		for _, bs := range s.Body {
			if err := c.compileStmt(bs); err != nil {
				return err
			}
		}
		c.emit(bytecode.OpJump, s.Line, s.Col, loopStart)

		loopEnd := len(c.currentInstructions())
		c.patchOperand(exitJump, loopEnd)
		ctx := c.loops[len(c.loops)-1]
		c.loops = c.loops[:len(c.loops)-1]
		for _, bj := range ctx.breakJumps {
			c.patchOperand(bj, loopEnd)
		}
		return nil

	case *ast.ForStmt:
		c.iterCounter++
		iterVarName := fmt.Sprintf("__iter_%d", c.iterCounter)
		iterSym := c.symbolTable.Define(iterVarName)
		loopSym, ok := c.symbolTable.Resolve(s.VarName)
		if !ok || loopSym.Scope == BuiltinScope {
			loopSym = c.symbolTable.Define(s.VarName)
		}

		if err := c.compileExpr(s.Iterable); err != nil {
			return err
		}
		c.emit(bytecode.OpMakeIter, s.Line, s.Col)
		c.emitStoreSymbol(iterSym, s.Line, s.Col)

		loopStart := len(c.currentInstructions())
		c.emitLoadSymbol(iterSym, s.Line, s.Col)
		exitJump := c.emit(bytecode.OpIterNext, s.Line, s.Col, 9999)
		c.emitStoreSymbol(loopSym, s.Line, s.Col)

		c.loops = append(c.loops, loopContext{continueTarget: loopStart})
		for _, bs := range s.Body {
			if err := c.compileStmt(bs); err != nil {
				return err
			}
		}
		c.emit(bytecode.OpJump, s.Line, s.Col, loopStart)

		loopEnd := len(c.currentInstructions())
		c.patchOperand(exitJump, loopEnd)
		ctx := c.loops[len(c.loops)-1]
		c.loops = c.loops[:len(c.loops)-1]
		for _, bj := range ctx.breakJumps {
			c.patchOperand(bj, loopEnd)
		}
		return nil

	case *ast.FuncDefStmt:
		// Define function symbol before compiling body so recursion works.
		fnSym := c.symbolTable.Define(s.Name)

		savedLoops := c.loops
		c.loops = nil
		c.enterScope()

		for _, param := range s.Params {
			c.symbolTable.Define(param)
		}

		for _, bs := range s.Body {
			if err := c.compileStmt(bs); err != nil {
				c.leaveScope()
				c.loops = savedLoops
				return err
			}
		}
		c.emit(bytecode.OpReturnNull, s.Line, s.Col)

		freeSymbols := c.symbolTable.FreeSymbols
		numLocals := c.symbolTable.NumDefinitions()
		ins, spans := c.leaveScope()
		c.loops = savedLoops

		var captures []object.FreeCapture
		for _, freeSym := range freeSymbols {
			captures = append(captures, object.FreeCapture{
				IsLocal: freeSym.Scope == LocalScope,
				Index:   freeSym.Index,
			})
		}

		compiledFn := &object.CompiledFunction{
			Name:         s.Name,
			Instructions: ins,
			NumLocals:    numLocals,
			NumParams:    len(s.Params),
			Spans:        spans,
			FreeCaptures: captures,
		}
		fnIdx := c.addConstant(compiledFn)
		c.emit(bytecode.OpClosure, s.Line, s.Col, fnIdx, len(freeSymbols))
		c.emitStoreSymbol(fnSym, s.Line, s.Col)
		return nil

	case *ast.ReturnStmt:
		if c.scopeIndex == 0 {
			return diag.New(
				diag.CompileError,
				"'ವಾಪಸ್' / 'vapas' ಅನ್ನು ಕಾರ್ಯದ (function) ಒಳಗೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
				"'vapas' (return) can only be used inside a function.",
				s.Line,
				s.Col,
				c.source,
			)
		}
		if s.Value != nil {
			if err := c.compileExpr(s.Value); err != nil {
				return err
			}
			c.emit(bytecode.OpReturnValue, s.Line, s.Col)
		} else {
			c.emit(bytecode.OpReturnNull, s.Line, s.Col)
		}
		return nil

	case *ast.BreakStmt:
		if len(c.loops) == 0 {
			return diag.New(
				diag.CompileError,
				"'ನಿಲ್ಲಿಸು' / 'nillisu' ಅನ್ನು ಲೂಪ್ ಒಳಗೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
				"'nillisu' (break) can only be used inside a loop.",
				s.Line,
				s.Col,
				c.source,
			)
		}
		pos := c.emit(bytecode.OpJump, s.Line, s.Col, 9999)
		c.loops[len(c.loops)-1].breakJumps = append(c.loops[len(c.loops)-1].breakJumps, pos)
		return nil

	case *ast.ContinueStmt:
		if len(c.loops) == 0 {
			return diag.New(
				diag.CompileError,
				"'ಮುಂದುವರಿ' / 'munduvari' ಅನ್ನು ಲೂಪ್ ಒಳಗೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
				"'munduvari' (continue) can only be used inside a loop.",
				s.Line,
				s.Col,
				c.source,
			)
		}
		target := c.loops[len(c.loops)-1].continueTarget
		c.emit(bytecode.OpJump, s.Line, s.Col, target)
		return nil
	}

	return nil
}

func (c *Compiler) compileExpr(expr ast.Expr) *diag.NammaError {
	switch e := expr.(type) {
	case *ast.NumberLit:
		idx := c.addConstant(&object.Number{Value: e.Value})
		c.emit(bytecode.OpConstant, e.Line, e.Col, idx)
	case *ast.StringLit:
		idx := c.addConstant(&object.String{Value: e.Value})
		c.emit(bytecode.OpConstant, e.Line, e.Col, idx)
	case *ast.BoolLit:
		if e.Value {
			c.emit(bytecode.OpTrue, e.Line, e.Col)
		} else {
			c.emit(bytecode.OpFalse, e.Line, e.Col)
		}
	case *ast.NullLit:
		c.emit(bytecode.OpNull, e.Line, e.Col)
	case *ast.Identifier:
		sym, ok := c.symbolTable.Resolve(e.Name)
		if !ok {
			return diag.New(
				diag.CompileError,
				fmt.Sprintf("'%s' ಎಂಬ ಹೆಸರು ಸಿಗಲಿಲ್ಲ. ಮೊದಲು ಅದನ್ನು ವ್ಯಾಖ್ಯಾನಿಸಿ.", e.Name),
				fmt.Sprintf("'%s' is not defined.", e.Name),
				e.Line,
				e.Col,
				c.source,
			)
		}
		c.emitLoadSymbol(sym, e.Line, e.Col)
	case *ast.ListLit:
		for _, el := range e.Elements {
			if err := c.compileExpr(el); err != nil {
				return err
			}
		}
		c.emit(bytecode.OpBuildList, e.Line, e.Col, len(e.Elements))
	case *ast.DictLit:
		for _, entry := range e.Entries {
			if err := c.compileExpr(entry.Key); err != nil {
				return err
			}
			if err := c.compileExpr(entry.Value); err != nil {
				return err
			}
		}
		c.emit(bytecode.OpBuildDict, e.Line, e.Col, len(e.Entries))
	case *ast.UnaryExpr:
		if err := c.compileExpr(e.Operand); err != nil {
			return err
		}
		if e.Operator == "alla" {
			c.emit(bytecode.OpNot, e.Line, e.Col)
		} else {
			c.emit(bytecode.OpNegate, e.Line, e.Col)
		}
	case *ast.LogicalExpr:
		if err := c.compileExpr(e.Left); err != nil {
			return err
		}
		var jumpPos int
		if e.Operator == "mattu" {
			jumpPos = c.emit(bytecode.OpJumpIfFalsePeek, e.Line, e.Col, 9999)
		} else {
			jumpPos = c.emit(bytecode.OpJumpIfTruePeek, e.Line, e.Col, 9999)
		}
		c.emit(bytecode.OpPop, e.Line, e.Col)
		if err := c.compileExpr(e.Right); err != nil {
			return err
		}
		c.patchOperand(jumpPos, len(c.currentInstructions()))
	case *ast.BinaryExpr:
		if err := c.compileExpr(e.Left); err != nil {
			return err
		}
		if err := c.compileExpr(e.Right); err != nil {
			return err
		}
		switch e.Operator {
		case "+":
			c.emit(bytecode.OpAdd, e.Line, e.Col)
		case "-":
			c.emit(bytecode.OpSub, e.Line, e.Col)
		case "*":
			c.emit(bytecode.OpMul, e.Line, e.Col)
		case "/":
			c.emit(bytecode.OpDiv, e.Line, e.Col)
		case "%":
			c.emit(bytecode.OpMod, e.Line, e.Col)
		case "==":
			c.emit(bytecode.OpEqual, e.Line, e.Col)
		case "!=":
			c.emit(bytecode.OpNotEqual, e.Line, e.Col)
		case "<":
			c.emit(bytecode.OpLess, e.Line, e.Col)
		case "<=":
			c.emit(bytecode.OpLessEqual, e.Line, e.Col)
		case ">":
			c.emit(bytecode.OpGreater, e.Line, e.Col)
		case ">=":
			c.emit(bytecode.OpGreaterEqual, e.Line, e.Col)
		}
	case *ast.CallExpr:
		if err := c.compileExpr(e.Callee); err != nil {
			return err
		}
		for _, arg := range e.Args {
			if err := c.compileExpr(arg); err != nil {
				return err
			}
		}
		c.emit(bytecode.OpCall, e.Line, e.Col, len(e.Args))
	case *ast.IndexExpr:
		if err := c.compileExpr(e.Target); err != nil {
			return err
		}
		if err := c.compileExpr(e.Index); err != nil {
			return err
		}
		c.emit(bytecode.OpGetIndex, e.Line, e.Col)
	}
	return nil
}
