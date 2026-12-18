package scrollbar

import (
	"github.com/databeast/cyberhud/display/widgets"
)

// Compile-time interface assertions.
var (
	_ widgets.Renderable = (*Widget)(nil)
)

// Widget is the internal struct implementing Renderable, Informer
// for the scrollbar widget.
type Widget struct {
	cfg   Config
	opts  widgets.OptionSet
	cache widgets.RenderCache[Config, widgets.Sprite]
}

// New creates a scrollbar widget instance satisfying widgets.Renderable.
// The returned value also implements widgets.Informer.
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

// RenderFrame executes the scrollbar render logic and returns a positioned
// Sprite, or nil if the widget cannot render (invalid bounds or TotalItems < 1).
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

// SlowSafe implements widgets.Informer: the widget animates, so it is not safe on a slow panel.
func (w *Widget) SlowSafe() bool { return false }

// SetConfig replaces the widget's parameters between frames.
func (w *Widget) SetConfig(cfg Config) {
	w.cfg = cfg
}
