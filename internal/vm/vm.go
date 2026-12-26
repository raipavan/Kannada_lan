package vm

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/textutil"
)

const (
	StackSize       = 4096
	GlobalsSize     = 65536
	MaxFrames       = 512
	DefaultMaxSteps = 200_000
)

type Frame struct {
	cl     *object.Closure
	ip     int
	locals []*object.Cell
}

type VM struct {
	constants []object.Object
	stack     []object.Object
	sp        int
	globals   []object.Object
	frames    []*Frame
	frameIdx  int
	builtins  []*object.Builtin
	source    string
	maxSteps  int
	steps     int
}

func NewGlobalsStore() []object.Object {
	return make([]object.Object, GlobalsSize)
}

func New(bc *compiler.Bytecode, source string, host Host) *VM {
	return NewWithGlobals(bc, source, host, NewGlobalsStore(), DefaultMaxSteps)
}

func NewWithGlobals(bc *compiler.Bytecode, source string, host Host, globals []object.Object, maxSteps int) *VM {
	if host.OnPrint == nil {
		host.OnPrint = defaultHost().OnPrint
	}
	if host.OnInput == nil {
		host.OnInput = defaultHost().OnInput
	}
	if maxSteps <= 0 {
		maxSteps = DefaultMaxSteps
	}

	mainFn := &object.CompiledFunction{
		Name:         "<main>",
		Instructions: bc.Instructions,
		Spans:        bc.Spans,
	}
	mainClosure := &object.Closure{Fn: mainFn}
	frames := make([]*Frame, MaxFrames)
	frames[0] = &Frame{
		cl: mainClosure,
		ip: -1,
	}

	return &VM{
		constants: bc.Constants,
		stack:     make([]object.Object, StackSize),
		sp:        0,
		globals:   globals,
		frames:    frames,
		frameIdx:  1,
		builtins:  buildBuiltins(host),
		source:    source,
		maxSteps:  maxSteps,
	}
}

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.frameIdx-1]
}

func (vm *VM) runtimeErr(knMsg, enMsg string) *diag.NammaError {
	frame := vm.currentFrame()
	line, col := frame.cl.Fn.LookupSpan(frame.ip)
	return diag.New(diag.RuntimeError, knMsg, enMsg, line, col, vm.source)
}

func (vm *VM) push(o object.Object) *diag.NammaError {
	if vm.sp >= StackSize {
		return vm.runtimeErr(
			"ಮೆಮೊರಿ ಸ್ಟ್ಯಾಕ್ ತುಂಬಿಹೋಗಿದೆ (stack overflow).",
			"VM stack overflow.",
		)
	}
	vm.stack[vm.sp] = o
	vm.sp++
	return nil
}

func (vm *VM) pop() object.Object {
	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}

func (vm *VM) peek() object.Object {
	return vm.stack[vm.sp-1]
}

func (vm *VM) Run() *diag.NammaError {
	var ip int
	var ins bytecode.Instructions
	var op bytecode.Opcode

	for vm.currentFrame().ip < len(vm.currentFrame().cl.Fn.Instructions)-1 {
		vm.steps++
		if vm.steps > vm.maxSteps {
			return vm.runtimeErr(
				fmt.Sprintf("ಪ್ರೋಗ್ರಾಮ್ ತುಂಬಾ ಹೊತ್ತು ಓಡಿತು (%d ಹಂತಗಳು ಮೀರಿದೆ). ಅನಂತ ಲೂಪ್ (infinite loop) ಇರಬಹುದೇ ಪರಿಶೀಲಿಸಿ.", vm.maxSteps),
				fmt.Sprintf("Execution stopped: exceeded maximum step limit (%d). Check for an infinite loop.", vm.maxSteps),
			)
		}

		vm.currentFrame().ip++
		ip = vm.currentFrame().ip
		ins = vm.currentFrame().cl.Fn.Instructions
		op = bytecode.Opcode(ins[ip])

		switch op {
		case bytecode.OpConstant:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.push(vm.constants[idx]); err != nil {
				return err
			}

		case bytecode.OpPop:
			vm.pop()

		case bytecode.OpDup:
			if err := vm.push(vm.peek()); err != nil {
				return err
			}

		case bytecode.OpTrue:
			if err := vm.push(object.TRUE); err != nil {
				return err
			}

		case bytecode.OpFalse:
			if err := vm.push(object.FALSE); err != nil {
				return err
			}

		case bytecode.OpNull:
			if err := vm.push(object.NULL); err != nil {
				return err
			}

		case bytecode.OpAdd, bytecode.OpSub, bytecode.OpMul, bytecode.OpDiv, bytecode.OpMod:
			right := vm.pop()
			left := vm.pop()
			res, err := vm.execArithmetic(op, left, right)
			if err != nil {
				return err
			}
			if err := vm.push(res); err != nil {
				return err
			}

		case bytecode.OpNegate:
			val := vm.pop()
			n, ok := val.(*object.Number)
			if !ok {
				return vm.runtimeErr(
					"'-' ಚಿಹ್ನೆಯನ್ನು ಸಂಖ್ಯೆಯ ಮುಂದೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
					"Unary '-' can only be applied to a number.",
				)
			}
			if err := vm.push(&object.Number{Value: -n.Value}); err != nil {
				return err
			}

		case bytecode.OpNot:
			val := vm.pop()
			if err := vm.push(object.NativeBool(!val.Truthy())); err != nil {
				return err
			}

		case bytecode.OpEqual, bytecode.OpNotEqual,
			bytecode.OpLess, bytecode.OpLessEqual,
			bytecode.OpGreater, bytecode.OpGreaterEqual:
			right := vm.pop()
			left := vm.pop()
			res, err := vm.execComparison(op, left, right)
			if err != nil {
				return err
			}
			if err := vm.push(res); err != nil {
				return err
			}

		case bytecode.OpJump:
			target := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip = target - 1

		case bytecode.OpJumpIfFalse:
			target := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			cond := vm.pop()
			if !cond.Truthy() {
				vm.currentFrame().ip = target - 1
			}

		case bytecode.OpJumpIfFalsePeek:
			target := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if !vm.peek().Truthy() {
				vm.currentFrame().ip = target - 1
			}

		case bytecode.OpJumpIfTruePeek:
			target := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if vm.peek().Truthy() {
				vm.currentFrame().ip = target - 1
			}

		case bytecode.OpSetGlobal:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			vm.globals[idx] = vm.pop()

		case bytecode.OpGetGlobal:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			val := vm.globals[idx]
			if val == nil {
				val = object.NULL
			}
			if err := vm.push(val); err != nil {
				return err
			}

		case bytecode.OpSetLocal:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			vm.currentFrame().locals[idx].Val = vm.pop()

		case bytecode.OpGetLocal:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.push(vm.currentFrame().locals[idx].Val); err != nil {
				return err
			}

		case bytecode.OpSetFree:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			vm.currentFrame().cl.Free[idx].Val = vm.pop()

		case bytecode.OpGetFree:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.push(vm.currentFrame().cl.Free[idx].Val); err != nil {
				return err
			}

		case bytecode.OpGetBuiltin:
			idx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.push(vm.builtins[idx]); err != nil {
				return err
			}

		case bytecode.OpBuildList:
			count := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			elems := make([]object.Object, count)
			for i := count - 1; i >= 0; i-- {
				elems[i] = vm.pop()
			}
			if err := vm.push(&object.List{Elements: elems}); err != nil {
				return err
			}

		case bytecode.OpBuildDict:
			count := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			pairs := make([][2]object.Object, count)
			for i := count - 1; i >= 0; i-- {
				val := vm.pop()
				key := vm.pop()
				pairs[i] = [2]object.Object{key, val}
			}
			d := object.NewDict()
			for _, p := range pairs {
				d.Set(p[0].Inspect(), p[1])
			}
			if err := vm.push(d); err != nil {
				return err
			}

		case bytecode.OpGetIndex:
			idxObj := vm.pop()
			target := vm.pop()
			res, err := vm.execGetIndex(target, idxObj)
			if err != nil {
				return err
			}
			if err := vm.push(res); err != nil {
				return err
			}

		case bytecode.OpSetIndex:
			val := vm.pop()
			idxObj := vm.pop()
			target := vm.pop()
			if err := vm.execSetIndex(target, idxObj, val); err != nil {
				return err
			}

		case bytecode.OpMakeIter:
			target := vm.pop()
			var items []object.Object
			switch v := target.(type) {
			case *object.List:
				items = make([]object.Object, len(v.Elements))
				copy(items, v.Elements)
			case *object.String:
				clusters := textutil.SplitGraphemes(v.Value)
				items = make([]object.Object, len(clusters))
				for i, c := range clusters {
					items[i] = &object.String{Value: c}
				}
			case *object.Dict:
				items = make([]object.Object, len(v.Keys))
				for i, k := range v.Keys {
					items[i] = &object.String{Value: k}
				}
			default:
				return vm.runtimeErr(
					"'ಪ್ರತಿ ... ಒಳಗೆ' ಲೂಪ್ ಅನ್ನು ಪಟ್ಟಿ, ಪದ ಅಥವಾ ಶಬ್ದಕೋಶದ ಮೇಲೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
					"Cannot iterate over this value. Use a list, string, or dictionary.",
				)
			}
			if err := vm.push(&object.Iterator{Items: items, Index: 0}); err != nil {
				return err
			}

		case bytecode.OpIterNext:
			jumpDone := int(binary.BigEndian.Uint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			iterObj, ok := vm.pop().(*object.Iterator)
			if !ok || iterObj.Index >= len(iterObj.Items) {
				vm.currentFrame().ip = jumpDone - 1
				continue
			}
			item := iterObj.Items[iterObj.Index]
			iterObj.Index++
			if err := vm.push(item); err != nil {
				return err
			}

		case bytecode.OpClosure:
			fnIdx := int(binary.BigEndian.Uint16(ins[ip+1:]))
			// numFree byte sits at ip+3
			vm.currentFrame().ip += 3
			fn := vm.constants[fnIdx].(*object.CompiledFunction)
			free := make([]*object.Cell, len(fn.FreeCaptures))
			cur := vm.currentFrame()
			for i, cap := range fn.FreeCaptures {
				if cap.IsLocal {
					free[i] = cur.locals[cap.Index]
				} else {
					free[i] = cur.cl.Free[cap.Index]
				}
			}
			if err := vm.push(&object.Closure{Fn: fn, Free: free}); err != nil {
				return err
			}

		case bytecode.OpCall:
			numArgs := int(ins[ip+1])
			vm.currentFrame().ip += 1
			if err := vm.execCall(numArgs); err != nil {
				return err
			}

		case bytecode.OpReturnValue:
			retVal := vm.pop()
			vm.frameIdx--
			if err := vm.push(retVal); err != nil {
				return err
			}

		case bytecode.OpReturnNull:
			vm.frameIdx--
			if err := vm.push(object.NULL); err != nil {
				return err
			}
		}
	}

	return nil
}

func (vm *VM) execCall(numArgs int) *diag.NammaError {
	callee := vm.stack[vm.sp-1-numArgs]
	switch fn := callee.(type) {
	case *object.Closure:
		if numArgs != fn.Fn.NumParams {
			return vm.runtimeErr(
				fmt.Sprintf("ಕಾರ್ಯ '%s()' ಗೆ %d ಮೌಲ್ಯಗಳು ಬೇಕು, ಆದರೆ %d ನೀಡಲಾಗಿದೆ.", fn.Fn.Name, fn.Fn.NumParams, numArgs),
				fmt.Sprintf("Function '%s()' expects %d arguments, but got %d.", fn.Fn.Name, fn.Fn.NumParams, numArgs),
			)
		}
		if vm.frameIdx >= MaxFrames {
			return vm.runtimeErr(
				"ಕಾರ್ಯ ಕರೆಗಳ ಆಳ ಮಿತಿ ಮೀರಿದೆ (recursion limit reached).",
				"Maximum recursion depth exceeded.",
			)
		}
		locals := make([]*object.Cell, fn.Fn.NumLocals)
		for i := range locals {
			if i < numArgs {
				locals[i] = &object.Cell{Val: vm.stack[vm.sp-numArgs+i]}
			} else {
				locals[i] = &object.Cell{Val: object.NULL}
			}
		}
		vm.sp -= numArgs + 1
		vm.frames[vm.frameIdx] = &Frame{
			cl:     fn,
			ip:     -1,
			locals: locals,
		}
		vm.frameIdx++
		return nil

	case *object.Builtin:
		args := make([]object.Object, numArgs)
		copy(args, vm.stack[vm.sp-numArgs:vm.sp])
		res, knErr, enErr := fn.Fn(args)
		if knErr != "" || enErr != "" {
			return vm.runtimeErr(knErr, enErr)
		}
		vm.sp -= numArgs + 1
		return vm.push(res)

	default:
		return vm.runtimeErr(
			"ಇದನ್ನು ಕಾರ್ಯದಂತೆ (function) ಕರೆಯಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Value is not callable.",
		)
	}
}

func (vm *VM) execArithmetic(op bytecode.Opcode, left, right object.Object) (object.Object, *diag.NammaError) {
	ln, lok := left.(*object.Number)
	rn, rok := right.(*object.Number)

	if op == bytecode.OpAdd {
		if lok && rok {
			return &object.Number{Value: ln.Value + rn.Value}, nil
		}
		_, ls := left.(*object.String)
		_, rs := right.(*object.String)
		if ls || rs {
			return &object.String{Value: left.Inspect() + right.Inspect()}, nil
		}
		if ll, ok := left.(*object.List); ok {
			if rl, ok := right.(*object.List); ok {
				combined := make([]object.Object, 0, len(ll.Elements)+len(rl.Elements))
				combined = append(combined, ll.Elements...)
				combined = append(combined, rl.Elements...)
				return &object.List{Elements: combined}, nil
			}
		}
		return nil, vm.runtimeErr(
			"ಈ ಮೌಲ್ಯಗಳನ್ನು '+' ಬಳಸಿ ಸೇರಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Unsupported operand types for '+'.",
		)
	}

	if op == bytecode.OpMul {
		if lok && rok {
			return &object.Number{Value: ln.Value * rn.Value}, nil
		}
		if ls, ok := left.(*object.String); ok && rok && rn.Value >= 0 {
			return &object.String{Value: strings.Repeat(ls.Value, int(math.Trunc(rn.Value)))}, nil
		}
		if rs, ok := right.(*object.String); ok && lok && ln.Value >= 0 {
			return &object.String{Value: strings.Repeat(rs.Value, int(math.Trunc(ln.Value)))}, nil
		}
		return nil, vm.runtimeErr(
			"ಈ ಮೌಲ್ಯಗಳನ್ನು '*' ಬಳಸಿ ಗುಣಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Unsupported operand types for '*'.",
		)
	}

	if !lok || !rok {
		sym := "-"
		if op == bytecode.OpDiv {
			sym = "/"
		} else if op == bytecode.OpMod {
			sym = "%"
		}
		return nil, vm.runtimeErr(
			fmt.Sprintf("'%s' ಗಣಿತ ಚಿಹ್ನೆಯನ್ನು ಸಂಖ್ಯೆಗಳ ಮೇಲೆ ಮಾತ್ರ ಬಳಸಬಹುದು.", sym),
			fmt.Sprintf("Operator '%s' requires two numbers.", sym),
		)
	}

	if (op == bytecode.OpDiv || op == bytecode.OpMod) && rn.Value == 0 {
		return nil, vm.runtimeErr(
			"ಸೊನ್ನೆಯಿಂದ (0) ಭಾಗಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Division or modulo by zero is not allowed.",
		)
	}

	switch op {
	case bytecode.OpSub:
		return &object.Number{Value: ln.Value - rn.Value}, nil
	case bytecode.OpDiv:
		return &object.Number{Value: ln.Value / rn.Value}, nil
	case bytecode.OpMod:
		return &object.Number{Value: math.Mod(ln.Value, rn.Value)}, nil
	}
	return object.NULL, nil
}

func (vm *VM) execComparison(op bytecode.Opcode, left, right object.Object) (object.Object, *diag.NammaError) {
	if op == bytecode.OpEqual {
		return object.NativeBool(objectsEqual(left, right)), nil
	}
	if op == bytecode.OpNotEqual {
		return object.NativeBool(!objectsEqual(left, right)), nil
	}

	if ln, ok := left.(*object.Number); ok {
		if rn, ok := right.(*object.Number); ok {
			switch op {
			case bytecode.OpLess:
				return object.NativeBool(ln.Value < rn.Value), nil
			case bytecode.OpLessEqual:
				return object.NativeBool(ln.Value <= rn.Value), nil
			case bytecode.OpGreater:
				return object.NativeBool(ln.Value > rn.Value), nil
			case bytecode.OpGreaterEqual:
				return object.NativeBool(ln.Value >= rn.Value), nil
			}
		}
	}

	if ls, ok := left.(*object.String); ok {
		if rs, ok := right.(*object.String); ok {
			switch op {
			case bytecode.OpLess:
				return object.NativeBool(ls.Value < rs.Value), nil
			case bytecode.OpLessEqual:
				return object.NativeBool(ls.Value <= rs.Value), nil
			case bytecode.OpGreater:
				return object.NativeBool(ls.Value > rs.Value), nil
			case bytecode.OpGreaterEqual:
				return object.NativeBool(ls.Value >= rs.Value), nil
			}
		}
	}

	return nil, vm.runtimeErr(
		"ಈ ಹೋಲಿಕೆ ಚಿಹ್ನೆಯನ್ನು ಒಂದೇ ವಿಧದ ಸಂಖ್ಯೆ ಅಥವಾ ಪದಗಳ ಮೇಲೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
		"Ordering comparison requires matching numbers or strings.",
	)
}

func objectsEqual(a, b object.Object) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch va := a.(type) {
	case *object.Number:
		return va.Value == b.(*object.Number).Value
	case *object.String:
		return va.Value == b.(*object.String).Value
	case *object.Bool:
		return va.Value == b.(*object.Bool).Value
	case *object.Null:
		return true
	case *object.List:
		vb := b.(*object.List)
		if len(va.Elements) != len(vb.Elements) {
			return false
		}
		for i := range va.Elements {
			if !objectsEqual(va.Elements[i], vb.Elements[i]) {
				return false
			}
		}
		return true
	case *object.Dict:
		vb := b.(*object.Dict)
		if len(va.Keys) != len(vb.Keys) {
			return false
		}
		for _, k := range va.Keys {
			ov, ok := vb.Values[k]
			if !ok || !objectsEqual(va.Values[k], ov) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

func (vm *VM) execGetIndex(target, idxObj object.Object) (object.Object, *diag.NammaError) {
	switch t := target.(type) {
	case *object.List:
		n, ok := idxObj.(*object.Number)
		if !ok || math.Trunc(n.Value) != n.Value {
			return nil, vm.runtimeErr(
				"ಪಟ್ಟಿ ಇಂಡೆಕ್ಸ್ ಪೂರ್ಣಾಂಕ ಸಂಖ್ಯೆಯಾಗಿರಬೇಕು.",
				"List index must be an integer.",
			)
		}
		rawIdx := int(n.Value)
		idx := rawIdx
		if idx < 0 {
			idx += len(t.Elements)
		}
		if idx < 0 || idx >= len(t.Elements) {
			return nil, vm.runtimeErr(
				fmt.Sprintf("ಪಟ್ಟಿ ಇಂಡೆಕ್ಸ್ %d ವ್ಯಾಪ್ತಿಯ ಹೊರಗಿದೆ.", rawIdx),
				fmt.Sprintf("List index %d out of range.", rawIdx),
			)
		}
		return t.Elements[idx], nil

	case *object.String:
		n, ok := idxObj.(*object.Number)
		if !ok || math.Trunc(n.Value) != n.Value {
			return nil, vm.runtimeErr(
				"ಪದದ ಇಂಡೆಕ್ಸ್ ಪೂರ್ಣಾಂಕ ಸಂಖ್ಯೆಯಾಗಿರಬೇಕು.",
				"String index must be an integer.",
			)
		}
		clusters := textutil.SplitGraphemes(t.Value)
		rawIdx := int(n.Value)
		idx := rawIdx
		if idx < 0 {
			idx += len(clusters)
		}
		if idx < 0 || idx >= len(clusters) {
			return nil, vm.runtimeErr(
				fmt.Sprintf("ಪದದ ಇಂಡೆಕ್ಸ್ %d ವ್ಯಾಪ್ತಿಯ ಹೊರಗಿದೆ.", rawIdx),
				fmt.Sprintf("String index %d out of range.", rawIdx),
			)
		}
		return &object.String{Value: clusters[idx]}, nil

	case *object.Dict:
		key := idxObj.Inspect()
		val, ok := t.Values[key]
		if !ok {
			return nil, vm.runtimeErr(
				fmt.Sprintf("ಶಬ್ದಕೋಶದಲ್ಲಿ '%s' ಕೀಲಿ ಸಿಗಲಿಲ್ಲ.", key),
				fmt.Sprintf("Key '%s' not found in dictionary.", key),
			)
		}
		return val, nil

	default:
		return nil, vm.runtimeErr(
			"ಈ ಮೌಲ್ಯದ ಮೇಲೆ ಇಂಡೆಕ್ಸ್ ಬಳಸಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Value is not indexable.",
		)
	}
}

func (vm *VM) execSetIndex(target, idxObj, val object.Object) *diag.NammaError {
	switch t := target.(type) {
	case *object.List:
		n, ok := idxObj.(*object.Number)
		if !ok || math.Trunc(n.Value) != n.Value {
			return vm.runtimeErr(
				"ಪಟ್ಟಿ ಇಂಡೆಕ್ಸ್ ಪೂರ್ಣಾಂಕ ಸಂಖ್ಯೆಯಾಗಿರಬೇಕು.",
				"List index must be an integer.",
			)
		}
		rawIdx := int(n.Value)
		idx := rawIdx
		if idx < 0 {
			idx += len(t.Elements)
		}
		if idx < 0 || idx >= len(t.Elements) {
			return vm.runtimeErr(
				fmt.Sprintf("ಪಟ್ಟಿ ಇಂಡೆಕ್ಸ್ %d ವ್ಯಾಪ್ತಿಯ ಹೊರಗಿದೆ.", rawIdx),
				fmt.Sprintf("List index %d out of range.", rawIdx),
			)
		}
		t.Elements[idx] = val
		return nil

	case *object.Dict:
		t.Set(idxObj.Inspect(), val)
		return nil

	default:
		return vm.runtimeErr(
			"ಈ ಮೌಲ್ಯದಲ್ಲಿ ಇಂಡೆಕ್ಸ್ ಮೂಲಕ ಬದಲಾವಣೆ ಮಾಡಲು ಸಾಧ್ಯವಿಲ್ಲ.",
			"Target does not support index assignment.",
		)
	}
}
