package servicemon

import (
	"hash/fnv"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Timing of the change-of-state animation. Every effect is a pure function of
// the frame instant measured against a time the animator recorded; the
// animator itself only remembers when ports changed state.
const (
	// changeFade is how long a port that changed state takes to fade in.
	changeFade = 900 * time.Millisecond
	// decryptDur is how long its cells take to resolve out of scrambled glyphs.
	decryptDur = 700 * time.Millisecond
	// flashDur is how long it stays in the color of its new state.
	flashDur = 3 * time.Second
	// sweepDur is the scanline pass over its row.
	sweepDur = 900 * time.Millisecond
	// pageFade is the fade out of a page, and the fade in of the next.
	pageFade = 350 * time.Millisecond
)

// seen is the last state of a port and when it was seen to change. A zero at
// means the port was in that state when the mode started, so it settles in
// place.
type seen struct {
	up bool
	at time.Time
}

// animator is the per-instance memory the animation needs: each port's last
// state and where the paging stands.
type animator struct {
	primed bool
	last   map[string]seen

	// pin is the port of the latest change, which the paging holds the page of
	// for one dwell from pinAt, so the change is on screen.
	pin   string
	pinAt time.Time
	// The rotation shows page rotBase at rotAt, and the next page after each
	// further dwell.
	rotAt   time.Time
	rotBase int
}

// observe records the ports whose state changed since it last looked, as of
// now. It is idempotent for unchanged states. A zero now records nothing.
func (a *animator) observe(sts []source.Status, now time.Time) {
	if now.IsZero() {
		return
	}
	if !a.primed {
		a.primed = true
		a.rotAt = now
		a.last = make(map[string]seen, len(sts))
		for _, st := range sts {
			a.last[st.Spec.Key()] = seen{up: st.Up}
		}
		return
	}
	next := make(map[string]seen, len(sts))
	for _, st := range sts {
		key := st.Spec.Key()
		cur, ok := a.last[key]
		switch {
		case !ok:
			// A port the list just gained: it starts settled.
			cur = seen{up: st.Up}
		case cur.up != st.Up:
			cur = seen{up: st.Up, at: now}
			a.pin, a.pinAt = key, now
		}
		next[key] = cur
	}
	a.last = next
}

// frameOpts is how a frame is resolved for one panel and policy.
type frameOpts struct {
	// Animate is false on a slow panel: the settled list, with no effects.
	Animate bool
	// Dwell is how long each page stays up.
	Dwell time.Duration
	// Effects are the policy's per-effect switches.
	Effects source.Effects
	// Cells is what each row shows.
	Cells source.RowOpts
}

// rows resolves the list at now: every cell's text, tint, fade and sweep.
func (a *animator) rows(sts []source.Status, now time.Time, o frameOpts) []source.Row {
	rows := make([]source.Row, len(sts))
	for i, st := range sts {
		rows[i] = a.row(st, now, o)
	}
	return rows
}

func (a *animator) row(st source.Status, now time.Time, o frameOpts) source.Row {
	r := source.RowFor(st, o.Cells)
	if !o.Animate || now.IsZero() {
		return r
	}
	at := a.last[r.Key].at
	if at.IsZero() {
		return r
	}
	fx := o.Effects
	if fx.Decrypt() {
		p := texteffect.NewProgress(now, at, decryptDur)
		seed := seedOf(r.Key)
		r.Name = texteffect.Decrypt(r.Name, p, seed)
	}
	if fx.Fade() {
		r.Fade = texteffect.FadeIn(texteffect.NewProgress(now, at, changeFade).Ease())
	}
	if fx.Flash() && now.Sub(at) < flashDur {
		r.Tint = source.TintDown
		if st.Up {
			r.Tint = source.TintUp
		}
	}
	if p := texteffect.NewProgress(now, at, sweepDur); fx.Sweep() && p < 1 {
		r.Sweep = p
	}
	return r
}

// seedOf is the scramble seed of a port, so each scrambles differently.
func seedOf(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

// page is the page of the list to show at now, and the fade of the whole page,
// for a list of the ports keys that a page holds perPage rows of. A list that
// fits one page is always page zero. The page of a change is held for one dwell
// so the change is on screen; the pages then turn from there, one every dwell.
func (a *animator) page(keys []string, perPage int, now time.Time, o frameOpts) (int, texteffect.Fade) {
	if perPage <= 0 || len(keys) <= perPage || now.IsZero() || !a.primed {
		return 0, texteffect.Visible
	}
	pages := (len(keys) + perPage - 1) / perPage
	if a.pin != "" && now.Sub(a.pinAt) < o.Dwell {
		for i, k := range keys {
			if k == a.pin {
				a.rotBase, a.rotAt = i/perPage, a.pinAt.Add(o.Dwell)
				return a.rotBase % pages, texteffect.Visible
			}
		}
	}
	since := now.Sub(a.rotAt)
	if since < 0 {
		return a.rotBase % pages, texteffect.Visible
	}
	turned := int(since / o.Dwell)
	page := (a.rotBase + turned) % pages
	if !o.Animate || !o.Effects.Fade() {
		return page, texteffect.Visible
	}
	phase := since % o.Dwell
	fade := texteffect.FadeOut(texteffect.ProgressOf(phase-(o.Dwell-pageFade), pageFade))
	if turned > 0 {
		fade = max(fade, texteffect.FadeIn(texteffect.ProgressOf(phase, pageFade)))
	}
	return page, fade
}
