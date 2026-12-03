package source

import (
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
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
	phaseTime   time.Duration // time spent in the current fade phase
	fade        texteffect.Fade // how faded the page is; derived from phaseTime, never accumulated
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
		fade:        texteffect.Visible,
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

// Fade is how faded the page is this frame: Visible while idle, rising to Gone
// across the fade-out, falling back to Visible across the fade-in.
func (ps *PageState) Fade() texteffect.Fade { return ps.fade }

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
			ps.beginFadeOut()
		}
	} else if available > 0 {
		// Partial page — wait up to maxWaitS.
		ps.waitTimer += delta
		maxWait := time.Duration(maxWaitS) * time.Second
		if ps.waitTimer >= maxWait {
			// Timeout with partial content: pad with blank lines.
			ps.nextPage = padPage(unread, visibleRows)
			ps.nextLine += uint64(available)
			ps.beginFadeOut()
		}
	}
}

// tickFadeOut advances the fade-out animation. The fade is derived from the time
// spent in the phase, rising from Visible to Gone over fadeOutMS milliseconds.
func (ps *PageState) tickFadeOut(delta time.Duration, fadeOutMS int) {
	ps.phaseTime += delta
	p := texteffect.ProgressOf(ps.phaseTime, time.Duration(fadeOutMS)*time.Millisecond)
	ps.fade = texteffect.FadeOut(p)
	if p >= 1 {
		ps.transitionToFadeIn()
	}
}

// tickFadeIn advances the fade-in animation. The fade is derived from the time
// spent in the phase, falling from Gone to Visible over fadeInMS milliseconds.
func (ps *PageState) tickFadeIn(delta time.Duration, fadeInMS int) {
	ps.phaseTime += delta
	p := texteffect.ProgressOf(ps.phaseTime, time.Duration(fadeInMS)*time.Millisecond)
	ps.fade = texteffect.FadeIn(p)
	if p >= 1 {
		ps.transitionToIdle()
	}
}

// beginFadeOut starts the fade-out of the page being replaced.
func (ps *PageState) beginFadeOut() {
	ps.phase = PhaseFadeOut
	ps.phaseTime = 0
	ps.fade = texteffect.Visible
	ps.waitTimer = 0
}

// transitionToFadeIn moves from fade-out to fade-in, promoting nextPage to
// currentPage.
func (ps *PageState) transitionToFadeIn() {
	ps.currentPage = ps.nextPage
	ps.nextPage = nil
	ps.phase = PhaseFadeIn
	ps.phaseTime = 0
	ps.fade = texteffect.Gone
}

// transitionToIdle completes the fade-in and returns to idle state.
func (ps *PageState) transitionToIdle() {
	ps.phase = PhaseIdle
	ps.phaseTime = 0
	ps.fade = texteffect.Visible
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
// separately (PageState.Fade) and applied by the style when it rasterizes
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
