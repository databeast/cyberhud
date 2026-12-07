package testsnapshot

import (
	"image"
	"image/color"
	"image/gif"
	"sort"
	"time"
)

// gifMaxColors is the GIF format's per-frame palette limit.
const gifMaxColors = 256

// gifTimeline converts a fixed frame interval into per-frame GIF delays.
//
// GIF delays are whole centiseconds, so most render intervals (33ms at 30fps)
// cannot be represented exactly. Rounding each frame on its own drifts: 33ms
// rounds to 3cs, and a 30-second capture would play back in 27 seconds. The
// timeline instead rounds the cumulative elapsed time and emits the difference,
// so frame N is always shown within half a centisecond of when the hardware
// would show it.
type gifTimeline struct {
	interval time.Duration
	frames   int
	emitted  int // centiseconds handed out so far
}

// next returns the delay, in centiseconds, for the next frame.
func (tl *gifTimeline) next() int {
	tl.frames++
	elapsed := time.Duration(tl.frames) * tl.interval
	target := int((elapsed + 5*time.Millisecond) / (10 * time.Millisecond))
	d := target - tl.emitted
	tl.emitted = target
	return d
}

// palettize converts one panel-output frame into a GIF frame.
//
// Panel output from pngpanel.Convert is *image.Gray for mono and grayscale
// panels and full RGBA for color panels. Gray frames always fit a 256-entry
// palette and are exact. A color frame is exact when it uses at most 256
// distinct colors, which covers flat-colored UI; otherwise it is reduced by
// median cut without dithering, and lossy reports true. Dithering is avoided
// because it invents a pixel pattern the hardware never shows.
func palettize(img image.Image) (frame *image.Paletted, lossy bool) {
	b := img.Bounds()

	if g, ok := img.(*image.Gray); ok {
		var used [256]bool
		for _, v := range g.Pix {
			used[v] = true
		}
		pal := make(color.Palette, 0, 256)
		var index [256]uint8
		for v := 0; v < 256; v++ {
			if used[v] {
				index[v] = uint8(len(pal))
				pal = append(pal, color.Gray{Y: uint8(v)})
			}
		}
		frame = image.NewPaletted(b, pal)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			src := g.Pix[(y-b.Min.Y)*g.Stride:]
			dst := frame.Pix[(y-b.Min.Y)*frame.Stride:]
			for x := 0; x < b.Dx(); x++ {
				dst[x] = index[src[x]]
			}
		}
		return frame, false
	}

	pixels := make([]uint32, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			pixels = append(pixels, packRGB(img.At(x, y)))
		}
	}

	counts := make(map[uint32]int)
	for _, p := range pixels {
		counts[p]++
	}

	var pal color.Palette
	lookup := make(map[uint32]uint8, len(counts))
	if len(counts) <= gifMaxColors {
		keys := make([]uint32, 0, len(counts))
		for k := range counts {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		for i, k := range keys {
			pal = append(pal, unpackRGB(k))
			lookup[k] = uint8(i)
		}
	} else {
		lossy = true
		pal = medianCut(counts, gifMaxColors)
		for k := range counts {
			lookup[k] = uint8(pal.Index(unpackRGB(k)))
		}
	}

	frame = image.NewPaletted(b, pal)
	for i, p := range pixels {
		frame.Pix[(i/b.Dx())*frame.Stride+i%b.Dx()] = lookup[p]
	}
	return frame, lossy
}

// packRGB reduces a color to 0xRRGGBB. Panel output is opaque, so alpha is
// dropped.
func packRGB(c color.Color) uint32 {
	r, g, b, _ := c.RGBA()
	return (r>>8)<<16 | (g>>8)<<8 | b>>8
}

func unpackRGB(p uint32) color.RGBA {
	return color.RGBA{R: uint8(p >> 16), G: uint8(p >> 8), B: uint8(p), A: 0xff}
}

// colorBox is one median-cut bucket of distinct colors with their pixel counts.
type colorBox struct {
	colors []uint32
	counts []int
}

// channelRange returns the channel (16, 8, 0 bit shift) with the widest spread
// in the box and that spread.
func (bx *colorBox) channelRange() (shift uint, spread int) {
	spread = -1
	for _, s := range []uint{16, 8, 0} {
		lo, hi := 255, 0
		for _, c := range bx.colors {
			v := int(c>>s) & 0xff
			lo, hi = min(lo, v), max(hi, v)
		}
		if hi-lo > spread {
			shift, spread = s, hi-lo
		}
	}
	return shift, spread
}

// mean returns the pixel-count-weighted average color of the box.
func (bx *colorBox) mean() color.RGBA {
	var r, g, b, n int
	for i, c := range bx.colors {
		w := bx.counts[i]
		r += int(c>>16&0xff) * w
		g += int(c>>8&0xff) * w
		b += int(c&0xff) * w
		n += w
	}
	return color.RGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: 0xff}
}

// medianCut reduces a color histogram to at most n representative colors.
//
// Each round splits the box with the widest single-channel spread at the
// pixel-weighted median of that channel, so heavily used colors (backgrounds,
// text) keep close representatives.
func medianCut(counts map[uint32]int, n int) color.Palette {
	root := &colorBox{}
	for c, k := range counts {
		root.colors = append(root.colors, c)
		root.counts = append(root.counts, k)
	}
	boxes := []*colorBox{root}

	for len(boxes) < n {
		best, bestSpread := -1, 0
		for i, bx := range boxes {
			if len(bx.colors) < 2 {
				continue
			}
			if _, s := bx.channelRange(); s > bestSpread {
				best, bestSpread = i, s
			}
		}
		if best < 0 {
			break
		}
		bx := boxes[best]
		shift, _ := bx.channelRange()

		idx := make([]int, len(bx.colors))
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool {
			return (bx.colors[idx[a]]>>shift)&0xff < (bx.colors[idx[b]]>>shift)&0xff
		})
		total := 0
		for _, k := range bx.counts {
			total += k
		}
		split, acc := 1, 0
		for i, j := range idx {
			acc += bx.counts[j]
			if acc*2 >= total {
				split = i + 1
				break
			}
		}
		if split >= len(idx) {
			split = len(idx) - 1
		}

		lo, hi := &colorBox{}, &colorBox{}
		for i, j := range idx {
			dst := lo
			if i >= split {
				dst = hi
			}
			dst.colors = append(dst.colors, bx.colors[j])
			dst.counts = append(dst.counts, bx.counts[j])
		}
		boxes[best] = lo
		boxes = append(boxes, hi)
	}

	pal := make(color.Palette, len(boxes))
	for i, bx := range boxes {
		pal[i] = bx.mean()
	}
	return pal
}

// newGIF returns an empty animation that loops forever, which is how a mode
// runs on hardware.
func newGIF() *gif.GIF {
	return &gif.GIF{LoopCount: 0}
}
