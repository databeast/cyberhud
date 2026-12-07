package source

import (
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"image"
	"math"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// The rasterizer below reproduces what the website's Canvas 2D calls do
// (website/src/animations/geometric/renderer.ts):
//
//   - renderSquare: ctx.strokeRect with lineWidth 2 and a translucent hsla()
//     colour, rotated about the rectangle's centre. The stroke is antialiased,
//     with fractional pixel coverage on its edges.
//   - renderGlowLayer: the same stroke in a lighter colour with
//     shadowBlur = MIN_GLOW_SPREAD_PX*2. The canvas spec blurs the drawn
//     shape's alpha with a Gaussian of sigma = shadowBlur/2, multiplies it by
//     the shadow colour's alpha, and paints it beneath the shape.
//
// The image is premultiplied RGBA, as image.RGBA requires, composited with the
// Porter-Duff "over" operator exactly as a canvas does.

const (
	// strokeWidth is the canvas lineWidth used for every outline.
	strokeWidth = 2.0
	// glowBlurPx is the canvas shadowBlur for the glow layer.
	glowBlurPx = MinGlowSpreadPx * 2
	// aaGrid is the per-axis supersampling grid for edge pixels.
	aaGrid = 4
)

// RenderFrame renders the geometric frame for the given clusters and fragments.
//
// fade is how the panel realises partial opacity. Blend panels (color and
// grayscale) get the website's look: translucent antialiased outlines and a
// glow. Dissolve panels (1-bit) have no mid-levels, so a translucent green
// outline would never light a pixel; there every outline is drawn white and
// crisp, and its opacity dissolves it through the shared ordered-dither mask,
// so outlines still materialise and fade out on their own cycles. Glow and
// fragments are not drawn on 1-bit panels.
func RenderFrame(clusters []ClusterConfig, fragments []ActiveFragment, time float64, panelW, panelH int, glowIntensity float64, fade texteffect.FadeStyle) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, panelW, panelH))

	type rectData struct {
		absX, absY float64
		sq         SquareConfig
		opacity    float64
		cluster    *ClusterConfig
	}

	var allRects []rectData
	var glowCandidates []rectData

	for ci := range clusters {
		cl := &clusters[ci]
		elapsed := time - cl.SpawnTime
		if elapsed <= 0 {
			continue
		}
		fadeInFactor := elapsed / cl.FadeInDuration
		if fadeInFactor > 1.0 {
			fadeInFactor = 1.0
		}
		var glowCandidate *rectData
		for si := range cl.Squares {
			sq := cl.Squares[si]
			absX := (cl.CenterXPct/100.0)*float64(panelW) + sq.OffsetX
			absY := (cl.CenterYPct/100.0)*float64(panelH) + sq.OffsetY
			dist := math.Sqrt(sq.OffsetX*sq.OffsetX + sq.OffsetY*sq.OffsetY)
			fadeOp := ComputeFadeOpacity(time, sq.PhaseOffset, sq.CycleDuration, sq.PeakOpacity)
			glowMult := ComputeGlowMultiplier(dist, cl.BoundingRadius)
			opacity := fadeOp * glowMult * fadeInFactor
			opacity = math.Min(opacity, centralZoneOpacityCap(absX, panelW))
			rd := rectData{absX: absX, absY: absY, sq: sq, opacity: opacity, cluster: cl}
			allRects = append(allRects, rd)
			if opacity > 0.05 {
				if glowCandidate == nil || sq.Size >= glowCandidate.sq.Size {
					rdCopy := rd
					glowCandidate = &rdCopy
				}
			}
		}
		if glowCandidate != nil {
			glowCandidates = append(glowCandidates, *glowCandidate)
		}
	}

	if fade == texteffect.Dissolve {
		for _, rd := range allRects {
			renderSquareMono(img, rd.absX, rd.absY, rd.sq, rd.opacity)
		}
		return img
	}

	for _, gc := range glowCandidates {
		renderGlow(img, gc.absX, gc.absY, gc.sq, gc.opacity, glowIntensity)
	}
	for _, rd := range allRects {
		if rd.opacity <= 0 {
			continue
		}
		renderSquare(img, rd.absX, rd.absY, rd.sq, rd.opacity)
	}
	for _, f := range fragments {
		fOpacity := ComputeFragmentOpacity(f, time)
		if fOpacity <= 0 {
			continue
		}
		fOpacity = math.Min(fOpacity, centralZoneOpacityCap(f.X, panelW))
		if fOpacity <= 0 {
			continue
		}
		renderFragmentText(img, f, fOpacity)
	}

	return img
}

// over composites the straight-alpha colour (r, g, b in 0..255) at alpha a
// (0..1) onto the premultiplied pixel at (x, y), clipped to the image.
func over(img *image.RGBA, x, y int, r, g, b, a float64) {
	if a <= 0 || !(image.Point{X: x, Y: y}).In(img.Rect) {
		return
	}
	if a > 1 {
		a = 1
	}
	off := img.PixOffset(x, y)
	inv := 1 - a
	img.Pix[off+0] = clampByte(r*a + float64(img.Pix[off+0])*inv)
	img.Pix[off+1] = clampByte(g*a + float64(img.Pix[off+1])*inv)
	img.Pix[off+2] = clampByte(b*a + float64(img.Pix[off+2])*inv)
	img.Pix[off+3] = clampByte(255*a + float64(img.Pix[off+3])*inv)
}

func clampByte(v float64) uint8 {
	v = math.Round(v)
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}



// strokeRect is a rotated rectangle outline: the canvas strokeRect(-w/2, -h/2,
// w, h) after translate(cx, cy) and rotate(rotation), stroked strokeWidth wide.
type strokeRect struct {
	cx, cy     float64
	hw, hh     float64 // half width and height of the path
	cos, sin   float64
	outerHW    float64 // path edge plus half the stroke
	outerHH    float64
	innerHW    float64 // path edge minus half the stroke
	innerHH    float64
	boundHalfX float64 // axis-aligned extent of the outer rectangle
	boundHalfY float64
}

func newStrokeRect(cx, cy float64, sq SquareConfig) strokeRect {
	w := sq.Size * sq.Aspect
	h := sq.Size
	rad := sq.Rotation * math.Pi / 180
	g := strokeRect{
		cx: cx, cy: cy,
		hw: w / 2, hh: h / 2,
		cos: math.Cos(rad), sin: math.Sin(rad),
	}
	g.outerHW = g.hw + strokeWidth/2
	g.outerHH = g.hh + strokeWidth/2
	g.innerHW = g.hw - strokeWidth/2
	g.innerHH = g.hh - strokeWidth/2
	g.boundHalfX = g.outerHW*math.Abs(g.cos) + g.outerHH*math.Abs(g.sin)
	g.boundHalfY = g.outerHW*math.Abs(g.sin) + g.outerHH*math.Abs(g.cos)
	return g
}

// local maps a point on the canvas into the rectangle's own frame.
func (g strokeRect) local(px, py float64) (float64, float64) {
	dx, dy := px-g.cx, py-g.cy
	return dx*g.cos + dy*g.sin, -dx*g.sin + dy*g.cos
}

// inStroke reports whether a local point lies on the stroked outline.
func (g strokeRect) inStroke(lx, ly float64) bool {
	ax, ay := math.Abs(lx), math.Abs(ly)
	if ax > g.outerHW || ay > g.outerHH {
		return false
	}
	return !(ax < g.innerHW && ay < g.innerHH)
}

// bounds is the pixel rectangle the outline can touch.
func (g strokeRect) bounds() image.Rectangle {
	return image.Rect(
		int(math.Floor(g.cx-g.boundHalfX)), int(math.Floor(g.cy-g.boundHalfY)),
		int(math.Ceil(g.cx+g.boundHalfX)), int(math.Ceil(g.cy+g.boundHalfY)),
	)
}

// coverage returns the fraction of pixel (x, y) the outline covers. Pixels
// clearly inside the hollow or outside the stroke return without sampling;
// edge pixels are supersampled on an aaGrid x aaGrid grid.
func (g strokeRect) coverage(x, y int) float64 {
	const half = 0.7072 // half a pixel diagonal
	lx, ly := g.local(float64(x)+0.5, float64(y)+0.5)
	ax, ay := math.Abs(lx), math.Abs(ly)
	if ax > g.outerHW+half || ay > g.outerHH+half {
		return 0
	}
	if ax < g.innerHW-half && ay < g.innerHH-half {
		return 0
	}
	hit := 0
	for j := 0; j < aaGrid; j++ {
		for i := 0; i < aaGrid; i++ {
			sx := float64(x) + (float64(i)+0.5)/aaGrid
			sy := float64(y) + (float64(j)+0.5)/aaGrid
			if g.inStroke(g.local(sx, sy)) {
				hit++
			}
		}
	}
	return float64(hit) / (aaGrid * aaGrid)
}

// renderSquare strokes one rectangle outline, as the website's renderSquare.
func renderSquare(img *image.RGBA, absX, absY float64, sq SquareConfig, opacity float64) {
	if opacity <= 0 {
		return
	}
	g := newStrokeRect(absX, absY, sq)
	r, gr, b := hslToRGB(sq.Color)
	area := g.bounds().Intersect(img.Rect)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if c := g.coverage(x, y); c > 0 {
				over(img, x, y, r, gr, b, c*opacity)
			}
		}
	}
}

// renderSquareMono strokes one outline for a 1-bit panel: white, crisp (a pixel
// is on when the stroke covers at least half of it), and dissolved by its
// opacity. Opacity is measured against PeakOpacityMax, so the brightest
// outline the website ever draws is solid on a 1-bit panel and fainter ones
// are proportionally sparser.
func renderSquareMono(img *image.RGBA, absX, absY float64, sq SquareConfig, opacity float64) {
	if opacity <= 0 {
		return
	}
	f := texteffect.FadeFromOpacity(opacity / PeakOpacityMax)
	g := newStrokeRect(absX, absY, sq)
	area := g.bounds().Intersect(img.Rect)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if g.coverage(x, y) < 0.5 || texteffect.Coverage(x, y, f, texteffect.Dissolve) == 0 {
				continue
			}
			over(img, x, y, 255, 255, 255, 1)
		}
	}
}

// renderGlow paints the glow layer of the website's renderGlowLayer: the
// outline in the lighter glow colour, with a Gaussian shadow of the same
// colour beneath it. glowIntensity scales both layers' alpha.
func renderGlow(img *image.RGBA, absX, absY float64, sq SquareConfig, opacity, glowIntensity float64) {
	if glowIntensity <= 0 || opacity <= 0 {
		return
	}
	g := newStrokeRect(absX, absY, sq)
	r, gr, b := hslToRGB(ComputeGlowColor(sq.Color))
	alpha := opacity * glowIntensity

	// The shadow source is the outline drawn at its own alpha, so the shadow's
	// alpha is that alpha times the shadow colour's alpha (alpha squared).
	sigma := glowBlurPx / 2.0
	radius := int(math.Ceil(3 * sigma))
	box := g.bounds().Inset(-radius)
	w, h := box.Dx(), box.Dy()
	mask := make([]float32, w*h)
	shape := g.bounds()
	for y := shape.Min.Y; y < shape.Max.Y; y++ {
		for x := shape.Min.X; x < shape.Max.X; x++ {
			if c := g.coverage(x, y); c > 0 {
				mask[(y-box.Min.Y)*w+(x-box.Min.X)] = float32(c * alpha)
			}
		}
	}
	gaussianBlur(mask, w, h, sigma)

	visible := box.Intersect(img.Rect)
	for y := visible.Min.Y; y < visible.Max.Y; y++ {
		for x := visible.Min.X; x < visible.Max.X; x++ {
			if m := float64(mask[(y-box.Min.Y)*w+(x-box.Min.X)]); m > 0 {
				over(img, x, y, r, gr, b, m*alpha)
			}
		}
	}

	area := shape.Intersect(img.Rect)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if c := g.coverage(x, y); c > 0 {
				over(img, x, y, r, gr, b, c*alpha)
			}
		}
	}
}

// gaussianBlur blurs a w x h single-channel buffer in place with a separable
// Gaussian of the given sigma, treating everything outside the buffer as zero.
func gaussianBlur(buf []float32, w, h int, sigma float64) {
	radius := int(math.Ceil(3 * sigma))
	kernel := make([]float32, 2*radius+1)
	var sum float64
	for i := range kernel {
		d := float64(i - radius)
		v := math.Exp(-d * d / (2 * sigma * sigma))
		kernel[i] = float32(v)
		sum += v
	}
	for i := range kernel {
		kernel[i] = float32(float64(kernel[i]) / sum)
	}

	tmp := make([]float32, len(buf))
	for y := 0; y < h; y++ {
		row := buf[y*w : (y+1)*w]
		out := tmp[y*w : (y+1)*w]
		for x := 0; x < w; x++ {
			var acc float32
			for k := -radius; k <= radius; k++ {
				if sx := x + k; sx >= 0 && sx < w {
					acc += row[sx] * kernel[k+radius]
				}
			}
			out[x] = acc
		}
	}
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			var acc float32
			for k := -radius; k <= radius; k++ {
				if sy := y + k; sy >= 0 && sy < h {
					acc += tmp[sy*w+x] * kernel[k+radius]
				}
			}
			buf[y*w+x] = acc
		}
	}
}

// renderFragmentText marks where a pseudocode fragment sits. It is still an
// outline placeholder, not real text.
func renderFragmentText(img *image.RGBA, f ActiveFragment, opacity float64) {
	if opacity <= 0 {
		return
	}
	w := int(math.Max(8, float64(len(f.Text))*f.FontSize*0.55))
	h := int(math.Max(8, f.FontSize*0.9))
	x0 := int(math.Round(f.X))
	y0 := int(math.Round(f.Y))
	r, g, b := hslToRGB(f.Color)
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if x == x0 || x == x0+w-1 || y == y0 || y == y0+h-1 {
				over(img, x, y, r, g, b, opacity)
			}
		}
	}
}

// hslToRGB converts a colour (hue 0-360, saturation and lightness 0-100) to
// straight RGB in 0..255.
func hslToRGB(c HSLColor) (r, g, b float64) {
	r, g, b = sharedcolor.HSL(c.H/360.0, c.S/100.0, c.L/100.0)
	return r * 255, g * 255, b * 255
}
