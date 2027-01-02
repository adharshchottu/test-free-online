//go:build js && wasm

package main

import "syscall/js"

// compress(data: Uint8Array, colors: number, dither: boolean) is called from src/lib/png/worker.ts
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

// guard turns crashes into errors, since a crash would otherwise stop the whole program
func guard(run func(args []js.Value) (any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) (response any) {
		defer func() {
			if recover() != nil {
				response = map[string]any{"error": "the GIF couldn't be created"}
			}
		}()
		data, err := run(args)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"data": data}
	})
}

// The GIF being made. The page makes one at a time.
var maker *gifMaker

// goGIFStart(width, height, colors, dither)
func startGIF(args []js.Value) (any, error) {
	var err error
	maker, err = newGIFMaker(args[0].Int(), args[1].Int(), options{Colors: args[2].Int(), Dither: args[3].Bool()})
	return nil, err
}

// goGIFFrame(pixels: Uint8Array, delay)
func addGIFFrame(args []js.Value) (any, error) {
	pix := make([]byte, args[0].Length())
	js.CopyBytesToGo(pix, args[0])
	return nil, maker.add(pix, args[1].Int())
}

// goGIFFinish() returns the file
func finishGIF([]js.Value) (any, error) {
	output, err := maker.finish()
	maker = nil
	if err != nil {
		return nil, err
	}
	data := js.Global().Get("Uint8Array").New(len(output))
	js.CopyBytesToJS(data, output)
	return data, nil
}

func main() {
	js.Global().Set("goGIFStart", guard(startGIF))
	js.Global().Set("goGIFFrame", guard(addGIFFrame))
	js.Global().Set("goGIFFinish", guard(finishGIF))
	js.Global().Set("goCompressPNG", js.FuncOf(compress))
	select {} // keep running so the function stays available
}
