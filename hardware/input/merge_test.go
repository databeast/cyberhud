package input

import (
	"testing"
	"time"
)

func TestMergeForwardsEverySourceAndClosesWhenAllClose(t *testing.T) {
	a, b := make(chan Edge, 2), make(chan Edge, 2)
	a <- Edge{Input: "A", Down: true}
	b <- Edge{Input: "B", Down: true}
	close(a)
	out := Merge(make(chan struct{}), a, nil, b)
	seen := map[ID]bool{}
	for range 2 {
		select {
		case e := <-out:
			seen[e.Input] = true
		case <-time.After(2 * time.Second):
			t.Fatal("merge stalled")
		}
	}
	if !seen["A"] || !seen["B"] {
		t.Fatalf("saw %v, want both sources", seen)
	}
	close(b)
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("unexpected edge")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("merge did not close after every source closed")
	}
}

func TestMergeStopsOnDone(t *testing.T) {
	src := make(chan Edge)
	done := make(chan struct{})
	out := Merge(done, src)
	close(done)
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("unexpected edge")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("merge did not stop on done")
	}
}
