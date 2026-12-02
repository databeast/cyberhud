package source

import (
	"time"
)

// pagePhase represents the current state of a page transition.
type PagePhase int

const (
	// phaseIdle means the current page is being displayed, no transition in progress.
	PhaseIdle PagePhase = iota

	// phaseFadeOut means the current page is fading out before the next page appears.
	PhaseFadeOut

	// phaseFadeIn means the next page is fading in to replace the previous page.
	PhaseFadeIn
)

// pageState tracks the state of page transitions for slow-display rendering.
type PageState struct {
	currentPage []string      // lines currently displayed
	nextPage    []string      // lines queued for next transition
	phase       PagePhase     // idle | fadeOut | fadeIn
	fadeAlpha   float64       // 0.0–1.0 opacity during transition
	cadence     time.Duration // computed from visible rows × per_line_time
	waitTimer   time.Duration // tracks time waiting for a full page
	nextLine    uint64        // absolute position of the first unread line
}

// newPageState creates a pageState with the given cadence.
func NewPageState(visibleRows int, perLineTimeMS int) *PageState {
	return &PageState{
		currentPage: []string{},
		nextPage:    []string{},
		phase:       PhaseIdle,
		fadeAlpha:   1.0,
		cadence:     computePageCadence(visibleRows, perLineTimeMS),
		waitTimer:   0,
	}
}

// computePageCadence calculates the page cadence as max(3000ms, visibleRows × perLineTime).
func computePageCadence(visibleRows int, perLineTimeMS int) time.Duration {
	const minCadenceMS = 3000

	cadenceMS := visibleRows * perLineTimeMS
	if cadenceMS < minCadenceMS {
		cadenceMS = minCadenceMS
	}
	return time.Duration(cadenceMS) * time.Millisecond
}

// tick advances the page state by the given delta duration. It handles
// phase transitions and timing logic for page cadence, fade-out, and fade-in.
//
// Parameters:
//   - delta: elapsed time since last tick
//   - bufferLines: current snapshot of lines available in the buffer
//   - firstLine: absolute position of the first line in bufferLines
//   - visibleRows: number of rows that fit on the display surface
//   - fadeOutMS: configured fade-out duration in milliseconds
//   - fadeInMS: configured fade-in duration in milliseconds
//   - maxWaitS: maximum wait for full page in seconds
func (ps *PageState) Tick(delta time.Duration, bufferLines []string, firstLine uint64, visibleRows int, fadeOutMS int, fadeInMS int, maxWaitS int) {
	switch ps.phase {
	case PhaseIdle:
		ps.tickIdle(delta, bufferLines, firstLine, visibleRows, maxWaitS)
	case PhaseFadeOut:
		ps.tickFadeOut(delta, fadeOutMS)
	case PhaseFadeIn:
		ps.tickFadeIn(delta, fadeInMS)
	}
}

func (ps *PageState) CurrentPage() []string { return ps.currentPage }
func (ps *PageState) NextPage() []string    { return ps.nextPage }
func (ps *PageState) Phase() PagePhase      { return ps.phase }
func (ps *PageState) FadeAlpha() float64    { return ps.fadeAlpha }

// tickIdle handles the idle phase where the current page is displayed and we
// are waiting for enough content to schedule a transition.
func (ps *PageState) tickIdle(delta time.Duration, bufferLines []string, firstLine uint64, visibleRows int, maxWaitS int) {
	if ps.nextLine < firstLine {
		ps.nextLine = firstLine
	}
	offset := ps.nextLine - firstLine
	if offset >= uint64(len(bufferLines)) || visibleRows <= 0 {
		ps.waitTimer = 0
		return
	}
	unread := bufferLines[int(offset):]
	available := len(unread)

	if available >= visibleRows {
		// Full page available — accumulate cadence time.
		ps.waitTimer += delta
		if ps.waitTimer >= ps.cadence {
			// Schedule transition: prepare next page from buffer.
			ps.nextPage = extractPage(unread, visibleRows)
			ps.nextLine += uint64(visibleRows)
			ps.phase = PhaseFadeOut
			ps.fadeAlpha = 1.0
			ps.waitTimer = 0
		}
	} else if available > 0 {
		// Partial page — wait up to maxWaitS.
		ps.waitTimer += delta
		maxWait := time.Duration(maxWaitS) * time.Second
		if ps.waitTimer >= maxWait {
			// Timeout with partial content: pad with blank lines.
			ps.nextPage = padPage(unread, visibleRows)
			ps.nextLine += uint64(available)
			ps.phase = PhaseFadeOut
			ps.fadeAlpha = 1.0
			ps.waitTimer = 0
		}
	}
}

// tickFadeOut advances the fade-out animation. fadeAlpha decreases from 1.0 to 0.0
// over fadeOutMS milliseconds.
func (ps *PageState) tickFadeOut(delta time.Duration, fadeOutMS int) {
	if fadeOutMS <= 0 {
		// Instant fade-out.
		ps.fadeAlpha = 0.0
		ps.transitionToFadeIn()
		return
	}

	fadeOutDuration := time.Duration(fadeOutMS) * time.Millisecond
	decrement := float64(delta) / float64(fadeOutDuration)
	ps.fadeAlpha -= decrement

	if ps.fadeAlpha <= 0.0 {
		ps.fadeAlpha = 0.0
		ps.transitionToFadeIn()
	}
}

// tickFadeIn advances the fade-in animation. fadeAlpha increases from 0.0 to 1.0
// over fadeInMS milliseconds.
func (ps *PageState) tickFadeIn(delta time.Duration, fadeInMS int) {
	if fadeInMS <= 0 {
		// Instant fade-in.
		ps.fadeAlpha = 1.0
		ps.transitionToIdle()
		return
	}

	fadeInDuration := time.Duration(fadeInMS) * time.Millisecond
	increment := float64(delta) / float64(fadeInDuration)
	ps.fadeAlpha += increment

	if ps.fadeAlpha >= 1.0 {
		ps.fadeAlpha = 1.0
		ps.transitionToIdle()
	}
}

// transitionToFadeIn moves from fade-out to fade-in, promoting nextPage to
// currentPage.
func (ps *PageState) transitionToFadeIn() {
	ps.currentPage = ps.nextPage
	ps.nextPage = nil
	ps.phase = PhaseFadeIn
	ps.fadeAlpha = 0.0
}

// transitionToIdle completes the fade-in and returns to idle state.
func (ps *PageState) transitionToIdle() {
	ps.phase = PhaseIdle
	ps.fadeAlpha = 1.0
	ps.waitTimer = 0
}

// extractPage takes the first visibleRows lines from the buffer.
func extractPage(bufferLines []string, visibleRows int) []string {
	if len(bufferLines) >= visibleRows {
		page := make([]string, visibleRows)
		copy(page, bufferLines[:visibleRows])
		return page
	}
	return padPage(bufferLines, visibleRows)
}

// padPage pads the given lines with blank lines to fill visibleRows.
func padPage(lines []string, visibleRows int) []string {
	page := make([]string, visibleRows)
	copy(page, lines)
	// Remaining entries are zero-value empty strings (blank lines).
	return page
}

// PageFrame resolves the display lines for the current page state, truncated to
// the column budget. It is pure frame resolution: the phase's opacity is carried
// separately (PageState.FadeAlpha) and applied by the style when it rasterizes
// the page, so this returns only the text content to show this pass.
//
// In every phase the lines to show are those on currentPage — fade-out shows the
// outgoing page, fade-in shows the incoming page already promoted to current.
// Returns nil when the layout has no usable area.
func PageFrame(ps *PageState, layout Layout) []string {
	if layout.VisibleRows <= 0 || layout.VisibleColumns <= 0 {
		return nil
	}

	display := ps.currentPage

	items := make([]string, layout.VisibleRows)
	for i := 0; i < layout.VisibleRows && i < len(display); i++ {
		items[i] = truncateCols(display[i], layout.VisibleColumns)
	}
	return items
}
