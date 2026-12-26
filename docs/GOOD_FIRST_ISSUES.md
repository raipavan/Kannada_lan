# Good First Issues | ಹೊಸ ಕೊಡುಗೆದಾರರಿಗಾಗಿ ಸುಲಭ ಕಾರ್ಯಗಳು

Welcome! These 10 self-contained tasks are designed so you can make a meaningful contribution to **Namma Kannada** quickly. Pick one, comment on an issue (or open one in [Kannada_lan Issues](https://github.com/raipavan/Kannada_lan/issues)), and follow [CONTRIBUTING.md](../CONTRIBUTING.md).

---

## Beginner — Docs & Kannada

### 1. Review and polish Kannada error message phrasing
- **Estimate:** 15–30 min
- **Files to edit:** `internal/lexer/lexer.go`, `internal/parser/parser.go`, `internal/compiler/compiler.go`, `internal/vm/vm.go`, `internal/vm/builtins.go`, `internal/diag/error.go`
- **What to do:** Read through `KnMessage` strings across the diagnostics and make them even clearer, more natural, and beginner-friendly for Kannada school students (keeping `EnMessage` aligned).
- **Acceptance criteria:**
  - Spelling, grammar, and terminology are consistent (e.g., `ಸಾಲು`, `ಪಟ್ಟಿ`, `ಶಬ್ದಕೋಶ`).
  - No error changes its `Kind`, `Line`, or `Col`.
  - `go test -v ./...` passes.

### 2. Add two paired `.nk` example programs (Kannada + Kanglish)
- **Estimate:** 20–30 min
- **Files to edit:** `examples/kannada/`, `examples/kanglish/` (e.g., `07_palindrome.nk` & `08_fibonacci.nk` or the next unused numbers)
- **What to do:** Write two fun, short beginner programs (for example: Fibonacci sequence, palindrome checker, or prime number checker) in **both** Kannada Unicode and Romanized Kanglish.
- **Acceptance criteria:**
  - Both scripts produce identical output when executed via `namma run`.
  - Each example uses clear Kannada/Kanglish variable names and short comments.
  - Both files run cleanly with zero errors and stay well under the VM step guard.

### 3. Expand the Kannada introduction and quickstart in `README.md`
- **Estimate:** 15–20 min
- **Files to edit:** `README.md`
- **What to do:** Add a brief Kannada (`ಕನ್ನಡ`) quickstart summary covering how to run a `.nk` file, try the online playground, and launch the REPL so Kannada-first learners can get started without reading English first.
- **Acceptance criteria:**
  - All commands match the real CLI flags (`run`, `repl`, `disasm`, `playground`, `--error-lang`).
  - Markdown formatting renders cleanly with no broken links.

### 4. Write a beginner tutorial guide for school students
- **Estimate:** 30 min
- **Files to edit:** `docs/TUTORIAL_KN.md` (new file) and link it from `README.md`
- **What to do:** Create a friendly step-by-step guide in Kannada (with brief English terms in parentheses) covering variables (`idu`/`ಇದು`), printing (`helu`/`ಹೇಳು`), conditionals (`ondvele`/`ಒಂದುವೇಳೆ`), loops (`prati`/`ಪ್ರತಿ`), and functions (`kelsa`/`ಕೆಲಸ`).
- **Acceptance criteria:**
  - Every code snippet is valid `.nk` syntax and runs cleanly in the online playground or CLI.
  - Includes 2–3 small practice exercises at the end.

---

## Intermediate — Stdlib, Playground & Examples

### 5. Add `abs` / `ಪೂರ್ಣ` or `power` / `ಘಾತ` math built-in
- **Estimate:** 45–60 min
- **Files to edit:** `internal/compiler/compiler.go` (`BuiltinSpecs`), `internal/vm/builtins.go`, `internal/vm/vm_test.go`, `docs/LANGUAGE_SPEC.md`
- **What to do:** Implement a dual-script math helper such as `power(base, exp)` / `ಘಾತ(ಆಧಾರ, ಘಾತಾಂಕ)` or `abs(num)` / `ನಿರಪೇಕ್ಷ(ಸಂಖ್ಯೆ)` using Go's `math` package.
- **Acceptance criteria:**
  - Works identically via both Kanglish and Kannada names.
  - Wrong argument count or non-numeric argument returns a bilingual `RuntimeError` (`KnMessage` + `EnMessage`).
  - Covered by unit tests in `internal/vm/vm_test.go` and documented in `docs/LANGUAGE_SPEC.md`.

### 6. Add list `contains` / `ಒಳಗಿದೆ` helper
- **Estimate:** 45–60 min
- **Files to edit:** `internal/compiler/compiler.go` (`BuiltinSpecs`), `internal/vm/builtins.go`, `internal/vm/vm_test.go`, `docs/LANGUAGE_SPEC.md`
- **What to do:** Implement a dual-script helper `contains(list_or_string, target)` / `ಒಳಗಿದೆ(ಪಟ್ಟಿ_ಅಥವಾ_ಪದ, ಮೌಲ್ಯ)` returning `sari` (`true`) or `tappu` (`false`).
- **Acceptance criteria:**
  - Handles lists (value equality for numbers, strings, bools, null) and optionally substrings in strings.
  - Wrong argument count or unsupported container type returns a bilingual error.
  - Includes tests for both scripts and edge cases (empty list, missing item) in `internal/vm/vm_test.go`.

### 7. Add a Dark / Light theme toggle or font-size control in the Playground
- **Estimate:** 30–45 min
- **Files to edit:** `internal/playground/static/index.html`, `internal/playground/static/style.css`, `internal/playground/static/app.js`
- **What to do:** Add a clean Dark/Light theme toggle button (and/or `A-` / `A+` editor font-size control) in the playground toolbar and persist the user's choice in `localStorage`.
- **Acceptance criteria:**
  - Good contrast for both Kannada Unicode (`Noto Sans Kannada`) and monospace code in both themes.
  - Preference persists across page reloads.
  - Layout remains responsive on smaller screens and requires no external dependencies.

---

## Compiler & VM

### 8. Add string and list slicing (`s[1:4]`)
- **Estimate:** 60 min
- **Files to edit:** `internal/ast/ast.go`, `internal/parser/parser.go`, `internal/bytecode/opcode.go`, `internal/compiler/compiler.go`, `internal/vm/vm.go`, `internal/parser/parser_test.go`, `internal/vm/vm_test.go`, `docs/LANGUAGE_SPEC.md`
- **What to do:** Support Python-style slice expressions `target[start:end]` (with optional `start` or `end` omitted, e.g., `s[:3]`, `s[2:]`) on both strings and lists.
- **Acceptance criteria:**
  - String slicing respects Kannada akshara boundaries via `internal/textutil` (e.g., slicing `"ಕನ್ನಡ"` doesn't split combining marks).
  - Negative indices work consistently with existing indexing rules.
  - Parser and VM tests pass (`go test -v ./...`).

### 9. Add the exponentiation operator (`**`)
- **Estimate:** 45–60 min
- **Files to edit:** `internal/token/token.go`, `internal/lexer/lexer.go`, `internal/parser/parser.go`, `internal/bytecode/opcode.go`, `internal/compiler/compiler.go`, `internal/vm/vm.go`, `internal/lexer/lexer_test.go`, `internal/parser/parser_test.go`, `internal/vm/vm_test.go`, `docs/LANGUAGE_SPEC.md`
- **What to do:** Lex `**` as its own token, parse it with higher precedence than `*`/`/`/`%` (right-associative: `2 ** 3 ** 2 == 512`), emit a dedicated bytecode opcode, and evaluate with `math.Pow`.
- **Acceptance criteria:**
  - Precedence and right-associativity tests pass.
  - Non-numeric operands produce a clear bilingual `RuntimeError`.
  - Disassembler (`namma disasm`) prints the new opcode cleanly.

### 10. Add constant folding or expand bytecode compiler unit tests
- **Estimate:** 45–60 min
- **Files to edit:** `internal/compiler/compiler.go`, `internal/compiler/compiler_test.go`
- **What to do:** Either (a) fold simple constant numeric/boolean expressions (e.g., `2 + 3 * 4` → `14`) at compile time without changing division-by-zero error behavior, or (b) add table-driven compiler tests verifying emitted opcodes for closures, loops with `nillisu`/`munduvari`, and nested `ondvele`/`athava_ondvele`/`illandre` blocks.
- **Acceptance criteria:**
  - All existing VM and runtime error semantics remain unchanged (line/column numbers preserved).
  - `go test -v ./internal/compiler/...` and `go test -v ./...` pass.

### 11. Add string interpolation (`"ನಮಸ್ಕಾರ {ಹೆಸರು}"`) (v0.3)
- **Estimate:** 60–90 min
- **Files to edit:** `internal/lexer/lexer.go`, `internal/parser/parser.go`, `internal/compiler/compiler.go`, `internal/vm/vm_test.go`, `docs/LANGUAGE_SPEC.md`
- **What to do:** Support embedded `{expr}` expressions inside double-quoted strings (desugaring to string concatenation + `pada()`), keeping `{{` and `}}` escapes supported.
- **Acceptance criteria:**
  - Works with both Kannada and Kanglish identifiers and expressions inside `{...}`.
  - Unclosed `{` returns a clear bilingual error.
  - All existing tests and `internal/convert` round-trip tests pass.
