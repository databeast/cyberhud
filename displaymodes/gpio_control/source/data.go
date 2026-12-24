package source

import (
	"fmt"
	"sort"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// Row is one row of the control view: a pin the user can set, or a bus,
// resolved for display.
type Row struct {
	// Pin is the row's BCM GPIO number; 0 for a bus row.
	Pin int
	// Text is the row: "17 OUT HI", "23 IN pu", "7 idle", "4 OUT ~1Hz ext",
	// "22 OUT LO gpio-leds", "SPI0 up".
	Text string
	// Function is what the pin is set to now; idle for a bus row.
	Function gpiomgr.Function
	// Settable reports a row the control can change: a pin nothing else
	// controls. A bus row, and a pin with an owner, are shown, not set.
	Settable bool
	// Lit reports a pin at HIGH, a cycling pin, or a bus that is up.
	Lit bool
	// Cycling reports a pin that keeps changing level.
	Cycling bool
	// Bus reports a bus row.
	Bus bool
}

// Data is what a gpio-control style places: the rows of the page showing,
// which of them the cursor is on (-1 for none), and the page and page count.
type Data struct {
	Rows        []Row
	Cursor      int
	Page, Pages int
}

// Rows is the control view of pins: every pin of the header that is not
// serving a bus, in pin number order, so a row stays where it is when its
// function changes; then each bus, collapsed to one row. A pin something else
// controls says what: the kernel consumer holding it, or "ext".
func Rows(pins []gpiomgr.PinState) []Row {
	var rows []Row
	buses := map[string]bool{}
	var busOrder []string
	sorted := append([]gpiomgr.PinState(nil), pins...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Number < sorted[j].Number })
	for _, p := range sorted {
		if b := p.BusGroup(); b != "" {
			if !buses[b] {
				buses[b] = true
				busOrder = append(busOrder, b)
			}
			continue
		}
		f := gpiomgr.FunctionOf(p)
		what := f.String()
		cycling := p.Activity == gpiomgr.Cycling
		if cycling {
			what = p.Mode.String() + " " + p.Rate.String()
		}
		text := fmt.Sprintf("%d %s", p.Number, what)
		if p.Owner != "" {
			text += " " + p.Owner
		}
		rows = append(rows, Row{
			Pin:      p.Number,
			Text:     text,
			Function: f,
			Settable: p.Owner == "",
			Lit:      bool(p.Level) || cycling,
			Cycling:  cycling,
		})
	}
	sort.Strings(busOrder)
	for _, b := range busOrder {
		rows = append(rows, Row{Text: b + " up", Lit: true, Bus: true})
	}
	return rows
}

// CursorIndex is the index in rows of the row the cursor on pin is on: that
// pin's row when it is settable, else the first settable row, else -1.
func CursorIndex(rows []Row, pin int) int {
	first := -1
	for i, r := range rows {
		if !r.Settable {
			continue
		}
		if r.Pin == pin {
			return i
		}
		if first < 0 {
			first = i
		}
	}
	return first
}

// StepCursor is the pin of the settable row step rows from the cursor on pin
// (+1 the next, -1 the previous), wrapping round; pin itself when no other
// row is settable.
func StepCursor(rows []Row, pin, step int) int {
	var settable []int
	at := -1
	for _, r := range rows {
		if r.Settable {
			if r.Pin == pin {
				at = len(settable)
			}
			settable = append(settable, r.Pin)
		}
	}
	if len(settable) == 0 {
		return pin
	}
	if at < 0 {
		return settable[0]
	}
	return settable[((at+step)%len(settable)+len(settable))%len(settable)]
}

// StepPage is the pin of the first settable row on the page step pages from
// the cursor's (+1 the next, -1 the previous), wrapping round and passing
// pages with no settable row; pin itself when the rows fit on one page or no
// other page has one.
func StepPage(rows []Row, pin, perPage, step int) int {
	if perPage <= 0 || len(rows) <= perPage {
		return pin
	}
	pages := (len(rows) + perPage - 1) / perPage
	page := max(CursorIndex(rows, pin), 0) / perPage
	for n := 1; n < pages; n++ {
		p := ((page+n*step)%pages + pages) % pages
		for _, r := range rows[p*perPage : min((p+1)*perPage, len(rows))] {
			if r.Settable {
				return r.Pin
			}
		}
	}
	return pin
}

// Paged is the Data that shows rows with the cursor on pin, perPage rows a
// page (0 or less for a style that shows them all): the page holding the
// cursor's row, so moving the cursor turns the page.
func Paged(rows []Row, pin, perPage int) Data {
	idx := CursorIndex(rows, pin)
	if perPage <= 0 || len(rows) <= perPage {
		return Data{Rows: rows, Cursor: idx, Pages: 1}
	}
	pages := (len(rows) + perPage - 1) / perPage
	page := max(idx, 0) / perPage
	start := page * perPage
	cursor := -1
	if idx >= 0 {
		cursor = idx - start
	}
	return Data{Rows: rows[start:min(start+perPage, len(rows))], Cursor: cursor, Page: page, Pages: pages}
}
