package styles

import (
	"fmt"
	"image"
	"image/color"
	"math/rand"

	"github.com/databeast/cyberhud/display/modes/attract_particles/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets"
)

// stillCacheKey holds the stable RenderCacheKey for slow panels.
// It changes only when the policy is modified.
var stillCacheKey string

// stillPolicyFP tracks the last policy fingerprint used for still rendering.
var stillPolicyFP string

// BuildStillView produces a static particle scatter frame for slow panels.
// It renders a frozen decorative frame without advancing animation state.
func BuildStillView(width, height int, p source.Policy, isMono bool) style.ViewData {
	fp := p.Fingerprint()

	// Only regenerate when policy changes.
	if stillCacheKey == "" || stillPolicyFP != fp {
		stillPolicyFP = fp
		stillCacheKey = fmt.Sprintf("attract_particles:still|%s", fp)
	}

	// Generate a static scatter of particles.
	count := source.ParticleCount(width, height, p.Density)
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	radius := 3

	for i := 0; i < count; i++ {
		cx := rand.Intn(width)
		cy := rand.Intn(height)

		var c color.RGBA
		if isMono {
			brightness := uint8(128 + int(p.Glow*127))
			c = color.RGBA{R: brightness, G: brightness, B: brightness, A: 255}
		} else {
			// Static hue distribution evenly spaced.
			hue := float64(i) / float64(count)
			c = source.HueToRGB(hue)
		}

		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				if dx*dx+dy*dy <= radius*radius {
					px, py := cx+dx, cy+dy
					if px >= 0 && px < width && py >= 0 && py < height {
						img.SetRGBA(px, py, c)
					}
				}
			}
		}
	}

	return style.ViewData{
		
		Sprites: []widgets.Sprite{{Image: img, Position: image.Point{}, Label: "particles-still"}},
	}
}
