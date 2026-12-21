package source

import "math"

// CircleCount is the number of circles for a panel and density:
// max(1, floor(area/4096 * density)).
func CircleCount(panelWidth, panelHeight int, density float64) int {
	return max(1, int(math.Floor(float64(panelWidth*panelHeight)/4096.0*density)))
}
