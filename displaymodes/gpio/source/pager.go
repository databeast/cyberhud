package source

import (
	"strconv"
	"time"
)

// Item is one row as the pager sees it: a stable key, and its state, which is
// what the row is doing as far as paging goes. A change of state on a page not
// showing brings that page up.
type Item struct {
	Key, State string
}

// Pager decides which page of a list a panel too small for the whole list
// shows. Pages turn every dwell, in order. A row whose state changes on a page
// not showing brings its page up at once, for a full dwell, so a change is
// never missed while it waits for its turn. A change on the page showing is
// already seen, and leaves the paging alone.
//
// It is per mode instance, and driven by the region's frame instant, so a
// snapshot or GIF pages the same way on every run.
type Pager struct {
	page    int
	pages   int
	turned  time.Time
	started bool
	// held stops the timed turning: the page stays until it is turned by
	// hand or a change elsewhere brings another up.
	held bool
	// last is each row's state on the previous frame, by key; nil before the
	// first frame, so the first frame jumps nowhere.
	last map[string]string
}

// Turn is the page of items to draw now, given perPage rows a page (0 or less
// for a view that shows every row), the frame instant and the dwell. It
// returns the page's index and the page count; the page's rows are
// items[page*perPage:], at most perPage of them.
func (p *Pager) Turn(items []Item, perPage int, now time.Time, dwell time.Duration) (page, pages int) {
	states := make(map[string]string, len(items))
	for _, it := range items {
		states[it.Key] = it.State
	}
	prev := p.last
	p.last = states

	if perPage <= 0 || len(items) <= perPage {
		p.page, p.pages, p.turned, p.started = 0, 1, now, true
		return 0, 1
	}
	pages = (len(items) + perPage - 1) / perPage
	p.pages = pages
	if !p.started || now.Before(p.turned) {
		p.page, p.turned, p.started = 0, now, true
	}
	p.page %= pages

	// The page of the first row that changed off screen, in list order (most
	// actionable first).
	changed := -1
	if prev != nil {
		for i, it := range items {
			if was, seen := prev[it.Key]; (!seen || was != it.State) && i/perPage != p.page {
				changed = i / perPage
				break
			}
		}
	}

	switch {
	case changed >= 0:
		p.page, p.turned = changed, now
	case p.held:
		// Held: no timed turning.
	case dwell > 0:
		if steps := int(now.Sub(p.turned) / dwell); steps > 0 {
			p.page = (p.page + steps) % pages
			p.turned = p.turned.Add(time.Duration(steps) * dwell)
		}
	}
	return p.page, pages
}

// Step turns the page by step (+1 the next, -1 the previous), wrapping round,
// at now, so the new page gets a full dwell. It does nothing to a list that
// fits on one page.
func (p *Pager) Step(step int, now time.Time) {
	if p.pages <= 1 {
		return
	}
	p.page = ((p.page+step)%p.pages + p.pages) % p.pages
	p.turned = now
}

// ToggleHold stops or restarts the timed turning, and reports whether the
// pager is now held. Restarting gives the page showing a full dwell.
func (p *Pager) ToggleHold(now time.Time) bool {
	p.held = !p.held
	p.turned = now
	return p.held
}

// PageOf is the rows of page of a list paged perPage rows a page (all of
// them when perPage is 0 or less).
func PageOf[T any](rows []T, page, perPage int) []T {
	if perPage <= 0 {
		return rows
	}
	start := min(page*perPage, len(rows))
	return rows[start:min(start+perPage, len(rows))]
}

// Item is the function as the pager sees it: its label, and its kind and
// level, or for a cycling pin only that it cycles. A cycling pin's level
// flips and rate drifts are not changes, or a blinking LED would hold its
// page for ever; starting or stopping cycling is.
func (f Function) Item() Item {
	s := strconv.Itoa(int(f.Kind))
	if f.Cycling {
		s += "~"
	} else {
		s += f.StateLabel()
	}
	if f.Shared {
		s += " shared"
	}
	return Item{Key: f.Label, State: s}
}
