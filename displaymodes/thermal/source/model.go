package source

// View is what a thermal style places: the latest readings and the policy
// settings that shape how they are drawn. BuildView fills it; a style never
// sees the policy itself.
type View struct {
	ThermalSnapshot

	// WarnThreshold and CritThreshold are the severity thresholds in °C.
	WarnThreshold int
	CritThreshold int

	Unit TempUnit

	// FGColor is the palette: FGThermal colors by severity, FGNone draws
	// plain, any other value is an accent.
	FGColor FGColor

	// FanAngles is each fan's blade angle in radians, parallel to Fans. The
	// mode resolves it each frame from the region clock; nil or short means
	// the remaining fans are drawn at rest.
	FanAngles []float64
}

// ViewOf is the view of snap under policy p.
func ViewOf(snap ThermalSnapshot, p Policy) View {
	return View{
		ThermalSnapshot: snap,
		WarnThreshold:   p.WarnThreshold,
		CritThreshold:   p.CritThreshold,
		Unit:            p.Unit,
		FGColor:         p.FGColor,
	}
}
