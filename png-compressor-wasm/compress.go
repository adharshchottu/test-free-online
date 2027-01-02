// Package main holds the PNG compressor and GIF maker. It is compiled to WebAssembly and runs in the visitor's browser.
// It only uses Go's standard library. main_js.go connects it to the page.
package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"slices"
)

// Larger images could exhaust the browser tab's memory
const maxPixels = 50_000_000

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

type options struct {
	Colors int  // palette size from 8 to 256, or 0 to keep every colour
	Dither bool // mix neighbouring pixels to hide colour bands
}

type result struct {
	Data          []byte
	Width, Height int
	// Lossless is true when every pixel is unchanged
	Lossless bool
	// Kept is true when the original couldn't be made smaller and is returned as it was
	Kept bool
}

func compressPNG(input []byte, opts options) (result, error) {
	if !bytes.HasPrefix(input, pngSignature) {
		return result{}, errors.New("this isn't a PNG image")
	}
	chunks := readChunks(input)
	for _, c := range chunks {
		if c.name == "acTL" {
			return result{}, errors.New("animated PNGs aren't supported")
		}
	}
	config, err := png.DecodeConfig(bytes.NewReader(input))
	if err != nil {
		return result{}, errors.New("this PNG is damaged")
	}
	if config.Width*config.Height > maxPixels {
		return result{}, errors.New("this image is too large (the limit is 50 megapixels)")
	}
	decoded, err := png.Decode(bytes.NewReader(input))
	if err != nil {
		return result{}, errors.New("this PNG is damaged")
	}

	img, exact := toNRGBA(decoded)
	decoded = nil
	res := result{Width: config.Width, Height: config.Height, Lossless: exact}

	var output image.Image
	if palette := exactPalette(img, 256); palette != nil && (opts.Colors == 0 || len(palette) <= opts.Colors) {
		output = applyExactPalette(img, palette)
	} else if opts.Colors == 0 {
		output = simplest(img)
	} else {
		output = quantize(img, opts.Colors, opts.Dither, 3)
		res.Lossless = false
	}

	var buffer bytes.Buffer
	// BestCompression takes over four times as long in the browser and saves only 1 to 3% more
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(&buffer, output); err != nil {
		return result{}, errors.New("the image couldn't be saved")
	}
	_, isGray := output.(*image.Gray)
	res.Data = keepColorChunks(buffer.Bytes(), chunks, isGray)

	if len(res.Data) >= len(input) {
		res.Data, res.Kept, res.Lossless = input, true, true
	}
	return res, nil
}

/* PNG chunks */

type chunk struct {
	name string
	raw  []byte // the whole chunk, including its length and checksum
}

func readChunks(data []byte) []chunk {
	var chunks []chunk
	for at := len(pngSignature); at+12 <= len(data); {
		size := int(binary.BigEndian.Uint32(data[at:]))
		if size < 0 || size > len(data)-at-12 {
			break
		}
		raw := data[at : at+12+size]
		chunks = append(chunks, chunk{string(raw[4:8]), raw})
		at += len(raw)
	}
	return chunks
}

// keepColorChunks copies colour profiles and print resolution over from the original. Go drops them,
// and without its profile a wide-gamut image (such as a Mac screenshot) would change colour.
func keepColorChunks(encoded []byte, original []chunk, isGray bool) []byte {
	const headerEnd = 8 + 25 // the signature and the IHDR chunk
	sourceIsGray := len(original) > 0 && len(original[0].raw) > 17 && original[0].raw[17]&2 == 0

	var extra []byte
	for _, c := range original {
		switch c.name {
		case "iCCP":
			// A profile made for grey images isn't valid for colour ones, and the other way round
			if sourceIsGray != isGray {
				continue
			}
		case "sRGB", "gAMA", "cHRM", "cICP", "pHYs":
		default:
			continue
		}
		if crc32.ChecksumIEEE(c.raw[4:len(c.raw)-4]) == binary.BigEndian.Uint32(c.raw[len(c.raw)-4:]) {
			extra = append(extra, c.raw...)
		}
	}
	output := make([]byte, 0, len(encoded)+len(extra))
	output = append(output, encoded[:headerEnd]...)
	output = append(output, extra...)
	return append(output, encoded[headerEnd:]...)
}

/* Pixels */

// toNRGBA converts to 8 bits per channel. The second result is false if that lost any detail.
func toNRGBA(src image.Image) (*image.NRGBA, bool) {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if img, ok := src.(*image.NRGBA); ok {
		clearHidden(img)
		return img, true
	}
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))

	switch img := src.(type) {
	case *image.RGBA: // the decoder only uses this for images without transparency
		copy(dst.Pix, img.Pix)
		return dst, true
	case *image.Gray:
		for i, v := range img.Pix {
			p := dst.Pix[i*4 : i*4+4]
			p[0], p[1], p[2], p[3] = v, v, v, 255
		}
		return dst, true
	case *image.Paletted:
		var palette [256]color.NRGBA
		for i, c := range img.Palette {
			palette[i] = color.NRGBAModel.Convert(c).(color.NRGBA)
		}
		for i, index := range img.Pix {
			c := palette[index]
			p := dst.Pix[i*4 : i*4+4]
			p[0], p[1], p[2], p[3] = c.R, c.G, c.B, c.A
		}
		clearHidden(dst)
		return dst, true
	}

	// 16 bits per channel
	exact := true
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.NRGBA64Model.Convert(src.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA64)
			p := dst.Pix[dst.PixOffset(x, y):]
			for i, v := range [4]uint16{c.R, c.G, c.B, c.A} {
				p[i] = uint8((uint32(v) + 128) / 257)
				exact = exact && uint16(p[i])*257 == v
			}
		}
	}
	clearHidden(dst)
	return dst, exact
}

// clearHidden removes colour data from fully transparent pixels. It is never visible but costs space.
func clearHidden(img *image.NRGBA) {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		if img.Pix[i+3] == 0 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 0, 0, 0
		}
	}
}

// exactPalette lists the image's colours, or returns nil if there are more than limit
func exactPalette(img *image.NRGBA, limit int) map[uint32]uint8 {
	seen := make(map[uint32]uint8, limit)
	last, hasLast := uint32(0), false
	for i := 0; i+3 < len(img.Pix); i += 4 {
		key := binary.BigEndian.Uint32(img.Pix[i:])
		if hasLast && key == last {
			continue
		}
		last, hasLast = key, true
		if _, ok := seen[key]; ok {
			continue
		}
		if len(seen) == limit {
			return nil
		}
		seen[key] = uint8(len(seen))
	}
	return seen
}

func applyExactPalette(img *image.NRGBA, colors map[uint32]uint8) *image.Paletted {
	// See-through colours come first, because PNG stores alpha only up to the last one
	keys := make([]uint32, 0, len(colors))
	for key := range colors {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b uint32) int {
		return cmp.Or(cmp.Compare(a&255, b&255), cmp.Compare(a, b))
	})
	palette := make(color.Palette, len(keys))
	for index, key := range keys {
		colors[key] = uint8(index)
		palette[index] = color.NRGBA{uint8(key >> 24), uint8(key >> 16), uint8(key >> 8), uint8(key)}
	}
	dst := image.NewPaletted(img.Rect, palette)
	for i := range dst.Pix {
		dst.Pix[i] = colors[binary.BigEndian.Uint32(img.Pix[i*4:])]
	}
	return dst
}

// simplest drops channels the image doesn't use. Go already leaves out alpha for opaque images.
func simplest(img *image.NRGBA) image.Image {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		if p[0] != p[1] || p[1] != p[2] || p[3] != 255 {
			return img
		}
	}
	gray := image.NewGray(img.Rect)
	for i := range gray.Pix {
		gray.Pix[i] = img.Pix[i*4]
	}
	return gray
}
