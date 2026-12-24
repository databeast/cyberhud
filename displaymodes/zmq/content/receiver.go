package content

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/go-zeromq/zmq4"

	"github.com/databeast/cyberhud/display/feedkit"
)

// defaultReceiver is the package-level receiver that feeds msgBuffer.
var defaultReceiver = feedkit.NewReceiver("zmq")

// startReceiver runs the receiver for policy. With no endpoint it stays idle
// and makes no connection attempts. A receiver that is already running is left
// alone.
func startReceiver(policy Policy, buf *feedkit.LineBuffer) {
	if strings.TrimSpace(policy.Endpoint) == "" {
		return
	}
	defaultReceiver.Start(connect(policy, buf))
}

// connect returns the ZMQ connection for policy: it dials the endpoint and
// pushes every message into buf, with JSON field filtering when configured. It
// returns when the context is cancelled or the connection fails.
func connect(policy Policy, buf *feedkit.LineBuffer) feedkit.ConnectFunc {
	fields := feedkit.ParseFields(policy.JSONFields)
	return func(ctx context.Context) error {
		sock := newSocket(ctx, policy)
		defer func() { _ = sock.Close() }()

		if err := sock.Dial(policy.Endpoint); err != nil {
			return fmt.Errorf("connection to %s failed: %w", policy.Endpoint, err)
		}
		log.Printf("[cyberhudd] zmq receiver: connected to %s (type=%s)", policy.Endpoint, policy.SocketType)

		for {
			msg, err := sock.Recv()
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return fmt.Errorf("recv error: %w", err)
			}
			feedkit.PushMessage(buf, msg.String(), fields)
		}
	}
}

// newSocket creates the ZMQ socket (SUB or PULL) for the policy's SocketType.
// A SUB socket subscribes to the configured topic.
func newSocket(ctx context.Context, policy Policy) zmq4.Socket {
	if policy.SocketType == SocketPull {
		return zmq4.NewPull(ctx)
	}
	sub := zmq4.NewSub(ctx)
	// An empty topic subscribes to all messages.
	if err := sub.SetOption(zmq4.OptionSubscribe, policy.Topic); err != nil {
		log.Printf("[cyberhudd] zmq receiver: subscribe to topic %q failed: %v", policy.Topic, err)
	}
	return sub
}
