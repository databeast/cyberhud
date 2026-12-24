// Package audio is a minimal PulseAudio native-protocol client for cyberhud:
// a live output level meter and short UI sound effects played from the
// server's sample cache.
//
// It speaks only the handful of protocol messages those two jobs need, over a
// local unix socket, in pure Go (no cgo, no libpulse). PipeWire's
// pipewire-pulse server answers the same protocol.
//
// Unlike runtime/host, the package is stateful: a [Conn] owns a socket and a
// read goroutine. The owner opens it when it becomes active and closes it
// when it stops.
package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

var (
	// ErrUnavailable is returned by [Open] when no PulseAudio server socket
	// can be reached.
	ErrUnavailable = errors.New("audio: no PulseAudio server reachable")
	// ErrServerTooOld is returned by [Open] when the server speaks a protocol
	// older than this client supports.
	ErrServerTooOld = errors.New("audio: PulseAudio server too old")
	// ErrClosed is returned by operations on a closed [Conn].
	ErrClosed = errors.New("audio: connection closed")
	// ErrTimeout is returned when the server does not answer in time.
	ErrTimeout = errors.New("audio: request timed out")
)

// Error is an error code reported by the PulseAudio server.
type Error uint32

var errorNames = map[Error]string{
	1:  "access denied",
	2:  "unknown command",
	3:  "invalid argument",
	4:  "entity exists",
	5:  "no such entity",
	6:  "connection refused",
	7:  "protocol error",
	8:  "timeout",
	9:  "no authentication key",
	10: "internal error",
	11: "connection terminated",
	12: "entity killed",
	13: "invalid server",
	14: "module initialization failed",
	15: "bad state",
	16: "no data",
	17: "incompatible protocol version",
	18: "too large",
	19: "not supported",
}

func (e Error) Error() string {
	if n, ok := errorNames[e]; ok {
		return "audio: server error: " + n
	}
	return fmt.Sprintf("audio: server error %d", uint32(e))
}

// Options configures [Open]. The zero value is usable.
type Options struct {
	// Socket is the unix socket path of the server. When empty the path
	// comes from PULSE_SERVER, else the per-user runtime socket, else the
	// system-wide socket.
	Socket string
	// ClientName is how this client is named in server tools such as pavucontrol.
	// Default "cyberhud".
	ClientName string
	// Timeout bounds the connection attempt and every request. Default 2s.
	Timeout time.Duration
}

// Conn is a connection to a PulseAudio server. It is safe for concurrent use.
type Conn struct {
	nc      net.Conn
	timeout time.Duration
	version uint32

	wmu sync.Mutex // serializes frame writes

	mu      sync.Mutex // guards the fields below
	nextTag uint32
	pending map[uint32]waiter
	meters  map[uint32]*Meter
	samples map[string]struct{}
	err     error
}

type reply struct {
	body []byte
	err  error
}

// waiter is a request awaiting its reply.
type waiter struct {
	ch   chan reply
	hook func(body []byte)
}

const cookieLen = 256

// Open connects to the server, authenticates and names the client.
func Open(opts Options) (*Conn, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 2 * time.Second
	}
	if opts.ClientName == "" {
		opts.ClientName = "cyberhud"
	}

	var nc net.Conn
	lastErr := errors.New("no candidate socket")
	for _, p := range socketCandidates(opts.Socket) {
		var err error
		nc, err = net.DialTimeout("unix", p, opts.Timeout)
		if err == nil {
			break
		}
		nc = nil
		lastErr = err
	}
	if nc == nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, lastErr)
	}

	c := &Conn{
		nc:      nc,
		timeout: opts.Timeout,
		pending: make(map[uint32]waiter),
		meters:  make(map[uint32]*Meter),
		samples: make(map[string]struct{}),
	}
	go c.readLoop()

	if err := c.handshake(opts.ClientName); err != nil {
		c.shutdown(err)
		return nil, err
	}
	return c, nil
}

// socketCandidates lists the unix socket paths to try, in order.
func socketCandidates(explicit string) []string {
	if explicit != "" {
		return []string{explicit}
	}
	if env := os.Getenv("PULSE_SERVER"); env != "" {
		var out []string
		for _, f := range strings.Fields(env) {
			if p, ok := strings.CutPrefix(f, "unix:"); ok {
				out = append(out, p)
			} else if strings.HasPrefix(f, "/") {
				out = append(out, f)
			}
		}
		return out // TCP servers are not supported
	}
	var out []string
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		out = append(out, path.Join(d, "pulse", "native"))
	}
	return append(out, "/run/pulse/native")
}

// readCookie returns the authentication cookie. A server started with
// auth-anonymous accepts any cookie, so a missing file yields zeroes.
func readCookie() []byte {
	p := os.Getenv("PULSE_COOKIE")
	if p == "" {
		if h := os.Getenv("HOME"); h != "" {
			p = path.Join(h, ".config", "pulse", "cookie")
		}
	}
	if p != "" {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			return b
		}
	}
	return make([]byte, cookieLen)
}

func (c *Conn) handshake(clientName string) error {
	cookie := readCookie()
	d, err := c.request(opAuth, func(e *encoder) {
		e.u32(protocolVersion)
		e.arbitrary(cookie)
	})
	if err != nil {
		return err
	}
	v := d.u32() & 0xFFFF
	if d.err != nil {
		return d.err
	}
	if v < minServerVersion {
		return fmt.Errorf("%w: protocol %d", ErrServerTooOld, v)
	}
	c.version = min(v, protocolVersion)

	_, err = c.request(opSetClientName, func(e *encoder) {
		e.propList(map[string]string{"application.name": clientName})
	})
	return err
}

// request sends one command and waits for its reply. build appends the
// command's arguments and may be nil.
func (c *Conn) request(op uint32, build func(*encoder)) (*decoder, error) {
	return c.requestHook(op, build, nil)
}

// requestHook is request with a hook that runs on the read goroutine when a
// successful reply arrives, before the next frame is read. A caller that must
// act on a reply before any frame that follows it (stream data) uses it.
func (c *Conn) requestHook(op uint32, build func(*encoder), hook func(body []byte)) (*decoder, error) {
	ch := make(chan reply, 1)
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return nil, err
	}
	tag := c.nextTag
	c.nextTag++
	c.pending[tag] = waiter{ch: ch, hook: hook}
	c.mu.Unlock()

	e := newCommand(op, tag)
	if build != nil {
		build(e)
	}
	if err := c.write(controlChannel, e.b); err != nil {
		c.dropPending(tag)
		return nil, err
	}

	t := time.NewTimer(c.timeout)
	defer t.Stop()
	select {
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		return &decoder{b: r.body}, nil
	case <-t.C:
		c.dropPending(tag)
		return nil, ErrTimeout
	}
}

func (c *Conn) dropPending(tag uint32) {
	c.mu.Lock()
	delete(c.pending, tag)
	c.mu.Unlock()
}

func (c *Conn) write(channel uint32, payload []byte) error {
	buf := appendFrame(make([]byte, 0, frameHeaderLen+len(payload)), channel, payload)
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_ = c.nc.SetWriteDeadline(time.Now().Add(c.timeout))
	if _, err := c.nc.Write(buf); err != nil {
		c.shutdown(err)
		return err
	}
	return nil
}

func (c *Conn) readLoop() {
	var hdr [frameHeaderLen]byte
	for {
		if _, err := io.ReadFull(c.nc, hdr[:]); err != nil {
			c.shutdown(err)
			return
		}
		n := binary.BigEndian.Uint32(hdr[0:4])
		channel := binary.BigEndian.Uint32(hdr[4:8])
		if n > maxFrameLen {
			c.shutdown(errProtocol)
			return
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(c.nc, body); err != nil {
			c.shutdown(err)
			return
		}
		if channel == controlChannel {
			c.handleControl(body)
		} else {
			c.handleData(channel, body)
		}
	}
}

func (c *Conn) handleControl(body []byte) {
	d := &decoder{b: body}
	op := d.u32()
	tag := d.u32()
	if d.err != nil {
		return
	}
	switch op {
	case opReply:
		c.deliver(tag, reply{body: d.b})
	case opError:
		code := d.u32()
		if d.err != nil {
			code = 7 // protocol error
		}
		c.deliver(tag, reply{err: Error(code)})
	case opRecordStreamKilled:
		idx := d.u32()
		if d.err != nil {
			return
		}
		c.mu.Lock()
		m := c.meters[idx]
		delete(c.meters, idx)
		c.mu.Unlock()
		if m != nil {
			m.fail(Error(12)) // entity killed
		}
	}
}

func (c *Conn) deliver(tag uint32, r reply) {
	c.mu.Lock()
	w, ok := c.pending[tag]
	delete(c.pending, tag)
	c.mu.Unlock()
	if !ok {
		return
	}
	if w.hook != nil && r.err == nil {
		w.hook(r.body)
	}
	w.ch <- r
}

func (c *Conn) handleData(channel uint32, body []byte) {
	c.mu.Lock()
	m := c.meters[channel]
	c.mu.Unlock()
	if m != nil {
		m.push(body)
	}
}

// shutdown tears the connection down once, failing every waiter with err.
func (c *Conn) shutdown(err error) {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		err = ErrClosed
	}
	c.err = err
	pending := c.pending
	meters := c.meters
	c.pending = make(map[uint32]waiter)
	c.meters = make(map[uint32]*Meter)
	c.mu.Unlock()

	_ = c.nc.Close()
	for _, w := range pending {
		w.ch <- reply{err: err}
	}
	for _, m := range meters {
		m.fail(err)
	}
}

// Close removes every sample this connection registered, closes its meters
// and drops the socket. It is safe to call more than once.
func (c *Conn) Close() error {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return nil
	}
	meters := make([]*Meter, 0, len(c.meters))
	for _, m := range c.meters {
		meters = append(meters, m)
	}
	names := make([]string, 0, len(c.samples))
	for n := range c.samples {
		names = append(names, n)
	}
	c.mu.Unlock()

	for _, m := range meters {
		_ = m.Close()
	}
	for _, n := range names {
		_ = c.Unregister(n)
	}
	c.shutdown(ErrClosed)
	return nil
}
