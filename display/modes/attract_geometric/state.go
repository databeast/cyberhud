package attract_geometric

import (
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
)

// firstFrameStep is the animation step taken on the very first frame, before
// there is a previous frame to measure from, so the deferred cluster fade-in
// starts moving immediately.
const firstFrameStep = 16 * time.Millisecond

// State is one geometric effect's per-instance state: its frame clock and
// count, its clusters and fragments, and the cached static frame for
// slow-refresh panels. Each mode instance owns one, so regions running the
// mode animate independently. The zero value is ready to use.
//
// The mutex guards the animation fields: the render loop builds views while
// RenderCacheKey may be asked for a key.
type State struct {
	displaymodes.Animation

	mu              sync.Mutex
	clusters        []source.ClusterConfig
	pendingClusters []source.ClusterConfig
	stashedClusters []source.ClusterConfig
	fragmentState   source.FragmentState
	perfState       source.PerfState
	time            float64
	rng             *rand.Rand
	scaleFactor     float64
	panelW, panelH  int
	initialized     bool
	initFrames      int

	slow slowFrameCache
}

// newRNG returns a random source seeded from the frame instant, so hardware
// gets a different arrangement on every activation while a snapshot renders
// the same one on every run.
func (s *State) newRNG() *rand.Rand {
	return rand.New(rand.NewSource(s.Clock().Now().UnixNano()))
}

// initAnimState initializes the animation state for the given panel dimensions.
func (s *State) initAnimState(panelW, panelH int) {
	s.rng = s.newRNG()
	s.scaleFactor = computeScaleFactor(panelW, panelH)
	s.panelW = panelW
	s.panelH = panelH

	policy := tunePolicyForUltraLowRes(GetPolicy(), panelW, panelH)
	baseCount := int(math.Round(float64(10) * policy.Density))
	allClusters := source.InitializeClusters(panelW, panelH, baseCount, s.rng)

	s.pendingClusters = allClusters
	s.clusters = nil
	s.stashedClusters = nil
	s.fragmentState = source.FragmentState{}
	s.perfState = source.PerfState{
		CurrentSquareCount:  len(allClusters),
		OriginalSquareCount: len(allClusters),
	}
	s.time = 0
	s.initialized = true
	s.initFrames = 0
}

// tickFrame advances the animation state by one frame.
func (s *State) tickFrame() {
	policy := tunePolicyForUltraLowRes(GetPolicy(), s.panelW, s.panelH)

	// The speed policy drives the region clock, so elapsed is animation time
	// at the configured speed, capped at the stall limit.
	s.ApplySpeed(frameclock.Speed(policy.Speed))
	speed := s.Clock().Speed()
	elapsed := s.Step(source.MaxTickElapsed)
	if s.Frames() == 1 {
		elapsed = time.Duration(float64(firstFrameStep) * float64(speed))
	}

	// Advance animation time.
	s.time += elapsed.Seconds() * source.SpeedMultiplier

	// Deferred initialization (first 3 frames).
	if s.initFrames < source.DeferredInitFrames && len(s.pendingClusters) > 0 {
		s.initFrames++
		remaining := source.DeferredInitFrames - s.initFrames + 1
		count := int(math.Ceil(float64(len(s.pendingClusters)) / float64(remaining)))
		if count > len(s.pendingClusters) {
			count = len(s.pendingClusters)
		}
		s.clusters = append(s.clusters, s.pendingClusters[:count]...)
		s.pendingClusters = s.pendingClusters[count:]
	}

	// Determine active clusters (opacity >= 0.1 threshold).
	var activeClusters []source.ClusterConfig
	for _, cl := range s.clusters {
		elapsedSinceSpawn := s.time - cl.SpawnTime
		if elapsedSinceSpawn <= 0 {
			continue
		}
		fadeInFactor := math.Min(1.0, elapsedSinceSpawn/cl.FadeInDuration)
		active := false
		for _, sq := range cl.Squares {
			baseOp := source.ComputeFadeOpacity(s.time, sq.PhaseOffset, sq.CycleDuration, sq.PeakOpacity)
			if baseOp*fadeInFactor >= source.ActiveOpacityThreshold {
				active = true
				break
			}
		}
		if active {
			activeClusters = append(activeClusters, cl)
		}
	}

	// Rectangle lifecycle: replace dead squares (max 1 per frame).
	replacements := 0
	for ci := range s.clusters {
		if replacements >= source.MaxReplacementsPerFrame {
			break
		}
		cl := &s.clusters[ci]
		elapsedSinceSpawn := s.time - cl.SpawnTime
		if elapsedSinceSpawn <= 0 {
			continue
		}
		fadeInFactor := elapsedSinceSpawn / cl.FadeInDuration
		if fadeInFactor < 1.0 {
			continue
		}

		// Iterate from last to first.
		for si := len(cl.Squares) - 1; si >= 0 && replacements < source.MaxReplacementsPerFrame; si-- {
			sq := cl.Squares[si]
			age := s.time / sq.CycleDuration
			if age > 1.0 {
				fadeOp := source.ComputeFadeOpacity(s.time, sq.PhaseOffset, sq.CycleDuration, sq.PeakOpacity)
				if fadeOp < 0.01 {
					newSq := spawnReplacement(cl, si, s.rng, s.scaleFactor, s.panelW, s.panelH)
					cl.Squares[si] = newSq
					replacements++
				}
			}
		}
	}

	// Fragment lifecycle: remove expired fragments.
	alive := s.fragmentState.ActiveFragments[:0]
	for _, f := range s.fragmentState.ActiveFragments {
		if source.ComputeFragmentOpacity(f, s.time) >= 0 {
			alive = append(alive, f)
		}
	}
	s.fragmentState.ActiveFragments = alive

	// Spawn fragment if conditions are met.
	if shouldRenderFragments(s.panelW, s.panelH) && len(activeClusters) > 0 {
		source.SpawnFragment(&s.fragmentState, s.time, activeClusters, s.panelW, s.panelH, s.rng, s.scaleFactor)
	}

	// Performance evaluation measures render load, so it needs the real frame
	// gap, not animation time: at speed 3 an on-time frame carries three times
	// the animation time and would read as a struggling renderer. Undo the
	// speed scaling. While paused there is no gap to measure, so skip it.
	if speed <= 0 {
		return
	}
	frameTimeMs := elapsed.Seconds() * 1000 / float64(speed)
	decision := evaluatePerformance(&s.perfState, frameTimeMs)
	switch decision.Action {
	case PerfReduce:
		if decision.NewCount < len(s.clusters) {
			stashed := make([]source.ClusterConfig, len(s.clusters)-decision.NewCount)
			copy(stashed, s.clusters[decision.NewCount:])
			s.stashedClusters = append(s.stashedClusters, stashed...)
			s.clusters = s.clusters[:decision.NewCount]
		}
	case PerfRestore:
		toRestore := decision.NewCount - len(s.clusters)
		if toRestore > len(s.stashedClusters) {
			toRestore = len(s.stashedClusters)
		}
		if toRestore > 0 {
			s.clusters = append(s.clusters, s.stashedClusters[:toRestore]...)
			s.stashedClusters = s.stashedClusters[toRestore:]
		}
	}
}

// spawnReplacement creates a replacement square for a dead rectangle in a cluster.
func spawnReplacement(cl *source.ClusterConfig, removedIdx int, rng *rand.Rand, scaleFactor float64, panelW, panelH int) source.SquareConfig {
	removed := cl.Squares[removedIdx]

	// Replacement size: (15 + rng()*40) * scaleFactor, with fallback clamp.
	newSize := (15 + rng.Float64()*40) * scaleFactor
	if scaledSizeMax(scaleFactor) < 20 {
		newSize = math.Max(4, newSize)
	}

	// Try 10 random anchor-grid positions, reject if within newSize*0.5 of removed.
	var offsetX, offsetY float64
	placed := false
	minDist := newSize * 0.5

	// Build list of remaining squares (excluding the one being replaced).
	remaining := make([]source.SquareConfig, 0, len(cl.Squares)-1)
	for i, sq := range cl.Squares {
		if i != removedIdx {
			remaining = append(remaining, sq)
		}
	}

	for attempt := 0; attempt < 10 && !placed; attempt++ {
		if len(remaining) == 0 {
			break
		}
		parentIdx := rng.Intn(len(remaining))
		parent := remaining[parentIdx]

		step := parent.Size / 4.0
		halfSize := parent.Size / 2.0
		gridX := rng.Intn(5)
		gridY := rng.Intn(5)
		localX := -halfSize + float64(gridX)*step
		localY := -halfSize + float64(gridY)*step

		var worldX, worldY float64
		if parent.Rotation == 45 {
			cos45 := math.Cos(math.Pi / 4)
			sin45 := math.Sin(math.Pi / 4)
			worldX = parent.OffsetX + localX*cos45 - localY*sin45
			worldY = parent.OffsetY + localX*sin45 + localY*cos45
		} else {
			worldX = parent.OffsetX + localX
			worldY = parent.OffsetY + localY
		}

		dx := worldX - removed.OffsetX
		dy := worldY - removed.OffsetY
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist >= minDist {
			offsetX = worldX
			offsetY = worldY
			placed = true
		}
	}

	if !placed {
		// Fallback: angle + radius from cluster center (0,0).
		angle := rng.Float64() * 2 * math.Pi
		var radius float64
		if scaledSizeMax(scaleFactor) < 20 {
			radius = 20 + rng.Float64()*15
		} else {
			radius = (60 + rng.Float64()*40) * scaleFactor
		}
		offsetX = radius * math.Cos(angle)
		offsetY = radius * math.Sin(angle)
	}

	// Clamp absolute position to panel bounds to prevent offset drift off-screen over time.
	clusterAbsX := (cl.CenterXPct / 100.0) * float64(panelW)
	clusterAbsY := (cl.CenterYPct / 100.0) * float64(panelH)
	absX := clusterAbsX + offsetX
	absY := clusterAbsY + offsetY
	if absX < 0 {
		absX = 0
	} else if absX > float64(panelW) {
		absX = float64(panelW)
	}
	if absY < 0 {
		absY = 0
	} else if absY > float64(panelH) {
		absY = float64(panelH)
	}
	offsetX = absX - clusterAbsX
	offsetY = absY - clusterAbsY

	// Generate a new square with randomized parameters, then override size and position.
	sq := source.GenerateSquare(rng, nil)
	sq.Size = newSize
	sq.OffsetX = offsetX
	sq.OffsetY = offsetY

	return sq
}
