// Package launch is the "launch" display mode: it runs a configured command
// while the mode is active and shows its stdout and stderr as a terminal tail.
//
// # User Experience
//
// The user sets a command (executable path plus arguments) in the mode's
// policy. The process starts when the mode becomes active and is killed when it
// is left. stdout and stderr appear in arrival order; stderr is tinted on color
// panels and prefixed with "! " elsewhere. When the process exits, a status
// line is appended and the output stays (on_exit=hold) or the process starts
// again after a delay (on_exit=restart).
//
// # Structure
//
//   - source/: Policy, the process runner and shared output buffer, command
//     splitting and output sanitizing.
//   - policy.go, cmd.go: policy persistence and the "launch" console verb.
//   - instance.go: lifecycle (Activate/Deactivate) around source.
//   - render.go, styles.go, styles/: registry dispatch and the per-panel styles,
//     which place already-settled output (the tail engine is in styles/engine.go).
package launch
