package scene

import (
	"fmt"
	"image"
	"image/color"
	"sort"

	kit "github.com/databeast/cyberhud/display/attractkit"
)

// Scene is the defragmenter scene: a grid of disk blocks, scattered and
// fragmented at first. Blocks hop one at a time from the back of the disk into
// gaps at the front, all over the grid, the read and write cells flashing, until
// the files are packed and every block reads optimized.
var Scene = kit.Scene{
	ID: "defrag",
	Palette: kit.Palette{
		BG: kit.RGB(0x05070F), Dim: kit.RGB(0x1B2540), Mid: kit.RGB(0x4F7BFF), Hi: kit.RGB(0xE8EEFF),
		Accent: kit.RGB(0x37D67A), Warn: kit.RGB(0xFF4D3A),
		Glow: kit.RGBA(0x4F7BFF, 0x90), GhostL: kit.RGB(0xFF4D3A), GhostR: kit.RGB(0xA8C0FF),
	},
	Poster: 0.5,
	Draw:   drawDefrag,
}

// The run's timeline, as fractions: the disk is analysed, defragmented, then
// held complete.
const (
	startAt = 0.06
	doneAt  = 0.92
	// settleFrom and settleSpan are when in-place blocks are verified and turn
	// optimized, each at a random moment in that stretch of the pass.
	settleFrom = 0.35
	settleSpan = 0.6
)

// block is what one disk block holds.
type block int

const (
	free    block = iota
	used          // in place, not yet verified
	fragged       // a piece of a fragmented file
	packed        // optimized
)

// initial is what block i holds before the run: files in short runs, some of
// them fragmented.
func initial(c *kit.Canvas, i int) block {
	in := c.Rnd(uint32(i/5), 1) < 0.62
	if c.Rnd(uint32(i), 2) < 0.12 {
		in = !in
	}
	switch {
	case !in:
		return free
	case c.Rnd(uint32(i/3), 3) < 0.4:
		return fragged
	}
	return used
}

func drawDefrag(c *kit.Canvas) {
	pal := c.Pal
	th := max(1, c.U)
	prog := kit.Span(c.P, startAt, doneAt)
	freeCol := c.Mix(pal.BG, pal.Dim, 0.6)

	margin := max(th*2, c.W/25)
	left, right := th, c.W-th
	top, bot := th*2, c.H-th*2
	text := !c.Small()

	var t kit.Type
	var hy, legendY, legendW int
	legend := false
	type entry struct {
		label string
		col   color.RGBA
	}
	entries := []entry{{"DATA", pal.Mid}, {"FRAG", pal.Warn}, {"OPT", pal.Accent}, {"FREE", freeCol}}
	var sw int
	if text {
		t = c.Type(8)
		left, right = margin, c.W-margin
		hy = max(th*2, c.H/25)
		top = hy + t.H() + th*3
		legendY = c.H - t.H() - c.H/40
		bot = c.H - th*2 - c.H/40
		// The legend needs colors to tell apart, and room to sit in a row.
		sw = max(th*3, t.H()/2)
		for _, e := range entries {
			legendW += sw + th*2 + t.Width(len(e.label)) + t.Adv()*2
		}
		legendW -= t.Adv() * 2
		if !c.Mono && legendW <= right-left {
			legend = true
			bot = legendY - th*3
		}
	}

	pitch := max(2, th*4)
	if !text {
		pitch = max(2, min(c.W, c.H)/8)
	}
	cols, rows := (right-left)/pitch, (bot-top)/pitch
	if cols < 1 || rows < 1 {
		return
	}
	n := cols * rows
	x0 := left + (right-left-cols*pitch)/2
	y0 := top + (bot-top-rows*pitch)/2
	cell := max(1, pitch-1)

	// The disk before the pass, and the moves that pack it: every used block
	// past the end of the packed region hops into a gap before it. The moves
	// are shuffled, so they land all over the disk and no sweep shows.
	st := make([]block, n)
	nUsed := 0
	for i := range st {
		st[i] = initial(c, i)
		if st[i] != free {
			nUsed++
		}
	}
	var srcs, dsts []int
	for i, b := range st {
		switch {
		case i >= nUsed && b != free:
			srcs = append(srcs, i)
		case i < nUsed && b == free:
			dsts = append(dsts, i)
		}
	}
	shuffle := func(s []int, key uint32) {
		sort.Slice(s, func(a, b int) bool { return c.Rnd(uint32(s[a]), key) < c.Rnd(uint32(s[b]), key) })
	}
	shuffle(srcs, 11)
	shuffle(dsts, 12)
	moves := min(len(srcs), len(dsts))

	at := prog * float64(moves)
	done := int(at)
	if prog >= 1 {
		done = moves
	}
	for j := 0; j < done; j++ {
		st[srcs[j]] = free
		st[dsts[j]] = packed
	}
	// In-place blocks are verified at random moments and turn optimized.
	for i := 0; i < nUsed; i++ {
		if (st[i] == used || st[i] == fragged) &&
			(prog >= 1 || prog >= settleFrom+settleSpan*c.Rnd(uint32(i), 9)) {
			st[i] = packed
		}
	}
	// The head: the block being read, then the gap it is written to.
	head := -1
	if prog > 0 && done < moves {
		head = srcs[done]
		if at-float64(done) >= 0.5 {
			head = dsts[done]
		}
	}

	for i, b := range st {
		bx, by := x0+(i%cols)*pitch, y0+(i/cols)*pitch
		r := image.Rect(bx, by, bx+cell, by+cell)
		switch {
		case i == head && c.Mono:
			kit.Box(c.Fore, r, 1, pal.Hi)
		case i == head:
			kit.Fill(c.Fore, r, pal.Hi)
		case b == free:
			if !c.Mono {
				kit.Fill(c.Back, r, freeCol)
			}
		case b == fragged && c.Mono:
			kit.Box(c.Back, r, 1, pal.Warn)
		case b == fragged:
			kit.Fill(c.Back, r, pal.Warn)
		case b == packed:
			kit.Fill(c.Back, r, pal.Accent)
		default:
			kit.Fill(c.Back, r, pal.Mid)
		}
	}

	if !text {
		return
	}

	pick := func(avail int, opts ...string) string {
		for _, o := range opts {
			if t.Width(len(o)) <= avail {
				return o
			}
		}
		return opts[len(opts)-1]
	}

	// Header: what the pass is doing, and how far along it is.
	pct := fmt.Sprintf("%d%%", int(prog*100))
	pw := t.Width(len("100%"))
	avail := c.W - 2*margin - pw - t.Adv()
	status, statusCol := pick(avail, "ANALYZING DISK", "ANALYZING", "SCAN"), pal.Mid
	switch {
	case prog >= 1:
		status, statusCol = pick(avail, "DEFRAG COMPLETE", "COMPLETE", "DONE"), pal.Accent
	case prog > 0:
		status, statusCol = pick(avail, "DEFRAGMENTING", "DEFRAG", "DEFR"), pal.Hi
	}
	if prog < 1 || kit.Blink(c.T, 0.9) {
		kit.Text(c.Fore, t, status, margin, hy, statusCol)
		kit.Text(c.Fore, t, pct, c.W-margin-t.Width(len(pct)), hy, statusCol)
	}

	if legend {
		x := (c.W - legendW) / 2
		sy := legendY + (t.H()-sw)/2
		for _, e := range entries {
			kit.Fill(c.Back, image.Rect(x, sy, x+sw, sy+sw), e.col)
			x += sw + th*2
			x += kit.Text(c.Fore, t, e.label, x, legendY, pal.Mid) + t.Adv()*2
		}
	}
}
