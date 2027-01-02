// Runs the Go GIF maker away from the page, so the page stays responsive
import { loadGo } from "../png/go";

export type Request = { id: number } & (
    | { type: "start"; width: number; height: number; colors: number; dither: boolean }
    | { type: "frame"; pixels: ArrayBuffer; delay: number }
    | { type: "finish" }
);
export type Response = { id: number; error?: string; data?: Uint8Array<ArrayBuffer> };

type GoResult = { error?: string; data?: Uint8Array<ArrayBuffer> } | undefined;
declare const goGIFStart: (width: number, height: number, colors: number, dither: boolean) => GoResult;
declare const goGIFFrame: (pixels: Uint8Array, delay: number) => GoResult;
declare const goGIFFinish: () => GoResult;

const ready = loadGo();
ready.catch(() => {}); // reported when a request arrives

const run = (request: Request): GoResult => {
    switch (request.type) {
        case "start":
            return goGIFStart(request.width, request.height, request.colors, request.dither);
        case "frame":
            return goGIFFrame(new Uint8Array(request.pixels), request.delay);
        case "finish":
            return goGIFFinish();
    }
};

const reply = (response: Response, transfer: Transferable[] = []) => self.postMessage(response, { transfer });

self.addEventListener("message", async ({ data: request }: MessageEvent<Request>) => {
    const { id } = request;
    try {
        await ready;
    } catch {
        reply({ id, error: "The GIF maker couldn't be loaded. Check your connection." });
        return;
    }
    try {
        const result = run(request);
        if (!result) throw new Error("The Go program stopped");
        if (result.error) reply({ id, error: `Sorry, ${result.error}.` });
        else if (result.data) reply({ id, data: result.data }, [result.data.buffer]);
        else reply({ id });
    } catch {
        reply({ id, error: "There wasn't enough memory. Try a shorter clip or a smaller size." });
    }
});
