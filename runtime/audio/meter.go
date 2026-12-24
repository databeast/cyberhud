package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// staleAfter is how long a meter reports its last level without a new one.
// A server suspends an idle sink's monitor, which stops the data, so silence
// must read as zero and not as the last loud value.
const staleAfter = 500 * time.Millisecond

// ErrNoDefaultSink is returned by [Conn.OpenMeter] when the server has no
// default sink to monitor.
var ErrNoDefaultSink = errors.New("audio: server has no default sink")

// MeterOptions configures [Conn.OpenMeter]. The zero value meters the
// default output in stereo at 25 readings per second.
type MeterOptions struct {
	// Source names the source to meter. Empty means the monitor of the
	// server's default sink, which is what is currently playing.
	Source string
	// Channels is 1 or 2. Default 2.
	Channels int
	// Rate is readings per second. Default 25.
	Rate int
}

// Meter reports the peak level of an audio source.
//
// It uses the server's peak-detect record stream: the server reduces the
// audio to one peak value per channel per reading, so no sample data is
// processed here.
type Meter struct {
	c        *Conn
	index    uint32
	channels int
	done     chan struct{}
	failOnce sync.Once

	mu     sync.Mutex
	levels [2]float32
	at     time.Time
	err    error
}

// OpenMeter starts metering. The meter runs until it is closed, the
// connection ends or the server kills the stream.
func (c *Conn) OpenMeter(o MeterOptions) (*Meter, error) {
	if o.Channels == 0 {
		o.Channels = 2
	}
	if o.Rate == 0 {
		o.Rate = 25
	}
	if o.Channels < 1 || o.Channels > 2 {
		return nil, fmt.Errorf("audio: meter channels %d, want 1 or 2", o.Channels)
	}
	if o.Rate < 1 || o.Rate > 1000 {
		return nil, fmt.Errorf("audio: meter rate %d, want 1..1000", o.Rate)
	}

	src := o.Source
	if src == "" {
		sink, err := c.defaultSink()
		if err != nil {
			return nil, err
		}
		src = sink + ".monitor"
	}

	m := &Meter{c: c, channels: o.Channels, done: make(chan struct{})}
	// Register from the read goroutine so the first data frame, which the
	// server may send right behind the reply, is not dropped.
	register := func(body []byte) {
		hd := &decoder{b: body}
		index := hd.u32()
		if hd.err != nil {
			return
		}
		m.index = index
		c.mu.Lock()
		if c.err == nil {
			c.meters[index] = m
		}
		c.mu.Unlock()
	}

	d, err := c.requestHook(opCreateRecordStream, func(e *encoder) {
		e.sampleSpec(FormatF32LE, o.Channels, o.Rate)
		e.channelMap(channelMap(o.Channels))
		e.u32(undefinedIndex) // source index: by name
		e.str(src)
		e.u32(undefinedIndex)         // max buffer length: server default
		e.boolean(false)              // corked
		e.u32(uint32(4 * o.Channels)) // fragment: one reading
		e.boolean(false)              // no remap
		e.boolean(false)              // no remix
		e.boolean(false)              // fix format
		e.boolean(false)              // fix rate
		e.boolean(false)              // fix channels
		e.boolean(true)               // no move
		e.boolean(false)              // variable rate
		e.boolean(true)               // peak detect
		e.boolean(true)               // adjust latency
		e.propList(map[string]string{"media.name": "cyberhud level meter"})
		e.u32(undefinedIndex) // direct on input: none
		e.boolean(false)      // early requests
		e.boolean(true)       // do not inhibit auto suspend
		e.boolean(false)      // fail on suspend
		e.emptyFormats()
		e.emptyVolumes()
		e.boolean(false) // muted
		e.boolean(false) // volume set
		e.boolean(false) // muted set
		e.boolean(false) // relative volume
		e.boolean(false) // passthrough
	}, register)
	if err != nil {
		return nil, err
	}
	if d.u32(); d.err != nil {
		return nil, d.err
	}
	return m, nil
}

// defaultSink asks the server for the name of its default sink.
func (c *Conn) defaultSink() (string, error) {
	d, err := c.request(opGetServerInfo, nil)
	if err != nil {
		return "", err
	}
	for range 4 { // package name, version, user, host
		d.str()
	}
	d.skipSampleSpec()
	sink := d.str()
	if d.err != nil {
		return "", d.err
	}
	if sink == "" {
		return "", ErrNoDefaultSink
	}
	return sink, nil
}

// channelMap is the default channel map for a mono or stereo stream.
func channelMap(channels int) []byte {
	if channels == 1 {
		return []byte{0} // mono
	}
	return []byte{1, 2} // front left, front right
}

// push folds one data frame of float32 peak readings into the meter.
func (m *Meter) push(b []byte) {
	var peak [2]float32
	stride := 4 * m.channels
	for off := 0; off+stride <= len(b); off += stride {
		for ch := 0; ch < m.channels; ch++ {
			v := math.Float32frombits(binary.LittleEndian.Uint32(b[off+4*ch:]))
			if v < 0 {
				v = -v
			}
			if v > 1 {
				v = 1
			}
			if v > peak[ch] {
				peak[ch] = v
			}
		}
	}
	m.mu.Lock()
	m.levels = peak
	m.at = time.Now()
	m.mu.Unlock()
}

// Levels returns the latest peak per channel, each 0 to 1. A meter that has
// not heard from the server recently reports zeroes.
func (m *Meter) Levels() []float32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]float32, m.channels)
	if m.at.IsZero() || time.Since(m.at) > staleAfter {
		return out
	}
	copy(out, m.levels[:m.channels])
	return out
}

// Done is closed when the meter stops: closed, killed by the server, or its
// connection ended.
func (m *Meter) Done() <-chan struct{} { return m.done }

// Err reports why a stopped meter stopped, or nil while it runs or after a
// normal [Meter.Close].
func (m *Meter) Err() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.err
}

func (m *Meter) fail(err error) {
	m.failOnce.Do(func() {
		m.mu.Lock()
		m.err = err
		m.mu.Unlock()
		close(m.done)
	})
}

// Close stops the meter and releases its server stream.
func (m *Meter) Close() error {
	m.c.mu.Lock()
	_, live := m.c.meters[m.index]
	delete(m.c.meters, m.index)
	m.c.mu.Unlock()

	var err error
	if live {
		_, err = m.c.request(opDeleteRecordStream, func(e *encoder) { e.u32(m.index) })
	}
	m.failOnce.Do(func() { close(m.done) })
	return err
}
