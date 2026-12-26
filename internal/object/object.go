package object

import (
	"fmt"
	"strconv"
	"strings"
)

type ObjectType string

const (
	NUMBER_OBJ   ObjectType = "sankhye"
	STRING_OBJ   ObjectType = "pada"
	BOOL_OBJ     ObjectType = "tarka"
	NULL_OBJ     ObjectType = "khali"
	LIST_OBJ     ObjectType = "patti"
	DICT_OBJ     ObjectType = "shabdakosha"
	FUNCTION_OBJ ObjectType = "kelsa"
	CLOSURE_OBJ  ObjectType = "closure"
	BUILTIN_OBJ  ObjectType = "builtin"
	ITER_OBJ     ObjectType = "iter"
)

type Object interface {
	Type() ObjectType
	Inspect() string
	Truthy() bool
}

// Cell boxes a variable value so closures can capture and mutate outer variables.
type Cell struct {
	Val Object
}

type Number struct {
	Value float64
}

func (n *Number) Type() ObjectType { return NUMBER_OBJ }
func (n *Number) Inspect() string  { return strconv.FormatFloat(n.Value, 'f', -1, 64) }
func (n *Number) Truthy() bool     { return n.Value != 0 }

type String struct {
	Value string
}

func (s *String) Type() ObjectType { return STRING_OBJ }
func (s *String) Inspect() string  { return s.Value }
func (s *String) Truthy() bool     { return len(s.Value) > 0 }

type Bool struct {
	Value bool
}

func (b *Bool) Type() ObjectType { return BOOL_OBJ }
func (b *Bool) Inspect() string {
	if b.Value {
		return "sari"
	}
	return "tappu"
}
func (b *Bool) Truthy() bool { return b.Value }

type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "khali" }
func (n *Null) Truthy() bool     { return false }

var (
	TRUE  = &Bool{Value: true}
	FALSE = &Bool{Value: false}
	NULL  = &Null{}
)

func NativeBool(v bool) *Bool {
	if v {
		return TRUE
	}
	return FALSE
}

func formatRepr(o Object) string {
	if s, ok := o.(*String); ok {
		return fmt.Sprintf("%q", s.Value)
	}
	return o.Inspect()
}

type List struct {
	Elements []Object
}

func (l *List) Type() ObjectType { return LIST_OBJ }
func (l *List) Truthy() bool     { return len(l.Elements) > 0 }
func (l *List) Inspect() string {
	parts := make([]string, len(l.Elements))
	for i, el := range l.Elements {
		parts[i] = formatRepr(el)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

type Dict struct {
	Keys   []string
	Values map[string]Object
}

func NewDict() *Dict {
	return &Dict{Values: make(map[string]Object)}
}

func (d *Dict) Set(key string, val Object) {
	if _, exists := d.Values[key]; !exists {
		d.Keys = append(d.Keys, key)
	}
	d.Values[key] = val
}

func (d *Dict) Type() ObjectType { return DICT_OBJ }
func (d *Dict) Truthy() bool     { return len(d.Keys) > 0 }
func (d *Dict) Inspect() string {
	parts := make([]string, 0, len(d.Keys))
	for _, k := range d.Keys {
		parts = append(parts, fmt.Sprintf("%q: %s", k, formatRepr(d.Values[k])))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

type Span struct {
	Offset int
	Line   int
	Col    int
}

type FreeCapture struct {
	IsLocal bool
	Index   int
}

type CompiledFunction struct {
	Name         string
	Instructions []byte
	NumLocals    int
	NumParams    int
	Spans        []Span
	FreeCaptures []FreeCapture
}

func (cf *CompiledFunction) Type() ObjectType { return FUNCTION_OBJ }
func (cf *CompiledFunction) Inspect() string  { return fmt.Sprintf("<kelsa %s>", cf.Name) }
func (cf *CompiledFunction) Truthy() bool     { return true }

func (cf *CompiledFunction) LookupSpan(ip int) (int, int) {
	line, col := 1, 1
	for _, s := range cf.Spans {
		if s.Offset <= ip {
			line, col = s.Line, s.Col
		} else {
			break
		}
	}
	return line, col
}

type Closure struct {
	Fn   *CompiledFunction
	Free []*Cell
}

func (c *Closure) Type() ObjectType { return CLOSURE_OBJ }
func (c *Closure) Inspect() string  { return fmt.Sprintf("<kelsa %s>", c.Fn.Name) }
func (c *Closure) Truthy() bool     { return true }

type BuiltinFn func(args []Object) (Object, string, string)

type Builtin struct {
	Name string
	Fn   BuiltinFn
}

func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (b *Builtin) Inspect() string  { return fmt.Sprintf("<builtin %s>", b.Name) }
func (b *Builtin) Truthy() bool     { return true }

type Iterator struct {
	Items []Object
	Index int
}

func (it *Iterator) Type() ObjectType { return ITER_OBJ }
func (it *Iterator) Inspect() string  { return "<iter>" }
func (it *Iterator) Truthy() bool     { return it.Index < len(it.Items) }
