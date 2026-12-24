package source

import (
	"math"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/databeast/cyberhud/display/surface/ansitext"
)

// TyperState tracks a character cursor independently of the pager's scroll and page strategies.
type TyperState struct {
	nextLine uint64
	bytePos  int
	credit   int64
	rows     []string
	state    string // colour codes in force on the line being typed
	revision atomic.Uint64
}

func NewTyperState() *TyperState {
	return &TyperState{}
}

// Advance reveals complete UTF-8 characters from the buffer at the given rate.
func (ts *TyperState) Advance(delta time.Duration, speed int, lines []string, lineBreaks []bool, partial string, firstLine uint64, rows, columns int) {
	if rows <= 0 || columns <= 0 || speed <= 0 {
		return
	}
	if ts.nextLine < firstLine {
		ts.state = ""
		if ts.bytePos > 0 {
			ts.newRow(rows)
		}
		ts.nextLine = firstLine
		ts.bytePos = 0
	}
	if delta > 0 {
		if int64(delta) > (math.MaxInt64-ts.credit)/int64(speed) {
			ts.credit = math.MaxInt64
		} else {
			ts.credit += int64(delta) * int64(speed)
		}
	}

	for {
		offset := ts.nextLine - firstLine
		if offset > uint64(len(lines)) {
			ts.credit = 0
			break
		}
		complete := offset < uint64(len(lines))
		line := partial
		if complete {
			line = lines[int(offset)]
		}
		if ts.bytePos >= len(line) {
			if !complete {
				ts.credit = 0
				break
			}
			if lineBreaks[int(offset)] {
				// Colour ends with the line it was set on.
				ts.state = ""
				ts.newRow(rows)
			}
			ts.nextLine++
			ts.bytePos = 0
			continue
		}
		remaining := line[ts.bytePos:]
		if !complete && (!utf8.FullRuneInString(remaining) || ansitext.IsPartialSGR(remaining)) {
			ts.credit = 0
			break
		}
		// A colour code shows nothing, so it is taken whole and costs no time.
		if n := ansitext.SGRAt(remaining); n > 0 {
			if len(ts.rows) == 0 {
				ts.rows = append(ts.rows, "")
			}
			seq := remaining[:n]
			ts.rows[len(ts.rows)-1] += seq
			if ansitext.IsReset(seq) {
				ts.state = ""
			} else {
				ts.state += seq
			}
			ts.bytePos += n
			ts.revision.Add(1)
			continue
		}
		if ts.credit < int64(time.Second) {
			break
		}
		r, size := utf8.DecodeRuneInString(remaining)
		if len(ts.rows) == 0 {
			ts.rows = append(ts.rows, "")
		}
		if ansitext.Len(ts.rows[len(ts.rows)-1]) >= columns {
			ts.newRow(rows)
		}
		ts.rows[len(ts.rows)-1] += string(r)
		ts.bytePos += size
		ts.credit -= int64(time.Second)
		ts.revision.Add(1)
	}
}

func (ts *TyperState) newRow(limit int) {
	if len(ts.rows) == 0 {
		ts.rows = append(ts.rows, "")
	}
	// A row that wraps from a coloured run starts in that colour.
	ts.rows = append(ts.rows, ts.state)
	if len(ts.rows) > limit {
		ts.rows = append([]string(nil), ts.rows[len(ts.rows)-limit:]...)
	}
	ts.revision.Add(1)
}

func (ts *TyperState) Frame(rows int) []string {
	if rows <= 0 || len(ts.rows) == 0 {
		return nil
	}
	start := len(ts.rows) - rows
	if start < 0 {
		start = 0
	}
	return append([]string(nil), ts.rows[start:]...)
}

func (ts *TyperState) Revision() uint64 {
	return ts.revision.Load()
}
