# Namma Kannada (ನಮ್ಮ ಕನ್ನಡ) — VS Code Extension

Language support for **Namma Kannada** (`.nk`), a dual-script Kanglish and Kannada programming language.

Repository: https://github.com/raipavan/Kannada_lan

## Features

- File association for `.nk` files (`Namma Kannada`, `namma`, `ನಮ್ಮ ಕನ್ನಡ`)
- Dual-script syntax highlighting for Kanglish and Kannada Unicode:
  - Control flow & structure keywords (`idu`/`ಇದು`, `ondvele`/`ಒಂದುವೇಳೆ`, `aadre`/`ಆದರೆ`, `athava_ondvele`/`ಅಥವಾ_ಒಂದುವೇಳೆ`, `illandre`/`ಇಲ್ಲಂದ್ರೆ`, `illadidre`/`ಇಲ್ಲದಿದ್ದರೆ`, `iruvavaregu`/`ಇರುವವರೆಗೆ`, `prati`/`ಪ್ರತಿ`, `olage`/`ಒಳಗೆ`, `kelsa`/`ಕೆಲಸ`, `karya`/`ಕಾರ್ಯ`, `vapas`/`ವಾಪಸ್`, `nillisu`/`ನಿಲ್ಲಿಸು`, `munduvari`/`ಮುಂದುವರಿ`)
  - Logical operators (`mattu`/`ಮತ್ತು`, `athava`/`ಅಥವಾ`, `alla`/`ಅಲ್ಲ`)
  - Boolean & null literals (`sari`/`ಸರಿ`, `nija`/`ನಿಜ`, `tappu`/`ತಪ್ಪು`, `sullu`/`ಸುಳ್ಳು`, `khali`/`ಖಾಲಿ`)
  - All 19 built-in functions (`helu`/`ಹೇಳು`, `kelu`/`ಕೇಳು`, `udda`/`ಉದ್ದ`, `shreni`/`ಶ್ರೇಣಿ`, `sankhye`/`ಸಂಖ್ಯೆ`, `pada`/`ಪದ`, `vidha`/`ವಿಧ`, `serisu`/`ಸೇರಿಸು`, `tege`/`ತೆಗೆ`, `purnanka`/`ಪೂರ್ಣಾಂಕ`, `dodda`/`ದೊಡ್ಡ`, `chikka`/`ಚಿಕ್ಕ`, `motta`/`ಮೊತ್ತ`, `vibhajisu`/`ವಿಭಜಿಸು`, `jodisu`/`ಜೋಡಿಸು`, `badalisu`/`ಬದಲಿಸು`, `ultha`/`ಉಲ್ಟಾ`, `kramabaddha`/`ಕ್ರಮಬದ್ಧ`, `yadrichhika`/`ಯಾದೃಚ್ಛಿಕ`)
  - Function definition names after `kelsa`/`karya`/`ಕೆಲಸ`/`ಕಾರ್ಯ`
  - ASCII (`0-9`) and Kannada (`೦-೯`) numerals, including decimals
  - Single- and double-quoted strings with escapes (`\n`, `\t`, `\\`, `\"`, `\'`)
  - `#` line comments and operators (`==`, `!=`, `<=`, `>=`, `+=`, `-=`, `+`, `-`, `*`, `/`, `%`, `<`, `>`, `=`)
- Language configuration: `#` comment toggling, bracket matching/auto-closing, surrounding pairs, and Python-like `:` indentation rules.

## Local Testing in VS Code

### Option 1: Extension Development Host (`F5`)

1. Open `extensions/vscode-namma-kannada` in VS Code.
2. Press `F5` to launch a new **Extension Development Host** window.
3. Open or create any `.nk` file to verify syntax highlighting and indentation.

### Option 2: Install Locally into `~/.vscode/extensions/`

Copy the extension directory into your local VS Code extensions folder:

**macOS / Linux:**
```bash
cp -r extensions/vscode-namma-kannada ~/.vscode/extensions/namma-kannada
```

**Windows (PowerShell):**
```powershell
Copy-Item -Recurse -Force "extensions/vscode-namma-kannada" "$env:USERPROFILE\.vscode\extensions\namma-kannada"
```

Reload VS Code (`Ctrl+Shift+P` / `Cmd+Shift+P` -> **Developer: Reload Window**).

## Packaging & Publishing with `@vscode/vsce`

Install `vsce` (if not already installed):

```bash
npm install -g @vscode/vsce
```

Package a `.vsix` file from inside `extensions/vscode-namma-kannada`:

```bash
cd extensions/vscode-namma-kannada
vsce package
```

You can install the generated `.vsix` locally:

```bash
code --install-extension namma-kannada-0.1.0.vsix
```

To publish to the VS Code Marketplace:

```bash
vsce login namma-kannada
vsce publish
```

## License

MIT
