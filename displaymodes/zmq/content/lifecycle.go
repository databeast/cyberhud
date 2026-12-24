package content

import "github.com/databeast/cyberhud/display/feedkit"

// msgBuffer is the package-level message buffer shared between the receiver
// and the rendering/command layers. Its capacity tracks Policy.MaxLines.
var msgBuffer = feedkit.NewLineBuffer(DefaultPolicy().MaxLines)

// Activate starts the ZMQ receiver using the current policy and package-level
// buffer. If the receiver is already active, the call is a no-op.
func Activate() {
	startReceiver(GetPolicy(), msgBuffer)
}

// Deactivate stops the ZMQ receiver. The message buffer contents are preserved.
// If the receiver is not active, the call is a no-op.
func Deactivate() {
	defaultReceiver.Stop()
}

// Clear empties the message buffer.
func Clear() {
	msgBuffer.Clear()
}

// SnapshotLines returns a copy of the current message buffer.
func SnapshotLines() []string {
	return msgBuffer.Snapshot()
}

// BufferSeq returns the message buffer sequence counter.
func BufferSeq() uint64 {
	return msgBuffer.Seq()
}

// ClearMessages clears the package-level message buffer.
func ClearMessages() { msgBuffer.Clear() }

// PushMessage appends one line to the package-level message buffer.
func PushMessage(msg string) { msgBuffer.Push(msg) }
