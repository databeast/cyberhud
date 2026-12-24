// Package feedkit is the shared layer under the display modes that show a live
// feed of text lines: the bounded line buffer, JSON field extraction, and the
// connect/retry lifecycle of a background receiver. Mode packages own their
// policy, their styles and their protocol; this package owns what they share.
package feedkit

import (
	"bytes"
	"sync"
	"unicode/utf8"
)

// MaxLineBytes bounds buffered segments without a newline terminator.
// Synthetic segment boundaries are adjusted to preserve UTF-8 characters.
const MaxLineBytes = 4096

// Buffer capacity limits.
const (
	MinLines = 1
	MaxLines = 1000
)

// LineBuffer is a thread-safe ring buffer that stores text lines. Raw bytes
// enter through Ingest, which splits on newline boundaries and retains a
// trailing partial line; whole messages enter through Push. The oldest lines
// are discarded when the configured capacity is exceeded.
type LineBuffer struct {
	mu         sync.RWMutex
	lines      []string
	lineBreaks []bool
	partial    []byte // incomplete line (no trailing newline yet)
	seq        uint64 // monotonic mutation counter
	lineCount  uint64 // total number of complete lines ever stored
	maxLines   int    // configurable capacity [MinLines..MaxLines]
}

// NewLineBuffer creates a LineBuffer with the given capacity.
// The capacity is clamped to [MinLines, MaxLines].
func NewLineBuffer(maxLines int) *LineBuffer {
	maxLines = ClampMaxLines(maxLines)
	return &LineBuffer{
		lines:    make([]string, 0, maxLines),
		maxLines: maxLines,
	}
}

// Ingest processes raw bytes from the data source. It prepends any existing
// partial bytes, splits on '\n' boundaries, stores complete lines in the ring
// buffer, and retains trailing bytes without '\n' as partial. If a contiguous
// run exceeds MaxLineBytes without a newline, it is split into bounded segments.
func (b *LineBuffer) Ingest(data []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Prepend any leftover partial bytes from the previous call.
	var buf []byte
	if len(b.partial) > 0 {
		buf = make([]byte, 0, len(b.partial)+len(data))
		buf = append(buf, b.partial...)
		buf = append(buf, data...)
		b.partial = nil
	} else {
		buf = data
	}

	var newLines []string
	var newBreaks []bool

	for len(buf) > 0 {
		idx := bytes.IndexByte(buf, '\n')
		if idx >= 0 {
			// Found a newline: everything up to it is a complete line.
			newLines = append(newLines, string(buf[:idx]))
			newBreaks = append(newBreaks, true)
			buf = buf[idx+1:]
		} else if len(buf) > MaxLineBytes {
			end := MaxLineBytes
			for end > 0 && !utf8.RuneStart(buf[end]) {
				end--
			}
			if end == 0 {
				end = MaxLineBytes
			}
			newLines = append(newLines, string(buf[:end]))
			newBreaks = append(newBreaks, false)
			buf = buf[end:]
		} else {
			// No newline and within limit: retain as partial.
			b.partial = make([]byte, len(buf))
			copy(b.partial, buf)
			buf = nil
		}
	}

	b.appendLocked(newLines, newBreaks)

	// Increment sequence counter if we produced new lines or modified partial.
	b.seq++
}

// Push appends one whole message as a complete line. It does no newline
// splitting and leaves any partial line from Ingest untouched.
func (b *LineBuffer) Push(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.appendLocked([]string{line}, []bool{true})
	b.seq++
}

// Clear discards every buffered line and any partial line. Absolute line
// positions keep counting up, so a reader tracking a position sees the
// discarded lines as evicted.
func (b *LineBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = nil
	b.lineBreaks = nil
	b.partial = nil
	b.seq++
}

// appendLocked adds complete lines and drops the oldest beyond capacity.
// The caller holds b.mu.
func (b *LineBuffer) appendLocked(lines []string, breaks []bool) {
	if len(lines) == 0 {
		return
	}
	b.lineCount += uint64(len(lines))
	b.lines = append(b.lines, lines...)
	b.lineBreaks = append(b.lineBreaks, breaks...)
	b.trimLocked()
}

// trimLocked discards the oldest lines beyond capacity. The caller holds b.mu.
func (b *LineBuffer) trimLocked() {
	if len(b.lines) <= b.maxLines {
		return
	}
	discard := len(b.lines) - b.maxLines
	// Allow GC of discarded strings.
	for i := 0; i < discard; i++ {
		b.lines[i] = ""
	}
	b.lines = b.lines[discard:]
	b.lineBreaks = b.lineBreaks[discard:]
}

// Snapshot returns a copy of the current buffered lines. The returned slice
// is safe for the caller to use without holding any lock.
func (b *LineBuffer) Snapshot() []string {
	lines, _ := b.SnapshotWithPosition()
	return lines
}

// SnapshotWithPosition also returns the absolute position of the first line.
func (b *LineBuffer) SnapshotWithPosition() ([]string, uint64) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	out := make([]string, len(b.lines))
	copy(out, b.lines)
	return out, b.lineCount - uint64(len(b.lines))
}

// SnapshotForTyper includes the incomplete last line and records which segments
// ended with a newline, all in the same atomic snapshot.
func (b *LineBuffer) SnapshotForTyper() ([]string, []bool, string, uint64) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lines := make([]string, len(b.lines))
	copy(lines, b.lines)
	breaks := append([]bool(nil), b.lineBreaks...)
	return lines, breaks, string(b.partial), b.lineCount - uint64(len(b.lines))
}

// Len returns the current number of complete lines in the buffer.
func (b *LineBuffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.lines)
}

// Seq returns the monotonic mutation counter. It is incremented on each
// Ingest, Push and Clear call.
func (b *LineBuffer) Seq() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.seq
}

// MaxLines returns the configured capacity.
func (b *LineBuffer) MaxLines() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.maxLines
}

// SetMaxLines updates the buffer capacity. The value is clamped to
// [MinLines, MaxLines]. If the new capacity is smaller than the current line
// count, the oldest lines are discarded.
func (b *LineBuffer) SetMaxLines(n int) {
	n = ClampMaxLines(n)

	b.mu.Lock()
	defer b.mu.Unlock()

	b.maxLines = n
	b.trimLocked()
}

// ClampMaxLines enforces the valid range [MinLines, MaxLines] for buffer capacity.
func ClampMaxLines(n int) int {
	return min(max(n, MinLines), MaxLines)
}
