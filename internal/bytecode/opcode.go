package bytecode

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/namma-kannada/namma/internal/object"
)

type Instructions []byte
type Opcode byte

const (
	OpConstant Opcode = iota
	OpPop
	OpDup

	OpTrue
	OpFalse
	OpNull

	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpNegate
	OpNot

	OpEqual
	OpNotEqual
	OpLess
	OpLessEqual
	OpGreater
	OpGreaterEqual

	OpJump
	OpJumpIfFalse
	OpJumpIfFalsePeek
	OpJumpIfTruePeek

	OpGetGlobal
	OpSetGlobal
	OpGetLocal
	OpSetLocal
	OpGetFree
	OpSetFree
	OpGetBuiltin

	OpBuildList
	OpBuildDict
	OpGetIndex
	OpSetIndex

	OpMakeIter
	OpIterNext

	OpClosure
	OpCall
	OpReturnValue
	OpReturnNull
)

type Definition struct {
	Name          string
	OperandWidths []int
}

var definitions = map[Opcode]*Definition{
	OpConstant:        {"OpConstant", []int{2}},
	OpPop:             {"OpPop", []int{}},
	OpDup:             {"OpDup", []int{}},
	OpTrue:            {"OpTrue", []int{}},
	OpFalse:           {"OpFalse", []int{}},
	OpNull:            {"OpNull", []int{}},
	OpAdd:             {"OpAdd", []int{}},
	OpSub:             {"OpSub", []int{}},
	OpMul:             {"OpMul", []int{}},
	OpDiv:             {"OpDiv", []int{}},
	OpMod:             {"OpMod", []int{}},
	OpNegate:          {"OpNegate", []int{}},
	OpNot:             {"OpNot", []int{}},
	OpEqual:           {"OpEqual", []int{}},
	OpNotEqual:        {"OpNotEqual", []int{}},
	OpLess:            {"OpLess", []int{}},
	OpLessEqual:       {"OpLessEqual", []int{}},
	OpGreater:         {"OpGreater", []int{}},
	OpGreaterEqual:    {"OpGreaterEqual", []int{}},
	OpJump:            {"OpJump", []int{2}},
	OpJumpIfFalse:     {"OpJumpIfFalse", []int{2}},
	OpJumpIfFalsePeek: {"OpJumpIfFalsePeek", []int{2}},
	OpJumpIfTruePeek:  {"OpJumpIfTruePeek", []int{2}},
	OpGetGlobal:       {"OpGetGlobal", []int{2}},
	OpSetGlobal:       {"OpSetGlobal", []int{2}},
	OpGetLocal:        {"OpGetLocal", []int{2}},
	OpSetLocal:        {"OpSetLocal", []int{2}},
	OpGetFree:         {"OpGetFree", []int{2}},
	OpSetFree:         {"OpSetFree", []int{2}},
	OpGetBuiltin:      {"OpGetBuiltin", []int{2}},
	OpBuildList:       {"OpBuildList", []int{2}},
	OpBuildDict:       {"OpBuildDict", []int{2}},
	OpGetIndex:        {"OpGetIndex", []int{}},
	OpSetIndex:        {"OpSetIndex", []int{}},
	OpMakeIter:        {"OpMakeIter", []int{}},
	OpIterNext:        {"OpIterNext", []int{2}},
	OpClosure:         {"OpClosure", []int{2, 1}},
	OpCall:            {"OpCall", []int{1}},
	OpReturnValue:     {"OpReturnValue", []int{}},
	OpReturnNull:      {"OpReturnNull", []int{}},
}

func Lookup(op byte) (*Definition, bool) {
	def, ok := definitions[Opcode(op)]
	return def, ok
}

func Make(op Opcode, operands ...int) []byte {
	def, ok := definitions[op]
	if !ok {
		return nil
	}
	instructionLen := 1
	for _, w := range def.OperandWidths {
		instructionLen += w
	}
	instruction := make([]byte, instructionLen)
	instruction[0] = byte(op)
	offset := 1
	for i, o := range operands {
		width := def.OperandWidths[i]
		switch width {
		case 2:
			binary.BigEndian.PutUint16(instruction[offset:], uint16(o))
		case 1:
			instruction[offset] = byte(o)
		}
		offset += width
	}
	return instruction
}

func ReadOperands(def *Definition, ins Instructions) ([]int, int) {
	operands := make([]int, len(def.OperandWidths))
	offset := 0
	for i, width := range def.OperandWidths {
		switch width {
		case 2:
			operands[i] = int(binary.BigEndian.Uint16(ins[offset:]))
		case 1:
			operands[i] = int(ins[offset])
		}
		offset += width
	}
	return operands, offset
}

func Disassemble(ins Instructions, constants []object.Object) string {
	var out strings.Builder
	i := 0
	for i < len(ins) {
		def, ok := Lookup(ins[i])
		if !ok {
			fmt.Fprintf(&out, "%04d ERROR: unknown opcode %d\n", i, ins[i])
			i++
			continue
		}
		operands, read := ReadOperands(def, ins[i+1:])
		line := formatInstruction(def, operands, constants)
		fmt.Fprintf(&out, "%04d %s\n", i, line)
		i += 1 + read
	}
	return out.String()
}

func formatInstruction(def *Definition, operands []int, constants []object.Object) string {
	switch len(operands) {
	case 0:
		return def.Name
	case 1:
		extra := ""
		if def.Name == "OpConstant" && operands[0] < len(constants) {
			c := constants[operands[0]]
			if s, ok := c.(*object.String); ok {
				extra = fmt.Sprintf("  (%q)", s.Value)
			} else {
				extra = fmt.Sprintf("  (%s)", c.Inspect())
			}
		}
		return fmt.Sprintf("%s %d%s", def.Name, operands[0], extra)
	case 2:
		return fmt.Sprintf("%s %d %d", def.Name, operands[0], operands[1])
	default:
		return def.Name
	}
}
