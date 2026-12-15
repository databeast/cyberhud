package region

import (
	"fmt"
	"image"
	"sort"
	"strings"
)

// Preset names a built-in way of splitting one screen into regions. A preset
// describes proportions only, so it means the same thing on every panel and in
// every orientation: "2-horizontal" is always a left pane and a right pane.
type Preset string

const (
	// PresetFull undoes any split: the screen goes back to the single region
	// it started with, under its original name, and drops out of the saved
	// layout. See [RegionManager.ResetLayout].
	PresetFull Preset = "1-full"
	// PresetTwoHorizontal splits the screen into a left and a right pane.
	PresetTwoHorizontal Preset = "2-horizontal"
	// PresetTwoVertical splits the screen into a top and a bottom pane.
	PresetTwoVertical Preset = "2-vertical"
	// PresetThreeLargeTop gives the top half to one pane and splits the bottom
	// half into a left and a right pane.
	PresetThreeLargeTop Preset = "3-largetop"
	// PresetThreeLargeBottom splits the top half into a left and a right pane
	// and gives the bottom half to one pane.
	PresetThreeLargeBottom Preset = "3-largebottom"
	// PresetThreeLargeLeft gives the left half to one pane and splits the right
	// half into a top and a bottom pane.
	PresetThreeLargeLeft Preset = "3-largeleft"
	// PresetThreeLargeRight splits the left half into a top and a bottom pane
	// and gives the right half to one pane.
	PresetThreeLargeRight Preset = "3-largeright"
	// PresetFourCross splits the screen into a 2x2 grid of quadrants.
	PresetFourCross Preset = "4-cross"
	// PresetFourColumn splits the screen into four vertical strips.
	PresetFourColumn Preset = "4-column"
)

var allPresets = []Preset{
	PresetFull,
	PresetTwoHorizontal,
	PresetTwoVertical,
	PresetThreeLargeTop,
	PresetThreeLargeBottom,
	PresetThreeLargeLeft,
	PresetThreeLargeRight,
	PresetFourCross,
	PresetFourColumn,
}

// PresetNames returns the names of all presets, in documentation order.
func PresetNames() []string {
	out := make([]string, len(allPresets))
	for i, p := range allPresets {
		out[i] = string(p)
	}
	return out
}

// ParsePreset resolves a preset name, ignoring case and surrounding space.
func ParsePreset(s string) (Preset, error) {
	name := Preset(strings.ToLower(strings.TrimSpace(s)))
	for _, p := range allPresets {
		if p == name {
			return p, nil
		}
	}
	return "", fmt.Errorf("unknown layout preset %q; available: %s", s, strings.Join(PresetNames(), ", "))
}

// Rects returns the preset's panes for a screen of the given size, in region
// index order: reading order, top to bottom and then left to right. The
// rectangles are local to the screen (origin 0,0). Every split is in halves
// (or quarters), and a pane that cannot be an exact fraction of an odd pixel
// count gives the extra pixel to the last pane of the split.
//
// Rects returns an error if the screen is too small for every pane to be at
// least one pixel wide and high.
func (p Preset) Rects(size image.Point) ([]image.Rectangle, error) {
	w, h := size.X, size.Y
	cols2 := spans(w, 2)
	rows2 := spans(h, 2)
	xMid := cols2[0]
	yMid := rows2[0]

	var rects []image.Rectangle
	switch p {
	case PresetFull:
		rects = []image.Rectangle{image.Rect(0, 0, w, h)}
	case PresetTwoHorizontal:
		rects = []image.Rectangle{
			image.Rect(0, 0, xMid, h),
			image.Rect(xMid, 0, w, h),
		}
	case PresetTwoVertical:
		rects = []image.Rectangle{
			image.Rect(0, 0, w, yMid),
			image.Rect(0, yMid, w, h),
		}
	case PresetThreeLargeTop:
		rects = []image.Rectangle{
			image.Rect(0, 0, w, yMid),
			image.Rect(0, yMid, xMid, h),
			image.Rect(xMid, yMid, w, h),
		}
	case PresetThreeLargeBottom:
		rects = []image.Rectangle{
			image.Rect(0, 0, xMid, yMid),
			image.Rect(xMid, 0, w, yMid),
			image.Rect(0, yMid, w, h),
		}
	case PresetThreeLargeLeft:
		rects = []image.Rectangle{
			image.Rect(0, 0, xMid, h),
			image.Rect(xMid, 0, w, yMid),
			image.Rect(xMid, yMid, w, h),
		}
	case PresetThreeLargeRight:
		rects = []image.Rectangle{
			image.Rect(0, 0, xMid, yMid),
			image.Rect(0, yMid, xMid, h),
			image.Rect(xMid, 0, w, h),
		}
	case PresetFourCross:
		rects = []image.Rectangle{
			image.Rect(0, 0, xMid, yMid),
			image.Rect(xMid, 0, w, yMid),
			image.Rect(0, yMid, xMid, h),
			image.Rect(xMid, yMid, w, h),
		}
	case PresetFourColumn:
		x := 0
		for _, cw := range spans(w, 4) {
			rects = append(rects, image.Rect(x, 0, x+cw, h))
			x += cw
		}
	default:
		return nil, fmt.Errorf("unknown layout preset %q", string(p))
	}

	sort.SliceStable(rects, func(i, j int) bool {
		if rects[i].Min.Y != rects[j].Min.Y {
			return rects[i].Min.Y < rects[j].Min.Y
		}
		return rects[i].Min.X < rects[j].Min.X
	})
	for _, r := range rects {
		if r.Dx() < 1 || r.Dy() < 1 {
			return nil, fmt.Errorf("layout preset %q does not fit a %dx%d screen", string(p), w, h)
		}
	}
	return rects, nil
}

// spans divides total into n consecutive lengths. Every length is total/n and
// the last one also takes the remainder.
func spans(total, n int) []int {
	out := make([]int, n)
	base := total / n
	for i := range out {
		out[i] = base
	}
	out[n-1] = total - base*(n-1)
	return out
}
