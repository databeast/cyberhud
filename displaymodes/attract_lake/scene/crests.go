package scene

import (
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// crests paints the rings alone, for a panel with no reflection to bend: the
// high part of each wave is lit and the rest left dark. A 1-bit panel lights a
// pixel fully or not at all; a grayscale panel lights it by how high the wave
// stands.
func crests(c *kit.Canvas, f *field) {
	const floor, span = 0.12, 0.6
	for y := range c.H {
		for x := range c.W {
			i := y*c.W + x
			v := float64(f.hh[i]) + float64(f.glint[i])
			if c.Mono {
				if v > 0.3 {
					kit.Plot(c.Fore, x, y, kit.White)
				}
				continue
			}
			if v > floor {
				kit.Plot(c.Fore, x, y, c.Tint(kit.White, math.Min(1, (v-floor)/span)))
			}
		}
	}
}
