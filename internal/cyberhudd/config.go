package cyberhudd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

type fileConfig struct {
	Socket   string                     `json:"socket,omitempty"`
	I2C      string                     `json:"i2c,omitempty"`
	Scan     string                     `json:"scan,omitempty"`
	Display  fileDisplayConfig          `json:"display"`
	Policies map[string]json.RawMessage `json:"policies,omitempty"` // modeID → policy JSON
	// Input is the gesture timing.
	Input *fileInputConfig `json:"input,omitempty"`
	// Bindings are the input bindings, keyed by panel name, so one file
	// holds bindings for panels that are swapped. Written by "freeze
	// bindings".
	Bindings map[string]inputbindings.FileTable `json:"bindings,omitempty"`
	// Keyboard is the optional USB or Bluetooth keyboard input.
	Keyboard *fileKeyboardConfig `json:"keyboard,omitempty"`
}

// fileKeyboardConfig is the keyboard input. Enabling it needs the daemon's
// user to be in the "input" group.
type fileKeyboardConfig struct {
	Enabled *bool `json:"enabled,omitempty"`
	// GrabOnStart starts with the keyboards grabbed. Without it they are
	// grabbed by the chord, the console, or a mode that needs the keyboard.
	GrabOnStart *bool `json:"grab_on_start,omitempty"`
	// GrabChord is the key names that toggle the grab together, such as
	// ["KEY_LEFTCTRL", "KEY_LEFTALT", "KEY_G"] (the default).
	GrabChord []string `json:"grab_chord,omitempty"`
	// Keys are the key names that are inputs, bindable like a panel's
	// buttons, such as "KEY_UP" or "KEY_ENTER".
	Keys []string `json:"keys,omitempty"`
}

// fileInputConfig is the gesture timing, in milliseconds. An unset value is
// the default.
type fileInputConfig struct {
	LongPressMS   *int `json:"long_press_ms,omitempty"`
	DoublePressMS *int `json:"double_press_ms,omitempty"`
}

type fileDisplayConfig struct {
	Disabled     *bool  `json:"disabled,omitempty"`
	Profile      string `json:"panel,omitempty"`
	DisableInput *bool  `json:"disable_input,omitempty"`

	// PPI overrides the panel-level PPI for this deployment.
	// Zero or omitted means "no config override."
	PPI *float64 `json:"ppi,omitempty"`

	// ─── SCREEN ORIENTATION ───────────────────────────────────────────────
	// Set this to correct for how your display is physically mounted. There
	// is no command-line flag for it. Accepts either:
	//   - a plain orientation string applied to every screen, e.g. "flip"; or
	//   - an object mapping screen names to per-screen orientations, e.g.
	//     {"main": "normal", "left-aux": "cw", "right-aux": "ccw"}.
	// Valid orientation values: "normal", "cw", "flip", "ccw".
	// Written by "freeze orientation".
	Orientation *orientationField `json:"orientation,omitempty"`

	// Layout slices screens into regions. Keys are screen names; each value
	// lists that screen's regions in index order, in screen-local pixels.
	// Written by "freeze layout".
	Layout map[string][]region.SliceConfig `json:"layout,omitempty"`

	Width   *int   `json:"width,omitempty"`
	Height  *int   `json:"height,omitempty"`
	MADCTL  string `json:"madctl,omitempty"`
	Rotate  *bool  `json:"rotate,omitempty"`
	XOffset *int   `json:"x_offset,omitempty"`
	YOffset *int   `json:"y_offset,omitempty"`

	DC   string `json:"dc,omitempty"`
	RST  string `json:"rst,omitempty"`
	BL   string `json:"bl,omitempty"`
	Busy string `json:"busy,omitempty"`

	// Inputs overrides or adds the panel's input pins, keyed by input ID
	// ("UP", "BUT1", ...), for a panel wired by hand.
	Inputs map[string]string `json:"inputs,omitempty"`
}

// orientationField represents the display.orientation JSON value, which may
// be provided in either of two forms:
//
//   - a plain string, e.g. "flip" — applied uniformly to every screen; or
//   - an object mapping screen names to orientations, e.g.
//     {"main": "normal", "left-aux": "cw"} — for per-screen overrides on
//     multi-screen panels (or single-screen panels using the "main" key).
type orientationField struct {
	Single    string            // set when JSON was a plain string
	PerScreen map[string]string // set when JSON was an object
}

func (o *orientationField) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("orientation: %w", err)
		}
		o.Single = s
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf(`orientation: must be a string (e.g. "flip") or an object mapping screen names to orientations (e.g. {"main": "flip"}): %w`, err)
	}
	o.PerScreen = m
	return nil
}

func (o orientationField) MarshalJSON() ([]byte, error) {
	if o.PerScreen != nil {
		return json.Marshal(o.PerScreen)
	}
	return json.Marshal(o.Single)
}

func loadConfig(path string) (*fileConfig, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &fileConfig{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	for _, key := range unknownConfigKeys(data) {
		log.Printf("WARNING: config %s: unknown key %q (ignored)", path, key)
	}
	return cfg, nil
}

// unknownConfigKeys returns the path of every object key in data that
// fileConfig does not define, such as "display.orientaton", sorted. Free-form maps (policies, layout, per-screen orientation) are not
// walked into.
func unknownConfigKeys(data []byte) []string {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	var out []string
	walkConfigKeys("", raw, reflect.TypeOf(fileConfig{}), &out)
	sort.Strings(out)
	return out
}

func walkConfigKeys(prefix string, raw map[string]json.RawMessage, t reflect.Type, out *[]string) {
	fields := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		fields[name] = f.Type
	}
	for key, val := range raw {
		ft, ok := fields[key]
		if !ok {
			*out = append(*out, prefix+key)
			continue
		}
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			var sub map[string]json.RawMessage
			if json.Unmarshal(val, &sub) == nil {
				walkConfigKeys(prefix+key+".", sub, ft, out)
			}
		}
	}
}
