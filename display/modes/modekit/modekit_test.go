package modekit_test

import (
	"reflect"
	"testing"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"pgregory.net/rapid"
)

func TestAllEmptyItems(t *testing.T) {
	cases := []struct {
		items []string
		want  bool
	}{
		{nil, true},
		{[]string{}, true},
		{[]string{""}, true},
		{[]string{"", "", ""}, true},
		{[]string{" "}, false}, // whitespace is content
		{[]string{"", "x"}, false},
		{[]string{"x", ""}, false},
	}
	for _, tc := range cases {
		if got := modekit.AllEmptyItems(tc.items); got != tc.want {
			t.Errorf("AllEmptyItems(%q) = %v, want %v", tc.items, got, tc.want)
		}
	}
}

func TestGuardEmptyItems(t *testing.T) {
	vd := style.ViewData{}
	modekit.GuardEmptyItems(&vd)
	if !reflect.DeepEqual(vd.Text.Rows, []style.Row{{}}) {
		t.Errorf("no rows -> %v, want a single empty row", vd.Text.Rows)
	}

	vd = style.PlainText("a", "b")
	want := vd.Text.Rows
	modekit.GuardEmptyItems(&vd)
	if !reflect.DeepEqual(vd.Text.Rows, want) {
		t.Errorf("non-empty rows were changed to %v", vd.Text.Rows)
	}
}

func TestBlankText(t *testing.T) {
	if !modekit.BlankText(style.ViewData{}) {
		t.Error("a view with no rows is blank")
	}
	if !modekit.BlankText(style.PlainText("", "")) {
		t.Error("a view of empty rows is blank")
	}
	if modekit.BlankText(style.PlainText("", "x")) {
		t.Error("a view with a row of text is not blank")
	}
}

func TestMaxItemLenCountsBytes(t *testing.T) {
	if got := modekit.MaxItemLen(nil); got != 0 {
		t.Errorf("nil = %d", got)
	}
	if got := modekit.MaxItemLen([]string{"ab", "abcd", "abc"}); got != 4 {
		t.Errorf("= %d, want 4", got)
	}
	if got := modekit.MaxItemLen([]string{"", ""}); got != 0 {
		t.Errorf("empty strings = %d", got)
	}
	if got := modekit.MaxItemLen([]string{"\u00e9"}); got != 2 {
		t.Errorf("a two-byte rune = %d, documented as a byte length of 2", got)
	}
}

func TestClampListCases(t *testing.T) {
	cases := []struct {
		name                        string
		cursor, top, visible, count int
		wantCursor, wantTop         int
	}{
		{"empty list", 5, 3, 4, 0, 0, 0},
		{"negative count", 5, 3, 4, -2, 0, 0},
		{"negative cursor", -3, 0, 4, 10, 0, 0},
		{"cursor past end", 99, 0, 4, 10, 9, 6},
		{"cursor above window scrolls up", 2, 5, 4, 10, 2, 2},
		{"cursor below window scrolls down", 8, 0, 4, 10, 8, 5},
		{"cursor on last visible row", 3, 0, 4, 10, 3, 0},
		{"cursor one past last visible row", 4, 0, 4, 10, 4, 1},
		{"unbounded window keeps top", 8, 2, 0, 10, 8, 2},
		{"negative window keeps top", 8, 2, -1, 10, 8, 2},
		{"negative top corrected", 1, -4, 4, 10, 1, 0},
		{"single item", 7, 7, 3, 1, 0, 0},
	}
	for _, tc := range cases {
		c, top := modekit.ClampList(tc.cursor, tc.top, tc.visible, tc.count)
		if c != tc.wantCursor || top != tc.wantTop {
			t.Errorf("%s: ClampList(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
				tc.name, tc.cursor, tc.top, tc.visible, tc.count, c, top, tc.wantCursor, tc.wantTop)
		}
	}
}

func TestClampListInvariants(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		cursor := rapid.IntRange(-50, 150).Draw(rt, "cursor")
		top := rapid.IntRange(-50, 150).Draw(rt, "top")
		visible := rapid.IntRange(-3, 20).Draw(rt, "visible")
		count := rapid.IntRange(-3, 120).Draw(rt, "count")

		c, tp := modekit.ClampList(cursor, top, visible, count)

		if count <= 0 {
			if c != 0 || tp != 0 {
				rt.Fatalf("empty list gave (%d,%d)", c, tp)
			}
			return
		}
		if c < 0 || c >= count {
			rt.Fatalf("cursor %d outside [0,%d)", c, count)
		}
		if tp < 0 || tp > c {
			rt.Fatalf("top %d not within [0,cursor=%d]", tp, c)
		}
		if visible > 0 && c >= tp+visible {
			rt.Fatalf("cursor %d falls outside the window [%d,%d)", c, tp, tp+visible)
		}
		// Idempotent: clamping a clamped pair changes nothing.
		c2, t2 := modekit.ClampList(c, tp, visible, count)
		if c2 != c || t2 != tp {
			rt.Fatalf("not idempotent: (%d,%d) -> (%d,%d)", c, tp, c2, t2)
		}
	})
}
