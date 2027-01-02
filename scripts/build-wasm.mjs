// Compiles the Go PNG compressor and GIF maker to WebAssembly. Needs Go installed.
// The output is committed, so building the site itself doesn't need Go.
import { execFileSync } from "node:child_process";
import { copyFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const source = join(root, "png-compressor-wasm");
const output = join(root, "src/lib/png");
const wasm = join(output, "compressor.wasm");

execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "."], {
    cwd: source,
    env: { ...process.env, GOOS: "js", GOARCH: "wasm" },
    stdio: "inherit",
});

// This script must come from the same Go version as the .wasm file
const goRoot = execFileSync("go", ["env", "GOROOT"], { cwd: source, encoding: "utf8" }).trim();
copyFileSync(join(goRoot, "lib/wasm/wasm_exec.js"), join(output, "wasm_exec.js"));

console.log(`compressor.wasm: ${(statSync(wasm).size / 1024 / 1024).toFixed(2)} MB`);
