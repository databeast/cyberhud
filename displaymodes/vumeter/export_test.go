package vumeter

import (
	"math"
	"sync"

	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }
func RegisteredStyleNames() []string  { return vumeterRegistry.RegisteredNames() }

// scriptFeed is a feed whose levels the test sets.
type scriptFeed struct {
	mu     sync.Mutex
	levels []float32
	done   chan struct{}
}

func (f *scriptFeed) Levels() []float32 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]float32(nil), f.levels...)
}
func (f *scriptFeed) Done() <-chan struct{} { return f.done }
func (f *scriptFeed) Close() error          { return nil }

var testFeed = &scriptFeed{done: make(chan struct{})}

// SetLevelsForTest stops the background connection loop (so only the test
// decides what the meter reads, and snapshot data cannot change mid-render)
// and makes the meter read the given linear peak per channel.
func SetLevelsForTest(levels ...float32) {
	source.Deactivate()
	testFeed.mu.Lock()
	testFeed.levels = levels
	testFeed.mu.Unlock()
	source.SetFeed(testFeed)
}

// SetUnavailableForTest stops the connection loop and makes the mode see no
// audio server.
func SetUnavailableForTest() {
	source.Deactivate()
	source.SetUnavailable()
}

// StoryFrames is the length of the GIF story, in frames.
const StoryFrames = 80

// StoryLevels is the linear peak per channel at frame i of the story: a quiet
// start, a beat that builds to loud on the left, and a decay to silence. The
// two channels drift out of step so left and right read as separate.
func StoryLevels(i int) []float32 {
	t := float64(i) / StoryFrames
	envelope := math.Sin(math.Pi * t) // 0 -> 1 -> 0 across the story
	beat := func(phase float64) float64 {
		return 0.55 + 0.45*math.Abs(math.Sin(float64(i)*0.55+phase))
	}
	left := float32(envelope * beat(0) * 0.95)
	right := float32(envelope * beat(1.3) * 0.7)
	return []float32{left, right}
}
