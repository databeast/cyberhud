package stemma_test

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/style"
)

// testIcon returns an 8x8 image for the status icons.
func testIcon(name string) (*image.RGBA, bool) {
	switch name {
	case "check", "error":
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), true
	default:
		return nil, false
	}
}

// texts is each of the view's rows' text.
func texts(vd style.ViewData) []string {
	out := make([]string, len(vd.Text.Rows))
	for i, r := range vd.Text.Rows {
		out[i] = r.Text
	}
	return out
}

// colors is each row's color, or nil when no row has one.
func colors(vd style.ViewData) []color.Color {
	var out []color.Color
	colored := false
	for _, r := range vd.Text.Rows {
		out = append(out, r.Color)
		colored = colored || r.Color != nil
	}
	if !colored {
		return nil
	}
	return out
}

// heights is each row's height.
func heights(vd style.ViewData) []int {
	out := make([]int, len(vd.Text.Rows))
	for i, r := range vd.Text.Rows {
		out[i] = r.Height
	}
	return out
}

// command runs the stemma console command with args.
func command(args ...string) string {
	cmd, ok := catalog.Command("stemma")
	if !ok {
		return "ERR stemma command not registered"
	}
	return cmd.Run(args, catalog.CommandContext{})
}
