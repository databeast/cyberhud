package vumeter

import (
	"math"
	"time"

	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// Meter ballistics. Raw readings arrive as linear peak amplitudes about 25
// times a second; the meter shows them on a decibel scale, rising fast and
// falling slowly, with a peak-hold line that lingers before it drops.
const (
	// floorDB is the quietest level the meter shows. Anything at or below it
	// reads as an empty meter.
	floorDB = -48.0
	// attackTime and releaseTime are the time constants of the meter rising
	// to a louder reading and falling to a quieter one.
	attackTime  = 25 * time.Millisecond
	releaseTime = 400 * time.Millisecond
	// peakHold is how long the peak line stays where it was set, and
	// peakFall is how fast it then drops, in meter units per second.
	peakHold = 900 * time.Millisecond
	peakFall = 0.6
)

// ballistics is the per-instance memory of the meter: the smoothed levels and
// when each peak line was set. Rendering is a pure function of the readings,
// the frame instant and this state, so the same sequence of frames always
// draws the same meter.
type ballistics struct {
	at    time.Time
	level []float64
	peak  []float64
	setAt []time.Time
}

// scale converts a linear peak amplitude to a meter position, 0 at floorDB
// and 1 at full scale.
func scale(amp float32) float64 {
	if amp <= 0 {
		return 0
	}
	db := 20 * math.Log10(float64(amp))
	return max(0, min(1, (db-floorDB)/-floorDB))
}

// resolve turns the raw readings into the channels a style draws, as of now.
// With animate false (a slow panel, or no frame instant) it returns the
// reading as it is, with no smoothing and no peak hold. No readings (not
// connected yet) is a quiet stereo meter.
func (b *ballistics) resolve(now time.Time, raw []float32, animate bool) []source.Channel {
	n := len(raw)
	if n == 0 {
		n = 2
		raw = make([]float32, n)
	}
	target := make([]float64, n)
	for i, a := range raw {
		target[i] = scale(a)
	}

	out := make([]source.Channel, n)
	if !animate || now.IsZero() {
		b.level, b.peak, b.setAt = nil, nil, nil
		for i, t := range target {
			out[i] = source.Channel{Level: t, Peak: t}
		}
		return out
	}

	if len(b.level) != n || b.at.IsZero() {
		b.level = append([]float64(nil), target...)
		b.peak = append([]float64(nil), target...)
		b.setAt = make([]time.Time, n)
		for i := range b.setAt {
			b.setAt[i] = now
		}
	} else {
		dt := max(0, now.Sub(b.at))
		for i, t := range target {
			tc := releaseTime
			if t > b.level[i] {
				tc = attackTime
			}
			b.level[i] += (t - b.level[i]) * (1 - math.Exp(-float64(dt)/float64(tc)))

			switch {
			case b.level[i] >= b.peak[i]:
				b.peak[i], b.setAt[i] = b.level[i], now
			case now.Sub(b.setAt[i]) > peakHold:
				b.peak[i] = max(b.level[i], b.peak[i]-peakFall*dt.Seconds())
			}
		}
	}
	b.at = now

	for i := range out {
		out[i] = source.Channel{Level: b.level[i], Peak: b.peak[i]}
	}
	return out
}
