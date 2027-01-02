package main

import (
	"image"
	"image/color"
	"math"
	"sort"
)

/*
Reducing an image to a small palette:

 1. Count similar colours together in a histogram.
 2. Median cut: keep splitting the most varied group of colours until there are enough groups.
 3. K-means: move each palette colour to the average of the colours that use it.
 4. Give every pixel its nearest palette colour, optionally spreading the error (dithering).

Colours are premultiplied by alpha, so the hidden colour of a nearly transparent pixel barely counts.
Opaque and see-through pixels never share palette entries, so solid areas always stay solid.
*/

type vec [4]float32 // premultiplied red, green, blue, then alpha, each 0 to 255

// The eye is most sensitive to green, then red, then blue
var channelWeight = vec{2, 4, 1.5, 3}

func distance(a, b *vec) float32 {
	d0, d1, d2, d3 := a[0]-b[0], a[1]-b[1], a[2]-b[2], a[3]-b[3]
	return d0*d0*channelWeight[0] + d1*d1*channelWeight[1] + d2*d2*channelWeight[2] + d3*d3*channelWeight[3]
}

func premultiply(p []uint8) vec {
	alpha := float32(p[3]) / 255
	return vec{float32(p[0]) * alpha, float32(p[1]) * alpha, float32(p[2]) * alpha, float32(p[3])}
}

type bin struct {
	color  vec
	weight float32
}

// Colours are grouped by 6 bits of red, green and blue and 4 bits of alpha. The top alpha value means opaque.
const (
	opaqueAlpha = 15
	binCount    = 1 << 22
)

// Reused for every image, because a GIF needs them for each frame. Nothing here runs in parallel.
var (
	binSlots     [binCount]int32
	nearestCache [binCount]uint16
)

func binIndex(c *vec, opaque bool) int {
	alpha := opaqueAlpha
	if !opaque {
		alpha = min(int(c[3])>>4, opaqueAlpha-1)
	}
	return alpha<<18 | int(c[0])>>2<<12 | int(c[1])>>2<<6 | int(c[2])>>2
}

// histogram returns the colours of opaque and see-through pixels, ignoring fully transparent ones
func histogram(img *image.NRGBA) (opaque, translucent []bin, hasClear bool) {
	slots := binSlots[:]
	clear(slots)
	var bins []bin
	var isOpaque []bool
	for i := 0; i+3 < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		if p[3] == 0 {
			hasClear = true
			continue
		}
		c := premultiply(p)
		index := binIndex(&c, p[3] == 255)
		if slots[index] == 0 {
			bins = append(bins, bin{})
			isOpaque = append(isOpaque, p[3] == 255)
			slots[index] = int32(len(bins))
		}
		b := &bins[slots[index]-1]
		b.weight++
		// A running average stays accurate where a float32 sum over millions of pixels wouldn't
		for k := range c {
			b.color[k] += (c[k] - b.color[k]) / b.weight
		}
	}
	for i, b := range bins {
		// Soften the counts so that small but distinct details still get a colour
		b.weight = float32(math.Pow(float64(b.weight), 0.6))
		if isOpaque[i] {
			opaque = append(opaque, b)
		} else {
			translucent = append(translucent, b)
		}
	}
	return opaque, translucent, hasClear
}

type box struct {
	bins  []bin
	mean  vec
	error float64 // total weighted distance from the mean
	axis  int     // the channel that varies most
}

func newBox(bins []bin) box {
	var sum, squares [4]float64
	var total float64
	for i := range bins {
		w := float64(bins[i].weight)
		total += w
		for k, v := range bins[i].color {
			sum[k] += w * float64(v)
			squares[k] += w * float64(v) * float64(v)
		}
	}
	b := box{bins: bins}
	most := -1.0
	for k := range sum {
		b.mean[k] = float32(sum[k] / total)
		variance := (squares[k] - sum[k]*sum[k]/total) * float64(channelWeight[k])
		b.error += max(variance, 0)
		if variance > most {
			most, b.axis = variance, k
		}
	}
	return b
}

// medianCut picks count starting colours
func medianCut(bins []bin, count int) []vec {
	if len(bins) == 0 || count == 0 {
		return nil
	}
	boxes := []box{newBox(bins)}
	for len(boxes) < count {
		worst := -1
		for i := range boxes {
			if len(boxes[i].bins) > 1 && (worst < 0 || boxes[i].error > boxes[worst].error) {
				worst = i
			}
		}
		if worst < 0 {
			break
		}
		b := boxes[worst]
		sort.Slice(b.bins, func(i, j int) bool { return b.bins[i].color[b.axis] < b.bins[j].color[b.axis] })
		cut := sort.Search(len(b.bins), func(i int) bool { return b.bins[i].color[b.axis] > b.mean[b.axis] })
		cut = min(max(cut, 1), len(b.bins)-1)
		boxes[worst] = newBox(b.bins[:cut])
		boxes = append(boxes, newBox(b.bins[cut:]))
	}
	colors := make([]vec, len(boxes))
	for i := range boxes {
		colors[i] = boxes[i].mean
	}
	return colors
}

func nearest(colors []vec, c *vec) int {
	best, bestDistance := 0, float32(math.MaxFloat32)
	for i := range colors {
		if d := distance(&colors[i], c); d < bestDistance {
			best, bestDistance = i, d
		}
	}
	return best
}

func refine(colors []vec, bins []bin, passes int) {
	for range passes {
		sums := make([][5]float64, len(colors))
		for i := range bins {
			s := &sums[nearest(colors, &bins[i].color)]
			w := float64(bins[i].weight)
			for k, v := range bins[i].color {
				s[k] += w * float64(v)
			}
			s[4] += w
		}
		for i := range colors {
			if sums[i][4] > 0 {
				for k := range colors[i] {
					colors[i][k] = float32(sums[i][k] / sums[i][4])
				}
			}
		}
	}
}

// group is a set of palette colours that only one kind of pixel may use
type group struct {
	colors []vec
	offset int       // position in the final palette
	accept []float32 // a pixel this close to a colour can't be closer to any other
}

func newGroup(colors []vec, offset int) group {
	g := group{colors, offset, make([]float32, len(colors))}
	for i := range colors {
		g.accept[i] = math.MaxFloat32
		for j := range colors {
			if i != j {
				// Half the distance, squared
				g.accept[i] = min(g.accept[i], distance(&colors[i], &colors[j])/4)
			}
		}
	}
	return g
}

// quantize draws the image with at most count colours. More passes give better colours but take longer.
func quantize(img *image.NRGBA, count int, dither bool, passes int) *image.Paletted {
	opaqueBins, translucentBins, hasClear := histogram(img)
	available := count
	if hasClear {
		available--
	}
	// Share the palette by how varied each kind of pixel is
	translucentCount := 0
	if len(opaqueBins) == 0 {
		translucentCount = available
	} else if len(translucentBins) > 0 {
		a, b := math.Sqrt(float64(len(translucentBins))), math.Sqrt(float64(len(opaqueBins)))
		translucentCount = min(max(int(float64(available)*a/(a+b)), 1), available-1, len(translucentBins))
	}
	translucent := medianCut(translucentBins, translucentCount)
	opaque := medianCut(opaqueBins, available-len(translucent))
	refine(translucent, translucentBins, passes)
	refine(opaque, opaqueBins, passes)

	// See-through colours come first, because PNG stores alpha only up to the last one
	var palette color.Palette
	if hasClear {
		palette = append(palette, color.NRGBA{})
	}
	translucentGroup := newGroup(translucent, len(palette))
	for i := range translucent {
		palette = append(palette, roundColor(&translucent[i], false))
	}
	opaqueGroup := newGroup(opaque, len(palette))
	for i := range opaque {
		palette = append(palette, roundColor(&opaque[i], true))
	}

	dst := image.NewPaletted(img.Rect, palette)
	assign(img, dst, &opaqueGroup, &translucentGroup, dither)
	return dst
}

// roundColor converts to a stored colour and updates c to match, so dithering corrects for the rounding
func roundColor(c *vec, opaque bool) color.NRGBA {
	round := func(v float32) uint8 { return uint8(min(max(v+0.5, 0), 255)) }
	alpha := uint8(255)
	if !opaque {
		alpha = min(max(round(c[3]), 1), 254)
	}
	scale := 255 / float32(alpha)
	out := color.NRGBA{round(c[0] * scale), round(c[1] * scale), round(c[2] * scale), alpha}
	*c = premultiply([]uint8{out.R, out.G, out.B, out.A})
	return out
}

// How much of each pixel's error is passed on. Less than all of it gives less noise and smaller files.
const ditherStrength = 0.8

func assign(img *image.NRGBA, dst *image.Paletted, opaque, translucent *group, dither bool) {
	width, height := img.Rect.Dx(), img.Rect.Dy()
	cache := nearestCache[:] // nearest colour + 1 for each histogram bin
	clear(cache)
	// Errors for this row and the next, with a spare pixel at both ends
	current, next := make([]vec, width+2), make([]vec, width+2)
	last := [2]int{}

	for y := 0; y < height; y++ {
		// Alternate direction on each row to avoid visible diagonal patterns
		x, end, step := 0, width, 1
		if y%2 == 1 {
			x, end, step = width-1, -1, -1
		}
		for ; x != end; x += step {
			p := img.Pix[y*img.Stride+x*4:][:4]
			if p[3] == 0 {
				continue // fully transparent is always the first palette entry
			}
			c := premultiply(p)
			g, kind := opaque, 0
			if p[3] != 255 {
				g, kind = translucent, 1
			}
			if dither {
				e := &current[x+1]
				for k := range c {
					c[k] = min(max(c[k]+e[k], 0), 255)
				}
				if kind == 0 {
					c[3] = 255
				}
			}

			choice := last[kind]
			if distance(&g.colors[choice], &c) > g.accept[choice] {
				slot := &cache[binIndex(&c, kind == 0)]
				if *slot == 0 {
					*slot = uint16(nearest(g.colors, &c)) + 1
				}
				choice = int(*slot) - 1
				last[kind] = choice
			}
			dst.Pix[y*dst.Stride+x] = uint8(g.offset + choice)

			if dither {
				// Floyd-Steinberg
				for k := range c {
					e := (c[k] - g.colors[choice][k]) * ditherStrength / 16
					current[x+1+step][k] += e * 7
					next[x+1-step][k] += e * 3
					next[x+1][k] += e * 5
					next[x+1+step][k] += e
				}
			}
		}
		current, next = next, current
		clear(next)
	}
}
