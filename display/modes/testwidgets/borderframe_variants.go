package testwidgets

import (
	"image"
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/widgets/borderframe"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// Border colors shared by the borderframe variants.
var (
	borderTint  = color.RGBA{0xFF, 0xB0, 0x20, 0xFF} // amber
	borderInner = color.RGBA{0x99, 0x60, 0x10, 0xFF} // dim amber
	borderGlow  = color.RGBA{0xFF, 0x70, 0x00, 0xC0} // orange bloom
)

// borderframeVariant names one borderframe configuration. cfg receives a
// Config already holding the panel-filling bounds, background, and tint.
type borderframeVariant struct {
	name     string
	animated bool
	settle   time.Duration
	cfg      func(c *borderframe.Config)
}

// borderframeVariants covers each theme and each feature on its own, so a
// defect can be traced to the feature that caused it.
var borderframeVariants = []borderframeVariant{
	{name: "sharp", cfg: func(c *borderframe.Config) { c.Theme = "sharp" }},
	{name: "rounded", cfg: func(c *borderframe.Config) { c.Theme = "rounded" }},
	{name: "double-line", cfg: func(c *borderframe.Config) { c.Theme = "double-line" }},
	{name: "circuit", cfg: func(c *borderframe.Config) { c.Theme = "circuit" }},
	{name: "hex", cfg: func(c *borderframe.Config) { c.Theme = "hex" }},
	{name: "gradient", cfg: func(c *borderframe.Config) {
		c.GradientStops = []gradient.ColorStop{
			{Position: 0.0, Color: color.RGBA{0xFF, 0xD0, 0x40, 0xFF}},
			{Position: 0.5, Color: color.RGBA{0xFF, 0x40, 0x20, 0xFF}},
			{Position: 1.0, Color: color.RGBA{0xC0, 0x20, 0x80, 0xFF}},
		}
	}},
	{name: "glow", cfg: func(c *borderframe.Config) {
		c.GlowRadius = 4
		c.GlowColor = borderGlow
	}},
	{name: "inner", cfg: func(c *borderframe.Config) {
		c.InnerBorder = true
		c.InnerOffset = 3
		c.InnerColor = borderInner
	}},
	{name: "accents", cfg: func(c *borderframe.Config) { c.CornerAccent = true }},
	{name: "notches", cfg: func(c *borderframe.Config) {
		c.NotchInterval = 16
		c.NotchLength = 3
	}},
	{name: "pulse", animated: true, settle: 500 * time.Millisecond, cfg: func(c *borderframe.Config) {
		c.GlowRadius = 4
		c.GlowColor = borderGlow
		c.PulseCycle = 2 * time.Second
	}},
	{name: "scan", animated: true, settle: time.Second, cfg: func(c *borderframe.Config) {
		c.ScanSpeed = 240
		c.ScanLength = 32
	}},
	{name: "flash", animated: true, settle: 0, cfg: func(c *borderframe.Config) {
		c.CornerAccent = true
		c.CornerFlash = true
		c.FlashDuration = 300 * time.Millisecond
		c.FlashInterval = time.Second
	}},
	{name: "reveal", animated: true, settle: time.Second, cfg: func(c *borderframe.Config) {
		c.SegmentReveal = true
		c.RevealSpeed = 30
		c.RevealOrigin = borderframe.TopLeft
	}},
}

// borderframeEntries turns the variants into showcase entries. Each fills the
// whole widget area.
func borderframeEntries() []entry {
	out := make([]entry, 0, len(borderframeVariants))
	for _, v := range borderframeVariants {
		v := v
		out = append(out, entry{
			widget:   "borderframe",
			variant:  v.name,
			animated: v.animated,
			settle:   v.settle,
			build: func(env demoEnv) demo {
				cfg := borderframe.Config{
					Bounds:    image.Rectangle{Max: env.size},
					ColorTint: borderTint,
				}
				v.cfg(&cfg)
				return tickedDemo(borderframe.New(cfg))
			},
		})
	}
	return out
}
