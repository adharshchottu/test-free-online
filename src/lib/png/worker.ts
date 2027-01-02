// Runs the Go compressor (see /png-compressor-wasm) away from the page, so the page stays responsive
import "./wasm_exec.js";
import wasmUrl from "./compressor.wasm?url";

export interface Job {
    id: number;
    file: Blob;
    /** Palette size, or 0 for lossless */
    colors: number;
    dither: boolean;
}

export type Reply = { id: number } & (
    | { ok: true; data: Uint8Array<ArrayBuffer>; width: number; height: number; lossless: boolean; kept: boolean }
    /** fatal means this worker can't be used again */
    | { ok: false; error: string; fatal: boolean }
);

interface GoResult {
    error?: string;
    data: Uint8Array<ArrayBuffer>;
    width: number;
    height: number;
    lossless: boolean;
    kept: boolean;
}

declare const Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };
declare const goCompressPNG: (data: Uint8Array, colors: number, dither: boolean) => GoResult | undefined;

const start = async () => {
    const response = await fetch(wasmUrl);
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance); // only finishes if the program crashes
};
const ready = start();
ready.catch(() => {}); // reported when a job arrives

const reply = (message: Reply, transfer: Transferable[] = []) => self.postMessage(message, { transfer });

self.addEventListener("message", async ({ data: job }: MessageEvent<Job>) => {
    const { id } = job;
    try {
        await ready;
    } catch {
        reply({ id, ok: false, fatal: true, error: "the compressor couldn't be loaded. Check your connection" });
        return;
    }
    let input: Uint8Array;
    try {
        input = new Uint8Array(await job.file.arrayBuffer());
    } catch {
        reply({ id, ok: false, fatal: false, error: "the file couldn't be read. It may have been moved or changed" });
        return;
    }
    try {
        const result = goCompressPNG(input, job.colors, job.dither);
        if (!result) throw new Error("The Go program stopped");
        if (result.error) {
            reply({ id, ok: false, fatal: false, error: result.error });
            return;
        }
        const { data, width, height, lossless, kept } = result;
        reply({ id, ok: true, data, width, height, lossless, kept }, [data.buffer]);
    } catch {
        reply({ id, ok: false, fatal: true, error: "there wasn't enough memory for this image" });
    }
});
