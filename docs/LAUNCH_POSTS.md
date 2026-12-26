# Launch Post Templates — Namma Kannada (`ನಮ್ಮ ಕನ್ನಡ`)

Ready-to-copy announcements for sharing **Namma Kannada** and attracting early contributors.  
*(Tip: attach a 15–20 second screen recording showing `helu` → `ಹೇಳು` autocomplete, ▶ Run, and Convert to Kannada/Kanglish — posts with video perform far better!)*

---

## 1. LinkedIn

```text
I built and open-sourced Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) — a standalone programming language for Kannada speakers. 🟡🔴

Why?
Learning to code is hard enough without also translating every keyword and error message in your head. Most "regional coding languages" are fragile find-and-replace wrappers over Node.js or Python.

So I built a real, zero-dependency toolchain in pure Go:
✅ Dual-script by design — write native Kannada Unicode (ಕನ್ನಡ) OR Kanglish (helu / ಹೇಳು), both compile to the exact same bytecode
✅ Akshara-aware Kannada Unicode — ಉದ್ದ("ಕನ್ನಡ") returns 3 (not 5 UTF-16 code units!) and supports Kannada numerals (೦–೯)
✅ Custom Bytecode Compiler + Stack-Based VM — closures, recursion, infinite-loop guard, and `namma disasm`
✅ Zero-install WebAssembly playground — runs 100% in the browser
✅ VS Code extension + Go LSP (`namma lsp`) — live bilingual error squiggles, Kanglish → Kannada autocomplete (no Kannada keyboard needed!), hover docs, snippets, and one-click script conversion

Try it in your browser (no install): https://raipavan.github.io/Kannada_lan/
Source code (MIT): https://github.com/raipavan/Kannada_lan

Looking for contributors! We have 11 `good first issue` tasks open — from polishing Kannada error messages (no Go needed!) and adding `.nk` examples to string interpolation and slicing in the bytecode VM.

If you're a Karnataka developer, student, educator, or Go/compiler enthusiast — come build with us! 🙌

#Kannada #Karnataka #OpenSource #Golang #Compilers #ProgrammingLanguages #VSCode #India
```

---

## 2. X / Twitter (Short Thread)

**Tweet 1:**
```text
I open-sourced Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) 🟡🔴

A standalone, zero-dependency programming language in Go with its own bytecode VM, WebAssembly playground, and VS Code LSP.

Write in native Kannada OR Kanglish — both run identically:

Repo: https://github.com/raipavan/Kannada_lan
Try live: https://raipavan.github.io/Kannada_lan/
```

**Tweet 2:**
```text
Same program, two scripts:

ಕಾರ್ಯ factorial(n):
    ಒಂದುವೇಳೆ n <= ೧:
        ವಾಪಸ್ ೧
    ಇಲ್ಲದಿದ್ದರೆ:
        ವಾಪಸ್ n * factorial(n - ೧)

ಹೇಳು(factorial(೫))  # 120

And in Kanglish:
karya factorial(n):
    ondvele n <= 1:
        vapas 1
    illadidre:
        vapas n * factorial(n - 1)

helu(factorial(5))  # 120
```

**Tweet 3:**
```text
What's inside v0.2:
• Pure Go stdlib-only bytecode compiler + stack VM (`namma disasm`)
• Kannada akshara-aware `udda("ಕನ್ನಡ") == 3` & `ultha("ಕನ್ನಡ") == "ಡನ್ನಕ"`
• `namma lsp` (Kanglish → Kannada autocomplete, bilingual hover, UTF-16 Kannada diagnostics)
• Lossless `namma convert --to kn|kanglish`
• 20 snippets & bundled VS Code extension (.vsix)
```

**Tweet 4:**
```text
Want to make your first open-source PR?
We have 11 starter issues open — from Kannada error message polish (no Go required) to slicing & string interpolation in the VM:

https://github.com/raipavan/Kannada_lan/blob/main/docs/GOOD_FIRST_ISSUES.md

Stars, feedback, and PRs welcome!
```

---

## 3. Reddit (`r/developersIndia`, `r/bengaluru`, `r/golang`)

**Title:** `I built Namma Kannada — an open-source standalone programming language (Go bytecode VM + WASM playground + VS Code LSP) for coding in Kannada & Kanglish`

```text
Hey everyone! I built and open-sourced **Namma Kannada (ನಮ್ಮ ಕನ್ನಡ)** — a beginner-friendly, Python-like programming language aimed at Kannada-speaking students and learners.

Instead of doing a regex transpiler over Python/JS, it's a standalone Go runtime (zero external dependencies) with its own lexer, recursive-descent parser, bytecode compiler, and stack-based VM.

**Highlights:**
- **Dual-script & lossless converter:** Write in Kannada Unicode (`ಕನ್ನಡ`) or Kanglish (`ondvele`/`ಒಂದುವೇಳೆ`, `helu`/`ಹೇಳು`), and convert whole files back and forth via `namma convert --to kn|kanglish` without touching strings or comments.
- **Proper Kannada Unicode:** Canonical matra normalization across IMEs, Kannada numerals (`೦–೯`), and akshara-aware graphemes (`udda("ಕನ್ನಡ") == 3`, `ultha("ಕನ್ನಡ") == "ಡನ್ನಕ"`).
- **Custom Bytecode VM:** Closures with mutable captured cells, recursion, step-limit infinite-loop guard, and `namma disasm`.
- **Go LSP (`namma lsp`) + VS Code extension:** Dependency-free JSON-RPC 2.0 server with live bilingual diagnostics (accurate UTF-16 column mapping on Kannada text!), Kanglish → Kannada autocomplete (type `helu`, pick `ಹೇಳು` — no Kannada keyboard needed), hover docs, signature help, and go-to-definition.
- **Zero-install WASM playground:** Runs the exact same compiler/VM in the browser via WebAssembly.

**Links:**
- GitHub (MIT): https://github.com/raipavan/Kannada_lan
- Browser Playground: https://raipavan.github.io/Kannada_lan/
- Good First Issues: https://github.com/raipavan/Kannada_lan/blob/main/docs/GOOD_FIRST_ISSUES.md

Would love feedback on the VM design, Kannada keyword choices (spoken vs. formal), and error message phrasing. We have 11 `good first issue` tasks open if you'd like to contribute!
```

---

## 4. Hacker News (`Show HN`)

**Title:** `Show HN: Namma Kannada – A standalone Go bytecode VM and LSP for Kannada/Kanglish`

**URL:** `https://github.com/raipavan/Kannada_lan`

**First comment:**
```text
Hi HN — I built Namma Kannada, an open-source, beginner-friendly programming language written in pure Go (stdlib only) so Kannada-speaking students can learn programming in either native Kannada Unicode or Romanized Kanglish.

A few technical details that might be interesting:
- Dual-script tokens map to the same AST and stack-based bytecode VM (inspectable via `namma disasm`), with closures using boxed mutable cells and a step-limit guard for safe browser execution.
- Kannada Unicode handling avoids common UTF-16 pitfalls: `udda("ಕನ್ನಡ")` returns 3 aksharas (not 5 UTF-16 code units), `ultha("ಕನ್ನಡ")` reverses by grapheme cluster (`"ಡನ್ನಕ"`), and the hand-written LSP server maps grapheme columns to 0-based UTF-16 offsets so red squiggles land accurately on Kannada lines.
- A single `internal/docs` catalog drives hover docs, signature help, lossless script conversion (`namma convert`), and an anti-drift unit test against the lexer, compiler built-ins, and VS Code TextMate grammar.
- The exact same compiler/VM compiles to WebAssembly for the playground: https://raipavan.github.io/Kannada_lan/

Feedback on the compiler/LSP design or Kannada phrasing is very welcome!
```
