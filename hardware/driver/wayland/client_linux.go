//go:build linux

package wayland

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// client is one connection to a Wayland compositor: object IDs, outgoing
// requests and a goroutine that reads and dispatches events.
//
// Handlers run on the reader goroutine with c.mu held. They must not block;
// they may send requests.
type client struct {
	conn *net.UnixConn

	writeMu sync.Mutex

	mu       sync.Mutex
	nextID   objectID
	handlers map[objectID]func(*event)
	globals  []global

	dead     chan struct{}
	deadErr  error
	deadOnce sync.Once
}

// global is one entry the compositor advertised on the registry.
type global struct {
	name    uint32
	iface   string
	version uint32
}

// The display is always object 1.
const displayID objectID = 1

// wl_display
const (
	displaySync        opcode = 0
	displayGetRegistry opcode = 1

	displayEventError    opcode = 0
	displayEventDeleteID opcode = 1
)

// wl_registry
const (
	registryBind opcode = 0

	registryEventGlobal opcode = 0
)

// wl_callback
const callbackEventDone opcode = 0

// roundtripTimeout bounds how long the compositor may take to answer a sync.
const roundtripTimeout = 5 * time.Second

// connect opens the compositor socket at path and starts reading events.
func connect(path string) (*client, error) {
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, fmt.Errorf("wayland: connect to %s: %w", path, err)
	}
	c := newClient(conn)
	return c, nil
}

func newClient(conn *net.UnixConn) *client {
	c := &client{
		conn:     conn,
		nextID:   2,
		handlers: map[objectID]func(*event){},
		dead:     make(chan struct{}),
	}
	c.handlers[displayID] = c.onDisplay
	go c.readLoop()
	return c
}

// close shuts the connection. Pending waits fail with err.
func (c *client) close(err error) {
	c.deadOnce.Do(func() {
		if err == nil {
			err = errors.New("wayland: connection closed")
		}
		c.deadErr = err
		close(c.dead)
		_ = c.conn.Close()
	})
}

// err returns why the connection died, or nil while it is alive.
func (c *client) err() error {
	select {
	case <-c.dead:
		return c.deadErr
	default:
		return nil
	}
}

// newObject allocates the next object ID and registers its event handler,
// which receives the object's own ID. IDs are handed out strictly in sequence
// and never reused: the compositor requires every new ID to be the next free
// one. h may be nil for objects that send no events cyberhud needs.
func (c *client) newObject(h func(self objectID, ev *event)) objectID {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	if h != nil {
		c.handlers[id] = func(ev *event) { h(id, ev) }
	}
	return id
}

// send writes one request, with its file descriptors if it carries any.
func (c *client) send(m *message) error {
	if err := c.err(); err != nil {
		return err
	}
	b, err := m.bytes()
	if err != nil {
		return err
	}
	var oob []byte
	if len(m.fds) > 0 {
		oob = unix.UnixRights(m.fds...)
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	n, oobn, err := c.conn.WriteMsgUnix(b, oob, nil)
	if err != nil {
		c.close(fmt.Errorf("wayland: write: %w", err))
		return c.deadErr
	}
	if n != len(b) || oobn != len(oob) {
		c.close(fmt.Errorf("wayland: short write (%d of %d bytes)", n, len(b)))
		return c.deadErr
	}
	return nil
}

// readLoop reads messages until the connection fails and dispatches each to
// the handler of its sender.
func (c *client) readLoop() {
	buf := make([]byte, 0, 2*maxMessageSize)
	chunk := make([]byte, maxMessageSize)
	oob := make([]byte, unix.CmsgSpace(28*4))
	for {
		n, oobn, _, _, err := c.conn.ReadMsgUnix(chunk, oob)
		if oobn > 0 {
			closeReceivedFDs(oob[:oobn])
		}
		if err != nil {
			c.close(fmt.Errorf("wayland: read: %w", err))
			return
		}
		if n == 0 {
			c.close(errors.New("wayland: compositor closed the connection"))
			return
		}
		buf = append(buf, chunk[:n]...)
		for {
			sender, op, size, err := parseHeader(buf)
			if err != nil {
				c.close(err)
				return
			}
			if size == 0 || len(buf) < size {
				break
			}
			ev := &event{sender: sender, op: op, body: append([]byte(nil), buf[headerSize:size]...)}
			buf = buf[size:]
			c.dispatch(ev)
			if c.err() != nil {
				return
			}
		}
		// Keep the remainder at the start of the buffer so it does not grow.
		buf = append(buf[:0], buf...)
	}
}

// closeReceivedFDs closes descriptors the compositor sent. None of the
// interfaces cyberhud binds send any, so they are never needed.
func closeReceivedFDs(oob []byte) {
	msgs, err := unix.ParseSocketControlMessage(oob)
	if err != nil {
		return
	}
	for _, m := range msgs {
		fds, err := unix.ParseUnixRights(&m)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			_ = unix.Close(fd)
		}
	}
}

func (c *client) dispatch(ev *event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if h := c.handlers[ev.sender]; h != nil {
		h(ev)
	}
}

// onDisplay handles wl_display events. Runs with c.mu held.
func (c *client) onDisplay(ev *event) {
	switch ev.op {
	case displayEventError:
		obj := ev.object()
		code := ev.uint()
		msg := ev.string()
		c.close(fmt.Errorf("wayland: compositor reported error %d on object %d: %s", code, obj, msg))
	case displayEventDeleteID:
		delete(c.handlers, objectID(ev.uint()))
	}
}

// roundtrip waits until the compositor has processed every request sent so
// far, and the events they caused have been dispatched.
func (c *client) roundtrip() error {
	done := make(chan struct{})
	var once sync.Once
	cb := c.newObject(func(_ objectID, ev *event) {
		if ev.op == callbackEventDone {
			once.Do(func() { close(done) })
		}
	})
	if err := c.send(newMessage(displayID, displaySync).object(cb)); err != nil {
		return err
	}
	select {
	case <-done:
		return nil
	case <-c.dead:
		return c.deadErr
	case <-time.After(roundtripTimeout):
		return errors.New("wayland: compositor did not answer a sync request")
	}
}

// loadGlobals fetches the registry and waits for every global to arrive.
// It returns the registry's object ID, needed to bind globals.
func (c *client) loadGlobals() (objectID, error) {
	// The handler runs with c.mu held, so it may append to c.globals.
	reg := c.newObject(func(_ objectID, ev *event) {
		if ev.op != registryEventGlobal {
			return
		}
		g := global{name: ev.uint(), iface: ev.string(), version: ev.uint()}
		if ev.err == nil {
			c.globals = append(c.globals, g)
		}
	})
	if err := c.send(newMessage(displayID, displayGetRegistry).object(reg)); err != nil {
		return 0, err
	}
	if err := c.roundtrip(); err != nil {
		return 0, err
	}
	return reg, nil
}

// findGlobal returns the advertised global for an interface.
func (c *client) findGlobal(iface string) (global, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, g := range c.globals {
		if g.iface == iface {
			return g, true
		}
	}
	return global{}, false
}

// bind creates a client object for a global, at the lower of the version the
// compositor offers and the version cyberhud wants.
func (c *client) bind(reg objectID, iface string, want uint32, h func(self objectID, ev *event)) (objectID, uint32, error) {
	g, ok := c.findGlobal(iface)
	if !ok {
		return 0, 0, fmt.Errorf("wayland: compositor does not offer %s", iface)
	}
	version := min(g.version, want)
	id := c.newObject(h)
	m := newMessage(reg, registryBind).uint(g.name).string(iface).uint(version).object(id)
	if err := c.send(m); err != nil {
		return 0, 0, err
	}
	return id, version, nil
}
