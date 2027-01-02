package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"testing"
)

// play returns what a viewer would show after each frame
func play(t *testing.T, data []byte) ([]*image.NRGBA, *gif.GIF) {
	t.Helper()
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("output is not a valid GIF: %v", err)
	}
	screen := image.NewNRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	var shown []*image.NRGBA
	for _, frame := range g.Image {
		draw.Draw(screen, frame.Rect, frame, frame.Rect.Min, draw.Over)
		shown = append(shown, &image.NRGBA{Pix: bytes.Clone(screen.Pix), Stride: screen.Stride, Rect: screen.Rect})
	}
	return shown, g
}

func makeGIF(t *testing.T, opts options, frames ...*image.NRGBA) []byte {
	t.Helper()
	m, err := newGIFMaker(frames[0].Rect.Dx(), frames[0].Rect.Dy(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range frames {
		if err := m.add(f.Pix, 10); err != nil {
			t.Fatal(err)
		}
	}
	data, err := m.finish()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func averageError(a, b *image.NRGBA) float64 {
	sum := 0
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		sum += max(d, -d)
	}
	return float64(sum) / float64(len(a.Pix))
}

// A square moving over a gradient
func movingSquare(step int) *image.NRGBA {
	return smallImage(func(x, y int) color.NRGBA {
		if x >= step*10 && x < step*10+30 && y >= 40 && y < 70 {
			return color.NRGBA{250, 30, 30, 255}
		}
		return color.NRGBA{uint8(x), uint8(y * 2), 120, 255}
	})
}

func smallImage(at func(x, y int) color.NRGBA) *image.NRGBA { return drawPixels(200, 100, at) }

func TestGIFPlaysBackCorrectly(t *testing.T) {
	frames := []*image.NRGBA{movingSquare(0), movingSquare(1), movingSquare(2), movingSquare(9)}
	for _, colors := range []int{256, 64, 8} {
		for _, dither := range []bool{true, false} {
			shown, g := play(t, makeGIF(t, options{colors, dither}, frames...))
			if len(shown) != len(frames) || g.LoopCount != 0 {
				t.Fatalf("%d frames, loop %d", len(shown), g.LoopCount)
			}
			limit := map[int]float64{256: 4, 64: 8, 8: 25}[colors]
			for i := range frames {
				if e := averageError(shown[i], frames[i]); e > limit {
					t.Errorf("colors=%d dither=%v frame %d: average error %.1f", colors, dither, i, e)
				}
			}
			if g.Image[1].Rect != image.Rect(0, 40, 40, 70) {
				t.Errorf("second frame covers %v, more than what changed", g.Image[1].Rect)
			}
		}
	}
}

func TestStillFramesAreMerged(t *testing.T) {
	a, b := movingSquare(0), movingSquare(1)
	_, g := play(t, makeGIF(t, options{256, true}, a, a, a, b, b))
	if len(g.Image) != 2 || g.Delay[0] != 30 || g.Delay[1] != 20 {
		t.Errorf("%d frames with delays %v", len(g.Image), g.Delay)
	}
}

// Every step is below the tolerance, but the picture must still follow the fade
func TestSlowFadeDoesNotStick(t *testing.T) {
	var frames []*image.NRGBA
	for i := range 60 {
		frames = append(frames, smallImage(func(x, y int) color.NRGBA { return color.NRGBA{uint8(i * 2), uint8(i * 2), uint8(i * 2), 255} }))
	}
	shown, _ := play(t, makeGIF(t, options{256, true}, frames...))
	if e := averageError(shown[len(shown)-1], frames[len(frames)-1]); e > 5 {
		t.Errorf("the last frame is off by %.1f", e)
	}
}

func TestGIFErrors(t *testing.T) {
	if _, err := newGIFMaker(0, 10, options{256, true}); err == nil {
		t.Error("expected an error for a zero width")
	}
	m, _ := newGIFMaker(10, 10, options{256, true})
	if m.add(make([]byte, 7), 10) == nil {
		t.Error("expected an error for a wrong frame size")
	}
	if _, err := m.finish(); err == nil {
		t.Error("expected an error without frames")
	}
}
