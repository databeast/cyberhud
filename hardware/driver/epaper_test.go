package driver

import "testing"

func TestClassifyTriColor(t *testing.T) {
	const full = 0xFFFF
	tests := []struct {
		name    string
		r, g, b uint32
		want    Ink
	}{
		{"black background is paper", 0, 0, 0, InkPaper},
		{"dim gray is paper", 0x1000, 0x1000, 0x1000, InkPaper},
		{"white content is black ink", full, full, full, InkBlack},
		{"mid gray content is black ink", 0x8000, 0x8000, 0x8000, InkBlack},
		{"green content is black ink", 0, full, 0, InkBlack},
		{"cyan content is black ink", 0, full, full, InkBlack},
		{"pure blue is paper (luminance below threshold)", 0, 0, full, InkPaper},
		{"light blue content is black ink", 0x4000, 0x8000, full, InkBlack},
		{"pure red is red ink", full, 0, 0, InkRed},
		{"dim red is red ink", 0x7000, 0, 0, InkRed},
		{"too-dark red is paper", 0x2000, 0, 0, InkPaper},
		{"orange is red ink", full, 0x8000, 0, InkRed},
		{"amber is red ink", full, 0xBF00, 0, InkRed},
		{"yellow is red ink", full, full, 0, InkRed},
		{"magenta is black ink", full, 0, full, InkBlack},
		{"pink is black ink", full, 0x8000, 0x8000, InkBlack},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyTriColor(tc.r, tc.g, tc.b); got != tc.want {
				t.Fatalf("ClassifyTriColor(%#x,%#x,%#x) = %d, want %d", tc.r, tc.g, tc.b, got, tc.want)
			}
		})
	}
}
