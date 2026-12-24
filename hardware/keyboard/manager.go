package keyboard

import (
	"cmp"
	"errors"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
)

// Value is what a key event reports.
type Value int32

// The key event values, as evdev reports them.
const (
	Release Value = 0
	Press   Value = 1
	Repeat  Value = 2
)

// Event is one key event from a keyboard.
type Event struct {
	Code  Code
	Value Value
	At    time.Time
}

// Device is one keyboard the manager reads. Read blocks until the next key
// event and fails once the device is gone or closed.
type Device interface {
	// Path identifies the device, such as /dev/input/event3.
	Path() string
	// Name is the device's own name, for logs and status.
	Name() string
	Read() (Event, error)
	// Grab takes or gives up exclusive access: while grabbed, no other
	// reader on the host (the console, a login) sees the device's keys.
	Grab(on bool) error
	Close() error
}

// Finder returns the keyboards not yet open. isOpen reports whether a path
// already is, so a finder skips it.
type Finder func(isOpen func(path string) bool) []Device

// DefaultRescan is how often the manager looks for keyboards that appeared.
const DefaultRescan = 2 * time.Second

// DefaultChord is the key combination that toggles the grab.
func DefaultChord() []Code { return []Code{29, 56, 34} } // Left Ctrl + Left Alt + G

// Config configures a Manager.
type Config struct {
	// GrabOnStart starts with the keyboards grabbed.
	GrabOnStart bool
	// Chord is the combination that toggles the grab, watched whether or
	// not the keyboards are grabbed. Empty is DefaultChord.
	Chord []Code
	// Keys are the keys reported as input edges while grabbed. A key not
	// listed is not reported as an input.
	Keys []Code
	// Rescan is how often to look for new keyboards. Zero is DefaultRescan.
	Rescan time.Duration
	// Sink, if set, receives every key event while grabbed, for text entry.
	// It is called from the device's read goroutine, so it must not block.
	Sink func(Event)
	// Find locates keyboards. Nil is the host's evdev devices.
	Find Finder
}

// Info describes one keyboard the manager has open.
type Info struct {
	Path string
	Name string
	// Grabbed is whether the manager holds the device exclusively. It can be
	// false while the manager is grabbed, when another process holds it.
	Grabbed bool
}

// Status is the manager's state, for the console.
type Status struct {
	Grabbed bool
	Chord   []Code
	Devices []Info
}

type openDevice struct {
	dev     Device
	grabbed bool
	// pressed holds the keys currently down on this device.
	pressed map[Code]bool
	// swallow holds keys whose press fired the chord, so the matching release
	// is not forwarded.
	swallow map[Code]bool
}

// Manager watches the host's keyboards for the grab chord and, while
// grabbed, reports the configured keys as input edges.
type Manager struct {
	cfg  Config
	keys map[Code]bool

	mu      sync.Mutex
	grabbed bool
	devices map[string]*openDevice
	edges   chan input.Edge
	closed  bool

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
	now      func() time.Time
}

// New returns a manager for cfg, not yet started.
func New(cfg Config) (*Manager, error) {
	if len(cfg.Chord) == 0 {
		cfg.Chord = DefaultChord()
	}
	if cfg.Rescan <= 0 {
		cfg.Rescan = DefaultRescan
	}
	if cfg.Find == nil {
		cfg.Find = findHost
	}
	if slices.Contains(cfg.Chord, 0) {
		return nil, errors.New("keyboard: chord has an unset key")
	}
	m := &Manager{
		cfg:     cfg,
		keys:    map[Code]bool{},
		grabbed: cfg.GrabOnStart,
		devices: map[string]*openDevice{},
		edges:   make(chan input.Edge, 32),
		stopCh:  make(chan struct{}),
		now:     time.Now,
	}
	for _, c := range cfg.Keys {
		m.keys[c] = true
	}
	return m, nil
}

// Edges is the channel the manager reports key edges on. It is closed by
// Stop. The edge's input ID is the key's name.
func (m *Manager) Edges() <-chan input.Edge { return m.edges }

// Start begins looking for keyboards in the background.
func (m *Manager) Start() {
	m.wg.Add(1)
	go m.watch()
}

// Stop releases every keyboard, ends the readers and closes the edges
// channel. It may be called more than once.
func (m *Manager) Stop() {
	m.stopOnce.Do(func() {
		close(m.stopCh)
		m.mu.Lock()
		for _, od := range m.devices {
			_ = od.dev.Grab(false)
			_ = od.dev.Close()
		}
		m.mu.Unlock()
		m.wg.Wait()
		m.mu.Lock()
		m.closed = true
		close(m.edges)
		m.mu.Unlock()
	})
}

// Grabbed reports whether the keyboards are to be held exclusively.
func (m *Manager) Grabbed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.grabbed
}

// SetGrabbed grabs or releases every keyboard, and keeps the state for
// keyboards that appear later.
func (m *Manager) SetGrabbed(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setGrabbedLocked(on)
}

// Toggle flips the grab state and returns the new one.
func (m *Manager) Toggle() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setGrabbedLocked(!m.grabbed)
	return m.grabbed
}

func (m *Manager) setGrabbedLocked(on bool) {
	m.grabbed = on
	for _, od := range m.devices {
		m.applyGrab(od)
	}
	if on {
		log.Printf("keyboard: grabbed")
	} else {
		log.Printf("keyboard: released")
	}
}

// applyGrab brings one device's grab in line with the manager's state.
func (m *Manager) applyGrab(od *openDevice) {
	if od.grabbed == m.grabbed {
		return
	}
	if err := od.dev.Grab(m.grabbed); err != nil {
		log.Printf("keyboard: %s (%s): grab=%t: %v", od.dev.Path(), od.dev.Name(), m.grabbed, err)
		return
	}
	od.grabbed = m.grabbed
}

// Status reports the grab state, the chord and the open keyboards.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := Status{Grabbed: m.grabbed, Chord: slices.Clone(m.cfg.Chord)}
	for _, od := range m.devices {
		st.Devices = append(st.Devices, Info{Path: od.dev.Path(), Name: od.dev.Name(), Grabbed: od.grabbed})
	}
	slices.SortFunc(st.Devices, func(a, b Info) int { return cmp.Compare(a.Path, b.Path) })
	return st
}

func (m *Manager) watch() {
	defer m.wg.Done()
	t := time.NewTicker(m.cfg.Rescan)
	defer t.Stop()
	for {
		m.scan()
		select {
		case <-m.stopCh:
			return
		case <-t.C:
		}
	}
}

// scan opens the keyboards that appeared since the last scan.
func (m *Manager) scan() {
	isOpen := func(path string) bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		_, ok := m.devices[path]
		return ok
	}
	for _, dev := range m.cfg.Find(isOpen) {
		m.mu.Lock()
		select {
		case <-m.stopCh:
			m.mu.Unlock()
			_ = dev.Close()
			continue
		default:
		}
		od := &openDevice{dev: dev, pressed: map[Code]bool{}, swallow: map[Code]bool{}}
		m.devices[dev.Path()] = od
		m.applyGrab(od)
		m.mu.Unlock()
		log.Printf("keyboard: %s (%s) found", dev.Path(), dev.Name())
		m.wg.Add(1)
		go m.read(od)
	}
}

// read handles one device's events until it fails or is closed.
func (m *Manager) read(od *openDevice) {
	defer m.wg.Done()
	for {
		ev, err := od.dev.Read()
		if err != nil {
			break
		}
		m.handle(od, ev)
	}
	m.mu.Lock()
	if m.devices[od.dev.Path()] == od {
		delete(m.devices, od.dev.Path())
		select {
		case <-m.stopCh:
		default:
			log.Printf("keyboard: %s (%s) gone", od.dev.Path(), od.dev.Name())
		}
	}
	m.mu.Unlock()
	_ = od.dev.Close()
}

// handle watches for the chord on every event, and while grabbed forwards
// the rest.
func (m *Manager) handle(od *openDevice, ev Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch ev.Value {
	case Press:
		od.pressed[ev.Code] = true
	case Release:
		delete(od.pressed, ev.Code)
		if od.swallow[ev.Code] {
			delete(od.swallow, ev.Code)
			return
		}
	}
	if ev.Value == Press && m.chordComplete(od, ev.Code) {
		od.swallow[ev.Code] = true
		m.setGrabbedLocked(!m.grabbed)
		return
	}
	if !m.grabbed || m.closed {
		return
	}
	if m.cfg.Sink != nil {
		m.cfg.Sink(ev)
	}
	if ev.Value == Repeat || !m.keys[ev.Code] {
		return
	}
	select {
	case m.edges <- input.Edge{Input: input.ID(ev.Code.Name()), Down: ev.Value == Press, At: ev.At}:
	default:
	}
}

// chordComplete reports whether pressing key finished the chord: key is one
// of its keys and all of them are down.
func (m *Manager) chordComplete(od *openDevice, key Code) bool {
	if !slices.Contains(m.cfg.Chord, key) {
		return false
	}
	for _, c := range m.cfg.Chord {
		if !od.pressed[c] {
			return false
		}
	}
	return true
}
