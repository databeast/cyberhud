package progressbar

import (
	"time"

	"github.com/databeast/cyberhud/display/widgets"
)

// Widget is the internal struct implementing Renderable, Informer
// and Animated for the progressbar widget.
type Widget struct {
	cfg   Config
	opts  widgets.OptionSet
	cache widgets.RenderCache[Config, widgets.Sprite]
}

// New creates a progressbar widget instance satisfying widgets.Renderable.
// The returned value also implements widgets.Informer,
// and widgets.Animated.
// When WithCaching is provided, the render path is wrapped in a render cache.
// When WithLabel is provided, the sprite label is overridden.
func New(cfg Config, opts ...widgets.Option) *Widget {
	optSet := widgets.ApplyOptions(opts...)

	w := &Widget{
		cfg:  cfg,
		opts: optSet,
	}

	if optSet.CachingEnabled {
		w.cache = widgets.NewRenderCache[Config, widgets.Sprite](w.renderSprite, sign)
	}

	return w
}

// RenderFrame executes the progressbar render logic and returns a positioned
// Sprite, or nil if the widget cannot render (invalid bounds).
func (w *Widget) RenderFrame() *widgets.Sprite {
	if w.cache != nil {
		return w.cache.Render(w.cfg)
	}
	return w.renderSprite(w.cfg)
}

// renderSprite performs the actual rendering, producing a *widgets.Sprite.
func (w *Widget) renderSprite(cfg Config) *widgets.Sprite {
	sprite := Render(cfg)
	if sprite == nil {
		return nil
	}

	// Apply label override if WithLabel was used.
	if w.opts.LabelOverride != "" {
		sprite.Label = w.opts.LabelOverride
	}

	return sprite
}

// Tick advances animation state. Implements widgets.Animated.
func (w *Widget) Tick(elapsed time.Duration) {
	if w.cfg.Animation.Type == NoAnimation {
		return
	}
	w.cfg.animElapsed += elapsed
}

// SlowSafe implements widgets.Informer: the widget animates, so it is not safe on a slow panel.
func (w *Widget) SlowSafe() bool { return false }

// SetConfig replaces the widget's parameters between frames.
func (w *Widget) SetConfig(cfg Config) {
	w.cfg = cfg
}
