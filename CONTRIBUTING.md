# Contributing to Namma Kannada | ನಮ್ಮ ಕನ್ನಡಕ್ಕೆ ಕೊಡುಗೆ ನೀಡಿ

Thank you for helping build a standalone, open-source programming language for Kannada speakers!

Looking for a place to start? Check out **[docs/GOOD_FIRST_ISSUES.md](docs/GOOD_FIRST_ISSUES.md)** for 10 beginner-to-VM starter tasks.

## Prerequisites
- Go 1.23+ (zero external packages required)

## Development Workflow

```bash
git clone https://github.com/raipavan/Kannada_lan.git
cd Kannada_lan
go test -v ./...
```

On Windows, build both the WebAssembly playground engine and the standalone executable:
```powershell
.\build.ps1
```

On macOS / Linux:
```bash
go build -ldflags="-s -w" -o namma ./cmd/namma
./namma run examples/kannada/01_namaskara.nk
```

## Pull Request Checklist
1. `go test -v ./...` passes completely.
2. No external dependencies added unnecessarily — keep the core standard-library-only.
3. Keep all error messages bilingual (`KnMessage` and `EnMessage`).
4. Add new keywords and built-in functions in **both** Kanglish and Kannada Unicode, and update `docs/LANGUAGE_SPEC.md`.
5. Add unit/VM tests for any lexer, parser, compiler, or VM change.

When opening a PR, please complete the checklist in `.github/PULL_REQUEST_TEMPLATE.md`.

## Community & Conduct
- Browse open issues: https://github.com/raipavan/Kannada_lan/issues
- Try the live playground: https://raipavan.github.io/Kannada_lan/
- Follow our [Code of Conduct](CODE_OF_CONDUCT.md).
