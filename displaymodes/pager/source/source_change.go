package source

import (
	"sync"

	"github.com/databeast/cyberhud/display/feedkit"
)

// activeReaderState holds the package-level references to the current tail
// reader and line buffer. These are needed because the command handler
// (package-level) must be able to stop/start the reader when the source
// changes at runtime. The instance lifecycle (Activate/Deactivate) also uses
// these to manage the reader.
var activeReaderState struct {
	sync.Mutex
	reader *TailReader
	buffer *feedkit.LineBuffer
	scroll *ScrollState
	page   *PageState
}

// SetActiveReader stores the reader and buffer references for use by the
// command handler's PostApply hook. Called during Activate().
func SetActiveReader(r *TailReader, buf *feedkit.LineBuffer) {
	activeReaderState.Lock()
	defer activeReaderState.Unlock()
	activeReaderState.reader = r
	activeReaderState.buffer = buf
}

// SetActiveScroll stores the scroll state reference for runtime speed updates.
// Called during Activate() when the surface is classified as fast.
func SetActiveScroll(s *ScrollState) {
	activeReaderState.Lock()
	defer activeReaderState.Unlock()
	activeReaderState.scroll = s
}

// SetActivePage stores the page state reference. Called during Activate() when the surface is classified as slow.
func SetActivePage(p *PageState) {
	activeReaderState.Lock()
	defer activeReaderState.Unlock()
	activeReaderState.page = p
}

// ClearActiveReader removes the reader, buffer, scroll, and page references.
// Called during Deactivate().
func ClearActiveReader() {
	activeReaderState.Lock()
	defer activeReaderState.Unlock()
	activeReaderState.reader = nil
	activeReaderState.buffer = nil
	activeReaderState.scroll = nil
	activeReaderState.page = nil
}

// ActiveStateSnapshot returns the active reader, buffer, scroll state and page
// state together, each nil when not set.
func ActiveStateSnapshot() (*TailReader, *feedkit.LineBuffer, *ScrollState, *PageState) {
	activeReaderState.Lock()
	defer activeReaderState.Unlock()
	return activeReaderState.reader, activeReaderState.buffer, activeReaderState.scroll, activeReaderState.page
}

// RestartActiveReader stops the active reader and, when p names a source,
// starts it again with p. With no source the reader is left stopped, so no
// connection is attempted. If the new source fails to open, the reader's own
// retry logic handles it without reverting to the previous source. It does
// nothing when there is no active reader.
func RestartActiveReader(p Policy) {
	r, buf, _, _ := ActiveStateSnapshot()
	if r == nil {
		return
	}
	r.Stop()
	if p.Source != "" {
		r.Start(p, buf)
	}
}
