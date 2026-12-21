// Command genfavicon renders the cyberhudweb favicon (gauge bars inside HUD
// corner brackets, in the web UI's palette) and writes it as a multi-size .ico.
//
// Usage, from the repository root:
//
//	go run ./buildtools/genfavicon
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const supersample = 8

var (
	colBg     = color.NRGBA{0x0b, 0x0e, 0x14, 0xff} // --bg
	colAccent = color.NRGBA{0x4f, 0xd1, 0xc5, 0xff} // --accent
	colActive = color.NRGBA{0xff, 0xd1, 0x66, 0xff} // --active
)

func main() {
	out := flag.String("o", "cmd/cyberhudweb/static/favicon.ico", "output .ico path")
	flag.Parse()

	var pngs [][]byte
	sizes := []int{16, 32, 48}
	for _, n := range sizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, render(n)); err != nil {
			fatal(err)
		}
		pngs = append(pngs, buf.Bytes())
	}
	if err := os.WriteFile(*out, encodeICO(sizes, pngs), 0o644); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", *out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "genfavicon:", err)
	os.Exit(1)
}

// shade returns the color at unit-square point (x, y), or alpha 0 outside the
// icon.
func shade(x, y float64) color.NRGBA {
	if !inRoundRect(x, y, 0, 1, 0.20) {
		return color.NRGBA{}
	}
	// Gauge bars rising left to right; the tallest is highlighted.
	const base = 0.72
	for i, top := range []float64{0.56, 0.43, 0.30} {
		x0 := 0.27 + float64(i)*0.17
		if x >= x0 && x <= x0+0.12 && y >= top && y <= base {
			if i == 2 {
				return colActive
			}
			return colAccent
		}
	}
	// Corner brackets framing the display.
	const lo, hi, t, arm = 0.07, 0.93, 0.08, 0.26
	nearX := x < lo+t || x > hi-t
	nearY := y < lo+t || y > hi-t
	armX := x < lo+arm || x > hi-arm
	armY := y < lo+arm || y > hi-arm
	if (nearX && armY) || (nearY && armX) {
		return colAccent
	}
	return colBg
}

func inRoundRect(x, y, lo, hi, r float64) bool {
	if x < lo || x > hi || y < lo || y > hi {
		return false
	}
	cx := math.Min(math.Max(x, lo+r), hi-r)
	cy := math.Min(math.Max(y, lo+r), hi-r)
	return math.Hypot(x-cx, y-cy) <= r
}

// render draws the icon at n×n with supersampled anti-aliasing.
func render(n int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for py := 0; py < n; py++ {
		for px := 0; px < n; px++ {
			var r, g, b, a float64
			for sy := 0; sy < supersample; sy++ {
				for sx := 0; sx < supersample; sx++ {
					u := (float64(px) + (float64(sx)+0.5)/supersample) / float64(n)
					v := (float64(py) + (float64(sy)+0.5)/supersample) / float64(n)
					c := shade(u, v)
					al := float64(c.A) / 255
					r += float64(c.R) * al
					g += float64(c.G) * al
					b += float64(c.B) * al
					a += al
				}
			}
			if a == 0 {
				continue
			}
			total := float64(supersample * supersample)
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(r/a + 0.5),
				G: uint8(g/a + 0.5),
				B: uint8(b/a + 0.5),
				A: uint8(a/total*255 + 0.5),
			})
		}
	}
	return img
}

// encodeICO packs PNG images into an .ico container.
func encodeICO(sizes []int, pngs [][]byte) []byte {
	var buf bytes.Buffer
	w := func(v any) { _ = binary.Write(&buf, binary.LittleEndian, v) }
	w(uint16(0))
	w(uint16(1))
	w(uint16(len(sizes)))
	offset := 6 + 16*len(sizes)
	for i, n := range sizes {
		dim := uint8(n)
		if n >= 256 {
			dim = 0
		}
		w(dim)
		w(dim)
		w(uint8(0)) // palette colors
		w(uint8(0)) // reserved
		w(uint16(1)) // planes
		w(uint16(32))
		w(uint32(len(pngs[i])))
		w(uint32(offset))
		offset += len(pngs[i])
	}
	for _, p := range pngs {
		buf.Write(p)
	}
	return buf.Bytes()
}
