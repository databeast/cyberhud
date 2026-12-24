package source

import (
	"log"
	"maps"
	"sync"
)

// Target is what a job acts on: a device or adapter ID.
type Target string

// Op is an action on a device or the adapter.
type Op string

// The actions.
const (
	OpConnect    Op = "connect"
	OpDisconnect Op = "disconnect"
	OpPowerOn    Op = "power on"
)

// Job is the latest action on one target: running, or failed.
type Job struct {
	Op      Op
	Running bool
	Failed  bool
}

// Jobs runs the actions the user selects off the render goroutine, since
// connecting a device can take many seconds, and remembers which are running
// and which failed so the list can show it. Each instance owns one.
type Jobs struct {
	mu   sync.Mutex
	jobs map[Target]Job
}

// NewJobs returns an empty job list.
func NewJobs() *Jobs { return &Jobs{jobs: map[Target]Job{}} }

// Start runs do for op on t in the background, unless an action on t is
// already running; it reports whether it started one. When do returns, the
// job is marked done or failed and done is called.
func (j *Jobs) Start(t Target, op Op, do func() error, done func()) bool {
	j.mu.Lock()
	if cur, ok := j.jobs[t]; ok && cur.Running {
		j.mu.Unlock()
		return false
	}
	j.jobs[t] = Job{Op: op, Running: true}
	j.mu.Unlock()
	go func() {
		err := do()
		j.mu.Lock()
		if err != nil {
			log.Printf("bluetooth: %s %s failed: %v", op, t, err)
			j.jobs[t] = Job{Op: op, Failed: true}
		} else {
			delete(j.jobs, t)
		}
		j.mu.Unlock()
		if done != nil {
			done()
		}
	}()
	return true
}

// ClearFailed forgets the failed jobs, so their rows read normally again.
// Running jobs are kept.
func (j *Jobs) ClearFailed() {
	j.mu.Lock()
	defer j.mu.Unlock()
	maps.DeleteFunc(j.jobs, func(_ Target, job Job) bool { return job.Failed })
}

// Snapshot returns a copy of the current jobs.
func (j *Jobs) Snapshot() map[Target]Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	return maps.Clone(j.jobs)
}
