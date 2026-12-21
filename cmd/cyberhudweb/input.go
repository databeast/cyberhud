package main

import (
	"net/http"
	"strings"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// InputView is the input bindings panel: one row per input of the running
// panel, one cell per gesture, each cell a choice of every bindable target.
// Everything in it comes from the daemon.
type InputView struct {
	Panel    string
	Gestures []string
	Rows     []InputRow
	Groups   []TargetGroup
}

// InputRow is one input and its binding for each gesture.
type InputRow struct {
	ID    string
	Label string
	Cells []InputCell
}

// InputCell is one gesture of one input: its bound target, or "".
type InputCell struct {
	Gesture string
	Target  string
}

// TargetGroup is one group of the target select: the global actions, the
// active mode's slots, or one mode's actions.
type TargetGroup struct {
	Label   string
	Options []consoleproto.ActionInfo
}

// fetchInput builds the input panel, or nil when the running panel has no
// inputs or the daemon does not report them.
func fetchInput(f Fetcher) *InputView {
	var list consoleproto.InputList
	var acts consoleproto.InputActions
	var binds consoleproto.InputBindings
	for _, q := range []struct {
		cmd string
		v   any
	}{{"input list", &list}, {"input actions", &acts}, {"input bindings", &binds}} {
		resp, err := f.Send(q.cmd)
		if err != nil || consoleproto.ParseJSON(resp, q.v) != nil {
			return nil
		}
	}
	if len(list.Inputs) == 0 {
		return nil
	}
	bound := map[[2]string]string{}
	for _, b := range binds.Bindings {
		bound[[2]string{b.Input, b.Gesture}] = b.Target
	}
	v := &InputView{Panel: list.Panel, Gestures: binds.Gestures}
	for _, in := range list.Inputs {
		row := InputRow{ID: in.ID, Label: in.Label}
		for _, g := range binds.Gestures {
			row.Cells = append(row.Cells, InputCell{Gesture: g, Target: bound[[2]string{in.ID, g}]})
		}
		v.Rows = append(v.Rows, row)
	}
	// Actions modes share are offered once, for the current mode. An action
	// only one mode has is offered under that mode, bound to it, so the
	// choice says where it works.
	v.Groups = append(v.Groups,
		TargetGroup{Label: "Global", Options: acts.Global},
		TargetGroup{Label: "Current mode", Options: acts.Active},
		TargetGroup{Label: "Current mode, by position", Options: acts.Slots})
	shared := map[string]bool{}
	for _, a := range acts.Active {
		shared[strings.TrimPrefix(a.Target, "active:")] = true
	}
	for _, m := range acts.Modes {
		var own []consoleproto.ActionInfo
		for _, a := range m.Actions {
			if !shared[strings.TrimPrefix(a.Target, m.Mode+":")] {
				own = append(own, a)
			}
		}
		if len(own) > 0 {
			v.Groups = append(v.Groups, TargetGroup{Label: m.Title, Options: own})
		}
	}
	return v
}

// handleInputBind binds one gesture of one input to the chosen target via
// "input bind", or removes the binding via "input unbind" when "(none)" is
// chosen for a bound gesture. The daemon validates every part.
func (s *Server) handleInputBind(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.redirectNotice(w, r, "bad form: "+err.Error())
		return
	}
	in := strings.TrimSpace(r.FormValue("input"))
	gesture := strings.TrimSpace(r.FormValue("gesture"))
	target := strings.TrimSpace(r.FormValue("target"))
	orig := strings.TrimSpace(r.FormValue("orig"))
	if in == "" || gesture == "" || strings.ContainsAny(in+gesture+target, " \t\r\n") {
		s.redirectNotice(w, r, "choose an input, a gesture and a target")
		return
	}
	switch {
	case target == orig:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	case target == "":
		s.sendControl(w, r, "input unbind "+in+" "+gesture)
	default:
		s.sendControl(w, r, "input bind "+in+" "+gesture+" "+target)
	}
}

// handleFreezeBindings saves the live bindings and gesture timing to the
// daemon config file via "freeze bindings", with a confirmation notice.
func (s *Server) handleFreezeBindings(w http.ResponseWriter, r *http.Request) {
	resp, err := s.fetcher.Send("freeze bindings")
	switch {
	case err != nil:
		s.redirectNotice(w, r, err.Error())
	case !resp.OK:
		s.redirectNotice(w, r, "saving bindings failed: "+resp.Head)
	default:
		s.redirectNotice(w, r, "bindings saved to config")
	}
}
