const EXAMPLES = [
  {
    id: "namaskara",
    label: "1. Namaskara (Hello World)",
    kn: `# ನಮ್ಮ ಕನ್ನಡದ ಮೊದಲ ಪ್ರೋಗ್ರಾಮ್
ಇದು ಹೆಸರು = "ಕರ್ನಾಟಕ"
ಹೇಳು("ನಮಸ್ಕಾರ", ಹೆಸರು + "!")
ಹೇಳು("ಕನ್ನಡ ಅಕ್ಷರಗಳ ಸಂಖ್ಯೆ:", ಉದ್ದ("ಕನ್ನಡ"))`,
    kanglish: `# Namma Kannadada modala program
idu hesaru = "Karnataka"
helu("Namaskara", hesaru + "!")
helu("Kannada aksharagala sankhye:", udda("ಕನ್ನಡ"))`,
  },
  {
    id: "sama_besa",
    label: "2. Even / Odd (ಒಂದುವೇಳೆ)",
    kn: `# ಸಮ ಅಥವಾ ಬೆಸ ಸಂಖ್ಯೆ ಪರೀಕ್ಷೆ
ಇದು ಸಂಖ್ಯೆ_ಬೆಲೆ = ೧೪

ಒಂದುವೇಳೆ ಸಂಖ್ಯೆ_ಬೆಲೆ % ೨ == ೦:
    ಹೇಳು(ಸಂಖ್ಯೆ_ಬೆಲೆ, "ಒಂದು ಸಮ ಸಂಖ್ಯೆ")
ಇಲ್ಲದಿದ್ದರೆ:
    ಹೇಳು(ಸಂಖ್ಯೆ_ಬೆಲೆ, "ಒಂದು ಬೆಸ ಸಂಖ್ಯೆ")`,
    kanglish: `# Sama athava besa sankhye parikshe
idu sankhye_bele = 14

ondvele sankhye_bele % 2 == 0:
    helu(sankhye_bele, "ondu sama sankhye")
illandre:
    helu(sankhye_bele, "ondu besa sankhye")`,
  },
  {
    id: "maggi",
    label: "3. Multiplication Table (ಮಗ್ಗಿ)",
    kn: `# 5 ರ ಮಗ್ಗಿ
ಇದು ಸಂಖ್ಯೆ_ಬೆಲೆ = ೫

ಪ್ರತಿ i ಒಳಗೆ ಶ್ರೇಣಿ(೧, ೧೧):
    ಹೇಳು(ಸಂಖ್ಯೆ_ಬೆಲೆ, "x", i, "=", ಸಂಖ್ಯೆ_ಬೆಲೆ * i)`,
    kanglish: `# 5 ra maggi (Multiplication Table)
idu sankhye_bele = 5

prati i olage shreni(1, 11):
    helu(sankhye_bele, "x", i, "=", sankhye_bele * i)`,
  },
  {
    id: "factorial",
    label: "4. Factorial (ಕಾರ್ಯ / Recursion)",
    kn: `# ಫ್ಯಾಕ್ಟೋರಿಯಲ್ ಕಾರ್ಯ
ಕಾರ್ಯ factorial(n):
    ಒಂದುವೇಳೆ n <= ೧:
        ವಾಪಸ್ ೧
    ಇಲ್ಲದಿದ್ದರೆ:
        ವಾಪಸ್ n * factorial(n - ೧)

ಹೇಳು("5! =", factorial(೫))
ಹೇಳು("7! =", factorial(೭))`,
    kanglish: `# Factorial kelsa (recursion)
kelsa factorial(n):
    ondvele n <= 1:
        vapas 1
    illandre:
        vapas n * factorial(n - 1)

helu("5! =", factorial(5))
helu("7! =", factorial(7))`,
  },
  {
    id: "patti",
    label: "5. Lists & Filter (ಪಟ್ಟಿ)",
    kn: `# ಹಣ್ಣುಗಳ ಪಟ್ಟಿ ಮತ್ತು ಸಂಖ್ಯೆಗಳ ಮೊತ್ತ
ಇದು ಅಂಕಗಳು = [೭೫, ೮೮, ೯೨, ೬೧, ೯೫]
ಸೇರಿಸು(ಅಂಕಗಳು, ೮೪)

ಹೇಳು("ಒಟ್ಟು ವಿಷಯಗಳು:", ಉದ್ದ(ಅಂಕಗಳು))
ಹೇಳು("ಒಟ್ಟು ಮೊತ್ತ:", ಮೊತ್ತ(ಅಂಕಗಳು))
ಹೇಳು("ಅತಿ ಹೆಚ್ಚು ಅಂಕ:", ದೊಡ್ಡ(ಅಂಕಗಳು))
ಹೇಳು("ಅತಿ ಕಡಿಮೆ ಅಂಕ:", ಚಿಕ್ಕ(ಅಂಕಗಳು))`,
    kanglish: `# Patti mattu sankhyegala motta
idu ankagalu = [75, 88, 92, 61, 95]
serisu(ankagalu, 84)

helu("Ottu vishayagalu:", udda(ankagalu))
helu("Ottu motta:", motta(ankagalu))
helu("Ati hecchu anka:", dodda(ankagalu))
helu("Ati kadime anka:", chikka(ankagalu))`,
  },
  {
    id: "samvada",
    label: "6. Interactive Input (ಕೇಳು)",
    kn: `# ಸಂವಾದಾತ್ಮಕ ಪ್ರೋಗ್ರಾಮ್
ಇದು ಹೆಸರು = ಕೇಳು("ನಿಮ್ಮ ಹೆಸರು ಏನು? ")
ಇದು ವಯಸ್ಸು = ಸಂಖ್ಯೆ(ಕೇಳು("ನಿಮ್ಮ ವಯಸ್ಸು ಎಷ್ಟು? "))

ಹೇಳು("ನಮಸ್ಕಾರ", ಹೆಸರು + "!")
ಹೇಳು("ಮುಂದಿನ ವರ್ಷ ನಿಮಗೆ", ವಯಸ್ಸು + ೧, "ವರ್ಷ ತುಂಬುತ್ತದೆ.")`,
    kanglish: `# Samvadatmaka program (Interactive)
idu hesaru = kelu("Nimma hesaru enu? ")
idu vayassu = sankhye(kelu("Nimma vayassu eshtu? "))

helu("Namaskara", hesaru + "!")
helu("Mundina varsha nimage", vayassu + 1, "varsha tumbuttade.")`,
  },
];

const KEYWORDS = [
  { kn: "ಇದು ", kanglish: "idu ", labelKn: "ಇದು", labelEn: "idu" },
  { kn: 'ಹೇಳು("")', kanglish: 'helu("")', labelKn: "ಹೇಳು()", labelEn: "helu()" },
  { kn: 'ಕೇಳು("")', kanglish: 'kelu("")', labelKn: "ಕೇಳು()", labelEn: "kelu()" },
  { kn: "ಒಂದುವೇಳೆ :\n    ", kanglish: "ondvele :\n    ", labelKn: "ಒಂದುವೇಳೆ", labelEn: "ondvele" },
  { kn: "ಇಲ್ಲಂದ್ರೆ:\n    ", kanglish: "illandre:\n    ", labelKn: "ಇಲ್ಲಂದ್ರೆ", labelEn: "illandre" },
  { kn: "ಇರುವವರೆಗೆ :\n    ", kanglish: "iruvavaregu :\n    ", labelKn: "ಇರುವವರೆಗೆ", labelEn: "iruvavaregu" },
  { kn: "ಪ್ರತಿ i ಒಳಗೆ ಶ್ರೇಣಿ(5):\n    ", kanglish: "prati i olage shreni(5):\n    ", labelKn: "ಪ್ರತಿ..ಒಳಗೆ", labelEn: "prati..olage" },
  { kn: "ಕಾರ್ಯ hesaru():\n    ", kanglish: "kelsa hesaru():\n    ", labelKn: "ಕಾರ್ಯ", labelEn: "kelsa" },
  { kn: "ವಾಪಸ್ ", kanglish: "vapas ", labelKn: "ವಾಪಸ್", labelEn: "vapas" },
  { kn: "ಸರಿ", kanglish: "sari", labelKn: "ಸರಿ", labelEn: "sari" },
  { kn: "ತಪ್ಪು", kanglish: "tappu", labelKn: "ತಪ್ಪು", labelEn: "tappu" },
];

const editor = document.getElementById("code-editor");
const lineNumbers = document.getElementById("line-numbers");
const exampleSelect = document.getElementById("example-select");
const scriptKnBtn = document.getElementById("script-kn");
const scriptKanglishBtn = document.getElementById("script-kanglish");
const errorLangSelect = document.getElementById("error-lang");
const runBtn = document.getElementById("run-btn");
const shareBtn = document.getElementById("share-btn");
const clearBtn = document.getElementById("clear-btn");
const keywordChips = document.getElementById("keyword-chips");
const consoleOutput = document.getElementById("console-output");
const consoleView = document.getElementById("console-view");
const bytecodeView = document.getElementById("bytecode-view");
const tabConsole = document.getElementById("tab-console");
const tabBytecode = document.getElementById("tab-bytecode");
const inputForm = document.getElementById("input-form");
const inputPrompt = document.getElementById("input-prompt");
const inputField = document.getElementById("input-field");
const toast = document.getElementById("toast");

let currentScript = "kn";
let wasmReady = false;
let isRunning = false;
let pendingInputResolve = null;

function utf8ToBase64(str) {
  const bytes = new TextEncoder().encode(str);
  let bin = "";
  for (const b of bytes) bin += String.fromCharCode(b);
  return btoa(bin);
}

function base64ToUtf8(b64) {
  const bin = atob(b64);
  const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0));
  return new TextDecoder().decode(bytes);
}

function showToast(msg) {
  toast.textContent = msg;
  toast.classList.remove("hidden");
  setTimeout(() => toast.classList.add("hidden"), 2200);
}

function updateLineNumbers() {
  const count = editor.value.split("\n").length;
  let lines = "";
  for (let i = 1; i <= count; i++) lines += i + "\n";
  lineNumbers.textContent = lines;
}

function renderChips() {
  keywordChips.innerHTML = "";
  for (const kw of KEYWORDS) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "chip";
    btn.textContent = currentScript === "kn" ? kw.labelKn : kw.labelEn;
    btn.addEventListener("click", () => {
      const insertText = currentScript === "kn" ? kw.kn : kw.kanglish;
      const start = editor.selectionStart;
      const end = editor.selectionEnd;
      editor.value = editor.value.slice(0, start) + insertText + editor.value.slice(end);
      editor.focus();
      const cursor = start + insertText.length;
      editor.setSelectionRange(cursor, cursor);
      updateLineNumbers();
      refreshBytecodeIfVisible();
    });
    keywordChips.appendChild(btn);
  }
}

function loadSelectedExample() {
  const ex = EXAMPLES.find((e) => e.id === exampleSelect.value) || EXAMPLES[0];
  editor.value = currentScript === "kn" ? ex.kn : ex.kanglish;
  updateLineNumbers();
  refreshBytecodeIfVisible();
}

function populateExamples() {
  for (const ex of EXAMPLES) {
    const opt = document.createElement("option");
    opt.value = ex.id;
    opt.textContent = ex.label;
    exampleSelect.appendChild(opt);
  }
}

function appendLine(text, className = "out-line") {
  const div = document.createElement("div");
  div.className = className;
  div.textContent = text;
  consoleOutput.appendChild(div);
  consoleOutput.scrollTop = consoleOutput.scrollHeight;
}

function refreshBytecodeIfVisible() {
  if (!wasmReady || bytecodeView.classList.contains("hidden")) return;
  bytecodeView.textContent = window.nammaDisasm(editor.value, errorLangSelect.value);
}

function switchTab(tab) {
  if (tab === "console") {
    tabConsole.classList.add("active");
    tabBytecode.classList.remove("active");
    consoleView.classList.remove("hidden");
    bytecodeView.classList.add("hidden");
  } else {
    tabBytecode.classList.add("active");
    tabConsole.classList.remove("active");
    bytecodeView.classList.remove("hidden");
    consoleView.classList.add("hidden");
    refreshBytecodeIfVisible();
  }
}

function runCode() {
  if (!wasmReady || isRunning) return;
  switchTab("console");
  isRunning = true;
  runBtn.disabled = true;
  runBtn.textContent = "Running...";
  inputForm.classList.add("hidden");
  pendingInputResolve = null;
  consoleOutput.innerHTML = "";

  const code = editor.value;
  const errLang = errorLangSelect.value;

  window.nammaRun(
    code,
    errLang,
    (text) => appendLine(text, "out-line"),
    (prompt, resolveFn) => {
      inputPrompt.textContent = prompt || "Input:";
      inputField.value = "";
      inputForm.classList.remove("hidden");
      inputField.focus();
      pendingInputResolve = resolveFn;
    },
    (errText) => {
      isRunning = false;
      runBtn.disabled = false;
      runBtn.textContent = "▶ Run | ಓಡಿಸು";
      inputForm.classList.add("hidden");
      pendingInputResolve = null;
      if (errText) {
        appendLine(errText, "error-card");
      } else {
        appendLine("✓ Program finished (Namma Bytecode VM)", "done-line");
      }
      refreshBytecodeIfVisible();
    },
  );
}

inputForm.addEventListener("submit", (e) => {
  e.preventDefault();
  if (!pendingInputResolve) return;
  const val = inputField.value;
  const promptText = inputPrompt.textContent;
  appendLine(`${promptText} ${val}`, "status-line");
  inputForm.classList.add("hidden");
  const resolve = pendingInputResolve;
  pendingInputResolve = null;
  resolve(val);
});

editor.addEventListener("input", () => {
  updateLineNumbers();
  refreshBytecodeIfVisible();
});

editor.addEventListener("scroll", () => {
  lineNumbers.scrollTop = editor.scrollTop;
});

editor.addEventListener("keydown", (e) => {
  if (e.key === "Tab") {
    e.preventDefault();
    const start = editor.selectionStart;
    const end = editor.selectionEnd;
    editor.value = editor.value.slice(0, start) + "    " + editor.value.slice(end);
    editor.setSelectionRange(start + 4, start + 4);
    updateLineNumbers();
  } else if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
    e.preventDefault();
    runCode();
  }
});

exampleSelect.addEventListener("change", loadSelectedExample);
errorLangSelect.addEventListener("change", refreshBytecodeIfVisible);

scriptKnBtn.addEventListener("click", () => {
  currentScript = "kn";
  scriptKnBtn.classList.add("active");
  scriptKanglishBtn.classList.remove("active");
  renderChips();
  loadSelectedExample();
});

scriptKanglishBtn.addEventListener("click", () => {
  currentScript = "kanglish";
  scriptKanglishBtn.classList.add("active");
  scriptKnBtn.classList.remove("active");
  renderChips();
  loadSelectedExample();
});

runBtn.addEventListener("click", runCode);
clearBtn.addEventListener("click", () => {
  consoleOutput.innerHTML = "";
});

shareBtn.addEventListener("click", async () => {
  try {
    const hash = "#code=" + encodeURIComponent(utf8ToBase64(editor.value));
    const url = location.origin + location.pathname + hash;
    history.replaceState(null, "", hash);
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(url);
    }
    showToast("Share link copied! | ಲಿಂಕ್ ಕಾಪಿ ಆಗಿದೆ!");
  } catch {
    showToast("Could not create share link.");
  }
});

tabConsole.addEventListener("click", () => switchTab("console"));
tabBytecode.addEventListener("click", () => switchTab("bytecode"));

populateExamples();
renderChips();

if (location.hash.startsWith("#code=")) {
  try {
    editor.value = base64ToUtf8(decodeURIComponent(location.hash.slice(6)));
    updateLineNumbers();
  } catch {
    loadSelectedExample();
  }
} else {
  loadSelectedExample();
}

window.onNammaWasmReady = () => {
  wasmReady = true;
  runBtn.disabled = false;
  runBtn.textContent = "▶ Run | ಓಡಿಸು";
  consoleOutput.innerHTML = "";
  appendLine("Namma Kannada Bytecode VM ready! Click Run (or Ctrl+Enter).", "status-line");
  refreshBytecodeIfVisible();
};

const go = new Go();
WebAssembly.instantiateStreaming(fetch("namma.wasm"), go.importObject)
  .then((result) => {
    go.run(result.instance);
  })
  .catch((err) => {
    consoleOutput.innerHTML = "";
    appendLine("Failed to load namma.wasm: " + err.message, "error-card");
  });
