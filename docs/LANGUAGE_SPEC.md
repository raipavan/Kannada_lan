# Namma Kannada Language Specification (v0.1)

**File extension:** `.nk`  
**Runtime:** Standalone native executable (`namma.exe` / `namma`) with a custom Bytecode Compiler and Stack-Based Virtual Machine (zero external dependencies).  
**Character encoding:** UTF-8 (canonicalized for Kannada Unicode prior to lexing).

## 1. Dual-Script Model

Every Namma Kannada keyword and standard library function exists in both **Romanized Kanglish** and **Kannada Unicode (`ಕನ್ನಡ`)**. Both map to the exact same token types, bytecode instructions, and VM built-in indices. Programs may be written in Kannada, Kanglish, or a mix of both.

## 2. Lexical Rules

### 2.1 Unicode Canonicalization & Kannada Akshara Rules
- Line endings `\r\n` and `\r` are normalized to `\n`.
- Canonical Kannada matra compositions are normalized so input from Nudi, Baraha, Google Input Tools, and OS keyboards matches identically.
- Identifier start: Unicode letter (`\p{L}`) or `_`.
- Identifier continuation: Unicode letter, combining mark (`\p{M}`), digit, `_`, ZWNJ (`\u200C`), or ZWJ (`\u200D`).
- `udda()` / `ಉದ್ದ()` and error column carets (`^`) use **Kannada akshara-aware grapheme segmentation**: `udda("ಕನ್ನಡ")` returns `3` (`ಕ`, `ನ್ನ`, `ಡ`).

### 2.2 Numerals
- Both ASCII digits (`0`–`9`) and Kannada digits (`೦`–`೯`, U+0CE6–U+0CEF) are supported in numeric literals and by `sankhye()` / `ಸಂಖ್ಯೆ()`.
- Decimals use `.` (e.g., `3.14` or `೩.೧೪`).

### 2.3 Strings, Comments & Indentation
- Strings use `'...'` or `"..."` with `\n`, `\t`, `\\`, `\"`, and `\'` escapes.
- Comments start with `#`.
- Python-style space indentation (4 spaces recommended). Tabs in leading indentation raise a bilingual `LexError`.
- Indentation is ignored inside `()`, `[]`, and `{}`.

## 3. Keywords

| Token | Kanglish | Kannada | Meaning |
|---|---|---|---|
| `IDU` | `idu` | `ಇದು` | Optional variable declaration |
| `ONDVELE` | `ondvele`, `aadre` | `ಒಂದುವೇಳೆ`, `ಆದರೆ` | `if` |
| `ATHAVA_ONDVELE` | `athava_ondvele` | `ಅಥವಾ_ಒಂದುವೇಳೆ` | `elif` |
| `ILLANDRE` | `illandre`, `illadidre` | `ಇಲ್ಲಂದ್ರೆ`, `ಇಲ್ಲದಿದ್ದರೆ` | `else` |
| `IRUVAVAREGU` | `iruvavaregu` | `ಇರುವವರೆಗೆ` | `while` |
| `PRATI` | `prati` | `ಪ್ರತಿ` | `for` |
| `OLAGE` | `olage` | `ಒಳಗೆ` | `in` |
| `KELSA` | `kelsa`, `karya` | `ಕೆಲಸ`, `ಕಾರ್ಯ` | `def` |
| `VAPAS` | `vapas` | `ವಾಪಸ್` | `return` |
| `NILLISU` | `nillisu` | `ನಿಲ್ಲಿಸು` | `break` |
| `MUNDUVARI` | `munduvari` | `ಮುಂದುವರಿ` | `continue` |
| `SARI` | `sari`, `nija` | `ಸರಿ`, `ನಿಜ` | `true` |
| `TAPPU` | `tappu`, `sullu` | `ತಪ್ಪು`, `ಸುಳ್ಳು` | `false` |
| `KHALI` | `khali` | `ಖಾಲಿ` | `null` / `None` |
| `MATTU` | `mattu` | `ಮತ್ತು` | Short-circuit logical AND |
| `ATHAVA` | `athava` | `ಅಥವಾ` | Short-circuit logical OR |
| `ALLA` | `alla` | `ಅಲ್ಲ` | Logical NOT |

## 4. Data Types

1. **Number** (`sankhye`) — IEEE 754 float64
2. **String** (`pada`) — UTF-8 text; akshara-aware indexing & length
3. **Boolean** (`tarka`) — `sari` / `tappu`
4. **Null** (`khali`)
5. **List** (`patti`) — Mutable ordered slice; supports negative indices (`a[-1]`)
6. **Dictionary** (`shabdakosha`) — Ordered key-value map (deterministic printing)
7. **Function / Closure** (`kelsa`) — First-class lexical closures with mutable captured cells

## 5. Operators & Precedence (Lowest to Highest)

1. `athava` / `ಅಥವಾ` (short-circuit OR)
2. `mattu` / `ಮತ್ತು` (short-circuit AND)
3. `alla` / `ಅಲ್ಲ` (unary NOT)
4. `==`, `!=`, `<`, `<=`, `>`, `>=`
5. `+`, `-`
6. `*`, `/`, `%`
7. Unary `-`
8. Postfix call `fn(...)` and indexing `target[index]`

Assignment supports `=`, `+=`, `-=`, and index assignment `target[index] = value`.

## 6. Bytecode VM Overview

Programs compile to compact big-endian bytecode instructions (`OpConstant`, `OpAdd`, `OpJumpIfFalse`, `OpClosure`, `OpCall`, `OpMakeIter`, `OpIterNext`, etc.) inspectable with:
```bash
namma disasm examples/kannada/04_factorial.nk
```
Every instruction carries a source `(Line, Col)` span for accurate runtime error reporting. The VM enforces both a recursion depth limit (512 frames) and an execution step guard (default 200,000 steps) to safely stop accidental infinite loops.

## 7. Standard Library

| Kanglish | Kannada | Signature | Description |
|---|---|---|---|
| `helu` | `ಹೇಳು` | `helu(...args)` | Prints values separated by spaces |
| `kelu` | `ಕೇಳು` | `kelu(prompt?)` | Reads a line of input |
| `udda` | `ಉದ್ದ` | `udda(value)` | Akshara-aware string length, list/dict size |
| `shreni` | `ಶ್ರೇಣಿ` | `shreni(stop)` / `shreni(start, stop, step?)` | Generates numeric list (max 100,000) |
| `sankhye` | `ಸಂಖ್ಯೆ` | `sankhye(value)` | Parses number (supports `೦`–`೯`) |
| `pada` | `ಪದ` | `pada(value)` | Converts value to string |
| `vidha` | `ವಿಧ` | `vidha(value)` | Returns type name |
| `serisu` | `ಸೇರಿಸು` | `serisu(list, item)` | Appends item and returns new length |
| `tege` | `ತೆಗೆ` | `tege(list, index?)` | Removes and returns last (or indexed) item |
| `purnanka` | `ಪೂರ್ಣಾಂಕ` | `purnanka(num)` | Truncates number toward zero |
| `dodda` | `ದೊಡ್ಡ` | `dodda(list \| ...args)` | Returns maximum |
| `chikka` | `ಚಿಕ್ಕ` | `chikka(list \| ...args)` | Returns minimum |
| `motta` | `ಮೊತ್ತ` | `motta(list)` | Returns sum of numbers in a list |
| `vibhajisu` | `ವಿಭಜಿಸು` | `vibhajisu(str, sep?)` | Splits string by whitespace or separator into a list |
| `jodisu` | `ಜೋಡಿಸು` | `jodisu(list, sep?)` | Joins list items into a string (default separator `""`) |
| `badalisu` | `ಬದಲಿಸು` | `badalisu(str, old, new)` | Replaces all occurrences of `old` with `new` |
| `ultha` | `ಉಲ್ಟಾ` | `ultha(str \| list)` | Reverses string by Kannada akshara graphemes or returns a reversed copy of a list |
| `kramabaddha` | `ಕ್ರಮಬದ್ಧ` | `kramabaddha(list)` | Returns a sorted copy of a list of numbers or strings |
| `yadrichhika` | `ಯಾದೃಚ್ಛಿಕ` | `yadrichhika(min, max)` | Returns a random integer in `[min, max]` inclusive |

## 8. Script Converter & Language Server (`v0.2`)

### 8.1 Script Converter (`namma convert`)
Converts keywords, literals, and built-in function names between Kannada Unicode (`--to kn`) and Romanized Kanglish (`--to kanglish`), preserving 1:1 aliases (e.g., `karya` ↔ `ಕಾರ್ಯ`, `illadidre` ↔ `ಇಲ್ಲದಿದ್ದರೆ`), comments, strings, whitespace, and user identifiers.
- Supports optional numeral conversion via `--digits keep|kn|ascii`.
- Supports `--stdin` (read from stdin) and `--write` (update file in place).
- Known limitation: a user variable named identically to a built-in (e.g., `pada`) is also converted because conversion operates on tokens without scope analysis.

### 8.2 Language Server (`namma lsp`)
A zero-dependency JSON-RPC 2.0 LSP server over stdio (`Content-Length` framing) providing:
- Live bilingual diagnostics (`initializationOptions.errorLanguage`: `both` | `kn` | `en`) with accurate UTF-16 ranges for Kannada lines
- Dual-script completion (type Kanglish like `helu` to pick Kannada `ಹೇಳು`, plus user functions/variables)
- Bilingual hover docs and signature help backed by the shared `internal/docs` catalog
- Document outline (`documentSymbol`) and same-file go-to-definition (`definition`)

### 8.3 Shared Catalog & Anti-Drift Guard
All keywords, literals, and built-ins are documented in `internal/docs/catalog.go`, guarded by `internal/docs/catalog_test.go` so `token`, `compiler`, and the VS Code TextMate grammar stay in sync.
