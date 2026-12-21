package styles

import (
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/modes/serial/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// view is a serial view of snap with settings s.
func view(snap source.Snapshot, s source.Settings) source.View {
	return source.View{Snapshot: snap, Settings: s}
}

func TestMatrixStylesRenderWithinPanel(t *testing.T) {
	tests := []struct {
		style def
		w, h  int
		cap   style.Capability
	}{
		{ColorFast13x9Style, 13, 9, style.ColorFast},
		{GrayscaleFast15x7Style, 15, 7, style.GrayscaleFast},
		{GrayscaleFast16x8Style, 16, 8, style.GrayscaleFast},
	}
	for _, tt := range tests {
		t.Run(tt.style.ID().Name(), func(t *testing.T) {
			hints := textlayout.TextHints{PixelWidth: tt.w, PixelHeight: tt.h, Capability: tt.cap}
			if got := tt.style.Supports(hints); got == style.Unsupported {
				t.Fatal("style does not support its panel")
			}
			snap := source.Snapshot{Lines: []string{"old", "\x1b[31mABC\x1b[0m"}}
			vd := tt.style.Build(view(snap, source.Settings{}), style.NewStyleContext(hints, style.NoDecor()))
			if len(vd.Sprites) != 1 || vd.Sprites[0].Label != "serial character" {
				t.Fatalf("expected a character sprite, got %#v", vd.Sprites)
			}
			sprite := vd.Sprites[0]
			bounds := sprite.Image.Bounds().Add(sprite.Place.Rect.Min)
			if bounds.Min.X < 0 || bounds.Min.Y < 0 || bounds.Max.X > tt.w || bounds.Max.Y > tt.h {
				t.Fatalf("glyph bounds %v exceed %dx%d panel", bounds, tt.w, tt.h)
			}
			visible := 0
			b := sprite.Image.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if sprite.Image.RGBAAt(x, y).A != 0 {
						visible++
					}
				}
			}
			if visible == 0 {
				t.Fatal("character sprite is empty")
			}
		})
	}
}

func TestLastMatrixCharacter(t *testing.T) {
	tests := []struct {
		lines []string
		want  rune
		ok    bool
	}{
		{nil, 0, false},
		{[]string{"hello", "  "}, 'o', true},
		{[]string{"\x1b[31mAB\x1b[0m"}, 'B', true},
		{[]string{"hello\t"}, 'o', true},
		{[]string{"snowman \u2603"}, '?', true},
	}
	for _, tt := range tests {
		got, ok := lastMatrixCharacter(tt.lines)
		if got != tt.want || ok != tt.ok {
			t.Errorf("lastMatrixCharacter(%q) = %q, %t; want %q, %t", tt.lines, got, ok, tt.want, tt.ok)
		}
	}
}

func TestMatrixStatusAndRawMode(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 13, PixelHeight: 9, Capability: style.ColorFast}
	ctx := style.NewStyleContext(hints, style.NoDecor())
	for _, tt := range []struct {
		snap source.Snapshot
		want color.RGBA
	}{
		{source.Snapshot{Connected: true}, colorSerialOK},
		{source.Snapshot{}, colorSerialWarn},
		{source.Snapshot{LastError: "failed"}, colorSerialErr},
	} {
		vd := ColorFast13x9Style.Build(view(tt.snap, source.Settings{}), ctx)
		if len(vd.Sprites) != 1 {
			t.Fatalf("expected status sprite, got %#v", vd.Sprites)
		}
		if got := vd.Sprites[0].Image.RGBAAt(0, 0); got != tt.want {
			t.Errorf("status color = %v, want %v", got, tt.want)
		}
	}
	vd := ColorFast13x9Style.Build(view(source.Snapshot{}, source.Settings{Raw: true}), ctx)
	if len(vd.Sprites) != 0 {
		t.Errorf("raw mode should hide status, got %#v", vd.Sprites)
	}
}
