package border

import (
	"image"
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/borderframe"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// Animation parameters. They are fixed per animation rather than exposed as
// keys: each was tuned in the testwidgets gallery.
const (
	pulseCycle    = 2 * time.Second
	pulseGlow     = 4 // glow radius pulse uses when border_glow is 0
	scanSpeed     = 240
	scanLength    = 32
	flashDuration = 300 * time.Millisecond
	flashInterval = time.Second
	revealSpeed   = 30
	notchLength   = 2
	glowAlpha     = 0xC0
)

var white = decorations.White

// frameConfig builds the borderframe configuration for resolved settings on a
// panel. Mono panels get a plain white frame (gradients and glow have no
// levels to show), and only fast panels animate.
func frameConfig(s Settings, p decorations.Panel, accent color.RGBA) borderframe.Config {
	tint := decorations.ResolveColor(s.Color, accent)
	if p.Mono {
		tint = white
	}
	cfg := borderframe.Config{
		Bounds:        image.Rect(0, 0, p.Width, p.Height),
		Theme:         s.Theme,
		ColorTint:     tint,
		CornerAccent:  s.Accents,
		NotchInterval: s.Notches,
		NotchLength:   notchLength,
	}
	if s.Inner {
		cfg.InnerBorder = true
		cfg.InnerOffset = innerOffset
		cfg.InnerColor = sharedcolor.Dim(tint)
		if p.Mono {
			cfg.InnerColor = white
		}
	}
	if !p.Mono {
		if len(s.Gradient) >= 2 {
			last := float64(len(s.Gradient) - 1)
			for i, c := range s.Gradient {
				cfg.GradientStops = append(cfg.GradientStops, gradient.ColorStop{
					Position: float64(i) / last,
					Color:    decorations.ResolveColor(c, accent),
				})
			}
		}
		if s.Glow > 0 {
			cfg.GlowRadius = s.Glow
			cfg.GlowColor = color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: glowAlpha}
		}
	}
	if !p.Fast {
		return cfg
	}
	switch s.Animation {
	case AnimPulse:
		if p.Mono {
			break // pulse animates glow, which mono panels do not draw
		}
		if cfg.GlowRadius == 0 {
			cfg.GlowRadius = pulseGlow
			cfg.GlowColor = color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: glowAlpha}
		}
		cfg.PulseCycle = pulseCycle
	case AnimScan:
		cfg.ScanSpeed = scanSpeed
		cfg.ScanLength = scanLength
	case AnimFlash:
		cfg.CornerAccent = true
		cfg.CornerFlash = true
		cfg.FlashDuration = flashDuration
		cfg.FlashInterval = flashInterval
	case AnimReveal:
		cfg.SegmentReveal = true
		cfg.RevealSpeed = revealSpeed
	}
	return cfg
}

// Decorator draws one region's border frame across frames. It keeps the frame
// widget alive between frames so animations advance, and rebuilds it only when
// the settings, panel, or accent change. The zero value is ready to use.
type Decorator struct {
	key    string
	widget widgets.Renderable
}

// Reset discards the frame, so the next one starts fresh (an animation such as
// reveal replays). Call it when the region switches mode.
func (d *Decorator) Reset() {
	d.key = ""
	d.widget = nil
}

// Sprite returns the border sprite for this frame at the reserved depth for
// s.Layer, or nil when the border is off or cannot draw on the panel. elapsed
// is the animation time since the previous frame.
func (d *Decorator) Sprite(s Settings, p decorations.Panel, accent color.RGBA, elapsed time.Duration) *widgets.Sprite {
	if !s.Enabled {
		d.Reset()
		return nil
	}
	cfg := frameConfig(s, p, accent)
	key := s.Fingerprint() + "|" + cfg.Bounds.String() + "|" + colorKey(cfg.ColorTint) + "|" + boolKey(p.Mono, p.Fast)
	if key != d.key || d.widget == nil {
		d.key = key
		d.widget = borderframe.New(cfg)
		elapsed = 0
	}
	if anim, ok := d.widget.(widgets.Animated); ok && elapsed > 0 {
		anim.Tick(elapsed)
	}
	sprite := d.widget.RenderFrame()
	if sprite == nil || sprite.Image == nil {
		return nil
	}
	out := *sprite
	out.Label = "border"
	layer := widgets.LayerBorderBack
	if s.Layer == Foreground {
		layer = widgets.LayerBorderFront
	}
	out = widgets.Framework(out, layer)
	return &out
}

// Place returns sprites with the border sprite added at its layer's extreme:
// first for the background, last for the foreground, so declaration order can
// never move it past a style sprite. A nil border returns sprites unchanged.
func Place(sprites []widgets.Sprite, b *widgets.Sprite) []widgets.Sprite {
	if b == nil {
		return sprites
	}
	if b.Layer() == widgets.LayerBorderFront {
		return append(sprites, *b)
	}
	out := make([]widgets.Sprite, 0, len(sprites)+1)
	out = append(out, *b)
	return append(out, sprites...)
}

func colorKey(c color.RGBA) string {
	return string([]byte{c.R, c.G, c.B, c.A})
}

func boolKey(a, b bool) string {
	k := []byte{'0', '0'}
	if a {
		k[0] = '1'
	}
	if b {
		k[1] = '1'
	}
	return string(k)
}
