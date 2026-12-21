// Package scene draws geometric: clusters of rotated, semi-transparent
// rectangles breathing in and out on their own slow cycles, the clusters
// slowly rearranging themselves, with fragments of pseudocode drifting into
// view near them.
package scene

import (
	"image"
	"image/draw"
	"math"
	"math/rand"

	"github.com/databeast/cyberhud/display/mathx"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Scene is the geometric scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "geometric-frame",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.RGB(0x33CC66), Glow: kit.RGBA(0x33CC66, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { drawScene(c, p) }
	return sc
}

// drawScene paints the scene at c.T. The effect's own clock runs at twice the
// scene's time (source.SpeedMultiplier).
//
// The clusters are laid out once from the seed and the panel. Every square
// breathes on its own cycle; each time it fades out completely it is replaced
// by a new square near the cluster, so the clusters slowly change shape.
// Fragments appear on a schedule set by FragmentRate, each by a cluster that
// is lit when it arrives. A slow panel shows every cluster fully faded in,
// with no fragments.
func drawScene(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.Density = min(p.Density, 0.2)
		p.FragmentRate = min(p.FragmentRate, 0.15)
		p.GlowIntensity = min(p.GlowIntensity, 0.6)
	}
	still := c.At.IsZero()
	t := c.T * source.SpeedMultiplier
	sf := scaleFactor(c.W, c.H)
	base := source.InitializeClusters(c.W, c.H, int(math.Round(10*p.Density)), rand.New(rand.NewSource(int64(c.Seed))))
	clusters := make([]source.ClusterConfig, len(base))
	for ci, cl := range base {
		if still {
			cl.SpawnTime = -cl.FadeInDuration
		}
		clusters[ci] = evolve(c, cl, ci, t, sf)
	}
	var frags []source.ActiveFragment
	if !still && min(c.W, c.H) >= 80 {
		frags = fragments(c, clusters, p.FragmentRate, t, sf)
	}
	fade := texteffect.Blend
	if c.Mono {
		fade = texteffect.Dissolve
	}
	img := source.RenderFrame(clusters, frags, t, c.W, c.H, p.GlowIntensity, fade)
	draw.Draw(c.Fore, c.Fore.Rect, img, image.Point{}, draw.Over)
}

// evolve is cluster cl at time t: each square as it is in its current
// generation. A square fades out completely once a cycle, when
// (t+phase)/cycle is whole; every whole cycle after its first, the square in
// its place is a fresh one, hashed from the cluster, the square and the
// generation. The fresh square keeps the cycle and phase of the one it
// replaces, so it takes over exactly at nothing, and it anchors to the
// cluster's original squares, so the cluster cannot wander off.
func evolve(c *kit.Canvas, cl source.ClusterConfig, ci int, t, sf float64) source.ClusterConfig {
	orig := cl.Squares
	cl.Squares = make([]source.SquareConfig, len(orig))
	for si, sq := range orig {
		gen := math.Floor((t + sq.PhaseOffset) / sq.CycleDuration)
		if gen < 1 || t-cl.SpawnTime < cl.FadeInDuration {
			cl.Squares[si] = sq
			continue
		}
		key := int64(c.Seed) ^ int64(ci)<<40 ^ int64(si)<<32 ^ int64(gen)
		cl.Squares[si] = replacement(rand.New(rand.NewSource(key)), cl, orig, si, sf, c.W, c.H)
	}
	return cl
}

// replacement is a fresh square for square si of cl: a new size, colour,
// shape and opacity, placed on the anchor grid of one of the cluster's
// original squares (not on top of the one it replaces), inside the panel.
func replacement(rng *rand.Rand, cl source.ClusterConfig, orig []source.SquareConfig, si int, sf float64, w, h int) source.SquareConfig {
	removed := orig[si]
	size := (15 + rng.Float64()*40) * sf
	if scaledSizeMax(sf) < 20 {
		size = math.Max(4, size)
	}
	ox, oy, placed := 0.0, 0.0, false
	for attempt := 0; attempt < 10 && !placed && len(orig) > 1; attempt++ {
		pi := rng.Intn(len(orig) - 1)
		if pi >= si {
			pi++
		}
		parent := orig[pi]
		step, half := parent.Size/4, parent.Size/2
		lx := -half + float64(rng.Intn(5))*step
		ly := -half + float64(rng.Intn(5))*step
		wx, wy := parent.OffsetX+lx, parent.OffsetY+ly
		if parent.Rotation == 45 {
			cos45, sin45 := math.Cos(math.Pi/4), math.Sin(math.Pi/4)
			wx = parent.OffsetX + lx*cos45 - ly*sin45
			wy = parent.OffsetY + lx*sin45 + ly*cos45
		}
		if math.Hypot(wx-removed.OffsetX, wy-removed.OffsetY) >= size*0.5 {
			ox, oy, placed = wx, wy, true
		}
	}
	if !placed {
		angle := rng.Float64() * 2 * math.Pi
		radius := (60 + rng.Float64()*40) * sf
		if scaledSizeMax(sf) < 20 {
			radius = 20 + rng.Float64()*15
		}
		ox, oy = radius*math.Cos(angle), radius*math.Sin(angle)
	}
	cx := cl.CenterXPct / 100 * float64(w)
	cy := cl.CenterYPct / 100 * float64(h)
	ox = mathx.Clamp(cx+ox, 0, float64(w)) - cx
	oy = mathx.Clamp(cy+oy, 0, float64(h)) - cy

	sq := source.GenerateSquare(rng, nil)
	sq.Size = size
	sq.OffsetX, sq.OffsetY = ox, oy
	sq.CycleDuration, sq.PhaseOffset = removed.CycleDuration, removed.PhaseOffset
	return sq
}

// fragmentLifeMax is the longest a fragment can show after its slot opens:
// up to a second of start jitter, 2s fade in, 5s hold and 2s fade out.
const fragmentLifeMax = 10.0

// fragmentSlotsBack is how many earlier slots can still be showing a
// fragment when slots are interval seconds apart.
func fragmentSlotsBack(interval float64) int64 {
	return int64(math.Ceil(fragmentLifeMax / interval))
}

// fragments are the pseudocode fragments showing at t. Slot n opens at
// n*interval (plus up to a second's jitter), interval being
// source.MinSpawnInterval divided by rate; rate 0 shows none. A slot's
// fragment goes to a cluster hashed from the slot, if that cluster is lit when
// the slot opens, with text, place, timing, size and colour hashed too, and
// never the same text as the slot before.
func fragments(c *kit.Canvas, clusters []source.ClusterConfig, rate, t, sf float64) []source.ActiveFragment {
	if rate <= 0 || len(clusters) == 0 {
		return nil
	}
	interval := source.MinSpawnInterval / rate
	last := math.Floor(t / interval)
	var out []source.ActiveFragment
	for n := last - float64(fragmentSlotsBack(interval)); n <= last; n++ {
		if n < 0 {
			continue
		}
		f, ok := fragment(c, clusters, int64(n), interval, sf)
		if ok && source.ComputeFragmentOpacity(f, t) >= 0 && t >= f.StartTime {
			out = append(out, f)
		}
	}
	return out
}

// fragment is slot n's fragment, if it has one.
func fragment(c *kit.Canvas, clusters []source.ClusterConfig, n int64, interval, sf float64) (source.ActiveFragment, bool) {
	rng := rand.New(rand.NewSource(int64(c.Seed) ^ 0x7F4A<<32 ^ n))
	start := float64(n)*interval + rng.Float64()
	cl := clusters[rng.Intn(len(clusters))]
	if !lit(cl, start) {
		return source.ActiveFragment{}, false
	}
	text := slotText(c, n)
	if n > 0 && text == slotText(c, n-1) {
		text = source.PseudocodePool[(indexOf(text)+1)%len(source.PseudocodePool)]
	}
	angle := rng.Float64() * 2 * math.Pi
	radius := rng.Float64() * source.ClusterProximityRadius * sf
	cx := cl.CenterXPct / 100 * float64(c.W)
	cy := cl.CenterYPct / 100 * float64(c.H)
	f := source.ActiveFragment{
		Text:            text,
		X:               mathx.Clamp(cx+radius*math.Cos(angle), 0, float64(c.W)),
		Y:               mathx.Clamp(cy+radius*math.Sin(angle), 0, float64(c.H)),
		StartTime:       start,
		FadeInDuration:  1 + rng.Float64(),
		HoldDuration:    2 + rng.Float64()*3,
		FadeOutDuration: 1 + rng.Float64(),
		FontSize:        (10 + rng.Float64()*6) * sf,
		PeakOpacity:     0.3 + rng.Float64()*0.5,
	}
	if rng.Float64() < 0.5 {
		f.Color = source.HSLColor{H: 100 + rng.Float64()*40, S: 70 + rng.Float64()*30, L: 40 + rng.Float64()*20}
	} else {
		f.Color = source.HSLColor{H: 170 + rng.Float64()*20, S: 80 + rng.Float64()*20, L: 45 + rng.Float64()*20}
	}
	return f, true
}

// slotText is slot n's pseudocode before any de-duplication.
func slotText(c *kit.Canvas, n int64) string {
	return source.PseudocodePool[c.Pick(len(source.PseudocodePool), uint32(n), 0x7E47)]
}

func indexOf(text string) int {
	for i, s := range source.PseudocodePool {
		if s == text {
			return i
		}
	}
	return 0
}

// lit reports whether any square of cl shows at t (opacity at least
// source.ActiveOpacityThreshold).
func lit(cl source.ClusterConfig, t float64) bool {
	in := t - cl.SpawnTime
	if in <= 0 {
		return false
	}
	fadeIn := math.Min(1, in/cl.FadeInDuration)
	for _, sq := range cl.Squares {
		if source.ComputeFadeOpacity(t, sq.PhaseOffset, sq.CycleDuration, sq.PeakOpacity)*fadeIn >= source.ActiveOpacityThreshold {
			return true
		}
	}
	return false
}

// scaleFactor is the panel's scale against a 240-pixel short side, at most 1.
func scaleFactor(w, h int) float64 { return math.Min(1, float64(min(w, h))/240) }

// scaledSizeMax is SizeMax at scale sf, never under 20.
func scaledSizeMax(sf float64) float64 { return math.Max(20, source.SizeMax*sf) }
