package source

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/feedkit"
)

func advanceTyper(ts *TyperState, b *feedkit.LineBuffer, elapsed time.Duration, speed, rows, columns int) {
	lines, breaks, partial, first := b.SnapshotForTyper()
	ts.Advance(elapsed, speed, lines, breaks, partial, first, rows, columns)
}

func wantTyperFrame(t *testing.T, ts *TyperState, rows int, want ...string) {
	t.Helper()
	if got := ts.Frame(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("frame = %q, want %q", got, want)
	}
}

func TestTyperRatePartialAndUTF8(t *testing.T) {
	b := feedkit.NewLineBuffer(5)
	ts := NewTyperState()
	b.Ingest([]byte{'A', 0xe2, 0x82})
	for n := 0; n < 9; n++ {
		advanceTyper(ts, b, 100*time.Millisecond, 1, 3, 10)
	}
	wantTyperFrame(t, ts, 3)
	advanceTyper(ts, b, 100*time.Millisecond, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "A")
	advanceTyper(ts, b, 10*time.Second, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "A")
	b.Ingest([]byte{0xac, 'B'})
	advanceTyper(ts, b, 500*time.Millisecond, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "A")
	advanceTyper(ts, b, 500*time.Millisecond, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "A€")
	advanceTyper(ts, b, time.Second, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "A€B")
}

func TestTyperWrapsAndScrolls(t *testing.T) {
	b := feedkit.NewLineBuffer(5)
	ts := NewTyperState()
	b.Ingest([]byte("abcd\nef"))
	advanceTyper(ts, b, 4*time.Second, 1, 2, 3)
	wantTyperFrame(t, ts, 2, "d", "")
	advanceTyper(ts, b, 2*time.Second, 1, 2, 3)
	wantTyperFrame(t, ts, 2, "d", "ef")
	b.Ingest([]byte("\nnext"))
	advanceTyper(ts, b, 4*time.Second, 1, 2, 3)
	wantTyperFrame(t, ts, 2, "nex", "t")
}

func TestTyperResumesAfterEviction(t *testing.T) {
	b := feedkit.NewLineBuffer(2)
	ts := NewTyperState()
	b.Ingest([]byte("abc\n"))
	advanceTyper(ts, b, time.Second, 1, 4, 20)
	wantTyperFrame(t, ts, 4, "a")
	b.Ingest([]byte("two\nthree\nfour"))
	advanceTyper(ts, b, 12*time.Second, 1, 4, 20)
	wantTyperFrame(t, ts, 4, "a", "two", "three", "four")
}

func TestTyperLineCompletionDoesNotRepeatPartial(t *testing.T) {
	b := feedkit.NewLineBuffer(2)
	ts := NewTyperState()
	b.Ingest([]byte("abc"))
	advanceTyper(ts, b, 3*time.Second, 1, 3, 10)
	b.Ingest([]byte("\nxy"))
	advanceTyper(ts, b, 2*time.Second, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "abc", "xy")
}

func TestTyperKeepsColorCodesWholeAndCarriesThemAcrossWraps(t *testing.T) {
	b := feedkit.NewLineBuffer(5)
	ts := NewTyperState()
	b.Ingest([]byte("\x1b[31mabcd\x1b[0mef\ngh\n"))
	// Codes cost no time and add no columns: four characters fill the row of 3
	// and wrap, and the wrapped row reopens in red.
	advanceTyper(ts, b, 4*time.Second, 1, 3, 3)
	wantTyperFrame(t, ts, 3, "\x1b[31mabc", "\x1b[31md\x1b[0m")
	advanceTyper(ts, b, 10*time.Second, 1, 3, 3)
	wantTyperFrame(t, ts, 3, "\x1b[31md\x1b[0mef", "gh", "")
}

func TestTyperWaitsForHalfReceivedColorCode(t *testing.T) {
	b := feedkit.NewLineBuffer(5)
	ts := NewTyperState()
	b.Ingest([]byte("a\x1b[3"))
	advanceTyper(ts, b, 5*time.Second, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "a")
	b.Ingest([]byte("1mb"))
	advanceTyper(ts, b, 5*time.Second, 1, 3, 10)
	wantTyperFrame(t, ts, 3, "a\x1b[31mb")
}

func TestTruncateColsKeepsColorCodesAndCountsShownCharacters(t *testing.T) {
	const line = "\x1b[32mab\x1b[0mcdef"
	if got, want := truncateCols(line, 3), "\x1b[32mab\x1b[0mc"; got != want {
		t.Errorf("truncateCols = %q, want %q", got, want)
	}
	if got := truncateCols(line, 10); got != line {
		t.Errorf("truncateCols = %q, want unchanged", got)
	}
}

func TestTyperHandlesLongLineAndUTF8AtBufferBoundary(t *testing.T) {
	b := feedkit.NewLineBuffer(3)
	ts := NewTyperState()
	text := strings.Repeat("x", feedkit.MaxLineBytes-1) + "€z"
	b.Ingest([]byte(text))
	advanceTyper(ts, b, 5*time.Second, 1000, 3, 5000)
	wantTyperFrame(t, ts, 3, text)
	b.Ingest([]byte("\nnext"))
	advanceTyper(ts, b, time.Second, 1000, 3, 5000)
	wantTyperFrame(t, ts, 3, text, "next")
}
