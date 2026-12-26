# Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) — VS Code Extension

Full IDE support for **Namma Kannada** (`.nk`), the dual-script **Kanglish** and **Kannada (ಕನ್ನಡ)** programming language built to make learning to code intuitive and joyful.

- **Online Playground:** https://raipavan.github.io/Kannada_lan/
- **GitHub Repository:** https://github.com/raipavan/Kannada_lan

## Features

- **Syntax Highlighting & Language Config** — Dual-script highlighting for Kanglish and Kannada Unicode keywords, operators, numerals (`0-9` and `೦-೯`), strings, comments, and all 19 built-ins, plus auto-closing pairs and Python-style `:` indentation.
- **Language Server (LSP)** — Connects automatically to `namma lsp` for live bilingual diagnostics and IDE intelligence with configurable error language (`both`, `kn`, or `en`).
- **One-Click Runner** — Run the active `.nk` file from the editor title play button, the status bar (`▶ Namma`), Command Palette, or `Ctrl+Alt+N` (`Cmd+Alt+N` on macOS).
- **Bytecode Disassembler** — Inspect compiled Namma VM bytecode side-by-side (`Namma: Show Bytecode`).
- **Dual-Script Conversion** — Convert an entire `.nk` file between Kanglish and Kannada Unicode script in one click (`namma convert`).
- **20 Bilingual Code Snippets** — Beginner-friendly templates for `ondvele`/`ಒಂದುವೇಳೆ`, `iruvavaregu`/`ಇರುವವರೆಗೆ`, `prati_shreni`/`ಪ್ರತಿ_ಶ್ರೇಣಿ`, `kelsa`/`ಕೆಲಸ`, `patti`/`ಪಟ್ಟಿ`, `nighantu`/`ನಿಘಂಟು`, a number guessing game, and more.

> **Demo Preview**
>
> ![Running Namma Kannada in VS Code — Demo GIF placeholder](https://raipavan.github.io/Kannada_lan/assets/vscode-demo.gif)
>
> ![Switching between Kanglish and Kannada script — GIF placeholder](https://raipavan.github.io/Kannada_lan/assets/vscode-convert.gif)

## Commands

| Command | Title | Shortcut / Location |
| --- | --- | --- |
| `namma.run` | **Namma: Run File** | `Ctrl+Alt+N` / `Cmd+Alt+N`, Editor Title Bar, Status Bar |
| `namma.showBytecode` | **Namma: Show Bytecode** | Editor Context Menu, Command Palette |
| `namma.convertToKannada` | **Namma: Convert to Kannada Script (ಕನ್ನಡ)** | Editor Context Menu, Command Palette |
| `namma.convertToKanglish` | **Namma: Convert to Kanglish** | Editor Context Menu, Command Palette |
| `namma.openPlayground` | **Namma: Open Playground** | Command Palette |

## Extension Settings

| Setting | Default | Description |
| --- | --- | --- |
| `namma.path` | `""` | Custom path to the `namma` / `namma.exe` CLI binary. When empty, the extension uses its bundled platform binary, falling back to `namma` on `PATH`. |
| `namma.errorLanguage` | `"both"` | Diagnostic language: `"both"` (bilingual), `"kn"` (Kannada only), or `"en"` (English only). |
| `namma.trace.server` | `"off"` | Trace LSP traffic (`"off"`, `"messages"`, or `"verbose"`). |

## Binary Resolution Order

When starting the language server or running commands, the extension searches for the Namma Kannada CLI in order:

1. Custom path specified in `namma.path` (if set and the file exists).
2. Bundled platform binary at `bin/<platform>-<arch>/namma` (or `namma.exe` on Windows).
3. `namma` on your system `PATH`.

If no binary is found, you'll see a friendly prompt with shortcuts to open settings or launch the zero-install [Online Playground](https://raipavan.github.io/Kannada_lan/).

## Example Snippets

Type either the Kanglish or Kannada prefix in any `.nk` file and press `Tab`:

- `helu` / `ಹೇಳು` — Print output
- `ondvele` / `ಒಂದುವೇಳೆ` — `if` block
- `ondvele_illandre` / `ಒಂದುವೇಳೆ_ಇಲ್ಲಂದ್ರೆ` — `if / else` block
- `ondvele_athava` / `ಒಂದುವೇಳೆ_ಅಥವಾ` — `if / elif / else` chain
- `iruvavaregu` / `ಇರುವವರೆಗೆ` — `while` loop
- `prati_shreni` / `ಪ್ರತಿ_ಶ್ರೇಣಿ` — `for` loop with `shreni()`
- `kelsa` / `ಕೆಲಸ` — Function definition
- `uhisu_ata` / `ಊಹೆ_ಆಟ` — Complete number guessing game

## Development

```bash
cd extensions/vscode-namma-kannada
npm install
npm run compile
```

Press `F5` in VS Code to launch an Extension Development Host window.

### Packaging

```bash
npm run compile
npx vsce package
code --install-extension namma-kannada-0.2.0.vsix
```

## License

[MIT](LICENSE)
