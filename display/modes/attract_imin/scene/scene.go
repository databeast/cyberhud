package scene

import (
	"image"
	"strings"

	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// ImIn is the movie montage: a wall of editor windows all typing at once,
// focus jumping between them, until everything stops and one line is left
// on screen.
var Scene = kit.Scene{
	ID: "imin",
	Palette: kit.Palette{
		BG: kit.RGB(0x07080C), Dim: kit.RGB(0x2A2F3A), Mid: kit.RGB(0x8CE06A), Hi: kit.RGB(0xF4FFEA),
		Accent: kit.RGB(0xFFC247), Warn: kit.RGB(0xFF5577),
		Glow: kit.RGBA(0x70E050, 0x90), GhostL: kit.RGB(0xFF5577), GhostR: kit.RGB(0xFFC247),
	},
	Poster: 0.7,
	Draw:   drawImIn,
}

var codeTokens = []string{
	"int", "0x7F", "for", "if(root)", "exec(", "sudo", "sock", "0xDEAD", "while(1)", "mov", "xor", "eax,", "ebx",
	"-->", "&&", "||", "ptr", "buf[0]", "fork();", "chmod", "+x", "key", "hash", "ssh", "ret;", "NULL", "cmp", "jmp",
	"0xFF", "/dev/mem", "kill -9", "token", "pkt", "recv(", "send(", "}", "{", "=>", "0b1011", "cat", "grep", "curl",
}

var paneNames = []string{"exploit.c", "shadow.db", "kernel.asm", "net.py", "vault.rs", "payload.sh"}

// codeLine is line n of pane i: a few tokens, indented, never longer than cols.
func codeLine(c *kit.Canvas, pane, n, cols int) string {
	var b strings.Builder
	b.WriteString(strings.Repeat("  ", c.Pick(3, uint32(pane*977+n), 201)))
	for k, words := 0, 2+c.Pick(4, uint32(pane*977+n), 202); k < words; k++ {
		b.WriteString(codeTokens[c.Pick(len(codeTokens), uint32(pane*977+n), uint32(210+k))])
		b.WriteByte(' ')
	}
	s := strings.TrimRight(b.String(), " ")
	if len(s) > cols {
		s = s[:cols]
	}
	return s
}

func drawImIn(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	cols, rows := 2, 2
	if c.W*10 >= c.H*13 {
		cols = 3
	}
	if c.H*10 >= c.W*13 {
		rows = 3
	}
	gap := max(2, c.U*2)
	pw, ph := (c.W-gap*(cols+1))/cols, (c.H-gap*(rows+1))/rows

	// Everything freezes when the line lands.
	tt := c.T
	if c.P > 0.8 {
		tt = c.T * 0.8 / c.P
	}
	active := int(tt/0.9) % (cols * rows)

	small := c.Small()
	t := kit.TypeAtMost(max(8, ph/7))
	for i := 0; i < cols*rows; i++ {
		r := image.Rect(gap+(i%cols)*(pw+gap), gap+(i/cols)*(ph+gap), gap+(i%cols)*(pw+gap)+pw, gap+(i/cols)*(ph+gap)+ph)
		kit.Fill(c.Back, r, c.Mix(pal.BG, pal.Dim, 0.28))
		edge := pal.Dim
		dst := c.Back
		if i == active && c.P <= 0.8 {
			edge, dst = pal.Accent, c.Fore
		}
		kit.Box(dst, r, th, edge)
		ink := c.Mix(pal.Mid, pal.Accent, float64(i%3)*0.35)

		if small {
			// Greeked lines: a bar for each line typed so far.
			rowH := max(2, c.U*2+1)
			n := int(tt * (30 + float64(i)*9) / 14)
			for k := 0; k < (ph-rowH)/rowH; k++ {
				ln := n - (ph-rowH)/rowH + k + 1
				if ln < 0 {
					continue
				}
				w := (pw - 4) * (3 + c.Pick(8, uint32(i*977+ln), 203)) / 11
				kit.Fill(c.Fore, image.Rect(r.Min.X+2, r.Min.Y+2+k*rowH, r.Min.X+2+w, r.Min.Y+2+k*rowH+1), ink)
			}
			continue
		}

		// Title bar.
		bar := t.H() + max(2, c.U*2)
		kit.Fill(c.Back, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+bar), pal.Dim)
		kit.Text(c.Fore, t, paneNames[i%len(paneNames)], r.Min.X+c.U*2, r.Min.Y+(bar-t.H())/2, pal.Hi)

		// The pane's code, typed at its own speed and scrolling as it fills.
		textCols := max(1, (pw-c.U*4)/t.Adv())
		rowH := t.H() + max(1, t.H()/5)
		visible := max(1, (ph-bar-c.U*2)/rowH)
		typed := int(tt * (38 + float64(i)*11))
		var lines []string
		for n := 0; typed > 0 && n < 10000; n++ {
			ln := codeLine(c, i, n, textCols)
			if typed < len(ln)+1 {
				ln = ln[:typed]
				lines = append(lines, ln)
				break
			}
			typed -= len(ln) + 1
			lines = append(lines, ln)
		}
		if len(lines) > visible {
			lines = lines[len(lines)-visible:]
		}
		for k, ln := range lines {
			y := r.Min.Y + bar + c.U + k*rowH
			w := kit.Text(c.Fore, t, ln, r.Min.X+c.U*2, y, ink)
			if k == len(lines)-1 && kit.Blink(tt, 0.4) {
				kit.Fill(c.Fore, image.Rect(r.Min.X+c.U*2+w+1, y, r.Min.X+c.U*2+w+1+t.GlyphW(), y+t.H()), pal.Hi)
			}
		}
	}

	if c.P <= 0.8 {
		return
	}
	// The line that ends the montage.
	in := kit.Span(c.P, 0.8, 0.84)
	big := kit.TypeForCols(7, c.W*70/100, max(8, c.H*34/100))
	plate := image.Rect(c.W/2-big.Width(7)/2-gap*3, c.H/2-big.H()/2-gap*2, c.W/2+big.Width(7)/2+gap*3, c.H/2+big.H()/2+gap*2)
	if small {
		plate = image.Rect(c.W/4, c.H/3, c.W*3/4, c.H*2/3)
	}
	kit.Clear(c.Fore, plate)
	kit.Fill(c.Back, plate, pal.BG)
	kit.Box(c.Fore, plate, th, pal.Accent)
	if !small {
		kit.TextC(c.Fore, big, "I'M IN.", c.W/2, c.H/2-big.H()/2, pal.Hi)
	}
	if k := 1 - in; k > 0 && !c.Mono {
		kit.Fill(c.Fore, c.Fore.Rect, c.Tint(pal.Hi, 0.4*k))
	}
}
