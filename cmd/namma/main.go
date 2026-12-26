package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/namma-kannada/namma/internal/bytecode"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/convert"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/lsp"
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
			fmt.Fprintln(os.Stderr, "Usage: namma run <file.nk | -> [--error-lang both|kn|en]")
			os.Exit(1)
		}
		runFile(positional[1], errLang)
	case "disasm":
		if len(positional) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: namma disasm <file.nk> [--error-lang both|kn|en]")
			os.Exit(1)
		}
		disasmFile(positional[1], errLang)
	case "lsp":
		if err := lsp.NewServer(os.Stdin, os.Stdout).Serve(); err != nil {
			fmt.Fprintf(os.Stderr, "LSP server error: %v\n", err)
			os.Exit(1)
		}
	case "convert":
		runConvert(positional[1:], errLang)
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
  namma run <file.nk | ->        Run a Namma Kannada program (use '-' for stdin)
  namma <file.nk>                Shortcut to run a .nk file
  namma repl                     Start the interactive REPL
  namma disasm <file.nk>         Compile and print Namma bytecode disassembly
  namma convert --to kn|kanglish [--digits keep|kn|ascii] [--stdin | <file.nk>] [--write]
                                 Convert source code between Kannada and Kanglish
  namma lsp                      Start the Language Server Protocol (stdio) server
  namma playground [--port 8080] Launch the built-in WebAssembly playground (no Node.js!)
  namma version                  Show version info
  namma help                     Show this help message

Flags:
  --error-lang both|kn|en        Error message language (default: both)
`, version)
}

func compileSource(source string, errLang diag.ErrorLang) *compiler.Bytecode {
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
	return comp.Bytecode()
}

func compileFile(path string, errLang diag.ErrorLang) (*compiler.Bytecode, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ಫೈಲ್ ತೆರೆಯಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot read file '%s': %v\n", path, err)
		os.Exit(1)
	}
	source := string(data)
	return compileSource(source, errLang), source
}

func runFile(path string, errLang diag.ErrorLang) {
	var (
		bc     *compiler.Bytecode
		source string
	)
	if path == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ಸ್ಟ್ಯಾಂಡರ್ಡ್ ಇನ್‌ಪುಟ್ ಓದಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot read stdin: %v\n", err)
			os.Exit(1)
		}
		source = string(data)
		bc = compileSource(source, errLang)
	} else {
		bc, source = compileFile(path, errLang)
	}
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

func runConvert(args []string, errLang diag.ErrorLang) {
	var (
		toRaw     string
		digitsRaw = string(convert.DigitsKeep)
		useStdin  bool
		writeBack bool
		filePath  string
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--to" && i+1 < len(args):
			toRaw = args[i+1]
			i++
		case strings.HasPrefix(arg, "--to="):
			toRaw = strings.TrimPrefix(arg, "--to=")
		case arg == "--digits" && i+1 < len(args):
			digitsRaw = args[i+1]
			i++
		case strings.HasPrefix(arg, "--digits="):
			digitsRaw = strings.TrimPrefix(arg, "--digits=")
		case arg == "--stdin":
			useStdin = true
		case arg == "--write":
			writeBack = true
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(os.Stderr, "ಅಮಾನ್ಯ ಫ್ಲ್ಯಾಗ್ / Unknown flag: %s\n", arg)
			os.Exit(1)
		default:
			if filePath != "" {
				fmt.Fprintf(os.Stderr, "ಒಂದೇ ಒಂದು ಫೈಲ್ ನೀಡಬೇಕು / Expected a single input file, got extra argument: %s\n", arg)
				os.Exit(1)
			}
			filePath = arg
		}
	}

	var target convert.Target
	switch strings.ToLower(strings.TrimSpace(toRaw)) {
	case string(convert.TargetKannada):
		target = convert.TargetKannada
	case string(convert.TargetKanglish):
		target = convert.TargetKanglish
	default:
		fmt.Fprintf(os.Stderr, "ಅಮಾನ್ಯ '--to' ಮೌಲ್ಯ '%s': 'kn' ಅಥವಾ 'kanglish' ಬಳಸಿ. / Invalid '--to' value '%s': expected 'kn' or 'kanglish'.\n", toRaw, toRaw)
		os.Exit(1)
	}

	var digitMode convert.DigitMode
	switch strings.ToLower(strings.TrimSpace(digitsRaw)) {
	case string(convert.DigitsKeep):
		digitMode = convert.DigitsKeep
	case string(convert.DigitsKannada):
		digitMode = convert.DigitsKannada
	case string(convert.DigitsASCII):
		digitMode = convert.DigitsASCII
	default:
		fmt.Fprintf(os.Stderr, "ಅಮಾನ್ಯ '--digits' ಮೌಲ್ಯ '%s': 'keep', 'kn', ಅಥವಾ 'ascii' ಬಳಸಿ. / Invalid '--digits' value '%s': expected 'keep', 'kn', or 'ascii'.\n", digitsRaw, digitsRaw)
		os.Exit(1)
	}

	if useStdin && filePath != "" {
		fmt.Fprintln(os.Stderr, "'--stdin' ಮತ್ತು ಫೈಲ್ ಹೆಸರನ್ನು ಒಟ್ಟಿಗೆ ಬಳಸಲಾಗುವುದಿಲ್ಲ. / Cannot specify both '--stdin' and a file path.")
		os.Exit(1)
	}
	if !useStdin && filePath == "" {
		fmt.Fprintln(os.Stderr, "Usage: namma convert --to kn|kanglish [--digits keep|kn|ascii] [--stdin | <file.nk>] [--write]")
		os.Exit(1)
	}
	if writeBack && useStdin {
		fmt.Fprintln(os.Stderr, "'--stdin' ಜೊತೆಗೆ '--write' ಬಳಸಲಾಗುವುದಿಲ್ಲ. / Cannot use '--write' with '--stdin'.")
		os.Exit(1)
	}

	var (
		data []byte
		err  error
	)
	if useStdin {
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ಸ್ಟ್ಯಾಂಡರ್ಡ್ ಇನ್‌ಪುಟ್ ಓದಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot read stdin: %v\n", err)
			os.Exit(1)
		}
	} else {
		data, err = os.ReadFile(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ಫೈಲ್ ತೆರೆಯಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot read file '%s': %v\n", filePath, err)
			os.Exit(1)
		}
	}

	converted, cerr := convert.Convert(string(data), target, digitMode)
	if cerr != nil {
		fmt.Fprintln(os.Stderr, diag.FormatError(cerr, errLang))
		os.Exit(1)
	}

	if writeBack {
		if err := os.WriteFile(filePath, []byte(converted), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "ಫೈಲ್ ಬರೆಯಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ / Cannot write file '%s': %v\n", filePath, err)
			os.Exit(1)
		}
		return
	}
	fmt.Print(converted)
}
