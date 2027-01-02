//go:build js && wasm

package main

import "syscall/js"

// compress(data: Uint8Array, colors: number, dither: boolean) is called from worker.ts
func compress(_ js.Value, args []js.Value) (response any) {
	// Report a crash as an error, since it would otherwise stop the whole program
	defer func() {
		if recover() != nil {
			response = map[string]any{"error": "this image couldn't be processed"}
		}
	}()

	input := make([]byte, args[0].Length())
	js.CopyBytesToGo(input, args[0])
	res, err := compressPNG(input, options{Colors: args[1].Int(), Dither: args[2].Bool()})
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	data := js.Global().Get("Uint8Array").New(len(res.Data))
	js.CopyBytesToJS(data, res.Data)
	return map[string]any{
		"data": data, "width": res.Width, "height": res.Height, "lossless": res.Lossless, "kept": res.Kept,
	}
}

func main() {
	js.Global().Set("goCompressPNG", js.FuncOf(compress))
	select {} // keep running so the function stays available
}
