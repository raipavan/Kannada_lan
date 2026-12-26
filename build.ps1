$ErrorActionPreference = "Stop"

$goCandidates = @(
    "$env:LOCALAPPDATA\Programs\go\bin",
    "C:\Program Files\Go\bin"
)
foreach ($cand in $goCandidates) {
    if (Test-Path (Join-Path $cand "go.exe")) {
        $env:PATH = "$cand;$env:PATH"
        break
    }
}

$goroot = go env GOROOT
$wasmExec = Join-Path $goroot "lib\wasm\wasm_exec.js"
if (-not (Test-Path $wasmExec)) {
    $wasmExec = Join-Path $goroot "misc\wasm\wasm_exec.js"
}
if (-not (Test-Path $wasmExec)) {
    throw "Could not find wasm_exec.js inside GOROOT ($goroot)"
}

New-Item -ItemType Directory -Force -Path "internal\playground\static" | Out-Null
Copy-Item -LiteralPath $wasmExec -Destination "internal\playground\static\wasm_exec.js" -Force

Write-Host "Building Namma Kannada WebAssembly engine (namma.wasm)..."
$env:GOOS = "js"
$env:GOARCH = "wasm"
go build -ldflags="-s -w" -o "internal\playground\static\namma.wasm" ./cmd/wasm
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Remove-Item Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "Building standalone native runtime (namma.exe)..."
go build -ldflags="-s -w" -o "namma.exe" ./cmd/namma
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "Done! Run: .\namma.exe run examples\kannada\01_namaskara.nk"
