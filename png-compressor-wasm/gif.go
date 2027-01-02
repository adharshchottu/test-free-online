package main

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
)

/*
gifMaker builds an animated GIF one frame at a time, so the original frames don't all need to fit in memory.

Each frame gets its own palette and only stores the pixels that changed. The rest are left transparent,
so the previous frame shows through. This keeps files small and stops still areas from flickering.
*/
type gifMaker struct {
	opts      options
	tolerance int // how much a colour channel may change before the pixel is drawn again
	// shown holds the source colour of every pixel when it was last drawn. Comparing with this, and not
	// with the previous frame, means slow fades can't drift further than the tolerance.
	shown *image.NRGBA
	out   gif.GIF
}

func newGIFMaker(width, height int, opts options) (*gifMaker, error) {
	if width < 1 || height < 1 || width > 2000 || height > 2000 {
		return nil, errors.New("the GIF size isn't supported")
	}
	if opts.Colors < 8 || opts.Colors > 256 {
		return nil, errors.New("the number of colours isn't supported")
	}
	tolerance := 12
	if opts.Colors > 128 {
		tolerance = 5
	} else if opts.Colors > 64 {
		tolerance = 8
	}
	return &gifMaker{
		opts:      opts,
		tolerance: tolerance,
		shown:     image.NewNRGBA(image.Rect(0, 0, width, height)),
		out:       gif.GIF{Config: image.Config{Width: width, Height: height}}, // LoopCount 0 repeats forever
	}, nil
}

// add appends a frame of opaque RGBA pixels, shown for delay hundredths of a second
func (m *gifMaker) add(pix []byte, delay int) error {
	if len(pix) != len(m.shown.Pix) {
		return errors.New("a frame has the wrong size")
	}
	area := m.shown.Rect
	if len(m.out.Image) > 0 {
		area = m.changedArea(pix)
		if area.Empty() {
			m.out.Delay[len(m.out.Delay)-1] += delay
			return nil
		}
	}

	first := len(m.out.Image) == 0
	part := image.NewNRGBA(image.Rect(0, 0, area.Dx(), area.Dy()))
	for y := range area.Dy() {
		for x := range area.Dx() {
			at := m.shown.PixOffset(area.Min.X+x, area.Min.Y+y)
			if !first && !m.changed(pix, at) {
				continue // stays transparent
			}
			copy(m.shown.Pix[at:at+3], pix[at:at+3])
			to := part.PixOffset(x, y)
			copy(part.Pix[to:to+3], pix[at:at+3])
			part.Pix[to+3] = 255
		}
	}

	frame := quantize(part, m.opts.Colors, m.opts.Dither, 1)
	frame.Rect = frame.Rect.Add(area.Min)
	m.out.Image = append(m.out.Image, frame)
	m.out.Delay = append(m.out.Delay, delay)
	m.out.Disposal = append(m.out.Disposal, gif.DisposalNone)
	return nil
}

func (m *gifMaker) changed(pix []byte, at int) bool {
	a, b := m.shown.Pix[at:at+3], pix[at:at+3]
	for k := range 3 {
		if d := int(a[k]) - int(b[k]); d > m.tolerance || -d > m.tolerance {
			return true
		}
	}
	return false
}

// changedArea is the smallest rectangle around every pixel that needs drawing again
func (m *gifMaker) changedArea(pix []byte) image.Rectangle {
	width, height := m.shown.Rect.Dx(), m.shown.Rect.Dy()
	area := image.Rectangle{Min: image.Pt(width, height)}
	for y := range height {
		for x := range width {
			if m.changed(pix, (y*width+x)*4) {
				area.Min.X, area.Min.Y = min(area.Min.X, x), min(area.Min.Y, y)
				area.Max.X, area.Max.Y = max(area.Max.X, x+1), y+1
			}
		}
	}
	return area
}

func (m *gifMaker) finish() ([]byte, error) {
	if len(m.out.Image) == 0 {
		return nil, errors.New("there are no frames")
	}
	var buffer bytes.Buffer
	if err := gif.EncodeAll(&buffer, &m.out); err != nil {
		return nil, errors.New("the GIF couldn't be saved")
	}
	return buffer.Bytes(), nil
}
