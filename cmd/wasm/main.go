//go:build js && wasm

package main

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/parser"
	"github.com/namma-kannada/namma/internal/vm"
)

func nammaRun(this js.Value, args []js.Value) any {
	if len(args) < 5 {
		return nil
	}
	code := args[0].String()
	errLang := diag.ParseErrorLang(args[1].String())
	onPrint := args[2]
	onInput := args[3]
	onDone := args[4]

	go func() {
		defer func() {
			if r := recover(); r != nil {
				onDone.Invoke(fmt.Sprintf("Unexpected VM panic: %v", r))
			}
		}()

		toks, lerr := lexer.Tokenize(code)
		if lerr != nil {
			onDone.Invoke(diag.FormatError(lerr, errLang))
			return
		}
		prog, perr := parser.Parse(toks, code)
		if perr != nil {
			onDone.Invoke(diag.FormatError(perr, errLang))
			return
		}
		comp := compiler.New()
		if cerr := comp.Compile(prog, code); cerr != nil {
			onDone.Invoke(diag.FormatError(cerr, errLang))
			return
		}

		host := vm.Host{
			OnPrint: func(text string) {
				onPrint.Invoke(text)
			},
			OnInput: func(prompt string) (string, error) {
				ch := make(chan string, 1)
				var cb js.Func
				cb = js.FuncOf(func(this js.Value, cbArgs []js.Value) any {
					val := ""
					if len(cbArgs) > 0 {
						val = cbArgs[0].String()
					}
					ch <- val
					cb.Release()
					return nil
				})
				onInput.Invoke(prompt, cb)
				return <-ch, nil
			},
		}

		machine := vm.New(comp.Bytecode(), code, host)
		if rerr := machine.Run(); rerr != nil {
			onDone.Invoke(diag.FormatError(rerr, errLang))
			return
		}
		onDone.Invoke("")
	}()

	return nil
}

func nammaDisasm(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return ""
	}
	code := args[0].String()
	errLang := diag.LangBoth
	if len(args) >= 2 {
		errLang = diag.ParseErrorLang(args[1].String())
	}

	toks, lerr := lexer.Tokenize(code)
	if lerr != nil {
		return diag.FormatError(lerr, errLang)
	}
	prog, perr := parser.Parse(toks, code)
	if perr != nil {
		return diag.FormatError(perr, errLang)
	}
	comp := compiler.New()
	if cerr := comp.Compile(prog, code); cerr != nil {
		return diag.FormatError(cerr, errLang)
	}
	bc := comp.Bytecode()
	var sb strings.Builder
	sb.WriteString("=== <main> ===\n")
	sb.WriteString(bytecode.Disassemble(bc.Instructions, bc.Constants))
	for i, c := range bc.Constants {
		if fn, ok := c.(*object.CompiledFunction); ok {
			fmt.Fprintf(&sb, "\n=== kelsa %s (const #%d, params=%d, locals=%d) ===\n", fn.Name, i, fn.NumParams, fn.NumLocals)
			sb.WriteString(bytecode.Disassemble(fn.Instructions, bc.Constants))
		}
	}
	return sb.String()
}

func main() {
	js.Global().Set("nammaRun", js.FuncOf(nammaRun))
	js.Global().Set("nammaDisasm", js.FuncOf(nammaDisasm))
	if ready := js.Global().Get("onNammaWasmReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
