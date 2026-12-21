package ggrender

import (
	"image/color"
	"testing"
)

func TestRGBATruncatesLikeGG(t *testing.T) {
	got := RGBA(0.008, 0.5, 1, 0.105)
	want := color.NRGBA{R: 2, G: 127, B: 255, A: 26}
	if got != want {
		t.Fatalf("RGBA = %v, want %v", got, want)
	}
}

func TestClearReplacesContent(t *testing.T) {
	c := NewCanvas(4, 4)
	c.Clear(RGBA(1, 0, 0, 1))
	c.Clear(RGBA(0, 0, 1, 1))
	got := c.Downsample().RGBAAt(2, 2)
	if got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("pixel = %v, want opaque blue", got)
	}
}

func TestFillPolygonFillsInsideOnly(t *testing.T) {
	c := NewCanvas(10, 10)
	c.FillPolygon([]Point{{2, 2}, {8, 2}, {8, 8}, {2, 8}}, RGBA(1, 1, 1, 1))
	img := c.Downsample()
	if img.RGBAAt(5, 5).A != 255 {
		t.Fatalf("inside pixel not filled: %v", img.RGBAAt(5, 5))
	}
	if img.RGBAAt(0, 0).A != 0 {
		t.Fatalf("outside pixel filled: %v", img.RGBAAt(0, 0))
	}
}

func TestStrokeSegmentsBlendsOverlapAsOneStroke(t *testing.T) {
	col := RGBA(1, 1, 1, 0.5)
	// Two identical overlapping segments in one pass.
	one := NewCanvas(20, 20)
	one.StrokeSegments([]Segment{{Point{2, 10}, Point{18, 10}}, {Point{2, 10}, Point{18, 10}}}, 4, col)
	// A single stroke of the same segment.
	single := NewCanvas(20, 20)
	single.StrokeSegments([]Segment{{Point{2, 10}, Point{18, 10}}}, 4, col)
	a, b := one.Downsample().RGBAAt(10, 10), single.Downsample().RGBAAt(10, 10)
	if a != b {
		t.Fatalf("overlap darkened: %v vs single %v", a, b)
	}
	if a.A == 0 || a.A == 255 {
		t.Fatalf("expected translucent stroke, got %v", a)
	}
}

func TestSupersampleDownsampleKeepsCanvasSize(t *testing.T) {
	c := NewCanvas(7, 5, Supersample(2))
	c.Clear(RGBA(0, 1, 0, 1))
	img := c.Downsample()
	if b := img.Bounds(); b.Dx() != 7 || b.Dy() != 5 {
		t.Fatalf("bounds = %v, want 7x5", b)
	}
	if got := img.RGBAAt(3, 2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel = %v", got)
	}
}
