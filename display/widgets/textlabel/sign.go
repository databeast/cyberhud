package textlabel

import (
	"encoding/binary"
	"hash/fnv"
	"math"
)

// sign produces a deterministic uint64 hash of a Config for render cache memoization.
// It uses FNV-1a 64-bit hashing over all Config fields in declaration order.
func sign(cfg Config) uint64 {
	h := fnv.New64a()

	// Hash Text
	h.Write([]byte(cfg.Text))

	// Hash Bounds (Min.X, Min.Y, Max.X, Max.Y)
	binary.Write(h, binary.LittleEndian, int32(cfg.Bounds.Min.X))
	binary.Write(h, binary.LittleEndian, int32(cfg.Bounds.Min.Y))
	binary.Write(h, binary.LittleEndian, int32(cfg.Bounds.Max.X))
	binary.Write(h, binary.LittleEndian, int32(cfg.Bounds.Max.Y))

	// Hash Alignment
	binary.Write(h, binary.LittleEndian, int32(cfg.Alignment))

	// Hash Foreground (R, G, B, A)
	h.Write([]byte{cfg.Foreground.R, cfg.Foreground.G, cfg.Foreground.B, cfg.Foreground.A})

	// Hash Font (using ID string for deterministic hashing)
	if cfg.Font != nil {
		h.Write([]byte(cfg.Font.ID()))
	}

	// Hash Fade and FadeStyle
	binary.Write(h, binary.LittleEndian, math.Float64bits(float64(cfg.Fade)))
	binary.Write(h, binary.LittleEndian, int32(cfg.FadeStyle))

	return h.Sum64()
}
