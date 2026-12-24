package source

import (
	"log"
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// Sampler takes one raw reading of the host. The production sampler reads the
// firmware throttle flags, the power supplies and the kernel log; tests swap
// in a scripted one.
type Sampler func() Reading

// hostReader is the production sampler. It opens the kernel log on its first
// read and keeps it open, so each read returns only the messages logged since
// the last. A log it cannot open stays unreadable: the process lacks
// permission, which does not change while it runs.
type hostReader struct {
	log   *host.KernelLog
	tried bool
}

func (h *hostReader) read() Reading {
	if !h.tried {
		h.tried = true
		if log, err := host.OpenKernelLog(); err == nil {
			h.log = log
		}
	}
	r := Reading{At: host.Now(), LogReadable: h.log != nil, Supplies: host.PowerSupplies()}
	r.Throttle, r.HasThrottle = host.ReadThrottle()
	if h.log != nil {
		if recs, err := h.log.Poll(); err == nil {
			r.Records = recs
		}
	}
	return r
}

func (h *hostReader) close() {
	if h.log != nil {
		_ = h.log.Close()
		h.log, h.tried = nil, false
	}
}

// sampler owns the power mode's sampling lifecycle: a background loop that
// reads the host every SampleInterval, independent of the render rate, and
// the latest snapshot rendering reads.
var sampler = newSamplerState()

type samplerState struct {
	sync.Mutex
	reader *hostReader
	fn     Sampler
	track  tracker
	latest Snapshot
	stop   chan struct{}

	// cfg is the gauge the policy asks for; gauge is the one open, opened for
	// gaugeCfg. They differ until the next sample reopens it. injected, when
	// set, is a gauge a test supplied, which overrides the config.
	cfg      GaugeConfig
	gauge    Gauge
	gaugeCfg GaugeConfig
	injected Gauge
	// retry counts the samples left before a gauge that failed to open is
	// tried again, and lastErr is the failure last logged.
	retry   int
	lastErr string
}

// gaugeRetrySamples is how many samples pass before a gauge that failed to
// open is tried again: a minute.
const gaugeRetrySamples = int(time.Minute / SampleInterval)

func newSamplerState() *samplerState {
	s := &samplerState{reader: &hostReader{}, cfg: DefaultGaugeConfig()}
	s.fn = s.reader.read
	return s
}

// Activate starts the background sampling loop. It takes the first reading
// synchronously, so a snapshot exists as soon as the mode is shown. Idempotent.
func Activate() {
	sampler.Lock()
	if sampler.stop != nil {
		sampler.Unlock()
		return
	}
	stop := make(chan struct{})
	sampler.stop = stop
	sampler.Unlock()

	sampleOnce()
	go samplingLoop(stop)
}

// Deactivate stops the background sampling loop and releases the kernel log.
// Idempotent.
func Deactivate() {
	sampler.Lock()
	stop := sampler.stop
	sampler.stop = nil
	sampler.Unlock()
	if stop != nil {
		close(stop)
		sampler.reader.close()
		closeGauge()
	}
}

// closeGauge closes the open gauge, so the next sample reopens it.
func closeGauge() {
	sampler.Lock()
	g := sampler.gauge
	sampler.gauge, sampler.gaugeCfg = nil, GaugeConfig{}
	sampler.Unlock()
	if g != nil {
		_ = g.Close()
	}
}

// Configure sets the gauge the sampler reads. The next sample opens it, and
// closes the one it replaces. A gauge that cannot be opened is logged and
// tried again every minute, so a chip wired up after boot is picked up.
func Configure(cfg GaugeConfig) {
	sampler.Lock()
	sampler.cfg = cfg
	sampler.Unlock()
}

// currentGauge is the gauge to read this sample, opening, replacing or
// retrying it as the config says. The bus work runs outside the lock.
func currentGauge() Gauge {
	sampler.Lock()
	if g := sampler.injected; g != nil {
		sampler.Unlock()
		return g
	}
	want, have, cur, last := sampler.cfg, sampler.gaugeCfg, sampler.gauge, sampler.lastErr
	if want == have && cur == nil && want.Enabled() {
		// An earlier open failed; wait out the retry.
		if sampler.retry--; sampler.retry <= 0 {
			have = GaugeConfig{}
		}
	}
	sampler.Unlock()
	if want == have {
		return cur
	}

	if cur != nil {
		_ = cur.Close()
	}
	var g Gauge
	var failure string
	if want.Enabled() {
		var err error
		if g, err = openGauge(want); err != nil {
			g, failure = nil, err.Error()
			if failure != last { // a gauge that stays missing logs once, not every retry
				log.Printf("power: gauge %s: %v", want.Chip, err)
			}
		}
	}
	sampler.Lock()
	sampler.gauge, sampler.gaugeCfg = g, want
	sampler.retry, sampler.lastErr = gaugeRetrySamples, failure
	sampler.Unlock()
	return g
}

func samplingLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(SampleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			sampleOnce()
		}
	}
}

// sampleOnce takes one reading and gauge measurement, folds them into the
// tracker and stores the result as the latest. The reads run outside the lock
// so rendering never waits on them. A gauge that fails to read is treated as
// absent for that sample.
func sampleOnce() {
	sampler.Lock()
	fn := sampler.fn
	sampler.Unlock()

	gauge := currentGauge()
	r := fn()
	var (
		name string
		gr   *GaugeReading
	)
	if gauge != nil {
		name = gauge.Name()
		if m, err := gauge.Read(); err == nil {
			gr = &m
		}
	}

	sampler.Lock()
	sampler.latest = sampler.track.update(r, name, gr)
	sampler.Unlock()
}

// Latest returns the most recent snapshot; its OK is false until the first
// reading. The snapshot is never mutated after it is stored, so callers may
// read it freely.
func Latest() Snapshot {
	sampler.Lock()
	defer sampler.Unlock()
	return sampler.latest
}

// SetGauge makes g the gauge the sampler reads, whatever the config says, or
// removes it with nil (for tests).
func SetGauge(g Gauge) {
	sampler.Lock()
	sampler.injected = g
	sampler.Unlock()
}

// SetSampler replaces the sampler, clears carried state, and takes one reading
// immediately so a result is available without a running loop (for tests).
func SetSampler(fn Sampler) {
	sampler.Lock()
	sampler.fn = fn
	sampler.injected = nil
	sampler.track = tracker{}
	sampler.latest = Snapshot{}
	sampler.Unlock()
	sampleOnce()
}

// Advance takes n readings back to back, as n sampling intervals would (for
// tests: lets the history and trend build without a running loop).
func Advance(n int) {
	for i := 0; i < n; i++ {
		sampleOnce()
	}
}
