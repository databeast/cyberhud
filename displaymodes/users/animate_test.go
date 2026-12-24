package users

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/users/source"
	"github.com/databeast/cyberhud/runtime/host"
)

var t0 = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func session(id string, since time.Duration) host.Session {
	return host.Session{ID: host.SessionID(id), User: "pi", Remote: true, From: "10.0.0.2", Since: t0.Add(since)}
}

func fastOpts() frameOpts {
	return frameOpts{Animate: true, Dwell: 10 * time.Second, Effects: source.AllEffects()}
}

func TestLoginFadesInFlashesAndSettles(t *testing.T) {
	a, o := &animator{}, fastOpts()
	one, two := session("1", -time.Hour), session("2", -time.Minute)

	a.observe([]host.Session{one}, t0)
	rows := a.rows(a.entries([]host.Session{one}, t0, o), t0, o)
	if rows[0].Fade != texteffect.Visible || rows[0].Tint != source.TintNone {
		t.Fatalf("a session present at start should settle in place, got %+v", rows[0])
	}

	t1 := t0.Add(time.Second)
	both := []host.Session{one, two}
	a.observe(both, t1)
	rows = a.rows(a.entries(both, t1, o), t1, o)
	if len(rows) != 2 || rows[1].Fade != texteffect.Gone || rows[1].Tint != source.TintLogin {
		t.Fatalf("a new session should start gone and flashing the login color, got %+v", rows)
	}

	t2 := t1.Add(loginFade)
	if got := a.rows(a.entries(both, t2, o), t2, o)[1]; got.Fade != texteffect.Visible || got.Tint != source.TintLogin {
		t.Fatalf("after loginFade the row should be visible and still flashing, got %+v", got)
	}
	t3 := t1.Add(flashDur)
	if got := a.rows(a.entries(both, t3, o), t3, o)[1]; got.Tint != source.TintNone {
		t.Fatalf("after flashDur the row should settle, got %+v", got)
	}
}

func TestLogoutLingersThenCloses(t *testing.T) {
	a, o := &animator{}, fastOpts()
	one, two := session("1", -time.Hour), session("2", -time.Minute)
	a.observe([]host.Session{one, two}, t0)

	t1 := t0.Add(time.Second)
	left := []host.Session{two}
	a.observe(left, t1)
	rows := a.rows(a.entries(left, t1, o), t1, o)
	if len(rows) != 2 || rows[0].Tint != source.TintLogout || rows[0].Fade != texteffect.Visible {
		t.Fatalf("an ended session should stay, red and not yet faded, got %+v", rows)
	}
	mid := t1.Add(logoutFade / 2)
	if got := a.rows(a.entries(left, mid, o), mid, o)[0].Fade; got <= texteffect.Visible || got >= texteffect.Gone {
		t.Fatalf("an ended session should be part way out at the midpoint, got fade %v", got)
	}

	end := t1.Add(logoutFade)
	a.observe(left, end)
	if rows := a.rows(a.entries(left, end, o), end, o); len(rows) != 1 {
		t.Fatalf("an ended session should be gone after logoutFade, got %d rows", len(rows))
	}
}

func TestSlowPanelHasNoEffects(t *testing.T) {
	a := &animator{}
	o := fastOpts()
	o.Animate = false
	one, two := session("1", -time.Hour), session("2", -time.Minute)
	a.observe([]host.Session{one, two}, t0)

	t1 := t0.Add(time.Second)
	left := []host.Session{two}
	a.observe(left, t1)
	rows := a.rows(a.entries(left, t1, o), t1, o)
	if len(rows) != 1 || rows[0].Tint != source.TintNone || rows[0].Fade != texteffect.Visible {
		t.Fatalf("a slow panel should show the settled list, got %+v", rows)
	}
}

func TestEffectSwitchesTurnOffLingering(t *testing.T) {
	a, o := &animator{}, fastOpts()
	o.Effects = source.Effects{NoFade: true, NoFlash: true}
	one, two := session("1", -time.Hour), session("2", -time.Minute)
	a.observe([]host.Session{one, two}, t0)
	a.observe([]host.Session{two}, t0.Add(time.Second))
	if rows := a.rows(a.entries([]host.Session{two}, t0.Add(time.Second), o), t0.Add(time.Second), o); len(rows) != 1 {
		t.Fatalf("with fade and flash off an ended session should vanish at once, got %d rows", len(rows))
	}
}

func TestPagesTurnPinToChangesAndResume(t *testing.T) {
	a, o := &animator{}, fastOpts()
	list := []host.Session{session("1", -5*time.Hour), session("2", -4*time.Hour), session("3", -3*time.Hour), session("4", -2*time.Hour)}
	a.observe(list, t0)
	es := a.entries(list, t0, o)

	if page, _ := a.page(es, 2, t0, o); page != 0 {
		t.Fatalf("first page = %d, want 0", page)
	}
	if page, fade := a.page(es, 2, t0.Add(o.Dwell), o); page != 1 || fade != texteffect.Gone {
		t.Fatalf("after one dwell page = %d fade = %v, want page 1 fading in from gone", page, fade)
	}
	if _, fade := a.page(es, 2, t0.Add(o.Dwell+time.Second), o); fade != texteffect.Visible {
		t.Fatalf("mid-dwell fade = %v, want visible", fade)
	}
	if _, fade := a.page(es, 2, t0.Add(2*o.Dwell-pageFade/2), o); fade <= texteffect.Visible {
		t.Fatalf("the end of a dwell should fade out, got %v", fade)
	}

	// A login on the last page pins that page for one dwell, then the pages
	// carry on from it.
	login := t0.Add(12 * time.Second)
	list = append(list, session("5", -time.Minute))
	a.observe(list, login)
	es = a.entries(list, login, o)
	if page, _ := a.page(es, 2, login, o); page != 2 {
		t.Fatalf("the login's page = %d, want 2", page)
	}
	if page, _ := a.page(es, 2, login.Add(o.Dwell-time.Second), o); page != 2 {
		t.Fatalf("page during the pin = %d, want 2", page)
	}
	if page, _ := a.page(es, 2, login.Add(o.Dwell+o.Dwell), o); page != 0 {
		t.Fatalf("page one dwell after the pin = %d, want 0 (wrapped)", page)
	}
}

func TestOnePageNeverRotatesOrFades(t *testing.T) {
	a, o := &animator{}, fastOpts()
	list := []host.Session{session("1", -time.Hour), session("2", -time.Minute)}
	a.observe(list, t0)
	es := a.entries(list, t0, o)
	for _, d := range []time.Duration{0, o.Dwell, 3*o.Dwell - pageFade/2} {
		if page, fade := a.page(es, 5, t0.Add(d), o); page != 0 || fade != texteffect.Visible {
			t.Fatalf("at +%v page = %d fade = %v, want page 0 visible", d, page, fade)
		}
	}
}
