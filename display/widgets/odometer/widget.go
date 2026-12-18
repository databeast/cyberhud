package odometer

import "github.com/databeast/cyberhud/display/widgets"

var _ widgets.Renderable = (*Widget)(nil)

// Widget is an odometer readout instance: Render over its config and value.
type Widget struct {
	cfg   Config
	value float64
	opts  widgets.OptionSet
}

// New creates an odometer showing value 0; WithLabel overrides the sprite
// label.
func New(cfg Config, opts ...widgets.Option) *Widget {
	return &Widget{cfg: cfg, opts: widgets.ApplyOptions(opts...)}
}

// SetConfig replaces the readout's parameters between frames.
func (w *Widget) SetConfig(cfg Config) { w.cfg = cfg }

// SetValue sets the value the wheels show; the caller interpolates it to
// animate a count.
func (w *Widget) SetValue(v float64) { w.value = v }

// RenderFrame draws the current value on the wheels.
func (w *Widget) RenderFrame() *widgets.Sprite {
	s := Render(w.cfg, w.value)
	if s != nil && w.opts.LabelOverride != "" {
		s.Label = w.opts.LabelOverride
	}
	return s
}

// SlowSafe implements widgets.Informer: the readout of a value is a settled
// frame.
func (w *Widget) SlowSafe() bool { return true }
