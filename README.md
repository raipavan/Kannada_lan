# Namma Kannada | ನಮ್ಮ ಕನ್ನಡ

[![CI](https://github.com/raipavan/Kannada_lan/actions/workflows/ci.yml/badge.svg)](https://github.com/raipavan/Kannada_lan/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go: 1.23+ (stdlib only)](https://img.shields.io/badge/Go-1.23%2B%20%7C%20stdlib--only-00ADD8?logo=go&logoColor=white)](go.mod)

> **Try Online (GitHub Pages):** **[https://raipavan.github.io/Kannada_lan/](https://raipavan.github.io/Kannada_lan/)** — run Kannada & Kanglish code right in your browser via WebAssembly (no install required!).

An open-source, **100% standalone native programming language** for Kannada speakers — compiled to a single `namma.exe` / `namma` executable with **zero Node.js, Python, or external dependencies**.

Write code in **native Kannada Unicode (`ಕನ್ನಡ`)** or **Romanized Kanglish**. Both compile to the exact same **Namma Kannada Bytecode** and run on our own **stack-based Virtual Machine (VM)** with **bilingual (Kannada + English)** error messages.

ಕನ್ನಡದಲ್ಲಿ ಕೋಡಿಂಗ್ ಕಲಿಯಲು ಸುಲಭವಾದ, ಸ್ವತಂತ್ರ (standalone) ಓಪನ್-ಸೋರ್ಸ್ ಪ್ರೋಗ್ರಾಮಿಂಗ್ ಭಾಷೆ. Node.js ಅಥವಾ ಯಾವುದೇ ಬೇರೆ ಸಾಫ್ಟ್‌ವೇರ್ ಅಗತ್ಯವಿಲ್ಲ!

---

## Architecture | ವಿನ್ಯಾಸ

```
.nk Source (ಕನ್ನಡ / Kanglish)
        │
        ▼
  Unicode NFC & Lexer (Kannada Akshara + ೦-೯ numerals + INDENT/DEDENT)
        │
        ▼
  Recursive Descent Parser  ──▶  AST
        │
        ▼
  Bytecode Compiler         ──▶  Namma Bytecode (inspect with `namma disasm`)
        │
        ▼
  Stack-Based Virtual Machine (Closures, Recursion, Step Guard, Dual-Script Stdlib)
        │
        ├──▶ Standalone CLI & Multi-line REPL (`namma.exe`)
        └──▶ Embedded WebAssembly Playground (`namma.exe playground`)
```

---

## Quickstart

### Build from Source (Go standard library only)
```powershell
.\build.ps1
go test -v ./...
```

### Run a `.nk` Program
```powershell
.\namma.exe run examples\kannada\01_namaskara.nk
.\namma.exe run examples\kanglish\04_factorial.nk
```

Choose error message language (`both` | `kn` | `en`):
```powershell
.\namma.exe run my_file.nk --error-lang kn
.\namma.exe run my_file.nk --error-lang en
```

### Inspect Compiled Bytecode
```powershell
.\namma.exe disasm examples\kannada\04_factorial.nk
```

### Start the Interactive REPL
```powershell
.\namma.exe repl
```

### Launch the Built-in WebAssembly Playground (No Node.js!)
```powershell
.\namma.exe playground
# Open http://localhost:8080
```

### Convert Between Kannada & Kanglish (`namma convert`)
Switch an entire `.nk` file between native Kannada Unicode and Kanglish while leaving strings, comments, and user variable names untouched:
```powershell
.\namma.exe convert --to kanglish examples\kannada\04_factorial.nk
.\namma.exe convert --to kn examples\kanglish\04_factorial.nk --write
# Optional numeral conversion: --digits keep|kn|ascii
.\namma.exe convert --to kn --digits kn examples\kanglish\03_maggi.nk
# Pipe straight into the VM:
.\namma.exe convert --to kanglish examples\kannada\04_factorial.nk | .\namma.exe run -
```

### Language Server (`namma lsp`)
`namma.exe lsp` runs a dependency-free LSP server over stdio with live bilingual diagnostics, Kanglish→Kannada autocomplete (type `helu`, pick `ಹೇಳು`), bilingual hover docs, signature help, outline symbols, and go-to-definition — works in VS Code, Neovim, Zed, and Helix.

---

## Side-by-Side Example

### Kanglish (`examples/kanglish/04_factorial.nk`)
```python
kelsa factorial(n):
    ondvele n <= 1:
        vapas 1
    illandre:
        vapas n * factorial(n - 1)

idu sankhye_bele = 5
helu("5 factorial utthara:", factorial(sankhye_bele))
```

### Kannada (`examples/kannada/04_factorial.nk`)
```python
ಕಾರ್ಯ factorial(n):
    ಒಂದುವೇಳೆ n <= 1:
        ವಾಪಸ್ 1
    ಇಲ್ಲದಿದ್ದರೆ:
        ವಾಪಸ್ n * factorial(n - 1)

ಇದು ಸಂಖ್ಯೆ_ಬೆಲೆ = 5
ಹೇಳು("5 ಫ್ಯಾಕ್ಟೋರಿಯಲ್ ಉತ್ತರ:", factorial(ಸಂಖ್ಯೆ_ಬೆಲೆ))
```

---

## Keyword Reference | ಪದಕೋಶ

| Concept | Python | Kanglish | Kannada |
|---|---|---|---|
| Variable (optional) | *(direct)* | `idu` | `ಇದು` |
| If | `if` | `ondvele`, `aadre` | `ಒಂದುವೇಳೆ`, `ಆದರೆ` |
| Elif | `elif` | `athava_ondvele` | `ಅಥವಾ_ಒಂದುವೇಳೆ` |
| Else | `else` | `illandre`, `illadidre` | `ಇಲ್ಲಂದ್ರೆ`, `ಇಲ್ಲದಿದ್ದರೆ` |
| While | `while` | `iruvavaregu` | `ಇರುವವರೆಗೆ` |
| For / In | `for` ... `in` | `prati` ... `olage` | `ಪ್ರತಿ` ... `ಒಳಗೆ` |
| Function | `def` | `kelsa`, `karya` | `ಕೆಲಸ`, `ಕಾರ್ಯ` |
| Return | `return` | `vapas` | `ವಾಪಸ್` |
| Break / Continue | `break` / `continue` | `nillisu` / `munduvari` | `ನಿಲ್ಲಿಸು` / `ಮುಂದುವರಿ` |
| True / False | `True` / `False` | `sari`, `nija` / `tappu`, `sullu` | `ಸರಿ`, `ನಿಜ` / `ತಪ್ಪು`, `ಸುಳ್ಳು` |
| None | `None` | `khali` | `ಖಾಲಿ` |
| And / Or / Not | `and` / `or` / `not` | `mattu` / `athava` / `alla` | `ಮತ್ತು` / `ಅಥವಾ` / `ಅಲ್ಲ` |
| Print / Input | `print()` / `input()` | `helu()` / `kelu()` | `ಹೇಳು()` / `ಕೇಳು()` |
| Length / Range | `len()` / `range()` | `udda()` / `shreni()` | `ಉದ್ದ()` / `ಶ್ರೇಣಿ()` |

### Newly Added Standard Library Functions | ಹೊಸ ಸ್ಟ್ಯಾಂಡರ್ಡ್ ಲೈಬ್ರರಿ ಕಾರ್ಯಗಳು

All built-ins work identically in both Kanglish and Kannada Unicode:

| Purpose | Kanglish | Kannada |
|---|---|---|
| Split string | `vibhajisu()` | `ವಿಭಜಿಸು()` |
| Join list of strings | `jodisu()` | `ಜೋಡಿಸು()` |
| Replace substring | `badalisu()` | `ಬದಲಿಸು()` |
| Reverse string / list | `ultha()` | `ಉಲ್ಟಾ()` |
| Sort list | `kramabaddha()` | `ಕ್ರಮಬದ್ಧ()` |
| Random number / value | `yadrichhika()` | `ಯಾದೃಚ್ಛಿಕ()` |

See [docs/LANGUAGE_SPEC.md](docs/LANGUAGE_SPEC.md) for the full specification and standard library (`sankhye`/`ಸಂಖ್ಯೆ`, `pada`/`ಪದ`, `vidha`/`ವಿಧ`, `serisu`/`ಸೇರಿಸು`, `tege`/`ತೆಗೆ`, `purnanka`/`ಪೂರ್ಣಾಂಕ`, `dodda`/`ದೊಡ್ಡ`, `chikka`/`ಚಿಕ್ಕ`, `motta`/`ಮೊತ್ತ`).

## VS Code Extension | VS ಕೋಡ್ ಎಕ್ಸ್‌ಟೆನ್ಶನ್

Install the **Namma Kannada** extension from [`extensions/vscode-namma-kannada/`](extensions/vscode-namma-kannada/) for a zero-setup coding experience:

- **Syntax highlighting** for Kannada Unicode + Kanglish keywords, built-ins, comments, and Kannada numerals (`೦`–`೯`)
- **Live bilingual error squiggles** via bundled `namma lsp`
- **Kanglish → Kannada autocomplete** (type `helu`, pick `ಹೇಳು` — no Kannada keyboard needed!)
- **Hover documentation & signature help** in Kannada + English
- **20 dual-script code snippets**, **▶ Run button** (`Ctrl+Alt+N`), **Show Bytecode**, and **Convert to Kannada / Kanglish** commands
- **Zero-install VSIX packages** bundle the matching platform `namma` binary (Windows, Linux, macOS)

> **Build locally:** See [`extensions/vscode-namma-kannada/README.md`](extensions/vscode-namma-kannada/README.md) (`npm install && npm run compile`, then press **F5** in VS Code).

## Contribute in 5 Minutes | 5 ನಿಮಿಷಗಳಲ್ಲಿ ಕೊಡುಗೆ ನೀಡಿ

1. Fork and clone [github.com/raipavan/Kannada_lan](https://github.com/raipavan/Kannada_lan).
2. Run the test suite: `go test -v ./...` (zero external Go packages needed!).
3. Pick a starter task from **[docs/GOOD_FIRST_ISSUES.md](docs/GOOD_FIRST_ISSUES.md)** — docs, paired `.nk` examples, stdlib helpers, playground UI, or compiler/VM features.
4. Open a pull request using our checklist in [CONTRIBUTING.md](CONTRIBUTING.md) and `.github/PULL_REQUEST_TEMPLATE.md`.

See also our [Code of Conduct](CODE_OF_CONDUCT.md).

## License

MIT License — see [LICENSE](LICENSE).
