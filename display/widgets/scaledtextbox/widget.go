package scaledtextbox

import (
	"github.com/databeast/cyberhud/display/widgets"
)

// Widget is the internal struct implementing Renderable, Informer
// interfaces for the ScaledTextBox widget.
type Widget struct {
	cfg   Config
	opts  widgets.OptionSet
	cache widgets.RenderCache[Config, widgets.Sprite]
}

// New creates a ScaledTextBox widget instance satisfying widgets.Renderable.
// The returned value also implements Informer. The render path is wrapped in
// a render cache, so an unchanged config reuses its sprite.
func New(cfg Config, opts ...widgets.Option) *Widget {
	w := &Widget{
		cfg:  cfg,
		opts: widgets.ApplyOptions(opts...),
	}
	w.cache = widgets.NewRenderCache[Config, widgets.Sprite](w.renderSprite, sign)
	return w
}

// RenderFrame produces a Sprite for the current frame, or nil if the
// ScaledTextBox cannot render (invalid dimensions).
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

// SlowSafe implements widgets.Informer: the widget draws a settled frame, safe on a slow panel.
func (w *Widget) SlowSafe() bool { return true }

// SetConfig replaces the widget's parameters between frames.
func (w *Widget) SetConfig(cfg Config) {
	w.cfg = cfg
}
