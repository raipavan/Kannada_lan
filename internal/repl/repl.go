package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/parser"
	"github.com/namma-kannada/namma/internal/vm"
)

func Start(in io.Reader, out io.Writer, errLang diag.ErrorLang) {
	scanner := bufio.NewScanner(in)
	symTable := compiler.NewSymbolTable()
	for _, spec := range compiler.BuiltinSpecs {
		symTable.DefineBuiltin(spec.Index, spec.Kanglish, spec.Kannada)
	}
	var constants []object.Object
	globals := vm.NewGlobalsStore()

	host := vm.Host{
		OnPrint: func(text string) {
			fmt.Fprintln(out, text)
		},
		OnInput: func(prompt string) (string, error) {
			if prompt != "" {
				fmt.Fprint(out, prompt)
			}
			if !scanner.Scan() {
				return "", io.EOF
			}
			return scanner.Text(), nil
		},
	}

	fmt.Fprintln(out, "Namma Kannada REPL (v0.1.0) | ನಮ್ಮ ಕನ್ನಡ")
	fmt.Fprintln(out, "Type .sahaya / .help for commands, .horagu / .exit to quit.")
	fmt.Fprintln(out, "")

	var buffer []string
	inBlock := false

	for {
		if inBlock {
			fmt.Fprint(out, "...    ")
		} else {
			fmt.Fprint(out, "namma> ")
		}

		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if !inBlock {
			switch trimmed {
			case "":
				continue
			case ".exit", ".horagu", ".ಹೊರಗು":
				fmt.Fprintln(out, "ಮತ್ತೆ ಸಿಗೋಣ! (Goodbye!)")
				return
			case ".help", ".sahaya", ".ಸಹಾಯ":
				fmt.Fprintln(out, "Commands:")
				fmt.Fprintln(out, "  .sahaya / .help    - Show this help")
				fmt.Fprintln(out, "  .shuddha / .clear  - Reset variables and functions")
				fmt.Fprintln(out, "  .disasm <code>     - Disassemble bytecode for one line")
				fmt.Fprintln(out, "  .horagu / .exit    - Quit REPL")
				continue
			case ".clear", ".shuddha", ".ಶುದ್ಧ":
				symTable = compiler.NewSymbolTable()
				for _, spec := range compiler.BuiltinSpecs {
					symTable.DefineBuiltin(spec.Index, spec.Kanglish, spec.Kannada)
				}
				constants = nil
				globals = vm.NewGlobalsStore()
				fmt.Fprintln(out, "ಸ್ಮರಣೆ ಶುದ್ಧವಾಗಿದೆ. (State cleared.)")
				continue
			}
			if strings.HasPrefix(trimmed, ".disasm ") {
				snippet := strings.TrimPrefix(trimmed, ".disasm ")
				toks, lerr := lexer.Tokenize(snippet)
				if lerr != nil {
					fmt.Fprintln(out, diag.FormatError(lerr, errLang))
					continue
				}
				prog, perr := parser.Parse(toks, snippet)
				if perr != nil {
					fmt.Fprintln(out, diag.FormatError(perr, errLang))
					continue
				}
				comp := compiler.NewWithState(symTable, constants)
				if cerr := comp.Compile(prog, snippet); cerr != nil {
					fmt.Fprintln(out, diag.FormatError(cerr, errLang))
					continue
				}
				bc := comp.Bytecode()
				fmt.Fprint(out, bytecode.Disassemble(bc.Instructions, bc.Constants))
				continue
			}
		}

		if inBlock && trimmed == "" {
			source := strings.Join(buffer, "\n") + "\n"
			buffer = nil
			inBlock = false
			executeREPL(source, &symTable, &constants, globals, host, out, errLang)
			continue
		}

		buffer = append(buffer, line)
		if strings.HasSuffix(trimmed, ":") {
			inBlock = true
			continue
		}
		if inBlock {
			continue
		}

		source := strings.Join(buffer, "\n") + "\n"
		buffer = nil
		executeREPL(source, &symTable, &constants, globals, host, out, errLang)
	}
}

func executeREPL(
	source string,
	symTable **compiler.SymbolTable,
	constants *[]object.Object,
	globals []object.Object,
	host vm.Host,
	out io.Writer,
	errLang diag.ErrorLang,
) {
	toks, lerr := lexer.Tokenize(source)
	if lerr != nil {
		fmt.Fprintln(out, diag.FormatError(lerr, errLang))
		return
	}
	prog, perr := parser.Parse(toks, source)
	if perr != nil {
		fmt.Fprintln(out, diag.FormatError(perr, errLang))
		return
	}
	comp := compiler.NewWithState(*symTable, *constants)
	if cerr := comp.Compile(prog, source); cerr != nil {
		fmt.Fprintln(out, diag.FormatError(cerr, errLang))
		return
	}
	bc := comp.Bytecode()
	*symTable = comp.SymbolTable()
	*constants = comp.Constants()

	machine := vm.NewWithGlobals(bc, source, host, globals, vm.DefaultMaxSteps)
	if rerr := machine.Run(); rerr != nil {
		fmt.Fprintln(out, diag.FormatError(rerr, errLang))
	}
}
