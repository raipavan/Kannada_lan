import { execFile, spawn } from "child_process";
import * as fs from "fs";
import * as path from "path";
import * as vscode from "vscode";
import {
  LanguageClient,
  LanguageClientOptions,
  ServerOptions,
} from "vscode-languageclient/node";

const LANGUAGE_ID = "namma-kannada";
const TERMINAL_NAME = "Namma Kannada";
const PLAYGROUND_URL = "https://raipavan.github.io/Kannada_lan/";

type ErrorLang = "both" | "kn" | "en";
type ConvertTarget = "kn" | "kanglish";

let client: LanguageClient | undefined;
let statusBarItem: vscode.StatusBarItem | undefined;
let outputChannel: vscode.OutputChannel | undefined;
let missingBinaryNotified = false;

function getConfig(): vscode.WorkspaceConfiguration {
  return vscode.workspace.getConfiguration("namma");
}

function getErrorLanguage(): ErrorLang {
  const value = getConfig().get<string>("errorLanguage", "both");
  if (value === "kn" || value === "en" || value === "both") {
    return value;
  }
  return "both";
}

function getBundledBinaryPath(context: vscode.ExtensionContext): string {
  const exeName = process.platform === "win32" ? "namma.exe" : "namma";
  return path.join(
    context.extensionPath,
    "bin",
    `${process.platform}-${process.arch}`,
    exeName
  );
}

/**
 * Resolves the Namma Kannada CLI binary in priority order:
 * 1. User setting `namma.path` (if non-empty and exists)
 * 2. Bundled platform binary inside `<extension>/bin/<platform>-<arch>/namma(.exe)`
 * 3. Fallback to `"namma"` on `PATH`
 */
function resolveNammaBinary(context: vscode.ExtensionContext): {
  command: string;
  source: "setting" | "bundled" | "path";
} {
  const configured = getConfig().get<string>("path", "").trim();
  if (configured.length > 0) {
    const resolved = path.resolve(configured);
    if (fs.existsSync(resolved)) {
      return { command: resolved, source: "setting" };
    }
    void vscode.window.showWarningMessage(
      `namma.path ಫೈಲ್ ಸಿಗಲಿಲ್ಲ / Configured namma.path not found: ${configured}. Falling back to bundled binary or PATH.`
    );
  }

  const bundled = getBundledBinaryPath(context);
  if (fs.existsSync(bundled)) {
    return { command: bundled, source: "bundled" };
  }

  return { command: "namma", source: "path" };
}

function showMissingBinaryWarning(binary: string): void {
  if (missingBinaryNotified) {
    return;
  }
  missingBinaryNotified = true;
  void vscode.window
    .showWarningMessage(
      `Namma Kannada CLI ('${binary}') ಸಿಗಲಿಲ್ಲ / binary not found. Install 'namma' on PATH, set 'namma.path', or try the online playground.`,
      "Open Playground",
      "Open Settings"
    )
    .then((choice) => {
      if (choice === "Open Playground") {
        void vscode.env.openExternal(vscode.Uri.parse(PLAYGROUND_URL));
      } else if (choice === "Open Settings") {
        void vscode.commands.executeCommand(
          "workbench.action.openSettings",
          "namma.path"
        );
      }
    });
}

function isBinaryAvailable(binary: string): Promise<boolean> {
  return new Promise((resolve) => {
    execFile(binary, ["version"], { timeout: 5000 }, (err) => {
      if (!err) {
        resolve(true);
        return;
      }
      const code = (err as NodeJS.ErrnoException).code;
      resolve(code !== "ENOENT");
    });
  });
}

function escapePowerShellSingleQuoted(value: string): string {
  return value.replace(/'/g, "''");
}

function escapePosixSingleQuoted(value: string): string {
  return value.replace(/'/g, "'\\''");
}

function detectShellKind(terminal: vscode.Terminal): "powershell" | "cmd" | "posix" {
  const opts = terminal.creationOptions;
  let shellPath = "";
  if ("shellPath" in opts && typeof opts.shellPath === "string") {
    shellPath = opts.shellPath;
  } else {
    shellPath = vscode.env.shell;
  }
  const lower = shellPath.toLowerCase();
  const base = path.basename(lower);

  if (base === "cmd" || base === "cmd.exe") {
    return "cmd";
  }
  if (base.includes("powershell") || base.includes("pwsh")) {
    return "powershell";
  }
  if (
    base.includes("bash") ||
    base.includes("zsh") ||
    base === "sh" ||
    base === "sh.exe" ||
    base.includes("fish") ||
    base.includes("dash")
  ) {
    return "posix";
  }
  return process.platform === "win32" ? "powershell" : "posix";
}

function buildRunCommand(
  terminal: vscode.Terminal,
  binary: string,
  filePath: string,
  errLang: ErrorLang
): string {
  const shellKind = detectShellKind(terminal);
  if (shellKind === "powershell") {
    const quotedBin = escapePowerShellSingleQuoted(binary);
    const quotedFile = escapePowerShellSingleQuoted(filePath);
    return `& '${quotedBin}' run '${quotedFile}' --error-lang ${errLang}`;
  }
  if (shellKind === "cmd") {
    return `"${binary}" run "${filePath}" --error-lang ${errLang}`;
  }
  const quotedBin = escapePosixSingleQuoted(binary);
  const quotedFile = escapePosixSingleQuoted(filePath);
  return `'${quotedBin}' run '${quotedFile}' --error-lang ${errLang}`;
}

function getOrCreateTerminal(): vscode.Terminal {
  const existing = vscode.window.terminals.find((t) => t.name === TERMINAL_NAME);
  if (existing) {
    return existing;
  }
  return vscode.window.createTerminal({ name: TERMINAL_NAME });
}

function getActiveNammaEditor(): vscode.TextEditor | undefined {
  const editor = vscode.window.activeTextEditor;
  if (!editor || editor.document.languageId !== LANGUAGE_ID) {
    void vscode.window.showWarningMessage(
      "ದಯವಿಟ್ಟು ಒಂದು .nk ಫೈಲ್ ತೆರೆಯಿರಿ / Please open a Namma Kannada (.nk) file first."
    );
    return undefined;
  }
  return editor;
}

async function ensureSavedFile(document: vscode.TextDocument): Promise<string | undefined> {
  if (document.isUntitled) {
    const saved = await document.save();
    if (!saved || document.isUntitled) {
      void vscode.window.showWarningMessage(
        "ದಯವಿಟ್ಟು ಮೊದಲು ಫೈಲ್ ಉಳಿಸಿ / Please save the .nk file before running this command."
      );
      return undefined;
    }
  } else if (document.isDirty) {
    await document.save();
  }
  return document.uri.fsPath;
}

function updateStatusBar(editor: vscode.TextEditor | undefined): void {
  if (!statusBarItem) {
    return;
  }
  if (editor && editor.document.languageId === LANGUAGE_ID) {
    statusBarItem.show();
  } else {
    statusBarItem.hide();
  }
}

async function startLanguageClient(context: vscode.ExtensionContext): Promise<void> {
  if (client) {
    try {
      await client.stop();
    } catch {
      // Ignore errors while stopping a previous client instance.
    }
    client = undefined;
  }

  const { command } = resolveNammaBinary(context);
  const available = await isBinaryAvailable(command);
  if (!available) {
    showMissingBinaryWarning(command);
    outputChannel?.appendLine(
      `[WARN] Namma Kannada binary '${command}' not found. Language server disabled until available.`
    );
    return;
  }

  const errLang = getErrorLanguage();
  const serverOptions: ServerOptions = {
    command,
    args: ["lsp"],
  };

  const clientOptions: LanguageClientOptions = {
    documentSelector: [
      { scheme: "file", language: LANGUAGE_ID },
      { scheme: "untitled", language: LANGUAGE_ID },
    ],
    initializationOptions: {
      errorLanguage: errLang,
    },
    outputChannel,
    synchronize: {
      configurationSection: "namma",
    },
  };

  const newClient = new LanguageClient(
    "namma",
    "Namma Kannada Language Server",
    serverOptions,
    clientOptions
  );

  client = newClient;
  try {
    await newClient.start();
    outputChannel?.appendLine(
      `[INFO] Started Namma Kannada LSP using '${command}' (errorLanguage=${errLang}).`
    );
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    outputChannel?.appendLine(`[ERROR] Failed to start LSP: ${message}`);
    if ((err as NodeJS.ErrnoException)?.code === "ENOENT") {
      showMissingBinaryWarning(command);
    } else {
      void vscode.window.showErrorMessage(
        `LSP ಪ್ರಾರಂಭಿಸಲು ವಿಫಲವಾಗಿದೆ / Failed to start Namma Kannada LSP: ${message}`
      );
    }
    client = undefined;
  }
}

function runConvertCommand(
  binary: string,
  target: ConvertTarget,
  inputText: string
): Promise<string> {
  return new Promise((resolve, reject) => {
    let settled = false;
    const finish = (fn: () => void): void => {
      if (!settled) {
        settled = true;
        fn();
      }
    };

    const child = spawn(binary, ["convert", "--to", target, "--stdin"], {
      stdio: ["pipe", "pipe", "pipe"],
    });

    const stdoutChunks: Buffer[] = [];
    const stderrChunks: Buffer[] = [];

    child.stdout.on("data", (chunk: Buffer | string) => {
      stdoutChunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk, "utf8"));
    });
    child.stderr.on("data", (chunk: Buffer | string) => {
      stderrChunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk, "utf8"));
    });

    child.on("error", (err) => {
      finish(() => reject(err));
    });

    child.on("close", (code) => {
      const stdout = Buffer.concat(stdoutChunks).toString("utf8");
      const stderr = Buffer.concat(stderrChunks).toString("utf8").trim();
      if (code === 0) {
        finish(() => resolve(stdout));
      } else {
        finish(() =>
          reject(new Error(stderr || `namma convert exited with code ${String(code)}`))
        );
      }
    });

    child.stdin.on("error", () => {
      // Handled via close/error events on child process.
    });
    child.stdin.end(inputText, "utf8");
  });
}

async function convertActiveDocument(
  context: vscode.ExtensionContext,
  target: ConvertTarget
): Promise<void> {
  const editor = getActiveNammaEditor();
  if (!editor) {
    return;
  }

  const { command } = resolveNammaBinary(context);
  const document = editor.document;
  const sourceText = document.getText();
  const labelKn = target === "kn" ? "ಕನ್ನಡ" : "Kanglish";
  const labelEn = target === "kn" ? "Kannada script" : "Kanglish";

  try {
    const converted = await runConvertCommand(command, target, sourceText);
    const fullRange = new vscode.Range(
      document.positionAt(0),
      document.lineAt(document.lineCount - 1).range.end
    );
    const applied = await editor.edit((editBuilder) => {
      editBuilder.replace(fullRange, converted);
    });
    if (applied) {
      void vscode.window.showInformationMessage(
        `${labelKn} ಲಿಪಿಗೆ ಬದಲಾಯಿಸಲಾಗಿದೆ / Converted file to ${labelEn}.`
      );
    }
  } catch (err) {
    const errno = (err as NodeJS.ErrnoException)?.code;
    if (errno === "ENOENT") {
      showMissingBinaryWarning(command);
      return;
    }
    const message = err instanceof Error ? err.message : String(err);
    void vscode.window.showErrorMessage(
      `ಪರಿವರ್ತನೆ ವಿಫಲವಾಗಿದೆ / Conversion to ${labelEn} failed: ${message}`
    );
  }
}

export function activate(context: vscode.ExtensionContext): void {
  outputChannel = vscode.window.createOutputChannel("Namma Kannada LSP");
  context.subscriptions.push(outputChannel);

  statusBarItem = vscode.window.createStatusBarItem(
    vscode.StatusBarAlignment.Left,
    100
  );
  statusBarItem.text = "$(play) Namma";
  statusBarItem.command = "namma.run";
  statusBarItem.tooltip = "Run Namma Kannada (.nk) file";
  context.subscriptions.push(statusBarItem);

  updateStatusBar(vscode.window.activeTextEditor);

  context.subscriptions.push(
    vscode.window.onDidChangeActiveTextEditor((editor) => {
      updateStatusBar(editor);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand("namma.run", async () => {
      const editor = getActiveNammaEditor();
      if (!editor) {
        return;
      }
      const filePath = await ensureSavedFile(editor.document);
      if (!filePath) {
        return;
      }
      const { command } = resolveNammaBinary(context);
      const errLang = getErrorLanguage();
      const terminal = getOrCreateTerminal();
      terminal.show(false);
      terminal.sendText(buildRunCommand(terminal, command, filePath, errLang), true);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand("namma.showBytecode", async () => {
      const editor = getActiveNammaEditor();
      if (!editor) {
        return;
      }
      const filePath = await ensureSavedFile(editor.document);
      if (!filePath) {
        return;
      }
      const { command } = resolveNammaBinary(context);
      const errLang = getErrorLanguage();

      execFile(
        command,
        ["disasm", filePath, "--error-lang", errLang],
        { maxBuffer: 10 * 1024 * 1024, encoding: "utf8" },
        async (error, stdout, stderr) => {
          if (error) {
            if ((error as NodeJS.ErrnoException).code === "ENOENT") {
              showMissingBinaryWarning(command);
              return;
            }
            const detail = stderr.trim() || error.message;
            void vscode.window.showErrorMessage(
              `ಬೈಟ್‌ಕೋಡ್ ತೋರಿಸಲು ವಿಫಲವಾಗಿದೆ / Failed to disassemble bytecode: ${detail}`
            );
            return;
          }
          const doc = await vscode.workspace.openTextDocument({
            content: stdout,
            language: "plaintext",
          });
          await vscode.window.showTextDocument(doc, {
            viewColumn: vscode.ViewColumn.Beside,
            preview: true,
          });
        }
      );
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand("namma.convertToKannada", async () => {
      await convertActiveDocument(context, "kn");
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand("namma.convertToKanglish", async () => {
      await convertActiveDocument(context, "kanglish");
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand("namma.openPlayground", async () => {
      await vscode.env.openExternal(vscode.Uri.parse(PLAYGROUND_URL));
    })
  );

  context.subscriptions.push(
    vscode.workspace.onDidChangeConfiguration((event) => {
      if (
        event.affectsConfiguration("namma.path") ||
        event.affectsConfiguration("namma.errorLanguage")
      ) {
        missingBinaryNotified = false;
        void startLanguageClient(context);
      }
    })
  );

  void startLanguageClient(context);
}

export function deactivate(): Thenable<void> | undefined {
  if (!client) {
    return undefined;
  }
  return client.stop();
}
