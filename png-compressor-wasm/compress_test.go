package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
)

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func run(t *testing.T, input []byte, opts options) (result, *image.NRGBA) {
	t.Helper()
	res, err := compressPNG(input, opts)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(res.Data))
	if err != nil {
		t.Fatalf("output is not a valid PNG: %v", err)
	}
	img, _ := toNRGBA(decoded)
	return res, img
}

func drawPixels(w, h int, at func(x, y int) color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, at(x, y))
		}
	}
	return img
}

func gradient(alpha func(x int) uint8) *image.NRGBA {
	return drawPixels(256, 128, func(x, y int) color.NRGBA {
		return color.NRGBA{uint8(x), uint8(y * 2), uint8(255 - x), alpha(x)}
	})
}

func opaque(int) uint8 { return 255 }

func chunkBytes(name string, data []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	b = append(append(b, name...), data...)
	return binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(b[4:]))
}

func insertAfterHeader(src, extra []byte) []byte {
	return append(append(append([]byte{}, src[:33]...), extra...), src[33:]...)
}

func TestFewColorsStayExact(t *testing.T) {
	src := drawPixels(100, 100, func(x, y int) color.NRGBA {
		return color.NRGBA{uint8(x / 10 * 20), uint8(y / 10 * 20), 7, uint8(155 + x)}
	})
	for _, colors := range []int{0, 256} {
		small := drawPixels(100, 100, func(x, y int) color.NRGBA { return src.NRGBAAt(x/20*20, y/20*20) })
		res, got := run(t, encode(t, small), options{colors, true})
		if !res.Lossless || res.Kept || !bytes.Equal(got.Pix, small.Pix) {
			t.Errorf("colors=%d: lossless=%v kept=%v", colors, res.Lossless, res.Kept)
		}
	}
}

func TestLosslessKeepsEveryPixel(t *testing.T) {
	for name, src := range map[string]image.Image{
		"opaque":      gradient(opaque),
		"translucent": gradient(func(x int) uint8 { return uint8(max(x, 1)) }),
	} {
		res, got := run(t, encode(t, src), options{})
		if !res.Lossless || res.Kept || !bytes.Equal(got.Pix, src.(*image.NRGBA).Pix) {
			t.Errorf("%s changed", name)
		}
	}
}

func TestQuantizeQualityAndPaletteSize(t *testing.T) {
	src := gradient(opaque)
	for _, c := range []struct {
		colors  int
		minPSNR float64
	}{{256, 30}, {64, 24}, {8, 14}} {
		for _, dither := range []bool{true, false} {
			res, got := run(t, encode(t, src), options{c.colors, dither})
			config, _ := png.DecodeConfig(bytes.NewReader(res.Data))
			if n := len(config.ColorModel.(color.Palette)); n > c.colors {
				t.Errorf("%d colours used, limit %d", n, c.colors)
			}
			var sum float64
			for i := range got.Pix {
				d := float64(got.Pix[i]) - float64(src.Pix[i])
				sum += d * d
			}
			psnr := 10 * math.Log10(255*255/(sum/float64(len(src.Pix))))
			t.Logf("colors=%d dither=%v psnr=%.1f size=%d", c.colors, dither, psnr, len(res.Data))
			if psnr < c.minPSNR {
				t.Errorf("colors=%d dither=%v: PSNR %.1f is below %.0f", c.colors, dither, psnr, c.minPSNR)
			}
		}
	}
}

func TestOpaqueAndClearPixelsKeepTheirAlpha(t *testing.T) {
	src := gradient(func(x int) uint8 { return uint8(min(max(x*2-100, 0), 255)) })
	for _, colors := range []int{8, 256} {
		_, got := run(t, encode(t, src), options{colors, true})
		for i := 3; i < len(src.Pix); i += 4 {
			want, have := src.Pix[i], got.Pix[i]
			if (want == 255) != (have == 255) || (want == 0) != (have == 0) {
				t.Fatalf("colors=%d: alpha %d became %d", colors, want, have)
			}
		}
	}
}

func TestOtherPixelFormats(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 300, 20))
	deep := image.NewNRGBA64(image.Rect(0, 0, 300, 20))
	for i := range gray.Pix {
		gray.Pix[i] = uint8(i)
		deep.SetNRGBA64(i%300, i/300, color.NRGBA64{uint16(i * 7), uint16(i * 11), 300, 65535})
	}
	if res, got := run(t, encode(t, gray), options{}); !res.Lossless || got.Pix[4*77] != 77 {
		t.Error("gray changed")
	}
	if res, _ := run(t, encode(t, deep), options{}); res.Lossless && !res.Kept {
		t.Error("16-bit image reported as lossless")
	}
	run(t, encode(t, image.NewNRGBA(image.Rect(0, 0, 1, 1))), options{8, true})
	run(t, encode(t, gradient(opaque).SubImage(image.Rect(0, 0, 1, 90))), options{8, true})
}

func TestColorProfileIsKept(t *testing.T) {
	profile := chunkBytes("iCCP", []byte("P3\x00\x00fake"))
	text := chunkBytes("tEXt", []byte("Comment\x00secret"))
	input := insertAfterHeader(encode(t, gradient(opaque)), append(append([]byte{}, profile...), text...))
	res, _ := run(t, input, options{64, true})
	if !bytes.Contains(res.Data, profile) || bytes.Contains(res.Data, text) {
		t.Error("expected the profile to be kept and the text removed")
	}
}

func TestCompressingTwiceIsSafe(t *testing.T) {
	first, before := run(t, encode(t, gradient(opaque)), options{64, true})
	second, after := run(t, first.Data, options{64, true})
	if !second.Lossless || len(second.Data) > len(first.Data) || !bytes.Equal(before.Pix, after.Pix) {
		t.Error("compressing twice changed the image or made it larger")
	}
	third, _ := run(t, second.Data, options{64, true})
	if !third.Kept || !bytes.Equal(third.Data, second.Data) {
		t.Error("expected the original back when it can't be made smaller")
	}
}

func TestBadInput(t *testing.T) {
	good := encode(t, gradient(opaque))
	huge := append([]byte{}, good...)
	binary.BigEndian.PutUint32(huge[16:], 60000)
	binary.BigEndian.PutUint32(huge[20:], 60000)
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))
	for name, input := range map[string][]byte{
		"empty": nil, "text": []byte("hello"), "signature only": pngSignature, "cut off": good[:len(good)/2],
		"animated": insertAfterHeader(good, chunkBytes("acTL", make([]byte, 8))), "huge": huge,
	} {
		if _, err := compressPNG(input, options{256, true}); err == nil {
			t.Errorf("%s: expected an error", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
	}
}
