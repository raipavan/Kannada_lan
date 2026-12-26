package compiler

type SymbolScope string

const (
	GlobalScope  SymbolScope = "GLOBAL"
	LocalScope   SymbolScope = "LOCAL"
	FreeScope    SymbolScope = "FREE"
	BuiltinScope SymbolScope = "BUILTIN"
)

type Symbol struct {
	Name  string
	Scope SymbolScope
	Index int
}

type SymbolTable struct {
	Outer          *SymbolTable
	store          map[string]Symbol
	numDefinitions int
	FreeSymbols    []Symbol
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{store: make(map[string]Symbol)}
}

func NewEnclosedSymbolTable(outer *SymbolTable) *SymbolTable {
	s := NewSymbolTable()
	s.Outer = outer
	return s
}

func (s *SymbolTable) NumDefinitions() int {
	return s.numDefinitions
}

func (s *SymbolTable) Define(name string) Symbol {
	if existing, ok := s.store[name]; ok && existing.Scope != BuiltinScope {
		return existing
	}
	scope := GlobalScope
	if s.Outer != nil {
		scope = LocalScope
	}
	sym := Symbol{
		Name:  name,
		Scope: scope,
		Index: s.numDefinitions,
	}
	s.store[name] = sym
	s.numDefinitions++
	return sym
}

func (s *SymbolTable) DefineBuiltin(index int, names ...string) {
	for _, name := range names {
		s.store[name] = Symbol{
			Name:  name,
			Scope: BuiltinScope,
			Index: index,
		}
	}
}

func (s *SymbolTable) defineFree(original Symbol) Symbol {
	s.FreeSymbols = append(s.FreeSymbols, original)
	sym := Symbol{
		Name:  original.Name,
		Scope: FreeScope,
		Index: len(s.FreeSymbols) - 1,
	}
	s.store[original.Name] = sym
	return sym
}

func (s *SymbolTable) Resolve(name string) (Symbol, bool) {
	sym, ok := s.store[name]
	if !ok && s.Outer != nil {
		sym, ok = s.Outer.Resolve(name)
		if !ok {
			return sym, false
		}
		if sym.Scope == GlobalScope || sym.Scope == BuiltinScope {
			return sym, true
		}
		free := s.defineFree(sym)
		return free, true
	}
	return sym, ok
}
