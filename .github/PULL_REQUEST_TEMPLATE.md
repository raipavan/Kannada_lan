## Summary | ಸಾರಾಂಶ

<!-- Briefly describe what this PR changes and why. -->

Fixes #

## Type of Change

- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature / keyword / stdlib function
- [ ] Documentation or `.nk` examples
- [ ] Playground / WebAssembly / VS Code extension
- [ ] CI / tooling / refactor

## Checklist | ಪರಿಶೀಲನಾ ಪಟ್ಟಿ

- [ ] **Tests pass**: `go test -v ./...` passes locally (and new tests are added for lexer, parser, compiler, or VM changes).
- [ ] **Dual-script support**: Any new keyword or built-in function works in **both** Romanized Kanglish and Kannada Unicode (`ಕನ್ನಡ`).
- [ ] **Bilingual error messages**: Any new or updated error provides both `KnMessage` (Kannada) and `EnMessage` (English) via `internal/diag`.
- [ ] **Docs & examples updated**: `docs/LANGUAGE_SPEC.md`, `README.md`, or paired `.nk` examples (`examples/kanglish/` & `examples/kannada/`) are updated if behavior changed.
- [ ] **Zero unnecessary dependencies**: No external Go packages were added (`go.mod` remains standard-library-only unless discussed in an issue first).

## How to Test | ಪರೀಕ್ಷಿಸುವ ವಿಧಾನ

```bash
go test -v ./...
```

<!-- If applicable, paste sample `.nk` snippet or output here. -->
