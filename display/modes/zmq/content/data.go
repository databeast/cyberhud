package content

// ZMQData is the mode-specific snapshot consumed by style Build methods.
//
// It carries the current message buffer (Lines, newest last) plus the stream
// identity from the active policy. The styles draw no header; they read only
// Endpoint, to tell an unconfigured mode from one waiting for messages.
type ZMQData struct {
	// Lines is the message buffer snapshot, oldest first and newest last.
	Lines []string

	// Endpoint is the configured ZMQ connection string (may be empty when the
	// mode is idle/unconfigured).
	Endpoint string

	// SocketType is the ZMQ socket pattern, SocketSub or SocketPull.
	SocketType SocketType

	// Topic is the SUB topic filter; empty means "all messages" (and is ignored
	// for PULL sockets).
	Topic string
}
