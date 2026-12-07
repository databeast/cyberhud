package greeble

import (
	"image"
	"image/color"
	"testing"
)

var white = color.RGBA{255, 255, 255, 255}

func TestPipsStatesAreDistinguishableWithoutColor(t *testing.T) {
	states := []PipState{PipFilled, PipActive, PipEmpty, PipFailed}
	cfg := PipsConfig{Bounds: image.Rect(0, 0, 60, 12), States: states, Size: 9, Color: white, ActiveLit: true}
	img := Pips(cfg).Image.(*image.RGBA)
	gap := pipGap(9)
	start := (60 - (4*9 + 3*gap)) / 2
	center := func(i int) (int, int) { return start + i*(9+gap) + 4, (12-9)/2 + 4 }

	if x, y := center(0); !lit(img, x, y) {
		t.Error("filled pip must be solid")
	}
	if x, y := center(2); lit(img, x, y) || !lit(img, start+2*(9+gap), (12-9)/2) {
		t.Error("empty pip must be hollow with an outline")
	}
	// The failed pip's center sits on the cut-out cross.
	if x, y := center(3); lit(img, x, y) {
		t.Error("failed pip must have a cross cut out, so it reads without color")
	}

	cfg.ActiveLit = false
	img = Pips(cfg).Image.(*image.RGBA)
	if x, y := center(1); lit(img, x, y) {
		t.Error("unlit active pip must be hollow")
	}
}

func TestPipsAutoSizeFitsAndCenters(t *testing.T) {
	cfg := PipsConfig{Bounds: image.Rect(0, 0, 13, 9), States: make([]PipState, 5), Color: white}
	for i := range cfg.States {
		cfg.States[i] = PipFilled
	}
	img := Pips(cfg).Image.(*image.RGBA)
	if n := countLit(img); n == 0 {
		t.Fatal("tiny panel drew no pips")
	}
	if size := fitPipSize(13, 9, 5, 0); 5*size+4*pipGap(size) > 13 {
		t.Fatalf("auto size %d overflows 13px", size)
	}
	if fitPipSize(100, 40, 5, 6) != 6 {
		t.Fatal("MaxSize must cap the automatic size")
	}
}

func TestPipsVertical(t *testing.T) {
	cfg := PipsConfig{Bounds: image.Rect(0, 0, 8, 60), States: []PipState{PipFilled, PipFilled}, Vertical: true, Size: 6, Color: white}
	img := Pips(cfg).Image.(*image.RGBA)
	top, bottom := false, false
	for y := 0; y < 30; y++ {
		top = top || lit(img, 4, y)
	}
	for y := 30; y < 60; y++ {
		bottom = bottom || lit(img, 4, y)
	}
	if !top || !bottom {
		t.Fatal("vertical pips must stack top to bottom around the center")
	}
	if Pips(PipsConfig{Bounds: image.Rect(0, 0, 10, 10)}) != nil {
		t.Fatal("no states must give nil")
	}
}
