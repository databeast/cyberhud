package users

import (
	"hash/fnv"
	"sort"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/users/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// Timing of the login and logout animation. Every effect is a pure function of
// the frame instant measured against a time the animator recorded; the
// animator itself only remembers when sessions arrived and left.
const (
	// loginFade is how long a new session takes to fade in.
	loginFade = 900 * time.Millisecond
	// decryptDur is how long a new session's cells take to resolve out of
	// scrambled glyphs.
	decryptDur = 700 * time.Millisecond
	// flashDur is how long a new session stays in the login color.
	flashDur = 3 * time.Second
	// logoutFade is how long an ended session stays on the list, in the logout
	// color and fading out, before the rows below it close up.
	logoutFade = 1500 * time.Millisecond
	// pageFade is the fade out of a page, and the fade in of the next.
	pageFade = 350 * time.Millisecond
)

// arrival is a session on the list and when it was first seen arriving. A
// zero at means it was there when the mode started, so it settles in place.
type arrival struct {
	session host.Session
	at      time.Time
}

// departure is a session that has left the host and when it was seen to go.
type departure struct {
	session host.Session
	at      time.Time
}

// animator is the per-instance memory the login and logout animation needs:
// the sessions it has seen, the ones just gone, and where the paging stands.
type animator struct {
	primed bool
	live   map[host.SessionID]arrival
	gone   map[host.SessionID]departure

	// pin is the session of the latest login or logout, which the paging holds
	// the page of for one dwell from pinAt, so the change is on screen.
	pin   host.SessionID
	pinAt time.Time
	// The rotation shows page rotBase at rotAt, and the next page after each
	// further dwell.
	rotAt   time.Time
	rotBase int
}

// observe records the logins and logouts between the sessions it last saw and
// sessions, as of now. It is idempotent for an unchanged list. A zero now
// records nothing.
func (a *animator) observe(sessions []host.Session, now time.Time) {
	if now.IsZero() {
		return
	}
	if !a.primed {
		a.primed = true
		a.rotAt = now
		a.live = make(map[host.SessionID]arrival, len(sessions))
		a.gone = map[host.SessionID]departure{}
		for _, s := range sessions {
			a.live[s.ID] = arrival{session: s}
		}
		return
	}
	present := make(map[host.SessionID]bool, len(sessions))
	for _, s := range sessions {
		present[s.ID] = true
		if cur, ok := a.live[s.ID]; ok {
			cur.session = s
			a.live[s.ID] = cur
			continue
		}
		a.live[s.ID] = arrival{session: s, at: now}
		delete(a.gone, s.ID)
		a.pin, a.pinAt = s.ID, now
	}
	for id, cur := range a.live {
		if present[id] {
			continue
		}
		delete(a.live, id)
		a.gone[id] = departure{session: cur.session, at: now}
		a.pin, a.pinAt = id, now
	}
	for id, d := range a.gone {
		if now.Sub(d.at) >= logoutFade {
			delete(a.gone, id)
		}
	}
}

// frameOpts is how a frame is resolved for one panel and policy.
type frameOpts struct {
	// Animate is false on a slow panel: the settled list, with no effects and
	// no ended sessions lingering.
	Animate bool
	// Dwell is how long each page stays up.
	Dwell time.Duration
	// Effects are the policy's per-effect switches.
	Effects source.Effects
}

// entry is one row of the combined list: a live session or one on its way off.
type entry struct {
	session host.Session
	at      time.Time
	leaving bool
}

// entries is the list as shown at now, oldest session first: the live
// sessions and, on a panel that animates them, the ended ones still fading.
// Before the animator has observed anything it is sessions as they are.
func (a *animator) entries(sessions []host.Session, now time.Time, o frameOpts) []entry {
	out := make([]entry, 0, len(a.live)+len(a.gone))
	if !a.primed {
		for _, s := range sessions {
			out = append(out, entry{session: s})
		}
	}
	for _, cur := range a.live {
		out = append(out, entry{session: cur.session, at: cur.at})
	}
	if o.Animate && (o.Effects.Fade() || o.Effects.Flash()) {
		for _, d := range a.gone {
			if now.Sub(d.at) < logoutFade {
				out = append(out, entry{session: d.session, at: d.at, leaving: true})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		si, sj := out[i].session, out[j].session
		if !si.Since.Equal(sj.Since) {
			return si.Since.Before(sj.Since)
		}
		return si.ID < sj.ID
	})
	return out
}

// rows resolves the list at now: every cell's text, tint and fade.
func (a *animator) rows(es []entry, now time.Time, o frameOpts) []source.Row {
	rows := make([]source.Row, len(es))
	for i, e := range es {
		rows[i] = a.row(e, now, o)
	}
	return rows
}

func (a *animator) row(e entry, now time.Time, o frameOpts) source.Row {
	r := source.RowFor(e.session, now)
	if !o.Animate || now.IsZero() || e.at.IsZero() {
		return r
	}
	fx := o.Effects
	if e.leaving {
		if fx.Flash() {
			r.Tint = source.TintLogout
		}
		if fx.Fade() {
			r.Fade = texteffect.FadeOut(texteffect.NewProgress(now, e.at, logoutFade).Ease())
		}
		return r
	}
	if fx.Decrypt() {
		p := texteffect.NewProgress(now, e.at, decryptDur)
		seed := seedOf(e.session.ID)
		r.User = texteffect.Decrypt(r.User, p, seed)
		r.From = texteffect.Decrypt(r.From, p, seed+1)
		r.Idle = texteffect.Decrypt(r.Idle, p, seed+2)
		r.Age = texteffect.Decrypt(r.Age, p, seed+3)
	}
	if fx.Fade() {
		r.Fade = texteffect.FadeIn(texteffect.NewProgress(now, e.at, loginFade).Ease())
	}
	if fx.Flash() && now.Sub(e.at) < flashDur {
		r.Tint = source.TintLogin
	}
	return r
}

// seedOf is the scramble seed of a session, so each scrambles differently.
func seedOf(id host.SessionID) uint32 {
	h := fnv.New32a()
	h.Write([]byte(id))
	return h.Sum32()
}

// page is the page of the list to show at now, and the fade of the whole page,
// for a list of es that a page holds perPage rows of. A list that fits one page
// is always page zero. The page of a login or logout is held for one dwell so
// the change is on screen; the pages then turn from there, one every dwell.
func (a *animator) page(es []entry, perPage int, now time.Time, o frameOpts) (int, texteffect.Fade) {
	if perPage <= 0 || len(es) <= perPage || now.IsZero() || !a.primed {
		return 0, texteffect.Visible
	}
	pages := (len(es) + perPage - 1) / perPage
	if a.pin != "" && now.Sub(a.pinAt) < o.Dwell {
		for i, e := range es {
			if e.session.ID == a.pin {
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
