package console

import (
	"strings"

	"github.com/databeast/cyberhud/hardware/keyboard"
	"github.com/databeast/cyberhud/internal/consoleproto"
)

// KeyboardControl is the daemon's keyboard input, which the keyboard verb
// reads and grabs or releases.
type KeyboardControl interface {
	Status() keyboard.Status
	SetGrabbed(on bool)
	Toggle() bool
}

// SetKeyboardControl gives the server the keyboard input. Call it before
// Start; without one, the keyboard verb answers that the keyboard is off.
func (s *Server) SetKeyboardControl(kc KeyboardControl) { s.keyboard = kc }

const (
	msgKeyboardUsage = "ERR usage: keyboard [status|grab|release|toggle]"
	msgKeyboardNone  = "ERR the keyboard is not enabled (see -keyboard)"
)

func (s *Server) handleKeyboard(args []string) string {
	if s.keyboard == nil {
		return msgKeyboardNone
	}
	if len(args) > 1 {
		return msgKeyboardUsage
	}
	sub := "status"
	if len(args) == 1 {
		sub = strings.ToLower(args[0])
	}
	switch sub {
	case "status":
	case "grab":
		s.keyboard.SetGrabbed(true)
	case "release":
		s.keyboard.SetGrabbed(false)
	case "toggle":
		s.keyboard.Toggle()
	default:
		return msgKeyboardUsage
	}
	st := s.keyboard.Status()
	out := consoleproto.KeyboardStatus{
		Grabbed: st.Grabbed,
		Chord:   []string{},
		Devices: []consoleproto.KeyboardDevice{},
	}
	for _, c := range st.Chord {
		out.Chord = append(out.Chord, c.Name())
	}
	for _, d := range st.Devices {
		out.Devices = append(out.Devices, consoleproto.KeyboardDevice{Path: d.Path, Name: d.Name, Grabbed: d.Grabbed})
	}
	return consoleproto.FormatJSON(out)
}
