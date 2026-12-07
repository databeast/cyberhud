package host

import (
	"math"
	"sort"
)

// CoreCounters holds one core's cumulative CPU time, in seconds, split by
// state as the kernel reports it in /proc/stat.
type CoreCounters struct {
	User    float64
	Nice    float64
	System  float64
	Idle    float64
	IOWait  float64
	IRQ     float64
	SoftIRQ float64
	Steal   float64
}

// Total returns the sum of every state in c.
func (c CoreCounters) Total() float64 {
	return c.User + c.Nice + c.System + c.Idle + c.IOWait + c.IRQ + c.SoftIRQ + c.Steal
}

// CPUState is the per-core counter reading a caller keeps between
// CPUUtilization calls. Utilization is a delta between two readings, so the
// caller owns this state; host itself retains nothing.
type CPUState struct {
	PerCore []CoreCounters
}

// CoreUtilization returns the busy fraction [0,1] of one core between two
// readings: non-idle time delta over total time delta. Idle includes IOWait.
// Returns 0 when no time elapsed.
func CoreUtilization(prev, curr CoreCounters) float64 {
	totalDelta := curr.Total() - prev.Total()
	if totalDelta <= 0 {
		return 0
	}
	idleDelta := (curr.Idle + curr.IOWait) - (prev.Idle + prev.IOWait)
	util := (totalDelta - idleDelta) / totalDelta
	switch {
	case util < 0:
		return 0
	case util > 1:
		return 1
	}
	return util
}

// Utilization returns per-core busy fractions between two readings. Returns
// nil when prev is empty (first reading) or the core count changed, since no
// valid delta exists.
func Utilization(prev, curr CPUState) []float64 {
	if len(prev.PerCore) == 0 || len(prev.PerCore) != len(curr.PerCore) {
		return nil
	}
	utils := make([]float64, len(curr.PerCore))
	for i := range curr.PerCore {
		utils[i] = CoreUtilization(prev.PerCore[i], curr.PerCore[i])
	}
	return utils
}

// Cores is an amount of CPU time per unit of wall time: 1.0 is one core kept
// fully busy, so a multi-threaded process can exceed 1, up to the core count.
type Cores float64

// Process is one process's CPU use over an interval.
type Process struct {
	Name string // command name (the comm field of /proc/[pid]/stat)
	PID  int    // process ID
	CPU  Cores  // CPU used over the interval
}

// ProcessState is the reading a caller keeps between ProcessLoad calls:
// every process's cumulative CPU time plus the machine's totals at that
// moment. As with CPUState, the caller owns it; host retains nothing.
type ProcessState struct {
	TotalSeconds float64         // CPU time summed over all cores and states
	IdleSeconds  float64         // idle + iowait time summed over all cores
	CoreCount    int             // online cores at this reading
	CPUSeconds   map[int]float64 // per-PID CPU time (user + system)
	Names        map[int]string  // per-PID command name
}

// ProcessSample is the load over one interval between two readings.
type ProcessSample struct {
	OK        bool      // false when no valid interval exists (first reading)
	Busy      float64   // whole-machine busy fraction [0,1] over the interval
	CoreCount int       // online cores
	Processes []Process // every process, by descending CPU
}

// LoadBetween computes the load between two readings. Each process's CPU is
// its CPU-time delta over the wall time one core had in the interval (the
// machine's total CPU-time delta divided by its core count), so 1.0 is one
// full core. A process absent from prev started during the interval, so all
// of its CPU time counts. The result is not capped, so callers can aggregate
// (e.g. group by name) before trimming. OK is false when prev is empty or no
// time elapsed.
func LoadBetween(prev, curr ProcessState) ProcessSample {
	totalDelta := curr.TotalSeconds - prev.TotalSeconds
	if prev.TotalSeconds <= 0 || totalDelta <= 0 || curr.CoreCount < 1 {
		return ProcessSample{}
	}
	coreSeconds := totalDelta / float64(curr.CoreCount)
	busy := 1 - (curr.IdleSeconds-prev.IdleSeconds)/totalDelta
	busy = math.Max(0, math.Min(1, busy))

	maxCores := Cores(curr.CoreCount)
	procs := make([]Process, 0, len(curr.CPUSeconds))
	for pid, cpu := range curr.CPUSeconds {
		used := Cores((cpu - prev.CPUSeconds[pid]) / coreSeconds)
		switch {
		case used < 0: // PID reused by a younger process
			used = 0
		case used > maxCores:
			used = maxCores
		}
		procs = append(procs, Process{Name: curr.Names[pid], PID: pid, CPU: used})
	}
	return ProcessSample{OK: true, Busy: busy, CoreCount: curr.CoreCount, Processes: rankProcesses(procs)}
}

// rankProcesses sorts processes by descending CPU (ties by ascending PID, so
// the order is deterministic).
func rankProcesses(procs []Process) []Process {
	sort.Slice(procs, func(i, j int) bool {
		if procs[i].CPU != procs[j].CPU {
			return procs[i].CPU > procs[j].CPU
		}
		return procs[i].PID < procs[j].PID
	})
	return procs
}
