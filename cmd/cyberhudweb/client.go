package main

import (
	"time"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// Client talks to the cyberhud daemon's console Unix-domain socket. The web
// UI is just another client of the same commands the CLI uses.
type Client struct {
	socketPath string
	timeout    time.Duration
}

// NewClient returns a Client that dials socketPath with the given per-command
// timeout. A zero timeout uses consoleproto.DefaultTimeout.
func NewClient(socketPath string, timeout time.Duration) *Client {
	return &Client{socketPath: socketPath, timeout: timeout}
}

// Send issues a single command on its own connection and returns the
// daemon's response. An ERR response is a Response with OK false, not an
// error; the error is for the socket failing.
func (c *Client) Send(cmd string) (consoleproto.Response, error) {
	return consoleproto.Roundtrip(c.socketPath, cmd, c.timeout)
}
