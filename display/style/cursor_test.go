package style_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
)

// The zero value must mean "no selection": a view that never sets Cursor is a
// block, not a list with row 0 highlighted.
func TestCursor_ZeroValueIsNoSelection(t *testing.T) {
	var v style.ViewData
	if v.Cursor.Active() {
		t.Fatal("zero Cursor reports Active")
	}
	if got := v.Cursor.Row(); got != -1 {
		t.Fatalf("zero Cursor Row() = %d, want -1", got)
	}
	v.Items = []string{"a", "b"}
	if v.IsNavigable() {
		t.Fatal("ViewData with Items and unset Cursor/TopRow is navigable")
	}
}

func TestCursorAt(t *testing.T) {
	for _, row := range []int{0, 1, 7} {
		c := style.CursorAt(row)
		if !c.Active() || c.Row() != row {
			t.Fatalf("CursorAt(%d): Active=%v Row=%d", row, c.Active(), c.Row())
		}
		if !(style.ViewData{Cursor: c}).IsNavigable() {
			t.Fatalf("CursorAt(%d) view is not navigable", row)
		}
	}
	if c := style.CursorAt(-1); c.Active() || c.Row() != -1 {
		t.Fatalf("CursorAt(-1): Active=%v Row=%d, want no selection", c.Active(), c.Row())
	}
}

func TestViewDataIsNavigableFromEitherCursorOrScroll(t *testing.T) {
	if (style.ViewData{TopRow: 1}).IsNavigable() != true {
		t.Error("a scrolled view is a list")
	}
	if (style.ViewData{TopRow: 0}).IsNavigable() {
		t.Error("TopRow 0 alone must not make a list")
	}
	if (style.ViewData{TopRow: -1}).IsNavigable() {
		t.Error("a negative TopRow must not make a list")
	}
}
