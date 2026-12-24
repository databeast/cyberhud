package source

// Policy captures the bluetooth mode's runtime-configurable parameters. The
// paired-devices list has none of its own yet; the mode-universal
// decoration keys (wallpaper, border, highlight) still apply.
type Policy struct{}

// DefaultPolicy returns the default bluetooth policy.
func DefaultPolicy() Policy { return Policy{} }
