package led

import (
	"time"

	"github.com/databeast/cyberhud/display/widgets"
)

// Compile-time interface assertions.
var (
	_ widgets.Renderable = (*Widget)(nil)
	_ widgets.Animated   = (*Widget)(nil)
)

// Widget is the internal struct implementing Renderable, Informer
// and Animated interfaces for the LED widget.
type Widget struct {
	cfg   Config
	opts  widgets.OptionSet
	cache widgets.RenderCache[Config, widgets.Sprite]
}

// New creates an LED widget instance satisfying widgets.Renderable.
// The returned value also implements Informer and Animated.
// When WithCaching is provided, the render path is wrapped in a 2-slot ring
// buffer cache that checks sign(cfg) before re-rendering.
func New(cfg Config, opts ...widgets.Option) *Widget {
	set := widgets.ApplyOptions(opts...)

	w := &Widget{
		cfg:  cfg,
		opts: set,
	}

	if set.CachingEnabled {
		w.cache = widgets.NewRenderCache[Config, widgets.Sprite](w.renderSprite, sign)
	}

	return w
}

// RenderFrame produces a Sprite for the current frame, or nil if the
// LED cannot render (diameter < 3).
func (w *Widget) RenderFrame() *widgets.Sprite {
	if w.cache != nil {
		return w.cache.Render(w.cfg)
	}
	return w.renderSprite(w.cfg)
}

// renderSprite is the internal render function that converts a Config into a Sprite.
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

// SlowSafe implements widgets.Informer: the widget animates, so it is not safe on a slow panel.
func (w *Widget) SlowSafe() bool { return false }

// SetConfig replaces the widget's parameters between frames.
func (w *Widget) SetConfig(cfg Config) {
	w.cfg = cfg
}

// Tick advances the LED's animation state. When the configured animation type
// is not NoAnimation, elapsed time is accumulated into cfg.animElapsed which
// drives Pulse, Blink, and Fade curves. When NoAnimation is set, Tick is a no-op.
func (w *Widget) Tick(elapsed time.Duration) {
	if w.cfg.Animation.Type == NoAnimation {
		return
	}
	w.cfg.animElapsed += elapsed
}
