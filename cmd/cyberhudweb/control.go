package main

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// Control handlers forward the page's actions to the daemon as the existing
// socket verbs (display set/next/prev/layout/orientation, mode option edits,
// input bindings and the freeze commands). Most are fire-and-confirm: a non-ERR
// reply means success; the verbose OK body is not parsed. On success or failure
// we redirect back to "/" (POST-redirect-GET) so a browser refresh is safe and
// the page re-renders from fresh daemon state. Failures surface via a ?notice=.

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	mode := strings.TrimSpace(r.FormValue("mode"))
	if mode == "" {
		s.redirectNotice(w, r, "no mode selected")
		return
	}
	s.sendControl(w, r, "display set "+id+" "+mode)
}

func (s *Server) handleNext(w http.ResponseWriter, r *http.Request) {
	s.sendControl(w, r, "display next "+r.PathValue("id"))
}

// handleConfig applies option changes to a specific mode by its ID, via the
// mode-verb form "display <mode-id> key=value ...". Because mode policy is
// global per mode (not per region), this writes that mode's policy whether or
// not it is the region's active mode — so the user can pre-configure a mode
// without switching to it. The target mode is carried in the "mode" form field.
//
// Only keys submitted in the form are sent; values are validated by the daemon.
// Bool checkboxes are normalized to true/false. Fire-and-confirm: a non-ERR
// reply is success; the daemon applies and auto-captures the new policy.
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	mode := strings.TrimSpace(r.FormValue("mode"))
	if mode == "" {
		s.redirectNotice(w, r, "no mode specified for config")
		return
	}

	// Form fields are named "opt.<key>". Checkboxes that are unchecked do not
	// appear in the form, so we rely on a companion hidden "bool.<key>" marker
	// to know a bool option was present and should be sent as false when absent.
	pairs := collectConfigPairs(r)
	if len(pairs) == 0 {
		s.redirectNotice(w, r, "no changes to apply")
		return
	}

	cmd := "display " + mode + " " + strings.Join(pairs, " ")
	s.sendControl(w, r, cmd)
}

// collectConfigPairs builds the key=value tokens from the posted form. Text,
// number, and select inputs arrive as "opt.<key>". Bool options arrive as a
// hidden "bool.<key>" marker (always present) plus a checkbox "opt.<key>" that
// is present only when checked.
//
// The editor also posts each field's prefilled value as "orig.<key>". A field
// whose value equals its orig is unchanged and is not sent, so applying one
// edit never re-validates (or rewrites) every other option of the mode.
func collectConfigPairs(r *http.Request) []string {
	var pairs []string
	seen := map[string]bool{}
	add := func(key, val string) {
		seen[key] = true
		if orig, ok := r.Form["orig."+key]; ok && len(orig) > 0 && strings.TrimSpace(orig[0]) == val {
			return
		}
		pairs = append(pairs, key+"="+val)
	}

	// Bool options first, driven by their marker so unchecked boxes send false.
	for key := range r.Form {
		const prefix = "bool."
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		optKey := strings.TrimPrefix(key, prefix)
		val := "false"
		if r.FormValue("opt."+optKey) != "" {
			val = "true"
		}
		add(optKey, val)
	}

	// Non-bool options.
	for key := range r.Form {
		const prefix = "opt."
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		optKey := strings.TrimPrefix(key, prefix)
		if seen[optKey] {
			continue // already handled as a bool
		}
		add(optKey, strings.TrimSpace(r.FormValue(key)))
	}
	return pairs
}

func (s *Server) handlePrev(w http.ResponseWriter, r *http.Request) {
	s.sendControl(w, r, "display prev "+r.PathValue("id"))
}

// handleFreeze persists everything the UI can change to the daemon's config
// file via the "freeze all" socket command (every mode's policy, the screen
// layouts with each region's mode, and the orientations), so it survives a
// daemon restart. It is a global action (not per-region). Unlike the other
// controls, success is surfaced with a confirmation notice because the effect
// (a file write) is otherwise invisible in the UI.
func (s *Server) handleFreeze(w http.ResponseWriter, r *http.Request) {
	resp, err := s.fetcher.Send("freeze all")
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, "freeze failed: "+resp.Head)
	default:
		s.redirectNotice(w, r, "configuration saved to disk")
	}
}

// handleLayout replaces one screen's regions with a layout preset via
// "display layout <screen> <preset>". The daemon validates both names.
func (s *Server) handleLayout(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	screen := strings.TrimSpace(r.FormValue("screen"))
	preset := strings.TrimSpace(r.FormValue("preset"))
	if screen == "" || preset == "" || strings.ContainsAny(screen+preset, " \t\r\n") {
		s.redirectNotice(w, r, "choose a screen and a layout")
		return
	}
	s.sendControl(w, r, "display layout "+screen+" "+preset)
}

// handleOrientation orients one screen via "display orientation <screen> <o>".
// A change the daemon can only apply after a restart is reported in a notice.
func (s *Server) handleOrientation(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	screen := strings.TrimSpace(r.FormValue("screen"))
	orient := strings.TrimSpace(r.FormValue("orientation"))
	if screen == "" || orient == "" || strings.ContainsAny(screen+orient, " \t\r\n") {
		s.redirectNotice(w, r, "choose a screen and an orientation")
		return
	}
	resp, err := s.fetcher.Send("display orientation " + screen + " " + orient)
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, resp.Head)
	case consoleproto.Fields(resp.Head)["restart"] == "required":
		s.redirectNotice(w, r, screen+": "+orient+" swaps width and height; save orientation to config and restart the daemon to apply it")
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// handleRegionOrientation turns one region's content via "display orientation
// <region> <o>". It applies at once; "save layout to config" keeps it.
func (s *Server) handleRegionOrientation(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	id := r.PathValue("id")
	orient := strings.TrimSpace(r.FormValue("orientation"))
	if orient == "" || strings.ContainsAny(id+orient, " \t\r\n") {
		s.redirectNotice(w, r, "choose an orientation")
		return
	}
	s.sendControl(w, r, "display orientation "+id+" "+orient)
}

// handleFreezeOrientation saves every screen's orientation to the daemon
// config file via "freeze orientation", with a confirmation notice.
func (s *Server) handleFreezeOrientation(w http.ResponseWriter, r *http.Request) {
	resp, err := s.fetcher.Send("freeze orientation")
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, "saving orientation failed: "+resp.Head)
	default:
		s.redirectNotice(w, r, "orientation saved to config")
	}
}

// handleFreezeLayout saves the current screen layouts to the daemon config
// file via "freeze layout", with a confirmation notice like handleFreeze.
func (s *Server) handleFreezeLayout(w http.ResponseWriter, r *http.Request) {
	resp, err := s.fetcher.Send("freeze layout")
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, "saving layout failed: "+resp.Head)
	default:
		s.redirectNotice(w, r, "layout saved to config")
	}
}

// sendControl issues a control command and redirects home, surfacing an error
// notice if the daemon rejected the command or the socket failed.
func (s *Server) sendControl(w http.ResponseWriter, r *http.Request, cmd string) {
	resp, err := s.fetcher.Send(cmd)
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, resp.Head)
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (s *Server) redirectNotice(w http.ResponseWriter, r *http.Request, msg string) {
	http.Redirect(w, r, "/?notice="+url.QueryEscape(msg), http.StatusSeeOther)
}
