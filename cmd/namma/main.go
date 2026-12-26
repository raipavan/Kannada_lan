package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/parser"
	"github.com/namma-kannada/namma/internal/playground"
	"github.com/namma-kannada/namma/internal/repl"
	"github.com/namma-kannada/namma/internal/vm"
)

const version = "0.1.0"

func main() {
	args := os.Args[1:]
	errLang := diag.LangBoth
	port := 8080

	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--error-lang" && i+1 < len(args) {
			errLang = diag.ParseErrorLang(args[i+1])
			i++
			continue
		}
		if strings.HasPrefix(arg, "--error-lang=") {
			errLang = diag.ParseErrorLang(strings.TrimPrefix(arg, "--error-lang="))
			continue
		}
		if arg == "--port" && i+1 < len(args) {
			if p, err := strconv.Atoi(args[i+1]); err == nil && p > 0 {
				port = p
			}
			i++
			continue
		}
		if strings.HasPrefix(arg, "--port=") {
			if p, err := strconv.Atoi(strings.TrimPrefix(arg, "--port=")); err == nil && p > 0 {
				port = p
			}
			continue
		}
		positional = append(positional, arg)
	}

	if len(positional) == 0 {
		repl.Start(os.Stdin, os.Stdout, errLang)
		return
	}

	cmd := positional[0]
	switch cmd {
	case "help", "--help", "-h":
		printHelp()
	case "version", "--version", "-v":
		fmt.Printf("Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) v%s — Standalone Bytecode VM\n", version)
	case "repl":
		repl.Start(os.Stdin, os.Stdout, errLang)
	case "playground":
		if err := playground.Serve(port); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting playground: %v\n", err)
			os.Exit(1)
		}
	case "run":
		if len(positional) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: namma run <file.nk> [--error-lang both|kn|en]")
			os.Exit(1)
		}
		runFile(positional[1], errLang)
	case "disasm":
		if len(positional) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: namma disasm <file.nk> [--error-lang both|kn|en]")
			os.Exit(1)
		}
		disasmFile(positional[1], errLang)
	default:
		if strings.HasSuffix(cmd, ".nk") {
			runFile(cmd, errLang)
			return
		}
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) v%s
Standalone native programming language with dual-script (Kannada + Kanglish) Bytecode VM.

Usage:
  namma run <file.nk>            Run a Namma Kannada program
  namma <file.nk>                Shortcut to run a .nk file
  namma repl                     Start the interactive REPL
  namma disasm <file.nk>         Compile and print Namma bytecode disassembly
  namma playground [--port 8080] Launch the built-in WebAssembly playground (no Node.js!)
  namma version                  Show version info
  namma help                     Show this help message

Flags:
  --error-lang both|kn|en        Error message language (default: both)
`, version)
}

func compileFile(path string, errLang diag.ErrorLang) (*compiler.Bytecode, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ಫೈಲ್ ತೆರೆಯಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot read file '%s': %v\n", path, err)
		os.Exit(1)
	}
	source := string(data)
	toks, lerr := lexer.Tokenize(source)
	if lerr != nil {
		fmt.Fprintln(os.Stderr, diag.FormatError(lerr, errLang))
		os.Exit(1)
	}
	prog, perr := parser.Parse(toks, source)
	if perr != nil {
		fmt.Fprintln(os.Stderr, diag.FormatError(perr, errLang))
		os.Exit(1)
	}
	comp := compiler.New()
	if cerr := comp.Compile(prog, source); cerr != nil {
		fmt.Fprintln(os.Stderr, diag.FormatError(cerr, errLang))
		os.Exit(1)
	}
	return comp.Bytecode(), source
}

func runFile(path string, errLang diag.ErrorLang) {
	bc, source := compileFile(path, errLang)
	reader := bufio.NewReader(os.Stdin)

	host := vm.Host{
		OnPrint: func(text string) {
			fmt.Println(text)
		},
		OnInput: func(prompt string) (string, error) {
			if prompt != "" {
				fmt.Print(prompt)
			}
			line, err := reader.ReadString('\n')
			if err != nil && line == "" {
				return "", err
			}
			return strings.TrimRight(line, "\r\n"), nil
		},
	}

	machine := vm.New(bc, source, host)
	if rerr := machine.Run(); rerr != nil {
		fmt.Fprintln(os.Stderr, diag.FormatError(rerr, errLang))
		os.Exit(1)
	}
}

func disasmFile(path string, errLang diag.ErrorLang) {
	bc, _ := compileFile(path, errLang)
	fmt.Println("=== <main> ===")
	fmt.Print(bytecode.Disassemble(bc.Instructions, bc.Constants))

	for i, c := range bc.Constants {
		if fn, ok := c.(*object.CompiledFunction); ok {
			fmt.Printf("\n=== kelsa %s (const #%d, params=%d, locals=%d) ===\n", fn.Name, i, fn.NumParams, fn.NumLocals)
			fmt.Print(bytecode.Disassemble(fn.Instructions, bc.Constants))
		}
	}
}
