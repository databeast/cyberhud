package consoleproto

import (
	"encoding/json"
	"fmt"
	"strings"
)


// InputInfo is one physical input of the running panel.
type InputInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// InputList is the "input list" response: the running panel's inputs.
type InputList struct {
	Panel  string      `json:"panel"`
	Inputs []InputInfo `json:"inputs"`
}

// ActionInfo is one bindable target, in its text form, and its label.
type ActionInfo struct {
	Target string `json:"target"`
	Label  string `json:"label"`
}

// ModeActions is one mode's advertised actions, in priority order.
type ModeActions struct {
	Mode    string       `json:"mode"`
	Title   string       `json:"title"`
	Actions []ActionInfo `json:"actions"`
}

// InputActions is the "input actions" response: every target a binding can
// name. Active is each action two or more modes share, once, for whichever
// mode is current (active:<action>). Slots are the current mode's actions by
// position (modeAction[N]), as many as the longest mode list. Modes are each
// mode's actions, for a binding tied to one mode (<mode>:<action>); those not
// in Active are the mode's alone.
type InputActions struct {
	Global []ActionInfo  `json:"global"`
	Active []ActionInfo  `json:"active"`
	Slots  []ActionInfo  `json:"slots"`
	Modes  []ModeActions `json:"modes"`
}

// Binding is one binding: a gesture on an input, and its target.
type Binding struct {
	Input   string `json:"input"`
	Gesture string `json:"gesture"`
	Target  string `json:"target"`
}

// InputBindings is the "input bindings" response: the live bindings of the
// running panel, and the gestures a binding can use.
type InputBindings struct {
	Panel    string    `json:"panel"`
	Gestures []string  `json:"gestures"`
	Bindings []Binding `json:"bindings"`
}

// InputTiming is the "input timing" response, in milliseconds.
type InputTiming struct {
	LongMS   int `json:"long_ms"`
	DoubleMS int `json:"double_ms"`
}

// FormatJSON is an OK response with v as its JSON body.
func FormatJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR failed to serialize response: %v", err)
	}
	return "OK " + string(data)
}

// ParseJSON reads an OK response's JSON body (its head) into v. An ERR
// response is its error.
func ParseJSON(resp Response, v any) error {
	if err := resp.Err(); err != nil {
		return err
	}
	return json.Unmarshal([]byte(strings.TrimSpace(resp.Head)), v)
}
