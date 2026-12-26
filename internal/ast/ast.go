package ast

type Node interface {
	Pos() (line, col int)
}

type Stmt interface {
	Node
	stmtNode()
}

type Expr interface {
	Node
	exprNode()
}

type Program struct {
	Statements []Stmt
}

// --- Statements ---

type VarDeclStmt struct {
	Name  string
	Value Expr
	Line  int
	Col   int
}

func (s *VarDeclStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *VarDeclStmt) stmtNode()       {}

type AssignStmt struct {
	Name     string
	Operator string // "=", "+=", "-="
	Value    Expr
	Line     int
	Col      int
}

func (s *AssignStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *AssignStmt) stmtNode()       {}

type IndexAssignStmt struct {
	Target   Expr
	Index    Expr
	Operator string // "=", "+=", "-="
	Value    Expr
	Line     int
	Col      int
}

func (s *IndexAssignStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *IndexAssignStmt) stmtNode()       {}

type ExprStmt struct {
	Expr Expr
	Line int
	Col  int
}

func (s *ExprStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *ExprStmt) stmtNode()       {}

type ElifBranch struct {
	Condition Expr
	Body      []Stmt
	Line      int
	Col       int
}

type IfStmt struct {
	Condition    Expr
	Body         []Stmt
	ElifBranches []ElifBranch
	ElseBody     []Stmt
	Line         int
	Col          int
}

func (s *IfStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *IfStmt) stmtNode()       {}

type WhileStmt struct {
	Condition Expr
	Body      []Stmt
	Line      int
	Col       int
}

func (s *WhileStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *WhileStmt) stmtNode()       {}

type ForStmt struct {
	VarName  string
	Iterable Expr
	Body     []Stmt
	Line     int
	Col      int
}

func (s *ForStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *ForStmt) stmtNode()       {}

type FuncDefStmt struct {
	Name   string
	Params []string
	Body   []Stmt
	Line   int
	Col    int
}

func (s *FuncDefStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *FuncDefStmt) stmtNode()       {}

type ReturnStmt struct {
	Value Expr // may be nil
	Line  int
	Col   int
}

func (s *ReturnStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *ReturnStmt) stmtNode()       {}

type BreakStmt struct {
	Line int
	Col  int
}

func (s *BreakStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *BreakStmt) stmtNode()       {}

type ContinueStmt struct {
	Line int
	Col  int
}

func (s *ContinueStmt) Pos() (int, int) { return s.Line, s.Col }
func (s *ContinueStmt) stmtNode()       {}

// --- Expressions ---

type NumberLit struct {
	Value float64
	Line  int
	Col   int
}

func (e *NumberLit) Pos() (int, int) { return e.Line, e.Col }
func (e *NumberLit) exprNode()       {}

type StringLit struct {
	Value string
	Line  int
	Col   int
}

func (e *StringLit) Pos() (int, int) { return e.Line, e.Col }
func (e *StringLit) exprNode()       {}

type BoolLit struct {
	Value bool
	Line  int
	Col   int
}

func (e *BoolLit) Pos() (int, int) { return e.Line, e.Col }
func (e *BoolLit) exprNode()       {}

type NullLit struct {
	Line int
	Col  int
}

func (e *NullLit) Pos() (int, int) { return e.Line, e.Col }
func (e *NullLit) exprNode()       {}

type Identifier struct {
	Name string
	Line int
	Col  int
}

func (e *Identifier) Pos() (int, int) { return e.Line, e.Col }
func (e *Identifier) exprNode()       {}

type ListLit struct {
	Elements []Expr
	Line     int
	Col      int
}

func (e *ListLit) Pos() (int, int) { return e.Line, e.Col }
func (e *ListLit) exprNode()       {}

type DictEntry struct {
	Key   Expr
	Value Expr
}

type DictLit struct {
	Entries []DictEntry
	Line    int
	Col     int
}

func (e *DictLit) Pos() (int, int) { return e.Line, e.Col }
func (e *DictLit) exprNode()       {}

type UnaryExpr struct {
	Operator string // "-", "alla"
	Operand  Expr
	Line     int
	Col      int
}

func (e *UnaryExpr) Pos() (int, int) { return e.Line, e.Col }
func (e *UnaryExpr) exprNode()       {}

type BinaryExpr struct {
	Operator string // "+", "-", "*", "/", "%", "==", "!=", "<", "<=", ">", ">="
	Left     Expr
	Right    Expr
	Line     int
	Col      int
}

func (e *BinaryExpr) Pos() (int, int) { return e.Line, e.Col }
func (e *BinaryExpr) exprNode()       {}

type LogicalExpr struct {
	Operator string // "mattu", "athava"
	Left     Expr
	Right    Expr
	Line     int
	Col      int
}

func (e *LogicalExpr) Pos() (int, int) { return e.Line, e.Col }
func (e *LogicalExpr) exprNode()       {}

type CallExpr struct {
	Callee Expr
	Args   []Expr
	Line   int
	Col    int
}

func (e *CallExpr) Pos() (int, int) { return e.Line, e.Col }
func (e *CallExpr) exprNode()       {}

type IndexExpr struct {
	Target Expr
	Index  Expr
	Line   int
	Col    int
}

func (e *IndexExpr) Pos() (int, int) { return e.Line, e.Col }
func (e *IndexExpr) exprNode()       {}
