// Starts the Go program in /png-compressor-wasm, which holds both the PNG compressor and the GIF maker
import "./wasm_exec.js";
import wasmUrl from "./compressor.wasm?url";

declare const Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };

/** Once this resolves, the functions set in main_js.go are available as globals */
export const loadGo = async () => {
    const response = await fetch(wasmUrl);
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance); // only finishes if the program crashes
};
