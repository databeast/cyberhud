// Package waterfall draws a waterfall: a history of readings laid out as a
// grid of colored cells, time along the horizontal axis (newest at the right
// edge) and the reading's bins up the vertical one (lowest at the bottom).
// Each cell's color is its value on a color ramp. It is the two-dimensional
// sibling of sparkline: a sparkline plots one value over time, a waterfall a
// whole row of them, such as a spectrum, per-core load or per-channel signal.
package waterfall

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/widgets"
)

// Stop is one color of a ramp: the color a cell takes at value At.
type Stop struct {
	At    float64
	Color color.RGBA
}

// Config holds all parameters for waterfall rendering.
type Config struct {
	// Data is the history, one slice per moment, oldest first. Each moment's
	// slice is its bins from lowest to highest, every value normalized to
	// [0.0, 1.0]. Moments may have different numbers of bins; each is
	// stretched to the grid's rows. Only the newest Size cols moments are
	// drawn; fewer leave the left edge empty.
	Data [][]float64
	// Bounds is the pixel region to render.
	Bounds image.Rectangle
	// Block is the edge of one cell in pixels; less than one is one.
	Block int
	// Ramp colors a cell by its value, with Stops in ascending At. Colors
	// must be opaque. The zero value ramps from Background at 0 to
	// Foreground at 1.
	Ramp []Stop
	// Threshold, when above zero, makes the grid binary: a cell at or over it
	// takes the ramp's last color and every other cell Background. It is for
	// panels that cannot show a ramp.
	Threshold float64
	// Foreground is the top of the default ramp (zero value is opaque white);
	// Background fills cells at zero and the grid's empty margins (zero value is
	// opaque black).
	Foreground color.RGBA
	Background color.RGBA
}

// Widget is the persistent instance satisfying Renderable and Informer.
type Widget struct {
	cfg   Config
	opts  widgets.OptionSet
	cache widgets.RenderCache[Config, widgets.Sprite]
}

// New creates a waterfall Widget satisfying Renderable and Informer.
// It accepts optional functional options such as WithLabel.
func New(cfg Config, opts ...widgets.Option) *Widget {
	w := &Widget{
		cfg:  cfg,
		opts: widgets.ApplyOptions(opts...),
	}
	w.cache = widgets.NewRenderCache[Config, widgets.Sprite](w.renderSprite, sign)
	return w
}

// RenderFrame implements the widgets.Renderable interface.
func (w *Widget) RenderFrame() *widgets.Sprite {
	if w.cache != nil {
		return w.cache.Render(w.cfg)
	}
	return w.renderSprite(w.cfg)
}

func (w *Widget) renderSprite(cfg Config) *widgets.Sprite {
	sprite := Render(cfg)
	if sprite == nil {
		return nil
	}
	if w.opts.LabelOverride != "" {
		sprite.Label = w.opts.LabelOverride
	}
	return sprite
}

// SlowSafe implements widgets.Informer: a waterfall scrolls, so it is not safe
// on a slow panel.
func (w *Widget) SlowSafe() bool { return false }

// SetConfig replaces the widget's parameters between frames.
func (w *Widget) SetConfig(cfg Config) {
	w.cfg = cfg
}

// Size is the grid that fits bounds with cells of block pixels: how many
// moments (columns) of history it shows and how many rows its bins are
// stretched to. A caller that builds the history itself builds it at this
// size.
func Size(bounds image.Rectangle, block int) (cols, rows int) {
	block = max(1, block)
	return bounds.Dx() / block, bounds.Dy() / block
}

// Render draws the waterfall. It returns nil if Bounds hold no cell.
func Render(cfg Config) *widgets.Sprite {
	block := max(1, cfg.Block)
	cols, rows := Size(cfg.Bounds, block)
	if cols < 1 || rows < 1 {
		return nil
	}

	fg, bg := widgets.ResolveColors(cfg.Foreground, cfg.Background)
	ramp := cfg.Ramp
	if len(ramp) == 0 {
		ramp = []Stop{{0, bg}, {1, fg}}
	}

	img := image.NewRGBA(image.Rect(0, 0, cfg.Bounds.Dx(), cfg.Bounds.Dy()))
	fill(img, img.Rect, bg)

	data := cfg.Data
	if len(data) > cols {
		data = data[len(data)-cols:]
	}
	first := cols - len(data)
	for ix, moment := range data {
		if len(moment) == 0 {
			continue
		}
		x := (first + ix) * block
		for iy := 0; iy < rows; iy++ {
			bin := int((float64(rows-1-iy) + 0.5) / float64(rows) * float64(len(moment)))
			v := clamp(moment[min(bin, len(moment)-1)])
			col := bg
			switch {
			case cfg.Threshold > 0 && v >= cfg.Threshold:
				col = ramp[len(ramp)-1].Color
			case cfg.Threshold > 0:
			default:
				col = at(ramp, v)
			}
			if col != bg {
				fill(img, image.Rect(x, iy*block, x+block, iy*block+block), col)
			}
		}
	}

	return &widgets.Sprite{
		Image: img,
		Place: widgets.At(cfg.Bounds.Min),
		Label: "waterfall",
	}
}

// clamp is v held within [0, 1]; NaN is 0.
func clamp(v float64) float64 {
	if !(v > 0) {
		return 0
	}
	return min(v, 1)
}

// at is the ramp's color at v, blended between the two stops around it.
func at(ramp []Stop, v float64) color.RGBA {
	if v <= ramp[0].At {
		return ramp[0].Color
	}
	for i := 1; i < len(ramp); i++ {
		if v <= ramp[i].At {
			a, b := ramp[i-1], ramp[i]
			if b.At <= a.At {
				return b.Color
			}
			t := (v - a.At) / (b.At - a.At)
			mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
			return color.RGBA{mix(a.Color.R, b.Color.R), mix(a.Color.G, b.Color.G), mix(a.Color.B, b.Color.B), 0xFF}
		}
	}
	return ramp[len(ramp)-1].Color
}

// fill paints r of img with col, clipped to the image.
func fill(img *image.RGBA, r image.Rectangle, col color.RGBA) {
	r = r.Intersect(img.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, col)
		}
	}
}
