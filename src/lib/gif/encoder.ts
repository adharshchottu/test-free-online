import type { Request, Response } from "./worker";

type Call = Request extends infer R ? (R extends { id: number } ? Omit<R, "id"> : never) : never;

/** Makes one GIF in a background worker. Call close() when done, or at any time to cancel. */
export class GifEncoder {
    private worker = new Worker(new URL("./worker.ts", import.meta.url), { type: "module" });
    private waiting = new Map<number, { resolve: (response: Response) => void; reject: (error: Error) => void }>();
    private nextId = 1;

    constructor() {
        this.worker.addEventListener("message", ({ data }: MessageEvent<Response>) => {
            const call = this.waiting.get(data.id);
            this.waiting.delete(data.id);
            if (data.error) call?.reject(new Error(data.error));
            else call?.resolve(data);
        });
        this.worker.addEventListener("error", () => this.rejectAll("The GIF maker stopped working."));
    }

    private call(request: Call, transfer: Transferable[] = []) {
        return new Promise<Response>((resolve, reject) => {
            const id = this.nextId++;
            this.waiting.set(id, { resolve, reject });
            this.worker.postMessage({ ...request, id }, transfer);
        });
    }

    private rejectAll(message: string) {
        for (const { reject } of this.waiting.values()) reject(new Error(message));
        this.waiting.clear();
    }

    start(options: { width: number; height: number; colors: number; dither: boolean }) {
        return this.call({ type: "start", ...options });
    }

    /** delay is in hundredths of a second, the unit GIFs use */
    addFrame(image: ImageData, delay: number) {
        const pixels = image.data.buffer as ArrayBuffer;
        return this.call({ type: "frame", pixels, delay }, [pixels]);
    }

    async finish() {
        return (await this.call({ type: "finish" })).data!;
    }

    close() {
        this.worker.terminate();
        this.rejectAll("Cancelled.");
    }
}
