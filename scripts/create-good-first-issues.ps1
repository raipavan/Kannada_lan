# Seeds labels and all 11 starter issues from docs/GOOD_FIRST_ISSUES.md on raipavan/Kannada_lan.
# Usage:
#   $env:GITHUB_TOKEN = "ghp_your_token_here"
#   .\scripts\create-good-first-issues.ps1

param(
    [string]$Owner = "raipavan",
    [string]$Repo = "Kannada_lan",
    [switch]$DryRun
)

$ErrorActionPreference = "Stop"

if (-not $DryRun -and [string]::IsNullOrWhiteSpace($env:GITHUB_TOKEN)) {
    throw "Set `$env:GITHUB_TOKEN (repo scope) before running this script, or pass -DryRun to preview."
}

$baseUrl = "https://api.github.com/repos/$Owner/$Repo"
$headers = @{
    "Accept"               = "application/vnd.github+json"
    "X-GitHub-Api-Version" = "2022-11-28"
}
if (-not $DryRun) {
    $headers["Authorization"] = "Bearer $($env:GITHUB_TOKEN)"
}

$labels = @(
    @{ name = "good first issue"; color = "7057ff"; description = "Good for newcomers making their first PR" },
    @{ name = "help wanted";      color = "008672"; description = "Extra attention is needed" },
    @{ name = "kannada";          color = "f59e0b"; description = "Kannada language wording, examples, or docs" },
    @{ name = "v0.3";             color = "1d76db"; description = "Planned for the v0.3 release" }
)

$issues = @(
    @{
        title  = "Review and polish Kannada error message phrasing"
        labels = @("good first issue", "help wanted", "kannada")
        body   = @"
**Estimate:** 15–30 min
**Files:** ``internal/lexer/lexer.go``, ``internal/parser/parser.go``, ``internal/compiler/compiler.go``, ``internal/vm/vm.go``, ``internal/vm/builtins.go``, ``internal/diag/error.go``

Read through ``KnMessage`` strings across the diagnostics and make them even clearer, more natural, and beginner-friendly for Kannada school students (keeping ``EnMessage`` aligned).

**Acceptance criteria:**
- Spelling, grammar, and terminology are consistent (e.g., ``ಸಾಲು``, ``ಪಟ್ಟಿ``, ``ಶಬ್ದಕೋಶ``).
- No error changes its ``Kind``, ``Line``, or ``Col``.
- ``go test -v ./...`` passes.
"@
    },
    @{
        title  = "Add two paired .nk example programs (Kannada + Kanglish)"
        labels = @("good first issue", "help wanted", "kannada")
        body   = @"
**Estimate:** 20–30 min
**Files:** ``examples/kannada/``, ``examples/kanglish/`` (e.g., ``08_fibonacci.nk`` and ``09_palindrome.nk``)

Write two short, fun beginner programs in **both** Kannada Unicode and Romanized Kanglish.

**Acceptance criteria:**
- Both scripts produce identical output via ``namma run``.
- Clear Kannada/Kanglish variable names and short comments.
- Stay well under the VM step guard.
"@
    },
    @{
        title  = "Expand the Kannada introduction and quickstart in README.md"
        labels = @("good first issue", "kannada")
        body   = @"
**Estimate:** 15–20 min
**Files:** ``README.md``

Add a brief Kannada (``ಕನ್ನಡ``) quickstart summary covering how to run a ``.nk`` file, try the online playground, and launch the REPL so Kannada-first learners can get started without reading English first.

**Acceptance criteria:**
- All commands match real CLI flags (``run``, ``repl``, ``disasm``, ``convert``, ``lsp``, ``playground``, ``--error-lang``).
- Markdown renders cleanly with no broken links.
"@
    },
    @{
        title  = "Write a beginner tutorial guide in Kannada for school students"
        labels = @("good first issue", "help wanted", "kannada")
        body   = @"
**Estimate:** 30 min
**Files:** ``docs/TUTORIAL_KN.md`` (new file) + link from ``README.md``

Create a friendly step-by-step guide in Kannada (with brief English terms in parentheses) covering variables, printing, conditionals, loops, and functions.

**Acceptance criteria:**
- Every code snippet is valid ``.nk`` syntax and runs cleanly in the playground or CLI.
- Includes 2–3 small practice exercises at the end.
"@
    },
    @{
        title  = "Add abs / ನಿರಪೇಕ್ಷ or power / ಘಾತ math built-in"
        labels = @("good first issue", "help wanted")
        body   = @"
**Estimate:** 45–60 min
**Files:** ``internal/compiler/compiler.go`` (``BuiltinSpecs``), ``internal/vm/builtins.go``, ``internal/docs/catalog.go``, ``internal/vm/vm_test.go``, ``docs/LANGUAGE_SPEC.md``, ``extensions/vscode-namma-kannada/syntaxes/namma.tmLanguage.json``

Implement a dual-script math helper such as ``power(base, exp)`` / ``ಘಾತ(ಆಧಾರ, ಘಾತಾಂಕ)`` or ``abs(num)`` / ``ನಿರಪೇಕ್ಷ(ಸಂಖ್ಯೆ)`` using Go's ``math`` package.

**Acceptance criteria:**
- Works identically via both Kanglish and Kannada names.
- Wrong argument count or non-numeric argument returns a bilingual ``RuntimeError``.
- Passes ``go test -v ./...`` (including the anti-drift test in ``internal/docs``).
"@
    },
    @{
        title  = "Add list/string contains / ಒಳಗಿದೆ built-in helper"
        labels = @("good first issue", "help wanted")
        body   = @"
**Estimate:** 45–60 min
**Files:** ``internal/compiler/compiler.go``, ``internal/vm/builtins.go``, ``internal/docs/catalog.go``, ``internal/vm/vm_test.go``, ``docs/LANGUAGE_SPEC.md``, ``extensions/vscode-namma-kannada/syntaxes/namma.tmLanguage.json``

Implement a dual-script helper ``contains(list_or_string, target)`` / ``ಒಳಗಿದೆ(ಪಟ್ಟಿ_ಅಥವಾ_ಪದ, ಮೌಲ್ಯ)`` returning ``sari`` or ``tappu``.

**Acceptance criteria:**
- Handles lists and substrings in strings.
- Bilingual error on wrong argument count or unsupported type.
- Passes ``go test -v ./...`` (including the anti-drift test in ``internal/docs``).
"@
    },
    @{
        title  = "Add a Dark / Light theme toggle and font-size control in the Playground"
        labels = @("good first issue", "help wanted")
        body   = @"
**Estimate:** 30–45 min
**Files:** ``internal/playground/static/index.html``, ``internal/playground/static/style.css``, ``internal/playground/static/app.js``

Add a clean Dark/Light theme toggle button (and/or ``A-`` / ``A+`` editor font-size control) in the playground toolbar and persist the user's choice in ``localStorage``.

**Acceptance criteria:**
- Strong contrast for both Kannada Unicode (``Noto Sans Kannada``) and monospace code in both themes.
- Preference persists across reloads.
- Responsive layout with zero external dependencies.
"@
    },
    @{
        title  = "Add string and list slicing (s[1:4])"
        labels = @("help wanted", "v0.3")
        body   = @"
**Estimate:** 60 min
**Files:** ``internal/ast/ast.go``, ``internal/parser/parser.go``, ``internal/bytecode/opcode.go``, ``internal/compiler/compiler.go``, ``internal/vm/vm.go``, ``docs/LANGUAGE_SPEC.md``

Support Python-style slice expressions ``target[start:end]`` (including omitted start/end like ``s[:3]``, ``s[2:]``) on strings and lists.

**Acceptance criteria:**
- String slicing respects Kannada akshara boundaries via ``internal/textutil``.
- Negative indices match existing indexing rules.
- Parser and VM tests pass (``go test -v ./...``).
"@
    },
    @{
        title  = "Add the exponentiation operator (**)"
        labels = @("help wanted", "v0.3")
        body   = @"
**Estimate:** 45–60 min
**Files:** ``internal/token/token.go``, ``internal/lexer/lexer.go``, ``internal/parser/parser.go``, ``internal/bytecode/opcode.go``, ``internal/compiler/compiler.go``, ``internal/vm/vm.go``, ``docs/LANGUAGE_SPEC.md``

Lex ``**`` as its own token, parse it right-associatively with higher precedence than ``*``/``/``/``%`` (``2 ** 3 ** 2 == 512``), emit a dedicated opcode, and evaluate with ``math.Pow``.

**Acceptance criteria:**
- Precedence and right-associativity tests pass.
- Non-numeric operands return a bilingual ``RuntimeError``.
- ``namma disasm`` prints the new opcode cleanly.
"@
    },
    @{
        title  = "Add constant folding or expand bytecode compiler unit tests"
        labels = @("good first issue", "help wanted")
        body   = @"
**Estimate:** 45–60 min
**Files:** ``internal/compiler/compiler.go``, ``internal/compiler/compiler_test.go``

Either (a) fold simple constant numeric/boolean expressions at compile time without changing division-by-zero behavior, or (b) add table-driven compiler tests for closures, loops with ``nillisu``/``munduvari``, and nested ``ondvele``/``athava_ondvele``/``illandre`` blocks.

**Acceptance criteria:**
- Existing VM and runtime error semantics remain unchanged.
- ``go test -v ./...`` passes.
"@
    },
    @{
        title  = 'Add string interpolation ("ನಮಸ್ಕಾರ {ಹೆಸರು}")'
        labels = @("help wanted", "v0.3")
        body   = @"
**Estimate:** 60–90 min
**Files:** ``internal/lexer/lexer.go``, ``internal/parser/parser.go``, ``internal/compiler/compiler.go``, ``internal/vm/vm_test.go``, ``docs/LANGUAGE_SPEC.md``

Support embedded ``{expr}`` expressions inside double-quoted strings (desugaring to string concatenation + ``pada()``), with ``{{`` and ``}}`` escapes.

**Acceptance criteria:**
- Works with both Kannada and Kanglish identifiers and expressions inside ``{...}``.
- Unclosed ``{`` returns a clear bilingual error.
- All existing tests and ``internal/convert`` round-trip tests pass.
"@
    }
)

if ($DryRun) {
    Write-Host "DRY RUN: Would ensure $($labels.Count) labels and up to $($issues.Count) issues on $Owner/$Repo"
    foreach ($i in $issues) {
        Write-Host ("  - [{0}] {1}" -f ($i.labels -join ", "), $i.title)
    }
    exit 0
}

# Ensure labels exist
foreach ($label in $labels) {
    $body = $label | ConvertTo-Json -Compress
    try {
        Invoke-RestMethod -Method Post -Uri "$baseUrl/labels" -Headers $headers -ContentType "application/json; charset=utf-8" -Body $body | Out-Null
        Write-Host "Created label: $($label.name)"
    } catch {
        if ($_.Exception.Response.StatusCode.value__ -eq 422) {
            Write-Host "Label already exists: $($label.name)"
        } else {
            throw
        }
    }
}

# Fetch existing open issue titles to avoid duplicates
$existingTitles = @{}
$existing = Invoke-RestMethod -Method Get -Uri "$baseUrl/issues?state=all&per_page=100" -Headers $headers
foreach ($item in $existing) {
    $existingTitles[$item.title] = $true
}

foreach ($issue in $issues) {
    if ($existingTitles.ContainsKey($issue.title)) {
        Write-Host "Skipping existing issue: $($issue.title)"
        continue
    }
    $jsonBytes = [System.Text.Encoding]::UTF8.GetBytes(($issue | ConvertTo-Json -Depth 5))
    $created = Invoke-RestMethod -Method Post -Uri "$baseUrl/issues" -Headers $headers -ContentType "application/json; charset=utf-8" -Body $jsonBytes
    Write-Host "Created #$($created.number): $($created.title)"
}

Write-Host "Done! View issues at: https://github.com/$Owner/$Repo/issues"
