package widgets

// SuppressionContext carries panel properties used by suppression rules
// to determine whether a widget should be skipped during composition.
type SuppressionContext struct {
	Slow            bool
	AvailableWidth  int
	AvailableHeight int
}

// SuppressionRule evaluates whether a widget should be skipped based on what
// it declares about itself and the current panel context. Returns true to
// suppress.
type SuppressionRule func(Informer, SuppressionContext) bool

// SuppressOnSlow returns a rule that suppresses widgets that are not
// SlowSafe when the panel is a slow display.
func SuppressOnSlow() SuppressionRule {
	return func(w Informer, ctx SuppressionContext) bool {
		return ctx.Slow && !w.SlowSafe()
	}
}
