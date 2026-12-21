package testwidgets

import (
	"image"
	"image/color"
	"time"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/odometer"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/scaledtextbox"
	"github.com/databeast/cyberhud/display/widgets/scrollbar"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
	"github.com/databeast/cyberhud/display/widgets/textbox"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// demo produces one frame of a showcased widget. elapsed is the animation time
// since the previous frame (zero on the first).
type demo func(elapsed time.Duration) *widgets.Sprite

// demoEnv is what a showcase entry needs to build its widget: the area it
// fills, in widget-local coordinates starting at (0, 0), and the reference font.
type demoEnv struct {
	size image.Point
	face font.Face
	mono bool // 1-bit panel: faint renders must dissolve to binary pixels
}

// entry is one showcased widget configuration.
type entry struct {
	widget  string
	variant string
	// animated marks entries whose look changes over time; they get GIF
	// snapshots, and their PNG is captured after settle.
	animated bool
	settle   time.Duration
	build    func(env demoEnv) demo
}

// name is the entry's display and file name stem, e.g. "borderframe-scan".
func (e entry) name() string { return e.widget + "-" + e.variant }

// staticDemo renders r unchanged every frame.
func staticDemo(r widgets.Renderable) demo {
	return func(time.Duration) *widgets.Sprite { return r.RenderFrame() }
}

// tickedDemo advances r's own animation state before rendering, when r has any.
func tickedDemo(r widgets.Renderable) demo {
	anim, _ := r.(widgets.Animated)
	return func(elapsed time.Duration) *widgets.Sprite {
		if anim != nil {
			anim.Tick(elapsed)
		}
		return r.RenderFrame()
	}
}

// timedDemo rebuilds the widget every frame from the total time shown, for
// widgets whose animation is driven by a config value rather than Tick.
func timedDemo(build func(t time.Duration) widgets.Renderable) demo {
	var total time.Duration
	return func(elapsed time.Duration) *widgets.Sprite {
		total += elapsed
		return build(total).RenderFrame()
	}
}

// showcase returns every entry in gallery order.
func showcase() []entry {
	out := borderframeEntries()
	out = append(out, backdropEntries()...)
	return append(out, otherWidgetEntries()...)
}

// findEntry returns the entry with the given name.
func findEntry(name string) (entry, bool) {
	for _, e := range showcase() {
		if e.name() == name {
			return e, true
		}
	}
	return entry{}, false
}

// loopPhase returns t's position in [0, 1) within a repeating period.
func loopPhase(t, period time.Duration) float64 {
	return float64(t%period) / float64(period)
}

// otherWidgetEntries holds one default demo per widget that has no variants yet.
func otherWidgetEntries() []entry {
	return []entry{
		{
			widget: "gradient", variant: "radial",
			build: func(env demoEnv) demo {
				return staticDemo(gradient.New(gradient.Config{
					Style:  gradient.Radial,
					Bounds: image.Rectangle{Max: env.size},
					Stops: []gradient.ColorStop{
						{Position: 0.0, Color: color.RGBA{0x00, 0x66, 0x22, 0xFF}},
						{Position: 0.6, Color: color.RGBA{0x00, 0x22, 0x11, 0xFF}},
						{Position: 1.0, Color: color.RGBA{0x00, 0x00, 0x00, 0xFF}},
					},
				}))
			},
		},
		{
			widget: "led", variant: "glow",
			build: func(env demoEnv) demo {
				return staticDemo(led.New(led.Config{
					Shape:       led.Circle,
					State:       led.On,
					Brightness:  -1.0,
					Diameter:    18,
					Bounds:      image.Rect(4, 4, 22, 22), // body inset by the glow radius
					Foreground:  color.RGBA{0x22, 0xFF, 0x66, 0xFF},
					GlowEnabled: true,
					GlowRadius:  4,
					ShineStyle:  led.ShineCrescent,
				}))
			},
		},
		{
			widget: "odometer", variant: "counting",
			animated: true, settle: 2 * time.Second,
			build: func(env demoEnv) demo {
				w := odometer.New(odometer.Config{
					Bounds:     image.Rect(0, 0, env.size.X, maxInt(12, env.size.Y/4)),
					Font:       env.face,
					Alignment:  textlabel.Center,
					Foreground: colorLabel,
					Digits:     4,
				})
				var total time.Duration
				return func(elapsed time.Duration) *widgets.Sprite {
					total += elapsed
					w.SetValue(loopPhase(total, 4*time.Second) * 9999)
					return w.RenderFrame()
				}
			},
		},
		{
			widget: "progressbar", variant: "segmented",
			animated: true, settle: 3 * time.Second,
			build: func(env demoEnv) demo {
				return timedDemo(func(t time.Duration) widgets.Renderable {
					return progressbar.New(progressbar.Config{
						Style:        progressbar.Segmented,
						Orientation:  progressbar.OrientHorizontal,
						Value:        loopPhase(t, 4*time.Second),
						Bounds:       image.Rect(0, 0, env.size.X, 14),
						Foreground:   color.RGBA{0xFF, 0xB0, 0x20, 0xFF},
						Background:   color.RGBA{0x22, 0x11, 0x00, 0xFF},
						SegmentCount: 16,
						SegmentGap:   1,
					})
				})
			},
		},
		{
			widget: "scaledtextbox", variant: "bordered",
			build: func(env demoEnv) demo {
				return staticDemo(scaledtextbox.New(scaledtextbox.Config{
					LogicalSize: image.Point{X: 64, Y: 16},
					TargetSize:  image.Point{X: env.size.X, Y: maxInt(16, env.size.Y/3)},
					Text:        "TEST WIDGETS",
					Font:        env.face,
					Alignment:   textbox.Center,
					VAlign:      textbox.Middle,
					Overflow:    textbox.Truncate,
					Foreground:  colorLabel,
					PadX:        1,
					PadY:        1,
					Border:      true,
					Label:       "scaledtextbox",
				}))
			},
		},
		{
			widget: "scrollbar", variant: "scrolling",
			animated: true, settle: time.Second,
			build: func(env demoEnv) demo {
				return timedDemo(func(t time.Duration) widgets.Renderable {
					return scrollbar.New(scrollbar.Config{
						TotalItems:   12,
						VisibleItems: 4,
						ScrollOffset: int(t/(300*time.Millisecond)) % 12,
						Bounds:       image.Rect(env.size.X-4, 0, env.size.X, env.size.Y),
						Foreground:   color.RGBA{0xFF, 0xCC, 0x33, 0xFF},
						Background:   color.RGBA{0x20, 0x20, 0x20, 0xFF},
					})
				})
			},
		},
		{
			widget: "sparkline", variant: "line",
			build: func(env demoEnv) demo {
				return staticDemo(sparkline.New(sparkline.Config{
					Data: []float64{
						0.12, 0.28, 0.48, 0.22, 0.68, 0.94, 0.55, 0.34,
						0.62, 0.15, 0.8, 0.45, 0.9, 0.25, 0.7, 0.52,
					},
					Style:      sparkline.Line,
					Bounds:     image.Rect(0, env.size.Y/2, env.size.X-4, env.size.Y),
					Foreground: color.RGBA{0xFF, 0x55, 0xAA, 0xFF},
					Background: color.RGBA{0x00, 0x00, 0x11, 0xFF},
				}))
			},
		},
		{
			widget: "textbox", variant: "bordered",
			build: func(env demoEnv) demo {
				return staticDemo(textbox.New(textbox.Config{
					Bounds:     image.Rect(0, 0, env.size.X, maxInt(18, env.size.Y/2)),
					Text:       "TEST WIDGETS",
					Font:       env.face,
					Alignment:  textbox.Center,
					VAlign:     textbox.Middle,
					Overflow:   textbox.Truncate,
					Foreground: colorLabel,
					Border:     true,
					Label:      "textbox",
				}))
			},
		},
		{
			widget: "textlabel", variant: "centered",
			build: func(env demoEnv) demo {
				return staticDemo(textlabel.New(textlabel.Config{
					Text:       "WIDGET LABEL",
					Bounds:     image.Rect(0, 0, env.size.X, maxInt(12, env.size.Y/4)),
					Font:       env.face,
					Alignment:  textlabel.Center,
					Foreground: colorLabel,
				}))
			},
		},
	}
}
