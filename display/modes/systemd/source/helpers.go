package source

// BootStatusLabel returns a single-line summary of the boot state.
// Returns "Boot Complete" when finished, otherwise the currently-loading
// target name (falling back to the desired target if loading is empty).
func BootStatusLabel(snap Snapshot) string {
	if snap.BootComplete {
		return "Boot Complete"
	}
	if snap.Loading != "" {
		return snap.Loading
	}
	return snap.Desired
}
