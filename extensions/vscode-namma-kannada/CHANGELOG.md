# Changelog

All notable changes to the **Namma Kannada (ನಮ್ಮ ಕನ್ನಡ)** VS Code extension will be documented in this file.

## [0.2.0] - 2026-12-26

### Added
- Built-in **Language Server Protocol (LSP)** client (`vscode-languageclient`) launching `namma lsp` with configurable `namma.errorLanguage` (`both`, `kn`, `en`) and `namma.trace.server`.
- Smart binary resolution: `namma.path` setting → bundled platform binary (`bin/<platform>-<arch>/namma`) → `namma` on `PATH`.
- One-click **Run File** (`namma.run`, `Ctrl+Alt+N` / `Cmd+Alt+N`, editor title play button, and status bar item) with PowerShell, `cmd.exe`, and POSIX shell quoting.
- **Show Bytecode** (`namma.showBytecode`) command displaying `namma disasm` output side-by-side.
- Dual-script converters: **Convert to Kannada Script (ಕನ್ನಡ)** (`namma.convertToKannada`) and **Convert to Kanglish** (`namma.convertToKanglish`) via `namma convert --stdin`.
- **Open Playground** (`namma.openPlayground`) command linking directly to https://raipavan.github.io/Kannada_lan/.
- **20 beginner-friendly code snippets** with both Kanglish and Kannada prefixes (`snippets/namma.code-snippets`).
- Extension icon (`icons/namma-icon.png`), esbuild bundling pipeline, and TypeScript configuration.
- Automated multi-platform VSIX packaging and publishing workflow (`.github/workflows/extension.yml`) for `win32-x64`, `linux-x64`, `linux-arm64`, `darwin-x64`, and `darwin-arm64`.

## [0.1.0]

### Added
- Initial release with `.nk` file association, dual-script TextMate grammar, and language configuration.
