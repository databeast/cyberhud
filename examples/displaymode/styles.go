package displaymode

// Snapshot is the mode-specific data consumed by style Build methods.
// In the template it is intentionally empty. A real mode populates it with
// fully resolved domain data (and, for an animated mode, every animated value
// already worked out for this frame), so styles only place it.
//
// Style names need no check of their own: each is derived from the style's
// style.ID, so it cannot disagree with the capability and size the style
// requires.
type Snapshot struct{}
