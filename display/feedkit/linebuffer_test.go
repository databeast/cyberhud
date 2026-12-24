package feedkit

import (
	"reflect"
	"strings"
	"testing"
)

func TestPushAppendsWholeLines(t *testing.T) {
	b := NewLineBuffer(5)
	b.Push("a")
	b.Push("b\nc") // pushed whole, never split
	if got, want := b.Snapshot(), []string{"a", "b\nc"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}
	if b.Len() != 2 {
		t.Fatalf("Len = %d, want 2", b.Len())
	}
}

func TestPushDropsOldestBeyondCapacity(t *testing.T) {
	b := NewLineBuffer(2)
	for _, s := range []string{"1", "2", "3"} {
		b.Push(s)
	}
	got, first := b.SnapshotWithPosition()
	if want := []string{"2", "3"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}
	if first != 1 {
		t.Fatalf("first position = %d, want 1", first)
	}
}

func TestClearEmptiesBufferAndKeepsPositionsCounting(t *testing.T) {
	b := NewLineBuffer(5)
	b.Push("a")
	b.Ingest([]byte("partial"))
	seq := b.Seq()

	b.Clear()

	if b.Len() != 0 || len(b.Snapshot()) != 0 {
		t.Fatalf("after Clear: Len = %d, Snapshot = %q", b.Len(), b.Snapshot())
	}
	if b.Seq() == seq {
		t.Fatal("Clear did not advance Seq")
	}
	if _, _, partial, _ := b.SnapshotForTyper(); partial != "" {
		t.Fatalf("partial after Clear = %q, want empty", partial)
	}

	b.Push("b")
	if _, first := b.SnapshotWithPosition(); first != 1 {
		t.Fatalf("first position after Clear = %d, want 1 (positions keep counting)", first)
	}
}

func TestIngestSplitsOnNewlinesAndKeepsPartial(t *testing.T) {
	b := NewLineBuffer(10)
	b.Ingest([]byte("one\ntwo\nthr"))
	if got, want := b.Snapshot(), []string{"one", "two"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}
	if _, _, partial, _ := b.SnapshotForTyper(); partial != "thr" {
		t.Fatalf("partial = %q, want %q", partial, "thr")
	}

	b.Ingest([]byte("ee\n"))
	if got, want := b.Snapshot(), []string{"one", "two", "three"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}
}

func TestIngestSplitsOverlongRunAtRuneBoundary(t *testing.T) {
	b := NewLineBuffer(10)
	// A euro sign (3 bytes) straddles the MaxLineBytes boundary.
	b.Ingest([]byte(strings.Repeat("x", MaxLineBytes-1) + "€z"))

	lines, breaks, partial, _ := b.SnapshotForTyper()
	if len(lines) != 1 || breaks[0] {
		t.Fatalf("lines = %d, breaks = %v, want one synthetic segment", len(lines), breaks)
	}
	if len(lines[0]) != MaxLineBytes-1 {
		t.Fatalf("segment length = %d, want %d (cut before the multi-byte rune)", len(lines[0]), MaxLineBytes-1)
	}
	if partial != "€z" {
		t.Fatalf("partial = %q, want %q", partial, "€z")
	}
}

func TestSetMaxLinesClampsAndTrims(t *testing.T) {
	b := NewLineBuffer(10)
	for _, s := range []string{"1", "2", "3", "4"} {
		b.Push(s)
	}

	b.SetMaxLines(2)
	if got, want := b.Snapshot(), []string{"3", "4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}

	b.SetMaxLines(0)
	if b.MaxLines() != MinLines {
		t.Fatalf("MaxLines = %d, want %d", b.MaxLines(), MinLines)
	}
	b.SetMaxLines(MaxLines + 1)
	if b.MaxLines() != MaxLines {
		t.Fatalf("MaxLines = %d, want %d", b.MaxLines(), MaxLines)
	}
}

func TestNewLineBufferClampsCapacity(t *testing.T) {
	if got := NewLineBuffer(-5).MaxLines(); got != MinLines {
		t.Fatalf("MaxLines = %d, want %d", got, MinLines)
	}
	if got := NewLineBuffer(5000).MaxLines(); got != MaxLines {
		t.Fatalf("MaxLines = %d, want %d", got, MaxLines)
	}
}

func TestSeqAdvancesOnEveryMutation(t *testing.T) {
	b := NewLineBuffer(3)
	last := b.Seq()
	for name, mutate := range map[string]func(){
		"Push":   func() { b.Push("a") },
		"Ingest": func() { b.Ingest([]byte("b\n")) },
		"Clear":  func() { b.Clear() },
	} {
		mutate()
		if b.Seq() <= last {
			t.Fatalf("%s did not advance Seq", name)
		}
		last = b.Seq()
	}
}
