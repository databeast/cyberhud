package postfx

import (
	"image"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/widgets"
)

// ScanlinesConfig configures a CRT scanline overlay.
type ScanlinesConfig struct {
	// Bounds is the panel area covered.
	Bounds image.Rectangle
	// Pitch is the scanline period in rows: one dark row in every Pitch. Zero
	// means 3.
	Pitch int
	// Darkness is how strongly a dark row dims what is beneath it, as an alpha.
	// Zero means 0x50.
	Darkness uint8
	// Roll is the period of a brighter band rolling slowly down the screen, the
	// beat of a tube slightly out of sync. Zero means no band.
	Roll time.Duration
}

// Defaults of the overlay.
const (
	defaultPitch    = 3
	defaultDarkness = 0x50
	// rollBand is the rolling band's height as a fraction of the panel, and
	// rollLift how much of the darkening it lifts at its center.
	rollBand = 0.2
	rollLift = 0.75
)

// Scanlines renders the overlay at the frame instant at: translucent black
// rows over everything beneath, lifted where the rolling band passes. Put it
// above the content it darkens. The zero time is the settled frame, with the
// band parked off screen.
func Scanlines(cfg ScanlinesConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	pitch := cfg.Pitch
	if pitch <= 0 {
		pitch = defaultPitch
	}
	dark := cfg.Darkness
	if dark == 0 {
		dark = defaultDarkness
	}
	band := math.Max(2, float64(h)*rollBand)
	center := -band // off screen
	if cfg.Roll > 0 && !at.IsZero() {
		ns := at.UnixNano() % int64(cfg.Roll)
		if ns < 0 {
			ns += int64(cfg.Roll)
		}
		center = float64(ns)/float64(cfg.Roll)*(float64(h)+2*band) - band
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := pitch - 1; y < h; y += pitch {
		lift := math.Max(0, 1-math.Abs(float64(y)-center)/(band/2))
		a := uint8(math.Round(float64(dark) * (1 - rollLift*lift*lift*(3-2*lift))))
		if a == 0 {
			continue
		}
		i := img.PixOffset(0, y)
		for x := 0; x < w; x++ {
			// Black is (0, 0, 0) premultiplied at any alpha.
			img.Pix[i+3] = a
			i += 4
		}
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "postfx-scanlines"}
}
