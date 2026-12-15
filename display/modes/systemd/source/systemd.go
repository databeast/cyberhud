package source

import (
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

const defaultDesiredTarget = "multi-user.target"

// BootHold is how long the mode stays up after boot completes before the
// runtime hands the region to the next mode. Long enough to read the boot time.
const BootHold = 5 * time.Second

// ladder is the boot ladder: the fixed, ordered targets every boot passes
// through. Polling these directly (instead of watching transient jobs) means
// rungs reached before cyberhud started still show as done.
var ladder = []Stage{
	{Unit: "local-fs.target", Label: "local-fs", Short: "fs"},
	{Unit: "sysinit.target", Label: "sysinit", Short: "init"},
	{Unit: "basic.target", Label: "basic", Short: "basic"},
	{Unit: "network.target", Label: "network", Short: "net"},
	{Unit: "multi-user.target", Label: "multi-user", Short: "multi"},
}

type probeFuncs struct {
	desiredTarget    func() string
	loadingTarget    func() string
	reachedMultiUser func() bool
	listTargets      func() (active int, total int)
	// stageStates returns one state per ladder rung, in ladder order; nil when
	// the states cannot be read.
	stageStates func() []StageState
	// bootTime returns kernel-start-to-finish duration; zero until finished.
	bootTime func() time.Duration
	// uptime returns time since kernel start.
	uptime func() time.Duration
	// shutdown returns the shutdown the host is carrying out, if any.
	shutdown func() ShutdownKind
}

var probes = probeFuncs{
	desiredTarget:    queryDesiredTarget,
	loadingTarget:    queryLoadingTarget,
	reachedMultiUser: queryReachedMultiUser,
	listTargets:      queryTargetCounts,
	stageStates:      queryStageStates,
	bootTime:         queryBootTime,
	uptime:           host.Uptime,
	shutdown:         queryShutdown,
}

// Sample is one raw reading of the host's boot state, before the transition
// bookkeeping in PollSnapshotAt turns it into a Snapshot.
type Sample struct {
	Desired  string
	Loading  string
	Complete bool
	Active   int
	Total    int
	// Stages is one state per ladder rung, in ladder order; nil when unreadable.
	Stages []StageState
	// BootTime is kernel-start-to-finish; zero until finished.
	BootTime time.Duration
	// Uptime is time since kernel start, for the live T+ counter.
	Uptime time.Duration
	// Shutdown is the shutdown the host is carrying out, if any.
	Shutdown ShutdownKind
}

// sampler takes one Sample at a frame instant. Production ignores the instant
// and asks systemd; a scripted test sampler plays a boot timeline against it.
var sampler = probeSample

// pollInterval bounds how often a render path re-asks systemd. Every frame of a
// fast panel calls PollSnapshotAt (BuildView, the cache key, the handoff check),
// and each real sample is several systemctl execs.
const pollInterval = 250 * time.Millisecond

var state struct {
	sync.Mutex
	desired     string
	loading     string
	loaded      string
	completedAt time.Time
	// last is the most recent sample and when it was taken, reused for render
	// calls within pollInterval of it.
	last   Sample
	lastAt time.Time
}

// probeSample reads the host through the probe functions.
func probeSample(now time.Time) Sample {
	s := Sample{
		Desired:  probes.desiredTarget(),
		Loading:  probes.loadingTarget(),
		Complete: probes.reachedMultiUser(),
	}
	s.Active, s.Total = probes.listTargets()
	s.Shutdown = PendingShutdown(now)
	if probes.stageStates != nil {
		s.Stages = probes.stageStates()
	}
	if s.Complete && probes.bootTime != nil {
		s.BootTime = probes.bootTime()
	}
	if probes.uptime != nil {
		s.Uptime = probes.uptime()
	}
	return s
}

// sampleAt returns a sample for now, reusing the last one when it is recent.
// A zero now always takes a fresh sample. Callers hold state.
func sampleAt(now time.Time) Sample {
	if !now.IsZero() && !state.lastAt.IsZero() {
		if age := now.Sub(state.lastAt); age >= 0 && age < pollInterval {
			return state.last
		}
	}
	s := sampler(now)
	if !now.IsZero() {
		state.last, state.lastAt = s, now
	}
	return s
}

var systemctlExec = func(args ...string) (string, error) {
	cmd := exec.Command("systemctl", args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// ReachedMultiUser reports whether multi-user.target is currently active.
func ReachedMultiUser() bool {
	return PollSnapshot().BootComplete
}

// PollSnapshot samples boot state without a frame instant, so no completion
// time is recorded. Render paths use PollSnapshotAt.
func PollSnapshot() Snapshot { return PollSnapshotAt(time.Time{}) }

// PollSnapshotAt samples boot state at the given frame instant. The first
// sample that sees boot complete records now as the completion time, which the
// boot hold counts from. A zero now records nothing.
func PollSnapshotAt(now time.Time) Snapshot {
	state.Lock()
	defer state.Unlock()

	raw := sampleAt(now)
	desired := sanitizeTarget(raw.Desired)
	if desired == "" {
		desired = defaultDesiredTarget
	}
	if raw.Shutdown != ShutdownNone {
		// The host is going down: the ladder gives way to one stage naming
		// how. Boot bookkeeping is left alone; it no longer matters.
		return Snapshot{
			Desired:  desired,
			Stages:   []Stage{raw.Shutdown.Stage()},
			Uptime:   raw.Uptime,
			Shutdown: raw.Shutdown,
		}
	}
	loading := sanitizeTarget(raw.Loading)
	bootComplete := raw.Complete
	active, total := raw.Active, raw.Total
	stages := buildStages(bootComplete, raw.Stages)
	var bootTime time.Duration
	if bootComplete {
		bootTime = raw.BootTime
	}

	state.desired = desired
	if bootComplete {
		if state.completedAt.IsZero() && !now.IsZero() {
			state.completedAt = now
		}
		return Snapshot{
			Desired:       state.desired,
			Loading:       state.loading,
			Loaded:        state.loaded,
			BootComplete:  true,
			ActiveTargets: active,
			TotalTargets:  total,
			Stages:        stages,
			BootTime:      bootTime,
			Uptime:        raw.Uptime,
			CompletedAt:   state.completedAt,
		}
	}
	state.completedAt = time.Time{}
	if loading == "" {
		loading = state.desired
	}
	if state.loading != "" && state.loading != loading {
		state.loaded = state.loading
	}
	state.loading = loading
	return Snapshot{
		Desired:       state.desired,
		Loading:       state.loading,
		Loaded:        state.loaded,
		ActiveTargets: active,
		TotalTargets:  total,
		Stages:        stages,
		BootFailed:    anyFailed(stages),
		Uptime:        raw.Uptime,
	}
}

// BootHandoffDue reports whether the mode has shown the completed boot for
// BootHold and the region should move on. now is the region's frame instant.
func BootHandoffDue(now time.Time) bool {
	snap := PollSnapshotAt(now)
	return snap.BootComplete && !snap.CompletedAt.IsZero() && now.Sub(snap.CompletedAt) >= BootHold
}

// buildStages returns the ladder with per-rung state. When boot is complete
// every rung is done, whatever the individual probe said: a unit that failed on
// a system that still came up is not part of the boot story.
func buildStages(bootComplete bool, states []StageState) []Stage {
	stages := make([]Stage, len(ladder))
	copy(stages, ladder)
	for i := range stages {
		switch {
		case bootComplete:
			stages[i].State = StageDone
		case i < len(states):
			stages[i].State = states[i]
		}
	}
	return stages
}

func anyFailed(stages []Stage) bool {
	for _, s := range stages {
		if s.State == StageFailed {
			return true
		}
	}
	return false
}

func queryDesiredTarget() string {
	out, err := systemctlExec("get-default", "--no-pager")
	if err != nil {
		return ""
	}
	return out
}

func queryLoadingTarget() string {
	out, err := systemctlExec("list-jobs", "--type=target", "--no-legend", "--no-pager")
	if err != nil || strings.TrimSpace(out) == "" {
		return ""
	}
	return parseLoadingTarget(out)
}

// parseLoadingTarget returns the first target in `systemctl list-jobs
// --no-legend` output, whose lines read "JOB UNIT TYPE STATE". The first field
// is the job number, so the unit is the second.
func parseLoadingTarget(out string) string {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if target := sanitizeTarget(fields[1]); target != "" {
			return target
		}
	}
	return ""
}

func queryReachedMultiUser() bool {
	_, err := systemctlExec("is-active", "--quiet", "multi-user.target", "--no-pager")
	return err == nil
}

// queryTargetCounts returns the number of active targets and total known targets.
// It uses `systemctl list-units --type=target --no-legend --no-pager --all` to
// enumerate all targets and counts how many have an "active" state.
func queryTargetCounts() (active int, total int) {
	out, err := systemctlExec("list-units", "--type=target", "--no-legend", "--no-pager", "--all")
	if err != nil || strings.TrimSpace(out) == "" {
		return 0, 0
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		// Fields: UNIT LOAD ACTIVE SUB DESCRIPTION...
		// We care about the ACTIVE column (index 2).
		total++
		if fields[2] == "active" {
			active++
		}
	}
	return active, total
}

// queryStageStates reads every ladder target's ActiveState in one systemctl call.
func queryStageStates() []StageState {
	args := []string{"show", "--property=Id,ActiveState", "--no-pager"}
	for _, s := range ladder {
		args = append(args, s.Unit)
	}
	out, err := systemctlExec(args...)
	if err != nil {
		return nil
	}
	return parseStageStates(out)
}

// parseStageStates maps `systemctl show --property=Id,ActiveState` output
// (one blank-line-separated block per unit) onto the ladder order.
func parseStageStates(out string) []StageState {
	byUnit := map[string]StageState{}
	var id, active string
	flush := func() {
		if id != "" {
			byUnit[id] = stageStateFromActive(active)
		}
		id, active = "", ""
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "Id":
			id = val
		case "ActiveState":
			active = val
		}
	}
	flush()
	states := make([]StageState, len(ladder))
	for i, s := range ladder {
		states[i] = byUnit[s.Unit]
	}
	return states
}

func stageStateFromActive(active string) StageState {
	switch active {
	case "active":
		return StageDone
	case "activating", "reloading":
		return StageActive
	case "failed":
		return StageFailed
	default:
		return StagePending
	}
}

// queryBootTime returns the time from kernel start to boot finish. The systemd
// manager's monotonic clock starts at kernel start, so FinishTimestampMonotonic
// (microseconds) is the same total `systemd-analyze time` reports. Zero until
// the manager has finished booting.
func queryBootTime() time.Duration {
	out, err := systemctlExec("show", "--property=FinishTimestampMonotonic", "--no-pager")
	if err != nil {
		return 0
	}
	return parseBootTime(out)
}

func parseBootTime(out string) time.Duration {
	for _, line := range strings.Split(out, "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || key != "FinishTimestampMonotonic" {
			continue
		}
		us, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		if err != nil || us <= 0 {
			return 0
		}
		return time.Duration(us) * time.Microsecond
	}
	return 0
}

func sanitizeTarget(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}
	target := strings.TrimSpace(fields[0])
	if strings.HasSuffix(target, ".target") {
		return target
	}
	return ""
}

// SanitizeTarget exposes target normalization for package-level tests.
func SanitizeTarget(value string) string { return sanitizeTarget(value) }

// ResetStateForTest clears the cached transition state used while polling.
func ResetStateForTest() {
	state.Lock()
	state.desired = ""
	state.loading = ""
	state.loaded = ""
	state.completedAt = time.Time{}
	state.last, state.lastAt = Sample{}, time.Time{}
	state.Unlock()
	resetShutdownForTest()
}

// SetStageProbesForTest replaces the ladder-state and boot-time probes.
func SetStageProbesForTest(stages func() []StageState, bootTime func() time.Duration) {
	probes.stageStates = stages
	probes.bootTime = bootTime
}

// SetScriptForTest replaces the whole sampler with a scripted boot timeline: fn
// is called with the frame instant and returns what the host would report then.
// Pass nil to restore the probe-backed sampler. Used by the animated snapshot,
// which plays a full boot against the snapshot's manual region clock.
func SetScriptForTest(fn func(now time.Time) Sample) {
	state.Lock()
	defer state.Unlock()
	state.last, state.lastAt = Sample{}, time.Time{}
	if fn == nil {
		sampler = probeSample
		return
	}
	sampler = fn
}

// SetProbesForTest replaces systemctl probe functions for deterministic tests.
func SetProbesForTest(desired func() string, loading func() string, reached func() bool, targets func() (int, int)) {
	state.Lock()
	sampler = probeSample
	state.last, state.lastAt = Sample{}, time.Time{}
	state.Unlock()
	probes = probeFuncs{
		desiredTarget:    desired,
		loadingTarget:    loading,
		reachedMultiUser: reached,
		listTargets:      targets,
		// Stage probes are left unset so existing tests never shell out; use
		// SetStageProbesForTest to exercise them.
	}
}
