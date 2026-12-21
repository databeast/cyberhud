package console

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/internal/consoleproto"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// InputControl is the running panel's inputs, live bindings and gesture
// timing, which the input verb reads and changes and "freeze bindings"
// saves.
type InputControl interface {
	Panel() string
	Inputs() []input.Input
	Table() inputbindings.Table
	Set(k inputbindings.Key, t inputbindings.Target) error
	Unset(k inputbindings.Key) bool
	Timing() input.Timing
	SetTiming(input.Timing)
}

// SetInputControl gives the server the running panel's input control. Call it
// before Start; without one, the input verb answers that the panel has none.
func (s *Server) SetInputControl(ic InputControl) { s.input = ic }

const (
	msgInputUsage       = "ERR usage: input <list|actions|bindings|bind|unbind|timing> ..."
	msgInputBindUsage   = "ERR usage: input bind <input> <gesture> <target>"
	msgInputUnbindUsage = "ERR usage: input unbind <input> <gesture>"
	msgInputTimingUsage = "ERR usage: input timing [long=<ms>] [double=<ms>]"
	msgInputNone        = "ERR the running panel has no inputs"
)

func (s *Server) handleInput(args []string) string {
	if len(args) < 1 {
		return msgInputUsage
	}
	sub, rest := strings.ToLower(args[0]), args[1:]
	if sub == "actions" {
		return consoleproto.FormatJSON(inputActions())
	}
	if s.input == nil {
		return msgInputNone
	}
	switch sub {
	case "list":
		return consoleproto.FormatJSON(s.inputList())
	case "bindings":
		return consoleproto.FormatJSON(s.inputBindings())
	case "bind":
		return s.inputBind(rest)
	case "unbind":
		return s.inputUnbind(rest)
	case "timing":
		return s.inputTiming(rest)
	}
	return msgInputUsage
}

func (s *Server) inputList() consoleproto.InputList {
	out := consoleproto.InputList{Panel: s.input.Panel(), Inputs: []consoleproto.InputInfo{}}
	for _, in := range s.input.Inputs() {
		out.Inputs = append(out.Inputs, consoleproto.InputInfo{ID: string(in.ID), Label: in.Label})
	}
	return out
}

// inputActions is every bindable target: the global actions, each action
// two or more modes share once for the current mode, a slot per position of
// the longest mode list, and each mode's own actions.
func inputActions() consoleproto.InputActions {
	out := consoleproto.InputActions{Global: []consoleproto.ActionInfo{}, Active: []consoleproto.ActionInfo{}, Slots: []consoleproto.ActionInfo{}, Modes: []consoleproto.ModeActions{}}
	for _, d := range inputbindings.GlobalActions() {
		out.Global = append(out.Global, consoleproto.ActionInfo{Target: inputbindings.GlobalTarget(d.ID).String(), Label: d.Label})
	}
	for _, d := range catalog.SharedActions() {
		out.Active = append(out.Active, consoleproto.ActionInfo{Target: inputbindings.ActiveTarget(d.ID).String(), Label: d.Label})
	}
	longest := 0
	for _, def := range catalog.Definitions() {
		if len(def.Actions) == 0 {
			continue
		}
		longest = max(longest, len(def.Actions))
		m := consoleproto.ModeActions{Mode: def.ID, Title: def.Title}
		for _, a := range def.Actions {
			m.Actions = append(m.Actions, consoleproto.ActionInfo{Target: inputbindings.ModeTarget(def.ID, a.ID).String(), Label: a.Label})
		}
		out.Modes = append(out.Modes, m)
	}
	for i := range longest {
		out.Slots = append(out.Slots, consoleproto.ActionInfo{
			Target: inputbindings.SlotTarget(i).String(),
			Label:  fmt.Sprintf("Current mode's action %d", i+1),
		})
	}
	return out
}

func (s *Server) inputBindings() consoleproto.InputBindings {
	out := consoleproto.InputBindings{Panel: s.input.Panel(), Gestures: []string{}, Bindings: []consoleproto.Binding{}}
	for _, k := range input.Kinds() {
		out.Gestures = append(out.Gestures, string(k))
	}
	table := s.input.Table()
	for _, k := range table.Keys() {
		out.Bindings = append(out.Bindings, consoleproto.Binding{Input: string(k.Input), Gesture: string(k.Gesture), Target: table[k].String()})
	}
	return out
}

// bindingKey reads the input and gesture words of a bind or unbind.
func bindingKey(in, gesture string) inputbindings.Key {
	return inputbindings.Key{Input: input.ID(in).Normal(), Gesture: input.Kind(strings.ToLower(strings.TrimSpace(gesture)))}
}

func (s *Server) inputBind(args []string) string {
	if len(args) != 3 {
		return msgInputBindUsage
	}
	k := bindingKey(args[0], args[1])
	t, err := inputbindings.ParseTarget(args[2])
	if err != nil {
		return "ERR " + err.Error()
	}
	if err := s.input.Set(k, t); err != nil {
		return "ERR " + err.Error()
	}
	return fmt.Sprintf("OK input=%s gesture=%s target=%s", k.Input, k.Gesture, t)
}

func (s *Server) inputUnbind(args []string) string {
	if len(args) != 2 {
		return msgInputUnbindUsage
	}
	k := bindingKey(args[0], args[1])
	if !s.input.Unset(k) {
		return fmt.Sprintf("ERR no binding for input=%s gesture=%s", k.Input, k.Gesture)
	}
	return fmt.Sprintf("OK input=%s gesture=%s unbound", k.Input, k.Gesture)
}

// inputTiming queries the gesture timing, or sets it from long=<ms> and
// double=<ms>.
func (s *Server) inputTiming(args []string) string {
	t := s.input.Timing()
	if len(args) > 0 {
		for _, arg := range args {
			key, val, ok := strings.Cut(arg, "=")
			ms, err := strconv.Atoi(strings.TrimSpace(val))
			if !ok || err != nil || ms <= 0 {
				return msgInputTimingUsage
			}
			switch strings.ToLower(strings.TrimSpace(key)) {
			case "long":
				t.Long = time.Duration(ms) * time.Millisecond
			case "double":
				t.Double = time.Duration(ms) * time.Millisecond
			default:
				return msgInputTimingUsage
			}
		}
		s.input.SetTiming(t)
		t = s.input.Timing()
	}
	return consoleproto.FormatJSON(consoleproto.InputTiming{
		LongMS:   int(t.Long / time.Millisecond),
		DoubleMS: int(t.Double / time.Millisecond),
	})
}

// bindingsChange saves the live bindings as the running panel's entry.
func (s *Server) bindingsChange(c *ConfigChange) string {
	if s.input == nil {
		return msgInputNone
	}
	c.Bindings = &PanelBindings{Panel: s.input.Panel(), Table: s.input.Table().File()}
	t := s.input.Timing()
	c.InputTiming = &consoleproto.InputTiming{
		LongMS:   int(t.Long / time.Millisecond),
		DoubleMS: int(t.Double / time.Millisecond),
	}
	return ""
}
